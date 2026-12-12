package engine

import (
	"fmt"

	"github.com/z46-dev/zpokemon/dex/natures"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/regulation"
)

// StatMode selects the rules used to calculate a Pokémon's permanent battle stats.
type StatMode = regulation.StatMode

const (
	StatModeChampions   StatMode = regulation.StatModeChampions
	StatModeTraditional StatMode = regulation.StatModeTraditional
)

// StatSpread stores one value for each of a Pokémon's six permanent stats.
type StatSpread struct {
	HP             int
	Attack         int
	Defense        int
	SpecialAttack  int
	SpecialDefense int
	Speed          int
}

// CalculateStats applies traditional level-scaled rules or Champions stat-point rules.
func CalculateStats(speciesData *species.Species, level uint8, nature *natures.Nature, evs, ivs, statPoints StatSpread, mode StatMode) (stats StatSpread, err error) {
	if speciesData == nil {
		err = fmt.Errorf("species is required")
		return
	}

	if level == 0 || level > 100 {
		err = fmt.Errorf("level must be between 1 and 100")
		return
	}

	if nature == nil {
		nature = natures.ByName.Hardy
	}

	if !nature.IsValid() {
		err = fmt.Errorf("nature is invalid")
		return
	}

	if err = validateBuild(evs, ivs, statPoints, mode); err != nil {
		return
	}

	switch mode {
	case StatModeTraditional:
		stats = calculateTraditionalStats(speciesData.BaseStats, level, nature, evs, ivs)
		if speciesData.ID == "shedinja" {
			stats.HP = 1
		}
	case StatModeChampions:
		stats = calculateChampionsStats(speciesData.BaseStats, nature, statPoints)
	default:
		err = fmt.Errorf("unsupported stat mode %q", mode)
	}

	return
}

// validateBuild checks EV, IV, and Champions stat-point limits for the selected rules.
func validateBuild(evs, ivs, statPoints StatSpread, mode StatMode) (err error) {
	if mode == StatModeTraditional {
		if spreadTotal(evs) > 510 || evs.HP > 252 || evs.Attack > 252 || evs.Defense > 252 || evs.SpecialAttack > 252 || evs.SpecialDefense > 252 || evs.Speed > 252 {
			err = fmt.Errorf("EVs exceed a per-stat limit of 252 or total limit of 510")
			return
		}

		if ivs.HP > 31 || ivs.Attack > 31 || ivs.Defense > 31 || ivs.SpecialAttack > 31 || ivs.SpecialDefense > 31 || ivs.Speed > 31 {
			err = fmt.Errorf("IVs must be between zero and 31")
			return
		}

		if !spreadNonnegative(evs) || !spreadNonnegative(ivs) || !spreadNonnegative(statPoints) || spreadTotal(statPoints) != 0 {
			err = fmt.Errorf("traditional builds require nonnegative EVs and IVs and no stat points")
			return
		}

		return
	}

	if mode == StatModeChampions {
		if !spreadNonnegative(statPoints) || spreadTotal(statPoints) > 66 || statPoints.HP > 32 || statPoints.Attack > 32 || statPoints.Defense > 32 || statPoints.SpecialAttack > 32 || statPoints.SpecialDefense > 32 || statPoints.Speed > 32 {
			err = fmt.Errorf("Champions stat points exceed a per-stat limit of 32 or total limit of 66")
			return
		}

		if !spreadNonnegative(evs) || !spreadNonnegative(ivs) || spreadTotal(evs) != 0 || spreadTotal(ivs) != 0 {
			err = fmt.Errorf("Champions builds use stat points instead of EVs and IVs")
		}

		return
	}

	err = fmt.Errorf("unsupported stat mode %q", mode)
	return
}

// calculateTraditionalStats uses the Generation III onward base-stat formula.
func calculateTraditionalStats(base species.BaseStats, level uint8, nature *natures.Nature, evs, ivs StatSpread) (stats StatSpread) {
	stats.HP = ((2*base.HP+ivs.HP+evs.HP/4)*int(level))/100 + int(level) + 10
	stats.Attack = calculateTraditionalStat(base.Attack, ivs.Attack, evs.Attack, level, nature, natures.StatAttack)
	stats.Defense = calculateTraditionalStat(base.Defense, ivs.Defense, evs.Defense, level, nature, natures.StatDefense)
	stats.SpecialAttack = calculateTraditionalStat(base.SpecialAttack, ivs.SpecialAttack, evs.SpecialAttack, level, nature, natures.StatSpecialAttack)
	stats.SpecialDefense = calculateTraditionalStat(base.SpecialDefense, ivs.SpecialDefense, evs.SpecialDefense, level, nature, natures.StatSpecialDefense)
	stats.Speed = calculateTraditionalStat(base.Speed, ivs.Speed, evs.Speed, level, nature, natures.StatSpeed)
	return
}

// calculateTraditionalStat applies the non-HP formula and its 10% nature modifier.
func calculateTraditionalStat(base, iv, ev int, level uint8, nature *natures.Nature, stat natures.Stat) (value int) {
	value = ((2*base+iv+ev/4)*int(level))/100 + 5
	if nature.Increased != nature.Decreased {
		switch stat {
		case nature.Increased:
			value = value * 110 / 100
		case nature.Decreased:
			value = value * 90 / 100
		}
	}

	return
}

// calculateChampionsStats applies Champions' stat-point and alignment formulas.
func calculateChampionsStats(base species.BaseStats, alignment *natures.Nature, points StatSpread) (stats StatSpread) {
	stats.HP = base.HP + points.HP + 75
	stats.Attack = calculateChampionsStat(base.Attack, points.Attack, alignment, natures.StatAttack)
	stats.Defense = calculateChampionsStat(base.Defense, points.Defense, alignment, natures.StatDefense)
	stats.SpecialAttack = calculateChampionsStat(base.SpecialAttack, points.SpecialAttack, alignment, natures.StatSpecialAttack)
	stats.SpecialDefense = calculateChampionsStat(base.SpecialDefense, points.SpecialDefense, alignment, natures.StatSpecialDefense)
	stats.Speed = calculateChampionsStat(base.Speed, points.Speed, alignment, natures.StatSpeed)
	return
}

// calculateChampionsStat applies a stat's flat points and alignment rounding.
func calculateChampionsStat(base, points int, alignment *natures.Nature, stat natures.Stat) (value int) {
	value = base + points + 20
	if alignment.Increased != alignment.Decreased {
		switch stat {
		case alignment.Increased:
			value = value * 110 / 100
		case alignment.Decreased:
			value = value * 90 / 100
		}
	}

	return
}

// spreadTotal sums all six values in a stat spread.
func spreadTotal(spread StatSpread) (total int) {
	total = spread.HP + spread.Attack + spread.Defense + spread.SpecialAttack + spread.SpecialDefense + spread.Speed
	return
}

// spreadNonnegative reports whether every stat value is zero or greater.
func spreadNonnegative(spread StatSpread) (valid bool) {
	valid = spread.HP >= 0 && spread.Attack >= 0 && spread.Defense >= 0 && spread.SpecialAttack >= 0 && spread.SpecialDefense >= 0 && spread.Speed >= 0
	return
}
