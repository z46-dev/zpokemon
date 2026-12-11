# Move source data

`moves.json` is Pokémon Showdown's full move data table. The generated Go records expose common battle fields directly and preserve every source field in `Move.ShowdownData`.

Source: <https://play.pokemonshowdown.com/data/moves.json>

Run `go generate ./dex/moves` after editing the source data. The JSON is generator input and is not read at runtime.
