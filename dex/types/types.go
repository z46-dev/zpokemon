// Package types defines Pokémon types and their type-effectiveness relationships.
package types

import (
	"encoding/json"
	"fmt"
	"strings"
)

type (
	// Type is one of the elemental types used by Pokémon.
	Type string

	relationship struct {
		attacking Type
		defending Type
	}
)

// All returns the elemental types in their conventional display order.
func All() (types []Type) {
	types = append([]Type(nil), allTypes[:]...)
	return
}

// GetByName finds a defined type by case-insensitive display name, or returns the zero value.
func GetByName(name string) (element Type) {
	var candidate Type
	for candidate = range validTypes {
		if strings.EqualFold(string(candidate), strings.TrimSpace(name)) {
			element = candidate
			return
		}
	}

	return
}

// IsValid reports whether the type is one of the defined Pokémon types.
func (element Type) IsValid() (valid bool) {
	_, valid = validTypes[element]
	return
}

// MarshalJSON encodes the elemental type as its string name.
func (element Type) MarshalJSON() (data []byte, err error) {
	if !element.IsValid() {
		err = fmt.Errorf("invalid Pokémon type %q", element)
		return
	}

	data, err = json.Marshal(string(element))
	return
}

// UnmarshalJSON decodes a string containing a valid elemental type.
func (element *Type) UnmarshalJSON(data []byte) (err error) {
	var name string
	if err = json.Unmarshal(data, &name); err != nil {
		return
	}

	if *element = Type(name); !element.IsValid() {
		err = fmt.Errorf("invalid Pokémon type %q", *element)
		return
	}

	return
}

// Effectiveness returns the combined multiplier of an attack against one or more types.
func Effectiveness(attacking Type, defending ...Type) (multiplier float64, err error) {
	multiplier, err = EffectivenessIgnoringImmunity(attacking, false, defending...)
	return
}

// EffectivenessIgnoringImmunity returns effectiveness while treating immunities as neutral when requested.
func EffectivenessIgnoringImmunity(attacking Type, ignoreImmunity bool, defending ...Type) (multiplier float64, err error) {
	if !attacking.IsValid() {
		err = fmt.Errorf("invalid attacking type %q", attacking)
		return
	}

	multiplier = 1
	for _, defendingType := range defending {
		if !defendingType.IsValid() {
			err = fmt.Errorf("invalid defending type %q", defendingType)
			return
		}

		var (
			rel    float64
			exists bool
		)

		if rel, exists = typeRelationships[relationship{attacking: attacking, defending: defendingType}]; exists {
			if rel != 0 || !ignoreImmunity {
				multiplier *= rel
			}
		}
	}

	return
}
