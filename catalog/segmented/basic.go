package segmented

import (
	"github.com/lobehub/lobe-mygo/pkg/action"
)

var period int

func Basic() {
	action.Segmented(&period, []string{"Daily", "Weekly", "Monthly", "Yearly"}, action.SegmentedProps{})
}
