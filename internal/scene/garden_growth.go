package scene

// The garden's year. Every book finished opens a bloom and lights a star, and every quarter of the way to the
// target joins six of the stars into a figure. Past the target a book brings several of each, until at twice the
// target all the ground is in flower under a sky full of stars. What grows is worked out from three numbers and
// nothing else, so that the same books are always the same garden.

const (
	// figureStars is how many stars each figure of the sky has, and figureCount how many figures a year has.
	figureStars = 6
	figureCount = 4
	// fullGarden is how many blooms and how many stars of the figures the garden has when the target is met. A
	// smaller target has a book open several at once, so that whoever aims for five still has a whole garden.
	fullGarden = figureStars * figureCount
	// lavishGarden is how many blooms the garden has at twice the target, of which the figures have fullGarden stars
	// and the rest of the sky the others. gardenPlaces has no room for more flowers, and the sky has for a few stars.
	lavishGarden = 200
	// usualTarget is the target that a garden without one grows by.
	usualTarget = 24

	// mostBudsShown is how many of the books being read stand in the garden as buds.
	mostBudsShown = 4
	// mostMotesShown is how many lights rise from the great lily at twice the target.
	mostMotesShown = 12
)

// Books is how the owner's year of reading stands: what the widgets say, and the garden that has grown from it.
// It is never changed once it has been made.
type Books struct {
	// Read is how many were finished this year, and Reading how many are being read.
	Read, Reading int
	// Target is how many the owner means to finish this year, or 0 for no target.
	Target int

	garden *gardenPicture
}

// NewBooks works out the garden for a year of reading, which takes longer than drawing any frame. It is done
// before the render loop is handed the result.
func NewBooks(read, reading, target int) *Books {
	return &Books{Read: read, Reading: reading, Target: target, garden: paintGarden(growthOf(read, reading, target))}
}

// gardenGrowth is what there is to see of a year of reading.
type gardenGrowth struct {
	// blooms is how many flowers are open, and buds how many stand ready to.
	blooms, buds int
	// figureStars is how many stars of the figures are lit, and strayStars how many others.
	figureStars, strayStars int
	// lily is how far the great lily has grown, from a bud to lilyOpen, or lilyNone without a target.
	lily lilyStage
	// motes is how many lights rise from it.
	motes int
}

// growthOf decides what a year of reading has grown. For one target, another book never takes anything away.
func growthOf(read, reading, target int) gardenGrowth {
	hasTarget := target > 0
	if !hasTarget {
		target = usualTarget
	}
	towards, past := min(read, target), max(0, read-target)
	// How far past the target it is, up to as far again
	further := min(past, target)

	growth := gardenGrowth{figureStars: towards * fullGarden / target, buds: min(reading, mostBudsShown)}
	growth.blooms = max(towards, growth.figureStars)
	growth.blooms += max(past, (lavishGarden-growth.blooms)*further/target+past-further)
	growth.strayStars = growth.blooms - growth.figureStars
	if hasTarget {
		growth.lily = lilyBud + lilyStage(growth.figureStars/figureStars)
		// Rounded up, so that the first rises with the first book past the target
		growth.motes = (mostMotesShown*further + target - 1) / target
	}
	return growth
}
