package field

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/internal/l10n"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type SearchBarProps struct {
	// Placeholder shows while the query is empty: "Type keywords..." when empty.
	Placeholder string
	// ShortKey, written as display.Hotkey takes it ("mod+k"), focuses the search from anywhere in
	// the window, and shows as a tag at the end while the search is empty and not focused.
	ShortKey string
	// Platform names the ShortKey's keys and picks what mod means, as display.HotkeyProps's.
	Platform display.HotkeyPlatform
	// Loading spins a loader in place of the search icon.
	Loading bool
	// Variant picks the surface, as Input's.
	Variant InputVariant
	// Size sets the height (24, 32 or 40), padding and font size, as Input's.
	Size theme.Size
	// OnSearch runs with the query when Enter is pressed.
	OnSearch func(query string)
}

// SearchBar is an Input for a search query: a search icon before it, a button clearing the query,
// and an optional window-wide shortcut that focuses it. It returns the text input.
func SearchBar(query *string, p SearchBarProps) ui.Element {
	tk := theme.TokensOf()
	placeholder := p.Placeholder
	if placeholder == "" {
		placeholder = l10n.Text("searchPlaceholder")
	}
	draft, focused := ui.NewSignal(*query), ui.NewSignal(false)
	mod, key, hasShortcut := display.HotkeyBinding(p.ShortKey, p.Platform)
	root := fieldRow(tk, p.Size).Style(s.Gap(4))
	var input ui.Element
	root.Children(func() {
		glyph := lucide.Search()
		if p.Loading {
			glyph = lucide.LoaderCircle()
		}
		icon := ui.Icon(glyph).Style(s.TextColor(tk.TextPlaceholder), s.NoShrink(true), s.Margin(0, 4, 0, 0))
		if p.Loading {
			spin := ui.Loop(time.Second, ui.Linear)
			icon.Style(s.Rotate(func() float32 { return spin.Get() * 360 }))
		}
		input = ui.TextInputBase(draft).Placeholder(placeholder).
			OnChange(func() { *query = draft.Peek() }).
			OnSubmit(func() {
				if p.OnSearch != nil {
					p.OnSearch(draft.Peek())
				}
			}).
			Style(s.Grow(1), s.PlaceholderColor(tk.TextPlaceholder)).FocusRing(false).OnFocus(focused.Set)
		if hasShortcut {
			input.KeyShortcuts(mod, key)
			ui.Shortcut(mod, key, func() { input.Focus() })
		}
		ui.Show(func() bool { return draft.Get() != "" }, func() {
			ui.ButtonBase().Label(l10n.Text("clear")).Style(s.Width(16), s.Height(16), s.Radius(8),
				s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), s.Cursor(s.CursorPointer),
				s.TextColor(tk.TextTertiary), s.Hover(s.TextColor(tk.TextSecondary))).
				OnClick(func() {
					*query = ""
					draft.Set("")
					input.Focus()
				}).Children(func() { ui.Icon(lucide.CircleX()).Style(s.FontSize(14)) })
		}, func() {
			if p.ShortKey != "" {
				ui.Show(func() bool { return !focused.Get() }, func() {
					display.Hotkey(p.ShortKey, display.HotkeyProps{Compact: true, Size: p.Size, Platform: p.Platform}).
						Style(s.TextColor(tk.TextDescription))
				})
			}
		})
	})
	styleField(root, tk, p.Variant, false, focused.Get)
	return input
}
