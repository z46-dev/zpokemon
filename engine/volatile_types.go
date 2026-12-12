package engine

import "github.com/z46-dev/zpokemon/dex/moves"

// Gender identifies a combatant's configured gender for gender-dependent effects.
type Gender uint8

const (
	GenderUnknown Gender = iota
	GenderMale
	GenderFemale
)

// VolatileState stores temporary mechanics that need state beyond stat stages.
type VolatileState struct {
	Attracted      bool
	BideTurns      uint8
	BideDamage     int
	BideSource     PokemonTarget
	Cursed         bool
	CurseSource    PokemonTarget
	DefenseCurled  bool
	DestinyBond    bool
	DragonCheer    bool
	Electrified    bool
	ElectrifyTurns uint8
	EmbargoTurns   uint8
	FocusEnergy    bool
	FollowMe       bool
	Foresight      bool
	GastroAcid     bool
	GlaiveRush     bool
	Grudge         bool
	HealBlockTurns uint8
	HelpingHand    bool
	Imprison       bool
	LaserFocus     bool
	LockedMove     *moves.Move
	LockedTurns    uint8
	LockedMoveUses uint8
	MagicCoat      bool
	MiracleEye     bool
	MustRecharge   bool
	NoRetreat      bool
	OctolockSource PokemonTarget
	Powdered       bool
	PowderTurns    uint8
	PowerShift     bool
	PowerTrick     bool
	Rage           bool
	RagePowder     bool
	Roosting       bool
	Snatching      bool
	Spotlight      bool
	Stockpile      uint8
	SyrupBombTurns uint8
	UproarTurns    uint8
	UproarMove     *moves.Move
}
