package ui

import (
	"github.com/egoist/mygo/ui"

	s "github.com/egoist/mygo/style"

	"vtsmc/internal/version"
)

// airiAttribution 是上游 Project AIRI 的原始署名，与 version.py 的
// AIRI_ATTRIBUTION 一致。
const airiAttribution = "Portions of the Live2D motion algorithms and MAGIC keyframe dataset are " +
	"adapted from Project AIRI (https://github.com/moeru-ai/airi), " +
	"Copyright (c) 2024-PRESENT Neko Ayaka / Moeru AI Project AIRI Team, " +
	"licensed under the MIT License."

func (a *App) aboutPage() {
	ui.Column().Style(s.Of(s.Gap(16), s.Align(s.Center), s.Padding(8, 0, 0, 0))).Children(func() {
		ui.Box().Style(heroLogoStyle).Children(func() {
			ui.Text("模").Style(heroLogoTextStyle)
		})
		ui.Text(version.AppName).Style(titleStyle)
		ui.Text("无面捕、纯本地、原生桌面界面").Style(subStyle)
		ui.Row().Style(s.Direction(s.Horizontal), s.Gap(8)).Children(func() {
			ui.Badge("v" + version.AppVersion)
			ui.Badge("Go + MyGo")
			ui.Badge(version.AppLicense)
		})
	})

	a.card("项目信息", "", func() {
		kvRow("名称", version.AppName)
		kvRow("版本", version.AppVersion)
		kvRow("作者", version.AppAuthor)
		kvRow("许可证", version.AppLicense)
		kvRow("仓库", version.AppRepoURL)
		buttons(func() {
			ui.Button("打开项目仓库").OnClick(func() {
				if c := ui.Current(); c != nil {
					c.OpenURL(version.AppRepoURL)
				}
			})
			ui.Button("打开上游 AIRI").OnClick(func() {
				if c := ui.Current(); c != nil {
					c.OpenURL("https://github.com/moeru-ai/airi")
				}
			})
		})
	})

	a.card("技术实现", "", func() {
		a.bullets([]string{
			"数据与算法来源：移植 / 改编自 Project AIRI 的 use-live2d-motion-magic 关键帧数据集，以及 focus-bias / eye-motions / gaze / motion-control-spring / beat-sync 数值逻辑，并参考 Cubism EyeBlink / CubismBreath 行为。",
			"驱动方式：VTube Studio Public API（WebSocket 127.0.0.1:8001），InjectParameterDataRequest 注入内置 tracking 参数；每帧只发不收 + 后台接收器丢弃回包，实测稳定 60fps。",
			"架构：随机动作是始终播放的底盘，鼠标跟随是可配置进出平滑度的叠加层；两者不再互斥。",
			"界面：Go 重写版用 MyGo 的原生 UI（纯 Go 绘制，不用 HTML / JS），与引擎同进程共享状态，无外部 HTTP / 无 IPC。",
		})
	})

	a.card("开源许可与版权署名", "", func() {
		a.bullets([]string{
			"本项目（VTS 无面捕插件 / VTS-Mouse-Control）：Copyright (c) 2026 xiadsf，采用 MIT License 开源（https://github.com/xiadsf/VTS-Mouse-Control），详见根目录 LICENSE。",
			"上游项目 AIRI 原始署名与版权保留：Project AIRI（https://github.com/moeru-ai/airi）— Copyright (c) 2024-PRESENT Neko Ayaka / Moeru AI Project AIRI Team，MIT License。",
			"Go 重写版使用的第三方组件（MyGo、coder/websocket、golang.org/x/sys 等）完整版权与条款文本见随包附带的 THIRD_PARTY_NOTICES.md。",
		})
		ui.Divider()
		ui.Text(airiAttribution).Style(codeStyle)
	})
}
