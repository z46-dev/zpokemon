package engine

import (
	"fmt"
	"time"

	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/natures"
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

	if len(config.Players) != 2 {
		err = fmt.Errorf("a battle requires exactly two players")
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

	battle = &Battle{
		clock:                 config.Clock,
		resolver:              config.Resolver,
		actionTimeLimit:       config.ActionTimeLimit,
		presentationTimeLimit: config.PresentationTimeLimit,
		regulation:            config.Regulation,
		state:                 StateSnapshot{Turn: 1, Players: make([]Player, 0, len(config.Players))},
		phase:                 PhaseAwaitingActions,
	}

	if err = battle.initializePlayers(config.Players); err != nil {
		battle = nil
		return
	}

	for _, player := range battle.state.Players {
		if player.Team[player.ActiveIndex].HP == 0 {
			err = fmt.Errorf("player %q must start with a living active Pokémon", player.ID)
			battle = nil
			return
		}
	}

	battle.startActionWindow(config.Clock.Now())
	return
}

// initializePlayers validates each team and copies its starting state.
func (battle *Battle) initializePlayers(players []PlayerConfig) (err error) {
	var playerIDs map[string]bool = make(map[string]bool, len(players))
	for _, config := range players {
		if config.ID == "" {
			err = fmt.Errorf("player ID must not be empty")
			return
		}

		if playerIDs[config.ID] {
			err = fmt.Errorf("player ID %q is duplicated", config.ID)
			return
		}

		if len(config.Team) == 0 || len(config.Team) > maximumTeamSize {
			err = fmt.Errorf("player %q must have between one and %d Pokémon", config.ID, maximumTeamSize)
			return
		}

		playerIDs[config.ID] = true

		var player Player = Player{ID: config.ID, Name: config.Name, Team: make([]Pokemon, len(config.Team))}
		for teamIndex, build := range config.Team {
			if player.Team[teamIndex], err = createPokemon(build, battle.regulation.StatMode()); err != nil {
				err = fmt.Errorf("player %q team slot %d: %w", config.ID, teamIndex, err)
				return
			}

			if err = validateRegulation(battle.regulation, player.Team[teamIndex]); err != nil {
				err = fmt.Errorf("player %q team slot %d: %w", config.ID, teamIndex, err)
				return
			}
		}

		battle.state.Players = append(battle.state.Players, player)
	}

	return
}

// Regulation returns the immutable rules used by this battle.
func (battle *Battle) Regulation() (rules *regulation.Regulation) {
	rules = battle.regulation
	return
}

// validateRegulation enforces the regulation's species, move, ability, and item filters.
func validateRegulation(regulationData *regulation.Regulation, pokemon Pokemon) (err error) {
	if !regulationData.AllowsSpecies(pokemon.Species) {
		err = fmt.Errorf("species %q is disallowed by regulation %q", pokemon.Species.Name, regulationData.Name())
		return
	}

	for _, move := range pokemon.Moves {
		if !regulationData.AllowsMove(move) {
			err = fmt.Errorf("move %q is disallowed by regulation %q", move.Name, regulationData.Name())
			return
		}
	}

	if !regulationData.AllowsAbility(pokemon.Ability) {
		err = fmt.Errorf("ability is disallowed by regulation %q", regulationData.Name())
		return
	}

	if !regulationData.AllowsItem(pokemon.Item) {
		err = fmt.Errorf("item is disallowed by regulation %q", regulationData.Name())
		return
	}

	return
}

// createPokemon validates a build and calculates its full-health battle state.
func createPokemon(build PokemonConfig, mode StatMode) (pokemon Pokemon, err error) {
	if build.Species == nil {
		err = fmt.Errorf("species is required")
		return
	}

	if len(build.Moves) == 0 || len(build.Moves) > 4 {
		err = fmt.Errorf("a battle Pokémon must have between one and four moves")
		return
	}

	for _, move := range build.Moves {
		if move == nil {
			err = fmt.Errorf("moves must not contain nil entries")
			return
		}
	}

	var (
		alignment         *natures.Nature = build.StatAlignment
		nature            *natures.Nature = build.Nature
		calculationNature *natures.Nature
		stats             StatSpread
	)

	if nature == nil {
		nature = natures.ByName.Hardy
	}

	if alignment == nil {
		alignment = nature
	}

	if build.Nature != nil && !build.Nature.IsValid() {
		err = fmt.Errorf("nature is invalid")
		return
	}

	if alignment != nil && !alignment.IsValid() {
		err = fmt.Errorf("stat alignment is invalid")
		return
	}

	calculationNature = nature
	if mode == StatModeChampions {
		calculationNature = alignment
	}

	if stats, err = CalculateStats(build.Species, build.Level, calculationNature, build.EVs, build.IVs, build.StatPoints, mode); err != nil {
		return
	}

	pokemon = Pokemon{
		Species: build.Species, Moves: append([]*moves.Move(nil), build.Moves...), Ability: build.Ability,
		Item: build.Item, Level: build.Level, Nature: nature, StatAlignment: alignment,
		EVs: build.EVs, IVs: build.IVs, StatPoints: build.StatPoints, Stats: stats,
		HP: stats.HP, MaxHP: stats.HP,
	}

	if pokemon.Ability == nil {
		pokemon.Ability = build.Species.Abilities.Primary
	}

	return
}

// validatePokemon checks a combatant's runtime HP and move state.
func validatePokemon(pokemon *Pokemon) (err error) {
	if pokemon.Species == nil {
		err = fmt.Errorf("species is required")
		return
	}

	if pokemon.MaxHP <= 0 || pokemon.HP < 0 || pokemon.HP > pokemon.MaxHP {
		err = fmt.Errorf("HP must be between zero and a positive maximum")
		return
	}

	if len(pokemon.Moves) == 0 || len(pokemon.Moves) > 4 {
		err = fmt.Errorf("a battle Pokémon must have between one and four moves")
		return
	}

	for _, move := range pokemon.Moves {
		if move == nil {
			err = fmt.Errorf("moves must not contain nil entries")
			return
		}
	}
	return
}

// startActionWindow creates simultaneous requests with one shared deadline.
func (battle *Battle) startActionWindow(now time.Time) {
	battle.phase = PhaseAwaitingActions
	battle.deadline = now.Add(battle.actionTimeLimit)
	battle.requests = make([]ActionRequest, 0, len(battle.state.Players))

	for _, player := range battle.state.Players {
		battle.nextRequestID++

		var (
			active  Pokemon       = clonePokemon([]Pokemon{player.Team[player.ActiveIndex]})[0]
			request ActionRequest = ActionRequest{
				RequestID: battle.nextRequestID,
				Turn:      battle.state.Turn,
				PlayerID:  player.ID,
				Deadline:  battle.deadline,
				Active:    active,
				Moves:     append([]*moves.Move(nil), active.Moves...),
			}
		)

		for teamIndex, pokemon := range player.Team {
			if teamIndex != player.ActiveIndex && pokemon.HP > 0 {
				request.Switches = append(request.Switches, teamIndex)
			}
		}

		battle.requests = append(battle.requests, request)
	}
}
