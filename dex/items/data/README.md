# Item source data

`items.json` is Pokémon Showdown's full item metadata table. Generated records preserve the complete source object in `Item.ShowdownData`.

Source: <https://play.pokemonshowdown.com/data/items.js>

The JSON is generator input only; the package uses generated Go source at runtime. Run `go generate ./dex/items` after updating the data.
