package calculator

// MenuItem represents an available item on the food store menu.
type MenuItem string

// All available menu items.
const (
	RedSet    MenuItem = "Red set"
	GreenSet  MenuItem = "Green set"
	BlueSet   MenuItem = "Blue set"
	YellowSet MenuItem = "Yellow set"
	PinkSet   MenuItem = "Pink set"
	PurpleSet MenuItem = "Purple set"
	OrangeSet MenuItem = "Orange set"
)

// MenuPrices maps each MenuItem to its unit price in THB.
var MenuPrices = map[MenuItem]float64{
	RedSet:    50,
	GreenSet:  40,
	BlueSet:   30,
	YellowSet: 50,
	PinkSet:   80,
	PurpleSet: 90,
	OrangeSet: 120,
}
