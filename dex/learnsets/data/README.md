# Learnset source data

`learnsets.json` is Pokémon Showdown's full species-keyed learnset table. Each move maps to its acquisition source codes, and generated records preserve event and encounter metadata in `Learnset.ShowdownData`.

Source: <https://play.pokemonshowdown.com/data/learnsets.json>

The JSON is generator input only; the package uses generated Go source at runtime. Run `go generate ./dex/learnsets` after updating the data.
