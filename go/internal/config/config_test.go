package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// TestPythonFloatFormattedInts 锁定一个真实兼容性问题：
// Python 的 json.dump 会把 int 字段写成 1800.0，Go 的 encoding/json
// 默认拒绝把它解析进 int —— 不处理会让老用户升级后配置读取失败。
func TestPythonFloatFormattedInts(t *testing.T) {
	raw := []byte(`{"engine":{"tick_hz":60.0},"beat":{"release_ms":1800.0},
		"idle":{"gesture_min_ms":2200.0,"actions":{"airi-blink":{"enabled":true,"weight":1.8,"duration_ms":260.0}}},
		"connection":{"port":8001.0}}`)
	cfg, err := Sanitize(raw)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if cfg.Engine.TickHz != 60 {
		t.Errorf("tick_hz = %d, 期望 60", cfg.Engine.TickHz)
	}
	if cfg.Beat.ReleaseMs != 1800 {
		t.Errorf("release_ms = %d, 期望 1800", cfg.Beat.ReleaseMs)
	}
	if cfg.Connection.Port != 8001 {
		t.Errorf("port = %d, 期望 8001", cfg.Connection.Port)
	}
	if got := cfg.Idle.Actions["airi-blink"]; got.DurationMs != 260 || !got.Enabled {
		t.Errorf("动作配置解析错误: %+v", got)
	}
}

// TestFoldedIsNested 锁定 ui.folded 的真实结构：页面 → 区块序号 → bool。
func TestFoldedIsNested(t *testing.T) {
	raw := []byte(`{"ui":{"folded":{"follow":{"0":true,"1":false},"idle":{"2":true}}}}`)
	cfg, err := Sanitize(raw)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if !cfg.UI.Folded["follow"]["0"] || cfg.UI.Folded["follow"]["1"] {
		t.Errorf("follow 折叠状态错误: %+v", cfg.UI.Folded["follow"])
	}
	if !cfg.UI.Folded["idle"]["2"] {
		t.Errorf("idle 折叠状态错误: %+v", cfg.UI.Folded["idle"])
	}
}

// TestLegacyGameOutputGainMigrates 锁定旧字段一次性迁移。
func TestLegacyGameOutputGainMigrates(t *testing.T) {
	raw := []byte(`{"game":{"output_gain":2.0,"gain_x":1.5,"gain_y":0.5}}`)
	cfg, err := Sanitize(raw)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	// 迁移后仍要过范围夹取（game.gain_x 上限 2），与 Python sanitize 的顺序一致。
	if cfg.Game.GainX != 2.0 {
		t.Errorf("gain_x = %v, 期望 1.5×2=3 后被夹到 2", cfg.Game.GainX)
	}
	if cfg.Game.GainY != 1.0 {
		t.Errorf("gain_y = %v, 期望 0.5×2 = 1", cfg.Game.GainY)
	}
}

// TestSanitizeClampsAndFixesRanges 锁定范围夹取与区间纠序。
func TestSanitizeClampsAndFixesRanges(t *testing.T) {
	raw := []byte(`{"engine":{"tick_hz":500},"follow":{"x_min":40,"x_max":-40,"sensitivity":-5},
		"safe":{"face_angle_y":500},"emotion":{"channel":"乱写"},
		"idle":{"pick_mode":"nope","gesture_min_ms":9000,"gesture_max_ms":100}}`)
	cfg, err := Sanitize(raw)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if cfg.Engine.TickHz != 144 {
		t.Errorf("tick_hz = %d, 期望夹到 144", cfg.Engine.TickHz)
	}
	if cfg.Follow.XMin != -40 || cfg.Follow.XMax != 40 {
		t.Errorf("x_min/x_max 未纠序: %v/%v", cfg.Follow.XMin, cfg.Follow.XMax)
	}
	if cfg.Follow.Sensitivity != 0.05 {
		t.Errorf("sensitivity = %v, 期望夹到 0.05", cfg.Follow.Sensitivity)
	}
	if cfg.Safe.FaceAngleY != 90 {
		t.Errorf("face_angle_y = %v, 期望夹到 90", cfg.Safe.FaceAngleY)
	}
	if cfg.Emotion.Channel != "params" {
		t.Errorf("emotion.channel = %q, 期望回落 params", cfg.Emotion.Channel)
	}
	if cfg.Idle.PickMode != "weighted" {
		t.Errorf("pick_mode = %q, 期望回落 weighted", cfg.Idle.PickMode)
	}
	if cfg.Idle.GestureMinMs > cfg.Idle.GestureMaxMs {
		t.Errorf("gesture 区间未纠序: %d/%d", cfg.Idle.GestureMinMs, cfg.Idle.GestureMaxMs)
	}
}

// TestSaveLoadRoundTrip 锁定"存下去再读回来完全一致"。
func TestSaveLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "vts_config.json")
	cfg := Defaults()
	cfg.Follow.Deadzone = 0.05
	cfg.Idle.Actions["airi-blink"] = mustAction(false)
	if err := Save(p, cfg); err != nil {
		t.Fatalf("保存失败: %v", err)
	}
	back, err := Load(p)
	if err != nil {
		t.Fatalf("读取失败: %v", err)
	}
	a, _ := json.Marshal(cfg)
	b, _ := json.Marshal(back)
	if string(a) != string(b) {
		t.Fatalf("往返不一致:\n存: %s\n读: %s", string(a), string(b))
	}
}

func mustAction(enabled bool) (out struct {
	Enabled    bool    `json:"enabled"`
	Weight     float64 `json:"weight"`
	DurationMs int     `json:"duration_ms"`
}) {
	// 借用同样的字段布局，避免测试里 import catalog 造成循环
	out.Enabled, out.Weight, out.DurationMs = enabled, 1.2, 300
	return
}

// TestLoadMissingFileFallsBack 配置文件不存在时返回默认值且错误可识别。
func TestLoadMissingFileFallsBack(t *testing.T) {
	dir := t.TempDir()
	cfg, err := Load(filepath.Join(dir, "nope.json"))
	if err != ErrNoConfig {
		t.Fatalf("错误应为 ErrNoConfig，实际 %v", err)
	}
	if cfg.Engine.TickHz != 60 {
		t.Errorf("回落默认值错误: %+v", cfg.Engine)
	}
	if _, statErr := os.Stat(filepath.Join(dir, "nope.json")); !os.IsNotExist(statErr) {
		t.Error("Load 不应创建配置文件")
	}
}
