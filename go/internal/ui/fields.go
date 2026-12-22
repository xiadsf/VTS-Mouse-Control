package ui

import (
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	s "github.com/egoist/mygo/style"

	"vtsmc/internal/config"
)

// C 是配置树的简写：字段表里出现得最多。
type C = config.Config

// fieldKind 是控件的种类，对应 schema.js 的 toggle / slider / number / select / text。
type fieldKind int

const (
	// kindSlider 是可拖动的滑块（范围与步长写死，避免拖出非法值）。
	kindSlider fieldKind = iota
	// kindNumber 是带 −/+ 的数值输入框，适合需要精确输入的值。
	kindNumber
	// kindToggle 是开关。
	kindToggle
	// kindChoice 是下拉选择。
	kindChoice
	// kindText 是文本输入。
	kindText
)

// option 是下拉选项：value 写进配置，label 显示给用户。
type option struct{ value, label string }

// spec 是界面上的一个配置项：中文文案取自 webui/scripts/schema.js，
// 范围取自 main.py 的 CONFIG_LIMITS（与 config.Sanitize 的夹取一致）。
type spec struct {
	key   string
	label string
	hint  string
	kind  fieldKind

	lo, hi, step float64
	unit         string
	integer      bool
	placeholder  string
	options      []option

	// whenKey / whenValue 让这一项只在另一项取值等于 whenValue 时显示，
	// 对应 schema.js 的 when: { path, equals }。
	whenKey   string
	whenValue string

	numGet  func(*C) float64
	numSet  func(*C, float64)
	boolGet func(*C) bool
	boolSet func(*C, bool)
	strGet  func(*C) string
	strSet  func(*C, string)
}

// field 是一个已经建好信号的配置项。
type field struct {
	spec
	num *ui.Signal[float64]
	b   *ui.Signal[bool]
	str *ui.Signal[string]
	// decimals 是数值显示的位数，由步长决定。
	decimals int
}

func newField(sp spec) *field {
	f := &field{spec: sp}
	if f.kind == kindSlider || f.kind == kindNumber {
		if f.step <= 0 {
			f.step = 1
		}
		if f.integer {
			f.decimals = 0
		} else {
			f.decimals = stepDecimals(f.step)
		}
	}
	switch f.kind {
	case kindToggle:
		f.b = ui.NewSignal(false)
	case kindChoice, kindText:
		f.str = ui.NewSignal("")
	default:
		f.num = ui.NewSignal(0.0)
	}
	return f
}

// stepDecimals 数出步长的小数位：0.05 → 2，0.0005 → 4。
func stepDecimals(step float64) int {
	txt := strconv.FormatFloat(step, 'f', -1, 64)
	if i := strings.IndexByte(txt, '.'); i >= 0 {
		return len(txt) - i - 1
	}
	return 0
}

// seed 从配置取值填进信号（建界面时与「恢复默认」之后调用）。
func (f *field) seed(c *C) {
	switch f.kind {
	case kindToggle:
		f.b.Set(f.boolGet(c))
	case kindChoice, kindText:
		f.str.Set(f.strGet(c))
	default:
		v := f.numGet(c)
		if f.integer {
			v = math.Round(v)
		}
		f.num.Set(v)
	}
}

// apply 把信号的值抄回配置，顺带按控件范围夹取。
func (f *field) apply(c *C) {
	switch f.kind {
	case kindToggle:
		f.boolSet(c, f.b.Get())
	case kindChoice, kindText:
		f.strSet(c, f.str.Get())
	default:
		v := f.num.Get()
		if f.integer {
			v = math.Round(v)
		}
		if v < f.lo {
			v = f.lo
		}
		if v > f.hi {
			v = f.hi
		}
		f.numSet(c, v)
	}
}

// values 返回下拉的取值列表。
func (f *field) values() []string {
	out := make([]string, 0, len(f.options))
	for _, o := range f.options {
		out = append(out, o.value)
	}
	return out
}

// nameOf 把取值翻成中文文案。
func (f *field) nameOf(v string) string {
	for _, o := range f.options {
		if o.value == v {
			return o.label
		}
	}
	return v
}

// readout 是滑块右侧的读数（带单位），随信号变化。
func (f *field) readout() func() string {
	return func() string {
		txt := strconv.FormatFloat(f.num.Get(), 'f', f.decimals, 64)
		if f.unit != "" {
			txt += " " + f.unit
		}
		return txt
	}
}

// describe 是控件下方的说明：hint + 范围与步长。
func (f *field) describe() string {
	parts := make([]string, 0, 2)
	if f.hint != "" {
		parts = append(parts, f.hint)
	}
	switch f.kind {
	case kindSlider, kindNumber:
		r := "范围 " + trimNum(f.lo) + " ~ " + trimNum(f.hi)
		if f.unit != "" {
			r += " " + f.unit
		}
		r += "，步长 " + trimNum(f.step)
		parts = append(parts, r)
	}
	return strings.Join(parts, " · ")
}

func trimNum(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

// widget 画一个配置项；带 when 的项外面套一层 Show。
func (a *App) widget(f *field) {
	if f.whenKey != "" {
		other := a.fields[f.whenKey]
		want := f.whenValue
		if other != nil {
			ui.Show(func() bool { return other.str.Get() == want }, func() { a.field(f) })
			return
		}
	}
	a.field(f)
}

func (a *App) field(f *field) {
	switch f.kind {
	case kindToggle:
		ui.Column().Style(s.Gap(2)).Children(func() {
			ui.Toggle(f.b, f.label).Label(f.label).Style(s.AlignSelf(s.Start))
			if f.hint != "" {
				ui.Text(f.hint).Style(hintStyle)
			}
		})
	case kindSlider:
		ui.Field(f.label, func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.StepSlider(f.num, f.lo, f.hi, f.step).Style(s.Grow(1), s.MinWidth(80))
				ui.Text(f.readout()).Style(readoutStyle)
			})
		}).Description(f.describe())
	case kindNumber:
		ui.Field(f.label, func() {
			ui.NumberInput(f.num, f.lo, f.hi, f.step)
		}).Description(f.describe())
	case kindChoice:
		ui.Field(f.label, func() {
			ui.SelectNamed(f.str, f.values(), f.nameOf).Style(s.Width(300))
		}).Description(f.describe())
	case kindText:
		ui.Field(f.label, func() {
			ui.TextInput(f.str).Placeholder(f.placeholder).Style(s.Width(280))
		}).Description(f.describe())
	}
}
