package checkbox

import (
	"github.com/lobehub/lobe-mygo/pkg/choice"
)

var agreed bool

func Basic() {
	choice.Checkbox(&agreed, "I agree to the terms", choice.CheckboxProps{})
}
