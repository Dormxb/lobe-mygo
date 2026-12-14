package togglegroup

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/choice"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
)

var (
	align  = []string{"left"}
	format = []string{"bold"}
)

func Basic() {
	ui.Column().Style(s.Gap(16)).Children(func() {
		choice.ToggleGroup(&align, choice.ToggleGroupProps{Items: []choice.ToggleItem{
			{Value: "left", Icon: lucide.AlignLeft()},
			{Value: "center", Icon: lucide.AlignCenter()},
			{Value: "right", Icon: lucide.AlignRight()},
		}})
		choice.ToggleGroup(&format, choice.ToggleGroupProps{Multiple: true, Items: []choice.ToggleItem{
			{Value: "bold", Icon: lucide.Bold(), Label: "Bold"},
			{Value: "italic", Icon: lucide.Italic(), Label: "Italic"},
			{Value: "underline", Icon: lucide.Underline(), Label: "Underline"},
		}})
		ui.Text("Align: " + strings.Join(align, ", ") + " · Format: " + strings.Join(format, ", ")).Style(s.FontSize(12))
	})
}
