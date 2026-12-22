package ui

import (
	"strconv"

	"github.com/egoist/mygo/ui"

	s "github.com/egoist/mygo/style"
)

// 设计令牌（unslop 第 1、5、7 层）。
//
// 间距全部落在 4px 网格：组内 8、组间 20、页面 24、卡片内 16。
// 字号只有五档：12 元信息 / 13 正文 / 14 卡片标题 / 20 页标题 / 28 主数值。
// 圆角按尺寸分：控件 8（主题里的 Radius）、卡片 14、面板 16。
// 颜色一律走 s.Palette，深浅两套由 theme.go 定义。
var (
	rootStyle = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Direction(s.Horizontal))

	sidebarStyle = s.Of(
		s.Width(240), s.Height(s.Fill), s.Gap(2), s.PaddingY(12),
		s.BorderWidth(0, 1, 0, 0), s.BorderColor(s.Palette.Border),
	)

	// logoStyle 是产品标记：一个方形、一个汉字，不用渐变、不加发光。
	logoStyle = s.Of(
		s.Background(s.Palette.Accent), s.Width(28), s.Height(28), s.Radius(8),
		s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
	)

	logoTextStyle = s.Of(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(s.Palette.AccentText))

	// heroLogoStyle 是「关于」页的大号产品标记。
	heroLogoStyle = s.Of(
		s.Background(s.Palette.Accent), s.Width(56), s.Height(56), s.Radius(16),
		s.Align(s.Center), s.Justify(s.Center),
	)
	heroLogoTextStyle = s.Of(s.FontSize(28), s.FontWeight(s.Bold), s.TextColor(s.Palette.AccentText))

	headerStyle = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(12),
		s.Padding(16, 24, 16, 24),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
	)

	bodyStyle = s.Of(
		s.Width(s.Fill), s.MaxWidth(1080), s.Padding(24), s.Gap(24),
	)

	titleStyle    = s.Of(s.FontSize(20), s.FontWeight(s.Semibold), s.LineHeight(1.3))
	subStyle      = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.6))
	hintStyle     = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.6))
	tinyStyle     = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.5))
	bodyTextStyle = s.Of(s.FontSize(13), s.LineHeight(1.6))

	// readoutStyle 是右对齐的数值列：定宽、不换行、固定小数位，
	// 刷新时不会把同一行文字挤来挤去。
	readoutStyle = s.Of(
		s.FontSize(13), s.TextColor(s.Palette.Text),
		s.Width(96), s.TextAlign(s.End), s.NoWrap(true),
	)

	cardStyle = s.Of(
		s.Background(s.Palette.Surface), s.Radius(14), s.Padding(20), s.Gap(16),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	)
	cardTitleStyle = s.Of(s.FontSize(14), s.FontWeight(s.Semibold), s.LineHeight(1.4))
	cardSubStyle   = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.6))

	tileStyle = s.Of(
		s.Background(s.Palette.Surface), s.Radius(14), s.Padding(16), s.Gap(4),
		s.Grow(1), s.MinWidth(140), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	)
	tileValueStyle   = s.Of(s.FontSize(28), s.FontWeight(s.Semibold), s.LineHeight(1.15), s.NoWrap(true))
	tileCaptionStyle = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))

	kvLabelStyle = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Width(132), s.NoShrink(true), s.LineHeight(1.6))
	kvValueStyle = s.Of(s.FontSize(13), s.Grow(1), s.MinWidth(0), s.LineHeight(1.6))

	logLineStyle = s.Of(s.FontSize(12), s.TextColor(s.Palette.Text), s.Width(s.Fill), s.LineHeight(1.5))
	logBoxStyle  = s.Of(
		s.Height(480), s.Padding(12), s.Radius(12), s.Gap(2),
		s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	)
	codeStyle = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))

	dangerButtonStyle = s.Of(s.TextColor(s.Palette.Danger))
	smallButtonStyle  = s.Of(s.FontSize(12), s.Padding(4, 12))
	navFootStyle      = s.Of(s.Gap(8), s.Padding(16))
)

// card 画一张卡片：标题 + 说明 + 内容。
func (a *App) card(title, sub string, body func()) {
	ui.Column().Style(cardStyle).Children(func() {
		if title != "" || sub != "" {
			ui.Column().Style(s.Gap(4)).Children(func() {
				if title != "" {
					ui.Text(title).Style(cardTitleStyle)
				}
				if sub != "" {
					ui.Text(sub).Style(cardSubStyle)
				}
			})
		}
		ui.Column().Style(s.Gap(12)).Children(body)
	})
}

// kvRow 是一行「标签 → 值」，标签一列、值一列，所有行都对齐。
func kvRow[V ui.StringValue](label string, value V) {
	ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(12)).Children(func() {
		ui.Text(label).Style(kvLabelStyle)
		ui.Text(value).Style(kvValueStyle)
	})
}

// tile 是总览页顶部的一个数据方块：标签、一个主数值、一行说明。
func (a *App) tile(label string, value func() string, caption func() string) {
	ui.Column().Style(tileStyle).Children(func() {
		ui.Text(label).Style(hintStyle)
		ui.Text(value).Style(tileValueStyle)
		ui.Text(caption).Style(tileCaptionStyle)
	})
}

// steps 是按序号排列的使用说明。
func (a *App) steps(items []string) {
	for i, item := range items {
		n := i + 1
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(8)).Children(func() {
			ui.Text(strconv.Itoa(n) + ".").Style(s.Of(hintStyle, s.Width(20), s.NoShrink(true)))
			ui.Text(item).Style(s.Of(bodyTextStyle, s.Grow(1), s.MinWidth(0)))
		})
	}
}

// bullets 是无序说明。
func (a *App) bullets(items []string) {
	for _, item := range items {
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(8)).Children(func() {
			ui.Text("·").Style(s.Of(hintStyle, s.Width(12), s.NoShrink(true)))
			ui.Text(item).Style(s.Of(bodyTextStyle, s.Grow(1), s.MinWidth(0)))
		})
	}
}

// note 是一段浅色的补充说明。
func note(text string) { ui.Text(text).Style(hintStyle) }

// callout 是一段提示。用中性表面 + hairline，强调色只留给主操作与罗盘指针，
// 不在提示条上摊开。
func callout(text string) {
	ui.Row().Style(s.Of(
		s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(8),
		s.Padding(12, 16, 12, 16), s.Radius(12),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	)).Children(func() {
		ui.Text(text).Style(s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Grow(1), s.MinWidth(0), s.LineHeight(1.6)))
	})
}

// buttons 是一排按钮。
func buttons(fn func()) {
	ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(fn)
}
