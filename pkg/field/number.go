package field

import (
	"math"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/internal/l10n"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type InputNumberProps struct {
	// Min and Max bound the value; equal, as both zero, they leave it unbounded.
	Min, Max float64
	// Step is how far the arrows, Up and Down move the value: 1 when zero.
	Step float64
	// Precision fixes the digits shown after the point; 0 shows as many as the value has.
	Precision int
	// NoControls hides the up and down arrows at the end.
	NoControls bool
	// Placeholder shows while the field is empty.
	Placeholder string
	// Variant picks the surface, as Input's.
	Variant InputVariant
	// Size sets the height (24, 32 or 40), padding and font size, as Input's.
	Size theme.Size
}

// InputNumber edits *value as a number: typed text takes effect on Enter or when the field loses
// the focus, clamped to the bounds, and the arrows at the end, Up and Down step it. It returns the
// text input.
func InputNumber(value *float64, p InputNumberProps) ui.Element {
	tk := theme.TokensOf()
	step := p.Step
	if step <= 0 {
		step = 1
	}
	format := func(v float64) string {
		if p.Precision > 0 {
			return strconv.FormatFloat(v, 'f', p.Precision, 64)
		}
		return strconv.FormatFloat(v, 'f', -1, 64)
	}
	clamp := func(v float64) float64 {
		if p.Min != p.Max {
			v = math.Min(math.Max(v, p.Min), p.Max)
		}
		if p.Precision > 0 {
			k := math.Pow(10, float64(p.Precision))
			v = math.Round(v*k) / k
		}
		return v
	}
	set := func(v float64) { *value = clamp(v) }

	root := fieldRow(tk, p.Size).Style(s.Gap(8))
	draft := ui.NewSignal(format(*value))
	focused := ui.NewSignal(false)
	commit := func() {
		if f, err := strconv.ParseFloat(strings.TrimSpace(draft.Peek()), 64); err == nil {
			set(f)
		}
		draft.Set(format(*value))
	}
	increment := func(delta float64) {
		commit()
		set(*value + delta)
		draft.Set(format(*value))
	}
	var input ui.Element
	root.Children(func() {
		input = ui.TextInputBase(draft).Placeholder(p.Placeholder).OnSubmit(commit).
			OnTextKey(func(ev ui.TextKey) bool {
				switch ev.Key {
				case ui.KeyUp:
					increment(step)
				case ui.KeyDown:
					increment(-step)
				default:
					return false
				}
				return true
			}).Style(s.Grow(1), s.MinWidth(0), s.PlaceholderColor(tk.TextPlaceholder), s.FontFeatures("tnum")).
			FocusRing(false).OnFocus(func(in bool) {
			focused.Set(in)
			if !in {
				commit()
			}
		})
		if !p.NoControls {
			ui.Column().Style(s.NoShrink(true), s.Margin(0, -6, 0, 0)).Children(func() {
				numberControl(tk, p.Size, lucide.ChevronUp(), l10n.Text("numberIncrease"), func() { increment(step) })
				numberControl(tk, p.Size, lucide.ChevronDown(), l10n.Text("numberDecrease"), func() { increment(-step) })
			})
		}
	})
	styleField(root, tk, p.Variant, false, focused.Get)
	return input
}

func numberControl(tk *theme.Tokens, size theme.Size, glyph *ui.SVG, label string, choose func()) {
	w, h, icon, radius := float32(20), float32(13), float32(12), float32(4)
	switch size {
	case theme.Small:
		w, h, icon, radius = 16, 10, 10, 3
	case theme.Large:
		w, h, icon = 22, 15, 13
	}
	b := ui.ButtonBase().Key(label).Label(label).Style(s.Width(w), s.Height(h), s.Radius(radius), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer), s.TextColor(tk.TextTertiary)).Style(optionTransition)
	b.Style(s.Hover(s.Background(tk.FillSecondary), s.TextColor(tk.Text))).OnClick(choose)
	b.Children(func() { ui.Icon(glyph).Style(s.FontSize(icon)) })
}

// InputPassword is an Input that hides what it holds, with an eye button at the end that shows
// it. It returns the text input.
func InputPassword(value *string, p InputProps) ui.Element {
	tk := theme.TokensOf()
	root := fieldRow(tk, p.Size).Style(s.Gap(8))
	visible, focused := ui.NewSignal(false), ui.NewSignal(false)
	draft := ui.NewSignal(*value)
	var input ui.Element
	root.Children(func() {
		affix(tk, p.Prefix)
		input = ui.TextInputBase(draft).
			Placeholder(p.Placeholder).Password(func() bool { return !visible.Get() }).
			OnChange(func() {
				*value = draft.Peek()
				if p.OnChange != nil {
					p.OnChange(*value)
				}
			}).OnSubmit(func() {
			if p.OnSubmit != nil {
				p.OnSubmit(draft.Peek())
			}
		}).
			Style(s.Grow(1), s.MinWidth(0), s.PlaceholderColor(tk.TextPlaceholder)).
			FocusRing(false).OnFocus(focused.Set)
		b := ui.ButtonBase().Label(func() string {
			if visible.Get() {
				return l10n.Text("hidePassword")
			}
			return l10n.Text("showPassword")
		}).Style(s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), s.Cursor(s.CursorPointer),
			s.TextColor(tk.TextTertiary), optionTransition, s.Hover(s.TextColor(tk.Text))).
			OnClick(func() { visible.Set(!visible.Peek()) })
		b.Children(func() {
			ui.Icon(func() *ui.SVG {
				if visible.Get() {
					return lucide.Eye()
				}
				return lucide.EyeOff()
			}).Style(s.FontSize(16))
		})
	})
	styleField(root, tk, p.Variant, p.Invalid, focused.Get)
	return input
}
