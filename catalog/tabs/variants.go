package tabs

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/nav"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

var variantTabs = [5]int{}

func Variants() {
	plain := []nav.TabItem{{Label: "Overview"}, {Label: "Activity"}, {Label: "Members"}}
	ui.Column().Style(s.Gap(20), s.Width(420)).Children(func() {
		nav.Tabs(&variantTabs[0], nav.TabsProps{Items: plain, Size: theme.Small}, nil).Key("small")
		nav.Tabs(&variantTabs[1], nav.TabsProps{Items: plain, Size: theme.Large}, nil).Key("large")
		nav.Tabs(&variantTabs[2], nav.TabsProps{Items: plain, Variant: nav.TabsSquare}, nil).Key("square")
		nav.Tabs(&variantTabs[3], nav.TabsProps{Items: plain, Variant: nav.TabsPoint}, nil).Key("point")
	})
}
