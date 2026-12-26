package theme

import "github.com/3nderXP/elo/internal/tui/terrain"

const (
	// mostBlocks is far more than what fits in a screen.
	mostBlocks  = 100
	leastLength = 0.5
	mostPieces  = 40
)

// writtenShape names a shape of the terrain. Each kind uses only some of the numbers.
type writtenShape struct {
	Kind string
	// Waves have a height, a length, and where they start.
	Waves [][3]float64
	// Pieces have a width and a height.
	Pieces [][2]float64

	Middle, Every, Width, Length   float64
	Height, Lowest, Highest, Depth float64
}

// shape puts one shape over the other. Only land that floats has a shape below.
func (f *faults) shape(name string, files []writtenShape) (top, below terrain.Shape) {
	f.requireBetween("the number of shapes in "+name, float64(len(files)), 1, mostHills)
	if len(files) == 1 && files[0].Kind == "islands" {
		islands := f.islands(name, files[0])
		return islands.Top, islands.Bottom
	}
	shapes := make([]terrain.Shape, len(files))
	for i, file := range files {
		shapes[i] = f.part(name, file)
	}
	return terrain.Sum(shapes...), nil
}

func (f *faults) part(name string, file writtenShape) terrain.Shape {
	f.requireBetween(name+".height", file.Height, -mostBlocks, mostBlocks)
	switch file.Kind {
	case "hills":
		return f.hills(name, file)
	case "plateaus":
		return f.plateaus(name, file)
	case "dunes":
		f.requireBetween(name+".length", file.Length, leastLength, mostBlocks)
		return terrain.Dunes(file.Height, file.Length)
	case "domes":
		f.requireRepeated(name, file)
		return terrain.Domes(file.Every, file.Width, file.Height)
	case "spikes":
		f.requireBetween(name+".every", file.Every, leastLength, mostBlocks)
		return terrain.Spikes(file.Every, file.Height)
	}
	f.add("%s: %q is not a shape, or does not go over others", name, file.Kind)
	return terrain.Hills(0)
}

// requireRepeated is for what has a width and appears again and again.
func (f *faults) requireRepeated(name string, file writtenShape) {
	f.requireBetween(name+".width", file.Width, leastLength, mostBlocks)
	f.requireBetween(name+".every", file.Every, max(leastLength, file.Width), mostBlocks)
}

func (f *faults) islands(name string, file writtenShape) terrain.Islands {
	f.requireRepeated(name, file)
	for _, height := range []float64{file.Lowest, file.Highest, file.Depth} {
		f.requireBetween(name+": a height of the islands", height, -mostBlocks, mostBlocks)
	}
	return terrain.Islands{Every: file.Every, Width: file.Width, Lowest: file.Lowest, Highest: file.Highest, Depth: file.Depth}
}

func (f *faults) hills(name string, file writtenShape) terrain.Shape {
	f.requireBetween(name+".middle", file.Middle, -mostBlocks, mostBlocks)
	f.requireBetween(name+": the number of waves", float64(len(file.Waves)), 1, mostPieces)
	waves := make([]terrain.Wave, len(file.Waves))
	for i, wave := range file.Waves {
		f.requireBetween(name+": the height of a wave", wave[0], -mostBlocks, mostBlocks)
		f.requireBetween(name+": the length of a wave", wave[1], leastLength, mostBlocks)
		f.requireBetween(name+": the start of a wave", wave[2], 0, 1)
		waves[i] = terrain.Wave{Height: wave[0], Length: wave[1], Start: wave[2]}
	}
	return terrain.Hills(file.Middle, waves...)
}

func (f *faults) plateaus(name string, file writtenShape) terrain.Shape {
	f.requireBetween(name+": the number of pieces", float64(len(file.Pieces)), 1, mostPieces)
	pieces := make([]terrain.Piece, len(file.Pieces))
	for i, piece := range file.Pieces {
		f.requireBetween(name+": the width of a piece", piece[0], leastLength, mostBlocks)
		f.requireBetween(name+": the height of a piece", piece[1], -mostBlocks, mostBlocks)
		pieces[i] = terrain.Piece{Width: piece[0], Height: piece[1]}
	}
	return terrain.Plateaus(pieces...)
}
