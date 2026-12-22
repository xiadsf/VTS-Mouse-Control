package ui

import (
	"strings"

	"github.com/egoist/mygo/ui"

	s "github.com/egoist/mygo/style"
)

// logLine 是一行日志；N 是它在 state 里的序号，用作 For 的 key。
type logLine struct {
	N    int
	Text string
}

// logRows 取「清空显示」之后的日志行，并读一次 tick 以便每 0.5 秒重算。
func (a *App) logRows() []logLine {
	a.tick.Get()
	_, logs := a.st.StatusView()
	skip := a.logSkip.Get()
	if skip < 0 {
		skip = 0
	}
	if skip > len(logs) {
		skip = len(logs)
	}
	out := make([]logLine, 0, len(logs)-skip)
	for i := skip; i < len(logs); i++ {
		out = append(out, logLine{N: i, Text: logs[i]})
	}
	return out
}

func (a *App) logsPage() {
	a.card("实时输出", "引擎输出，最近 200 行，每 0.5 秒刷新", func() {
		buttons(func() {
			ui.Button("清空显示").OnClick(func() {
				_, logs := a.st.StatusView()
				a.logSkip.Set(len(logs))
			})
			ui.Button("复制全部").OnClick(func() {
				_, logs := a.st.StatusView()
				skip := a.logSkip.Peek()
				if skip < 0 {
					skip = 0
				}
				if skip > len(logs) {
					skip = len(logs)
				}
				if c := ui.Current(); c != nil {
					c.WriteClipboard(strings.Join(logs[skip:], "\n"))
				}
			})
			ui.PrimaryButton("立即刷新").OnClick(func() {
				a.tick.Update(func(v int) int { return v + 1 })
			})
		})
		ui.ScrollView().Style(logBoxStyle).FollowEnd().Children(func() {
			ui.Column().Style(s.Gap(2), s.Width(s.Fill)).Children(func() {
				ui.For(a.logRows, func(l logLine) int { return l.N }, func(l logLine) {
					ui.Text(l.Text).Style(logLineStyle)
				})
			})
		})
	})
}
