# TODO

What is still to build. Each spec file's "Engine status" section says what
exists; this is the list of what does not.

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
  places):** leads for some are under "No official English rulebook" below.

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
is built except X-22, X-24 and X-25 (X-23, Explorers & Pirates with
Seafarers, cannot be combined); 07 to 12 are not started.

### Implementation (`server/engine/`, `static/js/`)

| Spec | Built |
|---|---|
| 01 Base | All rules, 2-6 players, paired turns or special building phase, fixed beginner boards, house options |
| 02 Seafarers | All 9 scenario maps, from our own generator, 2-6 players |
| 03 Cities & Knights | All rules, 2-6 players, on land and on every sea map |
| 04 Traders & Barbarians | All 4 variants, Catan for Two, all 5 scenarios with their 5-6 boards |
| 05 Explorers & Pirates | All 5 scenarios (E-17 to E-21), with 5-6 players |
| 06 Combinations | X-1 to X-21 and C-15 (21 of 24 possible); X-22, X-24, X-25 to do |
| 07-12 Scenario packs | None |

The engine is 89 Go files (about 35,000 lines, 37 test files with 426 tests);
the web client is about 22,500 lines of JavaScript; all tests pass. Bots play the built
modes; their tuning work is under "Bots" below.

## Other expansions

- [ ] Combinations (docs/spec/06, status in X-26). Cities & Knights is done
      with the five Traders & Barbarians scenarios (X-17 to X-21), and with
      Seafarers (C-15) on every sea map. So are the ten pairs of Traders &
      Barbarians scenarios (X-1 to X-10), all five together (X-11), and at
      sea Traders & Barbarians (X-12), Fishing on Catan (X-13), Merchant
      Trains (X-14), Rivers of Catan (X-15) and Barbarian Attack (X-16). Next,
      in this order:
  - [ ] Catan for Two with Cities & Knights (X-22)
  - [ ] Explorers & Pirates with the others (X-24, X-25)

## Specced, not built

- [ ] Oil Springs (docs/spec/07): oil fields, disasters, sequestering oil for
      points; 5-6 parts included. Decide first whether 5-6 players use the
      special building phase or paired turns (OS-13).
- [ ] We Stay Home (docs/spec/08, #WeStayHome): two home hexes; moving the
      robber pays those living beside a home instead of stealing.
- [ ] Catanimals (docs/spec/09): five animals worth a point each, held by
      whoever has the most points in a resource. To 12 points, or 11 with 5-6.
- [ ] Plush robbers (docs/spec/10): handed to whoever is robbed; they allow a
      bigger hand on a 7 and keep the robber away.
- [ ] Frenemies (docs/spec/11): favor tokens for sparing others with the
      robber, giving cards away and joining road networks. To 11 points.
- [ ] The Helpers (docs/spec/12), both editions: each player always has one
      helper, with an ability to use once or twice before swapping it.

## Expansions and scenario packs not specced yet

The plan is to build every expansion in [EXPANSIONS.md](EXPANSIONS.md), plus
the scenario packs in docs/rulebooks/index.md that its lists leave out. None
of these has a spec file yet; each needs one before engine work. Grouped by
how easy the source is to get; rulebook links are in docs/rulebooks/index.md.

English rulebook downloaded by fetch-rulebooks.sh and converted to Markdown by
scripts/rulebooks/pdf-to-md.py (next: spec, checking the page images):

- [ ] Treasures, Dragons & Adventurers: scenario pack (needs Seafarers; some
      scenarios can add Cities & Knights).
- [ ] Legend of the Sea Robbers: scenario campaign (needs Seafarers).
- [ ] Legend of the Conquerors: scenario campaign (needs Cities & Knights).
- [ ] Crop Trust: rules and almanac.
- [ ] The Fishermen of Catan (original stand-alone scenario; the T&B version
      is already built as T-7).
- [ ] Soccer Fever, with its league sheet.
- [ ] Easter Bunny (print-and-play scenario).
- [ ] 25th Anniversary Edition rules and almanac (check for rule changes from
      the base game).

Official source only in German, translated into English by us
(`*-English.md` in local/rulebooks/07-scenario-packs/md/):

- [ ] Atlantis: Scenarios & Variants (2005): event cards, the Atlantis flood
      scenario, In the Jungle, Volcanoes, The Specialists, City Walls,
      Castles, The Great River, Harbor Master, The Magic 7. The event cards
      and Harbor Master are already built from Traders & Barbarians.
- [ ] The Great Caravan (2006, two pages): players vote on where three caravan
      routes grow from an oasis.
- [ ] The Chocolate Market (2010): ingredients, production sites and a market
      whose rewards move.
- [ ] The Colonies (2007, needs Seafarers): the ten-year anniversary scenario,
      revised from The Game Book. Ships that move, discovery, outposts.
- [ ] Big Game event kit (2016): one huge shared board for events. The
      numbers on boards B and C are unreadable in the PDF.

No official English rulebook (out of print, mostly German-only). Leads found
2026-12-18:

- [ ] Historical Scenarios I: Alexander & Cheops (1998). Mayfair shipped an
      English rules insert with its imports; not online. BoardGameGeek game
      306 lists fan English translations (Word files) of both scenarios.
      An Italian PDF is on goblins.net.
- [ ] Historical Scenarios II: Troy & the Great Wall (2001). Great Wall: full
      English translation by Rick Heli at
      http://spotlightongames.com/rules/greatwall.html. Troy and Great Wall:
      English PDFs by user tphon on BoardGameGeek, game 1361.
- [ ] The Game Book / The Play Book (2000): 15 scenarios plus variants.
      Some US copies came with an English insert; BoardGameGeek game 1137 is
      the place to look. One scenario, The Colonies, has official German
      rules in a revised form (above).
- [ ] Discworld set: The Guilds of Ankh-Morpork & Rincewind and the Tourist
      (2008, Österreichisches Spiele Museum, by Stefan and Heike Risthaus).
      Only German found.
- [ ] Other regional sets, nothing found yet: Catan-Austria & Vienna Meets
      Catan, Saggsen Gaden & Offensive in Chemnitz, Castle Chaffenberch &
      Renaissance in Styria, The Settlers of Hesse, The Settlers of North
      Rhine-Westphalia.

No rulebook yet. The rest of the list in [EXPANSIONS.md](EXPANSIONS.md), all to
be built: find the rules, then spec. Only the rules pages of catan.com and
catan.de have been checked so far, and only for the official ones.

Scenarios, small expansions and promos:

- [ ] [Die Siedler von Catan: Cheops](https://boardgamegeek.com/boardgameexpansion/436417)
- [ ] [De Kolonisten van Catan: De Koloniën](https://boardgamegeek.com/boardgameexpansion/21097) (2005)
- [ ] [De Kolonisten van Catan: De Woestijnruiters](https://boardgamegeek.com/boardgameexpansion/21098) (2005)
- [ ] [De Kolonisten van Catan: Het Grote Kanaal](https://boardgamegeek.com/boardgameexpansion/21099) (2005)
- [ ] [De Kolonisten van Catan: De Wereldwonderen](https://boardgamegeek.com/boardgameexpansion/21100) (2005)
- [ ] [De Kolonisten van Catan: De Diamanten](https://boardgamegeek.com/boardgameexpansion/21101) (2005)
- [ ] [Catan: Catakatoa](https://boardgamegeek.com/boardgameexpansion/104774) (2005)
- [ ] [Katani pankur](https://boardgamegeek.com/boardgameexpansion/95940) (2008)
- [ ] [Mayfair Games' Limited Edition Promo Expansion Set #17](https://boardgamegeek.com/boardgameexpansion/167573) (2014)
- [ ] [Die Siedler von Catan: Hochzeitsturm](https://boardgamegeek.com/boardgameexpansion/167841) (2014)
- [ ] [Catan: Catan Day 2015 Exclusive Expansion](https://boardgamegeek.com/boardgameexpansion/176966) (2015)
- [ ] [Catan Scenarios: Big Game Big Honor](https://boardgamegeek.com/boardgameexpansion/186395) (2015)
- [ ] [Catan: Seefahrer – 20 Jahre Jubiläums-Edition](https://boardgamegeek.com/boardgameexpansion/217947) (2017)
- [ ] [Catan: High Priests of the Inkas](https://boardgamegeek.com/boardgameexpansion/263939) (2018)
- [ ] [Catan Scenarios: Global Warming](https://boardgamegeek.com/boardgameexpansion/305516) (2020)
- [ ] [Catan: The Helpers – Leader of the Flock](https://boardgamegeek.com/boardgameexpansion/416257) (2024)
- [ ] [Catan: Ein Herz für den Räuber!](https://boardgamegeek.com/boardgameexpansion/456397) (2025)
- [ ] [Catan: Mowlin, the Benevolent Ram](https://boardgamegeek.com/boardgameexpansion/456857) (2025)

Maps and scenarios of real places:

- [ ] [Die Siedler von Luxemburg](https://boardgamegeek.com/boardgameexpansion/37969) (2008)
- [ ] [De Kolonisten van Catan: De drie Handelsteden van Noord-Nederland](https://boardgamegeek.com/boardgameexpansion/41161) (2009)
- [ ] [Catan: Indiana & Ohio](https://boardgamegeek.com/boardgameexpansion/54528) (2009)
- [ ] [Catan Geographies: Bayern Edition](https://boardgamegeek.com/boardgameexpansion/60134) (2009)
- [ ] [Catan: Delmarva](https://boardgamegeek.com/boardgameexpansion/73809) (2010)
- [ ] [Catan Geographies: Austria](https://boardgamegeek.com/boardgameexpansion/86008) (2010)
- [ ] [Catan: Penn-Jersey](https://boardgamegeek.com/boardgameexpansion/101942) (2011)
- [ ] [Die Siedler von Catan: Thüringen Edition](https://boardgamegeek.com/boardgameexpansion/111377) (2011)
- [ ] [Catan Geographies: Mallorca](https://boardgamegeek.com/boardgameexpansion/131362) (2012)
- [ ] [Catan: New York](https://boardgamegeek.com/boardgameexpansion/132481) (2012)
- [ ] [Catan: New England](https://boardgamegeek.com/boardgameexpansion/143249) (2013)
- [ ] [Catan Geographies: Corsica](https://boardgamegeek.com/boardgameexpansion/149857) (2013)
- [ ] [Die Siedler von Catan: Hispania Edition](https://boardgamegeek.com/boardgameexpansion/167836) (2014)
- [ ] [Catan Geographies: The Carolinas](https://boardgamegeek.com/boardgameexpansion/169486) (2014)
- [ ] [Catan Geographies: Georgia](https://boardgamegeek.com/boardgameexpansion/173651) (2015)
- [ ] [Catan Geographies: Rickshaw Run](https://boardgamegeek.com/boardgameexpansion/187366) (2015)
- [ ] [Catan Geographies: Kennessee](https://boardgamegeek.com/boardgameexpansion/202788) (2016)
- [ ] [Catan scenariusze: Mapy – Polska](https://boardgamegeek.com/boardgameexpansion/211081) (2016)
- [ ] [Catan Scenario: Durango](https://boardgamegeek.com/boardgameexpansion/222582) (2016)
- [ ] [Catan: Hawai'i Scenario](https://boardgamegeek.com/boardgameexpansion/238135) (2017)
- [ ] [Catan: Szenario Der Kölner Dom](https://boardgamegeek.com/boardgameexpansion/271159) (2018)
- [ ] [Catan: Rhein-Main-Neckar](https://boardgamegeek.com/boardgameexpansion/292851) (2019)
- [ ] [Catan Cenários: Portugal](https://boardgamegeek.com/boardgameexpansion/432107) (2020)
- [ ] [Catan Scenario: Malta](https://boardgamegeek.com/boardgameexpansion/374983) (2022)
- [ ] [Catan: Japan Extension](https://boardgamegeek.com/boardgameexpansion/480105) (2026)

The Catan part of sets for several games:

- [ ] [Mayfair Game Variants & Mini-Expansions Set #1](https://boardgamegeek.com/boardgameexpansion/144851) (2012)
- [ ] [20 Jahre Darmstadt Spielt](https://boardgamegeek.com/boardgameexpansion/167903) (2014)
- [ ] [Brettspiel Adventskalender 2015](https://boardgamegeek.com/boardgameexpansion/178656) (2015)

Fan-made and third-party:

- [ ] [Random Events & Treachery](https://boardgamegeek.com/boardgameexpansion/447534) (2000)
- [ ] [Combat & Politics](https://boardgamegeek.com/boardgameexpansion/447535) (2000)
- [ ] [Die Pioniere](https://boardgamegeek.com/boardgameexpansion/90100) (2001)
- [ ] [Hexen, Zauberer & Drachen](https://boardgamegeek.com/boardgameexpansion/91061) (2001)
- [ ] [The Explorers of Catan](https://boardgamegeek.com/boardgameexpansion/447532) (2001)
- [ ] [Kirche, Glaube & Reformation](https://boardgamegeek.com/boardgameexpansion/89606) (2002)
- [ ] [The Dragon & Wizards of Catan](https://boardgamegeek.com/boardgameexpansion/447533) (2002)
- [ ] [Settlers of New Catan](https://boardgamegeek.com/boardgameexpansion/10817) (2004)
- [ ] [Heroes & Capitols](https://boardgamegeek.com/boardgameexpansion/128751) (2012)
- [ ] [World Wonders](https://boardgamegeek.com/boardgameexpansion/134277) (2012)
- [ ] [The Siege](https://boardgamegeek.com/boardgameexpansion/399807) (2023)
- [ ] [Pax Romana](https://boardgamegeek.com/boardgameexpansion/446909) (2025)
- [ ] [Rise of Civilizations](https://boardgamegeek.com/boardgameexpansion/446911) (2025)
- [ ] [18CTN](https://boardgamegeek.com/boardgameexpansion/452137) (2025)

Out of scope (separate games, not played on the base board): the card games,
Rivals, Starfarers, the dice games, Junior, the Catan Histories games and the
other spin-offs in docs/rulebooks/index.md.

## Bots (docs/strategy/)

- [ ] Settle resource weights: `flat_weights` (all resources equal) keeps
      coming out a few points ahead at 4 seats; play it 8,000+ games each way
      on several seed sets, and try wool at 8 or 9 instead of 7.
- [ ] Score the two setup settlements as a pair, as JSettlers does, and guess
      which corners rivals will take before the second pick.
- [ ] Scored move choice: replace the fixed goal order with a value function
      like Catanatron's, then a shallow search over it.
- [ ] Estimate rivals' hidden victory point cards.
- [ ] Hold back a build to win in one turn.
- [ ] Sea maps: the bots sail, pick up gold and play every sea map's own goals
      to a finish (`bot_routes.go` and each map's file), but none of those
      weights has been tuned. `scripts/arena.sh` takes a sea map to test on.
- [ ] Cities & Knights weights: test `ore_grain` there on more games; the
      harbor weights are settled (docs/strategy/03-cities-and-knights.md).
