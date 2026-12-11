package regulation

import "fmt"

// NewFormat creates a format with the specified active Pokémon count on every side.
func NewFormat(name string, activePokemonPerSide ...int) (format Format, err error) {
	if name == "" {
		err = fmt.Errorf("format name must not be empty")
		return
	}

	if len(activePokemonPerSide) < 2 {
		err = fmt.Errorf("a format requires at least two sides")
		return
	}

	for sideIndex, activeCount := range activePokemonPerSide {
		if activeCount < 1 {
			err = fmt.Errorf("side %d must have at least one active Pokémon", sideIndex)
			return
		}
	}

	format = Format{name: name, activePokemonPerSide: append([]int(nil), activePokemonPerSide...)}
	return
}

// SinglesFormat returns a one-active-Pokémon-per-side format.
func SinglesFormat() (format Format) {
	format = Format{name: "Singles", activePokemonPerSide: []int{1, 1}}
	return
}

// DoublesFormat returns a two-active-Pokémon-per-side format.
func DoublesFormat() (format Format) {
	format = Format{name: "Doubles", activePokemonPerSide: []int{2, 2}}
	return
}

// TriplesFormat returns a three-active-Pokémon-per-side format.
func TriplesFormat() (format Format) {
	format = Format{name: "Triples", activePokemonPerSide: []int{3, 3}}
	return
}

// RaidFormat returns a one-active-boss versus four-active-raiders format.
func RaidFormat() (format Format) {
	format = Format{name: "Raid", activePokemonPerSide: []int{1, 4}}
	return
}

// Name returns the format's display name.
func (format Format) Name() (name string) {
	name = format.name
	return
}

// ActivePokemonPerSide returns a detached copy of each side's active-slot count.
func (format Format) ActivePokemonPerSide() (counts []int) {
	counts = append([]int(nil), format.activePokemonPerSide...)
	return
}

// cloneFormat returns a format whose active-slot slice does not share storage.
func cloneFormat(format Format) (copyOfFormat Format) {
	copyOfFormat = Format{name: format.name, activePokemonPerSide: append([]int(nil), format.activePokemonPerSide...)}
	return
}

// validateFormat checks a format before it is added to a regulation.
func validateFormat(format Format) (err error) {
	if format.name == "" || len(format.activePokemonPerSide) < 2 {
		err = fmt.Errorf("format must have a name and at least two sides")
		return
	}

	for sideIndex, activeCount := range format.activePokemonPerSide {
		if activeCount < 1 {
			err = fmt.Errorf("format side %d must have at least one active Pokémon", sideIndex)
			return
		}
	}

	return
}
