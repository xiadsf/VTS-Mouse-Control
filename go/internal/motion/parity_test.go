package motion

// 本文件是「与 Python 参考实现逐帧对齐」的回归测试。
//
// testdata/py_parity.json 由 gen.py 生成：它把 main.py 第 100-281 行（default_config）、
// 328-446 行（ACTION_CATALOG）、1171-1172 行（clamp）、1192-1215 行（AIRI 间隔）、
// 1436-1471 行（MotionBank）、1479-1995 行（curve_* / cubism_* / blink_env /
// gesture_pose / class IdleEngine）**原样 exec** 后跑出来的结果，因此期望值来自真正的
// Python 实现，而不是另行手抄的一份。随机数在两边都被替换成同一条确定性序列，
// 所以动作调度、眨眼、交叉淡化、原生表情事件都能逐帧对比。

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"reflect"
	"testing"

	"vtsmc/internal/config"
)

const fixturePath = "testdata/py_parity.json"

// 期望值与实际值都只保留 9 位小数，1e-6 的容差足以发现任何真实的行为偏移。
const parityTol = 1e-6

type fixtureFile struct {
	Samples []struct {
		Profile string             `json:"profile"`
		T       float64            `json:"t"`
		Frame   map[string]float64 `json:"frame"`
	} `json:"samples"`
	Ease  [][2]float64 `json:"ease"`
	Fade  [][4]float64 `json:"fade"`
	Blink []struct {
		T      float64 `json:"t"`
		Double bool    `json:"double"`
		V      float64 `json:"v"`
	} `json:"blink"`
	CurvePose []struct {
		Frame     map[string]float64 `json:"frame"`
		Overrides struct {
			Follow map[string]float64 `json:"follow"`
			Motion map[string]float64 `json:"motion"`
		} `json:"overrides"`
		Pose map[string]float64 `json:"pose"`
	} `json:"curve_pose"`
	Gestures []struct {
		AID     string             `json:"aid"`
		T       float64            `json:"t"`
		Profile *string            `json:"profile"`
		Offset  float64            `json:"offset"`
		Native  bool               `json:"native"`
		Pose    map[string]float64 `json:"pose"`
	} `json:"gestures"`
	Scenarios []scenario `json:"scenarios"`
}

type scenario struct {
	Name      string            `json:"name"`
	Overrides scenarioOverrides `json:"overrides"`
	Dt        float64           `json:"dt"`
	Rule      scenarioRule      `json:"rule"`
	Previews  []struct {
		Frame int    `json:"frame"`
		AID   string `json:"aid"`
	} `json:"previews"`
	Frames []scenarioFrame `json:"frames"`
}

type scenarioRule struct {
	Kind   string  `json:"kind"`
	Moving bool    `json:"moving"`
	FW     float64 `json:"fw"`
	Period int     `json:"period"`
	FWMax  float64 `json:"fw_max"`
}

type scenarioFrame struct {
	Deltas map[string]float64 `json:"deltas"`
	Action string             `json:"action"`
	Layers map[string]float64 `json:"layers"`
	Active *string            `json:"active"`
	Fading int                `json:"fading"`
	Blink  float64            `json:"blink"`
	Events []struct {
		ID string `json:"id"`
		On bool   `json:"on"`
	} `json:"events"`
	Emotion string `json:"emotion"`
}

type scenarioOverrides struct {
	Enabled             *bool              `json:"enabled"`
	PickMode            string             `json:"pick_mode"`
	AllowRepeat         *bool              `json:"allow_repeat"`
	CrossfadeMs         *int               `json:"crossfade_ms"`
	ActionFadeMs        *int               `json:"action_fade_ms"`
	MaxFading           *int               `json:"max_fading"`
	IntervalMode        string             `json:"interval_mode"`
	Profile             string             `json:"profile"`
	CurveStrength       *float64           `json:"curve_strength"`
	CurveFollowSuppress *float64           `json:"curve_follow_suppress"`
	CurveLoopMode       string             `json:"curve_loop_mode"`
	CurveSegmentMinMs   *int               `json:"curve_segment_min_ms"`
	CurveSegmentMaxMs   *int               `json:"curve_segment_max_ms"`
	CurveSpeed          *float64           `json:"curve_speed"`
	GestureMinMs        *int               `json:"gesture_min_ms"`
	GestureMaxMs        *int               `json:"gesture_max_ms"`
	EmotionChannel      string             `json:"emotion_channel"`
	EmotionReleaseOnEnd *bool              `json:"emotion_release_on_end"`
	EmotionMapIDs       []string           `json:"emotion_map_ids"`
	OnlyActions         []string           `json:"only_actions"`
	Weights             map[string]float64 `json:"weights"`
	Durations           map[string]int     `json:"durations"`
	Motion              map[string]float64 `json:"motion"`
	Blend               map[string]float64 `json:"blend"`
}

// replayRand 复刻 gen.py 里 RStub 的确定性序列：第 i 次抽取 = ((i*7919+13)%1000)/1000。
// 两边调用顺序必须完全一致，任何多抽/少抽一次都会让后续帧全部错位 ——
// 这本身就是一条很强的「随机数使用位置一致」断言。
type replayRand struct{ i int }

func (r *replayRand) Float64() float64 {
	v := float64((r.i*7919+13)%1000) / 1000.0
	r.i++
	return v
}

func loadFixture(t *testing.T) fixtureFile {
	t.Helper()
	raw, err := os.ReadFile(fixturePath)
	if err != nil {
		t.Fatalf("读取 %s 失败: %v", fixturePath, err)
	}
	var f fixtureFile
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatalf("解析 %s 失败: %v", fixturePath, err)
	}
	return f
}

func mustBank(t *testing.T) *Bank {
	t.Helper()
	b, err := LoadBank()
	if err != nil {
		t.Fatalf("LoadBank 失败: %v", err)
	}
	return b
}

func sortedKeys(m map[string]float64) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

func approxMap(t *testing.T, what string, got, want map[string]float64) {
	t.Helper()
	for k, w := range want {
		g, ok := got[k]
		if !ok {
			t.Errorf("%s: 缺少键 %q（Go 侧键: %v）", what, k, sortedKeys(got))
			continue
		}
		if math.Abs(g-w) > parityTol {
			t.Errorf("%s: %q Go=%.12f Python=%.12f 差=%g", what, k, g, w, g-w)
		}
	}
	for k := range got {
		if _, ok := want[k]; !ok {
			t.Errorf("%s: 多出键 %q（值 %.12f）", what, k, got[k])
		}
	}
}

func TestBankProfilesAndTotal(t *testing.T) {
	b := mustBank(t)
	want := []string{"idle-calm", "speaking-excited", "var-calm-01", "var-calm-02",
		"var-calm-03", "var-excited-01", "var-excited-02", "var-excited-03"}
	if got := b.Profiles(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Profiles() = %v, want %v", got, want)
	}
	// 一圈总时长 = 帧数 × stepMs：1290×50 = 64500（注意 sourceDurationMs 是 64501）。
	if got := b.TotalMs("idle-calm"); got != 64500 {
		t.Errorf("TotalMs(idle-calm) = %v, want 64500", got)
	}
	if got := b.TotalMs("var-calm-01"); got != 20000 {
		t.Errorf("TotalMs(var-calm-01) = %v, want 20000", got)
	}
	if got := b.TotalMs("不存在的档位"); got != 0 {
		t.Errorf("TotalMs(不存在) = %v, want 0", got)
	}
	if got := b.Sample("不存在的档位", 0); got != nil {
		t.Errorf("Sample(不存在) = %v, want nil", got)
	}
	// 空 Bank 也要安全（对应 Python 的「未载入曲线仍可用」）。
	var empty *Bank
	if empty.Sample("idle-calm", 0) != nil || empty.TotalMs("idle-calm") != 0 || empty.Profiles() != nil {
		t.Error("nil Bank 不安全")
	}
}

func TestParityBankSamples(t *testing.T) {
	f := loadFixture(t)
	b := mustBank(t)
	for _, s := range f.Samples {
		got := b.Sample(s.Profile, s.T)
		approxMap(t, fmt.Sprintf("Sample(%s, %g)", s.Profile, s.T), got, s.Frame)
	}
}

func TestParityCubismHelpers(t *testing.T) {
	f := loadFixture(t)
	for _, row := range f.Ease {
		if got := CubismEase(row[0]); math.Abs(got-row[1]) > parityTol {
			t.Errorf("CubismEase(%g) = %.12f, want %.12f", row[0], got, row[1])
		}
	}
	for _, row := range f.Fade {
		got := CubismFadeWeight(row[0], row[1], row[2])
		if math.Abs(got-row[3]) > parityTol {
			t.Errorf("CubismFadeWeight(%g, %g, %g) = %.12f, want %.12f",
				row[0], row[1], row[2], got, row[3])
		}
	}
	for _, row := range f.Blink {
		if got := BlinkEnv(row.T, row.Double); math.Abs(got-row.V) > parityTol {
			t.Errorf("BlinkEnv(%g, %v) = %.12f, want %.12f", row.T, row.Double, got, row.V)
		}
	}
}

func applyFollowMotionOverrides(c *config.Config, follow, motion map[string]float64) {
	for k, v := range follow {
		switch k {
		case "x_min":
			c.Follow.XMin = v
		case "x_max":
			c.Follow.XMax = v
		case "y_min":
			c.Follow.YMin = v
		case "y_max":
			c.Follow.YMax = v
		case "body_offset":
			c.Follow.BodyOffset = v
		case "sensitivity":
			c.Follow.Sensitivity = v
		case "output_gain":
			c.Follow.OutputGain = v
		}
	}
	for k, v := range motion {
		switch k {
		case "eye_lead":
			c.Motion.EyeLead = v
		case "tilt_amp":
			c.Motion.TiltAmp = v
		case "breath_amp":
			c.Motion.BreathAmp = v
		case "eye_open_neutral":
			c.Motion.EyeOpenNeutral = v
		}
	}
}

func TestParityCurvePose(t *testing.T) {
	f := loadFixture(t)
	for i, row := range f.CurvePose {
		cfg := config.Defaults()
		applyFollowMotionOverrides(&cfg, row.Overrides.Follow, row.Overrides.Motion)
		approxMap(t, fmt.Sprintf("CurveToPose[%d]", i), CurveToPose(row.Frame, cfg), row.Pose)
	}
}

func TestParityGesturePose(t *testing.T) {
	f := loadFixture(t)
	b := mustBank(t)
	cfg := config.Defaults()
	for i, row := range f.Gestures {
		prof := ""
		if row.Profile != nil {
			prof = *row.Profile
		}
		got := GesturePose(row.AID, row.T, cfg, b, row.Offset, prof, row.Native)
		approxMap(t, fmt.Sprintf("GesturePose(%s, t=%g, profile=%q, native=%v) [%d]",
			row.AID, row.T, prof, row.Native, i), got, row.Pose)
	}
}

func containsStr(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

func applyScenarioOverrides(c *config.Config, ov scenarioOverrides) {
	i := &c.Idle
	if ov.Enabled != nil {
		i.Enabled = *ov.Enabled
	}
	if ov.PickMode != "" {
		i.PickMode = ov.PickMode
	}
	if ov.AllowRepeat != nil {
		i.AllowRepeat = *ov.AllowRepeat
	}
	if ov.CrossfadeMs != nil {
		i.CrossfadeMs = *ov.CrossfadeMs
	}
	if ov.ActionFadeMs != nil {
		i.ActionFadeMs = *ov.ActionFadeMs
	}
	if ov.MaxFading != nil {
		i.MaxFading = *ov.MaxFading
	}
	if ov.IntervalMode != "" {
		i.IntervalMode = ov.IntervalMode
	}
	if ov.Profile != "" {
		i.Profile = ov.Profile
	}
	if ov.CurveStrength != nil {
		i.CurveStrength = *ov.CurveStrength
	}
	if ov.CurveFollowSuppress != nil {
		i.CurveFollowSuppress = *ov.CurveFollowSuppress
	}
	if ov.CurveLoopMode != "" {
		i.CurveLoopMode = ov.CurveLoopMode
	}
	if ov.CurveSegmentMinMs != nil {
		i.CurveSegmentMinMs = *ov.CurveSegmentMinMs
	}
	if ov.CurveSegmentMaxMs != nil {
		i.CurveSegmentMaxMs = *ov.CurveSegmentMaxMs
	}
	if ov.CurveSpeed != nil {
		i.CurveSpeed = *ov.CurveSpeed
	}
	if ov.GestureMinMs != nil {
		i.GestureMinMs = *ov.GestureMinMs
	}
	if ov.GestureMaxMs != nil {
		i.GestureMaxMs = *ov.GestureMaxMs
	}
	if ov.EmotionChannel != "" {
		c.Emotion.Channel = ov.EmotionChannel
	}
	if ov.EmotionReleaseOnEnd != nil {
		c.Emotion.ReleaseOnEnd = *ov.EmotionReleaseOnEnd
	}
	if ov.EmotionMapIDs != nil {
		c.Emotion.ExpressionMap = make(map[string]string, len(ov.EmotionMapIDs))
		for _, id := range ov.EmotionMapIDs {
			c.Emotion.ExpressionMap[id] = id + ".exp3.json"
		}
	}
	if ov.OnlyActions != nil {
		for aid, ac := range i.Actions {
			ac.Enabled = containsStr(ov.OnlyActions, aid)
			i.Actions[aid] = ac
		}
	}
	for aid, w := range ov.Weights {
		ac := i.Actions[aid]
		ac.Weight = w
		i.Actions[aid] = ac
	}
	for aid, d := range ov.Durations {
		ac := i.Actions[aid]
		ac.DurationMs = d
		i.Actions[aid] = ac
	}
	for k, v := range ov.Motion {
		switch k {
		case "eye_lead":
			c.Motion.EyeLead = v
		case "tilt_amp":
			c.Motion.TiltAmp = v
		case "breath_amp":
			c.Motion.BreathAmp = v
		case "blink_duration_ms":
			c.Motion.BlinkDurationMs = int(v)
		case "eye_open_neutral":
			c.Motion.EyeOpenNeutral = v
		}
	}
	for k, v := range ov.Blend {
		switch k {
		case "curve_while_follow":
			c.Blend.CurveWhileFollow = v
		case "action_while_follow":
			c.Blend.ActionWhileFollow = v
		case "follow_gain":
			c.Blend.FollowGain = v
		}
	}
}

func stateAt(r scenarioRule, k int) (bool, float64) {
	switch r.Kind {
	case "const":
		return r.Moving, r.FW
	case "square":
		if (k/r.Period)%2 == 1 {
			return true, r.FW
		}
		return false, 0
	case "ramp":
		return true, r.FWMax * float64(k%60) / 60.0
	}
	return false, 0
}

func TestParityScenarios(t *testing.T) {
	f := loadFixture(t)
	b := mustBank(t)
	if len(f.Scenarios) == 0 {
		t.Fatal("fixture 里没有场景")
	}
	for _, sc := range f.Scenarios {
		sc := sc
		t.Run(sc.Name, func(t *testing.T) {
			cfg := config.Defaults()
			applyScenarioOverrides(&cfg, sc.Overrides)
			ie := newIdleEngine(b, &replayRand{})
			previews := map[int]string{}
			for _, p := range sc.Previews {
				previews[p.Frame] = p.AID
			}
			for k, want := range sc.Frames {
				if aid, ok := previews[k]; ok {
					ie.PushPreview(aid)
				}
				moving, fw := stateAt(sc.Rule, k)
				deltas, action := ie.Update(sc.Dt, moving, cfg, fw)
				if action != want.Action {
					t.Errorf("帧 %d: 动作名 Go=%q Python=%q", k, action, want.Action)
				}
				approxMap(t, fmt.Sprintf("帧 %d deltas", k), deltas, want.Deltas)
				approxMap(t, fmt.Sprintf("帧 %d layers", k), ie.LastLayers(), want.Layers)
				gotActive := ""
				if ie.active != nil {
					gotActive = ie.active.id
				}
				wantActive := ""
				if want.Active != nil {
					wantActive = *want.Active
				}
				if gotActive != wantActive {
					t.Errorf("帧 %d: active Go=%q Python=%q", k, gotActive, wantActive)
				}
				if len(ie.fading) != want.Fading {
					t.Errorf("帧 %d: fading 数 Go=%d Python=%d", k, len(ie.fading), want.Fading)
				}
				if math.Abs(ie.blinkElapsed-want.Blink) > parityTol {
					t.Errorf("帧 %d: blink_elapsed Go=%.9f Python=%.9f", k, ie.blinkElapsed, want.Blink)
				}
				if ie.ActiveEmotion != want.Emotion {
					t.Errorf("帧 %d: active_emotion Go=%q Python=%q", k, ie.ActiveEmotion, want.Emotion)
				}
				events := ie.PopEmotionEvents()
				if len(events) != len(want.Events) {
					t.Fatalf("帧 %d: 情绪事件数 Go=%v Python=%v", k, events, want.Events)
				}
				for i, ev := range events {
					if ev.ID != want.Events[i].ID || ev.On != want.Events[i].On {
						t.Errorf("帧 %d: 事件[%d] Go={%s,%v} Python={%s,%v}",
							k, i, ev.ID, ev.On, want.Events[i].ID, want.Events[i].On)
					}
				}
			}
		})
	}
}

func TestSeededEngineDeterministic(t *testing.T) {
	b := mustBank(t)
	cfg := config.Defaults()
	run := func(seed uint64, frames int) []map[string]float64 {
		ie := NewIdleEngineSeeded(b, seed)
		out := make([]map[string]float64, 0, frames)
		for i := 0; i < frames; i++ {
			d, _ := ie.Update(16.666666666666668, i%90 < 45, cfg, 0.4)
			out = append(out, d)
		}
		return out
	}
	a, b1 := run(20240501, 240), run(20240501, 240)
	if !reflect.DeepEqual(a, b1) {
		t.Fatal("同一 seed 两次运行结果不一致")
	}
	c := run(20240502, 240)
	if reflect.DeepEqual(a, c) {
		t.Fatal("不同 seed 结果完全相同，随机源可能没接上")
	}
}

func TestEmotionChannelFallback(t *testing.T) {
	b := mustBank(t)
	cfg := config.Defaults()
	cfg.Idle.AllowRepeat = true
	for aid, ac := range cfg.Idle.Actions {
		ac.Enabled = aid == "emotion-happy"
		cfg.Idle.Actions[aid] = ac
	}
	cfg.Idle.GestureMinMs, cfg.Idle.GestureMaxMs = 100, 100
	cfg.Emotion.Channel = "expression"
	cfg.Emotion.ExpressionMap = map[string]string{"emotion-happy": "happy.exp3.json"}

	ie := NewIdleEngineSeeded(b, 7)
	var on, off bool
	for i := 0; i < 400 && !off; i++ {
		ie.Update(16.666666666666668, false, cfg, 0)
		for _, ev := range ie.PopEmotionEvents() {
			if ev.ID != "emotion-happy" {
				t.Fatalf("意外的情绪事件 %+v", ev)
			}
			if ev.On {
				on = true
			} else {
				off = true
			}
		}
	}
	if !on || !off {
		t.Fatalf("原生表情事件不成对: on=%v off=%v", on, off)
	}

	// EmotionNativeOK=false 之后必须回落到参数近似：不再产生事件。
	ie2 := NewIdleEngineSeeded(b, 7)
	ie2.EmotionNativeOK = false
	for i := 0; i < 400; i++ {
		ie2.Update(16.666666666666668, false, cfg, 0)
		if evs := ie2.PopEmotionEvents(); len(evs) != 0 {
			t.Fatalf("原生通道已失效仍产生事件 %+v（第 %d 帧）", evs, i)
		}
	}
}
