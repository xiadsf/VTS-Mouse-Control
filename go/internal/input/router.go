// 位置跟随 ↔ 加速度跟随 的检测、平滑切换与目标合成（对应 main.py:1065-1168）。
package input

import (
	"math"

	"vtsmc/internal/config"
)

// Router 对应 main.py:1065 的 InputRouter。
//
// 加速度模式：把 Raw Input 的相对位移积分成「虚拟注视偏移」，
// 并按 decay_s 指数衰减回中（快速甩动 → 模型朝该方向看，停手 → 缓慢回正）。
//
// 线程模型：Update 只在引擎主循环 goroutine 上调用；与后台消息泵之间唯一的
// 共享状态是 RawSource（内部已加锁）。lastDiag 不做加锁 —— 与 Python 一致，
// 它只是「上一帧诊断」的快照，供同一主循环里的界面读取。
type Router struct {
	raw *RawSource

	modeW float64 // 0 = 位置模式, 1 = 加速度模式（未缓动）
	vx    float64 // 加速度模式的虚拟注视偏移（已乘 game.sensitivity）
	vy    float64
	// 0.2.10（T1）：窗口内的位移累计，用于「有意图输入」判定
	intentAcc float64
	// 0.3.3（T6）：位置模式的原点（screen/last/manual）
	center [2]float64
	// 用于检测「进入加速度模式」的那一帧
	prevWant float64
	lockT    float64
	lastMode string
	lastDiag map[string]any
}

// NewRouter 对应 InputRouter.__init__。
func NewRouter(raw *RawSource) *Router {
	return &Router{raw: raw, lastMode: "position"}
}

// Update 推进一帧，返回归一化目标坐标与诊断信息；非阻塞。
//
// 对应 main.py:1083 的 InputRouter.update，逐行等价。返回的 tx/ty 不做 -1.5..1.5 夹取，
// 与 Python 相同（夹取在 build_pose 里做）。
func (r *Router) Update(t *Tracker, cfg config.Config, dt float64) (tx, ty float64, diag map[string]any) {
	g := cfg.Game
	posX, posY := t.Normalized()

	// --- 检测是否处于全屏 / 光标锁定状态 ---
	fullscreen := false
	if g.DetectFullscreen {
		fullscreen = detectFullscreenWindow()
	}
	clipped := false
	if g.DetectClip {
		clipped = detectCursorClipped()
	}
	// 「位置长时间不变」只在已检测到全屏 / 光标锁定后作为确认延迟，
	// 不能单独触发：普通桌面用户不动鼠标时位置同样不变，会造成误切换。
	locked := fullscreen || clipped
	if locked {
		r.lockT += dt * 1000.0
	} else {
		r.lockT = 0.0
	}
	confirmed := r.lockT >= float64(g.StuckMs)
	stuck := locked && confirmed

	var want float64
	if g.Mode == "accel" {
		want = 1.0
	} else if g.Mode == "position" {
		want = 0.0
	} else if g.Enabled && locked && confirmed {
		want = 1.0
	} else {
		want = 0.0
	}

	// 平滑切换，避免模式跳变导致模型突然甩头
	T := math.Max(0.001, g.SwitchS)
	step := math.Min(1.0, dt/T)
	if want > r.modeW {
		r.modeW = math.Min(want, r.modeW+step)
	} else {
		r.modeW = math.Max(want, r.modeW-step)
	}
	w := cubismEase(r.modeW)

	// --- 加速度模式的虚拟注视偏移 ---
	dx, dy, n := 0.0, 0.0, 0
	if r.raw != nil {
		dx, dy, n = r.raw.Poll()
	}
	// 0.2.10（T1 / R6）：有意图输入判定。加速度模式没有「鼠标位置」可看，
	// 用位移累计判断用户是否真的在操作 —— 只看事件数 n 不可靠（噪声下恒 >0）。
	win := math.Max(0.02, g.InputIntentWindowMs/1000.0)
	r.intentAcc *= math.Exp(-dt / win)
	r.intentAcc += math.Abs(dx) + math.Abs(dy)
	intent := r.intentAcc >= g.InputIntentThreshold
	sens := g.Sensitivity
	boost := 1.0 + g.SpeedBoost*math.Min(1.0, (math.Abs(dx)+math.Abs(dy))/60.0)
	r.vx += dx * sens * boost
	r.vy += dy * sens * boost
	decay := math.Exp(-dt / math.Max(0.05, g.DecayS))
	r.vx *= decay
	r.vy *= decay
	lim := g.MaxOffset
	r.vx = clamp(r.vx, -lim, lim)
	r.vy = clamp(r.vy, -lim, lim)

	// --- 0.3.3（T6）：统一两种模式的「中心」---
	// 位置模式以屏幕中心为原点，加速度模式的虚拟偏移以 0 为原点。
	// 若直接线性混合，切换期间等于把 pos 平移到 0，模型会先飘一下。
	// 这里把位置量换成「相对中心」的坐标，并让中心随 w 一起插值。
	fol := cfg.Follow
	cmode := fol.CenterMode
	// 边沿触发：进入加速度模式的那一帧锁定当前鼠标位置。
	// 不能用 mode_w < 0.05 判定 —— switch_s 很小时第一帧就跳过去了。
	if cmode == "last" {
		if want >= 1.0 && r.prevWant < 1.0 {
			r.center = [2]float64{posX, posY}
		}
	} else if cmode == "manual" {
		r.center = [2]float64{fol.ManualCenterX, fol.ManualCenterY}
	} else {
		r.center = [2]float64{0, 0}
	}
	r.prevWant = want
	cx := r.center[0] * w
	cy := r.center[1] * w

	// --- 目标混合 ---
	tx = (posX-cx)*(1.0-w) + r.vx*w
	ty = (posY-cy)*(1.0-w) + r.vy*w
	if 0 < w && w < 1 {
		if w > 0.5 {
			r.lastMode = "加速度"
		} else {
			r.lastMode = "位置"
		}
	} else if w >= 0.5 {
		r.lastMode = "加速度"
	} else {
		r.lastMode = "位置"
	}

	// 键名与类型严格对齐 Python last_diag：主引擎按 mode_w/vx/vy/center_x/center_y/
	// intent/mode 取值，界面诊断显示其余键。
	rawOk := r.raw != nil && r.raw.Ok
	r.lastDiag = map[string]any{
		"mode":        r.lastMode,
		"fullscreen":  fullscreen,
		"clipped":     clipped,
		"stuck":       stuck,
		"mode_w":      w,
		"raw_dx":      dx,
		"raw_dy":      dy,
		"raw_events":  n,
		"intent":      intent,
		"intent_acc":  r.intentAcc,
		"center_mode": cmode,
		"center_x":    r.center[0],
		"center_y":    r.center[1],
		"vx":          r.vx,
		"vy":          r.vy,
		"raw_ok":      rawOk,
	}
	return tx, ty, r.lastDiag
}

// LastDiag 返回上一帧诊断（对应 Python 的 InputRouter.last_diag）。
func (r *Router) LastDiag() map[string]any {
	return r.lastDiag
}

// clamp 对应 main.py:1171 的 clamp（max(lo, min(hi, v))）。
func clamp(v, lo, hi float64) float64 {
	return math.Max(lo, math.Min(hi, v))
}

// cubismEase 对应 main.py:1531 的 cubism_ease（AIRI CubismMath.getEasingSine）：
// 0.5 - 0.5*cos(pi*x)，x 夹到 [0,1]。两端导数为 0，模式切换时不会出现折角。
//
// motion.CubismEase 是同一个函数；这里保留本地实现，让输入层不额外依赖 motion 包。
func cubismEase(x float64) float64 {
	return 0.5 - 0.5*math.Cos(math.Pi*clamp(x, 0.0, 1.0))
}
