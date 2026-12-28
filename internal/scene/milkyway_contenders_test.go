package scene

import "sync"

// milkyWayContenders lists the galaxy alone, as the owner chose it from five designs: a picture that moves and is
// the same picture again after its loop, as a forest is.
var milkyWayContenders = []forestEntry{
	{"observatory", milkyWayObservatoryLoopSteps, sync.OnceValue(newMilkyWayObservatory)},
}
