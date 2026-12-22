package ui

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

// TestSnapshots 把每一页渲染成 PNG，用于人工核对排版。
// 默认跳过；设置 VTSMC_UI_SNAPSHOT=输出目录 才写文件。
func TestSnapshots(t *testing.T) {
	dir := os.Getenv("VTSMC_UI_SNAPSHOT")
	if dir == "" {
		t.Skip("设置 VTSMC_UI_SNAPSHOT=<目录> 可导出各页截图")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{PageOverview, PageFollow, PageIdle, PageGame, PageSettings, PageLogs, PageAbout} {
		st := testState(t)
		st.Log("已连接 VTube Studio，模型：xiunvshaonv")
		st.Log("注入已启动")
		// 每页按自然高度渲染，方便整页核对。
		heights := map[string]float32{
			PageOverview: 1500,
			PageFollow:   2300,
			PageIdle:     4600,
			PageGame:     2300,
			PageSettings: 4200,
			PageLogs:     900,
			PageAbout:    1700,
		}
		height := heights[id]
		_, tt := newTesterSize(t, st, id, 1180, height)
		name := filepath.Join(dir, id+".png")
		f, err := os.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, tt.Image()); err != nil {
			f.Close()
			t.Fatal(err)
		}
		f.Close()
		t.Logf("wrote %s", name)

		// 同一页再出一张深色外观的图：theme.go 的两套配色都要能被看到，
		// 否则深色下的对比度问题只会在用户机器上暴露。
		tt.SetDark(true)
		darkName := filepath.Join(dir, id+"-dark.png")
		df, err := os.Create(darkName)
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(df, tt.Image()); err != nil {
			df.Close()
			t.Fatal(err)
		}
		df.Close()
		t.Logf("wrote %s", darkName)
	}
}
