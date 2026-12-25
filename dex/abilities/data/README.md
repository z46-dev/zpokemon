# Ability source data

`abilities.json` contains Pokémon Showdown's full ability metadata table. Generated Go records include only fields used by the library; unmodeled source fields stay here instead of being copied into the published catalog.

Source: <https://play.pokemonshowdown.com/data/abilities.js>

The JSON is generator input and is not embedded or read at runtime. Run `go generate ./dex/abilities` after changing it to refresh the checked-in Go lookup tables.
