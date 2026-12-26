# Combinations strategy

Each scenario is played on its own in
[04-traders-and-barbarians.md](04-traders-and-barbarians.md); Cities & Knights
is in [03-cities-and-knights.md](03-cities-and-knights.md) and the base game in
[01-base.md](01-base.md). This file covers only what a combination changes.
The rules are in [../docs/spec/06-combinations.md](../docs/spec/06-combinations.md)
(ids X-1 to X-25; X-26 is what the engine plays), and how to read arena tables
is in [bot-testing.md](bot-testing.md). Claims marked **[derived]** are our own
reasoning from the rules; no arena result for any combination exists yet.

## The numbers that drive strategy

Win targets the engine plays (X-26), against the single scenario's own:

| Group | Target |
|---|---|
| Pairs X-1 to X-10 | the higher of the two scenarios' targets, or the sheet's: X-1 14, X-3 15, X-4 12, X-7 13, X-10 13, X-2/5/8/9 12, X-6 10 |
| All five, X-11 | 15 (Harbors of Catan included, no extra point) |
| With Cities & Knights | X-17 15, X-18 13, X-19 15, X-20 13, X-21 13, X-22 13 |
| With Seafarers | the map's, plus 3 (X-12), 2 (X-14), 2 on `corsairs` and `works` (X-16); X-13 and X-15 unchanged |
| With Explorers & Pirates | X-24: the scenario's plus 5; X-25.1: unchanged |

**Scarce points.** Every scenario's extra points are limited, and a pair
shares the board between them **[derived]**:

- Trains: about 10 corners table-wide can both touch two wagons and hold a
  building (04); a pair that takes away Longest Road (X-3, X-17) makes wagons
  worth only that.
- Wagons: 36 commodity tokens, at most about 36 deliveries a game, one point
  each; the higher targets of X-3, X-12 and X-17 favor the seat that runs one.
- Barbarians: one attack per building of any player (T-10.3), each up to 3
  barbarians. For hexes with *n* dots the chance a given attack lands there is
  0.470 (6, 8), 0.394 (5, 9), 0.309 (4, 10), 0.215 (3, 11), 0.112 (2, 12), the
  ten summing to 3 (computed in 04).
- Cities & Knights adds its own landing: the event die shows a ship on 3 of 6
  faces, so a barbarian lands on half of all rolls in X-18, plus one for every
  improvement bought (X-18 rules 3 and 6).

**Shared resources.** Where two scenarios spend the same cards they trade off
**[derived]**: wagon votes are wool and grain (X-2: knights need grain for a
long march and a card needs wool, grain, ore), brick and wood in Cities &
Knights (X-19: the cards roads and settlements need), wool alone in X-11. A
fish costs nothing, so Fishing is the one scenario that adds a second
currency to every pair (X-4, X-6, X-7, X-13, X-20, X-25.1).

## Group A: pairs and all five (X-1 to X-11)

Barbarians come from different places in these pairs. Where one scenario
removes the robber, a 7 steals from anyone (T-10.2, X-1 rule 6).

| Sheet | What changes | Prioritise |
|---|---|---|
| X-1 Barbarian + T&B (14) | Barbarians stand on paths, the wagon pushes them onto any hex, Capture and Treason treat them alike; 2 and 12 never reroll | Corners with an inner hex or the T&B castle; a wagon to push a barbarian onto a rival's full hex; knights for prisoners. Longest Road and Largest Army are out |
| X-2 Trains + Barbarian (12) | Only two usable wagon starts; wagon cards are the knights' cards; barbarians never block wagons | Bid only spare wool or grain; wagon points on the far side of the board offsets the castle's access |
| X-3 Trains + T&B (15) | No Longest Road to boost, so wagons add only the two-wagon corner point | Delivery points first, then corners; a bid is for a point or nothing |
| X-4 Fishing + Barbarian (12) | 2 fish move a knight up to 5 edges; no road beside a barbarian-held coast even with fish; a conquered building catches no fish | Fish for knight marches (a grain saved) and for cards; do not rely on grounds beside coastal hexes that are filling |
| X-5 Fishing + Trains (12) | The lake beside the watering hole; a hex with both 2 and 12 | Central corners: wagon starts and lake fish together |
| X-6 Fishing + Rivers (10) | 6 fish buy a bridge (3 gold) | Fish for bridges when gold decides the wealth tiles; 6 fish for 3 gold is poor against a card for 7 |
| X-7 Fishing + T&B (13) | 2 fish replace the grain of the wagon boost; no robber | Keep 2-fish tokens for the boost; fish and grain share one boost a turn |
| X-8 Rivers + Barbarian (12) | No Poor tile; the swamp is safe | Gold from bridges for Wealthiest; the safe swamp coast |
| X-9 Rivers + Trains (12) | Wagons may sit on bridge sites | Bridges also open wagon edges; lay wagons on your bridges |
| X-10 Rivers + T&B (13) | Start gold 3, bridge 2 gold, wagon crossing 3 points without a bridge and 1 with, foreign bridge toll 2 gold, no Poor tile | Bridges on the plaza route: a bridge saves 2 points per crossing and its toll is income; the Wealthiest tile still counts |
| X-11 all five (15) | Robber returns and adds 2 to a wagon side; wool only for votes; one grain speeds every knight; no river gold at setup, bridges 3; both wealth tiles count | Plan each turn end in order: vote, knights, wagon (X-11 rule 11); keep gold above the lowest; do not leave a knight on the castle before moving the wagon |

Rule details: X-1 rules 1 to 7; X-4 rules 1 to 4; X-6, X-7; X-10 tables; X-11
rules 1 to 12.

## Group B: with Seafarers (X-12 to X-16)

The scenario rules are unchanged; ships join them. The engine plays them on
named sea maps (X-26): `islets`, `divide`, `open` (X-12); every map but
`corsairs` (X-13); five maps (X-14, X-15); six (X-16).

| Sheet | What changes | Prioritise |
|---|---|---|
| X-12 T&B + sea (+3) | A side at sea costs a wagon 2 points, 1 along a ship (1 more gold if it is a rival's); no robber or pirate | Ships between plazas: a ship on the wagon's line is a road for it. One landmass with the three plazas in reach |
| X-13 Fishing + sea | 5 fish buy a ship; 2 fish remove the pirate | Fish for ships to a new island; the pirate off your ships |
| X-14 Trains + sea (+2) | A camel may lie beside a ship; a ship with a camel counts 2 for the route | Compact buildings against Seafarers' spread; place wagons on ships you own |
| X-15 Rivers + sea | A ship built at the river pays 1 gold, moving one away costs 1; no ship at a river mouth | River sides for gold as in Rivers; do not shift river ships idly |
| X-16 Barbarian + sea | Ships may go on conquered edges; a ship route can grow only while an unconquered building of yours touches it; landings are on the home island | Keep an unconquered home settlement: it keeps your ship network alive; defend the home coast |

The sea files (`commerce_sea.go`, `fishing_sea.go`, `trains_sea.go`,
`rivers_sea.go`, `siege_sea.go`) only build boards and scenario hooks; bot
choices go through the single-scenario code and the map's own hooks (the
three-line summary of the sea bots is in 03).

## Group C: with Cities & Knights (X-17 to X-22)

All are playable; all keep the invading fleet except X-18, where barbarians
are the scenario's.

| Sheet | What changes | Prioritise |
|---|---|---|
| X-17 T&B + C&K (15) | Two kinds of barbarians: the fleet and the 3 wagon blockers; knights chase a wagon barbarian; Alchemy cannot set the drive-off roll; no bandit | Improvements and knights as in 03; keep a knight awake near your wagon's road to drive off barbarians; gold buys resources only |
| X-18 Barbarian + C&K (13) | A barbarian lands per ship face (1/2 a roll) and per improvement; walls do not help; a metropolis cannot be conquered; knights march 3 sides (5 awake) and fight per hex; prisoners 3 for 1 point | A metropolis is a safe 2 points: get one early. Wake enough knights for the worst coastal hex beside your buildings. Corners that touch an inner hex or castle |
| X-19 Trains + C&K (15) | Votes are brick and wood | Bid only brick or wood you do not need next; the wagon vote comes after discarding progress cards |
| X-20 Fishing + C&K (13) | 3 fish steal a card or commodity; 4 fish a resource (no commodity); 7 fish any progress card | The 7-fish progress card (3 cards of any deck) is the best fish buy; the 3-fish steal can take a commodity |
| X-21 Rivers + C&K (13) | Gold buys resources only; 5 gold saves a city from the fleet; commodities sell for gold; Diplomacy costs 1 gold at the river | Hold 5 gold in the fleet's last rounds; do not sell below the lowest total |
| X-22 Two players + C&K (13, fan) | Neutral knights follow yours; tokens from removing knights; two rolls a turn with the second different; Alchemy before the first | Block the rival's knight sites with the free neutral knights; take tokens by removing weak knights; keep strength for the fleet |

The two Alchemy rules (X-17 rule 5, X-22) and the Diplomacy rules (X-17
rule 8, X-21 rule 6) are listed in the spec.

## Group D: with Explorers & Pirates (X-23 to X-25)

Seafarers cannot be combined (X-23, rejected by `clashes`). The engine has two
of the X-25 items.

| Sheet | What changes | Prioritise |
|---|---|---|
| X-24 E&P + C&K (scenario +5) | A coastal settlement becomes a city or a harbor settlement, not both; crews do not defend; knights stay on their island; the barbarian strength counts cities | Cities on the start island as the defense; harbor settlements for E&P income; see 03 for the fleet |
| X-25.1 E&P + Fishing | 2 fish let ships pass the pirate; 5 fish a road; 7 fish extra ship moves; a catch does not stop the consolation gold | Grounds beside the start island; fish for ship moves, not roads |
| X-25 b Event cards + E&P | Cards give only their numbers, a 7 stays a 7 | See the event notes in 04 |
| X-25 a, c, e, f, g | Not built (rejected or advised against) | n/a |

## What our bots do

No combination has its own profile or switch. The code composes the single
scenarios, so the combination is a few shared functions:

- **Goals** (`botGoals`, `bot.go`): `botPlans` (`bot_plan.go`) weighs the base
  builds with Cities & Knights' improvements and Explorers & Pirates' builds;
  the map's own goals (`mode.goals`) go before them, and the knights the
  defense needs before those (`citiesGoals`). The scenario goals are
  `botBridge` (X-6, X-9, X-10, X-15) and `botUpgradeGoal` (X-1, X-3, X-7,
  X-10, X-11, X-12, X-17).
- **Choices** (`botChoice`, `steps.go`) try, in this order, Explorers, Catan for
  Two, Trains, Barbarian Attack, all five, pairs, T&B, event cards, then Cities
  & Knights.
- **X-1 to X-10.** `botPairChoice` (`pairs.go`) is the whole pair-specific
  bot code: a path for a barbarian by `raiderWorth`, and a hex for a pushed
  one or Treason by 3 times the rivals' stake minus 6 times its own, plus the
  barbarians already there (`rivalStake`, `siegeStake`).
- **X-11.** `botMain` runs the knights before the wagon (`botMarch`, then
  `botWagon`) when `state.ultimate()`. `botUltimateChoice` (`ultimate.go`)
  answers a bandit drive-off by taking any hex not beside its wagon;
  `botDrivesBandit` is when the bandit stands on its own producing hex.
- **X-12 to X-16.** No bot code in the `*_sea.go` files. Ships come from
  `botRoute`, `seaValue` and `seaStart` in `bot_routes.go`; the wagon's
  ferry cost is in `wagonCosts` through `sideCost`; fish buy a ship in
  `botFish` (`FishShip`, only at 7 tokens) and a march (`FishMarch`, X-4).
- **X-17 to X-21.** `botCities` plays `ActChaseRaider` (a knight moving a
  wagon barbarian off its road or wagon's way, `raiderWorth` < 0);
  `botProgress` plays Taxation as a Knight where `commerce()` holds;
  `knightAim` in a Barbarian Attack game is `max(3, worstCamp + 1)` and
  `botAlarm` fires at 2 barbarians on a hex of its own; the 5 gold of X-21
  is paid by `botCitiesChoice` unless the wealth tiles cost more than 1
  point; wagon bids use `ballot()` (brick, wood); 7 fish take the card with the
  best `progressWorth`.
- **X-22.** `botDuelChoice` and `neutralWorth` choose neutral knights with
  `lanceValue` and promotions by the rival's reach.
- **X-24, X-25.1.** `bot_explorers.go` plays the Explorers & Pirates builds
  (`botExplorersGoals`, `botFleet`, `botAgain`); `botProgress` has the C&K
  cards; fish with the pirate fish rules are in `botFish`.

## Ideas to test in the bots

Ordered by expected gain **[derived]**. Each is a profile field and a variant
for `scripts/arena.sh` with the combination's options.

1. **Conquest exposure in every barbarian pair** (X-1, X-2, X-4, X-8, X-11,
   X-16, X-18). Subtract from `spotValue` the points a corner loses if every
   land hex it touches is conquered; zero for corners touching an inner hex,
   desert or castle. In X-18, value the metropolis as a safe 2 points in
   `botImprove`.
2. **Wagon plans in every T&B pair** (X-1, X-3, X-7, X-10, X-11, X-12,
   X-17). Score the second setup city by its distance to a plaza, give roads
   on the plaza line a value in `botRoute`, and in X-10 score bridges on that
   line. In X-12 value a ship on the wagon's line.
3. **Bids from spare cards.** `botTrainsChoice` takes votes from the cards of
   `ballot()` without asking whether the seat needs them; in X-19 they are
   brick and wood. Bid only what `botNeed` rates lowest, and not when the
   active player has no rival bid to answer (the active player picks free if
   nobody bids, T-9.3).
4. **Wealth rules in X-8, X-10, X-11, X-21.** Keep a gold reserve and count
   `wealthPoints` before `botBuyToward`; X-11 keeps both tiles.
5. **Drive-off choice** in `botWagon` for X-1, X-10, X-11, X-17: try a
   barbarian only where it blocks the wagon or sits on its own road.
6. **Fish across pairs.** Value fish by what the pair lets them buy: in X-4
   a knight march is worth a grain, in X-20 a progress card.
7. **Army term.** Stop `cardWorth` crediting a Largest Army in X-1, X-2, X-4
   and X-8 (no Largest Army where Barbarian Attack's deck is in play); credit
   it in T&B pairs where it exists.
8. **E&P with C&K.** Test cities against harbor settlements for the +5
   target; no rule of ours distinguishes them.

## Results, 2026-12-26

The planner of [01-base.md](01-base.md) (`default`) against the fixed build
order the bots played before (`classic`), 4 seats, usual points, 200 games
each way, seed 300000. An even match is 25%; at 200 games an edge under about
8 can be luck.

| Combination | Edge | New bots alone | Old bots alone | Turns a game | Verdict on the new bots |
|---|---|---|---|---|---|
| rivers + trains | +13.5 | 33.5% | 20.0% | 72 | likely better |

The other combinations have not been measured.
Results for Cities & Knights at sea and with the scenarios, from the earlier
bots, are in [03-cities-and-knights.md](03-cities-and-knights.md).

## Sources

- Rules: [../docs/spec/06-combinations.md](../docs/spec/06-combinations.md),
  [../docs/spec/04-traders-and-barbarians.md](../docs/spec/04-traders-and-barbarians.md),
  [../docs/spec/03-cities-and-knights.md](../docs/spec/03-cities-and-knights.md).
- Bots: `server/engine/bot.go`, `bot_plan.go`, `bot_cities.go`,
  `bot_commerce.go`, `bot_siege.go`, `bot_duel.go`, `bot_explorers.go`,
  `pairs.go`, `ultimate.go`, `trains.go`, `fishing.go`.
- Barbarian Attack review used for the defense point in 04:
  https://www.unboxedtheboardgameblog.com/amp/2017/06/14/barbarian-attack
