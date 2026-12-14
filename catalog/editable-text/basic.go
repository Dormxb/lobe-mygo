package editabletext

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/field"
)

var (
	title   = "Weekly planning"
	editing bool
)

func Basic() {
	ui.Column().Style(s.Width(360)).Children(func() {
		field.EditableText(&title, &editing, field.EditableTextProps{})
	})
}
