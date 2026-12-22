package engine

import (
	"fmt"
	"math"

	"vtsmc/internal/config"
	"vtsmc/internal/input"
	"vtsmc/internal/motion"
	"vtsmc/internal/params"
)

// Info 是一帧姿态合成输出的诊断信息（对应 Python build_pose 返回的 info）。
type Info struct {
	Layers       map[string]float64
	Mouse        string
	Normalized   string
	Angle        string
	Following    bool
	FollowWeight float64
	RawWeight    float64
	Blend        string
	Action       string
	Curve        string
	InputMode    string
	InputDiag    map[string]any
}

// BuildPose 合成一帧姿态：随机动作底盘 + follow_weight × 输入跟随叠加层。
//
// 输入跟随层由 input.Router 提供：普通桌面用鼠标绝对位置，全屏游戏（光标锁定）
// 自动改用 Raw Input 相对位移（加速度）。focusBias 非空且 cfg.Focus.Enabled 时，
// 跟随层按 AIRI focus-bias.ts 由头/身分担、眼睛补足；否则保留 0.2.0 的原有分配。
func BuildPose(
	tracker *input.Tracker,
	gaze *GazeController,
	blender *FollowBlender,
	idle *motion.IdleEngine,
	cfg config.Config,
	dt, tSec float64,
	router *input.Router,
	focusBias *FocusBias,
	beat *BeatSync,
) (map[string]float64, Info) {
	f, m, b := cfg.Follow, cfg.Motion, cfg.Blend
	tracker.Poll()
	moving := tracker.SecondsSinceMove() <= f.IdleTimeout
	nx, ny := tracker.Normalized()
	px, py := nx, ny
	if f.FlipX {
		px = -px
	}
	if f.FlipY {
		py = -py
	}
	px = Clamp(px*f.Sensitivity, -1.5, 1.5)
	py = Clamp(py*f.Sensitivity, -1.5, 1.5)

	diag := map[string]any{}
	mixW := 0.0
	var tx, ty float64
	if router != nil {
		var d map[string]any
		tx, ty, d = router.Update(tracker, cfg, dt)
		diag = d
		modeW := asF(diag["mode_w"])
		// 加速度模式下位置恒定，「鼠标静止」不能作为退出跟随的判据，
		// 否则光标被锁定时跟随层会被误判淡出。
		if modeW > 0.05 {
			if cfg.Game.InputIntentRelease {
				moving = asB(diag["intent"])
			} else {
				moving = true
			}
		}
		mixW = Clamp(modeW, 0, 1)
		accX, accY := asF(diag["vx"]), asF(diag["vy"])
		if f.FlipX {
			accX = -accX
		}
		if f.FlipY {
			accY = -accY
		}
		// 位置量先减去「中心」再混合 —— 中心随模式权重一起插值，
		// 否则切到加速度模式时等于把 pos 平移到 0，模型会先飘一下。
		cx := asF(diag["center_x"]) * f.Sensitivity
		cy := asF(diag["center_y"]) * f.Sensitivity
		if f.FlipX {
			cx = -cx
		}
		if f.FlipY {
			cy = -cy
		}
		cx *= mixW
		cy *= mixW
		tx = Clamp((px-cx)*(1.0-mixW)+accX*mixW, -1.5, 1.5)
		ty = Clamp((py-cy)*(1.0-mixW)+accY*mixW, -1.5, 1.5)
	} else {
		tx, ty = px, py
	}
	tx, ty = Clamp(tx, -1.5, 1.5), Clamp(ty, -1.5, 1.5)

	// 死区 —— 归一化之后、映射之前。中心附近不响应，
	// 避免微小抖动让模型一直「呼吸式」地晃。
	if dz := Clamp(f.Deadzone, 0, 0.95); dz > 0 {
		dead := func(v float64) float64 {
			a := math.Abs(v)
			if a <= dz {
				return 0
			}
			sign := 1.0
			if v < 0 {
				sign = -1.0
			}
			return sign * (a - dz) / math.Max(1e-6, 1.0-dz)
		}
		tx, ty = dead(tx), dead(ty)
	}

	ex, ey, hx, hy := gaze.Update(tx, ty, dt, cfg)
	followW, rawW := blender.Update(moving, dt, cfg)
	// 跟随层实际强度。头部让权与视线锁定共用这个值，
	// 这样 blend.follow_gain 同时控制「跟得多强」和「让多少权」。
	fw := followW * b.FollowGain

	// ---- 底盘层：AIRI 随机动作，始终满强度（跟随时按配置略收敛）----
	deltas, actionName := idle.Update(dt*1000.0, moving, cfg, fw)
	pose := params.NewPose()
	pose["EyeOpenLeft"] = m.EyeOpenNeutral
	pose["EyeOpenRight"] = m.EyeOpenNeutral
	for k, v := range deltas {
		if _, ok := pose[k]; ok {
			pose[k] += v
		}
	}

	// ---- 节拍层：AIRI beat-sync 4 种风格（默认关闭）----
	var dy, dz float64
	if beat != nil {
		dy, dz = beat.Update(dt, cfg)
		pose["FaceAngleY"] += dy
		pose["FaceAngleZ"] += dz
	}

	lin := func(v, lo, hi float64) float64 {
		return lo + (Clamp(v, -1, 1)+1.0)/2.0*(hi-lo)
	}

	// 加速度模式有独立的输出角度范围与强度；按模式权重与位置模式插值，
	// w=0 时与旧行为完全一致。
	g := cfg.Game
	limX0 := f.XMin*(1-mixW) + g.XMin*mixW
	limX1 := f.XMax*(1-mixW) + g.XMax*mixW
	limY0 := f.YMin*(1-mixW) + g.YMin*mixW
	limY1 := f.YMax*(1-mixW) + g.YMax*mixW
	gainX := f.OutputGain*(1-mixW) + g.GainX*mixW
	gainY := f.OutputGain*(1-mixW) + g.GainY*mixW
	axDeg := lin(hx, limX0, limX1) * gainX
	ayDeg := lin(hy, limY0, limY1) * gainY
	headX := axDeg + (ex-hx)*m.EyeLead
	headY := ayDeg + (ey-hy)*m.EyeLead

	var bodyX, bodyY, tilt float64
	useFocus := focusBias != nil && cfg.Focus.Enabled
	if useFocus {
		target := [2]float64{tx, ty}
		bx, by := focusBias.Step(&target, dt, cfg)
		hdX, hdY, bdX, bdY, eyX, eyY := focusBias.Apply(bx, by, cfg)
		halfX := (limX1 - limX0) / 2.0
		halfY := (limY1 - limY0) / 2.0
		comp := cfg.Focus.EyeCompensation
		headX = lin(hdX, limX0, limX1)*gainX + eyX*halfX*comp*gainX
		headY = lin(hdY, limY0, limY1)*gainY + eyY*halfY*comp*gainY
		bodyX = bdX * halfX * gainX
		bodyY = bdY * halfY * gainY
	} else {
		bodyX = headX * 0.16
		bodyY = headY * 0.12
	}
	if f.TiltEnabled {
		tilt = Clamp(ex, -1, 1) * m.TiltAmp * 0.35
	}

	// ---- 头部仲裁：跟随优先，底盘只填剩余余量 ----
	// 旧实现是三层纯加法。待机曲线峰值 29.5° 已经超过跟随满幅 21°
	// （follow ±30 × output_gain 0.70），合成后经常顶到 ±30 限幅，
	// 此时鼠标再动输出也不变 —— 表现为「模型自己在动，不理鼠标」。
	// 现在改为：跟随层先占位，底盘头部只在剩余余量内叠加。
	sc := cfg.Safe
	headLimit := func(axis string) float64 {
		if sc.Enabled {
			if axis == "FaceAngleY" {
				return sc.FaceAngleY
			}
			if axis == "FaceAngleZ" {
				return sc.FaceAngleZ
			}
		}
		r := params.Ranges[axis]
		return math.Max(math.Abs(r.Lo), math.Abs(r.Hi))
	}
	followHead := map[string]float64{"FaceAngleX": headX, "FaceAngleY": headY, "FaceAngleZ": tilt}
	baseHead := map[string]float64{}
	for _, axis := range params.HeadAxes {
		baseHead[axis] = pose[axis]
	}
	for _, axis := range params.HeadAxes {
		lim := headLimit(axis)
		fv := Clamp(followHead[axis]*fw, -lim, lim)
		room := math.Max(0, lim-math.Abs(fv))
		base := Clamp(baseHead[axis], -room, room)
		pose[axis] = fv + base
		baseHead[axis] = base
	}

	// ---- 视线锁定 ----
	// 复刻 AIRI view-target.ts 的语义：eyeX = clamp(target - headX × counter)。
	// VTS 没有独立眼球参数，只能在 FaceAngleX/Y 上做等量抵消。
	if cfg.Focus.ViewTarget && fw > 1e-4 {
		counter := Clamp(cfg.Focus.ViewTargetCounter, 0, 1)
		cancel := counter * Clamp(fw, 0, 1)
		if cancel > 0 {
			for _, axis := range []string{"FaceAngleX", "FaceAngleY"} {
				pose[axis] -= baseHead[axis] * cancel
			}
		}
	}

	// FacePositionZ 之前从不写入；0 = 保持原样。
	if pz := Clamp(f.PositionZAmp, 0, 5); pz > 0 {
		far := 0.5 * (math.Abs(Clamp(tx, -1, 1)) + math.Abs(Clamp(ty, -1, 1)))
		pose["FacePositionZ"] += far * pz * fw
	}

	pose["FacePositionX"] += Clamp(ex, -1, 1) * f.BodyOffset * fw
	pose["FacePositionY"] += Clamp(ey, -1, 1) * f.BodyOffset * 0.35 * fw
	pose["BodyAngleX"] += bodyX * fw
	pose["BodyAngleY"] += bodyY * fw
	pose["BodyAngleZ"] += tilt * 0.20 * fw

	for _, k := range params.Order {
		r := params.Ranges[k]
		pose[k] = Clamp(pose[k], r.Lo, r.Hi)
	}

	// ---- 模型安全限幅（修复 Y 轴拉长 / 莫名张嘴）----
	// VTS tracking 参数的上限 ≠ 模型 Param* 的设计上限：本机实测
	// FaceAngleY 会被 ×1.5 映射到 ParamAngleY(±30)，FaceAngleZ ×1.2，
	// 且 FacePositionY 过大会联动 ParamMouthOpenY。
	if sc.Enabled {
		pose["FaceAngleY"] = Clamp(pose["FaceAngleY"], -sc.FaceAngleY, sc.FaceAngleY)
		pose["FaceAngleZ"] = Clamp(pose["FaceAngleZ"], -sc.FaceAngleZ, sc.FaceAngleZ)
		pose["FacePositionY"] = Clamp(pose["FacePositionY"], -sc.FacePositionY, sc.FacePositionY)
		for _, k := range []string{"BodyAngleX", "BodyAngleY", "BodyAngleZ"} {
			pose[k] = Clamp(pose[k], -sc.BodyAngle, sc.BodyAngle)
		}
	}

	layers := idle.LastLayers()
	if layers == nil {
		layers = map[string]float64{}
	}
	if beat != nil {
		layers["beat"] = math.Max(math.Abs(dy), math.Abs(dz))
	} else {
		layers["beat"] = 0
	}
	layers["follow"] = math.Max(math.Abs(headX), math.Abs(headY)) * fw

	info := Info{
		Layers:       layers,
		Mouse:        fmt.Sprintf("%d, %d", int(tracker.X), int(tracker.Y)),
		Normalized:   fmt.Sprintf("%.2f, %.2f", tx, ty),
		Angle:        fmt.Sprintf("X %.1f° · Y %.1f°", pose["FaceAngleX"], pose["FaceAngleY"]),
		Following:    moving,
		FollowWeight: followW,
		RawWeight:    rawW,
		Action:       actionName,
		Curve:        fmt.Sprintf("%s ×%.2f", cfg.Idle.Profile, cfg.Idle.CurveStrength),
		InputMode:    "位置",
		InputDiag:    diag,
	}
	blendVerb := "淡出"
	if moving {
		blendVerb = "淡入"
	}
	info.Blend = fmt.Sprintf("%.2f（%s）", followW, blendVerb)
	if v, ok := diag["mode"].(string); ok && v != "" {
		info.InputMode = v
	}
	return pose, info
}

func asF(v any) float64 {
	switch t := v.(type) {
	case float64:
		return t
	case float32:
		return float64(t)
	case int:
		return float64(t)
	case int64:
		return float64(t)
	}
	return 0
}

func asB(v any) bool {
	switch t := v.(type) {
	case bool:
		return t
	case float64:
		return t != 0
	}
	return false
}
