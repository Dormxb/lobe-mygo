package checkbox

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/choice"
)

var fruits = []struct {
	name    string
	checked bool
}{{"Apple", true}, {"Banana", false}, {"Cherry", false}}

func Group() {
	revision := ui.NewSignal(0)
	changed := func() { revision.Set(revision.Peek() + 1) }
	ui.Column().Style(s.Gap(10)).Children(func() {
		ui.DynamicOn(revision.Get, func(int) {
			count := 0
			for _, f := range fruits {
				if f.checked {
					count++
				}
			}
			all := count == len(fruits)
			choice.Checkbox(&all, "All fruits", choice.CheckboxProps{Indeterminate: count > 0 && count < len(fruits)}).OnChange(func() {
				for i := range fruits {
					fruits[i].checked = all
				}
				changed()
			})
			ui.Row().Style(s.Gap(16), s.Padding(0, 24, 0, 24)).Children(func() {
				for i := range fruits {
					choice.Checkbox(&fruits[i].checked, fruits[i].name, choice.CheckboxProps{}).Key(fruits[i].name).OnChange(changed)
				}
			})
		})
	})
}
