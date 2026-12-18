# TODO

What is still to build. Each spec file's "Engine status" section says what
exists; this is the list of what does not.

## Traders & Barbarians (spec/04)

Done: Friendly Robber (T-4.1), Harbor lord (T-4.2), event cards and the
earthquake (T-4.3, T-4.3.1), gold (T-6), and Fishing on Catan (T-7), Rivers
of Catan (T-8), Merchant Trains (T-9), Barbarian Attack (T-10) and the
Traders & Barbarians scenario (T-11) for 3-4 players.

- [ ] Catan for Two (T-4.4): neutral players, trade tokens, two production
      phases a turn, and its adaptations in each scenario.
- [ ] 5-6 players for each scenario (T-12), Fishing (T-12.3), Rivers (T-12.4), Merchant Trains (T-12.5) and Barbarian Attack (T-12.6) included: its
      board has a third strip, and the flow of each strip has to be read
      from the 5-6 rulebook's picture.
- [ ] Event-card overrides for the scenarios (T-4.3 table) once they exist.

## Other expansions

- [ ] Explorers & Pirates (spec/05): scenario 1, Land Ho! (`land_ho`, Landfall), scenario 2, Pirate Lairs (`pirate_lairs`, Pirate Coves), and scenario 3, Fish for Catan (`fish_for_catan`, Shoal Runs), are built; spice, scenarios 4 and 5 and 5-6 players are not.
- [ ] Combinations (spec/06): the overlay layer, after its component
      expansions. Includes Cities & Knights with Seafarers (C-15), refused
      today.

## Expansions and scenario packs not specced yet

Played on the base game board. Taken from Wikipedia's "List of Catan
products" (checked 2026-12-18) and the scenario packs in
official-docs/RULES_INDEX.md. None has a spec file, a local PDF or a
Markdown transcription yet; each needs those before engine work. Grouped by
how easy the source is to get.

English rulebook linked on catan.com (add to fetch-rulebooks.sh, transcribe,
then spec):

- [ ] Oil Springs: oil fields, disasters, sequestering oil for points; 5-6
      parts included.
- [ ] Frenemies of Catan: favor tokens for helping other players.
- [ ] The Helpers (2nd edition) and Helpers of Catan (1st edition): helper
      cards with one-off abilities.
- [ ] Treasures, Dragons & Adventurers: scenario pack.
- [ ] Legend of the Sea Robbers: scenario campaign (needs Seafarers).
- [ ] Legend of the Conquerors: scenario campaign.
- [ ] Crop Trust: rules and almanac.
- [ ] The Fishermen of Catan (original stand-alone scenario; the T&B version
      is already built as T-7).
- [ ] Soccer Fever, with its league sheet.
- [ ] Easter Bunny (print-and-play scenario).
- [ ] 25th Anniversary Edition rules and almanac (check for rule changes from
      the base game).
- [ ] Seafarers + Cities & Knights (3D edition rules and appendix, on catan.com,
      added to RULES_INDEX.md 2026-12-18): an official source for
      lifting the C-15 refusal.

All 16 of these PDFs were checked on 2026-12-18: every link answers, about
150 MB in all (Legend of the Conquerors alone is 51 MB).

Official source only in German:

- [ ] Atlantis: Scenarios & Variants (2005): event cards, the Atlantis flood
      scenario, The Specialists, Blockade, pirate variants. catan.com has the
      German rules (rzregel_atlantis_hg.pdf, 0.3 MB). English: a complete fan
      translation by Whaleyland, "Catan Atlantis Rules (En).pdf" (344 KB) on
      BoardGameGeek (filepage 35895 area, game 21046), also uploaded to Scribd
      as document 826469639. BGG is behind a bot check, so it has to be
      fetched by hand.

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
      the place to look.
- [ ] Discworld set: The Guilds of Ankh-Morpork & Rincewind and the Tourist
      (2008, Österreichisches Spiele Museum, by Stefan and Heike Risthaus).
      Only German found.
- [ ] Other regional sets, nothing found yet: Catan-Austria & Vienna Meets
      Catan, Saggsen Gaden & Offensive in Chemnitz, Castle Chaffenberch &
      Renaissance in Styria, The Settlers of Hesse, The Settlers of North
      Rhine-Westphalia.

Out of scope (separate games, not played on the base board): the card games,
Rivals, Starfarers, the dice games, Junior, the Catan Histories games and the
other spin-offs in RULES_INDEX.md.

## Bots (docs/STRATEGY.md)

- [ ] Make trade offers to players; bots only trade with the bank now.
- [ ] Score the two setup settlements as a pair, and guess which corners
      rivals will take before the second pick.
- [ ] Estimate rivals' hidden victory point cards.
- [ ] Hold back a build to win in one turn.
