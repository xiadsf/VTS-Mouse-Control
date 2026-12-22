package ui

// followFields 是「鼠标跟随」页的全部配置项（对应 schema.js 的 follow 页）。
func followFields() []spec {
	return []spec{
		// ① 轴向翻转
		{key: "follow.flip_x", label: "鼠标跟随 X 轴翻转", hint: "勾选后：鼠标向右 → 模型向左转", kind: kindToggle,
			boolGet: func(c *C) bool { return c.Follow.FlipX }, boolSet: func(c *C, v bool) { c.Follow.FlipX = v }},
		{key: "follow.flip_y", label: "鼠标跟随 Y 轴翻转", hint: "勾选后：鼠标向下 → 模型向上抬", kind: kindToggle,
			boolGet: func(c *C) bool { return c.Follow.FlipY }, boolSet: func(c *C, v bool) { c.Follow.FlipY = v }},
		{key: "follow.tilt_enabled", label: "Z 轴倾斜联动", hint: "鼠标横向移动时轻微歪头（AIRI headZ）", kind: kindToggle,
			boolGet: func(c *C) bool { return c.Follow.TiltEnabled }, boolSet: func(c *C, v bool) { c.Follow.TiltEnabled = v }},

		// ② X / Y 轴上下限
		{key: "follow.x_min", label: "X 轴下限（度）", hint: "FaceAngleX 最左", kind: kindNumber, lo: -90, hi: 90, step: 0.5, unit: "度",
			numGet: func(c *C) float64 { return c.Follow.XMin }, numSet: func(c *C, v float64) { c.Follow.XMin = v }},
		{key: "follow.x_max", label: "X 轴上限（度）", hint: "FaceAngleX 最右", kind: kindNumber, lo: -90, hi: 90, step: 0.5, unit: "度",
			numGet: func(c *C) float64 { return c.Follow.XMax }, numSet: func(c *C, v float64) { c.Follow.XMax = v }},
		{key: "follow.y_min", label: "Y 轴下限（度）", hint: "FaceAngleY 最上", kind: kindNumber, lo: -90, hi: 90, step: 0.5, unit: "度",
			numGet: func(c *C) float64 { return c.Follow.YMin }, numSet: func(c *C, v float64) { c.Follow.YMin = v }},
		{key: "follow.y_max", label: "Y 轴上限（度）", hint: "FaceAngleY 最下", kind: kindNumber, lo: -90, hi: 90, step: 0.5, unit: "度",
			numGet: func(c *C) float64 { return c.Follow.YMax }, numSet: func(c *C, v float64) { c.Follow.YMax = v }},
		{key: "follow.sensitivity", label: "输入灵敏度", hint: "鼠标输入增益", kind: kindSlider, lo: 0.05, hi: 3, step: 0.05,
			numGet: func(c *C) float64 { return c.Follow.Sensitivity }, numSet: func(c *C, v float64) { c.Follow.Sensitivity = v }},
		{key: "follow.output_gain", label: "输出整体强度", hint: "上下限映射结果再乘系数", kind: kindSlider, lo: 0, hi: 2, step: 0.05,
			numGet: func(c *C) float64 { return c.Follow.OutputGain }, numSet: func(c *C, v float64) { c.Follow.OutputGain = v }},

		// ③ 跟随手感
		{key: "follow.smoothing", label: "跟随平滑系数", hint: "越大越灵敏", kind: kindNumber, lo: 0.5, hi: 40, step: 0.5,
			numGet: func(c *C) float64 { return c.Follow.Smoothing }, numSet: func(c *C, v float64) { c.Follow.Smoothing = v }},
		{key: "follow.head_follow_ratio", label: "头 / 眼跟随比", hint: "AIRI 约 0.57", kind: kindSlider, lo: 0.1, hi: 1, step: 0.01,
			numGet: func(c *C) float64 { return c.Follow.HeadFollowRatio }, numSet: func(c *C, v float64) { c.Follow.HeadFollowRatio = v }},
		{key: "follow.body_offset", label: "身体联动幅度", hint: "写入 FacePositionX", kind: kindNumber, lo: -15, hi: 15, step: 0.5,
			numGet: func(c *C) float64 { return c.Follow.BodyOffset }, numSet: func(c *C, v float64) { c.Follow.BodyOffset = v }},
		{key: "follow.idle_timeout", label: "静止回落时间（秒）", hint: "多久不动开始淡出", kind: kindNumber, lo: 0, hi: 30, step: 0.5, unit: "秒",
			numGet: func(c *C) float64 { return c.Follow.IdleTimeout }, numSet: func(c *C, v float64) { c.Follow.IdleTimeout = v }},
		{key: "follow.deadzone", label: "中心死区", hint: "归一化死区，中心附近不响应（0 = 关闭）", kind: kindSlider, lo: 0, hi: 0.15, step: 0.005,
			numGet: func(c *C) float64 { return c.Follow.Deadzone }, numSet: func(c *C, v float64) { c.Follow.Deadzone = v }},
		{key: "follow.position_z_amp", label: "前后透视强度", hint: "越往屏幕边缘 FacePositionZ 越靠近；0 = 不写入", kind: kindSlider, lo: 0, hi: 5, step: 0.05,
			numGet: func(c *C) float64 { return c.Follow.PositionZAmp }, numSet: func(c *C, v float64) { c.Follow.PositionZAmp = v }},

		// ④ 跟随原点
		{key: "follow.center_mode", label: "跟随原点", hint: "位置模式默认以屏幕中心为原点，加速度模式以虚拟原点为原点", kind: kindChoice,
			options: []option{{"screen", "屏幕中心"}, {"last", "切入游戏时的位置"}, {"manual", "手动指定"}},
			strGet:  func(c *C) string { return c.Follow.CenterMode }, strSet: func(c *C, v string) { c.Follow.CenterMode = v }},
		{key: "follow.manual_center_x", label: "手动中心 X", hint: "归一化 -1 ~ 1", kind: kindNumber, lo: -1, hi: 1, step: 0.05,
			whenKey: "follow.center_mode", whenValue: "manual",
			numGet: func(c *C) float64 { return c.Follow.ManualCenterX }, numSet: func(c *C, v float64) { c.Follow.ManualCenterX = v }},
		{key: "follow.manual_center_y", label: "手动中心 Y", hint: "归一化 -1 ~ 1", kind: kindNumber, lo: -1, hi: 1, step: 0.05,
			whenKey: "follow.center_mode", whenValue: "manual",
			numGet: func(c *C) float64 { return c.Follow.ManualCenterY }, numSet: func(c *C, v float64) { c.Follow.ManualCenterY = v }},
	}
}

func (a *App) followSections() []section {
	return []section{
		{
			title: "① 轴向翻转",
			sub:   "当模型转向与鼠标方向相反时翻转对应轴即可，不需要改参数映射",
			keys:  []string{"follow.flip_x", "follow.flip_y", "follow.tilt_enabled"},
		},
		{
			title: "② 模型跟随的 X / Y 轴上下限",
			sub:   "归一化鼠标位置 [-1, 1] 线性映射到这里的 [下限, 上限]（度）。不对称上下限可给模型加固定朝向偏置。",
			keys: []string{
				"follow.x_min", "follow.x_max", "follow.y_min", "follow.y_max",
				"follow.sensitivity", "follow.output_gain",
			},
		},
		{
			title: "③ 跟随手感",
			sub:   "复刻 AIRI FocusController / gaze.ts：眼睛先动、头部随后，比例取自 EYE_YAW_LIMIT .35 / HEAD_YAW_LIMIT .2",
			keys: []string{
				"follow.smoothing", "follow.head_follow_ratio", "follow.body_offset", "follow.idle_timeout",
				"follow.deadzone", "follow.position_z_amp",
			},
		},
		{
			title: "④ 跟随原点",
			sub:   "位置模式与加速度模式共用同一个原点，切换时才不会先飘一下",
			keys:  []string{"follow.center_mode", "follow.manual_center_x", "follow.manual_center_y"},
			note:  "全屏游戏下光标被锁定在屏幕中心 → 请到「全屏游戏」页配置加速度跟随（Raw Input 相对位移）。",
		},
	}
}
