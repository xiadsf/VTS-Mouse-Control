// Win32 绑定层：对应 main.py 里出现的全部 ctypes.windll.user32 / kernel32 调用。
//
// 原则：
//   - x/sys/windows 已有封装的（GetForegroundWindow、GetClassNameW）直接用；
//   - 其余用 LazyDLL + LazyProc 直调，参数与返回值全部按 Win32 原型逐一对齐；
//   - 不使用 cgo。
package input

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

// NewLazySystemDLL 只从 System32 解析，避免被工作目录里的同名 DLL 劫持。
var (
	modUser32   = windows.NewLazySystemDLL("user32.dll")
	modKernel32 = windows.NewLazySystemDLL("kernel32.dll")

	procGetCursorPos            = modUser32.NewProc("GetCursorPos")
	procGetSystemMetrics        = modUser32.NewProc("GetSystemMetrics")
	procGetWindowRect           = modUser32.NewProc("GetWindowRect")
	procGetClipCursor           = modUser32.NewProc("GetClipCursor")
	procRegisterRawInputDevices = modUser32.NewProc("RegisterRawInputDevices")
	procGetRawInputData         = modUser32.NewProc("GetRawInputData")
	procCreateWindowExW         = modUser32.NewProc("CreateWindowExW")
	procRegisterClassW          = modUser32.NewProc("RegisterClassW")
	procDefWindowProcW          = modUser32.NewProc("DefWindowProcW")
	procDestroyWindow           = modUser32.NewProc("DestroyWindow")
	procPostMessageW            = modUser32.NewProc("PostMessageW")
	procPostQuitMessage         = modUser32.NewProc("PostQuitMessage")
	procGetMessageW             = modUser32.NewProc("GetMessageW")
	procTranslateMessage        = modUser32.NewProc("TranslateMessage")
	procDispatchMessageW        = modUser32.NewProc("DispatchMessageW")

	procGetModuleHandleW = modKernel32.NewProc("GetModuleHandleW")
)

// POINT 对应 main.py:773 的 POINT（LONG x, LONG y）。
type POINT struct {
	X int32
	Y int32
}

// RECT 对应 main.py:1020 的 RECT（LONG Left/Top/Right/Bottom）。
// 布局与 windows.Rect 一致，这里保留原名是为了和 Python 逐行对照。
type RECT struct {
	Left   int32
	Top    int32
	Right  int32
	Bottom int32
}

// getCursorPos 对应 u.GetCursorPos(byref(pt))。
func getCursorPos(pt *POINT) bool {
	ret, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(pt)))
	return ret != 0
}

// getSystemMetrics 对应 u.GetSystemMetrics(index)。0 = SM_CXSCREEN，1 = SM_CYSCREEN。
func getSystemMetrics(index int32) int32 {
	ret, _, _ := procGetSystemMetrics.Call(uintptr(uint32(index)))
	return int32(ret)
}

// screenMetrics 归并 Python 里反复出现的 `GetSystemMetrics(0) or 1920` / `(1) or 1080`。
// 注意是「0 才回落」，负值原样返回（与 Python 的 or 语义一致）。
func screenMetrics() (w, h int32) {
	w, h = getSystemMetrics(0), getSystemMetrics(1)
	if w == 0 {
		w = 1920
	}
	if h == 0 {
		h = 1080
	}
	return w, h
}

// getWindowRect 对应 u.GetWindowRect(hwnd, byref(r))。
func getWindowRect(hwnd windows.HWND, r *RECT) bool {
	ret, _, _ := procGetWindowRect.Call(uintptr(hwnd), uintptr(unsafe.Pointer(r)))
	return ret != 0
}

// getClipCursor 对应 u.GetClipCursor(byref(r))：取当前光标裁剪矩形，未设置时返回整个屏幕。
func getClipCursor(r *RECT) bool {
	ret, _, _ := procGetClipCursor.Call(uintptr(unsafe.Pointer(r)))
	return ret != 0
}
