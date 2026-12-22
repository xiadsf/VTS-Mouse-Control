// ============================================================
// 五之 B、全屏游戏支持：Raw Input 相对位移（对应 main.py:807-1017）
// ============================================================
//
// 全屏游戏常把光标 ClipCursor 到屏幕中心并每帧 warp 回去，
// GetCursorPos / WM_MOUSEMOVE 的绝对坐标因此恒定，位置跟随失效。
// Raw Input 的 RAWMOUSE.lLastX/lLastY 来自 HID 栈，不受 SetCursorPos 影响，
// 是全屏锁定场景下唯一可靠的「鼠标加速度」信号源。
//
// 移植要点（Python 踩过的坑）：窗口必须在消息泵所在线程创建，
// WM_INPUT 只会投递到窗口的创建线程；Go 里对应 runtime.LockOSThread。
// ============================================================
package input

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	// RIDEV_INPUTSINK：即使本窗口不是前台窗口也接收 Raw Input —— 全屏游戏
	// 在前台、本插件的隐藏消息窗口在后台，但 WM_INPUT 仍会投递到 hwndTarget。
	ridevInputSink = 0x00000100
	// RIDEV_REMOVE：停用时注销设备注册。
	ridevRemove = 0x00000001

	ridInput     = 0x10000003 // GetRawInputData 的 uiCommand
	rimTypeMouse = 0          // RAWMOUSE 的 dwType
	wmInput      = 0x00FF
	wmClose      = 0x0010

	// HID 用途页 / 用途：Generic Desktop / Mouse（原代码用字面量 0x01、0x02）。
	rawUsagePageMouse = 0x01
	rawUsageMouse     = 0x02
)

const (
	// rawReadyTimeout：Start 等窗口就绪的上限，和 Python 的 _ready.wait(2.0) 一致。
	rawReadyTimeout = 2 * time.Second
	// rawShutdownTimeout：Stop 等消息泵退出的上限。Python 的 daemon 线程不 join，
	// 这里给个上限是为了让「重连 → 再 Start」不会和上一个窗口并存。
	rawShutdownTimeout = 2 * time.Second
)

// _RAWINPUTDEVICE：注册 Raw Input 设备用。
// x64 布局 16 字节（USHORT + USHORT + DWORD + HWND）。
type rawInputDevice struct {
	UsagePage uint16
	Usage     uint16
	Flags     uint32
	Target    windows.HWND
}

// rawMouseButtons 对应 _RAWMOUSEBUTTONS（Win32 UNION：
// ulButtons / (usButtonFlags + usButtonData)）。
// Go 没有匿名 union，用 4 字节整数占位即可，布局与 Win32 完全一致；
// 本层只读 lLastX/lLastY，不解释按键位。
type rawMouseButtons uint32

// rawMouse 对应 _RAWMOUSE。x64 布局 24 字节：
// USHORT(2) + 对齐(2) + 按键 union(4) + ULONG(4) + LONG(4) + LONG(4) + ULONG(4)。
type rawMouse struct {
	Flags            uint16
	Buttons          rawMouseButtons // 对应 _anonymous_ 的 u 成员
	RawButtons       uint32
	LastX            int32
	LastY            int32
	ExtraInformation uint32
}

// rawInputHeader 对应 _RAWINPUTHEADER。x64 布局 24 字节。
type rawInputHeader struct {
	Type   uint32
	Size   uint32
	Device windows.Handle
	WParam uintptr
}

// rawInput 对应 _RAWINPUT，但只展开到鼠标成员。
//
// Win32 的 data 是 union（RAWMOUSE / RAWKEYBOARD / RAWHID）：ctypes 版（_RAWINPUTDATA）
// 用 pad[64] 把 union 撑成 64 字节，于是 sizeof(_RAWINPUT) = 88；但 GetRawInputData
// 为鼠标回报的实际长度只有 RAWINPUTHEADER + RAWMOUSE = 48。按 48 字节声明既够用，
// 也让「缓冲区长度 >= sizeof(rawInput)」成为真正成立的不变式，转换出来的指针不会越界读。
type rawInput struct {
	Header rawInputHeader
	Data   rawMouse
}

// rawMouseNeed 是一条鼠标 RAWINPUT 真正需要的字节数：x64 下 24 + 24 = 48。
// 用它（而不是 ctypes 里 88 字节的 pad 版本）判断缓冲区是否够长。
var rawMouseNeed = unsafe.Sizeof(rawInput{})

// wndClassW 对应 _WNDCLASS。x64 布局 72 字节（wintypes 字段宽度与下面一致）。
type wndClassW struct {
	Style      uint32
	WndProc    uintptr // WNDPROC
	ClsExtra   int32
	WndExtra   int32
	Instance   windows.Handle
	Icon       windows.Handle
	Cursor     windows.Handle
	Background windows.Handle
	MenuName   *uint16
	ClassName  *uint16
}

// msg 对应 wintypes.MSG（x64 布局 48 字节：注意 message 之后、time 之后各有 4 字节填充）。
type msg struct {
	Hwnd    windows.HWND
	Message uint32
	_       uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	_       uint32
	Pt      POINT // 对应 wintypes.POINT
}

// rawClassSeq 给窗口类名加自增序号（对应 Python 的 _class_counter）。
var rawClassSeq atomic.Uint64

// rawSources 把 hwnd 映射到 RawSource：
// Win32 的窗口过程只能拿到 hwnd/msg/wparam/lparam，拿不到 Go 闭包上下文，
// 所以要有一张表把消息转交给对应的实例。
var (
	rawSourcesMu sync.RWMutex
	rawSources   = map[windows.HWND]*RawSource{}
)

func registerRawSource(hwnd windows.HWND, s *RawSource) {
	rawSourcesMu.Lock()
	rawSources[hwnd] = s
	rawSourcesMu.Unlock()
}

func unregisterRawSource(hwnd windows.HWND) {
	rawSourcesMu.Lock()
	delete(rawSources, hwnd)
	rawSourcesMu.Unlock()
}

func lookupRawSource(hwnd windows.HWND) *RawSource {
	rawSourcesMu.RLock()
	s := rawSources[hwnd]
	rawSourcesMu.RUnlock()
	return s
}

// rawInputWndProc 对应 Python _install 内部的 wndproc 闭包。
//
// 签名必须全是 uintptr 大小：syscall.NewCallback（windows.NewCallback）对
// 参数 ABI 有约束，用 uintptr 最稳。
func rawInputWndProc(hwnd, m, wparam, lparam uintptr) uintptr {
	switch uint32(m) {
	case wmClose:
		// 停止时先销毁窗口再退出消息循环
		procDestroyWindow.Call(hwnd)
		procPostQuitMessage.Call(0)
		return 0
	case wmInput:
		if src := lookupRawSource(windows.HWND(hwnd)); src != nil {
			src.handleRawInput(lparam)
		}
	}
	ret, _, _ := procDefWindowProcW.Call(hwnd, m, wparam, lparam)
	return ret
}

// RawSource 对应 main.py:866 的 RawMouseSource。
//
// 后台（消息泵）线程累计鼠标相对位移，主循环 Poll 取出并清零。
type RawSource struct {
	// Ok 表示 Raw Input 是否注册成功。注册失败时保持 false，整条链路退化为纯位置模式。
	//
	// 只由 Start 在调用方 goroutine 上写入（消息泵线程从不写），
	// 因此 Start 返回之后引擎每帧读 Ok 不会与该字段产生数据竞争。
	Ok bool

	mu      sync.Mutex
	dx      float64
	dy      float64
	count   int
	errText string

	started bool
	ready   chan struct{} // install 结束后关闭
	done    chan struct{} // 消息泵退出后关闭

	okFlag    atomic.Bool
	stopping  atomic.Bool
	abandoned atomic.Bool // Start 超时放弃等待

	hwnd    windows.HWND
	wndProc uintptr // WNDPROC，保持在 Go 侧可达
	scratch []byte  // WM_INPUT 取数缓冲，仅消息泵线程使用
}

// NewRawSource 对应 RawMouseSource.__init__。
func NewRawSource() *RawSource {
	return &RawSource{}
}

// Start 对应 RawMouseSource.start：起后台线程注册 Raw Input 并跑消息泵。
//
// 重复调用是空操作（Python: `if self._thread is not None: return`）。
// 注册失败时 Ok 保持 false，不 panic、不阻塞后续流程。
func (r *RawSource) Start() {
	r.mu.Lock()
	if r.started {
		r.mu.Unlock()
		return
	}
	r.started = true
	r.ready = make(chan struct{})
	r.done = make(chan struct{})
	r.mu.Unlock()

	go r.threadMain()

	// 等窗口就绪，最多 2s，不阻塞界面。
	select {
	case <-r.ready:
		r.Ok = r.okFlag.Load()
	case <-time.After(rawReadyTimeout):
		// 与 Python 的差异：Python 超时后返回 False，但后台线程仍会继续把 _ok 置 True，
		// 引擎每帧读 raw.ok 会看到 True。这里选择「超时即放弃」：让安装线程把窗口
		// 与设备注销，Ok 永久保持 false，避免 Ok 被后台线程写入而产生竞争。
		r.abandoned.Store(true)
		r.requestStop()
	}
}

// threadMain 是 RawMouseSource._thread_main + _pump 的合并。
func (r *RawSource) threadMain() {
	// WM_INPUT 只会投递到窗口的创建线程的消息队列。Go 的 goroutine 会在线程间迁移，
	// 不钉线程的话 GetMessageW 随时可能落到别的线程上而永远收不到消息 ——
	// 这正是 Python 版曾经踩过的坑（引擎线程建窗口、另起线程 GetMessage）。
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(r.done)

	if err := r.install(); err != nil {
		r.setError(err)
		r.teardownWindow()
		close(r.ready)
		return
	}

	r.okFlag.Store(true)
	close(r.ready)

	if r.abandoned.Load() {
		// Start 已超时返回，没人会来 Stop：自己走关闭流程，让消息泵正常退出。
		r.requestStop()
	}
	r.pump()
	r.teardownWindow()
}

// pump 对应 RawMouseSource._pump。
func (r *RawSource) pump() {
	var m msg
	for !r.stopping.Load() {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		// 0 = WM_QUIT，-1 = 出错；Python 同样是 `if r <= 0: break`。
		if int32(ret) <= 0 {
			return
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}

// Stop 对应 RawMouseSource.stop：注销设备并结束消息泵
// （引擎重连时避免窗口 / 线程累积）。
func (r *RawSource) Stop() {
	r.stopping.Store(true)
	r.requestStop()

	r.mu.Lock()
	started, done := r.started, r.done
	r.mu.Unlock()
	if !started || done == nil {
		return
	}
	// Python 的 daemon 线程没有 join；Go 里等它真正退出，
	// 保证「Stop 之后立刻 Start」不会和上一个消息泵并存。
	select {
	case <-done:
	case <-time.After(rawShutdownTimeout):
	}
}

// requestStop 相当于 stop() 里「注销 + PostMessage(WM_CLOSE)」那两行。
func (r *RawSource) requestStop() {
	r.mu.Lock()
	hwnd := r.hwnd
	r.mu.Unlock()
	if hwnd == 0 {
		return
	}
	rid := rawInputDevice{UsagePage: rawUsagePageMouse, Usage: rawUsageMouse, Flags: ridevRemove, Target: hwnd}
	procRegisterRawInputDevices.Call(uintptr(unsafe.Pointer(&rid)), 1, unsafe.Sizeof(rid))
	procPostMessageW.Call(uintptr(hwnd), wmClose, 0, 0)
}

// install 对应 RawMouseSource._install：注册窗口类、建隐藏消息窗口、注册 Raw Input 设备。
func (r *RawSource) install() error {
	// 类名带 pid 与自增序号，避免同进程重复注册（Python: VtsRawInput{pid}_{n}）。
	rawClassSeq.Add(1)
	clsName := fmt.Sprintf("VtsRawInput%d_%d", os.Getpid(), rawClassSeq.Load())
	clsPtr, err := windows.UTF16PtrFromString(clsName)
	if err != nil {
		return err
	}
	titlePtr, err := windows.UTF16PtrFromString("vts-rawinput")
	if err != nil {
		return err
	}
	hinst, _, _ := procGetModuleHandleW.Call(0)

	// 窗口过程必须是顶层函数（Win32 只给 hwnd/msg/wparam/lparam），
	// 实例上下文经 hwnd → *RawSource 的表转交。
	r.wndProc = windows.NewCallback(rawInputWndProc)
	wc := wndClassW{
		WndProc:   r.wndProc,
		Instance:  windows.Handle(hinst),
		ClassName: clsPtr,
	}
	// Python 同样忽略 RegisterClassW 的返回值：类已存在时 CreateWindowExW 仍可成功。
	procRegisterClassW.Call(uintptr(unsafe.Pointer(&wc)))
	runtime.KeepAlive(clsPtr)

	hwnd, _, _ := procCreateWindowExW.Call(
		0, // dwExStyle
		uintptr(unsafe.Pointer(clsPtr)),
		uintptr(unsafe.Pointer(titlePtr)),
		0,          // dwStyle：不可见、无边框的纯消息窗口
		0, 0, 0, 0, // x, y, w, h
		0, 0, // hWndParent, hMenu
		hinst, 0, // hInstance, lpParam
	)
	runtime.KeepAlive(clsPtr)
	runtime.KeepAlive(titlePtr)
	if hwnd == 0 {
		return errors.New("CreateWindowExW failed")
	}

	r.mu.Lock()
	r.hwnd = windows.HWND(hwnd)
	r.mu.Unlock()
	registerRawSource(r.hwnd, r)

	rid := rawInputDevice{UsagePage: rawUsagePageMouse, Usage: rawUsageMouse, Flags: ridevInputSink, Target: r.hwnd}
	if ret, _, _ := procRegisterRawInputDevices.Call(uintptr(unsafe.Pointer(&rid)), 1, unsafe.Sizeof(rid)); ret == 0 {
		return errors.New("RegisterRawInputDevices failed")
	}
	return nil
}

// teardownWindow 销毁消息窗口并解除 hwnd 映射。
//
// Python 在注册失败时会遗留窗口（线程结束后无人销毁），这里显式清理；
// 窗口类不注销，与 Python 一致（进程退出时由系统回收，且类名带 pid 不会串）。
func (r *RawSource) teardownWindow() {
	r.mu.Lock()
	hwnd := r.hwnd
	r.hwnd = 0
	r.mu.Unlock()
	if hwnd == 0 {
		return
	}
	unregisterRawSource(hwnd)
	procDestroyWindow.Call(uintptr(hwnd))
}

// handleRawInput 对应 wndproc 的 WM_INPUT 分支：
// 先问需要的字节数、再取数据、只处理鼠标类型，把 lLastX/lLastY 累加进去。
func (r *RawSource) handleRawInput(lparam uintptr) {
	var size uint32
	procGetRawInputData.Call(lparam, ridInput, 0,
		uintptr(unsafe.Pointer(&size)), unsafe.Sizeof(rawInputHeader{}))
	if size == 0 {
		return
	}
	if cap(r.scratch) < int(size) {
		r.scratch = make([]byte, size)
	}
	buf := r.scratch[:size]
	got, _, _ := procGetRawInputData.Call(lparam, ridInput,
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&size)), unsafe.Sizeof(rawInputHeader{}))
	runtime.KeepAlive(buf)
	// 防御：正常情况下 got <= size；万一回报值超出缓冲，夹住再切片，
	// 宁可少读一次也绝不能 panic（Raw Input 是可选能力，坏了只降级）。
	if got > uintptr(len(buf)) {
		got = uintptr(len(buf))
	}
	if dx, dy, ok := parseMouseInput(buf[:got]); ok {
		r.accumulate(dx, dy)
	}
}

// parseMouseInput 从 GetRawInputData 填好的缓冲区里取出 (lLastX, lLastY)。
//
// 抽成纯函数是为了能离线自测：手工构造一条 48 字节的 RAWINPUT 就能验证
// 头部偏移、dwType 判定与 RAWMOUSE 字段偏移，不必真的移动鼠标。
func parseMouseInput(buf []byte) (dx, dy float64, ok bool) {
	// 长度按鼠标 RAWINPUT 的真实字节数算（rawMouseNeed = 24 + 24 = 48）：
	// GetRawInputData 回报的是本次数据的实际长度；ctypes 版结构被 pad[64] 撑到 88
	// 只是为了「缓冲区够大」，实际只写前 48 字节。按 88 判断会把鼠标事件全丢掉。
	if len(buf) < int(rawMouseNeed) {
		return 0, 0, false
	}
	ri := (*rawInput)(unsafe.Pointer(&buf[0]))
	if ri.Header.Type != rimTypeMouse {
		return 0, 0, false
	}
	return float64(ri.Data.LastX), float64(ri.Data.LastY), true
}

// accumulate 对应 RawMouseSource._accum（加锁累计，供 Poll 清零）。
func (r *RawSource) accumulate(dx, dy float64) {
	r.mu.Lock()
	r.dx += dx
	r.dy += dy
	r.count++
	r.mu.Unlock()
}

// Inject 对应 inject：离线自测 / 诊断时注入一段相对位移。
func (r *RawSource) Inject(dx, dy float64) {
	r.accumulate(dx, dy)
}

// Poll 对应 poll：取出并清零累计位移，返回 (dx, dy, 事件数)。
func (r *RawSource) Poll() (dx, dy float64, n int) {
	r.mu.Lock()
	dx, dy, n = r.dx, r.dy, r.count
	r.dx, r.dy, r.count = 0, 0, 0
	r.mu.Unlock()
	return dx, dy, n
}

// LastError 返回注册失败原因（成功时为空串），对应 Python 的 RawMouseSource.error。
func (r *RawSource) LastError() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.errText
}

func (r *RawSource) setError(err error) {
	r.mu.Lock()
	r.errText = err.Error()
	r.mu.Unlock()
}
