// Package catalog 是待机动作与情绪目录（移植自 main.py 的 ACTION_CATALOG）。
//
// 动作来源与署名：Project AIRI (https://github.com/moeru-ai/airi)，
// Copyright (c) 2024-PRESENT Neko Ayaka / Moeru AI Project AIRI Team，MIT License。
package catalog

// Action 描述动作池里的一个条目。
type Action struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	Kind           string   `json:"kind"`  // curve / gesture / expression
	Layer          string   `json:"layer"` // curve / face / blink / body / emotion
	Tag            string   `json:"tag"`   // motion / expression
	Profile        string   `json:"profile,omitempty"`
	ProfilePool    []string `json:"profile_pool,omitempty"`
	Weight         float64  `json:"weight"`
	DurationMs     int      `json:"duration_ms"`
	DefaultEnabled *bool    `json:"default_enabled,omitempty"`
	Source         string   `json:"source"`
	Desc           string   `json:"desc"`
}

func boolPtr(v bool) *bool { return &v }

// All 是完整动作池，顺序与原实现一致。
var All = []Action{
	{ID: "airi-idle-calm", Name: "平静待机（MAGIC 曲线片段）", Kind: "curve", Layer: "curve",
		Tag: "motion", Profile: "idle-calm", Weight: 1.4, DurationMs: 9000,
		Source: "AIRI MAGIC · idle-calm", Desc: "AIRI 内置的 64.5 秒平静待机关键帧，随机截取一段回放"},
	{ID: "airi-speaking-excited", Name: "轻快律动（MAGIC 曲线片段）", Kind: "curve", Layer: "curve",
		Tag: "motion", Profile: "speaking-excited", Weight: 1.0, DurationMs: 8000,
		Source: "AIRI MAGIC · speaking-excited", Desc: "AIRI 内置的 60.8 秒说话律动关键帧，节奏更活跃"},
	{ID: "airi-var-clip", Name: "MAGIC VAR 生成片段", Kind: "curve", Layer: "curve",
		Tag: "motion", ProfilePool: []string{"var-calm-01", "var-calm-02", "var-calm-03",
			"var-excited-01", "var-excited-02", "var-excited-03"},
		Weight: 0.7, DurationMs: 7000, Source: "AIRI VAR bootstrap",
		Desc: "用 AIRI 原始曲线拟合 VAR(2) 后离线生成的新片段，待机更多样"},
	{ID: "airi-saccade", Name: "视线微扫 saccade", Kind: "gesture", Layer: "face",
		Tag: "motion", Weight: 1.6, DurationMs: 900, Source: "AIRI gaze.ts",
		Desc: "随机快速扫视，间隔 400~2200ms，幅度 ±0.4"},
	{ID: "airi-blink", Name: "自然眨眼 EyeBlink", Kind: "gesture", Layer: "blink",
		Tag: "motion", Weight: 1.8, DurationMs: 260, Source: "Cubism EyeBlink",
		Desc: "单次眨眼，闭眼快、睁眼慢"},
	{ID: "airi-double-blink", Name: "连眨两下", Kind: "gesture", Layer: "blink",
		Tag: "motion", Weight: 0.7, DurationMs: 520, Source: "Cubism EyeBlink",
		Desc: "偶发双眨，更拟人"},
	{ID: "airi-breath", Name: "深呼吸 CubismBreath", Kind: "gesture", Layer: "body",
		Tag: "motion", Weight: 1.1, DurationMs: 3400, Source: "CubismBreath",
		Desc: "一次明显的呼吸起伏，叠加在常驻呼吸层之上"},
	{ID: "airi-head-nod", Name: "轻轻点头", Kind: "gesture", Layer: "body",
		Tag: "motion", Weight: 0.9, DurationMs: 1400, Source: "AIRI HEAD_PITCH_LIMIT .12",
		Desc: "头部上下轻点一次"},
	{ID: "airi-head-shake", Name: "轻轻摇头", Kind: "gesture", Layer: "body",
		Tag: "motion", Weight: 0.8, DurationMs: 1600, Source: "AIRI HEAD_YAW_LIMIT .2",
		Desc: "头部左右轻摆一次"},
	{ID: "airi-head-tilt", Name: "歪头 headZ", Kind: "gesture", Layer: "body",
		Tag: "motion", Weight: 1.0, DurationMs: 2200, Source: "AIRI MAGIC headZ",
		Desc: "缓慢歪头再回正"},
	{ID: "airi-look-around", Name: "环视左右", Kind: "gesture", Layer: "body",
		Tag: "motion", Weight: 0.9, DurationMs: 2600, Source: "AIRI gaze.ts",
		Desc: "视线左右游移一圈"},
	{ID: "airi-brow-raise", Name: "轻抬眉", Kind: "gesture", Layer: "face",
		Tag: "motion", Weight: 0.7, DurationMs: 1500, Source: "AIRI 表情系统",
		Desc: "双眉同时抬起再落下"},
	{ID: "airi-soft-smile", Name: "浅浅一笑", Kind: "gesture", Layer: "face",
		Tag: "motion", Weight: 0.8, DurationMs: 2600, Source: "AIRI 表情系统",
		Desc: "嘴角上扬 + 轻微鼓腮"},
	{ID: "airi-yawn", Name: "打哈欠", Kind: "gesture", Layer: "face",
		Tag: "motion", Weight: 0.4, DurationMs: 2400, Source: "AIRI 表情系统",
		Desc: "张嘴 + 眯眼 + 头微仰"},
	{ID: "airi-cheek-puff", Name: "鼓腮", Kind: "gesture", Layer: "face",
		Tag: "motion", Weight: 0.4, DurationMs: 1800, Source: "VTS CheekPuff",
		Desc: "单侧轻微鼓腮"},
	{ID: "airi-tongue", Name: "俏皮吐舌", Kind: "gesture", Layer: "face",
		Tag: "motion", Weight: 0.2, DurationMs: 1400, DefaultEnabled: boolPtr(false),
		Source: "VTS TongueOut", Desc: "极低权重的吐舌微动作（默认关闭）"},
	{ID: "emotion-happy", Name: "情绪 · 开心 Happy", Kind: "expression",
		Layer: "emotion", Tag: "expression", Weight: 0.45, DurationMs: 2600,
		Source: "AIRI Emotion · happy", Desc: "嘴角上扬 + 眉毛微抬 + 轻眯眼"},
	{ID: "emotion-sad", Name: "情绪 · 难过 Sad", Kind: "expression",
		Layer: "emotion", Tag: "expression", Weight: 0.35, DurationMs: 2800,
		Source: "AIRI Emotion · sad", Desc: "嘴角下垂 + 眉下压 + 头微低"},
	{ID: "emotion-angry", Name: "情绪 · 生气 Angry", Kind: "expression",
		Layer: "emotion", Tag: "expression", Weight: 0.3, DurationMs: 2200,
		Source: "AIRI Emotion · angry", Desc: "压眉 + 眯眼 + 嘴角收紧"},
	{ID: "emotion-think", Name: "情绪 · 思考 Think", Kind: "expression",
		Layer: "emotion", Tag: "expression", Weight: 0.4, DurationMs: 3000,
		Source: "AIRI Emotion · think", Desc: "单侧抬眉 + 轻歪头 + 微眯眼"},
	{ID: "emotion-surprise", Name: "情绪 · 惊讶 Surprise", Kind: "expression",
		Layer: "emotion", Tag: "expression", Weight: 0.35, DurationMs: 1800,
		Source: "AIRI Emotion · surprise", Desc: "睁大眼 + 张嘴 + 抬眉"},
	{ID: "emotion-question", Name: "情绪 · 疑问 Question", Kind: "expression",
		Layer: "emotion", Tag: "expression", Weight: 0.35, DurationMs: 2400,
		Source: "AIRI Emotion · question", Desc: "一高一低眉 + 轻歪头"},
	{ID: "emotion-neutral", Name: "情绪 · 平静 Neutral", Kind: "expression",
		Layer: "emotion", Tag: "expression", Weight: 0.5, DurationMs: 2600,
		Source: "AIRI Emotion · neutral", Desc: "回归中性，极轻微的呼吸感"},
	{ID: "emotion-curious", Name: "情绪 · 好奇 Curious", Kind: "expression",
		Layer: "emotion", Tag: "expression", Weight: 0.4, DurationMs: 2600,
		Source: "AIRI Emotion · curious", Desc: "睁眼 + 歪头 + 浅笑"},
	{ID: "emotion-awkward", Name: "情绪 · 尴尬 Awkward", Kind: "expression",
		Layer: "emotion", Tag: "expression", Weight: 0.3, DurationMs: 2400,
		Source: "AIRI Emotion · awkward", Desc: "眯眼 + 嘴角不自然 + 轻微低头"},
}

// ByID 按 id 索引动作池。
var ByID = func() map[string]Action {
	m := make(map[string]Action, len(All))
	for _, a := range All {
		m[a.ID] = a
	}
	return m
}()

// ActionCfg 是单个动作的用户可调项（对应 config 的 idle.actions[id]）。
type ActionCfg struct {
	Enabled    bool    `json:"enabled"`
	Weight     float64 `json:"weight"`
	DurationMs int     `json:"duration_ms"`
}

// DefaultActions 生成默认的动作配置表（对应 default_actions_cfg）。
func DefaultActions() map[string]ActionCfg {
	m := make(map[string]ActionCfg, len(All))
	for _, a := range All {
		enabled := true
		if a.DefaultEnabled != nil {
			enabled = *a.DefaultEnabled
		}
		m[a.ID] = ActionCfg{Enabled: enabled, Weight: a.Weight, DurationMs: a.DurationMs}
	}
	return m
}
