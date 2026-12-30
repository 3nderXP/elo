// Package motion moves areas of the screen with the physics of a spring.
package motion

import (
	"image"
	"math"
	"time"

	"github.com/charmbracelet/harmonica"
)

const (
	framesPerSecond = 60
	speed           = 16
	// Below 1 the spring passes its destination a little and comes back.
	damping = 0.85
)

// Frame is the time between two steps.
const Frame = time.Second / framesPerSecond

var spring = harmonica.NewSpring(harmonica.FPS(framesPerSecond), speed, damping)

// StepsIn returns how many steps passed in a time, at least one. A terminal that
// draws slowly shows fewer frames, but the animation takes the same time.
func StepsIn(elapsed time.Duration) int {
	const longest = framesPerSecond / 4
	return max(1, min(int(elapsed/Frame), longest))
}

// Area is a rectangle on its way to a destination.
type Area struct {
	from, to image.Rectangle
	position float64 // 0 at the start and 1 at the destination
	velocity float64
	moving   bool
	leaving  bool
}

func (a *Area) MoveTo(destination image.Rectangle) {
	from := a.Current()
	*a = Area{from: from, to: destination, moving: from != destination}
}

// LeaveTo moves an area that disappears at the destination. It ends on arrival, because
// what is left of the spring is smaller than a cell, and the area would look frozen.
func (a *Area) LeaveTo(destination image.Rectangle) {
	a.MoveTo(destination)
	a.leaving = true
}

func (a *Area) JumpTo(destination image.Rectangle) { *a = Area{to: destination} }

// Step tells whether there is something new to see. The end of a spring is smaller than a cell.
func (a *Area) Step() (hasMoved bool) {
	if !a.moving {
		return false
	}
	before := a.Current()
	a.position, a.velocity = spring.Update(a.position, a.velocity, 1)
	const near = 0.01
	a.moving = math.Abs(1-a.position) > near || math.Abs(a.velocity) > near
	if a.leaving && a.hasArrived() {
		a.moving = false
	}
	return !a.moving || a.Current() != before
}

func (a *Area) hasArrived() bool { return a.position >= 1 || a.Current() == a.to }

func (a *Area) IsMoving() bool { return a.moving }

func (a *Area) Current() image.Rectangle {
	if !a.moving {
		return a.to
	}
	return image.Rect(
		a.between(a.from.Min.X, a.to.Min.X), a.between(a.from.Min.Y, a.to.Min.Y),
		a.between(a.from.Max.X, a.to.Max.X), a.between(a.from.Max.Y, a.to.Max.Y),
	)
}

func (a *Area) between(from, to int) int {
	return from + int(math.Round(float64(to-from)*a.position))
}
