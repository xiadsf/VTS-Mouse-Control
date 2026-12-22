package motion

import (
	"math"

	"vtsmc/internal/config"
	"vtsmc/internal/params"
)

// headAxis 是 HEAD_AXES 的集合形态（main.py 第 1479 行）。
// 直接由 params.HeadAxes 构建，避免第二份字面量走样。
var headAxis = func() map[string]bool {
	m := make(map[string]bool, len(params.HeadAxes))
	for _, k := range params.HeadAxes {
		m[k] = true
	}
	return m
}()

// clampF 对应 main.py 的 clamp(v, lo, hi) = max(lo, min(hi, v))。
func clampF(v, lo, hi float64) float64 {
	return math.Max(lo, math.Min(hi, v))
}

// CurveHeadPose 对应 main.py 的 curve_head_pose：AIRI MAGIC 曲线 → 头部角增量
// （FaceAngleX/Y/Z）。
//
// 拆分的理由（原文注释）：跟随是「看哪里」的唯一权威，跟随时头部要让权给鼠标，
// 而眼神开合、嘴、身体、位移分量应当照常播放 —— 否则模型一被跟随就「死」了。
//
//	f = cfg["follow"]，m = cfg["motion"]，ax/ay = 跟随角度范围的一半
//	FaceAngleX = headX*ax + eyeX*eye_lead*0.5
//	FaceAngleY = headY*ay + eyeY*eye_lead*0.5
//	FaceAngleZ = headZ*tilt_amp*0.6
func CurveHeadPose(frame map[string]float64, cfg config.Config) map[string]float64 {
	f := cfg.Follow
	m := cfg.Motion
	ax := (f.XMax - f.XMin) / 2.0
	ay := (f.YMax - f.YMin) / 2.0
	p := make(map[string]float64, len(params.HeadAxes))
	add := func(k string, v float64) { p[k] += v }
	add("FaceAngleX", frame["headX"]*ax+frame["eyeX"]*m.EyeLead*0.5)
	add("FaceAngleY", frame["headY"]*ay+frame["eyeY"]*m.EyeLead*0.5)
	add("FaceAngleZ", frame["headZ"]*m.TiltAmp*0.6)
	return p
}

// CurveFacePose 对应 main.py 的 curve_face_pose：曲线 → 非头部增量
// （身体 / 位移 / 眼开合 / 嘴）。
//
//	BodyAngleX/Y = bodyX*ax*0.35 / bodyY*ay*0.35，BodyAngleZ = bodyZ*tilt_amp*0.3
//	FacePositionX/Y = offsetX*body_offset / offsetY*body_offset
//	EyeOpenLeft/Right = -eyeSquint*0.35
//	MouthOpen = mouthOpen*0.7，MouthSmile = max(0, mouthForm)*0.5，MouthX = mouthForm*0.5
func CurveFacePose(frame map[string]float64, cfg config.Config) map[string]float64 {
	f := cfg.Follow
	m := cfg.Motion
	ax := (f.XMax - f.XMin) / 2.0
	ay := (f.YMax - f.YMin) / 2.0
	p := make(map[string]float64, 10)
	add := func(k string, v float64) { p[k] += v }
	add("BodyAngleX", frame["bodyX"]*ax*0.35)
	add("BodyAngleY", frame["bodyY"]*ay*0.35)
	add("BodyAngleZ", frame["bodyZ"]*m.TiltAmp*0.3)
	add("FacePositionX", frame["offsetX"]*f.BodyOffset)
	add("FacePositionY", frame["offsetY"]*f.BodyOffset)
	add("EyeOpenLeft", -frame["eyeSquint"]*0.35)
	add("EyeOpenRight", -frame["eyeSquint"]*0.35)
	add("MouthOpen", frame["mouthOpen"]*0.7)
	add("MouthSmile", math.Max(0.0, frame["mouthForm"])*0.5)
	add("MouthX", frame["mouthForm"]*0.5)
	return p
}

// CurveToPose 对应 main.py 的 curve_to_pose：头 + 非头部合并（旧接口保留）。
func CurveToPose(frame map[string]float64, cfg config.Config) map[string]float64 {
	p := CurveHeadPose(frame, cfg)
	for k, v := range CurveFacePose(frame, cfg) {
		p[k] += v
	}
	return p
}

// CubismEase 复刻 AIRI 内 CubismMath.getEasingSine：0.5 - 0.5*cos(pi*x)，x 夹到 [0,1]。
//
// 两端导数为 0，所以动作进入/退出时不会出现折角 —— 这正是线性淡入淡出抽搐的原因。
func CubismEase(x float64) float64 {
	return 0.5 - 0.5*math.Cos(math.Pi*clampF(x, 0.0, 1.0))
}

// CubismFadeWeight 复刻 AIRI 内 ACubismMotion.updateParameters 的
// fadeWeight = weight * fadeIn * fadeOut：
//
//	fadeIn  = easeSine((t - tStart) / fadeInSeconds)
//	fadeOut = easeSine((tEnd - t) / fadeOutSeconds)
//
// 关键：淡出在动作结束前 fade_ms 就开始，因此动作结束时权重已为 0，
// 不会像旧实现那样硬切到 None 造成一帧跳变。
func CubismFadeWeight(tMs, durMs, fadeMs float64) float64 {
	if fadeMs <= 0 {
		return 1.0
	}
	fadeIn := CubismEase(tMs / fadeMs)
	fadeOut := CubismEase((durMs - tMs) / fadeMs)
	return fadeIn * fadeOut
}

// BlinkEnv 对应 main.py 的 blink_env：闭眼快、睁眼慢，两端用 Cubism easeSine
// 平滑，避免开合瞬间的折角。
//
// 单次：u<=0 或 u>=1 → 0；u<0.22 → ease(u/0.22)；u<0.42 → 1；否则 ease((1-u)/0.58)。
// 双眨：把整条包络压到 0.48 倍时长、第二条从 0.52 开始，取两者较大值。
func BlinkEnv(t float64, double bool) float64 {
	one := func(u float64) float64 {
		if u <= 0.0 || u >= 1.0 {
			return 0.0
		}
		if u < 0.22 {
			return CubismEase(u / 0.22)
		}
		if u < 0.42 {
			return 1.0
		}
		return CubismEase((1.0 - u) / 0.58)
	}
	if !double {
		return one(t)
	}
	if t > 0.52 {
		return math.Max(one(t/0.48), one((t-0.52)/0.48))
	}
	return one(t / 0.48)
}
