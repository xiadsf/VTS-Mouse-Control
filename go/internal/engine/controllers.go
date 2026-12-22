// Package engine 是引擎核心：跟随控制器、节拍、姿态合成与主循环。
//
// 移植自 main.py 的 FocusBias / SpringFollower / GazeController / BeatSync /
// FollowBlender / build_pose / engine_loop。
package engine

import (
	"math"

	"vtsmc/internal/config"
)

// Clamp 把 v 夹到 [lo, hi]（对应 main.py 的 clamp）。
func Clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// FocusBias 复刻 AIRI createLive2DFocusBias / applyLive2DFocusBias 的纯数值部分。
//
//   - Step：目标按 follow_s 平滑；目标为 nil 时**保持最后值**（AIRI 的关键细节），
//     避免退出跟随时模型先甩向屏幕中心。
//   - Apply：head = 目标×head_gain，body = 目标×body_gain，
//     eye = 目标 − head − body×body_to_head（眼睛补足剩余，使视线落在目标上）。
//
// 注：AIRI 在归一化 pose 空间做叠加，VTS 插件没有独立眼球参数，
// 因此 eye 分量通过 eye_compensation 映射到额外头部角度。
type FocusBias struct {
	X, Y    float64
	Started bool
}

// Step 推进一步；target 为 nil 表示没有目标（保持最后值）。
func (f *FocusBias) Step(target *[2]float64, dt float64, cfg config.Config) (float64, float64) {
	if target == nil {
		return f.X, f.Y
	}
	T := math.Max(0.001, cfg.Focus.FollowS)
	rate := 1.0
	if f.Started {
		rate = 1.0 - math.Exp(-dt/T)
	}
	f.Started = true
	f.X += (target[0] - f.X) * rate
	f.Y += (target[1] - f.Y) * rate
	return f.X, f.Y
}

// Apply 把偏置拆成头 / 身 / 眼的归一化分量。
func (f *FocusBias) Apply(biasX, biasY float64, cfg config.Config) (headX, headY, bodyX, bodyY, eyeX, eyeY float64) {
	hg, bg, b2h := cfg.Focus.HeadGain, cfg.Focus.BodyGain, cfg.Focus.BodyToHead
	headX = Clamp(biasX*hg, -1, 1)
	headY = Clamp(biasY*hg, -1, 1)
	bodyX = Clamp(biasX*bg, -1, 1)
	bodyY = Clamp(biasY*bg, -1, 1)
	eyeX = Clamp(biasX-headX-bodyX*b2h, -1, 1)
	eyeY = Clamp(biasY-headY-bodyY*b2h, -1, 1)
	return
}

// SpringFollower 复刻 AIRI motion-control-spring.ts 的二阶弹簧积分。
//
// stiffness = 30 + follow*190；mass = .75 + inertia*2.25；
// damping = 2*(1 - inertia*.75)*sqrt(stiffness*mass)；
// 半隐式欧拉，子步 <= 1/120s；inertia 越大越欠阻尼、允许过冲。
type SpringFollower struct {
	FollowScale float64
	Pos, Vel    float64
}

// NewSpringFollower 创建弹簧；followScale 为该轴的刚度缩放（头部 0.55）。
func NewSpringFollower(followScale float64) *SpringFollower {
	return &SpringFollower{FollowScale: followScale}
}

// Step 积分到新的目标值。
func (s *SpringFollower) Step(target, dt float64, cfg config.Config) float64 {
	k := 30.0 + cfg.Spring.Follow*s.FollowScale*190.0
	m := 0.75 + cfg.Spring.Inertia*2.25
	c := 2.0 * (1.0 - cfg.Spring.Inertia*0.75) * math.Sqrt(math.Max(1e-9, k*m))
	h := math.Min(math.Max(dt, 0), 0.05)
	n := int(math.Max(1, math.Ceil(h/(1.0/120.0))))
	hs := h / float64(n)
	for i := 0; i < n; i++ {
		a := (k*(target-s.Pos) - c*s.Vel) / m
		s.Vel += a * hs
		s.Pos += s.Vel * hs
	}
	return s.Pos
}

// GazeController 维护眼球与头部两条平滑通道。
type GazeController struct {
	eyeX, eyeY   float64
	headX, headY float64
	spEyeX       *SpringFollower
	spEyeY       *SpringFollower
	spHeadX      *SpringFollower
	spHeadY      *SpringFollower
}

// NewGazeController 创建凝视控制器（头部弹簧刚度按 AIRI 的 0.55 倍）。
func NewGazeController() *GazeController {
	return &GazeController{
		spEyeX: NewSpringFollower(1.0), spEyeY: NewSpringFollower(1.0),
		spHeadX: NewSpringFollower(0.55), spHeadY: NewSpringFollower(0.55),
	}
}

// Update 推进一步，返回 (眼, 头) 的归一化分量。
// 头部返回值已除回 ratio，保持与原实现一致的量纲。
func (g *GazeController) Update(targetX, targetY, delta float64, cfg config.Config) (ex, ey, hx, hy float64) {
	f := cfg.Follow
	ratio := math.Max(0.1, f.HeadFollowRatio)
	if cfg.Spring.Enabled {
		ex = g.spEyeX.Step(targetX, delta, cfg)
		ey = g.spEyeY.Step(targetY, delta, cfg)
		hx = g.spHeadX.Step(targetX*ratio, delta, cfg)
		hy = g.spHeadY.Step(targetY*ratio, delta, cfg)
	} else {
		eyeRate := 1.0 - math.Exp(-f.Smoothing*delta)
		ex = g.eyeX + (targetX-g.eyeX)*eyeRate
		ey = g.eyeY + (targetY-g.eyeY)*eyeRate
		headRate := 1.0 - math.Exp(-(f.Smoothing*0.55)*delta)
		hx = g.headX + (targetX*ratio-g.headX)*headRate
		hy = g.headY + (targetY*ratio-g.headY)*headRate
	}
	g.eyeX, g.eyeY, g.headX, g.headY = ex, ey, hx, hy
	return ex, ey, hx / ratio, hy / ratio
}

// BeatStyle 是一种节拍风格的形状参数。
type BeatStyle struct {
	TopYaw    float64
	TopRoll   float64
	BottomDip float64
	SwingLift float64
	Pattern   string
}

var beatStyles = map[string]BeatStyle{
	"punchy-v":   {TopYaw: 10, TopRoll: 8, BottomDip: 4, Pattern: "v"},
	"balanced-v": {TopYaw: 6, TopRoll: 0, BottomDip: 6, Pattern: "v"},
	"swing-lr":   {TopYaw: 8, TopRoll: 0, BottomDip: 6, SwingLift: 8, Pattern: "swing"},
	"sway-sine":  {TopYaw: 10, TopRoll: 0, BottomDip: 0, SwingLift: 10, Pattern: "sway"},
}

type beatSegment struct {
	startMs, durMs float64
	fromY, toY     float64
	fromZ, toZ     float64
}

// BeatSync 复刻 AIRI beat-sync.ts 的 4 种节拍风格（无音频时用定时脉冲触发）。
//
// AIRI 由音频节拍调用 scheduleBeat(timestamp)；本插件无音频输入，按 BPM 生成
// 等间隔脉冲。segments 用 easeOutCubic 插值到 top/bottom pose。
// 输出 (dy, dz) 度数，叠加到 FaceAngleY / FaceAngleZ。
type BeatSync struct {
	tMs      float64
	nextBeat float64
	segments []beatSegment
	side     float64
	lastY    float64
	lastZ    float64
	style    string
}

// NewBeatSync 创建节拍控制器。
func NewBeatSync() *BeatSync {
	return &BeatSync{side: -1, style: "balanced-v"}
}

func easeOutCubic(t float64) float64 {
	v := 1.0 - Clamp(t, 0, 1)
	return 1.0 - v*v*v
}

func (b *BeatSync) interval(cfg config.Config) float64 {
	return Clamp(60000.0/math.Max(1.0, cfg.Beat.BPM), 220.0, 2000.0)
}

func (b *BeatSync) schedule(cfg config.Config) {
	st, ok := beatStyles[b.style]
	if !ok {
		st = beatStyles["balanced-v"]
	}
	interval := b.interval(cfg)
	half := math.Max(80.0, interval/2.0)
	b.side = -b.side
	direction := b.side
	zOff := st.SwingLift
	if zOff == 0 {
		zOff = st.TopRoll
	}
	topZ := zOff
	if st.Pattern != "swing" && st.Pattern != "sway" {
		topZ = direction * zOff
	}
	topY := direction * st.TopYaw
	botZ := -st.BottomDip
	b.segments = []beatSegment{
		{b.tMs, half, b.lastY, topY, b.lastZ, topZ},
		{b.tMs + half, half, topY, 0.0, topZ, botZ},
	}
}

// Update 推进一步，返回叠加到 FaceAngleY / FaceAngleZ 的角度增量。
func (b *BeatSync) Update(dt float64, cfg config.Config) (dy, dz float64) {
	if !cfg.Beat.Enabled {
		b.segments = nil
		b.lastY, b.lastZ = 0, 0
		return 0, 0
	}
	b.tMs += dt * 1000.0
	if cfg.Beat.AutoShift {
		bpm := 60000.0 / b.interval(cfg)
		switch {
		case bpm < 120:
			b.style = "swing-lr"
		case bpm < 180:
			b.style = "balanced-v"
		default:
			b.style = "punchy-v"
		}
	} else {
		b.style = cfg.Beat.Style
	}
	if b.tMs >= b.nextBeat {
		b.schedule(cfg)
		b.nextBeat = b.tMs + b.interval(cfg)
	}

	y, z := b.lastY, b.lastZ
	for len(b.segments) > 0 {
		s := b.segments[0]
		if b.tMs < s.startMs {
			y, z = s.fromY, s.fromZ
			break
		}
		e := easeOutCubic((b.tMs - s.startMs) / math.Max(1.0, s.durMs))
		y = s.fromY + (s.toY-s.fromY)*e
		z = s.fromZ + (s.toZ-s.fromZ)*e
		if b.tMs-s.startMs >= s.durMs {
			b.segments = b.segments[1:]
			continue
		}
		break
	}
	if len(b.segments) == 0 && b.tMs-(b.nextBeat-b.interval(cfg)) > float64(cfg.Beat.ReleaseMs) {
		y, z = 0, 0
	}
	b.lastY, b.lastZ = y, z
	return y * cfg.Beat.Strength, z * cfg.Beat.Strength
}

// FollowBlender 是鼠标跟随层的淡入 / 淡出混合器。
//
// followWeight 在 [0,1]：0 = 只有随机动作底盘，1 = 底盘 + 完整鼠标跟随。
// 进入用 enter_s、退出用 exit_s（精确在该时长内走完 0→1 / 1→0），再经 smoothstep
// 输出，使两端变化更柔和。
type FollowBlender struct {
	W float64
}

// Update 推进一步，返回 (smoothstep 后的权重, 线性权重)。
func (b *FollowBlender) Update(moving bool, dt float64, cfg config.Config) (smooth, raw float64) {
	target := 0.0
	if moving {
		target = 1.0
	}
	T := cfg.Blend.ExitS
	if target > b.W {
		T = cfg.Blend.EnterS
	}
	if T <= 0.001 {
		b.W = target
	} else {
		step := math.Min(1.0, math.Max(0, dt)/T)
		if target > b.W {
			b.W = math.Min(target, b.W+step)
		} else {
			b.W = math.Max(target, b.W-step)
		}
	}
	w := Clamp(b.W, 0, 1)
	return w * w * (3.0 - 2.0*w), w
}
