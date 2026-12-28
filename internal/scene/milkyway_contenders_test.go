package scene

import "sync"

// milkyWayContenders lists the designs of the spinning Milky Way that the owner is to choose from. Each is a
// picture that moves and is the same picture again after its loop, as a forest is, so that it can be tried
// before anybody has decided which page it belongs to.
var milkyWayContenders = []forestEntry{
	{"observatory", milkyWayObservatoryLoopSteps, sync.OnceValue(newMilkyWayObservatory)},
	{"starfield", milkyWayStarfieldLoopSteps, sync.OnceValue(newMilkyWayStarfield)},
	{"atlas", milkyWayAtlasLoopSteps, sync.OnceValue(newMilkyWayAtlas)},
	{"nebula", milkyWayNebulaLoopSteps, sync.OnceValue(newMilkyWayNebula)},
	{"living", milkyWayLivingLoopSteps, sync.OnceValue(newMilkyWayLiving)},
}
