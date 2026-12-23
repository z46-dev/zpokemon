package engine

import (
	"fmt"
	"time"

	"github.com/z46-dev/zpokemon/regulation"
)

const (
	defaultActionTimeLimit       time.Duration = 60 * time.Second
	defaultPresentationTimeLimit time.Duration = 2 * time.Minute
	maximumTeamSize                            = 6
)

// NewBattle validates the initial teams and starts the first shared action window.
func NewBattle(config Config) (battle *Battle, err error) {
	if config.Resolver == nil {
		err = fmt.Errorf("battle requires a turn resolver")
		return
	}

	if config.Clock == nil {
		config.Clock = systemClock{}
	}

	if config.ActionTimeLimit <= 0 {
		config.ActionTimeLimit = defaultActionTimeLimit
	}

	if config.PresentationTimeLimit <= 0 {
		config.PresentationTimeLimit = defaultPresentationTimeLimit
	}

	if config.Regulation == nil {
		config.Regulation = regulation.Champions()
	}

	switch config.Regulation.StatMode() {
	case StatModeChampions, StatModeTraditional:
	default:
		err = fmt.Errorf("battle regulation has an invalid stat mode")
		return
	}

	var (
		formatCounts []int = config.Regulation.Format().ActivePokemonPerSide()
		sides        []SideConfig
	)

	if len(config.Sides) > 0 {
		if len(config.Players) > 0 {
			err = fmt.Errorf("configure either sides or legacy players, not both")
			return
		}

		sides = config.Sides
	} else {
		if len(config.Players) < 2 {
			err = fmt.Errorf("a battle requires at least two sides")
			return
		}

		sides = make([]SideConfig, len(config.Players))
		for index, player := range config.Players {
			sides[index] = SideConfig{ID: player.ID, Players: []PlayerConfig{player}}
		}
	}

	if len(sides) != len(formatCounts) {
		err = fmt.Errorf("battle side count does not match regulation format %q", config.Regulation.Format().Name())
		return
	}

	var participantCount int
	for _, sideConfig := range sides {
		participantCount += len(sideConfig.Players)
	}

	battle = &Battle{
		clock:                 config.Clock,
		resolver:              config.Resolver,
		actionTimeLimit:       config.ActionTimeLimit,
		presentationTimeLimit: config.PresentationTimeLimit,
		regulation:            config.Regulation,
		state: StateSnapshot{
			Turn: 1, Sides: make([]Side, 0, len(sides)),
			Players: make([]Player, 0, participantCount),
		},
		phase:          PhaseAwaitingActions,
		forfeitedSides: make(map[string]bool),
	}

	if err = battle.initializeSides(sides, formatCounts); err != nil {
		battle = nil
		return
	}

	for _, player := range battle.state.Players {
		if !activeTeamHealthy(player) {
			err = fmt.Errorf("player %q must start with a living active Pokémon", player.ID)
			battle = nil
			return
		}
	}

	if initializer, supportsInitialization := config.Resolver.(BattleInitializer); supportsInitialization {
		if battle.state, err = initializer.Initialize(battle.state); err != nil {
			battle = nil
			return
		}
	}

	battle.startActionWindow(config.Clock.Now())
	return
}

// startActionWindow creates one request per active Pokémon with a shared deadline.
func (battle *Battle) startActionWindow(now time.Time) {
	battle.phase = PhaseAwaitingActions
	battle.deadline = now.Add(battle.actionTimeLimit)
	battle.requests = make([]ActionRequest, 0)
	for _, player := range battle.state.Players {
		if battle.forfeitedSides[player.SideID] {
			continue
		}

		for _, activeIndex := range player.ActiveIndices {
			if player.Team[activeIndex].HP <= 0 {
				continue
			}

			battle.nextRequestID++
			var (
				active  Pokemon       = clonePokemon([]Pokemon{player.Team[activeIndex]})[0]
				request ActionRequest = ActionRequest{
					RequestID: battle.nextRequestID, Turn: battle.state.Turn, PlayerID: player.ID,
					Actor:    PokemonTarget{SideID: player.SideID, PlayerID: player.ID, TeamIndex: activeIndex},
					Deadline: battle.deadline, Active: active,
					Moves: availableMoves(active), Options: moveOptions(active),
				}
			)

			if player.Team[activeIndex].PartialTrapTurns == 0 && !player.Team[activeIndex].Ingrained && player.Team[activeIndex].Volatile.OctolockSource == (PokemonTarget{}) && !player.Team[activeIndex].Volatile.NoRetreat {
				for teamIndex, pokemon := range player.Team {
					if !containsIndex(player.ActiveIndices, teamIndex) && pokemon.HP > 0 {
						request.Switches = append(request.Switches, teamIndex)
					}
				}
			}

			battle.requests = append(battle.requests, request)
		}
	}
}

// containsIndex reports whether a team slot is currently active for a participant.
func containsIndex(activeIndices []int, candidate int) (found bool) {
	for _, activeIndex := range activeIndices {
		if activeIndex == candidate {
			found = true
			return
		}
	}

	return
}

// activeTeamHealthy reports whether every selected starting combatant has positive HP.
func activeTeamHealthy(player Player) (healthy bool) {
	healthy = true
	for _, teamIndex := range player.ActiveIndices {
		if player.Team[teamIndex].HP <= 0 {
			healthy = false
			return
		}
	}

	return
}
