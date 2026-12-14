package sortablelist

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/layout"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type task struct {
	id, name string
}

func Basic() {
	tk := theme.TokensOf()
	root := ui.Column().Style(s.Width(360), s.Gap(16))
	tasks := []task{
		{"1", "Write the release notes"},
		{"2", "Review the open pull requests"},
		{"3", "Update the design tokens"},
		{"4", "Record the demo video"},
	}
	variant := 0
	appearance := ui.NewSignal(layout.SortableBorderless)
	order := ui.NewSignal(taskOrder(tasks))
	root.Children(func() {
		ui.Row().Children(func() {
			action.Segmented(&variant, []string{"Borderless", "Filled", "Outlined"}, action.SegmentedProps{}).
				OnChange(func() { appearance.Set(layout.SortableVariant(variant)) })
		})
		ui.DynamicOn(appearance.Get, func(v layout.SortableVariant) {
			layout.SortableList(&tasks, func(t task) string { return t.id },
				layout.SortableListProps{Gap: 4, Variant: v},
				func(t task, handle func()) {
					handle()
					ui.Text(t.name).Style(s.Grow(1), s.SingleLine(true))
				}).OnChange(func() { order.Set(taskOrder(tasks)) })
		})
		ui.Textf("Order: %s", order).Style(s.FontSize(12), s.TextColor(tk.TextTertiary))
	})
}

func taskOrder(tasks []task) string {
	ids := make([]string, len(tasks))
	for i, t := range tasks {
		ids[i] = t.id
	}
	return strings.Join(ids, " · ")
}
