package ui

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	s "github.com/egoist/mygo/style"

	"vtsmc/internal/catalog"
)

// idleFields 是「待机动作」页的全部配置项。
func idleFields() []spec {
	return []spec{
		// 播放策略
		{key: "idle.enabled", label: "启用随机待机动作", hint: "关闭后仅保留 MAGIC 曲线 + 呼吸 + 眨眼", kind: kindToggle,
			boolGet: func(c *C) bool { return c.Idle.Enabled }, boolSet: func(c *C, v bool) { c.Idle.Enabled = v }},
		{key: "idle.pick_mode", label: "抽取模式", hint: "", kind: kindChoice,
			options: []option{{"weighted", "加权随机（按权重）"}, {"uniform", "等权随机"}, {"sequence", "顺序轮播"}},
			strGet:  func(c *C) string { return c.Idle.PickMode }, strSet: func(c *C, v string) { c.Idle.PickMode = v }},
		{key: "idle.allow_repeat", label: "允许同一动作连续出现", hint: "关闭后抽取会避开上一次动作", kind: kindToggle,
			boolGet: func(c *C) bool { return c.Idle.AllowRepeat }, boolSet: func(c *C, v bool) { c.Idle.AllowRepeat = v }},
		{key: "idle.gesture_min_ms", label: "最短间隔（ms）", hint: "两次随机动作之间的最短时间", kind: kindNumber, lo: 100, hi: 60000, step: 100, unit: "ms", integer: true,
			numGet: func(c *C) float64 { return float64(c.Idle.GestureMinMs) }, numSet: func(c *C, v float64) { c.Idle.GestureMinMs = int(v) }},
		{key: "idle.gesture_max_ms", label: "最长间隔（ms）", hint: "两次随机动作之间的最长时间", kind: kindNumber, lo: 100, hi: 60000, step: 100, unit: "ms", integer: true,
			numGet: func(c *C) float64 { return float64(c.Idle.GestureMaxMs) }, numSet: func(c *C, v float64) { c.Idle.GestureMaxMs = int(v) }},
		{key: "idle.crossfade_ms", label: "交叉淡化（ms）", hint: "切换动作时的交叉淡化时长", kind: kindNumber, lo: 0, hi: 3000, step: 50, unit: "ms", integer: true,
			numGet: func(c *C) float64 { return float64(c.Idle.CrossfadeMs) }, numSet: func(c *C, v float64) { c.Idle.CrossfadeMs = int(v) }},
		{key: "idle.max_fading", label: "同时淡化的动作数上限", hint: "0 = 不做交叉淡化；短动作撞上长 crossfade 时用来限幅", kind: kindNumber, lo: 0, hi: 8, step: 1, integer: true,
			numGet: func(c *C) float64 { return float64(c.Idle.MaxFading) }, numSet: func(c *C, v float64) { c.Idle.MaxFading = int(v) }},
		{key: "idle.action_fade_ms", label: "待机动作平滑度（淡入 / 淡出，ms）", hint: "默认 600ms，越大越柔和；0 = 不平滑（不推荐）", kind: kindSlider, lo: 0, hi: 3000, step: 25, unit: "ms",
			numGet: func(c *C) float64 { return float64(c.Idle.ActionFadeMs) }, numSet: func(c *C, v float64) { c.Idle.ActionFadeMs = int(v) }},
		{key: "idle.interval_mode", label: "随机间隔分布", hint: "AIRI 用累积概率表生成 400–4400ms 的扫视 / 动作间隔，比均匀分布更拟人", kind: kindChoice,
			options: []option{{"airi", "AIRI 非均匀（推荐）"}, {"uniform", "均匀随机"}},
			strGet:  func(c *C) string { return c.Idle.IntervalMode }, strSet: func(c *C, v string) { c.Idle.IntervalMode = v }},

		// MAGIC 曲线
		{key: "idle.profile", label: "常驻曲线档位", hint: "AIRI 原始数据集的两条内置曲线", kind: kindChoice,
			options: []option{{"idle-calm", "idle-calm 平静待机（AIRI 原始）"}, {"speaking-excited", "speaking-excited 轻快律动（AIRI 原始）"}},
			strGet:  func(c *C) string { return c.Idle.Profile }, strSet: func(c *C, v string) { c.Idle.Profile = v }},
		{key: "idle.curve_strength", label: "曲线强度", hint: "默认 0.65", kind: kindSlider, lo: 0, hi: 2, step: 0.05,
			numGet: func(c *C) float64 { return c.Idle.CurveStrength }, numSet: func(c *C, v float64) { c.Idle.CurveStrength = v }},
		{key: "idle.curve_speed", label: "播放速度", hint: "默认 1.00", kind: kindSlider, lo: 0.1, hi: 3, step: 0.05,
			numGet: func(c *C) float64 { return c.Idle.CurveSpeed }, numSet: func(c *C, v float64) { c.Idle.CurveSpeed = v }},
		{key: "idle.curve_follow_suppress", label: "跟随让权", hint: "跟随时头部保留 (1-该值)；0 = 不让权", kind: kindSlider, lo: 0, hi: 1, step: 0.05,
			numGet: func(c *C) float64 { return c.Idle.CurveFollowSuppress }, numSet: func(c *C, v float64) { c.Idle.CurveFollowSuppress = v }},
		{key: "idle.curve_loop_mode", label: "曲线循环方式", hint: "loop = 整段循环；segment = 每次随机播一段，段间交叉淡化", kind: kindChoice,
			options: []option{{"loop", "整段循环"}, {"segment", "随机片段"}},
			strGet:  func(c *C) string { return c.Idle.CurveLoopMode }, strSet: func(c *C, v string) { c.Idle.CurveLoopMode = v }},
		{key: "idle.curve_segment_min_ms", label: "随机片段最短（ms）", hint: "仅随机片段模式生效", kind: kindNumber, lo: 1000, hi: 300000, step: 500, unit: "ms", integer: true,
			whenKey: "idle.curve_loop_mode", whenValue: "segment",
			numGet: func(c *C) float64 { return float64(c.Idle.CurveSegmentMinMs) }, numSet: func(c *C, v float64) { c.Idle.CurveSegmentMinMs = int(v) }},
		{key: "idle.curve_segment_max_ms", label: "随机片段最长（ms）", hint: "仅随机片段模式生效", kind: kindNumber, lo: 1000, hi: 300000, step: 500, unit: "ms", integer: true,
			whenKey: "idle.curve_loop_mode", whenValue: "segment",
			numGet: func(c *C) float64 { return float64(c.Idle.CurveSegmentMaxMs) }, numSet: func(c *C, v float64) { c.Idle.CurveSegmentMaxMs = int(v) }},
	}
}

func (a *App) idleSections() []section {
	return []section{
		{
			title: "① 播放策略",
			sub:   "动作的淡入淡出参考 AIRI 内 Cubism 的 ACubismMotion：fadeWeight = fadeIn × fadeOut，淡出在动作结束前就开始，进出不会抽搐。",
			keys: []string{
				"idle.enabled", "idle.pick_mode", "idle.allow_repeat",
				"idle.gesture_min_ms", "idle.gesture_max_ms", "idle.crossfade_ms", "idle.max_fading",
				"idle.action_fade_ms", "idle.interval_mode",
			},
		},
		{
			title: "② MAGIC 待机曲线（AIRI 原始）",
			sub:   "idle-calm（64.5s / 1871 帧）与 speaking-excited（60.8s / 1358 帧）来自 AIRI 内置关键帧数据集。",
			keys: []string{
				"idle.profile", "idle.curve_strength", "idle.curve_speed", "idle.curve_follow_suppress",
				"idle.curve_loop_mode", "idle.curve_segment_min_ms", "idle.curve_segment_max_ms",
			},
			note: "字段映射：eyeX/eyeY→眼球引导；headX/Y/Z→FaceAngle*；bodyX/Y/Z→BodyAngle*；offsetX/Y→FacePosition*；eyeSquint→EyeOpen*；mouthForm→MouthSmile/MouthX；mouthOpen→MouthOpen。",
		},
		{
			title: "③ AIRI 随机动作池",
			sub:   "勾选参与抽取；权重越高越常被抽到；时长是单次播放时长（ms）。曲线类动作取自 AIRI 内置 MAGIC 关键帧数据集。",
			extra: func() { a.actionPool() },
		},
	}
}

// idlePage 是「待机动作」页：普通配置 + 动作池。
func (a *App) idlePage() {
	a.controlPage(a.idleSections())
}

// actionSignals 是一个动作在界面上的三个可编辑值。
type actionSignals struct {
	id       string
	enabled  *ui.Signal[bool]
	weight   *ui.Signal[float64]
	duration *ui.Signal[float64]
}

// buildActions 为动作池的每个动作建信号。
func (a *App) buildActions(cfg *C) {
	for _, act := range catalog.All {
		ac, ok := cfg.Idle.Actions[act.ID]
		if !ok {
			enabled := true
			if act.DefaultEnabled != nil {
				enabled = *act.DefaultEnabled
			}
			ac = catalog.ActionCfg{Enabled: enabled, Weight: act.Weight, DurationMs: act.DurationMs}
		}
		a.actions[act.ID] = &actionSignals{
			id:       act.ID,
			enabled:  ui.NewSignal(ac.Enabled),
			weight:   ui.NewSignal(ac.Weight),
			duration: ui.NewSignal(float64(ac.DurationMs)),
		}
		a.actionOrder = append(a.actionOrder, act.ID)
	}
}

func (as *actionSignals) seed(c *C) {
	ac, ok := c.Idle.Actions[as.id]
	if !ok {
		return
	}
	as.enabled.Set(ac.Enabled)
	as.weight.Set(ac.Weight)
	as.duration.Set(float64(ac.DurationMs))
}

func (as *actionSignals) apply(c *C) {
	if c.Idle.Actions == nil {
		c.Idle.Actions = map[string]catalog.ActionCfg{}
	}
	ac := c.Idle.Actions[as.id]
	ac.Enabled = as.enabled.Get()
	w := as.weight.Get()
	if w < 0 {
		w = 0
	}
	if w > 5 {
		w = 5
	}
	ac.Weight = w
	d := int(as.duration.Get() + 0.5)
	if d < 100 {
		d = 100
	}
	if d > 60000 {
		d = 60000
	}
	ac.DurationMs = d
	c.Idle.Actions[as.id] = ac
}

// actionPool 是动作池：批量按钮 + 按 tag 分组的每一行。
func (a *App) actionPool() {
	buttons(func() {
		ui.Button("全部启用").OnClick(func() { a.setActionsTag("", true) })
		ui.Button("全部停用").OnClick(func() { a.setActionsTag("", false) })
		ui.Button("权重归一化").OnClick(func() { a.resetActionWeights() })
	})
	for _, group := range []struct{ tag, title string }{
		{"motion", "动作（motion）"},
		{"expression", "表情（expression）"},
	} {
		tag, title := group.tag, group.title
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(title).Style(cardTitleStyle)
			ui.Button("本组启用").OnClick(func() { a.setActionsTag(tag, true) })
			ui.Button("本组停用").OnClick(func() { a.setActionsTag(tag, false) })
		})
		for _, act := range catalog.All {
			if act.Tag != tag {
				continue
			}
			if as := a.actions[act.ID]; as != nil {
				a.actionRow(as, act)
			}
		}
	}
}

func (a *App) actionRow(as *actionSignals, act catalog.Action) {
	ui.Column().Style(s.Of(s.Gap(4), s.PaddingY(8), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))).Children(func() {
		ui.Checkbox(as.enabled, act.Name)
		ui.Text(act.Desc).Style(s.Of(hintStyle, s.PaddingLeft(28)))
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.PaddingLeft(28)).Children(func() {
			ui.Text("权重").Style(hintStyle)
			ui.StepSlider(as.weight, 0, 5, 0.05).Style(s.Grow(1), s.MinWidth(80), s.MaxWidth(220))
			ui.Text(func() string { return fmt.Sprintf("%.2f", as.weight.Get()) }).Style(readoutStyle)
			ui.Text("时长").Style(s.Of(hintStyle, s.PaddingLeft(12)))
			ui.Stepper(as.duration, 100, 60000, 50)
			ui.Text(func() string { return fmt.Sprintf("%.0f ms", as.duration.Get()) }).Style(readoutStyle)
			ui.Button("试播").Style(smallButtonStyle).
				Label(act.Name + " 试播").
				Tooltip("在模型上立刻播放一次").
				OnClick(func() { a.previewAction(as.id, act.Name) })
		})
	})
}

// previewAction 让引擎立刻播一次该动作（对应 gui.py 的 Api.preview）：
// 界面只入队，引擎每帧取走交给 IdleEngine；曲线类动作同样可以试播。
func (a *App) previewAction(id, name string) {
	// 原实现：试播必须开着注入，否则引擎循环不跑（gui.py:393-400）。
	if !a.engineOn.Peek() {
		a.engineOn.Set(true)
	}
	a.st.RequestPreview(id)
	a.log("试播：" + name)
}

// setActionsTag 批量启停；tag 为空表示全部。
func (a *App) setActionsTag(tag string, on bool) {
	for _, act := range catalog.All {
		if tag != "" && act.Tag != tag {
			continue
		}
		if as := a.actions[act.ID]; as != nil {
			as.enabled.Set(on)
		}
	}
}

// resetActionWeights 把权重恢复成动作池的默认值（对应原实现的 reset_weights）。
func (a *App) resetActionWeights() {
	for _, act := range catalog.All {
		if as := a.actions[act.ID]; as != nil {
			as.weight.Set(act.Weight)
		}
	}
}
