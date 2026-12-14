package searchbar

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/field"
)

var (
	query, filter string
	last          = "nothing yet"
)

func Basic() {
	ui.Column().Style(s.Gap(12), s.Width(360)).Children(func() {
		field.SearchBar(&query, field.SearchBarProps{
			ShortKey:    "mod+k",
			Placeholder: "Search agents...",
			OnSearch:    func(q string) { last = q },
		}).Label("Search agents")
		field.SearchBar(&filter, field.SearchBarProps{Variant: field.InputFilled, Loading: filter != ""}).Label("Filter")
		ui.Text("Searched: " + last).Style(s.FontSize(12))
	})
}
