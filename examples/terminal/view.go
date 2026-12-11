package main

import (
	"fmt"
	"strings"

	"github.com/z46-dev/zpokemon/engine"
)

// formatTeam displays every team member, active status, and current HP.
func formatTeam(state engine.StateSnapshot, playerID string) (text string) {
	var builder strings.Builder
	for _, player := range state.Players {
		if player.ID != playerID {
			continue
		}

		for teamIndex, pokemon := range player.Team {
			var active bool
			for _, activeIndex := range player.ActiveIndices {
				if teamIndex == activeIndex {
					active = true
					break
				}
			}

			var marker string = "  "
			if active {
				marker = "> "
			}

			var stateLabel string = ""
			if pokemon.HP <= 0 {
				stateLabel = "  FAINTED"
			}

			fmt.Fprintf(&builder, "%s%-13s %3d/%-3d HP%s\n", marker, pokemon.Species.Name, pokemon.HP, pokemon.MaxHP, stateLabel)
			fmt.Fprintf(&builder, "  [%s]\n", healthBar(pokemon.HP, pokemon.MaxHP))
		}

		break
	}

	text = strings.TrimRight(builder.String(), "\n")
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
func formatEvent(state engine.StateSnapshot, event engine.Event) (line string) {
	var (
		actorName  string = teamName(state, event.Actor.PlayerID, event.Actor.TeamIndex)
		targetName string
	)

	if event.Target != nil {
		targetName = teamName(state, event.Target.PlayerID, event.Target.TeamIndex)
	}

	switch event.Kind {
	case engine.EventMoveUsed:
		line = fmt.Sprintf("%s used %s on %s · %d damage", actorName, event.Move.Name, targetName, event.Amount)
	case engine.EventMoveMissed:
		line = fmt.Sprintf("%s's %s missed", actorName, event.Move.Name)
	case engine.EventMoveImmune:
		line = fmt.Sprintf("%s's move had no effect on %s", actorName, targetName)
	case engine.EventPokemonSwitched:
		line = fmt.Sprintf("%s switched out · %s entered", actorName, targetName)
	case engine.EventPokemonFainted:
		line = fmt.Sprintf("%s fainted", targetName)
	case engine.EventMoveFailed:
		line = fmt.Sprintf("%s could not act", actorName)
	default:
		line = string(event.Kind)
	}

	return
}

// teamName returns the species name at a participant's team index.
func teamName(state engine.StateSnapshot, playerID string, teamIndex int) (name string) {
	for _, player := range state.Players {
		if player.ID == playerID && teamIndex >= 0 && teamIndex < len(player.Team) {
			name = player.Team[teamIndex].Species.Name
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
