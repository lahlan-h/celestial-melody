package director

import (
	"math/rand/v2"
	"slices"
	"testing"
)

// Whatever the owner does to the albums while pressing buttons, the sequence finds a photo that is in the
// playlist, does not repeat the one on display when there is another, and does not grow without end.
func TestTheSequenceHoldsUnderAnyMixOfChanges(t *testing.T) {
	all := []string{"a", "b", "c", "d", "e", "f"}
	for seed := range uint64(300) {
		random := rand.New(rand.NewPCG(seed, 1))
		photos := newSequence(rand.New(rand.NewPCG(seed, 2)))
		playlist := []string{}
		photos.arrange(playlist, seed%2 == 0)

		for range 300 {
			switch random.IntN(10) {
			case 0, 1:
				playlist = slices.DeleteFunc(slices.Clone(all), func(string) bool { return random.IntN(2) == 0 })
				random.Shuffle(len(playlist), func(i, j int) {
					playlist[i], playlist[j] = playlist[j], playlist[i]
				})
				photos.arrange(playlist, random.IntN(4) == 0 != photos.shuffled)
			default:
				steps := []int{1, 1, 1, 1, 1, 1, 2, -1, -2, 5}[random.IntN(10)]
				unreadable := all[random.IntN(len(all))]
				before := photos.current
				readable := func(id string) bool { return id != unreadable }

				place, found := photos.find(steps, readable)
				others := slices.ContainsFunc(playlist, func(id string) bool {
					return id != before && readable(id)
				})
				if found != (others || before != "") {
					t.Fatalf("seed %d: found %t from %q in %v without %q", seed, found, before, playlist, unreadable)
				}
				if !found {
					continue
				}
				photos.moveTo(place)
				if !slices.Contains(playlist, photos.current) || (others && photos.current == before) ||
					(photos.current != before && photos.current == unreadable) {
					t.Fatalf("seed %d: went from %q to %q in %v without %q", seed, before, photos.current, playlist,
						unreadable)
				}
			}
		}
	}
}

func TestTheSequenceForgetsWhatWasShownLongAgo(t *testing.T) {
	photos := newSequence(rand.New(rand.NewPCG(1, 1)))
	photos.arrange([]string{"a", "b", "c"}, true)
	for range 10_000 {
		place, _ := photos.find(1, func(string) bool { return true })
		photos.moveTo(place)
	}
	if len(photos.line) > 12 {
		t.Errorf("the line has grown to %d photos", len(photos.line))
	}
}
