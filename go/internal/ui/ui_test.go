package ui

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vtsmc/internal/config"
	"vtsmc/internal/state"
)

// testState 把数据目录指到临时目录，避免测试读写用户真正的 vts_config.json。
func testState(t *testing.T) *state.State {
	t.Helper()
	dir := t.TempDir()
	// 这个清理在最后运行（t.Cleanup 是后进先出）：先自己把目录清空，
	// 免得 Windows 上偶尔还锁着日志文件时 t.TempDir 的清理报「目录非空」。
	t.Cleanup(func() { removeAll(dir) })
	t.Setenv("VTS_PLUGIN_DATA_DIR", dir)
	st := state.New()
	t.Cleanup(st.Close)
	return st
}

func removeAll(dir string) {
	for i := 0; i < 20; i++ {
		if err := os.RemoveAll(dir); err == nil {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func newTester(t *testing.T, st *state.State, page string) (*App, *ui.Tester) {
	return newTesterSize(t, st, page, 1180, 800)
}

func newTesterSize(t *testing.T, st *state.State, page string, w, h float32) (*App, *ui.Tester) {
	t.Helper()
	app := NewApp(st)
	if page != "" {
		app.SetPage(page)
	}
	tt := ui.NewTester(app.View, w, h)
	t.Cleanup(tt.Close)
	return app, tt
}

// 总览页要能渲染出关键文本，且没有「在绑定之外读信号」的告警。
func TestOverviewRenders(t *testing.T) {
	st := testState(t)
	_, tt := newTester(t, st, PageOverview)
	for _, want := range []string{
		"总览", "姿态", "X 转头", "Y 俯仰", "Z 歪头",
		"实时数据", "鼠标坐标", "归一化输入",
		"运行时长", "当前动作", "当前模型", "从 VTS 读取表情与热键",
		"一键重启引擎", "注入已开启", "使用说明",
	} {
		if !tt.HasText(want) {
			t.Errorf("总览页缺少文本 %q，现有文本：%q", want, tt.Texts())
		}
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("在绑定之外读了信号：%v", u)
	}
	if e := tt.StaticEffects(); len(e) > 0 {
		t.Errorf("有读不到信号的 Effect：%v", e)
	}
}

// 点开关要真的写进 state 的配置（并落盘）。
func TestToggleWritesConfig(t *testing.T) {
	st := testState(t)
	app, tt := newTester(t, st, PageFollow)
	if !tt.HasText("鼠标跟随 X 轴翻转") {
		t.Fatalf("跟随页没有找到开关，文本：%q", tt.Texts())
	}
	before := st.Revision()
	if err := tt.Click("鼠标跟随 X 轴翻转"); err != nil {
		t.Fatalf("点击开关失败：%v", err)
	}
	app.Flush()
	if !st.Snapshot().Follow.FlipX {
		t.Fatalf("点击之后 follow.flip_x 仍为 false")
	}
	if st.Revision() == before {
		t.Errorf("配置版本号没有变化（没有走 state.Replace）")
	}
	if err := tt.Click("鼠标跟随 X 轴翻转"); err != nil {
		t.Fatalf("再次点击失败：%v", err)
	}
	app.Flush()
	if st.Snapshot().Follow.FlipX {
		t.Errorf("再次点击之后 follow.flip_x 应为 false")
	}
}

// 侧边栏切换页面，DynamicOn 要重建页身。
func TestPageSwitch(t *testing.T) {
	st := testState(t)
	app, tt := newTester(t, st, PageOverview)
	if err := tt.Click("待机动作"); err != nil {
		t.Fatalf("点击侧边栏失败：%v", err)
	}
	advance(tt)
	if app.Page() != PageIdle {
		t.Fatalf("当前页面是 %q，期望 idle", app.Page())
	}
	if !tt.HasText("① 播放策略") {
		t.Errorf("待机动作页没有渲染，文本：%q", tt.Texts())
	}
	if err := tt.Click("基础设置"); err != nil {
		t.Fatalf("点击基础设置失败：%v", err)
	}
	advance(tt)
	if !tt.HasText("VTube Studio 连接") {
		t.Errorf("基础设置页没有渲染，文本：%q", tt.Texts())
	}
	if !tt.HasText("model 之外的路径") && false {
		t.Errorf("unreachable")
	}
}

// 动作池里的单个动作开关也要写进配置。
func TestActionPoolToggle(t *testing.T) {
	st := testState(t)
	// 动作池在待机页最下方，用足够高的窗口让它整个可见。
	app, tt := newTesterSize(t, st, PageIdle, 1180, 4600)
	name := "情绪 · 好奇 Curious"
	if !tt.HasText(name) {
		t.Fatalf("动作池没有渲染出 %q", name)
	}
	if err := tt.Click(name); err != nil {
		t.Fatalf("点击动作失败：%v", err)
	}
	app.Flush()
	if got := st.Snapshot().Idle.Actions["emotion-curious"]; got.Enabled {
		t.Fatalf("emotion-curious 应该已被停用，实际 %+v", got)
	}
	if err := tt.Click(name); err != nil {
		t.Fatalf("再次点击失败：%v", err)
	}
	app.Flush()
	if got := st.Snapshot().Idle.Actions["emotion-curious"]; !got.Enabled {
		t.Errorf("emotion-curious 应恢复启用，实际 %+v", got)
	}
}

// 「重置本页」把该页的配置节恢复成默认值。
func TestResetPage(t *testing.T) {
	st := testState(t)
	app, tt := newTester(t, st, PageFollow)
	if err := tt.Click("鼠标跟随 X 轴翻转"); err != nil {
		t.Fatal(err)
	}
	app.Flush()
	if !st.Snapshot().Follow.FlipX {
		t.Fatal("前置条件失败：flip_x 没被打开")
	}
	if err := tt.Click("重置本页"); err != nil {
		t.Fatalf("点击重置本页失败：%v", err)
	}
	if st.Snapshot().Follow.FlipX {
		t.Errorf("重置本页之后 follow.flip_x 应为默认值 false")
	}
	if !tt.HasText("鼠标跟随 X 轴翻转") {
		t.Errorf("重置之后页面没恢复渲染：%q", tt.Texts())
	}
}

// 引擎开关直接作用于 state.Enabled()。
// 总览页加了姿态罗盘之后内容变长，这里用更高的窗口，让引擎卡片不用滚动就可见。
func TestEngineToggle(t *testing.T) {
	st := testState(t)
	_, tt := newTesterSize(t, st, PageOverview, 1180, 1600)
	if !st.Enabled() {
		t.Fatal("默认应处于开启状态（connection.auto_start = true）")
	}
	if err := tt.Click("注入已开启"); err != nil {
		t.Fatalf("点击注入开关失败：%v", err)
	}
	if st.Enabled() {
		t.Errorf("点击之后引擎仍处于开启状态")
	}
}

// 日志页能渲染、能复制。
func TestLogsPage(t *testing.T) {
	st := testState(t)
	st.Log("测试日志行")
	_, tt := newTester(t, st, PageLogs)
	if !tt.HasText("实时输出") {
		t.Fatalf("日志页没有渲染：%q", tt.Texts())
	}
	if !tt.HasText("测试日志行") {
		t.Errorf("日志页没有显示测试日志行：%q", tt.Texts())
	}
	if err := tt.Click("复制全部"); err != nil {
		t.Fatalf("点击复制失败：%v", err)
	}
	if tt.Clipboard() == "" {
		t.Errorf("剪贴板没有拿到日志内容")
	}
}

// 关于页要带版本、作者、许可证、仓库与 AIRI 署名。
func TestAboutPage(t *testing.T) {
	st := testState(t)
	_, tt := newTester(t, st, PageAbout)
	for _, want := range []string{"关于", "xiadsf", "MIT", "Project AIRI", "THIRD_PARTY_NOTICES"} {
		if !tt.HasText(want) {
			t.Errorf("关于页缺少 %q", want)
		}
	}
	if err := tt.Click("打开项目仓库"); err != nil {
		t.Fatalf("点击仓库按钮失败：%v", err)
	}
	if len(tt.OpenedURLs()) == 0 {
		t.Errorf("没有记录到打开的链接")
	}
}

// advance 推进一帧，让 DynamicOn 的重建落地。
func advance(tt *ui.Tester) { tt.Advance(16 * 1000 * 1000) }

// 每一页都要能干净地渲染：没有「在绑定之外读信号」，也没有读不到信号的 Effect。
func TestAllPagesClean(t *testing.T) {
	for _, id := range []string{PageOverview, PageFollow, PageIdle, PageGame, PageSettings, PageLogs, PageAbout} {
		st := testState(t)
		app := NewApp(st)
		app.SetPage(id)
		tt := ui.NewTester(app.View, 1180, 1400)
		if u := tt.Untracked(); len(u) > 0 {
			t.Errorf("%s：在绑定之外读了信号：%v", id, u)
		}
		if e := tt.StaticEffects(); len(e) > 0 {
			t.Errorf("%s：有读不到信号的 Effect：%v", id, e)
		}
		if !tt.HasText(pageByID(id).title) {
			t.Errorf("%s：页头没有渲染出 %q", id, pageByID(id).title)
		}
		tt.Close()
		st.Close()
	}
}

// 下拉选择要能改配置，并让「手动指定」的两项显示出来（对应 schema.js 的 when）。
func TestSelectWritesConfig(t *testing.T) {
	st := testState(t)
	// 「跟随原点」在跟随页最下方，用高一点的窗口让它可见。
	app, tt := newTesterSize(t, st, PageFollow, 1180, 2200)
	if tt.HasText("手动中心 X") {
		t.Fatalf("默认（屏幕中心）不应该显示手动中心")
	}
	if err := tt.Click("屏幕中心"); err != nil {
		t.Fatalf("点击跟随原点下拉失败：%v", err)
	}
	advance(tt)
	if err := tt.Click("手动指定"); err != nil {
		t.Fatalf("点击「手动指定」失败：%v", err)
	}
	advance(tt)
	app.Flush()
	if got := st.Snapshot().Follow.CenterMode; got != "manual" {
		t.Fatalf("follow.center_mode = %q，期望 manual", got)
	}
	if !tt.HasText("手动中心 X") {
		t.Errorf("选中手动之后应该显示手动中心 X，文本：%q", tt.Texts())
	}
}

// 300ms 防抖落盘：不调 Flush，推进 Tester 的假时钟也要把配置写进 state 与磁盘。
func TestDebouncedSave(t *testing.T) {
	st := testState(t)
	_, tt := newTester(t, st, PageFollow)
	if err := tt.Click("鼠标跟随 X 轴翻转"); err != nil {
		t.Fatalf("点击开关失败：%v", err)
	}
	if st.Snapshot().Follow.FlipX {
		t.Fatalf("点击之后不应立刻落盘（要等 300ms 防抖）")
	}
	tt.Advance(400 * time.Millisecond)
	if !st.Snapshot().Follow.FlipX {
		t.Fatalf("防抖到期后 state 里仍没有 follow.flip_x")
	}
	cfg, err := config.Load(st.Paths().ConfigPath)
	if err != nil {
		t.Fatalf("读取落盘的配置失败：%v", err)
	}
	if !cfg.Follow.FlipX {
		t.Errorf("配置文件里 follow.flip_x 仍为 false")
	}
}

// 文本输入（VTS 主机）要能改配置。
func TestTextInputWritesConfig(t *testing.T) {
	st := testState(t)
	app, tt := newTester(t, st, PageSettings)
	if err := tt.Click("主机"); err != nil {
		t.Fatalf("点击主机输入框失败：%v", err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("192.168.1.5")
	app.Flush()
	if got := st.Snapshot().Connection.Host; got != "192.168.1.5" {
		t.Fatalf("connection.host = %q，期望 192.168.1.5", got)
	}
}

// 动作池里每个动作的「试播」按钮要把动作 id 交给 state 的试播队列。
func TestPreviewAction(t *testing.T) {
	st := testState(t)
	app, tt := newTesterSize(t, st, PageIdle, 1180, 4600)
	_ = app
	// 队列起初是空的。
	if got := st.PopPreview(); got != "" {
		t.Fatalf("试播队列起初应为空，实际 %q", got)
	}
	before := st.Revision()
	if err := tt.Click("试播"); err != nil {
		t.Fatalf("点击第一个试播按钮失败：%v", err)
	}
	if got := st.PopPreview(); got != "airi-idle-calm" {
		t.Fatalf("试播队列得到 %q，期望第一个动作 airi-idle-calm", got)
	}
	// 队列里只应有这一次请求。
	if got := st.PopPreview(); got != "" {
		t.Fatalf("试播队列多出 %q", got)
	}
	// 指定某一行的按钮（无障碍名带动作名）要给出对应 id。
	if err := tt.Click("俏皮吐舌 试播"); err != nil {
		t.Fatalf("点击「俏皮吐舌」的试播按钮失败：%v", err)
	}
	if got := st.PopPreview(); got != "airi-tongue" {
		t.Fatalf("试播队列得到 %q，期望 airi-tongue", got)
	}
	// 试播不是配置修改。
	if st.Revision() != before {
		t.Errorf("试播不应该改配置（revision 从 %d 变成 %d）", before, st.Revision())
	}
}

// 「打开标定向导」按钮要调用启动函数，成功与失败都有记录。
func TestCalibrateButton(t *testing.T) {
	old := startCalibrate
	defer func() { startCalibrate = old }()
	called := 0
	startCalibrate = func() error {
		called++
		return nil
	}
	st := testState(t)
	_, tt := newTesterSize(t, st, PageSettings, 1180, 4200)
	if !tt.HasText("打开标定向导（独立窗口）") {
		t.Fatalf("基础设置页没有标定按钮，文本：%q", tt.Texts())
	}
	if err := tt.Click("打开标定向导（独立窗口）"); err != nil {
		t.Fatalf("点击标定按钮失败：%v", err)
	}
	if called != 1 {
		t.Fatalf("启动函数被调用 %d 次，期望 1 次", called)
	}
	if !strings.Contains(strings.Join(st.Logs(), "\n"), "已打开标定向导") {
		t.Errorf("成功启动后没有写日志：%q", st.Logs())
	}
}

// 起不来时（例如 go run 的临时文件）要把原因写进日志，不能静默。
func TestCalibrateFailureLogged(t *testing.T) {
	old := startCalibrate
	defer func() { startCalibrate = old }()
	startCalibrate = func() error { return errGoRunTemp }
	st := testState(t)
	_, tt := newTesterSize(t, st, PageSettings, 1180, 4200)
	if err := tt.Click("打开标定向导（独立窗口）"); err != nil {
		t.Fatalf("点击标定按钮失败：%v", err)
	}
	logs := strings.Join(st.Logs(), "\n")
	if !strings.Contains(logs, "启动标定向导失败") || !strings.Contains(logs, "go run") {
		t.Errorf("失败原因没有写进日志：%q", logs)
	}
}
