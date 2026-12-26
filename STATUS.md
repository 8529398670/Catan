# Status

Where the project stands. The steps left are in [TODO.md](TODO.md).

## Snapshot, 2026-12-20

Where the project stands, counted from [EXPANSIONS.md](EXPANSIONS.md),
[docs/rulebooks/tracking.md](docs/rulebooks/tracking.md) (regenerated, no
change), the spec files and `server/engine/`.

### Official expansions

"Official" is everything by Catan's publishers and partners on
BoardGameGeek's list (105 entries less 14 fan-made and 3 multi-game sets = 88),
less the 4 playmats, which have no rules: **84 entries**. The base game, the
combination sheets and three rulebooks missing from the list are counted
separately below.

| Kind | Entries | Rulebook here | In English | Spec | Playable |
|---|---|---|---|---|---|
| Big expansion | 4 | 4 | 4 | 4 | 4 |
| 5-6 players | 5 | 5 | 5 | 5 | 5 |
| Scenario or promo | 44 | 22 | 22 | 8 | 3 |
| Real place | 30 | 0 | 0 | 0 | 0 |
| Accessory (plush robbers) | 1 | 1 | 1 | 1 | 0 |
| **Official total** | **84** | **32 (38%)** | **32 (38%)** | **18 (21%)** | **12 (14%)** |
| Not on the lists | 5 | 5 | 5 | 2 | 1 full, 1 partly |
| Fan-made and multi-game sets | 17 | 0 | 0 | 0 | 0 |

By count the official list is 14% playable, but the count weighs a two-page
promo the same as Seafarers. By rules content nearly all of the large
material is done: the base game, all four big expansions and all five 5-6
extensions are playable, and 21 of the 24 possible combinations.

- **Playable (12):** Seafarers, Cities & Knights, Traders & Barbarians,
  Explorers & Pirates, their five 5-6 extensions, and Event Cards, Der
  Hafenmeister and The Fishermen of Catan as they appear in Traders &
  Barbarians.
- **Specced, not built (7 entries, 6 spec files):** Oil Springs (07), We Stay
  Home (08), Catanimals (09), Plush robbers (10), Frenemies (11), Helpers of
  Catan and The Helpers (12).
- **Rulebook and English text here, no spec yet (14):** Atlantis and its four
  separately listed parts (The Jungle, The Volcano, The Great River, The
  Specialists), The Great Caravan, The Chocolate Market, Treasures, Dragons &
  Adventurers, Legend of the Sea Robbers, Legend of the Conquerors, Crop
  Trust, Easter Bunny, Soccer Fever, and the original Fishermen of Catan.
- **No official rulebook found (22 scenarios and promos, all 30 real
  places):** leads for some are in [TODO.md](TODO.md).

### Local copies of the rulebooks (`local/rulebooks/`, never pushed)

| Folder | PDFs | Markdown | Proofread |
|---|---|---|---|
| 01 base | 2 | 2 | hand-checked |
| 02 Seafarers | 2 | 2 | hand-checked |
| 03 Cities & Knights | 2 | 2 | hand-checked |
| 04 Traders & Barbarians | 2 | 2 | hand-checked |
| 05 Explorers & Pirates | 3 | 3 | hand-checked |
| 06 combination sheets | 27 | 27 | partly |
| 07 scenario packs | 20 | 28 (incl. 12 of our translations from German) | automatic only |
| 08 FAQs | 0 | 9 | |
| **Total** | **58** | **75** | |

Of the 37 rulebooks tracked, 25 are official English and 12 are our own
translations from German; 13 are hand-checked and 24 are automatic
conversions still to compare with the page images.

### Specs (`docs/spec/`)

12 spec files: 01 base, 02-05 the big expansions (each with its 5-6 rules),
06 combinations, 07-12 the scenario packs above. 01 to 05 are fully built; 06
is built (X-23, Explorers & Pirates with Seafarers, cannot be combined, and the
two parts of X-25 its sheet advises against are left out); 07 to 12 are not started.

### Implementation (`server/engine/`, `static/js/`)

| Spec | Built |
|---|---|
| 01 Base | All rules, 2-6 players, paired turns or special building phase, fixed beginner boards, house options |
| 02 Seafarers | All 9 scenario maps, from our own generator, 2-6 players |
| 03 Cities & Knights | All rules, 2-6 players, on land and on every sea map |
| 04 Traders & Barbarians | All 4 variants, Catan for Two, all 5 scenarios with their 5-6 boards |
| 05 Explorers & Pirates | All 5 scenarios (E-17 to E-21), with 5-6 players |
| 06 Combinations | X-1 to X-22, X-24, X-25 and C-15 (all 24 possible; X-23 cannot be combined) |
| 07-12 Scenario packs | None |

The engine is 97 Go files (about 37,700 lines, 42 test files with 465 tests);
the web client is about 22,800 lines of JavaScript; all tests pass. Bots play the built
modes; their tuning work is in [TODO.md](TODO.md).

