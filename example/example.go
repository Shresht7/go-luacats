package example

import "math"

// The ratio of the circumference to the diameter
const Pi = 3.14

// Sum of two integers
func Sum(a, b int) int {
	return a + b
}

// Position in 3D space
type Position struct {
	X float64
	Y float64
	Z float64
}

// Distance between two positions
func Distance(a, b *Position) float64 {
	dX := b.X - a.X
	dY := b.Y - a.Y
	dZ := b.Z - a.Z
	return math.Sqrt(math.Pow(dX, 2) + math.Pow(dY, 2) + math.Pow(dZ, 2))
}

// Line in 3D space
type Line struct {
	start *Position
	end   *Position
}

// Length of the line
func (l *Line) Length() float64 {
	return Distance(l.start, l.end)
}

// Transposes a matrix
func Transpose(m [][]int) [][]int {
	return nil
}

// Returns two integers
func MultiReturn() (int, int) {
	return 1, 2
}

// TODO: Does not currently generate correct docs for variadic arguments
// Sums all numbers in the variadic argument list
func Variadic(nums ...int) int {
	return 0
}
