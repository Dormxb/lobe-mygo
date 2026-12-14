package input

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/field"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
)

var query, email string

func Basic() {
	ui.Column().Style(style.Gap(12), style.Width(320)).Children(func() {
		field.Input(&query, field.InputProps{Placeholder: "Search", Prefix: lucide.Search()})
		field.Input(&email, field.InputProps{Placeholder: "Email", Invalid: email != "" && !validEmail(email)})
	})
}

func validEmail(s string) bool {
	for i := 1; i < len(s)-1; i++ {
		if s[i] == '@' {
			return true
		}
	}
	return false
}
