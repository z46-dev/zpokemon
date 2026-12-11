# Ability source data

`abilities.json` contains Pokémon Showdown's full ability metadata table. The generated Go record also keeps the complete serialized source record; battle effect implementations remain in the battle engine.

Source: <https://play.pokemonshowdown.com/data/abilities.js>

The JSON is generator input and is not embedded or read at runtime. Run `go generate ./dex/abilities` after changing it to refresh the checked-in Go lookup tables.
