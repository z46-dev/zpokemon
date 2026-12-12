package engine

import "github.com/z46-dev/zpokemon/dex/moves"

// pokemonVolatiles returns only active statuses that the player is allowed to observe.
func pokemonVolatiles(pokemon Pokemon) (statuses []moves.VolatileStatus) {
	if pokemon.Charged {
		statuses = append(statuses, moves.VolatileCharge)
	}

	if pokemon.Volatile.BideTurns > 0 {
		statuses = append(statuses, moves.VolatileBide)
	}

	if pokemon.ConfusionTurns > 0 {
		statuses = append(statuses, moves.VolatileConfusion)
	}

	if pokemon.YawnTurns > 0 {
		statuses = append(statuses, moves.VolatileYawn)
	}

	if pokemon.LeechSeeded {
		statuses = append(statuses, moves.VolatileLeechseed)
	}

	if pokemon.PartialTrapTurns > 0 {
		statuses = append(statuses, moves.VolatilePartiallytrapped)
	}

	if pokemon.Ingrained {
		statuses = append(statuses, moves.VolatileIngrain)
	}

	if pokemon.AquaRing {
		statuses = append(statuses, moves.VolatileAquaring)
	}

	if pokemon.Nightmared {
		statuses = append(statuses, moves.VolatileNightmare)
	}

	if pokemon.SaltCured {
		statuses = append(statuses, moves.VolatileSaltcure)
	}

	if pokemon.Volatile.Attracted {
		statuses = append(statuses, moves.VolatileAttract)
	}

	if pokemon.Volatile.Cursed {
		statuses = append(statuses, moves.VolatileCurse)
	}

	if pokemon.Volatile.DefenseCurled {
		statuses = append(statuses, moves.VolatileDefensecurl)
	}

	if pokemon.Volatile.DestinyBond {
		statuses = append(statuses, moves.VolatileDestinybond)
	}

	if pokemon.Volatile.DragonCheer {
		statuses = append(statuses, moves.VolatileDragoncheer)
	}

	if pokemon.Volatile.Electrified {
		statuses = append(statuses, moves.VolatileElectrify)
	}

	if pokemon.Volatile.EmbargoTurns > 0 {
		statuses = append(statuses, moves.VolatileEmbargo)
	}

	if pokemon.Volatile.FocusEnergy {
		statuses = append(statuses, moves.VolatileFocusenergy)
	}

	if pokemon.Volatile.FollowMe {
		statuses = append(statuses, moves.VolatileFollowme)
	}

	if pokemon.Volatile.Foresight {
		statuses = append(statuses, moves.VolatileForesight)
	}

	if pokemon.Volatile.GastroAcid {
		statuses = append(statuses, moves.VolatileGastroacid)
	}

	if pokemon.Volatile.GlaiveRush {
		statuses = append(statuses, moves.VolatileGlaiverush)
	}

	if pokemon.Volatile.Grudge {
		statuses = append(statuses, moves.VolatileGrudge)
	}

	if pokemon.Volatile.HealBlockTurns > 0 {
		statuses = append(statuses, moves.VolatileHealblock)
	}

	if pokemon.Volatile.HelpingHand {
		statuses = append(statuses, moves.VolatileHelpinghand)
	}

	if pokemon.Volatile.Imprison {
		statuses = append(statuses, moves.VolatileImprison)
	}

	if pokemon.Volatile.LaserFocus {
		statuses = append(statuses, moves.VolatileLaserfocus)
	}

	if pokemon.Volatile.LockedMove != nil {
		statuses = append(statuses, moves.VolatileLockedmove)
	}

	if pokemon.Volatile.MagicCoat {
		statuses = append(statuses, moves.VolatileMagiccoat)
	}

	if pokemon.MagnetRiseTurns > 0 {
		statuses = append(statuses, moves.VolatileMagnetrise)
	}

	if pokemon.Volatile.MiracleEye {
		statuses = append(statuses, moves.VolatileMiracleeye)
	}

	if pokemon.Volatile.MustRecharge {
		statuses = append(statuses, moves.VolatileMustrecharge)
	}

	if pokemon.Volatile.NoRetreat {
		statuses = append(statuses, moves.VolatileNoretreat)
	}

	if pokemon.Volatile.OctolockSource != (PokemonTarget{}) {
		statuses = append(statuses, moves.VolatileOctolock)
	}

	if pokemon.Flinched {
		statuses = append(statuses, moves.VolatileFlinch)
	}

	if pokemon.Volatile.PowerShift {
		statuses = append(statuses, moves.VolatilePowershift)
	}

	if pokemon.Volatile.PowerTrick {
		statuses = append(statuses, moves.VolatilePowertrick)
	}

	if pokemon.Volatile.Powdered {
		statuses = append(statuses, moves.VolatilePowder)
	}

	if pokemon.Protecting && pokemon.Protection != "" {
		statuses = append(statuses, pokemon.Protection)
	}

	if pokemon.Volatile.Rage {
		statuses = append(statuses, moves.VolatileRage)
	}

	if pokemon.Volatile.RagePowder {
		statuses = append(statuses, moves.VolatileRagepowder)
	}

	if pokemon.Volatile.Roosting {
		statuses = append(statuses, moves.VolatileRoost)
	}

	if pokemon.Volatile.Snatching {
		statuses = append(statuses, moves.VolatileSnatch)

	}

	if pokemon.Volatile.Spotlight {
		statuses = append(statuses, moves.VolatileSpotlight)
	}

	if pokemon.Volatile.Stockpile > 0 {
		statuses = append(statuses, moves.VolatileStockpile)
	}

	if pokemon.SubstituteHP > 0 {
		statuses = append(statuses, moves.VolatileSubstitute)
	}

	if pokemon.Grounded {
		statuses = append(statuses, moves.VolatileSmackdown)
	}

	if pokemon.Tarred {
		statuses = append(statuses, moves.VolatileTarshot)
	}

	if pokemon.Volatile.SyrupBombTurns > 0 {
		statuses = append(statuses, moves.VolatileSyrupbomb)

	}

	if pokemon.Volatile.Tormented {
		statuses = append(statuses, moves.VolatileTorment)
	}

	if pokemon.Volatile.TauntTurns > 0 {
		statuses = append(statuses, moves.VolatileTaunt)
	}

	if pokemon.Volatile.DisableTurns > 0 {
		statuses = append(statuses, moves.VolatileDisable)
	}

	if pokemon.Volatile.EncoreTurns > 0 {
		statuses = append(statuses, moves.VolatileEncore)
	}

	if pokemon.TelekinesisTurns > 0 {
		statuses = append(statuses, moves.VolatileTelekinesis)
	}

	if pokemon.Volatile.UproarTurns > 0 {
		statuses = append(statuses, moves.VolatileUproar)
	}

	return
}
