// Package ui 是 VTS 无面捕插件的原生控制面板：用 MyGo（github.com/egoist/mygo）
// 的 ui 包直接绘制，不经过 HTML / JS。
//
// 页面与原 pywebview 版（gui.py + webui/）逐页对应：
// 总览 / 鼠标跟随 / 待机动作 / 全屏游戏 / 基础设置 / 运行日志 / 关于。
//
// 所有修改即时生效并自动保存：每个控件有自己的信号，一个 Effect 把信号同步进
// 「编辑中的配置」，再防抖 300ms 调 state.Replace 落盘（对应原实现的
// schedule_save / flush_save，串行化写入，避免并发写坏配置）。
package ui

import (
	"encoding/json"
	"log"
	"path/filepath"
	"reflect"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	s "github.com/egoist/mygo/style"

	"vtsmc/internal/config"
	"vtsmc/internal/state"
	"vtsmc/internal/version"
)

// 页面标识，与 --page= 的取值一致。
const (
	PageOverview = "overview"
	PageFollow   = "follow"
	PageIdle     = "idle"
	PageGame     = "game"
	PageSettings = "settings"
	PageLogs     = "logs"
	PageAbout    = "about"
)

const (
	// saveDebounce 是落盘防抖，与原实现 SAVE_DEBOUNCE_S = 0.3 一致。
	saveDebounce = 300 * time.Millisecond
	// pollInterval 是状态区与日志的刷新周期。
	pollInterval = 500 * time.Millisecond
)

// pageDef 描述一页：标题、说明，以及「重置本页」要恢复的配置节
// （对应 gui.py 的 PAGE_SECTIONS）。
type pageDef struct {
	id       string
	title    string
	sub      string
	sections []string
}

var pageDefs = []pageDef{
	{PageOverview, "总览", "无需面捕，用鼠标驱动 VTube Studio 的 Live2D 模型", nil},
	{PageFollow, "鼠标跟随", "轴向翻转、输出上下限与跟随手感", []string{"follow"}},
	{PageIdle, "待机动作", "动作池始终播放，鼠标跟随叠加在其之上", []string{"idle"}},
	{PageGame, "全屏游戏", "全屏下光标被锁定，改用 Raw Input 相对位移驱动", []string{"game"}},
	{PageSettings, "基础设置", "连接、引擎帧率、AIRI 微动作与安全限幅", []string{
		"connection", "engine", "focus", "spring", "beat", "blend", "safe", "emotion", "motion",
	}},
	{PageLogs, "运行日志", "引擎实时输出，最近 200 行", nil},
	{PageAbout, "关于", "项目背景与技术实现", nil},
}

func pageByID(id string) pageDef {
	for _, p := range pageDefs {
		if p.id == id {
			return p
		}
	}
	return pageDefs[0]
}

// Run 在主线程打开控制面板窗口；page 为空时打开「总览」，否则打开指定页。
//
// 它阻塞到窗口关闭，返回后调用方才可以退出进程。
func Run(st *state.State, page string) {
	app := NewApp(st)
	app.SetPage(page)
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:     version.AppName + " v" + version.AppVersion,
			Width:     1180,
			Height:    800,
			MinWidth:  960,
			MinHeight: 620,
			// 记住窗口位置与大小。
			StateKey: "vtsmc-main",
			Content:  ui.View(app.View),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Printf("控制面板启动失败：%v", err)
	}
}

// App 是控制面板的全部状态：页面信号、每个配置项自己的信号，
// 以及防抖落盘用的「编辑中配置」。
type App struct {
	st *state.State

	page *ui.Signal[string]
	// tick 是 500ms 心跳：状态区、日志列表读它来决定何时重算。
	tick *ui.Signal[int]

	engineOn *ui.Signal[bool]
	// logSkip 是「清空显示」的位置：日志本身在 state 里，这里只藏起之前的行。
	logSkip *ui.Signal[int]

	secWork, secConfig, secOther *ui.Signal[bool]

	// fields 按 key 索引全部配置项，allFields 保持声明顺序。
	fields    map[string]*field
	allFields []*field

	actions     map[string]*actionSignals
	actionOrder []string

	mu         sync.Mutex
	draft      config.Config
	dirty      bool
	saveGen    int64
	saveCancel func()

	ctx        *ui.Context
	cancelPoll func()
}

// NewApp 构造控制面板。它在创建窗口之前调用，只建信号，不建元素。
func NewApp(st *state.State) *App {
	if st == nil {
		panic("ui.NewApp: st 不能为 nil")
	}
	cfg := st.Snapshot()
	a := &App{
		st:        st,
		page:      ui.NewSignal(PageOverview),
		tick:      ui.NewSignal(0),
		engineOn:  ui.NewSignal(st.Enabled()),
		logSkip:   ui.NewSignal(0),
		secWork:   ui.NewSignal(true),
		secConfig: ui.NewSignal(true),
		secOther:  ui.NewSignal(true),
		fields:    map[string]*field{},
		actions:   map[string]*actionSignals{},
		draft:     cfg.Clone(),
	}
	a.addFields(followFields())
	a.addFields(idleFields())
	a.addFields(gameFields())
	a.addFields(settingsFields())
	a.buildActions(&cfg)
	for _, f := range a.allFields {
		f.seed(&cfg)
	}
	for _, id := range a.actionOrder {
		a.actions[id].seed(&cfg)
	}
	return a
}

// addFields 登记一批配置项：建信号（取值由 NewApp 随后统一 seed）。
func (a *App) addFields(specs []spec) {
	for _, sp := range specs {
		if sp.key == "" {
			continue
		}
		if _, dup := a.fields[sp.key]; dup {
			panic("ui: 配置项 key 重复：" + sp.key)
		}
		f := newField(sp)
		a.fields[f.key] = f
		a.allFields = append(a.allFields, f)
	}
}

// View 是窗口内容：侧边栏 + 页头 + 可滚动的页身。
func (a *App) View() {
	a.ctx = ui.Current()
	// 自建主题：暖石墨中性阶 + 铜橙强调色，跟随系统浅色 / 深色外观。
	a.ctx.SetThemes(lightTheme(), darkTheme())
	ui.Row().Style(rootStyle).Children(func() {
		ui.OnCleanup(func() {
			if a.cancelPoll != nil {
				a.cancelPoll()
				a.cancelPoll = nil
			}
			a.Flush()
		})
		a.bind()
		a.startPoll()
		a.sidebar()
		ui.Column().Style(s.Grow(1), s.Height(s.Fill), s.MinWidth(0)).Children(func() {
			ui.DynamicOn(a.page.Get, func(id string) { a.header(id) })
			ui.ScrollView().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Column().Style(bodyStyle).Children(func() {
					ui.DynamicOn(a.page.Get, func(id string) { a.body(id) })
				})
			})
		})
	})
}

// SetPage 切换页面；未知页面回到「总览」。
func (a *App) SetPage(id string) {
	if id == "" {
		a.page.Set(PageOverview)
		return
	}
	for _, p := range pageDefs {
		if p.id == id {
			a.page.Set(id)
			return
		}
	}
	a.page.Set(PageOverview)
}

// Page 返回当前页面标识。
func (a *App) Page() string { return a.page.Peek() }

// bind 把信号与状态连起来：一处同步配置，一处开关引擎。
func (a *App) bind() {
	ui.Effect(func() { a.applyEdits() })
	ui.Effect(func() {
		on := a.engineOn.Get()
		if a.st.Enabled() == on {
			return
		}
		a.st.SetEnabled(on)
		if on {
			a.log("注入已启动")
		} else {
			a.log("注入已暂停")
		}
	})
}

// startPoll 每 500ms 推进一次 tick，让状态区与日志自己重算。
func (a *App) startPoll() {
	c := a.ctx
	if c == nil {
		return
	}
	var arm func()
	arm = func() {
		a.cancelPoll = c.After(pollInterval, func() {
			a.tick.Update(func(v int) int { return v + 1 })
			arm()
		})
	}
	arm()
}

// applyEdits 把每个控件的值抄进「编辑中配置」，有变化就排一次防抖落盘。
// 它由 Effect 调用：读信号即订阅，任何控件变化都会重跑。
func (a *App) applyEdits() {
	a.mu.Lock()
	defer a.mu.Unlock()
	cur := a.draft
	next := cur.Clone()
	for _, f := range a.allFields {
		f.apply(&next)
	}
	for _, id := range a.actionOrder {
		a.actions[id].apply(&next)
	}
	if reflect.DeepEqual(cur, next) {
		return
	}
	a.draft = next
	a.dirty = true
	a.armSaveLocked()
}

// armSaveLocked 重排防抖定时器。调用方须持有 mu。
func (a *App) armSaveLocked() {
	if a.ctx == nil {
		return
	}
	a.saveGen++
	gen := a.saveGen
	if a.saveCancel != nil {
		a.saveCancel()
		a.saveCancel = nil
	}
	a.saveCancel = a.ctx.After(saveDebounce, func() {
		a.mu.Lock()
		stale := gen != a.saveGen
		a.saveCancel = nil
		a.mu.Unlock()
		if !stale {
			a.Flush()
		}
	})
}

// Flush 立即把编辑中的配置交给 state 并落盘，返回是否真的写了。
// 测试在点击之后调用它，就不必等 300ms 防抖。
func (a *App) Flush() bool {
	a.mu.Lock()
	if !a.dirty {
		a.mu.Unlock()
		return false
	}
	cfg := a.draft.Clone()
	a.dirty = false
	a.mu.Unlock()

	// 落盘前再走一遍 sanitize：夹取范围、校验枚举、保持 min <= max，
	// 与原实现「_coerce 之后仍会 sanitize」一致。
	if raw, err := json.Marshal(cfg); err == nil {
		if clean, serr := config.Sanitize(raw); serr == nil {
			cfg = clean
		}
	}
	a.st.Replace(cfg)
	return true
}

// Reload 从 state 重新读配置并刷新全部控件（恢复默认之后调用）。
func (a *App) Reload() {
	cfg := a.st.Snapshot()
	a.mu.Lock()
	a.draft = cfg.Clone()
	a.dirty = false
	a.mu.Unlock()
	for _, f := range a.allFields {
		f.seed(&cfg)
	}
	for _, id := range a.actionOrder {
		a.actions[id].seed(&cfg)
	}
	a.engineOn.Set(a.st.Enabled())
}

// ResetSections 恢复若干配置节的默认值（对应原实现的 reset_page）。
func (a *App) ResetSections(sections ...string) {
	if len(sections) == 0 {
		return
	}
	cfg := a.st.Snapshot()
	d := config.Defaults()
	for _, sec := range sections {
		cfg.SetSection(sec, d)
	}
	a.st.Replace(cfg)
	a.Reload()
	a.log("已恢复默认：" + joinSections(sections))
}

// ResetAll 恢复全部默认值。
func (a *App) ResetAll() {
	a.st.Replace(config.Defaults())
	a.Reload()
	a.log("已恢复全部默认设置")
}

func joinSections(sections []string) string {
	out := ""
	for i, sec := range sections {
		if i > 0 {
			out += "、"
		}
		out += sec
	}
	return out
}

func (a *App) log(msg string) { a.st.Log(msg) }

// status 返回一个绑定：读 tick 以便定时重算，再取一次运行状态。
func (a *App) status(fn func(state.Status) string) func() string {
	return func() string {
		a.tick.Get()
		st, _ := a.st.StatusView()
		return fn(st)
	}
}

func (a *App) header(id string) {
	d := pageByID(id)
	ui.Row().Style(headerStyle).Children(func() {
		ui.Column().Style(s.Gap(4), s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text(d.title).Style(titleStyle)
			ui.Text(d.sub).Style(subStyle)
		})
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text("改动即时生效并自动保存").Style(hintStyle)
			if len(d.sections) > 0 {
				secs := d.sections
				ui.Button("重置本页").Style(dangerButtonStyle).OnClick(func() {
					a.ResetSections(secs...)
				})
			}
		})
	})
}

func (a *App) sidebar() {
	ui.Column().Style(sidebarStyle).Children(func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Padding(16, 16, 8, 16)).Children(func() {
			ui.Box().Style(logoStyle).Children(func() {
				ui.Text("模").Style(logoTextStyle)
			})
			ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Text(version.AppName).Style(cardTitleStyle)
				ui.Text("v" + version.AppVersion).Style(hintStyle)
			})
		})
		ui.Sidebar(a.page, func() {
			ui.SidebarSection("工作台", a.secWork, func() {
				ui.SidebarItem(PageOverview, nil, "总览")
			})
			ui.SidebarSection("配置", a.secConfig, func() {
				ui.SidebarItem(PageFollow, nil, "鼠标跟随")
				ui.SidebarItem(PageIdle, nil, "待机动作")
				ui.SidebarItem(PageGame, nil, "全屏游戏")
				ui.SidebarItem(PageSettings, nil, "基础设置")
			})
			ui.SidebarSection("其他", a.secOther, func() {
				ui.SidebarItem(PageLogs, nil, "运行日志")
				ui.SidebarItem(PageAbout, nil, "关于")
			})
		}).Style(s.Grow(1), s.Width(s.Fill))
		ui.Divider()
		ui.Column().Style(navFootStyle).Children(func() {
			ui.Button("恢复全部默认").Style(dangerButtonStyle).OnClick(func() { a.ResetAll() })
			ui.Text("配置：" + filepath.Base(a.st.Paths().ConfigPath)).Style(tinyStyle).Tooltip(a.st.Paths().ConfigPath)
		})
	})
}

func (a *App) body(id string) {
	switch id {
	case PageOverview:
		a.overviewPage()
	case PageFollow:
		a.controlPage(a.followSections())
	case PageIdle:
		a.idlePage()
	case PageGame:
		a.controlPage(a.gameSections())
	case PageSettings:
		a.controlPage(a.settingsSections())
	case PageLogs:
		a.logsPage()
	case PageAbout:
		a.aboutPage()
	default:
		a.overviewPage()
	}
}

// controlPage 按分节渲染一组配置项：每节一张卡片。
func (a *App) controlPage(sections []section) {
	for _, sec := range sections {
		a.card(sec.title, sec.sub, func() {
			for _, key := range sec.keys {
				f := a.fields[key]
				if f == nil {
					continue
				}
				a.widget(f)
			}
			if sec.extra != nil {
				sec.extra()
			}
			if sec.note != "" {
				ui.Text(sec.note).Style(hintStyle)
			}
		})
	}
}

// section 是一张配置卡片。
type section struct {
	title string
	sub   string
	keys  []string
	extra func()
	note  string
}

// orDash 把状态里的空字符串换成「—」。
func orDash(v string) string {
	if v == "" {
		return "—"
	}
	return v
}

// onOff 是「已连接 / 未连接」之类的布尔文案。
func onOff(v bool, yes, no string) string {
	if v {
		return yes
	}
	return no
}
