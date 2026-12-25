# Species source data

`species.json` is a snapshot of Pokémon Showdown's full Pokédex JSON. It includes species, alternate formes, evolutions, ability slots, and all other fields in the source records.

Source: <https://play.pokemonshowdown.com/data/pokedex.json>

The generated Go records expose typed fields used by the library. Other source fields remain in this JSON generator input and are not duplicated in the published Go catalog. Run `go generate ./dex/species` after changing it to refresh the checked-in Go lookup tables.
