package ui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 视觉方向（unslop）：克制、精确、有一点温度。
//
// 世界取「深夜直播间的仪表与台灯」：中性色是暖石墨（不是纯灰，也不是冷墨），
// 全局只留一个铜橙色的亮点，用在主操作、选中态和罗盘指针上。
// 其余部分是安静的：分层靠表面阶与 1px hairline，不靠阴影和发光。
//
// 字体：Windows 上为中文设计的 UI 字族 Microsoft YaHei UI。默认字体是
// 系统字族，中文会逐字回退到别的字，行内字重与字宽不一致（这正是 CJK
// 排版里最显廉价的一处）。
const (
	appFontFamily = "Microsoft YaHei UI"
	appRadius     = 8 // 控件基准圆角；卡片 14、面板 16 在 widgets.go 里分
)

// lightTheme 是浅色外观：纸上暖灰，铜橙偏深以保证白字对比度。
func lightTheme() *ui.Theme {
	return &ui.Theme{
		Dark:           false,
		Background:     s.Hex("#f7f4ee"),
		Surface:        s.Hex("#fdfbf7"),
		SurfaceHover:   s.Hex("#f1ece2"),
		SurfacePressed: s.Hex("#e8e1d4"),
		Border:         s.Hex("#e2dbcd"),
		Text:           s.Hex("#1f1b16"),
		TextMuted:      s.Hex("#6f6659"),
		Accent:         s.Hex("#a75b23"),
		AccentHover:    s.Hex("#96511e"),
		AccentPressed:  s.Hex("#7f4518"),
		AccentText:     s.Hex("#fffaf2"),
		Danger:         s.Hex("#dc2626"),
		Warning:        s.Hex("#b45309"),
		Success:        s.Hex("#16a34a"),
		Selection:      s.Hex("#f0dcc4"),
		Focus:          s.Hex("#a75b23"),
		Scrollbar:      s.Hex("#d8cfbe"),
		Radius:         appRadius,
		FontSize:       13,
		Font:           appFontFamily,
		Spacing:        4,
	}
}

// darkTheme 是深色外观：夜里的一张桌子，铜橙是台灯。
func darkTheme() *ui.Theme {
	return &ui.Theme{
		Dark:           true,
		Background:     s.Hex("#14120f"),
		Surface:        s.Hex("#1b1916"),
		SurfaceHover:   s.Hex("#24211c"),
		SurfacePressed: s.Hex("#2c2823"),
		Border:         s.Hex("#322e28"),
		Text:           s.Hex("#efe9de"),
		TextMuted:      s.Hex("#a8a096"),
		Accent:         s.Hex("#d08a4e"),
		AccentHover:    s.Hex("#dda05f"),
		AccentPressed:  s.Hex("#b9753c"),
		AccentText:     s.Hex("#1a120b"),
		Danger:         s.Hex("#e5484d"),
		Warning:        s.Hex("#d9a441"),
		Success:        s.Hex("#4cc38a"),
		Selection:      s.Hex("#3a2c1f"),
		Focus:          s.Hex("#d08a4e"),
		Scrollbar:      s.Hex("#3a352e"),
		Radius:         appRadius,
		FontSize:       13,
		Font:           appFontFamily,
		Spacing:        4,
	}
}
