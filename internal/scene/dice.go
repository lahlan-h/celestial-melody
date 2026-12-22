package scene

// dice is a small generator. Each picture gives it a fixed seed, so that it is the same picture every time.
type dice uint32

func (d *dice) roll() float32 {
	*d ^= *d << 13
	*d ^= *d >> 17
	*d ^= *d << 5
	return float32(*d>>8) / (1 << 24)
}

// spread is a value from -1 to 1, more often near the middle.
func (d *dice) spread() float32 { return d.roll() + d.roll() - 1 }
