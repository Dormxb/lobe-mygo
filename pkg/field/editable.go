package field

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/internal/l10n"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type EditableTextProps struct {
	// NoEditIcon hides the edit button beside the text.
	NoEditIcon bool
	// Variant picks the editing field's surface, as Input's.
	Variant InputVariant
	// Size sets the height (24, 32 or 40), as Input's.
	Size theme.Size
	// OnChangeEnd runs with the new text when an edit is saved.
	OnChangeEnd func(text string)
}

// EditableText shows *value as text with an edit button; while *editing it is a field holding a
// draft, which Enter or the save button writes to *value and Escape drops. A changed draft shows
// buttons to reset and save it. Use EditableTextSignal to control editing after mounting.
func EditableText(value *string, editing *bool, p EditableTextProps) ui.Element {
	active := ui.NewSignal(*editing)
	return editableText(func() string { return *value }, active, func(on bool) {
		*editing = on
		active.Set(on)
	}, func(text string) { *value = text }, p)
}

// EditableTextSignal lets a mounted editor follow changes to its value and editing state.
func EditableTextSignal(value *ui.Signal[string], editing *ui.Signal[bool], p EditableTextProps) ui.Element {
	return editableText(value.Get, editing, editing.Set, value.Set, p)
}

func editableText(value func() string, active *ui.Signal[bool], setEditing func(bool), setValue func(string), p EditableTextProps) ui.Element {
	tk := theme.TokensOf()
	height := float32(32)
	switch p.Size {
	case theme.Small:
		height = 24
	case theme.Large:
		height = 40
	}
	root := ui.Row().Style(s.Height(height), s.Gap(8), s.Align(s.Center), s.Width(s.Fill))
	root.Children(func() {
		ui.Show(active.Get, func() {
			draft, focused := ui.NewSignal(ui.Untrack(value)), ui.NewSignal(false)
			save := func() {
				text := draft.Peek()
				setValue(text)
				setEditing(false)
				if p.OnChangeEnd != nil {
					p.OnChangeEnd(text)
				}
			}
			field := fieldRow(tk, p.Size).Style(s.Height(height), s.Gap(8), s.Grow(1))
			field.Children(func() {
				input := ui.TextInputBase(draft).OnSubmit(save).
					OnTextKey(func(ev ui.TextKey) bool {
						if ev.Key != ui.KeyEscape {
							return false
						}
						setEditing(false)
						return true
					}).Style(s.Grow(1), s.MinWidth(0)).FocusRing(false).AutoFocus().OnFocus(focused.Set)
				if p.Size == theme.Small {
					input.Style(s.FontSize(14))
				}
				ui.Show(func() bool { return draft.Get() != value() }, func() {
					ui.Row().Style(s.Gap(2), s.Margin(0, -4, 0, 0)).Children(func() {
						action.ActionIcon(lucide.RotateCcw(), action.ActionIconProps{Size: theme.Small, Title: l10n.Text("reset")}).
							OnClick(func() { draft.Set(value()) })
						action.ActionIcon(lucide.Save(), action.ActionIconProps{Size: theme.Small, Title: l10n.Text("submit"), Variant: action.ActionIconFilled}).
							OnClick(save)
					})
				})
			})
			styleField(field, tk, p.Variant, false, focused.Get)
		}, func() {
			ui.Text(value).Style(s.SingleLine(true), s.MinWidth(0))
			if !p.NoEditIcon {
				action.ActionIcon(lucide.PenLine(), action.ActionIconProps{Size: theme.Small, Title: l10n.Text("edit")}).
					OnClick(func() { setEditing(true) })
			}
		})
	})
	return root
}
