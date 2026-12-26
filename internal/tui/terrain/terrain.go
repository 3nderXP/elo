// Package terrain has the shapes of the ground in the landscapes. Everything is measured in
// blocks, so a shape is the same on every screen.
package terrain

import "math"

// Shape tells how high the ground is at a distance.
type Shape func(distance float64) float64

const (
	halfBlock  = 0.5
	smallest   = 0.25
	nowhere    = -1000
	untilCrest = 0.7
)

// Wave is one rise and one fall. Start is the part of it where the landscape begins.
type Wave struct{ Height, Length, Start float64 }

// Hills add waves to a height, and change half a block at a time.
func Hills(middle float64, waves ...Wave) Shape {
	return steps(1, halfBlock, func(distance float64) float64 {
		height := middle
		for _, wave := range waves {
			height += wave.Height * math.Sin(2*math.Pi*(distance/wave.Length+wave.Start))
		}
		return height
	})
}

// Dunes rise slowly and fall fast, and are as smooth as sand.
func Dunes(height, length float64) Shape {
	return steps(smallest, smallest, func(distance float64) float64 {
		dune, part := split(distance / length)
		tall := height * (0.4 + 0.6*chance(dune, 1))
		if part < untilCrest {
			return tall * ease(part/untilCrest)
		}
		return tall * ease((1-part)/(1-untilCrest))
	})
}

// Piece is a flat part of the ground.
type Piece struct{ Width, Height float64 }

// Plateaus repeats some pieces, one after the other, with a wall between two of them.
func Plateaus(pieces ...Piece) Shape {
	length := 0.0
	for _, piece := range pieces {
		length += piece.Width
	}
	return func(distance float64) float64 {
		_, part := split(distance / length)
		left := part * length
		for _, piece := range pieces {
			if left < piece.Width {
				return piece.Height
			}
			left -= piece.Width
		}
		return pieces[0].Height
	}
}

// Domes puts round hills on flat ground, or holes in it when the height is negative.
func Domes(every, width, height float64) Shape {
	return steps(halfBlock, smallest, func(distance float64) float64 {
		slot, part := split(distance / every)
		half := width / 2 * (0.7 + 0.3*chance(slot, 2))
		fromMiddle := (part*every - middleOf(slot, every, width)) / half
		return height * math.Sqrt(max(0, 1-fromMiddle*fromMiddle))
	})
}

// Spikes are sharp and of different sizes, as what hangs in a cave.
func Spikes(every, height float64) Shape {
	return steps(halfBlock, halfBlock, func(distance float64) float64 {
		slot, part := split(distance / every)
		return height * chance(slot, 3) * (1 - math.Abs(2*part-1))
	})
}

// Islands float, so they also have a shape below.
type Islands struct {
	Every, Width float64
	// Lowest and Highest are where the ground of an island may be.
	Lowest, Highest float64
	Depth           float64
}

func (i Islands) Top(distance float64) float64 {
	slot, edge := i.at(distance)
	if edge <= 0 {
		return nowhere
	}
	if edge < 1 {
		return i.heightOf(slot) - halfBlock
	}
	return i.heightOf(slot)
}

func (i Islands) Bottom(distance float64) float64 {
	slot, edge := i.at(distance)
	if edge <= 0 {
		return nowhere
	}
	thick := i.Depth * min(1, 2*edge/i.Width)
	rough := 0.7 + 0.5*chance(int(math.Floor(distance)), 5)
	return i.heightOf(slot) - 1 - snap(thick*rough, halfBlock)
}

func (i Islands) heightOf(slot int) float64 {
	return snap(i.Lowest+(i.Highest-i.Lowest)*chance(slot, 4), halfBlock)
}

// at returns the island of a distance, and how far its nearest edge is.
func (i Islands) at(distance float64) (slot int, edge float64) {
	distance = math.Floor(distance)
	slot, part := split(distance / i.Every)
	half := i.Width / 2 * (0.75 + 0.25*chance(slot, 6))
	return slot, half - math.Abs(part*i.Every-middleOf(slot, i.Every, i.Width))
}

// middleOf moves what repeats, so it does not look repeated, without leaving its slot.
func middleOf(slot int, every, width float64) float64 {
	return width/2 + (every-width)*chance(slot, 7)
}

// Sum puts a shape over another.
func Sum(shapes ...Shape) Shape {
	return func(distance float64) float64 {
		height := 0.0
		for _, shape := range shapes {
			height += shape(distance)
		}
		return height
	}
}

func steps(run, rise float64, shape Shape) Shape {
	return func(distance float64) float64 {
		return snap(shape(math.Floor(distance/run)*run), rise)
	}
}

func snap(height, rise float64) float64 { return math.Round(height/rise) * rise }

func split(value float64) (whole int, part float64) {
	floor := math.Floor(value)
	return int(floor), value - floor
}

func ease(part float64) float64 { return part * part * (3 - 2*part) }

func chance(slot, purpose int) float64 { return float64(Noise(slot, purpose)%1000) / 1000 }

// Noise returns the same number for the same point, so the landscape never flickers.
func Noise(x, y int) uint32 {
	hash := uint32(x)*374761393 + uint32(y)*668265263 + 2166136261
	hash = (hash ^ hash>>13) * 1274126177
	return hash ^ hash>>16
}
