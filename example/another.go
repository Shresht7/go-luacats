package example

// Represents a location
type Loc struct {
	X, Y int
}

// Represents a cursor
type Cursor struct {
	Loc Loc
}

// Moves the cursor up
func (c *Cursor) Up() {}

// Moves the cursor down
func (c *Cursor) Down() {}

// Chunks a slice into smaller slices
func Chunk(s []int) [][]int {
	return nil
}

// Maps locations to keys
func MapLoc(m map[string]Loc) {
}

// Returns a function that generates integers
func IntSeq() func() int {
	i := 0
	return func() int {
		i++
		return i
	}
}

type ServerState int

// TODO: Add support for enums
const (
	StateIdle ServerState = iota
	StateConnected
	StateError
	StateRetrying
)

var stateName = map[ServerState]string{
	StateIdle:      "idle",
	StateConnected: "connected",
	StateError:     "error",
	StateRetrying:  "retrying",
}

func (ss ServerState) String() string {
	return stateName[ss]
}
