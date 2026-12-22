// Package input 是主程序的鼠标输入层，逐行移植自 main.py 773-1172 行
// （「五、鼠标位置」与「五之 B、Raw Input」两节；1175 行之后的 FocusBias /
// SpringFollower 属于引擎的凝视层，不在本包）。
//
// 组成（Go 符号 ← Python 符号）：
//
//	POINT / Tracker                 ← POINT / MouseTracker        main.py:773-804
//	RawSource + RAW* 结构            ← RawMouseSource 与 ctypes 结构  main.py:807-1017
//	RECT / detectFullscreenWindow    ← RECT / detect_fullscreen_window  main.py:1020-1047
//	detectCursorClipped             ← detect_cursor_clipped        main.py:1050-1062
//	Router                          ← InputRouter                  main.py:1065-1168
//
// 全部 Win32 调用经 golang.org/x/sys/windows 与 LazyDLL 直接完成，不使用 cgo
// （对应 Python 里用 ctypes.windll 直调 user32 / kernel32 的做法）。
package input

import (
	"math"
	"time"
)

// ============================================================
// 五、鼠标位置（ctypes GetCursorPos 主动轮询，不用 pynput）
// ============================================================

// Tracker 对应 main.py:777 的 MouseTracker。
//
// 原实现刻意不走 pynput：每帧主动 GetCursorPos 采样，开销恒定且不依赖钩子线程。
type Tracker struct {
	X, Y    float64 // 光标像素坐标（对应 MouseTracker.x / .y）
	ScreenW float64 // 主屏宽，构造时取一次（对应 screen_w）
	ScreenH float64 // 主屏高（对应 screen_h）

	lastMove time.Time // 最后一次「位置发生变化」的时刻；零值 = 从未移动（对应 last_move_ts == 0.0）
	pt       POINT     // GetCursorPos 的复用缓冲（对应 self._pt）
}

// NewTracker 对应 MouseTracker.__init__。
func NewTracker() *Tracker {
	t := &Tracker{}
	sw, sh := screenMetrics() // GetSystemMetrics(0)/(1) or 1920/1080
	t.ScreenW, t.ScreenH = float64(sw), float64(sh)
	t.Poll() // 与 Python 一致：构造时立刻采一次，顺便决定 lastMove 初值
	return t
}

// Poll 对应 MouseTracker.poll：采样一次光标，位置有变化才刷新「最后移动时间」。
//
// GetCursorPos 失败时沿用上一次的坐标（Python 同样忽略返回值），因此坐标是「最后一次成功采样」的值。
func (t *Tracker) Poll() {
	_ = getCursorPos(&t.pt)
	nx, ny := float64(t.pt.X), float64(t.pt.Y)
	if nx != t.X || ny != t.Y {
		t.X, t.Y = nx, ny
		t.lastMove = time.Now()
	}
}

// SecondsSinceMove 对应 seconds_since_move：从未移动过时返回 1e9（相当于「永远算静止」）。
func (t *Tracker) SecondsSinceMove() float64 {
	if t.lastMove.IsZero() {
		return 1e9
	}
	return time.Since(t.lastMove).Seconds()
}

// Normalized 对应 normalized：左上角 (-1,-1)，右下角 (1,1)，屏幕中心为 (0,0)。
func (t *Tracker) Normalized() (x, y float64) {
	nx := (t.X/math.Max(1, t.ScreenW))*2.0 - 1.0
	ny := (t.Y/math.Max(1, t.ScreenH))*2.0 - 1.0
	return clamp(nx, -1, 1), clamp(ny, -1, 1)
}
