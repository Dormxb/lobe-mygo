package slider

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/choice"
)

var (
	temperature = 0.7
	maxTokens   = 4096.0
	locked      = 30.0
)

func Basic() {
	ui.Column().Style(s.Gap(20), s.Width(360)).Children(func() {
		row := func(label, value string, slider func()) {
			ui.Column().Key(label).Style(s.Gap(6)).Children(func() {
				ui.Row().Style(s.Justify(s.SpaceBetween), s.FontSize(12)).Children(func() {
					ui.Text(label)
					ui.Text(value)
				})
				slider()
			})
		}
		row("Temperature", fmt.Sprintf("%.1f", temperature), func() {
			choice.Slider(&temperature, choice.SliderProps{Max: 2, Step: 0.1}).Label("Temperature")
		})
		row("Max tokens", fmt.Sprintf("%.0f", maxTokens), func() {
			choice.Slider(&maxTokens, choice.SliderProps{Min: 256, Max: 8192, Step: 256}).Label("Max tokens")
		})
		row("Disabled", fmt.Sprintf("%.0f", locked), func() {
			choice.Slider(&locked, choice.SliderProps{Disabled: true}).Label("Disabled")
		})
	})
}
