# Learnset source data

`learnsets.json` is Pokémon Showdown's full species-keyed learnset table. Generated records keep typed species and move pointers plus acquisition source codes. Event and encounter metadata remain in this source file and are not duplicated into the published Go catalog.

Source: <https://play.pokemonshowdown.com/data/learnsets.json>

The JSON is generator input only; the package uses generated Go source at runtime. Run `go generate ./dex/learnsets` after updating the data.
