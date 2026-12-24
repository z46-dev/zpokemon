# Engine mechanics coverage

This inventory tracks engine behavior by mechanic family. Update the status and
test references in the same change that adds or changes a mechanic. A status is
about the scope listed in that row; it is not a claim of complete parity with
Pokémon Champions or any other game format.

Status meanings:

- **Supported**: the listed behavior is implemented and has focused tests.
- **Partial**: only the noted cases are implemented or the family still has
  known gaps.
- **Not started**: no meaningful runtime implementation exists yet.

## Battle core

| Feature family | Status | Coverage / known limits |
| --- | --- | --- |
| Turns, action ordering, replacements, pivots | Partial | Action lifecycle and immediate pivots are implemented; audit edge cases and full format parity. See `engine/*test.go`, `engine/resolver/*test.go`. |
| Move priority and speed ordering | Partial | Move priority, Prankster, Gale Wings, Triage, Custap Berry, Choice Scarf, weather speed, terrain speed, paralysis, and Quick Feet are implemented; Quick Claw and remaining order modifiers need coverage. |
| Damage, stats, types, accuracy, critical hits | Partial | Core formulas, dual-type effectiveness, held type boosts, gems, resistance berries, and ability/item damage modifiers have focused coverage; audit edge cases and Champions-specific mechanics. See `engine/stats_test.go`, `engine/resolver/damage_test.go`, and `engine/resolver/combat_coverage_test.go`. |
| Player views and hidden information | Partial | Opponent HP can be percentage-only and private PP changes are hidden; continue auditing information leaks. See `engine/view_test.go`. |
| Replay persistence and rendering | Not started | Events are structured, but no stable replay format or playback renderer exists. |

## Conditions and field state

| Feature family | Status | Coverage / known limits |
| --- | --- | --- |
| Major status conditions | Partial | Burn, poison, toxic, paralysis, sleep, and freeze behavior is implemented; verify all generation/format differences. |
| Volatile conditions | Partial | Many move-applied volatiles have lifecycle handling; keep individual effects tracked as they are completed. See `engine/resolver/volatile*_test.go`. |
| Weather | Partial | Independent field state, duration and priority, move setters, starting weather abilities, primal overrides, rain/sun damage, sand/hail residuals, snow Defense, strong winds, and weather rocks are implemented. Further ability interactions and format details remain. See `engine/resolver/field_test.go`. |
| Terrain | Partial | Independent concurrent terrain state, duration and priority, move/surge setters, grounded checks, damage/healing/status effects, Psychic Terrain priority blocking, and Terrain Extender are implemented. Further ability interactions and format details remain. See `engine/resolver/field_test.go`. |
| Side conditions and rooms | Partial | A subset is implemented; inventory and audit remaining effects. |

## Move mechanics

| Feature family | Status | Coverage / known limits |
| --- | --- | --- |
| Stat stages, multi-hit, drain, recoil, healing | Partial | Implemented common mechanics; individual move exceptions still need coverage. |
| Protect, Substitute, and protection variants | Partial | Core protections and Substitute exist; move-specific bypasses and contact effects need continued auditing. |
| PP costs and Pressure | Partial | Per-slot current/max PP, Champions and traditional PP policies, Pressure per opposing target, Struggle fallback, PP Ups in traditional mode, and PP restoration/drain moves/items are covered. PP-changing move-copy effects and Pressure interactions need continued auditing. See `engine/move_pp_test.go`, `engine/resolver/pp_test.go`. |

## Abilities and items

The fixed catalog goalpost is every entry in the checked-in dex source data,
including nonstandard and past-generation records. The manifests currently cover
322 abilities and 587 items. Every item remains in scope regardless of category;
the manifest tags the 93 Mega Stones and 35 Z-Crystals separately. Catalog data
does not count as implemented battle behavior.

| Catalog | Entries | Implemented | Data only | Manifest |
| --- | ---: | ---: | ---: | --- |
| Abilities | 322 | 89 | 233 | [ability-coverage.csv](ability-coverage.csv) |
| Items | 587 | 147 | 440 | [item-coverage.csv](item-coverage.csv) |

| Feature family | Status | Coverage / known limits |
| --- | --- | --- |
| Abilities | Partial | Shared handlers cover status defenses, type absorption, damage and defensive modifiers, residual effects, field-dependent Speed, move priority, accuracy, critical hits, survival, weather, and terrain; many individual ability interactions remain. See the ability manifest and `engine/resolver/combat_coverage_test.go`. |
| Items | Partial | Shared handlers cover type boosters, gems, resistance and threshold berries, choice/damage items, accuracy and critical items, weather-duration items, survival, residuals, and PP recovery; many held item effects remain. Mega Stones and Z-Crystals are cataloged but do not yet have transformation behavior. See the item manifest and `engine/resolver/combat_coverage_test.go`. |
| Ability/item suppression and interaction ordering | Partial | Gastro Acid and Embargo suppression are handled for registered effects; broader suppression and ordering rules remain. |

The first status-effect batch uses shared hooks for major-status immunity,
confusion immunity, major-status berries, and confusion berries. Focused cases
cover each immunity family and each targeted status berry, plus Lum, Persim, and
Embargo suppression in `engine/resolver/status_ability_item_test.go`.

The current catalog baseline implements 89 of 322 abilities (27.6%) and 147 of
587 items (25.0%). These counts describe entries with runtime behavior; they do
not imply full interaction parity across every format or generation.

Weather and terrain are independent members of `engine.FieldState`, so both
can remain active at once. Their priorities and finite timers are stored
separately; primal weather uses a higher priority and ends when its source
switches out. Battle initialization applies starting weather and terrain
abilities before opening the first action window.

The manifest drift test at `internal/generators/coverage/manifest_test.go`
requires a row for every source catalog ID and rejects duplicate or stale IDs.
When a dex catalog is refreshed, add a row for each new ID in the same change.

## Team and rules

| Feature family | Status | Coverage / known limits |
| --- | --- | --- |
| Species, forms, abilities, items, and move legality | Partial | Regulation supports typed allow/deny lists; form legality and format-specific clauses need expansion. |
| Team formats and active slots | Partial | Generalized N-vs-M active slots are modeled; format-specific selection and battle clauses remain. |
| Regulation configuration | Partial | Builder and presets exist; many mechanics toggles and clauses are not yet represented. |

## PP policy notes

- **Champions**: source PP is capped at 20 and converted by the Champions PP
  rule. Specific Champions move overrides are stored with the move data (for
  example, Protect has a base PP override). PP Ups are rejected in this mode.
- **Traditional**: source PP is used with 0–3 configured PP Ups per move slot.
- PP is stored on each battle Pokémon's move slots, not on shared dex move
  records. A move option exposes current and maximum PP to its owner.
- Pressure adds one extra PP cost for each opposing Pressure holder among the
  resolved move targets. Suppressed Pressure does not apply.
- Leppa Berry and Mystery Berry restore PP after a move slot is depleted;
  Spite, Eerie Spell, Grudge, Lunar Dance, and Trump Card use PP state.

## How to maintain this inventory

When implementing a mechanic, add or update its row and link focused tests in
the same change. Split a broad family into smaller rows when partial behavior
would otherwise be hard to see. Keep unsupported cases explicit in the row;
promote it to Supported only when its documented scope has passing focused
tests and known exceptions are listed.
