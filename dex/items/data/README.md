# Item source data

`items.json` is Pokémon Showdown's full item metadata table. Generators emit typed fields used by the library; the source JSON remains the reference for fields not yet modeled.

Source: <https://play.pokemonshowdown.com/data/items.js>

The JSON is generator input only; the package uses generated Go source at runtime. Run `go generate ./dex/items` after updating the data.
