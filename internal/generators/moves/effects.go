package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	dexmoves "github.com/z46-dev/zpokemon/dex/moves"
)

// decodeEffects converts source move effects into typed generated fields.
func decodeEffects(data moveData) (effects dexmoves.MoveEffects, err error) {
	if effects.ZMoveBoosts, err = decodeStages(data.ZMove.Boost); err != nil {
		return
	}

	switch data.ZMove.Effect {
	case "", "clearnegativeboost", "crit2", "curse", "heal", "healreplacement", "redirect":
		effects.ZMoveEffect = dexmoves.ZMoveEffect(data.ZMove.Effect)
	default:
		err = fmt.Errorf("unsupported Z-Move effect %q", data.ZMove.Effect)
		return
	}

	if effects.Boosts, err = decodeStages(data.Boosts); err != nil {
		return
	}

	if effects.SelfBoosts, err = decodeStages(data.Self.Boosts); err != nil {
		return
	}

	effects.Status = dexmoves.Status(data.Status)
	effects.SelfStatus = dexmoves.Status(data.Self.Status)
	effects.VolatileStatus = dexmoves.VolatileStatus(data.Volatile)
	effects.SelfVolatile = dexmoves.VolatileStatus(data.Self.Volatile)
	effects.PPDrain = data.PPEffect.Drain
	effects.PPBasePower = append([]int(nil), data.PPEffect.BasePowerByPP...)
	effects.ZMoveBasePower = data.ZMove.BasePower
	effects.RestoreAllPP = data.PPEffect.RestoreAll
	effects.SelfFaint = data.PPEffect.SelfFaint
	effects.StruggleRecoil = data.StruggleRecoil
	if effects.SelfSwitch, err = decodeSelfSwitch(data.SelfSwitch); err != nil {
		return
	}

	if effects.Weather, err = decodeWeather(data.Weather); err != nil {
		return
	}

	if effects.Terrain, err = decodeTerrain(data.Terrain); err != nil {
		return
	}

	if effects.Heal, err = decodeRatio(data.Heal); err != nil {
		return
	}

	if effects.Drain, err = decodeRatio(data.Drain); err != nil {
		return
	}

	if effects.Recoil, err = decodeRatio(data.Recoil); err != nil {
		return
	}

	if effects.MultiHit, err = decodeMultiHit(data.MultiHit); err != nil {
		return
	}

	if data.Secondary.Chance > 0 || data.Secondary.Status != "" || data.Secondary.Volatile != "" || len(data.Secondary.Boosts) > 0 || data.Secondary.Self != nil {
		var secondary dexmoves.SecondaryEffect
		secondary.Chance, secondary.Status, secondary.VolatileStatus = data.Secondary.Chance, dexmoves.Status(data.Secondary.Status), dexmoves.VolatileStatus(data.Secondary.Volatile)
		if secondary.Boosts, err = decodeStages(data.Secondary.Boosts); err != nil {
			return
		}

		if data.Secondary.Self != nil {
			if secondary.SelfBoosts, err = decodeStages(data.Secondary.Self.Boosts); err != nil {
				return
			}

			secondary.SelfStatus = dexmoves.Status(data.Secondary.Self.Status)
			secondary.SelfVolatile = dexmoves.VolatileStatus(data.Secondary.Self.Volatile)
		}

		effects.Secondaries = append(effects.Secondaries, secondary)
	}

	for _, source := range data.Secondaries {
		var secondary dexmoves.SecondaryEffect
		secondary.Chance, secondary.Status, secondary.VolatileStatus = source.Chance, dexmoves.Status(source.Status), dexmoves.VolatileStatus(source.Volatile)
		if secondary.Boosts, err = decodeStages(source.Boosts); err != nil {
			return
		}

		if source.Self != nil {
			if secondary.SelfBoosts, err = decodeStages(source.Self.Boosts); err != nil {
				return
			}

			secondary.SelfStatus = dexmoves.Status(source.Self.Status)
			secondary.SelfVolatile = dexmoves.VolatileStatus(source.Self.Volatile)
		}

		effects.Secondaries = append(effects.Secondaries, secondary)
	}

	return
}

// decodeStages maps Showdown's stat abbreviations onto the typed stat fields.
func decodeStages(source map[string]int) (stages dexmoves.StatStages, err error) {
	for stat, value := range source {
		switch stat {
		case "atk":
			stages.Attack = value
		case "def":
			stages.Defense = value
		case "spa":
			stages.SpecialAttack = value
		case "spd":
			stages.SpecialDefense = value
		case "spe":
			stages.Speed = value
		case "accuracy":
			stages.Accuracy = value
		case "evasion":
			stages.Evasion = value
		default:
			err = fmt.Errorf("unsupported stat stage %q", stat)
			return
		}
	}

	return
}

// decodeRatio validates source fractions used for healing, draining, and recoil.
func decodeRatio(source []int) (ratio dexmoves.EffectRatio, err error) {
	if len(source) == 0 {
		return
	}

	if len(source) != 2 || source[0] <= 0 || source[1] <= 0 {
		err = fmt.Errorf("effect ratio must contain two positive integers")
		return
	}

	ratio = dexmoves.EffectRatio{Numerator: source[0], Denominator: source[1]}
	return
}

// decodeMultiHit supports fixed hit counts and inclusive source ranges.
func decodeMultiHit(source json.RawMessage) (hitRange dexmoves.MultiHitRange, err error) {
	if len(source) == 0 || bytes.Equal(source, []byte("null")) {
		return
	}

	var fixed int
	if err = json.Unmarshal(source, &fixed); err == nil {
		if fixed < 1 {
			err = fmt.Errorf("hit count must be positive")
			return
		}

		hitRange = dexmoves.MultiHitRange{Minimum: fixed, Maximum: fixed}
		return
	}

	var values []int
	if err = json.Unmarshal(source, &values); err != nil {
		return
	}

	if len(values) != 2 || values[0] < 1 || values[1] < values[0] {
		err = fmt.Errorf("hit range must contain an ascending pair of positive integers")
		return
	}

	hitRange = dexmoves.MultiHitRange{Minimum: values[0], Maximum: values[1]}
	return
}

// effectsExpression renders nonzero effect fields as a generated struct literal.
func effectsExpression(effects dexmoves.MoveEffects) (expression string) {
	var (
		fields               []string
		secondaryExpressions []string
	)

	if effects.Boosts != (dexmoves.StatStages{}) {
		fields = append(fields, "Boosts: "+stagesExpression(effects.Boosts))
	}

	if effects.ZMoveBoosts != (dexmoves.StatStages{}) {
		fields = append(fields, "ZMoveBoosts: "+stagesExpression(effects.ZMoveBoosts))
	}

	if effects.ZMoveEffect != "" {
		fields = append(fields, fmt.Sprintf("ZMoveEffect: ZMoveEffect(%q)", effects.ZMoveEffect))
	}
	if effects.SelfBoosts != (dexmoves.StatStages{}) {
		fields = append(fields, "SelfBoosts: "+stagesExpression(effects.SelfBoosts))
	}

	if effects.Status != "" {
		fields = append(fields, fmt.Sprintf("Status: Status(%q)", effects.Status))
	}

	if effects.SelfStatus != "" {
		fields = append(fields, fmt.Sprintf("SelfStatus: Status(%q)", effects.SelfStatus))
	}

	if effects.VolatileStatus != "" {
		fields = append(fields, fmt.Sprintf("VolatileStatus: VolatileStatus(%q)", effects.VolatileStatus))
	}

	if effects.SelfVolatile != "" {
		fields = append(fields, fmt.Sprintf("SelfVolatile: VolatileStatus(%q)", effects.SelfVolatile))
	}

	if effects.Heal != (dexmoves.EffectRatio{}) {
		fields = append(fields, "Heal: "+ratioExpression(effects.Heal))
	}

	if effects.Drain != (dexmoves.EffectRatio{}) {
		fields = append(fields, "Drain: "+ratioExpression(effects.Drain))
	}

	if effects.Recoil != (dexmoves.EffectRatio{}) {
		fields = append(fields, "Recoil: "+ratioExpression(effects.Recoil))
	}

	if effects.PPDrain != 0 {
		fields = append(fields, fmt.Sprintf("PPDrain: %d", effects.PPDrain))
	}

	if len(effects.PPBasePower) > 0 {
		var powers []string
		for _, power := range effects.PPBasePower {
			powers = append(powers, fmt.Sprintf("%d", power))
		}
		fields = append(fields, "PPBasePower: []int{"+strings.Join(powers, ", ")+"}")
	}

	if effects.BasePowerMode != dexmoves.BasePowerModeNone {
		fields = append(fields, fmt.Sprintf("BasePowerMode: BasePowerMode(%q)", effects.BasePowerMode))
	}

	if effects.ZMoveBasePower > 0 {
		fields = append(fields, fmt.Sprintf("ZMoveBasePower: %d", effects.ZMoveBasePower))
	}

	if effects.RestoreAllPP {
		fields = append(fields, "RestoreAllPP: true")
	}

	if effects.SelfFaint {
		fields = append(fields, "SelfFaint: true")
	}

	if effects.StruggleRecoil {
		fields = append(fields, "StruggleRecoil: true")
	}

	if effects.Weather != dexmoves.WeatherNone {
		fields = append(fields, fmt.Sprintf("Weather: Weather(%q)", effects.Weather))
	}

	if effects.Terrain != dexmoves.TerrainNone {
		fields = append(fields, fmt.Sprintf("Terrain: Terrain(%q)", effects.Terrain))
	}

	if effects.SelfSwitch {
		fields = append(fields, "SelfSwitch: true")
	}

	if effects.MultiHit != (dexmoves.MultiHitRange{}) {
		fields = append(fields, fmt.Sprintf("MultiHit: MultiHitRange{Minimum: %d, Maximum: %d}", effects.MultiHit.Minimum, effects.MultiHit.Maximum))
	}

	for _, secondary := range effects.Secondaries {
		secondaryExpressions = append(secondaryExpressions, fmt.Sprintf("{Chance: %d, Status: Status(%q), VolatileStatus: VolatileStatus(%q), Boosts: %s, SelfStatus: Status(%q), SelfVolatile: VolatileStatus(%q), SelfBoosts: %s}", secondary.Chance, secondary.Status, secondary.VolatileStatus, stagesExpression(secondary.Boosts), secondary.SelfStatus, secondary.SelfVolatile, stagesExpression(secondary.SelfBoosts)))
	}

	if len(secondaryExpressions) > 0 {
		fields = append(fields, "Secondaries: []SecondaryEffect{"+strings.Join(secondaryExpressions, ", ")+"}")
	}

	expression = "MoveEffects{" + strings.Join(fields, ", ") + "}"
	return
}

// stagesExpression writes the present nonzero stat stage changes.
func stagesExpression(stages dexmoves.StatStages) (expression string) {
	var fields []string
	for _, field := range []struct {
		name  string
		value int
	}{
		{name: "Attack", value: stages.Attack},
		{name: "Defense", value: stages.Defense},
		{name: "SpecialAttack", value: stages.SpecialAttack},
		{name: "SpecialDefense", value: stages.SpecialDefense},
		{name: "Speed", value: stages.Speed},
		{name: "Accuracy", value: stages.Accuracy},
		{name: "Evasion", value: stages.Evasion},
	} {
		if field.value != 0 {
			fields = append(fields, fmt.Sprintf("%s: %d", field.name, field.value))
		}
	}

	expression = "StatStages{" + strings.Join(fields, ", ") + "}"
	return
}

// ratioExpression writes a generated fraction literal.
func ratioExpression(ratio dexmoves.EffectRatio) (expression string) {
	expression = fmt.Sprintf("EffectRatio{Numerator: %d, Denominator: %d}", ratio.Numerator, ratio.Denominator)
	return
}

// decodeWeather normalizes Showdown move weather names into the shared enum.
func decodeWeather(source string) (weather dexmoves.Weather, err error) {
	switch strings.ToLower(source) {
	case "":
		weather = dexmoves.WeatherNone
	case "raindance":
		weather = dexmoves.WeatherRain
	case "sunnyday":
		weather = dexmoves.WeatherSun
	case "sandstorm":
		weather = dexmoves.WeatherSandstorm
	case "hail":
		weather = dexmoves.WeatherHail
	case "snowscape":
		weather = dexmoves.WeatherSnow
	default:
		err = fmt.Errorf("unsupported weather %q", source)
	}

	return
}

// decodeTerrain normalizes Showdown terrain names into the shared enum.
func decodeTerrain(source string) (terrain dexmoves.Terrain, err error) {
	switch strings.ToLower(source) {
	case "":
		terrain = dexmoves.TerrainNone
	case "electricterrain":
		terrain = dexmoves.TerrainElectric
	case "grassyterrain":
		terrain = dexmoves.TerrainGrassy
	case "mistyterrain":
		terrain = dexmoves.TerrainMisty
	case "psychicterrain":
		terrain = dexmoves.TerrainPsychic
	default:
		err = fmt.Errorf("unsupported terrain %q", source)
	}

	return
}

// decodeSelfSwitch accepts Showdown's boolean and named self-switch forms.
func decodeSelfSwitch(source json.RawMessage) (enabled bool, err error) {
	if len(source) == 0 {
		return
	}

	if err = json.Unmarshal(source, &enabled); err == nil {
		return
	}

	var mode string
	if err = json.Unmarshal(source, &mode); err == nil {
		enabled = mode != ""
	}

	return
}
