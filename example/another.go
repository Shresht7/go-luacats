package example

// MultiReturn returns two integers.
func MultiReturn() (int, int) {
	return 1, 2
}

// Sums all numbers in the variadic argument list
func Variadic(nums ...int) int {
	return 0
}

// Map applies fn to each value.
func Map(values []int, fn func(int) int) []int {
	return nil
}

// ID is a user identifier.
type ID = int

// Greeter creates a greeting.
type Greeter func(name string) string

// Reader reads values by name.
type Reader interface {
	Read(name string) (int, error)
}

// Base provides shared fields.
type Base struct {
	ID int
}

// User has embedded Base fields promoted to User.
type User struct {
	Base
	Name string
}

// Rename updates the user's name.
func (u *User) Rename(name string) {}

// ServerState represents a connection state.
type ServerState int

const (
	StateIdle ServerState = iota
	StateConnected
	StateError
)
