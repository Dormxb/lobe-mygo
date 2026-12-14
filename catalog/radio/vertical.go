package radio

import (
	"github.com/lobehub/lobe-mygo/pkg/choice"
)

var density = 1

func Vertical() {
	choice.RadioGroup(choice.RadioGroupProps{Vertical: true}, func() {
		for i, label := range []string{"Compact", "Comfortable", "Spacious"} {
			choice.Radio(&density, i, label, choice.RadioProps{Size: 20}).Key(i)
		}
	}).Label("Density")
}
