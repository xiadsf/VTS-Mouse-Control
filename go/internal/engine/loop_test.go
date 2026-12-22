package engine_test

import (
	"os"
	"testing"
	"time"

	"vtsmc/internal/engine"
	"vtsmc/internal/params"
	"vtsmc/internal/state"
	"vtsmc/internal/vtstest"
)

// TestLoopInjectsAgainstFakeVTS 用假 VTS 服务器跑通整条链路：
// 连接 → 认证 → 60Hz 注入 → 参数落在合法范围内。
func TestLoopInjectsAgainstFakeVTS(t *testing.T) {
	srv := vtstest.Start(t)
	dir := t.TempDir()
	t.Setenv("VTS_PLUGIN_DATA_DIR", dir)

	st := state.New()
	defer st.Close()

	cfg := st.Snapshot()
	cfg.Connection.Host = "127.0.0.1"
	cfg.Connection.Port = srv.Port()
	cfg.Connection.AutoStart = true
	cfg.Engine.TickHz = 60
	st.Replace(cfg)

	loop, err := engine.NewLoop(st)
	if err != nil {
		t.Fatalf("NewLoop: %v", err)
	}
	st.SetEnabled(true)
	done := make(chan struct{})
	go func() { loop.Run(); close(done) }()

	if !srv.WaitForInjections(20, 8*time.Second) {
		st.RequestStop()
		<-done
		t.Fatalf("没有收到足够的注入：%d 次", len(srv.Injections()))
	}
	st.RequestStop()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("引擎未在 5 秒内停止")
	}

	inj, ok := srv.LastInjection()
	if !ok {
		t.Fatal("没有注入记录")
	}
	if !inj.FaceFound {
		t.Error("faceFound 应为 true（否则 VTS 不会接受参数）")
	}
	if inj.Mode != "set" {
		t.Errorf("mode = %q，应为 set", inj.Mode)
	}
	if len(inj.Values) != len(params.Order) {
		t.Errorf("注入了 %d 个参数，应为 %d", len(inj.Values), len(params.Order))
	}
	for _, k := range params.Order {
		v, ok := inj.Values[k]
		if !ok {
			t.Errorf("缺少参数 %s", k)
			continue
		}
		r := params.Ranges[k]
		if v < r.Lo-1e-6 || v > r.Hi+1e-6 {
			t.Errorf("参数 %s = %v 超出合法范围 [%v, %v]", k, v, r.Lo, r.Hi)
		}
	}
	// 安全限幅必须生效（默认开启）
	if y := inj.Values["FaceAngleY"]; y > cfg.Safe.FaceAngleY+1e-6 || y < -cfg.Safe.FaceAngleY-1e-6 {
		t.Errorf("FaceAngleY = %v 未被安全限幅约束在 ±%v", y, cfg.Safe.FaceAngleY)
	}
	if _, err := os.Stat(dir); err != nil {
		t.Errorf("数据目录不存在: %v", err)
	}
}
