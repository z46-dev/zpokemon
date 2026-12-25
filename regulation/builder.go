package regulation

import (
	"fmt"
	"math"

	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
)

// Builder collects regulation rules before validating and freezing them.
type Builder struct {
	name                    string
	statMode                StatMode
	ppMode                  PPMode
	format                  Format
	sameTypeAttackBonus     float64
	megaEvolutionEnabled    bool
	zMovesEnabled           bool
	dynamaxEnabled          bool
	terastallizationEnabled bool
	hideOpponentHealth      bool
	whitelistedSpecies      []*species.Species
	blacklistedSpecies      []*species.Species
	whitelistedMoves        []*moves.Move
	blacklistedMoves        []*moves.Move
	whitelistedAbilities    []*abilities.Ability
	blacklistedAbilities    []*abilities.Ability
	whitelistedItems        []*items.Item
	blacklistedItems        []*items.Item
}

// NewRegulation starts a custom Champions-style ruleset with standard STAB.
func NewRegulation() (builder *Builder) {
	builder = &Builder{name: "Custom", statMode: StatModeChampions, ppMode: PPModeChampions, format: SinglesFormat(), sameTypeAttackBonus: 1.5}
	return
}

// SetPPMode selects the format-specific calculation for each move's maximum PP.
func (builder *Builder) SetPPMode(mode PPMode) (updated *Builder) {
	builder.ppMode = mode
	updated = builder
	return
}

// SetFormat selects active Pokémon counts per side for battles using this regulation.
func (builder *Builder) SetFormat(format Format) (updated *Builder) {
	builder.format = cloneFormat(format)
	updated = builder
	return
}

// SetName assigns the display name for the regulation.
func (builder *Builder) SetName(name string) (updated *Builder) {
	builder.name = name
	updated = builder
	return
}

// SetStatMode selects the permanent stat formula.
func (builder *Builder) SetStatMode(mode StatMode) (updated *Builder) {
	builder.statMode = mode
	updated = builder
	return
}

// SetSameTypeAttackBonus sets the multiplier applied to matching move and species types.
func (builder *Builder) SetSameTypeAttackBonus(multiplier float64) (updated *Builder) {
	builder.sameTypeAttackBonus = multiplier
	updated = builder
	return
}

// SetHideOpponentHealth configures whether opponents see HP percentages instead of exact HP.
func (builder *Builder) SetHideOpponentHealth(hide bool) (updated *Builder) {
	builder.hideOpponentHealth = hide
	updated = builder
	return
}

// EnableMegaEvolution permits Mega Evolution under this ruleset.
func (builder *Builder) EnableMegaEvolution() (updated *Builder) {
	builder.megaEvolutionEnabled = true
	updated = builder
	return
}

// DisableMegaEvolution disallows Mega Evolution under this ruleset.
func (builder *Builder) DisableMegaEvolution() (updated *Builder) {
	builder.megaEvolutionEnabled = false
	updated = builder
	return
}

// EnableZMoves permits one compatible Z-Move per side.
func (builder *Builder) EnableZMoves() (updated *Builder) {
	builder.zMovesEnabled = true
	updated = builder
	return
}

// DisableZMoves disallows Z-Moves under this ruleset.
func (builder *Builder) DisableZMoves() (updated *Builder) {
	builder.zMovesEnabled = false
	updated = builder
	return
}

// EnableDynamax records Dynamax as allowed by the format for future resolver support.
func (builder *Builder) EnableDynamax() (updated *Builder) {
	builder.dynamaxEnabled = true
	updated = builder
	return
}

// DisableDynamax disallows Dynamax under this ruleset.
func (builder *Builder) DisableDynamax() (updated *Builder) {
	builder.dynamaxEnabled = false
	updated = builder
	return
}

// EnableTerastallization records Terastallization as allowed by the format for future resolver support.
func (builder *Builder) EnableTerastallization() (updated *Builder) {
	builder.terastallizationEnabled = true
	updated = builder
	return
}

// DisableTerastallization disallows Terastallization under this ruleset.
func (builder *Builder) DisableTerastallization() (updated *Builder) {
	builder.terastallizationEnabled = false
	updated = builder
	return
}

// WhitelistSpecies limits team species to the supplied dex entries when nonempty.
func (builder *Builder) WhitelistSpecies(entries ...*species.Species) (updated *Builder) {
	builder.whitelistedSpecies = append(builder.whitelistedSpecies, entries...)
	updated = builder
	return
}

// BlacklistSpecies excludes the supplied species from teams.
func (builder *Builder) BlacklistSpecies(entries ...*species.Species) (updated *Builder) {
	builder.blacklistedSpecies = append(builder.blacklistedSpecies, entries...)
	updated = builder
	return
}

// WhitelistMoves limits moves to the supplied dex entries when nonempty.
func (builder *Builder) WhitelistMoves(entries ...*moves.Move) (updated *Builder) {
	builder.whitelistedMoves = append(builder.whitelistedMoves, entries...)
	updated = builder
	return
}

// BlacklistMoves excludes the supplied moves.
func (builder *Builder) BlacklistMoves(entries ...*moves.Move) (updated *Builder) {
	builder.blacklistedMoves = append(builder.blacklistedMoves, entries...)
	updated = builder
	return
}

// WhitelistAbilities limits abilities to the supplied dex entries when nonempty.
func (builder *Builder) WhitelistAbilities(entries ...*abilities.Ability) (updated *Builder) {
	builder.whitelistedAbilities = append(builder.whitelistedAbilities, entries...)
	updated = builder
	return
}

// BlacklistAbilities excludes the supplied abilities.
func (builder *Builder) BlacklistAbilities(entries ...*abilities.Ability) (updated *Builder) {
	builder.blacklistedAbilities = append(builder.blacklistedAbilities, entries...)
	updated = builder
	return
}

// WhitelistItems limits held items to the supplied dex entries when nonempty.
func (builder *Builder) WhitelistItems(entries ...*items.Item) (updated *Builder) {
	builder.whitelistedItems = append(builder.whitelistedItems, entries...)
	updated = builder
	return
}

// BlacklistItems excludes the supplied held items.
func (builder *Builder) BlacklistItems(entries ...*items.Item) (updated *Builder) {
	builder.blacklistedItems = append(builder.blacklistedItems, entries...)
	updated = builder
	return
}

// Build validates the rules and returns an independent immutable regulation.
func (builder *Builder) Build() (regulation *Regulation, err error) {
	if builder.name == "" {
		err = fmt.Errorf("regulation name must not be empty")
		return
	}

	switch builder.statMode {
	case StatModeChampions, StatModeTraditional:
	default:
		err = fmt.Errorf("regulation has an invalid stat mode")
		return
	}

	switch builder.ppMode {
	case PPModeChampions, PPModeTraditional:
	default:
		err = fmt.Errorf("regulation has an invalid PP mode")
		return
	}

	if math.IsNaN(builder.sameTypeAttackBonus) || math.IsInf(builder.sameTypeAttackBonus, 0) || builder.sameTypeAttackBonus < 0 {
		err = fmt.Errorf("same-type attack bonus must be finite and nonnegative")
		return
	}

	if err = validateFormat(builder.format); err != nil {
		return
	}

	var (
		whitelistedSpecies   map[*species.Species]struct{}
		blacklistedSpecies   map[*species.Species]struct{}
		whitelistedMoves     map[*moves.Move]struct{}
		blacklistedMoves     map[*moves.Move]struct{}
		whitelistedAbilities map[*abilities.Ability]struct{}
		blacklistedAbilities map[*abilities.Ability]struct{}
		whitelistedItems     map[*items.Item]struct{}
		blacklistedItems     map[*items.Item]struct{}
	)

	if whitelistedSpecies, err = pointerSet(builder.whitelistedSpecies, "whitelisted species"); err != nil {
		return
	}

	if blacklistedSpecies, err = pointerSet(builder.blacklistedSpecies, "blacklisted species"); err != nil {
		return
	}

	if whitelistedMoves, err = pointerSet(builder.whitelistedMoves, "whitelisted moves"); err != nil {
		return
	}

	if blacklistedMoves, err = pointerSet(builder.blacklistedMoves, "blacklisted moves"); err != nil {
		return
	}

	if whitelistedAbilities, err = pointerSet(builder.whitelistedAbilities, "whitelisted abilities"); err != nil {
		return
	}

	if blacklistedAbilities, err = pointerSet(builder.blacklistedAbilities, "blacklisted abilities"); err != nil {
		return
	}

	if whitelistedItems, err = pointerSet(builder.whitelistedItems, "whitelisted items"); err != nil {
		return
	}

	if blacklistedItems, err = pointerSet(builder.blacklistedItems, "blacklisted items"); err != nil {
		return
	}

	regulation = &Regulation{
		name: builder.name, statMode: builder.statMode, ppMode: builder.ppMode, format: cloneFormat(builder.format), sameTypeAttackBonus: builder.sameTypeAttackBonus,
		megaEvolutionEnabled:    builder.megaEvolutionEnabled,
		zMovesEnabled:           builder.zMovesEnabled,
		dynamaxEnabled:          builder.dynamaxEnabled,
		terastallizationEnabled: builder.terastallizationEnabled,
		hideOpponentHealth:      builder.hideOpponentHealth,
		whitelistedSpecies:      whitelistedSpecies, blacklistedSpecies: blacklistedSpecies,
		whitelistedMoves: whitelistedMoves, blacklistedMoves: blacklistedMoves,
		whitelistedAbilities: whitelistedAbilities, blacklistedAbilities: blacklistedAbilities,
		whitelistedItems: whitelistedItems, blacklistedItems: blacklistedItems,
	}

	return
}

// pointerSet builds a typed membership set and rejects nil references.
func pointerSet[T any](entries []*T, label string) (set map[*T]struct{}, err error) {
	set = make(map[*T]struct{}, len(entries))
	for _, entry := range entries {
		if entry == nil {
			err = fmt.Errorf("%s must not contain nil", label)
			return
		}

		set[entry] = struct{}{}
	}

	return
}
