package feedback

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/motion"
)

func present(open *ui.Signal[bool], color s.Color, build func(backdrop, panel ui.Element)) {
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Background(color), motion.Backdrop())
		build(backdrop, panel)
	})
}
