package engine

import (
	"fmt"

	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/dex/types"
)

// HealthUnit identifies the scale used by a player-facing health reading.
type HealthUnit string

const (
	HealthPoints     HealthUnit = "hp"
	HealthPercentage HealthUnit = "percent"
)

// HealthReading represents visible HP without exposing a hidden raw value.
type HealthReading struct {
	Value   float64
	Maximum float64
	Unit    HealthUnit
}

// PokemonView contains only information this player may see about one combatant.
type PokemonView struct {
	Species     *species.Species
	Level       uint8
	Health      HealthReading
	Active      bool
	Moves       []*moves.Move
	Status      moves.Status
	Confused    bool
	Drowsy      bool
	Seeded      bool
	Trapped     bool
	Rooted      bool
	AquaRing    bool
	Nightmared  bool
	SaltCured   bool
	Stages      moves.StatStages
	Volatiles   []moves.VolatileStatus
	MoveOptions []MoveOption
}

// ParticipantView contains the visible roster and active slots for one participant.
type ParticipantView struct {
	ID   string
	Name string
	Team []PokemonView
}

// EventView contains public battle information without internal damage values.
type EventView struct {
	Kind           EventKind
	Actor          PokemonTarget
	Move           *moves.Move
	Target         *PokemonTarget
	Status         moves.Status
	Volatile       moves.VolatileStatus
	VolatileActive bool
	Stages         moves.StatStages
	Amount         int
	Critical       bool
	Effectiveness  float64
	Item           *items.Item
	Weather        moves.Weather
	Terrain        moves.Terrain
	WeatherChanged bool
	TerrainChanged bool
	Types          []types.Type
}

// FieldView exposes field conditions without setter priority or source internals.
type FieldView struct {
	Weather      moves.Weather
	WeatherTurns uint8
	Terrain      moves.Terrain
	TerrainTurns uint8
}

// PlayerView is the sanitized battle view intended for one client.
type PlayerView struct {
	Turn         uint64
	Phase        Phase
	Field        FieldView
	Player       ParticipantView
	Allies       []ParticipantView
	Opponents    []ParticipantView
	Requests     []ActionRequest
	Events       []EventView
	WinnerSideID string
	WinnerID     string
	Draw         bool
}

// ViewFor builds the information this participant is permitted to observe.
func (battle *Battle) ViewFor(playerID string) (view PlayerView, err error) {
	battle.mutex.Lock()
	defer battle.mutex.Unlock()

	view, err = battle.viewForLocked(playerID)
	return
}

// viewForLocked builds a player view while the battle mutex is held.
func (battle *Battle) viewForLocked(playerID string) (view PlayerView, err error) {
	var ownPlayer *Player
	for index := range battle.state.Players {
		if battle.state.Players[index].ID == playerID {
			ownPlayer = &battle.state.Players[index]
			break
		}
	}

	if ownPlayer == nil {
		err = fmt.Errorf("unknown player %q", playerID)
		return
	}

	view.Turn = battle.state.Turn
	view.Phase = battle.phase
	view.Field = FieldView{
		Weather: battle.state.Field.Weather.Kind, WeatherTurns: battle.state.Field.Weather.Turns,
		Terrain: battle.state.Field.Terrain.Kind, TerrainTurns: battle.state.Field.Terrain.Turns,
	}

	view.Player = participantView(*ownPlayer, ownPlayer.SideID, battle.regulation.HidesOpponentHealth())
	for _, participant := range battle.state.Players {
		if participant.ID == playerID {
			continue
		}

		if participant.SideID == ownPlayer.SideID {
			view.Allies = append(view.Allies, participantView(participant, ownPlayer.SideID, battle.regulation.HidesOpponentHealth()))
		} else {
			view.Opponents = append(view.Opponents, participantView(participant, ownPlayer.SideID, battle.regulation.HidesOpponentHealth()))
		}
	}

	for _, request := range battle.requests {
		if request.PlayerID == playerID {
			var requestCopy ActionRequest = cloneRequests([]ActionRequest{request})[0]
			if request.Actor.TeamIndex >= 0 && request.Actor.TeamIndex < len(ownPlayer.Team) {
				var pokemon Pokemon = ownPlayer.Team[request.Actor.TeamIndex]
				requestCopy.CanMegaEvolve = battle.regulation.MegaEvolutionEnabled() && canMegaEvolve(battle.state, request.Actor, pokemon)
				requestCopy.CanUseZMove = battle.regulation.ZMovesEnabled() && canUseAnyZMove(battle.state, request.Actor, pokemon, requestCopy.Moves)
			}

			view.Requests = append(view.Requests, requestCopy)
		}
	}

	if battle.result != nil {
		view.WinnerSideID = battle.result.WinnerSideID
		view.WinnerID = battle.result.WinnerID
		view.Draw = battle.result.Draw
		for _, event := range battle.result.Events {
			if event.Kind == EventPPChanged && event.Target != nil && event.Target.SideID != ownPlayer.SideID {
				continue
			}

			view.Events = append(view.Events, EventView{Kind: event.Kind, Actor: event.Actor, Move: event.Move, Target: cloneTarget(event.Target), Status: event.Status, Volatile: event.Volatile, VolatileActive: event.VolatileActive, Stages: event.Stages, Amount: event.Amount, Critical: event.Critical, Effectiveness: event.Effectiveness, Item: event.Item, Weather: event.Weather, Terrain: event.Terrain, WeatherChanged: event.WeatherChanged, TerrainChanged: event.TerrainChanged, Types: append([]types.Type(nil), event.Types...)})
		}
	}

	return
}

// participantView hides opponents' move lists and applies the regulation's HP visibility rule.
func participantView(participant Player, viewerSideID string, hideOpponentHealth bool) (view ParticipantView) {
	view.ID = participant.ID
	view.Name = participant.Name
	view.Team = make([]PokemonView, len(participant.Team))
	for index, pokemon := range participant.Team {
		var (
			ownSide bool          = participant.SideID == viewerSideID
			reading HealthReading = HealthReading{Value: float64(pokemon.HP), Maximum: float64(pokemon.MaxHP), Unit: HealthPoints}
		)

		if !ownSide && hideOpponentHealth && pokemon.MaxHP > 0 {
			reading = HealthReading{Value: float64(pokemon.HP) * 100 / float64(pokemon.MaxHP), Maximum: 100, Unit: HealthPercentage}
		}

		view.Team[index] = PokemonView{
			Species:    pokemon.Species,
			Level:      pokemon.Level,
			Health:     reading,
			Active:     containsIndex(participant.ActiveIndices, index),
			Status:     pokemon.Status,
			Confused:   pokemon.ConfusionTurns > 0,
			Drowsy:     pokemon.YawnTurns > 0,
			Seeded:     pokemon.LeechSeeded,
			Trapped:    pokemon.PartialTrapTurns > 0,
			Rooted:     pokemon.Ingrained,
			AquaRing:   pokemon.AquaRing,
			Nightmared: pokemon.Nightmared,
			SaltCured:  pokemon.SaltCured,
			Stages:     pokemon.Stages,
		}
		view.Team[index].Volatiles = pokemonVolatiles(pokemon)

		if ownSide {
			view.Team[index].Moves = append([]*moves.Move(nil), pokemon.Moves...)
			view.Team[index].MoveOptions = allMoveOptions(pokemon)
		}
	}

	return
}

// cloneTarget copies an optional target reference for a detached event view.
func cloneTarget(target *PokemonTarget) (copyOfTarget *PokemonTarget) {
	if target != nil {
		var copied PokemonTarget = *target
		copyOfTarget = &copied
	}

	return
}
