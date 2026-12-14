package steps

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/nav"
)

var setup = []nav.StepItem{
	{Title: "Account", Description: "Sign in"},
	{Title: "Profile", Description: "Name and avatar"},
	{Title: "Workspace", Description: "Invite your team"},
	{Title: "Done"},
}

func Basic() {
	current := ui.NewSignal(1)
	ui.Column().Style(s.Gap(20), s.Width(560)).Children(func() {
		ui.DynamicOn(current.Get, func(step int) {
			nav.Steps(nav.StepsProps{Items: setup, Current: step}).Key("default")
			nav.Steps(nav.StepsProps{Items: setup, Current: step, Dot: true}).Key("dot")
		})
		ui.Row().Style(s.Gap(8), s.Justify(s.Center)).Children(func() {
			action.Button("Back", action.ButtonProps{}).OnClick(func() {
				if step := current.Peek(); step > 0 {
					current.Set(step - 1)
				}
			})
			action.Button("Next", action.ButtonProps{Variant: action.Primary}).OnClick(func() {
				if step := current.Peek(); step < len(setup) {
					current.Set(step + 1)
				}
			})
		})
	})
}
