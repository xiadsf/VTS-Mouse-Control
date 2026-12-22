package ui

import (
	"fmt"
	"strconv"

	"github.com/egoist/mygo/ui"

	s "github.com/egoist/mygo/style"

	"vtsmc/internal/state"
)

func (a *App) overviewPage() {
	a.overviewPose()
	a.overviewTiles()
	a.overviewLive()
	a.overviewEngine()
	a.overviewModel()
	a.overviewQuick()
	a.overviewHelp()
}

// overviewPose 是总览页唯一的视觉时刻：姿态罗盘 + 四个当前状态读数。
func (a *App) overviewPose() {
	a.card("姿态", "最后一帧实际注入 VTS 的三轴角度", func() {
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(24), s.Wrap(true)).Children(func() {
			ui.Column().Style(s.Gap(12)).Children(func() {
				a.headDial()
				a.angleRow()
			})
			ui.Column().Style(s.Gap(12), s.Grow(1), s.MinWidth(0)).Children(func() {
				kvRow("当前动作", a.status(func(st state.Status) string { return orDash(st.CurrentAction) }))
				kvRow("跟随权重", a.status(func(st state.Status) string { return fmt.Sprintf("%.2f", st.FollowWeight) }))
				kvRow("输入模式", a.status(func(st state.Status) string { return orDash(st.InputMode) }))
				kvRow("混合状态", a.status(func(st state.Status) string { return orDash(st.Blend) }))
			})
		})
	})
}

// overviewTiles 是顶部四个数据方块：连接 / 帧率 / 叠加权重 / 动作池。
func (a *App) overviewTiles() {
	ui.Row().Style(s.Direction(s.Horizontal), s.Gap(12), s.Align(s.Stretch), s.Wrap(true)).Children(func() {
		a.tile("连接",
			a.status(func(st state.Status) string { return onOff(st.Connected, "已连接", "未连接") }),
			func() string { return fmt.Sprintf("%s:%d", a.connHost(), a.connPort()) },
		)
		a.tile("帧率",
			a.status(func(st state.Status) string { return fmt.Sprintf("%.0f FPS", st.FPS) }),
			func() string { return fmt.Sprintf("目标 %d Hz", a.tickHz()) },
		)
		a.tile("叠加权重",
			a.status(func(st state.Status) string { return fmt.Sprintf("%.2f", st.FollowWeight) }),
			a.status(func(st state.Status) string { return orDash(st.Blend) }),
		)
		a.tile("动作池",
			func() string {
				on, total := a.enabledActions()
				return fmt.Sprintf("%d / %d", on, total)
			},
			func() string { return fmt.Sprintf("共 %d 个动作", len(a.actionOrder)) },
		)
	})
}

func (a *App) overviewLive() {
	a.card("实时数据", "每 0.5 秒刷新", func() {
		kvRow("鼠标坐标", a.status(func(st state.Status) string { return orDash(st.Mouse) }))
		kvRow("归一化输入", a.status(func(st state.Status) string { return orDash(st.Normalized) }))
		kvRow("MAGIC 曲线", a.status(func(st state.Status) string { return orDash(st.Curve) }))
		kvRow("收发帧数", a.status(func(st state.Status) string {
			return fmt.Sprintf("%d 发 / %d 收", st.Sent, st.Recv)
		}))
		kvRow("运行时长", a.status(func(st state.Status) string { return orDash(st.Uptime) }))
		kvRow("输入模式", a.status(func(st state.Status) string { return orDash(st.InputMode) }))
		ui.Divider()
		kvRow("配置文件", a.status(func(st state.Status) string { return st.ConfigPath }))
	})
}

func (a *App) overviewEngine() {
	a.card("引擎", "开关注入、重新读取模型信息、重启引擎", func() {
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(12)).Children(func() {
			ui.Toggle(a.engineOn, "").Label("注入开关").Children(func() {
				ui.Text(func() string {
					if a.engineOn.Get() {
						return "注入已开启"
					}
					return "注入已暂停"
				})
			})
			ui.Text("暂停后引擎仍连接 VTS，但不再写入参数").Style(hintStyle)
		})
		buttons(func() {
			ui.Button("从 VTS 读取表情与热键").OnClick(func() {
				a.st.RequestProbe()
				a.log("已请求引擎读取 VTS 表情 / 热键列表……")
			})
			ui.PrimaryButton("一键重启引擎").OnClick(func() {
				a.engineOn.Set(true)
				a.st.RequestRestart()
				a.log("已请求重启引擎")
			})
		})
	})
}

func (a *App) overviewModel() {
	a.card("当前模型", "模型名 / ID 来自连接时的 CurrentModelRequest；热键与表情数需要点一次「从 VTS 读取」", func() {
		kvRow("模型", a.status(func(st state.Status) string { return orDash(st.Model) }))
		kvRow("模型 ID", a.status(func(st state.Status) string { return orDash(st.ModelID) }))
		kvRow("参数数量", a.status(func(st state.Status) string { return strconv.Itoa(st.ModelParams) }))
		kvRow("表情数量", a.status(func(st state.Status) string { return strconv.Itoa(st.ModelExpressions) }))
		kvRow("热键数量", a.status(func(st state.Status) string { return strconv.Itoa(st.ModelHotkeys) }))
	})
}

// overviewQuick 复刻原界面总览页的快捷开关，直接绑定各页的同一份信号。
func (a *App) overviewQuick() {
	a.card("快捷开关", "", func() {
		for _, key := range []string{
			"follow.flip_x", "follow.flip_y", "idle.enabled", "motion.blink_enabled",
		} {
			if f := a.fields[key]; f != nil {
				a.widget(f)
			}
		}
	})
}

func (a *App) overviewHelp() {
	a.card("使用说明", "", func() {
		a.steps([]string{
			"在 VTube Studio 中打开 设置 → API → 开启 API（端口默认 8001），并加载模型。",
			"本程序启动后自动连接并请求授权（首次需在 VTS 弹窗点「允许」）。",
			"移动鼠标 → 跟随层按「进入过渡」柔和叠加到随机动作上；静止 → 按「退出过渡」柔和淡出，随机动作继续播放。",
			"所有设置修改后即时生效，无需重启；配置文件路径见「实时数据」。",
		})
	})
}

// connHost / connPort / tickHz 读的是基础设置页的同一份信号。
func (a *App) connHost() string { return a.fields["connection.host"].str.Get() }
func (a *App) connPort() int    { return int(a.fields["connection.port"].num.Get()) }
func (a *App) tickHz() int      { return int(a.fields["engine.tick_hz"].num.Get()) }

// enabledActions 数出当前启用的动作数（读信号，供绑定使用）。
func (a *App) enabledActions() (int, int) {
	on := 0
	for _, id := range a.actionOrder {
		if a.actions[id].enabled.Get() {
			on++
		}
	}
	return on, len(a.actionOrder)
}

// 姿态罗盘（unslop 第 8 层：界面上唯一的视觉时刻）。
//
// 产品真正的信号是「模型被推到什么角度」，但它原来只是一行文本。
// 这里用两个圆和一个指针把它画出来：环是仪表盘，橙点是视线落点（X/Y），
// 指针是歪头（Z）。颜色只在这里用一次强调色。
var (
	dialStyle = s.Of(
		s.Width(168), s.Height(168), s.Radius(84),
		s.Background(s.Palette.Background),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
	)
	dialNeedleStyle = s.Of(s.Width(2), s.Height(132), s.Radius(1), s.Background(s.Palette.Border))
	dialDotStyle    = s.Of(s.Width(12), s.Height(12), s.Radius(6), s.Background(s.Palette.Accent))
	dialHubStyle    = s.Of(s.Width(4), s.Height(4), s.Radius(2), s.Background(s.Palette.Border))
	angleLabelStyle = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	angleValueStyle = s.Of(s.FontSize(14), s.FontWeight(s.Medium), s.NoWrap(true))
)

// clampUnit 把 v 夹到 [-lo, lo] 再归一化到 [-1, 1]。
func clampUnit(v, lo float64) float64 {
	if lo <= 0 {
		return 0
	}
	if v > lo {
		v = lo
	}
	if v < -lo {
		v = -lo
	}
	return v / lo
}

// headDial 画姿态罗盘。它走 ui.Dynamic：tick 每 500ms 推进一次，
// 读到的新角度会重建这一小块，其它部分不动。
func (a *App) headDial() {
	ui.Dynamic(func() {
		_ = a.tick.Get()
		st, _ := a.st.StatusView()
		dx := clampUnit(st.HeadX, 30) * 64
		dy := clampUnit(st.HeadY, 18) * 64
		roll := st.HeadZ
		if roll > 45 {
			roll = 45
		}
		if roll < -45 {
			roll = -45
		}
		ui.ZStack().Style(dialStyle).Children(func() {
			ui.Box().Style(dialNeedleStyle).Style(s.Rotate(float32(roll)))
			ui.Box().Style(dialHubStyle)
			ui.Box().Style(dialDotStyle).Style(s.Translate(float32(dx), float32(-dy)))
		})
	})
}

// angleRow 是三轴读数，固定在罗盘下方，等宽列对齐。
func (a *App) angleRow() {
	st, _ := a.st.StatusView()
	cell := func(label, value string) {
		ui.Column().Style(s.Gap(2), s.Grow(1)).Children(func() {
			ui.Text(label).Style(angleLabelStyle)
			ui.Text(value).Style(angleValueStyle)
		})
	}
	ui.Row().Style(s.Gap(16), s.Width(168)).Children(func() {
		cell("X 转头", fmtAngle(st.HeadX))
		cell("Y 俯仰", fmtAngle(st.HeadY))
		cell("Z 歪头", fmtAngle(st.HeadZ))
	})
}

// fmtAngle 统一成「+12.3°」的形式，正负号始终保留。
func fmtAngle(v float64) string { return fmt.Sprintf("%+.1f°", v) }
