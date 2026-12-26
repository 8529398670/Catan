# Rules spec

Our own description of the game rules, written for the engine
(`server/engine/`). It states the rules as facts and procedures in our own
words; it is not a copy of any rulebook. The rulebooks themselves are the
publisher's and stay in `local/`, which is never pushed.

## Status

| File | Covers | Id prefix | Engine | Theory |
|---|---|---|---|---|
| [01-base.md](01-base.md) | Base game and 5-6 players | `B-` | built (B-11) | [yes](../../theory/01-base.md) |
| [02-seafarers.md](02-seafarers.md) | Seafarers and its scenarios | `S-` | nine maps (S-13) | [yes](../../theory/02-seafarers.md) |
| [03-cities-and-knights.md](03-cities-and-knights.md) | Cities & Knights | `C-` | built (C-18) | [yes](../../theory/03-cities-and-knights.md) |
| [04-traders-and-barbarians.md](04-traders-and-barbarians.md) | Traders & Barbarians variants and scenarios | `T-` | built (T-14) | [yes](../../theory/04-traders-and-barbarians.md) |
| [05-explorers-and-pirates.md](05-explorers-and-pirates.md) | Explorers & Pirates and its missions | `E-` | all five scenarios (E-25) | [yes](../../theory/05-explorers-and-pirates.md) |
| [06-combinations.md](06-combinations.md) | Official sheets for combining expansions | `X-` | Cities & Knights with the others, pairs of scenarios and all five, Traders & Barbarians, Fishermen, Caravans, Rivers and Barbarian Attack at sea (X-26) | [yes](../../theory/06-combinations.md) |
| [07-oil-springs.md](07-oil-springs.md) | Oil Springs scenario | `OS-` | not built (OS-14) | [yes](../../theory/07-oil-springs.md) |
| [08-we-stay-home.md](08-we-stay-home.md) | #WeStayHome scenario | `WH-` | not built (WH-9) | [yes](../../theory/08-we-stay-home.md) |
| [09-catanimals.md](09-catanimals.md) | Catanimals | `CA-` | not built (CA-9) | [yes](../../theory/09-catanimals.md) |
| [10-plush-robbers.md](10-plush-robbers.md) | The plush robbers | `PR-` | not built (PR-8) | [yes](../../theory/10-plush-robbers.md) |
| [11-frenemies.md](11-frenemies.md) | Frenemies scenario | `FR-` | not built (FR-9) | [yes](../../theory/11-frenemies.md) |
| [12-helpers.md](12-helpers.md) | The Helpers, both editions | `HE-` | not built (HE-10) | [yes](../../theory/12-helpers.md) |

Each file's "Engine status" section, cited above, has the details and limits.

Not specced yet. "Ready" means the rulebook is in
`local/rulebooks/07-scenario-packs/` as a PDF and Markdown:

| Expansion or pack | Source |
|---|---|
| Treasures, Dragons & Adventurers | ready |
| Legend of the Sea Robbers | ready |
| Legend of the Conquerors | ready |
| Crop Trust | ready |
| The Fishermen of Catan (original) | ready |
| Soccer Fever | ready |
| Easter Bunny | ready |
| 25th Anniversary Edition | ready |
| Atlantis: Scenarios & Variants (ten of them, including The Great River, In the Jungle, Volcanoes and The Specialists) | ready, our translation from German |
| The Great Caravan, The Chocolate Market, The Colonies (Seafarers anniversary), Big Game | ready, our translation from German |
| Historical Scenarios I and II, The Game Book, Discworld, regional sets | no official English rulebook |
| Everything else in [EXPANSIONS.md](../../EXPANSIONS.md): promos, real-place maps, fan-made | no rulebook yet |

What each one adds, and the leads for the missing rulebooks, are in
[TODO.md](../../TODO.md).

## Adding an expansion

1. Name the file with the next free number, such as `07-oil-springs.md`. One file per
   expansion or pack; a campaign's scenarios are sections of it. Numbers are
   given out when a spec is started, so they do not match the folder numbers
   in `local/rulebooks/`.
2. Give it a two-letter id prefix (such as `OS-`); the single letters are used up by
   the files above.
3. Read the game's FAQ in `local/rulebooks/08-faq/md/`, if it has one.
4. For a source marked `method: automatic`, check tables, numbers and maps
   against the page images while writing.
5. End it with an "Engine status" section, and move its row to the first table.
   Name the spec file in `scripts/rulebooks/tracking.py` and run it, which
   updates [tracking.md](../rulebooks/tracking.md).
6. Write its theory file with the same name
   ([../../theory/](../../theory/README.md)), and update it when the bots learn it.

Rule ids (`B-5.2`) can be cited in code comments and tests. Renumber freely
when restructuring a file; just update any citations with it.

Scenario names changed between editions. The 2025 Traders & Barbarians book
(used by `04-`) says **Merchant Trains** and **Fishing on Catan**; the
combination sheets (used by `06-`) still say **The Caravans** and **The
Fishermen of Catan**. They are the same scenarios.

## Keeping it in our own words

Before pushing a change here, run:

```bash
python3 -I scripts/rulebooks/check-wording.py
```

It prints every run of 8 or more words a spec file shares with a
transcription. Rewrite each one. Data (costs, counts, board layouts) is fine;
sentences, examples and flavor text are not. It needs the local rulebooks
([how to get them](../rulebooks/converting.md)).
