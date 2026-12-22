package motion

import (
	"math"
	"strings"

	"vtsmc/internal/catalog"
	"vtsmc/internal/config"
)

// GesturePose 对应 main.py 的 gesture_pose：返回动作在进度 t∈[0,1] 的**形态**
// （不含起止包络）。
//
// profile 由 IdleEngine 在动作开始时选定（VAR 片段从 profile_pool 随机挑）。
// native=true：该情绪已交由 VTS 原生表情 / 热键播放，这里不再输出 tracking
// 参数（否则会和模型自带表情叠加，嘴和眉被写两遍）。
//
// 曲线类动作的取帧与 Python 一致：
//
//	fr = bank.sample(profile or ACTION_BY_ID[aid]["profile"],
//	                 offset_ms + t * 9000.0 * cfg.idle.curve_speed)
//	再乘 1.1 叠加 curve_to_pose 的结果
//
// 情绪分支的注释保留原文结论：AIRI 用 .exp3.json / motion group 播放表情，VTS
// 插件只能写 18 个 tracking 参数，这里用 MouthSmile/MouthX/MouthOpen/Brow*/
// EyeOpen*/CheekPuff/FaceAngleZ/FaceAngleY 做行为级近似。
func GesturePose(aid string, t float64, cfg config.Config, bank *Bank, offsetMs float64, profile string, native bool) map[string]float64 {
	if native && strings.HasPrefix(aid, "emotion-") {
		return map[string]float64{}
	}
	m := cfg.Motion
	f := cfg.Follow
	ax := (f.XMax - f.XMin) / 2.0
	ay := (f.YMax - f.YMin) / 2.0
	p := make(map[string]float64, 10)
	add := func(k string, v float64) { p[k] += v }

	switch aid {
	case "airi-idle-calm", "airi-speaking-excited", "airi-var-clip":
		prof := profile
		if prof == "" {
			// profile 为空时回落到动作目录里的固定档位（var-clip 没有该键，仍为空）
			if meta, ok := catalog.ByID[aid]; ok {
				prof = meta.Profile
			}
		}
		fr := bank.Sample(prof, offsetMs+t*9000.0*cfg.Idle.CurveSpeed)
		if fr != nil {
			for k, v := range CurveToPose(fr, cfg) {
				add(k, v*1.1)
			}
		}
	case "airi-saccade":
		add("FaceAngleX", math.Sin(math.Pi*t)*ax*0.28)
		add("FaceAngleY", math.Sin(math.Pi*t*1.3)*ay*0.12)
	case "airi-blink":
		c := BlinkEnv(t, false)
		add("EyeOpenLeft", -m.EyeOpenNeutral*c)
		add("EyeOpenRight", -m.EyeOpenNeutral*c)
	case "airi-double-blink":
		c := BlinkEnv(t, true)
		add("EyeOpenLeft", -m.EyeOpenNeutral*c)
		add("EyeOpenRight", -m.EyeOpenNeutral*c)
		add("BrowLeftY", 0.12*c)
		add("BrowRightY", 0.12*c)
	case "airi-breath":
		add("FaceAngleY", math.Sin(math.Pi*t)*m.BreathAmp*1.4)
		add("BodyAngleY", math.Sin(math.Pi*t)*m.BreathAmp*0.6)
		add("FacePositionY", math.Sin(math.Pi*t)*m.BreathAmp*0.12)
	case "airi-head-nod":
		add("FaceAngleY", math.Sin(2*math.Pi*t)*ay*0.16)
		add("BodyAngleY", math.Sin(2*math.Pi*t)*ay*0.05)
	case "airi-head-shake":
		add("FaceAngleX", math.Sin(2*math.Pi*t)*ax*0.20)
		add("FaceAngleZ", math.Sin(2*math.Pi*t)*m.TiltAmp*0.12)
	case "airi-head-tilt":
		add("FaceAngleZ", math.Sin(math.Pi*t)*m.TiltAmp*0.85)
		add("FaceAngleX", math.Sin(math.Pi*t)*ax*0.07)
	case "airi-look-around":
		add("FaceAngleX", math.Sin(2*math.Pi*t)*ax*0.34)
		add("EyeOpenLeft", 0.05*math.Sin(math.Pi*t))
		add("EyeOpenRight", 0.05*math.Sin(math.Pi*t))
	case "airi-brow-raise":
		add("BrowLeftY", 0.45)
		add("BrowRightY", 0.45)
		add("EyeOpenLeft", 0.08)
		add("EyeOpenRight", 0.08)
	case "airi-soft-smile":
		add("MouthSmile", 0.55)
		add("MouthX", 0.18)
		add("CheekPuff", 0.10)
		add("EyeOpenLeft", -0.06)
		add("EyeOpenRight", -0.06)
	case "airi-yawn":
		add("MouthOpen", 0.80)
		add("MouthX", -0.15)
		add("EyeOpenLeft", -0.30)
		add("EyeOpenRight", -0.30)
		add("FaceAngleY", -ay*0.12)
		add("BodyAngleY", -ay*0.04)
	case "airi-cheek-puff":
		add("CheekPuff", 0.7)
		add("MouthX", 0.12)
	case "airi-tongue":
		add("TongueOut", 0.55*math.Sin(math.Pi*t))
		add("MouthOpen", 0.18*math.Sin(math.Pi*t))
		add("MouthSmile", 0.10)
	// ---- AIRI Emotion → VTS tracking 参数（第一批移植）----
	case "emotion-happy":
		add("MouthSmile", 0.65)
		add("MouthX", 0.20)
		add("BrowLeftY", 0.16)
		add("BrowRightY", 0.16)
		add("EyeOpenLeft", -0.10)
		add("EyeOpenRight", -0.10)
		add("CheekPuff", 0.12)
	case "emotion-sad":
		add("MouthX", -0.35)
		add("BrowLeftY", -0.28)
		add("BrowRightY", -0.28)
		add("EyeOpenLeft", -0.16)
		add("EyeOpenRight", -0.16)
		add("FaceAngleY", ay*0.10)
	case "emotion-angry":
		add("BrowLeftY", -0.42)
		add("BrowRightY", -0.42)
		add("EyeOpenLeft", -0.22)
		add("EyeOpenRight", -0.22)
		add("MouthX", -0.22)
		add("FaceAngleY", -ay*0.06)
	case "emotion-think":
		add("BrowLeftY", 0.30)
		add("BrowRightY", -0.10)
		add("EyeOpenLeft", -0.10)
		add("EyeOpenRight", -0.14)
		add("MouthX", 0.12)
		add("FaceAngleZ", m.TiltAmp*0.22)
	case "emotion-surprise":
		add("EyeOpenLeft", 0.22)
		add("EyeOpenRight", 0.22)
		add("MouthOpen", 0.38)
		add("BrowLeftY", 0.38)
		add("BrowRightY", 0.38)
	case "emotion-question":
		add("BrowLeftY", 0.36)
		add("BrowRightY", -0.14)
		add("FaceAngleZ", m.TiltAmp*0.30)
		add("EyeOpenLeft", 0.08)
	case "emotion-neutral":
		add("MouthSmile", 0.05)
		add("BrowLeftY", 0.02)
		add("BrowRightY", 0.02)
	case "emotion-curious":
		add("EyeOpenLeft", 0.14)
		add("EyeOpenRight", 0.14)
		add("FaceAngleZ", m.TiltAmp*0.24)
		add("MouthSmile", 0.18)
	case "emotion-awkward":
		add("EyeOpenLeft", -0.16)
		add("EyeOpenRight", -0.16)
		add("MouthX", 0.22)
		add("FaceAngleY", ay*0.07)
		add("CheekPuff", 0.10)
	}
	return p
}
