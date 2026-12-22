package ui

// gameFields 是「全屏游戏」页的全部配置项。
func gameFields() []spec {
	return []spec{
		// ① 切换策略
		{key: "game.enabled", label: "启用全屏自动切换", hint: "关闭后始终使用鼠标绝对位置跟随", kind: kindToggle,
			boolGet: func(c *C) bool { return c.Game.Enabled }, boolSet: func(c *C, v bool) { c.Game.Enabled = v }},
		{key: "game.mode", label: "输入模式", hint: "诊断或特殊游戏可手动强制", kind: kindChoice,
			options: []option{{"auto", "自动（推荐）"}, {"position", "强制位置模式"}, {"accel", "强制加速度模式"}},
			strGet:  func(c *C) string { return c.Game.Mode }, strSet: func(c *C, v string) { c.Game.Mode = v }},
		{key: "game.detect_fullscreen", label: "检测前台全屏窗口", hint: "前台窗口覆盖整块屏幕时切换", kind: kindToggle,
			boolGet: func(c *C) bool { return c.Game.DetectFullscreen }, boolSet: func(c *C, v bool) { c.Game.DetectFullscreen = v }},
		{key: "game.detect_clip", label: "检测光标锁定（ClipCursor）", hint: "游戏把光标限制到中心小区域时切换", kind: kindToggle,
			boolGet: func(c *C) bool { return c.Game.DetectClip }, boolSet: func(c *C, v bool) { c.Game.DetectClip = v }},
		{key: "game.stuck_ms", label: "锁定判定（ms）", hint: "位置不变多久算锁定", kind: kindNumber, lo: 50, hi: 5000, step: 50, unit: "ms", integer: true,
			numGet: func(c *C) float64 { return float64(c.Game.StuckMs) }, numSet: func(c *C, v float64) { c.Game.StuckMs = int(v) }},
		{key: "game.switch_s", label: "切换平滑（秒）", hint: "两种模式过渡时长", kind: kindNumber, lo: 0.05, hi: 4, step: 0.05, unit: "秒",
			numGet: func(c *C) float64 { return c.Game.SwitchS }, numSet: func(c *C, v float64) { c.Game.SwitchS = v }},

		// ② 加速度手感
		{key: "game.sensitivity", label: "加速度灵敏度", hint: "每个 raw 计数 → 虚拟注视偏移", kind: kindSlider, lo: 0.0001, hi: 0.05, step: 0.0005,
			numGet: func(c *C) float64 { return c.Game.Sensitivity }, numSet: func(c *C, v float64) { c.Game.Sensitivity = v }},
		{key: "game.speed_boost", label: "快速甩动增益", hint: "移动越快响应越强（加速度感）", kind: kindSlider, lo: 0, hi: 2, step: 0.05,
			numGet: func(c *C) float64 { return c.Game.SpeedBoost }, numSet: func(c *C, v float64) { c.Game.SpeedBoost = v }},
		{key: "game.decay_s", label: "回中时间常数（秒）", hint: "停手后虚拟注视偏移衰减回中的速度", kind: kindSlider, lo: 0.05, hi: 10, step: 0.05, unit: "秒",
			numGet: func(c *C) float64 { return c.Game.DecayS }, numSet: func(c *C, v float64) { c.Game.DecayS = v }},
		{key: "game.max_offset", label: "最大偏转", hint: "虚拟注视偏移上限（归一化）", kind: kindSlider, lo: 0.1, hi: 1.5, step: 0.05,
			numGet: func(c *C) float64 { return c.Game.MaxOffset }, numSet: func(c *C, v float64) { c.Game.MaxOffset = v }},
		{key: "game.input_intent_release", label: "停手后淡出跟随", hint: "开启后：停止移动鼠标约「静止回落时间」秒后跟随平滑淡出，待机动作恢复满强度；关闭则加速度模式恒视为在跟随", kind: kindToggle,
			boolGet: func(c *C) bool { return c.Game.InputIntentRelease }, boolSet: func(c *C, v bool) { c.Game.InputIntentRelease = v }},
		{key: "game.input_intent_window_ms", label: "判定窗口（ms）", hint: "位移累计的衰减窗口", kind: kindNumber, lo: 20, hi: 1000, step: 10, unit: "ms", integer: true,
			numGet: func(c *C) float64 { return c.Game.InputIntentWindowMs }, numSet: func(c *C, v float64) { c.Game.InputIntentWindowMs = v }},
		{key: "game.input_intent_threshold", label: "判定阈值（counts）", hint: "窗口内累计位移超过该值算「在操作」", kind: kindSlider, lo: 0, hi: 200, step: 0.5,
			numGet: func(c *C) float64 { return c.Game.InputIntentThreshold }, numSet: func(c *C, v float64) { c.Game.InputIntentThreshold = v }},

		// ③ 加速度输出的角度范围与强度
		{key: "game.x_min", label: "X 轴下限（度）", hint: "FaceAngleX 最左", kind: kindNumber, lo: -90, hi: 90, step: 0.5, unit: "度",
			numGet: func(c *C) float64 { return c.Game.XMin }, numSet: func(c *C, v float64) { c.Game.XMin = v }},
		{key: "game.x_max", label: "X 轴上限（度）", hint: "FaceAngleX 最右", kind: kindNumber, lo: -90, hi: 90, step: 0.5, unit: "度",
			numGet: func(c *C) float64 { return c.Game.XMax }, numSet: func(c *C, v float64) { c.Game.XMax = v }},
		{key: "game.y_min", label: "Y 轴下限（度）", hint: "FaceAngleY 最上", kind: kindNumber, lo: -90, hi: 90, step: 0.5, unit: "度",
			numGet: func(c *C) float64 { return c.Game.YMin }, numSet: func(c *C, v float64) { c.Game.YMin = v }},
		{key: "game.y_max", label: "Y 轴上限（度）", hint: "FaceAngleY 最下", kind: kindNumber, lo: -90, hi: 90, step: 0.5, unit: "度",
			numGet: func(c *C) float64 { return c.Game.YMax }, numSet: func(c *C, v float64) { c.Game.YMax = v }},
		{key: "game.gain_x", label: "X 轴输出强度", hint: "1.0 = 1:1 映射，0 = X 轴不输出", kind: kindSlider, lo: 0, hi: 2, step: 0.05,
			numGet: func(c *C) float64 { return c.Game.GainX }, numSet: func(c *C, v float64) { c.Game.GainX = v }},
		{key: "game.gain_y", label: "Y 轴输出强度", hint: "1.0 = 1:1 映射，0 = Y 轴不输出", kind: kindSlider, lo: 0, hi: 2, step: 0.05,
			numGet: func(c *C) float64 { return c.Game.GainY }, numSet: func(c *C, v float64) { c.Game.GainY = v }},
	}
}

func (a *App) gameSections() []section {
	return []section{
		{
			title: "① 切换策略",
			sub:   "自动检测或手动强制；切换过程带 easeSine 平滑，不会突然甩头。",
			keys: []string{
				"game.enabled", "game.mode", "game.detect_fullscreen", "game.detect_clip",
				"game.stuck_ms", "game.switch_s",
			},
		},
		{
			title: "② 加速度手感",
			sub:   "把 Raw Input 相对位移积分成「虚拟注视偏移」：快速甩动 → 模型朝该方向看，停手后按时间常数衰减回中；随机动作底盘始终照常播放。",
			keys: []string{
				"game.sensitivity", "game.speed_boost", "game.decay_s", "game.max_offset",
				"game.input_intent_release", "game.input_intent_window_ms", "game.input_intent_threshold",
			},
			note: "判定用「Raw Input 位移累计」而不是事件数：噪声下事件可能恒 > 0，位移累计更稳。本开关只影响「是否视为在跟随」，不影响两种模式之间的切换权重与角度限幅。",
		},
		{
			title: "③ 加速度输出的角度范围与强度",
			sub:   "加速度模式专用的输出映射：归一化虚拟注视偏移 → 这里的 [下限, 上限]（度），再分别乘以 X / Y 轴强度。与「鼠标跟随」页的位置模式上下限互不影响。",
			keys: []string{
				"game.x_min", "game.x_max", "game.y_min", "game.y_max", "game.gain_x", "game.gain_y",
			},
			note: "「最大偏转」是映射前的归一化上限，这里的上下限决定最终角度；位置模式仍用「鼠标跟随 → ② 模型跟随的 X / Y 轴上下限」。",
		},
		{
			title: "④ 原理说明",
			extra: func() {
				a.bullets([]string{
					"普通桌面：GetCursorPos 轮询绝对坐标 → 归一化 → 头部 / 眼睛跟随。",
					"全屏游戏：游戏调用 ClipCursor / 每帧把光标 warp 回屏幕中心，GetCursorPos 与 WM_MOUSEMOVE 的绝对坐标恒定，位置跟随失效。",
					"Raw Input 直接读取 HID 的相对位移，完全不受 SetCursorPos 影响。",
					"检测到「前台全屏窗口 / 光标被 ClipCursor 限制 / 位置连续不变」任一条件即切换；退出游戏后按「切换平滑」切回位置模式。",
					"若 Raw Input 未注册成功，总览与本页状态会显示 Raw N/A，此时可用「强制位置模式」或检查是否被安全软件拦截。",
				})
			},
		},
	}
}
