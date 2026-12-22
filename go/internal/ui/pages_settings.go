package ui

import (
	"github.com/egoist/mygo/ui"

	s "github.com/egoist/mygo/style"

	"vtsmc/internal/params"
)

// settingsFields 是「基础设置」页的全部配置项。
func settingsFields() []spec {
	return []spec{
		// VTube Studio 连接
		{key: "connection.host", label: "主机", hint: "VTube Studio WebSocket 地址", kind: kindText, placeholder: "127.0.0.1",
			strGet: func(c *C) string { return c.Connection.Host }, strSet: func(c *C, v string) {
				if v == "" {
					v = "127.0.0.1"
				}
				c.Connection.Host = v
			}},
		{key: "connection.port", label: "API 端口", hint: "改后点总览页的「一键重启引擎」", kind: kindNumber, lo: 1, hi: 65535, step: 1, integer: true,
			numGet: func(c *C) float64 { return float64(c.Connection.Port) }, numSet: func(c *C, v float64) { c.Connection.Port = int(v) }},
		{key: "connection.auto_start", label: "启动时自动连接并注入", hint: "关闭后需手动点「一键重启引擎」", kind: kindToggle,
			boolGet: func(c *C) bool { return c.Connection.AutoStart }, boolSet: func(c *C, v bool) { c.Connection.AutoStart = v }},

		// 引擎
		{key: "engine.tick_hz", label: "引擎帧率（Hz）", hint: "注入循环的运行频率，默认 60", kind: kindNumber, lo: 10, hi: 144, step: 1, unit: "Hz", integer: true,
			numGet: func(c *C) float64 { return float64(c.Engine.TickHz) }, numSet: func(c *C, v float64) { c.Engine.TickHz = int(v) }},

		// AIRI 焦点偏置 focus-bias
		{key: "focus.enabled", label: "启用 AIRI 焦点偏置", hint: "头与身分担转向目标，眼睛补足剩余", kind: kindToggle,
			boolGet: func(c *C) bool { return c.Focus.Enabled }, boolSet: func(c *C, v bool) { c.Focus.Enabled = v }},
		{key: "focus.head_gain", label: "头部转向比例", hint: "AIRI 默认 0.55", kind: kindSlider, lo: 0, hi: 1, step: 0.01,
			numGet: func(c *C) float64 { return c.Focus.HeadGain }, numSet: func(c *C, v float64) { c.Focus.HeadGain = v }},
		{key: "focus.body_gain", label: "身体转向比例", hint: "AIRI 默认 0.15", kind: kindSlider, lo: 0, hi: 1, step: 0.01,
			numGet: func(c *C) float64 { return c.Focus.BodyGain }, numSet: func(c *C, v float64) { c.Focus.BodyGain = v }},
		{key: "focus.body_to_head", label: "身体→头部换算", hint: "AIRI 10°/30° = 0.333", kind: kindSlider, lo: 0.05, hi: 1, step: 0.01,
			numGet: func(c *C) float64 { return c.Focus.BodyToHead }, numSet: func(c *C, v float64) { c.Focus.BodyToHead = v }},
		{key: "focus.follow_s", label: "目标平滑（秒）", hint: "AIRI followSeconds 0.12", kind: kindSlider, lo: 0.01, hi: 2, step: 0.01, unit: "秒",
			numGet: func(c *C) float64 { return c.Focus.FollowS }, numSet: func(c *C, v float64) { c.Focus.FollowS = v }},
		{key: "focus.eye_compensation", label: "眼睛补足强度", hint: "VTS 无独立眼球参数，补足量映射到额外头部角度", kind: kindSlider, lo: 0, hi: 2, step: 0.05,
			numGet: func(c *C) float64 { return c.Focus.EyeCompensation }, numSet: func(c *C, v float64) { c.Focus.EyeCompensation = v }},
		{key: "focus.view_target", label: "视线锁定", hint: "跟随时把底盘头部的残余摆动从最终角度里抵消，视线钉在鼠标上", kind: kindToggle,
			boolGet: func(c *C) bool { return c.Focus.ViewTarget }, boolSet: func(c *C, v bool) { c.Focus.ViewTarget = v }},
		{key: "focus.view_target_counter", label: "锁定强度", hint: "1.0 = 完全锁定；0 = 不抵消", kind: kindSlider, lo: 0, hi: 1, step: 0.05,
			numGet: func(c *C) float64 { return c.Focus.ViewTargetCounter }, numSet: func(c *C, v float64) { c.Focus.ViewTargetCounter = v }},

		// AIRI 弹簧跟随
		{key: "spring.enabled", label: "启用弹簧跟随", hint: "关闭即回到指数平滑", kind: kindToggle,
			boolGet: func(c *C) bool { return c.Spring.Enabled }, boolSet: func(c *C, v bool) { c.Spring.Enabled = v }},
		{key: "spring.follow", label: "刚度 follow", hint: "AIRI 默认 1.0，越大越跟手", kind: kindSlider, lo: 0, hi: 2, step: 0.05,
			numGet: func(c *C) float64 { return c.Spring.Follow }, numSet: func(c *C, v float64) { c.Spring.Follow = v }},
		{key: "spring.inertia", label: "惯性 inertia", hint: "AIRI 默认 0.6，越大越飘", kind: kindSlider, lo: 0, hi: 1, step: 0.05,
			numGet: func(c *C) float64 { return c.Spring.Inertia }, numSet: func(c *C, v float64) { c.Spring.Inertia = v }},

		// AIRI 节拍同步
		{key: "beat.enabled", label: "启用节拍律动", hint: "默认关闭，开启后模型按 BPM 轻摆", kind: kindToggle,
			boolGet: func(c *C) bool { return c.Beat.Enabled }, boolSet: func(c *C, v bool) { c.Beat.Enabled = v }},
		{key: "beat.style", label: "节拍风格", hint: "AIRI 默认 punchy-v", kind: kindChoice,
			options: []option{{"punchy-v", "punchy-v 强 V 字摆动"}, {"balanced-v", "balanced-v 均衡 V 字"}, {"swing-lr", "swing-lr 左右摆荡"}, {"sway-sine", "sway-sine 正弦摇曳"}},
			strGet:  func(c *C) string { return c.Beat.Style }, strSet: func(c *C, v string) { c.Beat.Style = v }},
		{key: "beat.bpm", label: "BPM", hint: "定时脉冲频率", kind: kindNumber, lo: 30, hi: 240, step: 5,
			numGet: func(c *C) float64 { return c.Beat.BPM }, numSet: func(c *C, v float64) { c.Beat.BPM = v }},
		{key: "beat.auto_shift", label: "按 BPM 自动切风格", hint: "AIRI：<120 → swing-lr，<180 → balanced-v，否则 punchy-v", kind: kindToggle,
			boolGet: func(c *C) bool { return c.Beat.AutoShift }, boolSet: func(c *C, v bool) { c.Beat.AutoShift = v }},
		{key: "beat.strength", label: "节拍强度", hint: "1.0 = AIRI 原始幅度", kind: kindSlider, lo: 0, hi: 2, step: 0.05,
			numGet: func(c *C) float64 { return c.Beat.Strength }, numSet: func(c *C, v float64) { c.Beat.Strength = v }},
		{key: "beat.release_ms", label: "节拍释放（ms）", hint: "一次节拍从峰值回落到静止的时长", kind: kindNumber, lo: 200, hi: 6000, step: 50, unit: "ms", integer: true,
			numGet: func(c *C) float64 { return float64(c.Beat.ReleaseMs) }, numSet: func(c *C, v float64) { c.Beat.ReleaseMs = int(v) }},

		// 跟随叠加混合 blend
		{key: "blend.enter_s", label: "进入跟随淡入时长（秒）", hint: "默认 0.85s，越大越柔和", kind: kindSlider, lo: 0.05, hi: 4, step: 0.05, unit: "秒",
			numGet: func(c *C) float64 { return c.Blend.EnterS }, numSet: func(c *C, v float64) { c.Blend.EnterS = v }},
		{key: "blend.exit_s", label: "退出跟随淡出时长（秒）", hint: "默认 1.40s，越大越柔和", kind: kindSlider, lo: 0.05, hi: 4, step: 0.05, unit: "秒",
			numGet: func(c *C) float64 { return c.Blend.ExitS }, numSet: func(c *C, v float64) { c.Blend.ExitS = v }},
		{key: "blend.curve_while_follow", label: "跟随时 MAGIC 曲线保留", hint: "默认 0.85（动作底盘不中断）", kind: kindSlider, lo: 0, hi: 1.5, step: 0.05,
			numGet: func(c *C) float64 { return c.Blend.CurveWhileFollow }, numSet: func(c *C, v float64) { c.Blend.CurveWhileFollow = v }},
		{key: "blend.action_while_follow", label: "跟随时随机动作保留", hint: "默认 0.70", kind: kindSlider, lo: 0, hi: 1.5, step: 0.05,
			numGet: func(c *C) float64 { return c.Blend.ActionWhileFollow }, numSet: func(c *C, v float64) { c.Blend.ActionWhileFollow = v }},
		{key: "blend.follow_gain", label: "跟随叠加层强度", hint: "默认 1.00", kind: kindSlider, lo: 0, hi: 2, step: 0.05,
			numGet: func(c *C) float64 { return c.Blend.FollowGain }, numSet: func(c *C, v float64) { c.Blend.FollowGain = v }},

		// 模型安全限幅
		{key: "safe.enabled", label: "启用安全限幅", hint: "关闭后仅按 VTS 参数范围裁剪（可能再次拉长）", kind: kindToggle,
			boolGet: func(c *C) bool { return c.Safe.Enabled }, boolSet: func(c *C, v bool) { c.Safe.Enabled = v }},
		{key: "safe.face_angle_y", label: "Y 轴角度上限（度）", hint: "默认 18，模型限 30/1.5 = 20", kind: kindNumber, lo: 1, hi: 90, step: 0.5, unit: "度",
			numGet: func(c *C) float64 { return c.Safe.FaceAngleY }, numSet: func(c *C, v float64) { c.Safe.FaceAngleY = v }},
		{key: "safe.face_angle_z", label: "Z 轴角度上限（度）", hint: "默认 25，模型限 30/1.2 = 25", kind: kindNumber, lo: 1, hi: 90, step: 0.5, unit: "度",
			numGet: func(c *C) float64 { return c.Safe.FaceAngleZ }, numSet: func(c *C, v float64) { c.Safe.FaceAngleZ = v }},
		{key: "safe.body_angle", label: "身体角度上限", hint: "ParamBodyAngle* 设计 ±10", kind: kindNumber, lo: 1, hi: 50, step: 0.5,
			numGet: func(c *C) float64 { return c.Safe.BodyAngle }, numSet: func(c *C, v float64) { c.Safe.BodyAngle = v }},
		{key: "safe.face_position_y", label: "面部 Y 位移上限", hint: "超过 10 会误触发张嘴", kind: kindNumber, lo: 1, hi: 15, step: 0.5,
			numGet: func(c *C) float64 { return c.Safe.FacePositionY }, numSet: func(c *C, v float64) { c.Safe.FacePositionY = v }},

		// 表情通道
		{key: "emotion.channel", label: "通道", hint: "必须先「从 VTS 读取」，才知道当前模型有哪些表情 / 热键", kind: kindChoice,
			options: []option{{"params", "参数近似（默认）"}, {"expression", "模型自带表情 .exp3"}, {"hotkey", "模型热键（ToggleExpression）"}},
			strGet:  func(c *C) string { return c.Emotion.Channel }, strSet: func(c *C, v string) { c.Emotion.Channel = v }},
		{key: "emotion.release_on_end", label: "结束时释放表情", hint: "关闭会导致表情一直留在模型上（只有切换情绪时才被替换）", kind: kindToggle,
			boolGet: func(c *C) bool { return c.Emotion.ReleaseOnEnd }, boolSet: func(c *C, v bool) { c.Emotion.ReleaseOnEnd = v }},

		// AIRI 微动作参数
		{key: "motion.saccade_min_ms", label: "扫视最短（ms）", hint: "gaze.ts 扫视间隔", kind: kindNumber, lo: 50, hi: 10000, step: 50, unit: "ms", integer: true,
			numGet: func(c *C) float64 { return float64(c.Motion.SaccadeMinMs) }, numSet: func(c *C, v float64) { c.Motion.SaccadeMinMs = int(v) }},
		{key: "motion.saccade_max_ms", label: "扫视最长（ms）", hint: "gaze.ts 扫视间隔", kind: kindNumber, lo: 50, hi: 10000, step: 50, unit: "ms", integer: true,
			numGet: func(c *C) float64 { return float64(c.Motion.SaccadeMaxMs) }, numSet: func(c *C, v float64) { c.Motion.SaccadeMaxMs = int(v) }},
		{key: "motion.saccade_range", label: "扫视幅度", hint: "AIRI 默认 0.4", kind: kindNumber, lo: 0, hi: 1, step: 0.05,
			numGet: func(c *C) float64 { return c.Motion.SaccadeRange }, numSet: func(c *C, v float64) { c.Motion.SaccadeRange = v }},
		{key: "motion.saccade_smoothing", label: "扫视平滑", hint: "越大越迟钝", kind: kindNumber, lo: 0.5, hi: 40, step: 0.5,
			numGet: func(c *C) float64 { return c.Motion.SaccadeSmoothing }, numSet: func(c *C, v float64) { c.Motion.SaccadeSmoothing = v }},
		{key: "motion.breath_period", label: "呼吸周期（秒）", hint: "CubismBreath 周期", kind: kindNumber, lo: 0.5, hi: 20, step: 0.1, unit: "秒",
			numGet: func(c *C) float64 { return c.Motion.BreathPeriod }, numSet: func(c *C, v float64) { c.Motion.BreathPeriod = v }},
		{key: "motion.breath_amp", label: "呼吸振幅（度）", hint: "CubismBreath 幅度", kind: kindNumber, lo: 0, hi: 15, step: 0.1, unit: "度",
			numGet: func(c *C) float64 { return c.Motion.BreathAmp }, numSet: func(c *C, v float64) { c.Motion.BreathAmp = v }},
		{key: "motion.blink_enabled", label: "启用自然眨眼", hint: "复刻 Cubism EyeBlink 的随机眨眼", kind: kindToggle,
			boolGet: func(c *C) bool { return c.Motion.BlinkEnabled }, boolSet: func(c *C, v bool) { c.Motion.BlinkEnabled = v }},
		{key: "motion.blink_min_ms", label: "眨眼最短（ms）", hint: "两次眨眼的间隔下限", kind: kindNumber, lo: 200, hi: 30000, step: 100, unit: "ms", integer: true,
			numGet: func(c *C) float64 { return float64(c.Motion.BlinkMinMs) }, numSet: func(c *C, v float64) { c.Motion.BlinkMinMs = int(v) }},
		{key: "motion.blink_max_ms", label: "眨眼最长（ms）", hint: "两次眨眼的间隔上限", kind: kindNumber, lo: 200, hi: 30000, step: 100, unit: "ms", integer: true,
			numGet: func(c *C) float64 { return float64(c.Motion.BlinkMaxMs) }, numSet: func(c *C, v float64) { c.Motion.BlinkMaxMs = int(v) }},
		{key: "motion.blink_duration_ms", label: "眨眼时长（ms）", hint: "闭眼到睁眼的时长", kind: kindNumber, lo: 60, hi: 1200, step: 10, unit: "ms", integer: true,
			numGet: func(c *C) float64 { return float64(c.Motion.BlinkDurationMs) }, numSet: func(c *C, v float64) { c.Motion.BlinkDurationMs = int(v) }},
		{key: "motion.double_blink_chance", label: "连眨概率", hint: "0 = 不连眨，1 = 每次连眨", kind: kindSlider, lo: 0, hi: 1, step: 0.02,
			numGet: func(c *C) float64 { return c.Motion.DoubleBlinkChance }, numSet: func(c *C, v float64) { c.Motion.DoubleBlinkChance = v }},
		{key: "motion.eye_open_neutral", label: "眼睛默认开合值", hint: "0.52 ≈ 完全睁开", kind: kindNumber, lo: 0, hi: 1, step: 0.01,
			numGet: func(c *C) float64 { return c.Motion.EyeOpenNeutral }, numSet: func(c *C, v float64) { c.Motion.EyeOpenNeutral = v }},
		{key: "motion.eye_lead", label: "眼球引导强度（度）", hint: "眼睛比头多转的部分", kind: kindNumber, lo: 0, hi: 20, step: 0.5, unit: "度",
			numGet: func(c *C) float64 { return c.Motion.EyeLead }, numSet: func(c *C, v float64) { c.Motion.EyeLead = v }},
		{key: "motion.tilt_amp", label: "歪头幅度（度）", hint: "headZ 的随机摆动幅度", kind: kindNumber, lo: 0, hi: 45, step: 0.5, unit: "度",
			numGet: func(c *C) float64 { return c.Motion.TiltAmp }, numSet: func(c *C, v float64) { c.Motion.TiltAmp = v }},
	}
}

func (a *App) settingsSections() []section {
	return []section{
		{
			title: "① VTube Studio 连接",
			sub:   "VTS 只接受本机 WebSocket 连接；首次连接需要在 VTS 弹窗里点「允许」。",
			keys:  []string{"connection.host", "connection.port", "connection.auto_start"},
			extra: func() {
				ui.Divider()
				kvRow("配置文件", a.st.Paths().ConfigPath)
				kvRow("数据目录", a.st.Paths().DataDir)
			},
		},
		{
			title: "② 引擎",
			sub:   "注入循环的运行频率。帧率越高越跟手，也越吃 CPU。",
			keys:  []string{"engine.tick_hz"},
		},
		{
			title: "③ AIRI 焦点偏置 focus-bias",
			sub:   "复刻 stage-ui-live2d 的 focus-bias.ts：头与身分担转向目标，眼睛补足剩余使视线落在目标上；另有「视线锁定」把跟随与底盘的争夺收敛成一条规则 —— 看哪里由鼠标决定。",
			keys: []string{
				"focus.enabled", "focus.head_gain", "focus.body_gain", "focus.body_to_head",
				"focus.follow_s", "focus.eye_compensation", "focus.view_target", "focus.view_target_counter",
			},
			note: "跟随时底盘头部实际保留的比例 = (1 − 跟随让权 × fw) × (1 − 锁定强度 × fw)，fw 是当前跟随层强度（含叠加层强度）。",
		},
		{
			title: "④ AIRI 弹簧跟随 motion-control-spring",
			sub:   "复刻 AIRI 的二阶弹簧：k = 30 + follow × 190，m = .75 + inertia × 2.25；inertia 越大越欠阻尼、允许轻微过冲；关闭则用指数平滑。",
			keys:  []string{"spring.enabled", "spring.follow", "spring.inertia"},
		},
		{
			title: "⑤ AIRI 节拍同步 beat-sync",
			sub:   "复刻 AIRI 的 4 种节拍风格，按 BPM 生成定时脉冲；本插件无音频输入，关闭则不产生节拍律动。",
			keys:  []string{"beat.enabled", "beat.style", "beat.bpm", "beat.auto_shift", "beat.strength", "beat.release_ms"},
		},
		{
			title: "⑥ 跟随叠加混合 blend",
			sub:   "鼠标跟随是叠加在随机动作之上的一层：移动鼠标时淡入、静止后淡出，随机动作始终播放。数值越大过渡越柔和。",
			keys:  []string{"blend.enter_s", "blend.exit_s", "blend.curve_while_follow", "blend.action_while_follow", "blend.follow_gain"},
		},
		{
			title: "⑦ 模型安全限幅",
			sub:   "VTS 会把 tracking 参数放大后映射到模型 Param*（本机实测 FaceAngleY ×1.5 → ParamAngleY ±30）。多图层叠加时若冲到 VTS 参数上限，模型会越界外插，表现为沿 Y 轴拉长 / 莫名张嘴。",
			keys:  []string{"safe.enabled", "safe.face_angle_y", "safe.face_angle_z", "safe.body_angle", "safe.face_position_y"},
			extra: func() { a.calibrateBlock() },
		},
		{
			title: "⑧ 表情通道",
			sub:   "VTS 允许插件触发模型自带的热键与 .exp3.json 表情 —— 比用 18 个 tracking 参数硬凑 9 种情绪更接近作者原意。",
			keys:  []string{"emotion.channel", "emotion.release_on_end"},
			note:  "表达式映射表（emotion.expression_map）本次 Go 版未做编辑界面，配置里的既有映射会原样保留。",
		},
		{
			title: "⑨ AIRI 微动作参数",
			sub:   "对应 gaze.ts 扫视常量、CubismBreath 呼吸、Cubism EyeBlink 眨眼。",
			keys: []string{
				"motion.saccade_min_ms", "motion.saccade_max_ms", "motion.saccade_range", "motion.saccade_smoothing",
				"motion.breath_period", "motion.breath_amp", "motion.blink_enabled", "motion.blink_min_ms",
				"motion.blink_max_ms", "motion.blink_duration_ms", "motion.double_blink_chance",
				"motion.eye_open_neutral", "motion.eye_lead", "motion.tilt_amp",
			},
		},
		{
			title: "⑩ 注入参数表（只读）",
			sub:   "VTS 内置 tracking 参数 → 模型 Live2D 参数（VTS 自动映射）。",
			extra: func() { a.paramTable() },
		},
	}
}

// paramTable 是只读的参数说明表（params.InfoRows）。
func (a *App) paramTable() {
	for _, row := range params.InfoRows {
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(8)).Children(func() {
			ui.Text(row.Name).Style(s.Of(s.FontSize(12), s.Width(180), s.NoShrink(true)))
			ui.Text(row.Use).Style(s.Of(s.FontSize(12), s.Grow(1), s.MinWidth(0)))
			ui.Text(row.Range).Style(s.Of(hintStyle, s.Width(150), s.TextAlign(s.End), s.NoShrink(true)))
		})
	}
}
