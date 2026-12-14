package pagination

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/nav"
)

var (
	fewPage  = 1
	manyPage = 6
)

func Basic() {
	ui.Column().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
		nav.Pagination(&fewPage, nav.PaginationProps{Total: 50}).Key("few")
		nav.Pagination(&manyPage, nav.PaginationProps{Total: 500}).Key("many")
	})
}
