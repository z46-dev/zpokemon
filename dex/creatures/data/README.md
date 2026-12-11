# Creature source data

`creatures.json` is a snapshot of Pokémon Showdown's full Pokédex JSON. It includes species, alternate formes, evolutions, ability slots, and all other fields in the source records.

Source: <https://play.pokemonshowdown.com/data/pokedex.json>

The generated Go records expose common fields directly and preserve every source field in `Creature.ShowdownData`. The JSON is only generator input and is not read at runtime. Run `go generate ./dex/creatures` after changing it to refresh the checked-in Go lookup tables.
