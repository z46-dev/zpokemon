package main

import (
	"fmt"
	"strings"

	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/engine"
)

// formatTeam displays every team member, active status, and current HP.
func formatTeam(participant engine.ParticipantView) (text string) {
	var builder strings.Builder
	for _, pokemon := range participant.Team {
		var marker string = " "
		if pokemon.Active {
			marker = "> "
		}

		var stateLabel string = ""
		if pokemon.Health.Value <= 0 {
			stateLabel = " FAINTED"
		} else if pokemon.Status != "" {
			stateLabel = fmt.Sprintf(" %s", strings.ToUpper(string(pokemon.Status)))
		} else if pokemon.Confused {
			stateLabel = " CONFUSED"
		} else if pokemon.Drowsy {
			stateLabel = " DROWSY"
		} else if pokemon.Seeded {
			stateLabel = " LEECH SEEDED"
		} else if pokemon.Trapped {
			stateLabel = " TRAPPED"
		} else if pokemon.Rooted {
			stateLabel = " ROOTED"
		} else if pokemon.AquaRing {
			stateLabel = " AQUA RING"
		} else if pokemon.Nightmared {
			stateLabel = " NIGHTMARE"
		} else if pokemon.SaltCured {
			stateLabel = " SALT CURED"
		}

		if pokemon.Health.Unit == engine.HealthPercentage {
			fmt.Fprintf(&builder, "%s%-13s Lv.%d %5.1f%% HP%s\n", marker, pokemon.Species.Name, pokemon.Level, pokemon.Health.Value, stateLabel)
		} else {
			fmt.Fprintf(&builder, "%s%-13s Lv.%d %3.0f/%-3.0f HP%s\n", marker, pokemon.Species.Name, pokemon.Level, pokemon.Health.Value, pokemon.Health.Maximum, stateLabel)
		}

		fmt.Fprintf(&builder, " [%s]\n", healthBar(int(pokemon.Health.Value), int(pokemon.Health.Maximum)))
	}

	text = strings.TrimRight(builder.String(), "\n")
	return
}

// moveEffectiveness reports effectiveness against the current opposing active Pokemon.
func moveEffectiveness(view engine.PlayerView, move *moves.Move) (label string) {
	for _, participant := range view.Opponents {
		for _, pokemon := range participant.Team {
			if !pokemon.Active || pokemon.Health.Value <= 0 {
				continue
			}

			label = effectivenessLabel(move.Type, pokemon.Species.Types)
			return
		}
	}

	label = "unknown"
	return
}

// teamPokemon returns one participant's safe view for a team slot.
func teamPokemon(view engine.PlayerView, playerID string, teamIndex int) (pokemon engine.PokemonView, found bool) {
	var participants []engine.ParticipantView = append([]engine.ParticipantView{view.Player}, view.Allies...)
	participants = append(participants, view.Opponents...)
	for _, participant := range participants {
		if participant.ID == playerID && teamIndex >= 0 && teamIndex < len(participant.Team) {
			pokemon = participant.Team[teamIndex]
			found = true
			return
		}
	}

	return
}

// effectivenessLabel formats the multiplier after applying all of the defender's types.
func effectivenessLabel(attackingType types.Type, defendingTypes []types.Type) (label string) {
	var (
		multiplier float64
		err        error
	)

	if multiplier, err = types.Effectiveness(attackingType, defendingTypes...); err != nil {
		label = "unknown"
		return
	}

	switch multiplier {
	case 0:
		label = "0×"
	case 0.25:
		label = "0.25×"
	case 0.5:
		label = "0.5×"
	case 1:
		label = "1×"
	case 2:
		label = "2×"
	case 4:
		label = "4×"
	default:
		label = fmt.Sprintf("%g×", multiplier)
	}

	return
}

// healthBar renders current HP as a compact fixed-width gauge.
func healthBar(hp, maximum int) (bar string) {
	const width int = 18
	if maximum <= 0 {
		return strings.Repeat("-", width)
	}

	var filled int = hp * width / maximum
	if filled > width {
		filled = width
	}

	bar = strings.Repeat("#", filled) + strings.Repeat("-", width-filled)
	return
}

// formatEvent turns a resolver event into a readable battle-log entry.
func formatEvent(view engine.PlayerView, event engine.EventView) (line string) {
	var (
		actorName  string = teamName(view, event.Actor.PlayerID, event.Actor.TeamIndex)
		targetName string
	)

	if event.Target != nil {
		targetName = teamName(view, event.Target.PlayerID, event.Target.TeamIndex)
	}

	switch event.Kind {
	case engine.EventZMoveUsed:
		line = fmt.Sprintf("%s called on its Z-Crystal", actorName)
	case engine.EventMegaEvolved:
		line = fmt.Sprintf("%s Mega Evolved", actorName)
	case engine.EventMoveUsed:
		line = fmt.Sprintf("%s used %s on %s", actorName, event.Move.Name, targetName)
		if event.Critical {
			line += " · critical hit"
		}

		if event.Effectiveness > 1 {
			line += " · super effective"
		} else if event.Effectiveness > 0 && event.Effectiveness < 1 {
			line += " · not very effective"
		}
	case engine.EventMoveMissed:
		line = fmt.Sprintf("%s's %s missed", actorName, event.Move.Name)
	case engine.EventMoveImmune:
		line = fmt.Sprintf("%s's %s had no effect on %s", actorName, event.Move.Name, targetName)
	case engine.EventPokemonSwitched:
		line = fmt.Sprintf("%s switched out · %s entered", actorName, targetName)
	case engine.EventPokemonFainted:
		line = fmt.Sprintf("%s fainted", targetName)
	case engine.EventMoveFailed:
		line = fmt.Sprintf("%s could not act", actorName)
	case engine.EventStatusChanged:
		if event.Status == "" {
			line = fmt.Sprintf("%s recovered from its status", actorName)
		} else {
			line = fmt.Sprintf("%s was afflicted with %s", targetName, strings.ToUpper(string(event.Status)))
		}
	case engine.EventStatStagesChanged:
		line = fmt.Sprintf("%s's stats changed", targetName)
	case engine.EventMoveBlocked:
		line = fmt.Sprintf("%s's move was blocked", actorName)
	case engine.EventMoveReflected:
		line = fmt.Sprintf("%s's %s was reflected by %s", actorName, event.Move.Name, targetName)
	case engine.EventHealed:
		line = fmt.Sprintf("%s restored HP", actorName)
	case engine.EventPPChanged:
		if event.Amount > 0 {
			line = fmt.Sprintf("%s restored %d PP to %s", actorName, event.Amount, event.Move.Name)
		} else {
			line = fmt.Sprintf("%s lost %d PP from %s", targetName, -event.Amount, event.Move.Name)
		}
	case engine.EventItemConsumed:
		line = fmt.Sprintf("%s consumed %s", actorName, event.Item.Name)
	case engine.EventItemRemoved:
		line = fmt.Sprintf("%s knocked away %s", targetName, event.Item.Name)
	case engine.EventItemRestored:
		line = fmt.Sprintf("%s restored its %s", actorName, event.Item.Name)
	case engine.EventPokemonTypeChanged:
		if len(event.Types) > 0 {
			line = fmt.Sprintf("%s changed to %s type", actorName, event.Types[0])
		}
	case engine.EventFieldChanged:
		if event.WeatherChanged {
			if event.Weather == moves.WeatherNone {
				line = "The weather cleared"
			} else {
				line = fmt.Sprintf("The weather became %s", event.Weather)
			}
		} else if event.TerrainChanged {
			if event.Terrain == moves.TerrainNone {
				line = "The terrain faded"
			} else {
				line = fmt.Sprintf("The terrain became %s", event.Terrain)
			}
		}
	case engine.EventProtected:
		if event.Volatile == moves.VolatileEndure {
			line = fmt.Sprintf("%s braced itself to endure a hit", actorName)
		} else {
			line = fmt.Sprintf("%s protected itself with %s", actorName, string(event.Volatile))
		}
	case engine.EventSubstituteCreated:
		line = fmt.Sprintf("%s created a substitute", actorName)
	case engine.EventSubstituteBroken:
		line = fmt.Sprintf("%s's substitute broke", targetName)
	case engine.EventResidualDamage:
		var cause string = strings.ToUpper(string(event.Status))
		if event.Weather != moves.WeatherNone {
			cause = string(event.Weather)
		}

		if event.Volatile != "" {
			cause = string(event.Volatile)
			if event.Volatile == moves.VolatileBaddreams {
				cause = "Bad Dreams"
			}
		}

		line = fmt.Sprintf("%s was hurt by %s", targetName, cause)
	case engine.EventVolatileChanged:
		if event.VolatileActive {
			line = fmt.Sprintf("%s became %s", targetName, string(event.Volatile))
		} else {
			line = fmt.Sprintf("%s is no longer %s", actorName, string(event.Volatile))
		}
	case engine.EventConfusionDamage:
		line = fmt.Sprintf("%s hurt itself in confusion", actorName)
	case engine.EventProtectionDamage:
		line = fmt.Sprintf("%s was hurt by %s", actorName, string(event.Volatile))
	case engine.EventRecoilDamage:
		var damagedName string = targetName
		if damagedName == "" {
			damagedName = actorName
		}

		if event.Item != nil {
			line = fmt.Sprintf("%s took %d damage from %s", damagedName, event.Amount, event.Item.Name)
		} else if event.Move != nil && (event.Move.Effects.Recoil.Numerator > 0 || event.Move.Effects.StruggleRecoil) {
			line = fmt.Sprintf("%s took %d recoil damage from %s", damagedName, event.Amount, event.Move.Name)
		} else {
			line = fmt.Sprintf("%s took %d damage triggered by %s", damagedName, event.Amount, actorName)
		}
	default:
		line = string(event.Kind)
	}

	return
}

// teamName returns the species name at a participant's team index.
func teamName(view engine.PlayerView, playerID string, teamIndex int) (name string) {
	var participants []engine.ParticipantView = append([]engine.ParticipantView{view.Player}, view.Allies...)
	participants = append(participants, view.Opponents...)
	for _, participant := range participants {
		if participant.ID == playerID && teamIndex >= 0 && teamIndex < len(participant.Team) {
			name = participant.Team[teamIndex].Species.Name
			return
		}
	}

	name = fmt.Sprintf("%s's slot %d", playerID, teamIndex+1)
	return
}

// joinLines joins the retained battle log for display.
func joinLines(lines []string) (text string) {
	text = strings.Join(lines, "\n")
	return
}
