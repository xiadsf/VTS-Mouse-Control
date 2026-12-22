// 全屏 / 光标锁定检测（对应 main.py:1020-1062）。
package input

import "golang.org/x/sys/windows"

// detectFullscreenWindow 对应 detect_fullscreen_window：
// 前台窗口是否覆盖整块屏幕（排除桌面 / 资源管理器 / 本插件窗口）。
func detectFullscreenWindow() bool {
	hwnd := windows.GetForegroundWindow()
	if hwnd == 0 {
		return false
	}
	var r RECT
	if !getWindowRect(hwnd, &r) {
		return false
	}
	sw, sh := screenMetrics()
	// 必须严格覆盖整屏（含负坐标的多屏拼接场景）。
	if !(r.Left <= 0 && r.Top <= 0 && r.Right >= sw && r.Bottom >= sh) {
		return false
	}
	// 桌面 / 任务栏 / 资源管理器 / 本插件自己的 Tk 窗口都覆盖整屏，必须排除，
	// 否则在桌面上就会误判成「全屏游戏」而切进加速度模式。
	var buf [256]uint16
	_, _ = windows.GetClassName(hwnd, &buf[0], int32(len(buf))) // Python 同样忽略返回值
	cls := windows.UTF16ToString(buf[:])
	switch cls {
	case "Progman", "WorkerW", "Shell_TrayWnd", "CabinetWClass",
		"TkTopLevel", "Windows.UI.Core.CoreWindow":
		return false
	}
	return true
}

// detectCursorClipped 对应 detect_cursor_clipped：
// 光标是否被 ClipCursor 限制到远小于屏幕的区域（全屏游戏锁定鼠标）。
//
// 阈值为什么是 0.6 屏宽 / 屏高：全屏游戏把光标锁在屏幕中心时，裁剪矩形通常只有
// 几个像素甚至 1×1；而正常桌面（包括窗口化程序）即便设过 ClipCursor 也接近整屏。
// 0.6 就是这两者之间的分界 —— 既不会被任务栏 / 窗口边框的几十像素差误触发，
// 又足以盖住各种分辨率下的锁光标实现。原实现的这个取值没有留下推导过程，
// 移植保持原值，不重新调参。
func detectCursorClipped() bool {
	var r RECT
	if !getClipCursor(&r) {
		return false
	}
	sw, sh := screenMetrics()
	w := float64(r.Right - r.Left)
	h := float64(r.Bottom - r.Top)
	return w < float64(sw)*0.6 || h < float64(sh)*0.6
}
