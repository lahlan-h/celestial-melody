package scene

// The garden's year. Every book finished opens a bloom and lights a star, and every quarter of the way to the
// target joins six of the stars into a figure. What grows is worked out from four numbers and nothing else, so
// that the same books are always the same garden.

const (
	// figureStars is how many stars each figure of the sky has, and figureCount how many figures a year has.
	figureStars = 6
	figureCount = 4
	// fullGarden is how many blooms and how many stars of the figures the garden has when the target is met. A
	// smaller target has a book open several at once, so that whoever aims for five still has a whole garden.
	fullGarden = figureStars * figureCount

	// mostBudsShown is how many of the books being read stand in the garden as buds.
	mostBudsShown = 4
	// mostMotesShown is how many lights rise from the great lily, one for each book after the target.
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
	growth := gardenGrowth{blooms: read, figureStars: min(read, fullGarden), buds: min(reading, mostBudsShown)}
	if target > 0 {
		towards := min(read, target)
		growth.figureStars = towards * fullGarden / target
		growth.blooms = max(towards, growth.figureStars) + read - towards
		growth.lily = lilyBud + lilyStage(growth.figureStars/figureStars)
		growth.motes = min(read-towards, mostMotesShown)
	}
	growth.strayStars = growth.blooms - growth.figureStars
	return growth
}
