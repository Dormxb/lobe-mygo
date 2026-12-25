package feedback

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/motion"
)

func present(open *ui.Signal[bool], color func() s.Color, build func(backdrop, panel ui.Element)) {
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		// The panel is a child of the backdrop. Fade the mask's color so the
		// panel keeps its own opacity and exit duration.
		backdrop.Style(s.Dynamic(func() s.Attr {
			mask := color()
			clear := s.Of(s.Background(mask.Alpha(0)), s.Opacity(1))
			return s.Of(s.Background(mask), s.Enter(clear), s.Exit(clear))
		}),
			ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 180 * time.Millisecond, Ease: motion.SoftEase}, Colors: true}))
		build(backdrop, panel)
	})
}
