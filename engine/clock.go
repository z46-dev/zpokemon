package engine

import "time"

type (
	// Clock supplies time for action and presentation deadlines.
	Clock interface {
		Now() (now time.Time)
	}

	// Default clock.
	systemClock struct{}

	// TurnResolver calculates one turn from a detached state and validated choices.
	TurnResolver interface {
		Resolve(state StateSnapshot, actions []PlayerAction) (resolution Resolution, err error)
	}

	// TurnResolverFunc adapts a function to the TurnResolver interface.
	TurnResolverFunc func(state StateSnapshot, actions []PlayerAction) (resolution Resolution, err error)
)

// Now returns the current wall-clock time.
func (systemClock) Now() (now time.Time) {
	now = time.Now()
	return
}

// Resolve calls the adapted resolver function.
func (resolver TurnResolverFunc) Resolve(state StateSnapshot, actions []PlayerAction) (resolution Resolution, err error) {
	resolution, err = resolver(state, actions)
	return
}
