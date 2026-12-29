// Package natures defines the standard Pokémon nature modifiers.
package natures

import "strings"

// Stat identifies a stat modified by a nature or stat alignment.
type Stat string

const (
	StatNone           Stat = ""
	StatAttack         Stat = "Attack"
	StatDefense        Stat = "Defense"
	StatSpecialAttack  Stat = "SpecialAttack"
	StatSpecialDefense Stat = "SpecialDefense"
	StatSpeed          Stat = "Speed"
)

// Nature stores the inherent stat alignment associated with a Pokémon nature.
type Nature struct {
	Name      string `json:"name"`
	Increased Stat   `json:"increased,omitempty"`
	Decreased Stat   `json:"decreased,omitempty"`
}

// All returns the natures in their canonical index order.
func All() (allNatures []*Nature) {
	allNatures = append([]*Nature(nil), all[:]...)
	return
}

// GetByName finds a generated nature by case-insensitive display name.
func GetByName(name string) (nature *Nature) {
	var normalized string = strings.ToLower(strings.TrimSpace(name))
	for _, candidate := range all {
		if strings.ToLower(candidate.Name) == normalized {
			nature = candidate
			return
		}
	}

	return
}

// IsValid reports whether this is one of the generated nature definitions.
func (nature *Nature) IsValid() (valid bool) {
	if nature == nil {
		return
	}

	for _, candidate := range all {
		if candidate.Name == nature.Name && candidate.Increased == nature.Increased && candidate.Decreased == nature.Decreased {
			valid = true
			return
		}
	}

	return
}
