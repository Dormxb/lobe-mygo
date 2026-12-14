package input

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/field"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

var sizeValues = make([]string, 3)

func Sizes() {
	ui.Column().Style(s.Gap(12), s.Width(320)).Children(func() {
		field.Input(&sizeValues[0], field.InputProps{Placeholder: "Small", Size: theme.Small})
		field.Input(&sizeValues[1], field.InputProps{Placeholder: "Middle"})
		field.Input(&sizeValues[2], field.InputProps{Placeholder: "Large", Size: theme.Large})
	})
}
