package regulation

// Champions returns open legality filters with Champions stats and standard STAB.
func Champions() (regulation *Regulation) {
	regulation = &Regulation{name: "Champions", statMode: StatModeChampions, ppMode: PPModeChampions, format: SinglesFormat(), sameTypeAttackBonus: 1.5, hideOpponentHealth: true}
	return
}

// Traditional returns open legality filters with level, EV, and IV stat rules.
func Traditional() (regulation *Regulation) {
	regulation = &Regulation{name: "Traditional", statMode: StatModeTraditional, ppMode: PPModeTraditional, format: SinglesFormat(), sameTypeAttackBonus: 1.5}
	return
}

// MegaEnabled returns traditional stats with Mega Evolution enabled.
func MegaEnabled() (regulation *Regulation) {
	regulation = Traditional()
	regulation.name = "Mega Enabled"
	regulation.megaEvolutionEnabled = true
	return
}
