# TODO

What is still to build. Each spec file's "Engine status" section says what
exists; this is the list of what does not.

## Traders & Barbarians (docs/spec/04)

Done: Friendly Robber (T-4.1), Harbor lord (T-4.2), event cards and the
earthquake (T-4.3, T-4.3.1), gold (T-6), and Fishing on Catan (T-7), Rivers
of Catan (T-8), Merchant Trains (T-9), Barbarian Attack (T-10) and the
Traders & Barbarians scenario (T-11), each for 3-6 players (T-12).

- [ ] Catan for Two (T-4.4): neutral players, trade tokens, two production
      phases a turn, and its adaptations in each scenario.
- [ ] Event-card overrides for the scenarios (T-4.3 table) once they exist.

## Other expansions

- [ ] Combinations (docs/spec/06): the overlay layer, after its component
      expansions. Includes Cities & Knights with Seafarers (C-15), refused
      today.

## Expansions and scenario packs not specced yet

Played on the base game board. Taken from Wikipedia's "List of Catan
products" (checked 2026-12-18) and the scenario packs in
docs/rulebooks/index.md. None has a spec file yet; each
needs one before engine work. Grouped by how easy
the source is to get; links are in docs/rulebooks/index.md.

English rulebook downloaded by fetch-rulebooks.sh and converted to Markdown by
scripts/rulebooks/pdf-to-md.py (next: spec, checking the page images):

- [ ] Oil Springs: oil fields, disasters, sequestering oil for points; 5-6
      parts included.
- [ ] Frenemies of Catan: favor tokens for helping other players.
- [ ] The Helpers (2nd edition) and Helpers of Catan (1st edition): helper
      cards with one-off abilities.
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
- [ ] Seafarers + Cities & Knights (3D edition rules, section "Cities & Knights
      + Seafarers Variants", and appendix): a second official source for
      lifting the C-15 refusal.

Official source only in German:

- [ ] Atlantis: Scenarios & Variants (2005): event cards, the Atlantis flood
      scenario, The Specialists, Blockade, pirate variants. The
      German rules are downloaded. English: a fan translation by Whaleyland
      on BoardGameGeek and Scribd; both have to be fetched by hand.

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
