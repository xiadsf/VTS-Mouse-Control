package state

import "testing"

// TestPreviewQueue 锁定界面→引擎的试播通道语义：
// 入队按顺序取走，取空返回空串，连续点太多只保留最近几个。
func TestPreviewQueue(t *testing.T) {
	t.Setenv("VTS_PLUGIN_DATA_DIR", t.TempDir())
	s := New()
	defer s.Close()

	if got := s.PopPreview(); got != "" {
		t.Fatalf("空队列应返回空串，实际 %q", got)
	}
	s.RequestPreview("airi-blink")
	s.RequestPreview("airi-head-nod")
	if got := s.PopPreview(); got != "airi-blink" {
		t.Errorf("第一个应为 airi-blink，实际 %q", got)
	}
	if got := s.PopPreview(); got != "airi-head-nod" {
		t.Errorf("第二个应为 airi-head-nod，实际 %q", got)
	}
	if got := s.PopPreview(); got != "" {
		t.Errorf("取空后应为空串，实际 %q", got)
	}

	for i := 0; i < 10; i++ {
		s.RequestPreview("airi-blink")
	}
	n := 0
	for s.PopPreview() != "" {
		n++
	}
	if n != 4 {
		t.Errorf("队列应被截断到 4 个，实际 %d", n)
	}
}

// TestEnabledToggle 锁定引擎开关状态。
func TestEnabledToggle(t *testing.T) {
	t.Setenv("VTS_PLUGIN_DATA_DIR", t.TempDir())
	s := New()
	defer s.Close()
	s.SetEnabled(false)
	if s.Enabled() {
		t.Error("SetEnabled(false) 后 Enabled() 应为 false")
	}
	s.SetEnabled(true)
	if !s.Enabled() {
		t.Error("SetEnabled(true) 后 Enabled() 应为 true")
	}
}
