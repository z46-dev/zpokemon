# Move source data

`moves.json` is Pokémon Showdown's full move data table. Generated Go records expose typed battle fields used by the engine. Unmodeled source fields remain in this generator input and are not duplicated in the published catalog.

Source: <https://play.pokemonshowdown.com/data/moves.json>

Run `go generate ./dex/moves` after editing the source data. The JSON is generator input and is not read at runtime.
