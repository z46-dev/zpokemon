// Package moves provides the full Showdown move catalog and generated battle constants.
package moves

import (
	"fmt"
	"slices"
	"strings"

	"github.com/z46-dev/zpokemon/dex/types"
)

// Status identifies a major battle condition from the Showdown move data.
type Status string

// VolatileStatus identifies a temporary move effect attached to a combatant.
type VolatileStatus string

const VolatileBaddreams VolatileStatus = "baddreams"

// ZMoveEffect identifies a secondary effect granted when a status move is Z-Powered.
type ZMoveEffect string

const (
	ZMoveEffectClearNegativeBoost ZMoveEffect = "clearnegativeboost"
	ZMoveEffectCriticalBoost      ZMoveEffect = "crit2"
	ZMoveEffectCurse              ZMoveEffect = "curse"
	ZMoveEffectHeal               ZMoveEffect = "heal"
	ZMoveEffectHealReplacement    ZMoveEffect = "healreplacement"
	ZMoveEffectRedirect           ZMoveEffect = "redirect"
)

// Weather identifies a battle-wide atmosphere condition.
type Weather string

// Terrain identifies an active grounded battle surface.
type Terrain string

// BasePowerMode selects a variable-power formula recognized by the battle resolver.
type BasePowerMode string

const (
	BasePowerModeNone         BasePowerMode = ""
	BasePowerModeTargetWeight BasePowerMode = "target-weight"
	BasePowerModeWeightRatio  BasePowerMode = "weight-ratio"
)

// StatStages stores integer stage changes for battle stats and accuracy.
type StatStages struct {
	Attack, Defense, SpecialAttack, SpecialDefense int
	Speed, Accuracy, Evasion                       int
}

// EffectRatio describes a fractional move effect such as healing or recoil.
type EffectRatio struct {
	Numerator   int
	Denominator int
}

// MultiHitRange stores the minimum and maximum number of hits for a move.
type MultiHitRange struct {
	Minimum int
	Maximum int
}

// SecondaryEffect stores a chance-based status or stage effect from a move.
type SecondaryEffect struct {
	Chance         int
	Status         Status
	VolatileStatus VolatileStatus
	Boosts         StatStages
	SelfStatus     Status
	SelfVolatile   VolatileStatus
	SelfBoosts     StatStages
}

// MoveEffects stores supported mechanics extracted from the source move record.
type MoveEffects struct {
	Boosts         StatStages
	SelfBoosts     StatStages
	Status         Status
	SelfStatus     Status
	VolatileStatus VolatileStatus
	SelfVolatile   VolatileStatus
	Heal           EffectRatio
	Drain          EffectRatio
	Recoil         EffectRatio
	PPDrain        int
	PPBasePower    []int
	BasePowerMode  BasePowerMode
	ZMoveBasePower int
	RestoreAllPP   bool
	SelfFaint      bool
	StruggleRecoil bool
	Weather        Weather
	Terrain        Terrain
	SelfSwitch     bool
	MultiHit       MultiHitRange
	Secondaries    []SecondaryEffect
	ZMoveBoosts    StatStages
	ZMoveEffect    ZMoveEffect
}

const (
	StatusBurn      Status = "brn"
	StatusFreeze    Status = "frz"
	StatusParalysis Status = "par"
	StatusPoison    Status = "psn"
	StatusToxic     Status = "tox"
	StatusSleep     Status = "slp"
)

const (
	WeatherNone        Weather = ""
	WeatherRain        Weather = "rain"
	WeatherSun         Weather = "sun"
	WeatherSandstorm   Weather = "sandstorm"
	WeatherHail        Weather = "hail"
	WeatherSnow        Weather = "snow"
	WeatherHarshSun    Weather = "harsh-sun"
	WeatherHeavyRain   Weather = "heavy-rain"
	WeatherStrongWinds Weather = "strong-winds"
	TerrainNone        Terrain = ""
	TerrainElectric    Terrain = "electric"
	TerrainGrassy      Terrain = "grassy"
	TerrainMisty       Terrain = "misty"
	TerrainPsychic     Terrain = "psychic"
)

// Category classifies a move as physical, special, or status.
type Category string

// Target describes which battle entities a move may target.
type Target string

// Move contains commonly used battle data and the complete Showdown source record.
type Move struct {
	ID                string       `json:"id"`
	Number            int          `json:"number"`
	Name              string       `json:"name"`
	Type              types.Type   `json:"type"`
	Category          Category     `json:"category"`
	BasePower         int          `json:"basePower"`
	BasePowerCallback bool         `json:"basePowerCallback,omitempty"`
	Accuracy          int          `json:"accuracy"`
	AlwaysHits        bool         `json:"alwaysHits,omitempty"`
	IgnoreEvasion     bool         `json:"ignoreEvasion,omitempty"`
	IgnoreDefensive   bool         `json:"ignoreDefensive,omitempty"`
	IgnoreAllImmunity bool         `json:"ignoreAllImmunity,omitempty"`
	IgnoreImmunity    []types.Type `json:"ignoreImmunity,omitempty"`
	PP                int          `json:"pp"`
	Priority          int          `json:"priority"`
	CritRatio         int          `json:"critRatio,omitempty"`
	Target            Target       `json:"target"`
	Flags             Flags        `json:"flags"`
	Effects           MoveEffects  `json:"effects"`
	IsNonstandard     string       `json:"isNonstandard,omitempty"`
	AbilityTypeBoost  bool         `json:"-"`
}

// IgnoresImmunityOf reports whether the move bypasses type immunity for its own type.
func (move *Move) IgnoresImmunityOf(element types.Type) (ignores bool) {
	if move == nil {
		return
	}

	if move.IgnoreAllImmunity || slices.Contains(move.IgnoreImmunity, element) {
		ignores = true
		return
	}

	return
}

// Catalog stores moves with indexes for iteration and lookup.
type Catalog struct {
	moves    []*Move
	byID     map[string]*Move
	byName   map[string]*Move
	byNumber map[int][]*Move
}

// Flags is the bitset of a move's generated interaction properties.
type Flags uint64

// Has reports whether all requested properties are set.
func (flags Flags) Has(requested Flags) (has bool) {
	has = flags&requested == requested
	return
}

// NewCatalog creates an empty move catalog.
func NewCatalog() (catalog *Catalog) {
	catalog = &Catalog{
		byID:     make(map[string]*Move),
		byName:   make(map[string]*Move),
		byNumber: make(map[int][]*Move),
	}

	return
}

// Add stores a move pointer in the catalog and both indexes.
func (catalog *Catalog) Add(move *Move) (err error) {
	if catalog == nil {
		err = fmt.Errorf("cannot add a move to a nil catalog")
		return
	}

	if move == nil || strings.TrimSpace(move.Name) == "" || !move.Type.IsValid() {
		err = fmt.Errorf("move must have a name and valid type")
		return
	}

	var (
		id   string = strings.ToLower(strings.TrimSpace(move.ID))
		name string = normalizeName(move.Name)
	)

	if id == "" {
		id = name
	}

	if _, exists := catalog.byID[id]; exists {
		err = fmt.Errorf("move ID %q already exists", id)
		return
	}

	if _, exists := catalog.byName[name]; exists {
		err = fmt.Errorf("move name %q already exists", move.Name)
		return
	}

	if catalog.byID == nil {
		catalog.byID = make(map[string]*Move)
	}

	if catalog.byName == nil {
		catalog.byName = make(map[string]*Move)
	}

	if catalog.byNumber == nil {
		catalog.byNumber = make(map[int][]*Move)
	}

	catalog.moves = append(catalog.moves, move)
	catalog.byID[id] = move
	catalog.byName[name] = move
	if move.Number > 0 {
		catalog.byNumber[move.Number] = append(catalog.byNumber[move.Number], move)
	}
	return
}

// All returns the catalog's moves in insertion order.
func (catalog *Catalog) All() (moves []*Move) {
	moves = append([]*Move(nil), catalog.moves...)
	return
}

// ByID finds a move by its Showdown ID.
func (catalog *Catalog) ByID(id string) (move *Move, found bool) {
	if catalog == nil {
		return
	}

	move, found = catalog.byID[strings.ToLower(strings.TrimSpace(id))]
	return
}

// ByName finds a move by name, ignoring surrounding whitespace and case.
func (catalog *Catalog) ByName(name string) (move *Move, found bool) {
	if catalog == nil {
		return
	}

	move, found = catalog.byName[normalizeName(name)]
	return
}

// ByNumber finds the first move with a Showdown catalog number.
func (catalog *Catalog) ByNumber(number int) (move *Move, found bool) {
	if catalog != nil {
		if moves := catalog.byNumber[number]; len(moves) > 0 {
			move, found = moves[0], true
		}
	}

	return
}

// ByNumbers finds all moves with a Showdown catalog number.
func (catalog *Catalog) ByNumbers(number int) (moves []*Move) {
	if catalog != nil {
		moves = append([]*Move(nil), catalog.byNumber[number]...)
	}

	return
}

// GetByID finds a move in the generated dex and returns nil when it is unknown.
func GetByID(id string) (entry *Move) {
	entry, _ = MoveDex.ByID(id)
	return
}

// GetByName finds a move in the generated dex and returns nil when it is unknown.
func GetByName(name string) (entry *Move) {
	entry, _ = MoveDex.ByName(name)
	return
}

// GetByNumber finds the first move with a Showdown catalog number.
func GetByNumber(number int) (entry *Move) {
	entry, _ = MoveDex.ByNumber(number)
	return
}

// GetAllByNumber finds every move sharing a Showdown catalog number.
func GetAllByNumber(number int) (entries []*Move) {
	entries = MoveDex.ByNumbers(number)
	return
}

// Creates a catalog for the checked-in generated move data.
func newCatalog(moves ...*Move) (catalog *Catalog) {
	catalog = NewCatalog()
	for _, move := range moves {
		var err error
		if err = catalog.Add(move); err != nil {
			panic(err)
		}
	}

	return
}

// Normalizes move names without changing their display form.
func normalizeName(name string) (normalized string) {
	normalized = strings.ToLower(strings.TrimSpace(name))
	return
}
