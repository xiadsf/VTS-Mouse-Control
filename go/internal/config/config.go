// Package config 是配置模型与持久化（移植自 main.py 的 default_config / sanitize / AppState 配置部分）。
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"vtsmc/internal/catalog"
	"vtsmc/internal/version"
)

type Connection struct {
	Host      string `json:"host"`
	Port      int    `json:"port"`
	AutoStart bool   `json:"auto_start"`
}

type Engine struct {
	TickHz int `json:"tick_hz"`
}

type Focus struct {
	Enabled           bool    `json:"enabled"`
	HeadGain          float64 `json:"head_gain"`
	BodyGain          float64 `json:"body_gain"`
	BodyToHead        float64 `json:"body_to_head"`
	FollowS           float64 `json:"follow_s"`
	EyeCompensation   float64 `json:"eye_compensation"`
	ViewTarget        bool    `json:"view_target"`
	ViewTargetCounter float64 `json:"view_target_counter"`
}

type Emotion struct {
	Channel       string            `json:"channel"`
	ReleaseOnEnd  bool              `json:"release_on_end"`
	ExpressionMap map[string]string `json:"expression_map"`
}

type Spring struct {
	Enabled bool    `json:"enabled"`
	Follow  float64 `json:"follow"`
	Inertia float64 `json:"inertia"`
}

type Beat struct {
	Enabled   bool    `json:"enabled"`
	Style     string  `json:"style"`
	BPM       float64 `json:"bpm"`
	AutoShift bool    `json:"auto_shift"`
	Strength  float64 `json:"strength"`
	ReleaseMs int     `json:"release_ms"`
}

type Blend struct {
	EnterS            float64 `json:"enter_s"`
	ExitS             float64 `json:"exit_s"`
	CurveWhileFollow  float64 `json:"curve_while_follow"`
	ActionWhileFollow float64 `json:"action_while_follow"`
	FollowGain        float64 `json:"follow_gain"`
}

type Follow struct {
	FlipX           bool    `json:"flip_x"`
	FlipY           bool    `json:"flip_y"`
	XMin            float64 `json:"x_min"`
	XMax            float64 `json:"x_max"`
	YMin            float64 `json:"y_min"`
	YMax            float64 `json:"y_max"`
	Sensitivity     float64 `json:"sensitivity"`
	OutputGain      float64 `json:"output_gain"`
	Smoothing       float64 `json:"smoothing"`
	HeadFollowRatio float64 `json:"head_follow_ratio"`
	BodyOffset      float64 `json:"body_offset"`
	IdleTimeout     float64 `json:"idle_timeout"`
	TiltEnabled     bool    `json:"tilt_enabled"`
	CenterMode      string  `json:"center_mode"`
	ManualCenterX   float64 `json:"manual_center_x"`
	ManualCenterY   float64 `json:"manual_center_y"`
	Deadzone        float64 `json:"deadzone"`
	PositionZAmp    float64 `json:"position_z_amp"`
}

type Idle struct {
	Enabled             bool                         `json:"enabled"`
	PickMode            string                       `json:"pick_mode"`
	AllowRepeat         bool                         `json:"allow_repeat"`
	GestureMinMs        int                          `json:"gesture_min_ms"`
	GestureMaxMs        int                          `json:"gesture_max_ms"`
	CrossfadeMs         int                          `json:"crossfade_ms"`
	MaxFading           int                          `json:"max_fading"`
	ActionFadeMs        int                          `json:"action_fade_ms"`
	IntervalMode        string                       `json:"interval_mode"`
	Profile             string                       `json:"profile"`
	CurveStrength       float64                      `json:"curve_strength"`
	CurveSpeed          float64                      `json:"curve_speed"`
	CurveFollowSuppress float64                      `json:"curve_follow_suppress"`
	CurveLoopMode       string                       `json:"curve_loop_mode"`
	CurveSegmentMinMs   int                          `json:"curve_segment_min_ms"`
	CurveSegmentMaxMs   int                          `json:"curve_segment_max_ms"`
	Actions             map[string]catalog.ActionCfg `json:"actions"`
}

type Safe struct {
	Enabled       bool    `json:"enabled"`
	FaceAngleY    float64 `json:"face_angle_y"`
	FaceAngleZ    float64 `json:"face_angle_z"`
	BodyAngle     float64 `json:"body_angle"`
	FacePositionY float64 `json:"face_position_y"`
}

type Game struct {
	Enabled              bool    `json:"enabled"`
	Mode                 string  `json:"mode"`
	DetectFullscreen     bool    `json:"detect_fullscreen"`
	DetectClip           bool    `json:"detect_clip"`
	StuckMs              int     `json:"stuck_ms"`
	Sensitivity          float64 `json:"sensitivity"`
	DecayS               float64 `json:"decay_s"`
	MaxOffset            float64 `json:"max_offset"`
	SwitchS              float64 `json:"switch_s"`
	SpeedBoost           float64 `json:"speed_boost"`
	XMin                 float64 `json:"x_min"`
	XMax                 float64 `json:"x_max"`
	YMin                 float64 `json:"y_min"`
	YMax                 float64 `json:"y_max"`
	GainX                float64 `json:"gain_x"`
	GainY                float64 `json:"gain_y"`
	InputIntentRelease   bool    `json:"input_intent_release"`
	InputIntentWindowMs  float64 `json:"input_intent_window_ms"`
	InputIntentThreshold float64 `json:"input_intent_threshold"`
}

type Motion struct {
	SaccadeMinMs      int     `json:"saccade_min_ms"`
	SaccadeMaxMs      int     `json:"saccade_max_ms"`
	SaccadeRange      float64 `json:"saccade_range"`
	SaccadeSmoothing  float64 `json:"saccade_smoothing"`
	BreathPeriod      float64 `json:"breath_period"`
	BreathAmp         float64 `json:"breath_amp"`
	BlinkEnabled      bool    `json:"blink_enabled"`
	BlinkMinMs        int     `json:"blink_min_ms"`
	BlinkMaxMs        int     `json:"blink_max_ms"`
	BlinkDurationMs   int     `json:"blink_duration_ms"`
	DoubleBlinkChance float64 `json:"double_blink_chance"`
	EyeOpenNeutral    float64 `json:"eye_open_neutral"`
	EyeLead           float64 `json:"eye_lead"`
	TiltAmp           float64 `json:"tilt_amp"`
}

type UI struct {
	// Folded 是界面卡片折叠状态：页面 id → 区块序号 → 是否折叠。
	// 真实结构是两层（Python 写出来的就是 {"follow":{"0":true}}），不是一维。
	Folded map[string]map[string]bool `json:"folded"`
}

// Config 是整棵配置树，字段与 vts_config.json 一一对应。
type Config struct {
	Connection Connection `json:"connection"`
	Engine     Engine     `json:"engine"`
	Focus      Focus      `json:"focus"`
	Emotion    Emotion    `json:"emotion"`
	Spring     Spring     `json:"spring"`
	Beat       Beat       `json:"beat"`
	Blend      Blend      `json:"blend"`
	Follow     Follow     `json:"follow"`
	Idle       Idle       `json:"idle"`
	Safe       Safe       `json:"safe"`
	Game       Game       `json:"game"`
	Motion     Motion     `json:"motion"`
	UI         UI         `json:"ui"`
}

// Defaults 返回与 main.py default_config() 逐字段一致的默认配置。
func Defaults() Config {
	return Config{
		Connection: Connection{Host: "127.0.0.1", Port: 8001, AutoStart: true},
		Engine:     Engine{TickHz: 60},
		Focus: Focus{
			Enabled: true, HeadGain: 0.55, BodyGain: 0.15, BodyToHead: 0.333333,
			FollowS: 0.12, EyeCompensation: 1.0, ViewTarget: true, ViewTargetCounter: 0.85,
		},
		Emotion: Emotion{Channel: "params", ReleaseOnEnd: true, ExpressionMap: map[string]string{}},
		Spring:  Spring{Enabled: false, Follow: 1.0, Inertia: 0.6},
		Beat:    Beat{Enabled: false, Style: "balanced-v", BPM: 100.0, AutoShift: false, Strength: 1.0, ReleaseMs: 1800},
		Blend: Blend{
			EnterS: 0.85, ExitS: 1.40, CurveWhileFollow: 0.85,
			ActionWhileFollow: 0.70, FollowGain: 1.0,
		},
		Follow: Follow{
			FlipX: false, FlipY: false,
			XMin: -30, XMax: 30, YMin: -30, YMax: 30,
			Sensitivity: 1.0, OutputGain: 1.0, Smoothing: 12.0, HeadFollowRatio: 0.57,
			BodyOffset: 3.0, IdleTimeout: 2.5, TiltEnabled: true, CenterMode: "screen",
			ManualCenterX: 0, ManualCenterY: 0, Deadzone: 0, PositionZAmp: 0,
		},
		Idle: Idle{
			Enabled: true, PickMode: "weighted", AllowRepeat: false,
			GestureMinMs: 2200, GestureMaxMs: 6500, CrossfadeMs: 350, MaxFading: 1,
			ActionFadeMs: 600, IntervalMode: "airi", Profile: "idle-calm",
			CurveStrength: 0.65, CurveSpeed: 1.0, CurveFollowSuppress: 0.6,
			CurveLoopMode: "loop", CurveSegmentMinMs: 8000, CurveSegmentMaxMs: 20000,
			Actions: catalog.DefaultActions(),
		},
		Safe: Safe{Enabled: true, FaceAngleY: 18.0, FaceAngleZ: 25.0, BodyAngle: 8.0, FacePositionY: 10.0},
		Game: Game{
			Enabled: true, Mode: "auto", DetectFullscreen: true, DetectClip: true,
			StuckMs: 400, Sensitivity: 0.0035, DecayS: 0.90, MaxOffset: 1.0,
			SwitchS: 0.50, SpeedBoost: 0.35,
			XMin: -30, XMax: 30, YMin: -10, YMax: 15, GainX: 1.0, GainY: 1.0,
			InputIntentRelease: false, InputIntentWindowMs: 100.0, InputIntentThreshold: 6.0,
		},
		Motion: Motion{
			SaccadeMinMs: 400, SaccadeMaxMs: 2200, SaccadeRange: 0.4, SaccadeSmoothing: 10.0,
			BreathPeriod: 3.4, BreathAmp: 2.0, BlinkEnabled: true,
			BlinkMinMs: 2200, BlinkMaxMs: 6200, BlinkDurationMs: 260,
			DoubleBlinkChance: 0.18, EyeOpenNeutral: 0.52, EyeLead: 6.0, TiltAmp: 8.0,
		},
		UI: UI{Folded: map[string]map[string]bool{}},
	}
}

func clampF(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }

func clampIP(v *int, lo, hi int) {
	*v = int(math.Round(clampF(float64(*v), float64(lo), float64(hi))))
}

// Sanitize 合并默认值、夹取范围、补齐动作池（逐条对应 main.py sanitize()）。
func Sanitize(raw []byte) (Config, error) {
	out := Defaults()
	var legacyGain *float64
	if len(raw) > 0 {
		raw = normalizeNumbers(raw)
		// 旧版单轴总强度 game.output_gain → 折进 gain_x / gain_y（只迁移一次）。
		var probe struct {
			Game struct {
				OutputGain *float64 `json:"output_gain"`
			} `json:"game"`
		}
		_ = json.Unmarshal(raw, &probe)
		legacyGain = probe.Game.OutputGain
		if err := json.Unmarshal(raw, &out); err != nil {
			return Defaults(), err
		}
	}
	if out.Idle.Actions == nil {
		out.Idle.Actions = map[string]catalog.ActionCfg{}
	}
	if out.Emotion.ExpressionMap == nil {
		out.Emotion.ExpressionMap = map[string]string{}
	}
	if out.UI.Folded == nil {
		out.UI.Folded = map[string]map[string]bool{}
	}
	if legacyGain != nil {
		out.Game.GainX *= *legacyGain
		out.Game.GainY *= *legacyGain
	}

	out.Engine.TickHz = int(clampF(float64(out.Engine.TickHz), 10, 144))
	out.Connection.Port = int(clampF(float64(out.Connection.Port), 1, 65535))
	out.Blend.EnterS = clampF(out.Blend.EnterS, 0.05, 4.0)
	out.Blend.ExitS = clampF(out.Blend.ExitS, 0.05, 4.0)
	out.Blend.CurveWhileFollow = clampF(out.Blend.CurveWhileFollow, 0, 1.5)
	out.Blend.ActionWhileFollow = clampF(out.Blend.ActionWhileFollow, 0, 1.5)
	out.Blend.FollowGain = clampF(out.Blend.FollowGain, 0, 2)

	f := &out.Follow
	f.XMin, f.XMax = clampF(f.XMin, -90, 90), clampF(f.XMax, -90, 90)
	f.YMin, f.YMax = clampF(f.YMin, -90, 90), clampF(f.YMax, -90, 90)
	f.Sensitivity = clampF(f.Sensitivity, 0.05, 3)
	f.OutputGain = clampF(f.OutputGain, 0, 2)
	f.Smoothing = clampF(f.Smoothing, 0.5, 40)
	f.HeadFollowRatio = clampF(f.HeadFollowRatio, 0.1, 1)
	f.BodyOffset = clampF(f.BodyOffset, -15, 15)
	f.IdleTimeout = clampF(f.IdleTimeout, 0, 30)
	f.ManualCenterX = clampF(f.ManualCenterX, -1, 1)
	f.ManualCenterY = clampF(f.ManualCenterY, -1, 1)
	f.Deadzone = clampF(f.Deadzone, 0, 0.15)
	f.PositionZAmp = clampF(f.PositionZAmp, 0, 5)

	i := &out.Idle
	clampIP(&i.GestureMinMs, 100, 60000)
	clampIP(&i.GestureMaxMs, 100, 60000)
	clampIP(&i.CrossfadeMs, 0, 3000)
	clampIP(&i.ActionFadeMs, 0, 3000)
	i.MaxFading = int(clampF(float64(i.MaxFading), 0, 8))
	i.CurveStrength = clampF(i.CurveStrength, 0, 2)
	i.CurveSpeed = clampF(i.CurveSpeed, 0.1, 3)
	i.CurveFollowSuppress = clampF(i.CurveFollowSuppress, 0, 1)
	clampIP(&i.CurveSegmentMinMs, 1000, 300000)
	clampIP(&i.CurveSegmentMaxMs, 1000, 300000)

	s := &out.Safe
	s.FaceAngleY = clampF(s.FaceAngleY, 1, 90)
	s.FaceAngleZ = clampF(s.FaceAngleZ, 1, 90)
	s.BodyAngle = clampF(s.BodyAngle, 1, 50)
	s.FacePositionY = clampF(s.FacePositionY, 1, 15)

	g := &out.Game
	clampIP(&g.StuckMs, 50, 5000)
	g.Sensitivity = clampF(g.Sensitivity, 0.0001, 0.05)
	g.DecayS = clampF(g.DecayS, 0.05, 10.0)
	g.MaxOffset = clampF(g.MaxOffset, 0.1, 1.5)
	g.SwitchS = clampF(g.SwitchS, 0.05, 4.0)
	g.SpeedBoost = clampF(g.SpeedBoost, 0, 2)
	g.XMin, g.XMax = clampF(g.XMin, -90, 90), clampF(g.XMax, -90, 90)
	g.YMin, g.YMax = clampF(g.YMin, -90, 90), clampF(g.YMax, -90, 90)
	g.GainX = clampF(g.GainX, 0, 2)
	g.GainY = clampF(g.GainY, 0, 2)
	g.InputIntentWindowMs = clampF(g.InputIntentWindowMs, 20, 1000)
	g.InputIntentThreshold = clampF(g.InputIntentThreshold, 0, 200)

	m := &out.Motion
	clampIP(&m.SaccadeMinMs, 50, 10000)
	clampIP(&m.SaccadeMaxMs, 50, 10000)
	m.SaccadeRange = clampF(m.SaccadeRange, 0, 1)
	m.SaccadeSmoothing = clampF(m.SaccadeSmoothing, 0.5, 40)
	m.BreathPeriod = clampF(m.BreathPeriod, 0.5, 20)
	m.BreathAmp = clampF(m.BreathAmp, 0, 15)
	clampIP(&m.BlinkMinMs, 200, 30000)
	clampIP(&m.BlinkMaxMs, 200, 30000)
	clampIP(&m.BlinkDurationMs, 60, 1200)
	m.DoubleBlinkChance = clampF(m.DoubleBlinkChance, 0, 1)
	m.EyeOpenNeutral = clampF(m.EyeOpenNeutral, 0, 1)
	m.EyeLead = clampF(m.EyeLead, 0, 20)
	m.TiltAmp = clampF(m.TiltAmp, 0, 45)

	fo := &out.Focus
	fo.HeadGain = clampF(fo.HeadGain, 0, 1)
	fo.BodyGain = clampF(fo.BodyGain, 0, 1)
	fo.BodyToHead = clampF(fo.BodyToHead, 0.05, 1)
	fo.FollowS = clampF(fo.FollowS, 0.01, 2)
	fo.EyeCompensation = clampF(fo.EyeCompensation, 0, 2)
	fo.ViewTargetCounter = clampF(fo.ViewTargetCounter, 0, 1)

	out.Spring.Follow = clampF(out.Spring.Follow, 0, 2)
	out.Spring.Inertia = clampF(out.Spring.Inertia, 0, 1)
	out.Beat.BPM = clampF(out.Beat.BPM, 30, 240)
	out.Beat.Strength = clampF(out.Beat.Strength, 0, 2)
	clampIP(&out.Beat.ReleaseMs, 200, 6000)

	swapIntRange(&i.GestureMinMs, &i.GestureMaxMs)
	swapIntRange(&m.BlinkMinMs, &m.BlinkMaxMs)
	swapIntRange(&m.SaccadeMinMs, &m.SaccadeMaxMs)
	swapF64Range(&f.XMin, &f.XMax)
	swapF64Range(&f.YMin, &f.YMax)
	swapF64Range(&g.XMin, &g.XMax)
	swapF64Range(&g.YMin, &g.YMax)
	swapIntRange(&i.CurveSegmentMinMs, &i.CurveSegmentMaxMs)

	if out.Emotion.Channel != "params" && out.Emotion.Channel != "expression" && out.Emotion.Channel != "hotkey" {
		out.Emotion.Channel = "params"
	}
	cleanMap := make(map[string]string, len(out.Emotion.ExpressionMap))
	for k, v := range out.Emotion.ExpressionMap {
		if strings.TrimSpace(v) != "" {
			cleanMap[k] = v
		}
	}
	out.Emotion.ExpressionMap = cleanMap
	if f.CenterMode != "screen" && f.CenterMode != "last" && f.CenterMode != "manual" {
		f.CenterMode = "screen"
	}
	if i.CurveLoopMode != "loop" && i.CurveLoopMode != "segment" {
		i.CurveLoopMode = "loop"
	}
	if i.Profile != "idle-calm" && i.Profile != "speaking-excited" {
		i.Profile = "idle-calm"
	}
	if i.PickMode != "weighted" && i.PickMode != "uniform" && i.PickMode != "sequence" {
		i.PickMode = "weighted"
	}
	if g.Mode != "auto" && g.Mode != "position" && g.Mode != "accel" {
		g.Mode = "auto"
	}
	if i.IntervalMode != "airi" && i.IntervalMode != "uniform" {
		i.IntervalMode = "airi"
	}
	if out.Beat.Style != "punchy-v" && out.Beat.Style != "balanced-v" &&
		out.Beat.Style != "swing-lr" && out.Beat.Style != "sway-sine" {
		out.Beat.Style = "balanced-v"
	}

	acts := catalog.DefaultActions()
	for aid, a := range out.Idle.Actions {
		cur, ok := acts[aid]
		if !ok {
			continue
		}
		cur.Enabled = a.Enabled
		cur.Weight = clampF(a.Weight, 0, 5)
		cur.DurationMs = int(clampF(float64(a.DurationMs), 100, 60000))
		acts[aid] = cur
	}
	out.Idle.Actions = acts
	return out, nil
}

func swapIntRange(a, b *int) {
	if *a > *b {
		*a, *b = *b, *a
	}
}

func swapF64Range(a, b *float64) {
	if *a > *b {
		*a, *b = *b, *a
	}
}

// AppDir 是程序所在目录（源码态为 go/ 根目录）。
func AppDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(exe)
}

func exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

// DataDir 解析用户可写数据目录，规则与 _writable_dir() 一致。
func DataDir() string {
	var candidates []string
	if env := strings.TrimSpace(os.Getenv("VTS_PLUGIN_DATA_DIR")); env != "" {
		candidates = append(candidates, env)
	}
	appDir := AppDir()
	if exists(filepath.Join(appDir, "portable.flag")) || exists(filepath.Join(appDir, "portable.txt")) {
		candidates = append(candidates, appDir)
	}
	if lad := strings.TrimSpace(os.Getenv("LOCALAPPDATA")); lad != "" {
		candidates = append(candidates, filepath.Join(lad, version.AppENName))
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		candidates = append(candidates, filepath.Join(home, ".vts-mouse-control"))
	}
	candidates = append(candidates, appDir)
	if tmp := strings.TrimSpace(os.Getenv("TEMP")); tmp != "" {
		candidates = append(candidates, filepath.Join(tmp, version.AppENName))
	}
	for _, d := range candidates {
		if err := os.MkdirAll(d, 0o755); err != nil {
			continue
		}
		probe := filepath.Join(d, ".vts_write_test")
		if err := os.WriteFile(probe, []byte("ok"), 0o644); err != nil {
			continue
		}
		_ = os.Remove(probe)
		return d
	}
	return "."
}

// Paths 汇总运行期用到的路径。
type Paths struct {
	DataDir    string
	ConfigPath string
	TokenPath  string
	LogPath    string
}

// ResolvePaths 解析数据目录与配置/令牌/日志路径。
func ResolvePaths() Paths {
	d := DataDir()
	return Paths{
		DataDir:    d,
		ConfigPath: filepath.Join(d, "vts_config.json"),
		TokenPath:  filepath.Join(d, "vts_token.txt"),
		LogPath:    filepath.Join(d, "vts_engine.log"),
	}
}

// ErrNoConfig 表示配置文件不存在，调用方应回落到默认配置。
var ErrNoConfig = errors.New("config: 配置文件不存在")

// Load 读取并清洗配置。
func Load(path string) (Config, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return Defaults(), ErrNoConfig
		}
		return Defaults(), err
	}
	return Sanitize(raw)
}

// Save 以与原实现相同的格式（2 空格缩进、不转义中文）落盘。
func Save(path string, c Config) error {
	buf, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("config: 序列化失败: %w", err)
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, buf, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// ToJSON 返回便于界面展示的 JSON 文本。
func ToJSON(c Config) string {
	b, err := json.Marshal(c)
	if err != nil {
		return "{}"
	}
	return string(b)
}

// Clone 返回配置的深拷贝（含 map 字段）。
func (c Config) Clone() Config {
	out := c
	out.Emotion.ExpressionMap = make(map[string]string, len(c.Emotion.ExpressionMap))
	for k, v := range c.Emotion.ExpressionMap {
		out.Emotion.ExpressionMap[k] = v
	}
	out.Idle.Actions = make(map[string]catalog.ActionCfg, len(c.Idle.Actions))
	for k, v := range c.Idle.Actions {
		out.Idle.Actions[k] = v
	}
	out.UI.Folded = make(map[string]map[string]bool, len(c.UI.Folded))
	for k, v := range c.UI.Folded {
		out.UI.Folded[k] = make(map[string]bool, len(v))
		for kk, vv := range v {
			out.UI.Folded[k][kk] = vv
		}
	}
	return out
}

// SetSection 用 d 的同名节替换当前配置的一节（对应 AppState.reset(section)）。
func (c *Config) SetSection(section string, d Config) {
	switch section {
	case "connection":
		c.Connection = d.Connection
	case "engine":
		c.Engine = d.Engine
	case "focus":
		c.Focus = d.Focus
	case "emotion":
		c.Emotion = d.Emotion
	case "spring":
		c.Spring = d.Spring
	case "beat":
		c.Beat = d.Beat
	case "blend":
		c.Blend = d.Blend
	case "follow":
		c.Follow = d.Follow
	case "idle":
		c.Idle = d.Idle
	case "safe":
		c.Safe = d.Safe
	case "game":
		c.Game = d.Game
	case "motion":
		c.Motion = d.Motion
	case "ui":
		c.UI = d.UI
	}
}

// normalizeNumbers 把 JSON 里形如 1800.0 / 1.8e3 的整数值改写成 1800。
//
// Python 的 json.dump 会把整数字段写成浮点形式（beat.release_ms 存成 1800.0），
// 而 Go 的 encoding/json 拒绝把 1800.0 解析进 int 字段。直接拒绝会让老用户
// 升级后配置读取失败、回落默认值 —— 必须在这里抹平。
func normalizeNumbers(raw []byte) []byte {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return raw
	}
	out, err := json.Marshal(normalizeValue(v))
	if err != nil {
		return raw
	}
	return out
}

func normalizeValue(v any) any {
	switch t := v.(type) {
	case json.Number:
		s := t.String()
		if !strings.ContainsAny(s, ".eE") {
			return t
		}
		f, err := t.Float64()
		if err != nil {
			return t
		}
		if f == math.Trunc(f) && math.Abs(f) < 1e15 {
			return json.Number(strconv.FormatInt(int64(f), 10))
		}
		return t
	case map[string]any:
		for k, val := range t {
			t[k] = normalizeValue(val)
		}
		return t
	case []any:
		for i, val := range t {
			t[i] = normalizeValue(val)
		}
		return t
	}
	return v
}
