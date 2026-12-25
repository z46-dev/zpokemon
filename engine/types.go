// Package engine provides the transport-free battle lifecycle and state API.
package engine

import (
	"sync"
	"time"

	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/natures"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/regulation"
)

// Phase identifies the current battle lifecycle step.
type Phase string

// ActionKind identifies a player's structured battle choice.
type ActionKind string

// EventKind identifies a structured result event.
type EventKind string

// Pokemon stores one combatant's configured battle data and current HP.
type Pokemon struct {
	Species        *species.Species
	Types          []types.Type
	Moves          []*moves.Move
	Ability        *abilities.Ability
	Item           *items.Item
	LastEatenBerry *items.Item
	Gender         Gender
	Volatile       VolatileState
	PP             []MovePP
	// Level is the effective battle level; Champions battles normalize it to 50.
	Level  uint8
	Nature *natures.Nature
	// StatAlignment can differ from Nature when a mint changes stat modifiers.
	StatAlignment *natures.Nature
	// EVs and IVs apply in traditional stat mode; StatPoints apply in Champions mode.
	EVs                StatSpread
	IVs                StatSpread
	StatPoints         StatSpread
	Stats              StatSpread
	HP                 int
	MaxHP              int
	ActedThisTurn      bool
	ProteanUsed        bool
	UnburdenActive     bool
	TruantLoafing      bool
	SlowStartTurns     uint8
	Status             moves.Status
	SleepTurns         uint8
	ToxicTurns         uint8
	ConfusionTurns     uint8
	YawnTurns          uint8
	LeechSeeded        bool
	LeechSeedSource    PokemonTarget
	AquaRing           bool
	Ingrained          bool
	Nightmared         bool
	SaltCured          bool
	YawnSource         PokemonTarget
	YawnMove           *moves.Move
	PartialTrapTurns   uint8
	PartialTrapSource  PokemonTarget
	MagnetRiseTurns    uint8
	TelekinesisTurns   uint8
	Charged            bool
	FlashFireBoosted   bool
	LansatBerryBoosted bool
	Tarred             bool
	Grounded           bool
	LastMove           *moves.Move
	ChoiceLockedMove   *moves.Move
	Stages             moves.StatStages
	SubstituteHP       int
	Protecting         bool
	Protection         moves.VolatileStatus
	ProtectStreak      uint8
	Enduring           bool
	Flinched           bool
}

// PokemonConfig describes a combatant's build before battle stats are calculated.
type PokemonConfig struct {
	Species *species.Species
	Moves   []*moves.Move
	// PPUps configures zero to three PP Ups per move, aligned with Moves.
	PPUps   []uint8
	Ability *abilities.Ability
	Item    *items.Item
	Gender  Gender
	// Level is the configured level; Champions battles normalize it to 50.
	Level  uint8
	Nature *natures.Nature
	// StatAlignment can differ from Nature when a mint changes stat modifiers.
	StatAlignment *natures.Nature
	// EVs and IVs apply in traditional stat mode; StatPoints apply in Champions mode.
	EVs        StatSpread
	IVs        StatSpread
	StatPoints StatSpread
}

// Player stores a participant's team and currently active team slots.
type Player struct {
	ID            string
	SideID        string
	Name          string
	Team          []Pokemon
	ActiveIndices []int
}

// Side groups participants that share the same victory condition.
type Side struct {
	ID                string
	PlayerIDs         []string
	ActiveSlots       int
	Forfeited         bool
	MegaEvolutionUsed bool
	ZMoveUsed         bool
}

// StateSnapshot is a detached view of all battle sides and participants at one turn.
type StateSnapshot struct {
	Turn    uint64
	Sides   []Side
	Players []Player
	Field   FieldState
}

// FieldState stores weather and terrain independently so both can be active together.
type FieldState struct {
	Weather     WeatherState
	Terrain     TerrainState
	Initialized bool
}

// WeatherState stores the active weather, its remaining turns, and override priority.
type WeatherState struct {
	Kind          moves.Weather
	Turns         uint8
	Priority      int
	Source        PokemonTarget
	SourceAbility *abilities.Ability
}

// TerrainState stores the active terrain, its remaining turns, and override priority.
type TerrainState struct {
	Kind          moves.Terrain
	Turns         uint8
	Priority      int
	Source        PokemonTarget
	SourceAbility *abilities.Ability
}

// PokemonTarget identifies a combatant by side, participant, and team slot.
type PokemonTarget struct {
	SideID    string
	PlayerID  string
	TeamIndex int
}

// Action is a player's move or switch choice.
type Action struct {
	Kind       ActionKind
	Move       *moves.Move
	Target     *PokemonTarget
	SwitchTo   int
	MegaEvolve bool
	UseZMove   bool
}

// ActionRequest asks for one active Pokémon's action before the shared deadline.
type ActionRequest struct {
	RequestID     uint64
	Turn          uint64
	PlayerID      string
	Actor         PokemonTarget
	Deadline      time.Time
	Active        Pokemon
	Moves         []*moves.Move
	Options       []MoveOption
	Switches      []int
	CanMegaEvolve bool
	CanUseZMove   bool
}

// MovePP stores one move slot's current and maximum battle PP.
type MovePP struct {
	Current int
	Maximum int
}

// MoveOption pairs a legal move with the PP information needed to select it.
type MoveOption struct {
	Move *moves.Move
	PP   MovePP
}

// ActionResponse carries a structured choice for one request.
type ActionResponse struct {
	RequestID uint64
	PlayerID  string
	Action    Action
}

// PlayerAction pairs a validated choice with its acting Pokémon and participant.
type PlayerAction struct {
	RequestID   uint64
	PlayerID    string
	Actor       PokemonTarget
	ActorGender Gender
	Action      Action
	FlingItem   *items.Item
}

// Event carries a typed outcome that clients can present or tests can inspect.
type Event struct {
	Kind           EventKind
	PlayerID       string
	PokemonIndex   int
	Actor          PokemonTarget
	Move           *moves.Move
	Target         *PokemonTarget
	Amount         int
	HitCount       int
	Critical       bool
	Effectiveness  float64
	Status         moves.Status
	Volatile       moves.VolatileStatus
	VolatileActive bool
	Stages         moves.StatStages
	Item           *items.Item
	Weather        moves.Weather
	Terrain        moves.Terrain
	WeatherChanged bool
	TerrainChanged bool
	Types          []types.Type
}

// Resolution is the complete state and event output of resolving one turn.
type Resolution struct {
	State            StateSnapshot
	Events           []Event
	PendingPivot     *PokemonTarget
	RemainingActions []PlayerAction
	// WinnerSideID is the canonical winner for multi-participant sides.
	WinnerSideID string
	// WinnerID preserves the single-participant winner identifier for convenience.
	WinnerID string
	Draw     bool
}

// TurnResult records a completed resolution and its presentation deadline.
type TurnResult struct {
	Turn   uint64
	Events []Event
	// WinnerSideID is the canonical winner for multi-participant sides.
	WinnerSideID string
	// WinnerID preserves the single-participant winner identifier for convenience.
	WinnerID string
	Draw     bool
	Deadline time.Time
}

// Update reports requests or a result produced by deadline advancement.
type Update struct {
	Phase    Phase
	Requests []ActionRequest
	Result   *TurnResult
}

// PlayerConfig configures one participant at battle creation.
type PlayerConfig struct {
	ID   string
	Name string
	// ActiveSlots selects how many Pokémon this participant controls at once.
	ActiveSlots int
	// ActiveTeamIndices optionally selects starting combatants instead of the first slots.
	ActiveTeamIndices []int
	Team              []PokemonConfig
}

// SideConfig defines a battle side and the participants controlling it.
type SideConfig struct {
	ID      string
	Players []PlayerConfig
}

// Config sets up an in-memory battle and its timing behavior.
type Config struct {
	// Players is a two-side shorthand; use Sides when participants share sides.
	Players []PlayerConfig
	// Sides groups participants and must match the configured regulation format.
	Sides                 []SideConfig
	ActionTimeLimit       time.Duration
	PresentationTimeLimit time.Duration
	Regulation            *regulation.Regulation
	Clock                 Clock
	Resolver              TurnResolver
}

// Battle owns the authoritative state and advances it through action and presentation phases.
type Battle struct {
	mutex                 sync.Mutex
	clock                 Clock
	resolver              TurnResolver
	actionTimeLimit       time.Duration
	presentationTimeLimit time.Duration
	regulation            *regulation.Regulation
	state                 StateSnapshot
	phase                 Phase
	deadline              time.Time
	nextRequestID         uint64
	requests              []ActionRequest
	actions               []PlayerAction
	acknowledgements      map[string]bool
	result                *TurnResult
	resolutionInFlight    bool
	replacementInProgress bool
	forfeitedSides        map[string]bool
	continuationActions   []PlayerAction
	pivotActor            *PokemonTarget
	turnEvents            []Event
}

const (
	PhaseAwaitingActions      Phase      = "awaiting-actions"
	PhaseAwaitingReplacements Phase      = "awaiting-replacements"
	PhaseAwaitingPivot        Phase      = "awaiting-pivot"
	PhaseResolving            Phase      = "resolving"
	PhaseAwaitingPresentation Phase      = "awaiting-presentation"
	PhaseFinished             Phase      = "finished"
	ActionUseMove             ActionKind = "use-move"
	ActionSwitch              ActionKind = "switch"
	EventMoveUsed             EventKind  = "move-used"
	EventMoveMissed           EventKind  = "move-missed"
	EventMoveImmune           EventKind  = "move-immune"
	EventMoveFailed           EventKind  = "move-failed"
	EventPokemonSwitched      EventKind  = "pokemon-switched"
	EventPokemonFainted       EventKind  = "pokemon-fainted"
	EventTimeout              EventKind  = "timeout"
	EventStatusChanged        EventKind  = "status-changed"
	EventStatStagesChanged    EventKind  = "stat-stages-changed"
	EventMoveBlocked          EventKind  = "move-blocked"
	EventMoveReflected        EventKind  = "move-reflected"
	EventHealed               EventKind  = "healed"
	EventProtected            EventKind  = "protected"
	EventSubstituteCreated    EventKind  = "substitute-created"
	EventSubstituteBroken     EventKind  = "substitute-broken"
	EventResidualDamage       EventKind  = "residual-damage"
	EventVolatileChanged      EventKind  = "volatile-changed"
	EventConfusionDamage      EventKind  = "confusion-damage"
	EventProtectionDamage     EventKind  = "protection-damage"
	EventRecoilDamage         EventKind  = "recoil-damage"
	EventPPChanged            EventKind  = "pp-changed"
	EventItemConsumed         EventKind  = "item-consumed"
	EventPokemonTypeChanged   EventKind  = "pokemon-type-changed"
	EventItemRemoved          EventKind  = "item-removed"
	EventItemRestored         EventKind  = "item-restored"
	EventFieldChanged         EventKind  = "field-changed"
	EventMegaEvolved          EventKind  = "mega-evolved"
	EventZMoveUsed            EventKind  = "z-move-used"
)
