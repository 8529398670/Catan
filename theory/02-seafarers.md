# Seafarers strategy

The base game's ideas in [01-base.md](01-base.md) still apply: dots, variety,
the bank and the leader-aimed bandit. This file covers what ships, gold and
islands change. The rules are in
[../docs/spec/02-seafarers.md](../docs/spec/02-seafarers.md) (rule ids `S-x.y`),
and how to read arena results is in [bot-testing.md](bot-testing.md). Claims
marked **[derived]** are our own reasoning from the rules, the code or the
numbers, not something a source tested. No arena run of Seafarers alone is
recorded yet; the only sea results in `theory/` are the Cities & Knights ones
in [03-cities-and-knights.md](03-cities-and-knights.md) and one line in
[01-base.md](01-base.md) (islets, offers).

## 1. The numbers that drive strategy

| Item | Value | Rule |
|---|---|---|
| Ship | wood + wool, 0 VP, 15 per player | S-2.3 |
| Road / settlement / city | as base: 2 / 4 / 5 cards | B-2.5 |
| Free ship move | 1 per turn, open ships only | S-6.3 |
| Pirate | blocks ship building and moving on its hex; steals 1 card | S-5 |
| Gold hex | free resource: 1 per settlement, 2 per city | S-4.1 |
| New-island bonus | 2 VP (islets, archipelago, divide), 1 (open), 0 (others) | S-3.3 |

Buildings alone cap at 13 VP (4 cities and 5 settlements); every map's target
(10 to 14) needs a second source. **[derived]** Typical 14-point split on
islets: 3 cities (6) + 3 settlements (3) + one islet (2 bonus) + Longest
Route (2) + one more point.

**What a trip is worth [derived].** A settlement *k* ships away on a new island
costs 4 + 2k cards and scores 1 + bonus VP. With bonus 2 that is (4 + 2k) / 3
cards per VP. A city is 5 cards per VP, a settlement on the home island with
one road about 6. So an islet trip beats a city up to k = 5 ships, and ties a
home-island settlement at k = 7. With bonus 1 (open) the break-even is
k = 3: (4 + 2k) / 2 = 5. Add the pirate's chance to block a crossing and
count only 3 or 4 ships as cheap.

**Gold [derived].** A gold hex with number *n* pays pips(*n*) / 36 cards per
settlement per roll, like any hex, but the card is the one needed. The bot
counts 12 tenths per pip for gold (`goldPip`) against 10 for brick, wood or
grain and 7 for wool, and gives it no variety bonus (gold has no fixed
resource in `vertexYield`).

**Sevens.** One roll in six. The pirate only steals; it never stops
production, so the bandit still matters most for the production owner, and
the pirate for a rival's route.

**Longest Route** (S-7) counts roads and ships together, joined only at an own
building. It is worth 2 VP on every map except Weaver Isles and Corsair Coast
(`no_route`), where it is removed (S-9.3, S-9.4).

## 2. Opening

1. Same scoring as the base game: dots, variety, scarcity ([01-base.md](01-base.md)).
2. **Touch the sea with one of the two settlements.** A starting settlement
   may take a ship in place of a road (S-3.2). Without a coast spot the plan
   is a land-only game with no bonus VP.
3. **Gold counts as production** but not as variety; a gold pip beside a
   weak resource on your hand is better than a common number.
4. **Wool matters more than in the base game [derived]:** each ship takes one,
   and wool has no other use but development cards and settlements.
   The bot weights wool at 7 of 10 (`ResourceWeight`) everywhere.
5. Home islands pay nothing (S-3.3), so on maps with free start
   (archipelago) a start on the biggest island and a plan for a second one
   beats two starts on small islands.

## 3. Mid-game priorities

1. Production first: cities on the best corners, as in the base game.
2. One crossing at a time, to the island with the best spot and the shortest
   line. Settle it before the pirate arrives: a ship cannot be built or moved
   on the pirate's hex (S-5.3), so a parked pirate can cut a line in two.
3. **Move ships (S-6.3).** The move is free, once a turn, and fires location
   effects (S-9.2, S-9.5, gifts). A line that has done its job is loose
   capital: its open end can move to the next target.
4. Longest Route with ships is cheap where an island chain is already built.
5. Rob the leader with the bandit; use the pirate when the leader has a
   frontier ship you can freeze or a card-rich ship hand.

## 4. Endgame

- Count each rival's reachable VP: unsettled islands within 3 ships, Longest
  Route within 2 pieces, gifts or villages still open on a scenario map.
- Hold a settlement-ready hand for the island spot a rival is sailing to; a
  sold-out island pays nothing for a second settler.
- At 2 VP short, a bonus island is usually faster than a city (section 1).

## 5. The maps, by engine id

Engine ids are the `sea` option (`sea_modes.go`, S-13). Sizes below are the
generator's, for 3, 4 and 5-6 seats (`sea_maps.go`).

**islets** (S-8.1, 14 VP, bonus 2). Main island 14 / 19 / 28 hexes; at least
3 islets; gold on the islets (2 / 2 / 3). Everyone starts on the main island.
Race the islets: two islets plus one city set makes the target. The bandit
rules the main island; the pirate guards the crossings.

**archipelago** (S-8.2, 13 VP, bonus 2). Four islands (six with 5-6 seats),
18 / 22 / 31 hexes in all, start anywhere. Each island not yet settled pays 2,
and `Board.Start` is empty, so the home island is whichever you start on
(setup never pays). Pick starts on two different islands: both home, no bonus,
but twice the room. A third and fourth island are the bonus.

**mist** (S-8.3, S-9.2, 12 VP, no bonus). Two islands of 8 / 10 / 14 hexes
with 12 / 14 / 19 hidden hexes between. A road or ship end touching a hidden
hex turns it over and pays its card. Our fog is 8 land of 12, 9 of 14, 12 of 19
(two of them gold), so a reveal pays a card about 64 to 67% of the time
**[derived from `mistBegin`]**. One piece can reveal up to 4 hexes (the
two end corners), so the first ship into the fog pays for itself on average
(about 2.6 cards for 2). Ships may be *moved* to reveal (S-9.2). Fog corners
may not take a starting settlement.

**divide** (S-8.4, 14 VP, bonus 2). Main island 14 / 18 / 26 hexes cut by a
desert wall 3 / 3 / 4 hexes long, a strip of 3 / 3 / 4 hexes behind it, and at
least 2 islets; gold only on the strip and islets (2 / 2 / 3). Start on the
main island only. The strip and each islet pay 2. The wall is one hex thick, so
the strip may be reachable by road; check on a dealt board **[unsure]**.

**castaways** (S-9.1, 13 VP, finds). Everyone lives on the numbered island;
only numbered hexes may be settled or robbed. The bare shores hold 8 point
tokens, 4 development cards and 6 harbors (3-4 seats; 10 / 6 / 8 with 5-6).
A find goes to the first ship built or *moved* onto its edge, spread along each
shore apart from each other. A point is 1 VP for 2 cards when the ship is
already near, the cheapest VP in the game **[derived]**. Race early: 8 points
shared by the table is most of the 13. Place a won harbor at once, at the
resource you make most of (2:1) or any 3:1.

**weavers** (S-9.3, 14 VP, cloth). Two long islands of 10 / 11 / 15 hexes;
4 village isles (6 with 5-6 seats), two villages each, 5 cloth a village, 10
spare cloth. Two cloth is 1 VP. A ship line from your building to a village
corner links you: 1 cloth at once, then 1 each time its number rolls. The
eight numbers drawn from 3, 4, 5, 6, 8, 9, 10, 11 add up to 28 pips, so all
eight villages would pay 28 / 36 = 0.78 cloth a roll. The game ends when 5 of 8
villages are empty (8 of 12); then points, then cloth. A village with *k*
linked players empties in ceil(5 / *k*) hits of its number **[derived]**:
link the 5, 6, 8, 9 villages first, and early. A linking line may not be
moved (S-9.3, `weaversMoored`). The pirate may not move until you are linked.
Third settlement round pays the start.

**corsairs** (S-9.4, 10 VP and own stronghold). No bandit, no pirate, no
Longest Route, no Largest Army. A fleet circles a 14-hex course, advancing the
smaller die each roll, and raids every owner beside its hex. Strength is the
smaller die: it is 1 with 11/36, 2 with 9/36, 3 with 7/36, 4 with 5/36, 5
with 3/36, 6 with 1/36. With *w* warships you lose cards if strength > *w*:
w=0 always, w=2 16/36, w=3 9/36, w=4 4/36, w=5 1/36, w=6 never; you win a
free resource when strength < *w* (w=4: 27/36). The per-roll chance a given
roll raids you is about (course hexes touching your buildings) / 14
**[derived, long-run uniform position]**; the fleet costs you almost
nothing with 5 or more warships. The 5-6 seat map has a safe hex.

Attack on the stronghold (compulsory at the end of each action phase the line
touches it, S-9.4 rule 7): you need warships > die. P(win) = (w-1)/6 for
w <= 7. Three wins are needed, so 3/p attacks on average; a loss sinks 2
ships (1 on a tie). Expected attacks and ships lost **[derived]**:

| w | P(win) | attacks | ships lost over the campaign |
|---|---|---|---|
| 3 | 2/6 | 9.0 | 10.5 |
| 4 | 3/6 | 6.0 | 5.0 |
| 5 | 4/6 | 4.5 | 2.25 |
| 6 | 5/6 | 3.6 | 0.6 |
| 7 | 1 | 3.0 | 0 |

A knight is 70% of a 3-seat deck (14 of 20, VP cards out) and 76% with 4+
seats (19 of 25, VP cards become knights, `corsairsBegin`), about 4 cards
each. Going from 4 to 5 warships costs about 4 cards and saves about 5.5
cards of ships and 1.5 turns. Only one development card may be played a turn,
so w warships take at least w turns after the cards are bought.

**works** (S-9.5, 10 VP and the highest work, or a finished work, bonus 1).
Main island 16 / 19 / 28 hexes beside a desert wall; at least 2 islets
(5 / 6 / 8 hexes). A work is claimed for free by the first player who meets
its need (rampart: building on one of 5 rampart marks; strait: one of 2; stage
and archive: 2 cities; keep: a city and 6 VP; column: a harbor city and a route
of 5; beacon and archive only with 5-6 seats). Four payments of 5 cards finish it
(costs are ours, S-13). **[derived]** 20 cards at *P* pips of production is
about 20 / (*P* x seats / 36) rounds: 25 pips at 4 seats is about 7 rounds.
Claim early to deny others; do not claim a work you cannot finish before a
rival reaches 10 VP with a higher level.

**open** (S-9.6, 12 VP, bonus 1). Land is 55% of the inner cells in at least 3
islands, gold 1 / 2 / 4, deserts 0 / 1 / 2. Bandit and pirate start off the
board. With bonus 1 an island trip is worth less (break-even 3 ships).

## 6. What our bots do

All in `server/engine`. Builds are weighed by `botPlans` (`bot_plan.go`,
explained in [01-base.md](01-base.md#what-our-bot-does-botplans-botmain)) on
every map but corsairs, which keeps the fixed order of `fixedGoals`.

- **Setup**: `botSetupSettlement` takes the best `spotValue` plus `seaStart`
  (+2.5 pips for the first coastal corner). `botSetupRoad` runs `botRoute` from
  the new corner, so the first piece may be a ship.
- **`spotValue`** adds `seaValue`: 12 tenths per gold pip, and `seaPoint`
  (40) times the bonus points a new island pays (80 on islets) for a corner
  not on a start island.
- **`botRoute`** (`bot_routes.go`): breadth-first over roads *and* ships,
  switching kind only at its own buildings, depth `RoadSearchDepth` + 2 = 6 on
  sea maps. Ships must pass `shipSpot` rules, `pirateBlocks` and the map's
  `sail` hook, and the supply. A spot's value is divided by
  `10 + 4 x depth`, so a 6-ship spot keeps 29% of its value. The map's `aim`
  hook adds value at each corner or edge on the way.
- **Goals**: `botGoals` puts the map's own goals (`mode.goals`) before the base
  ones; the road/ship goal is `botRoute`'s first piece. A ship is bought only
  as the first piece of a route.
- **Ships are never moved.** No bot file issues `ActMoveShip`.
- **Over the card limit** (`botMain`, `SpendOverLimit`) it spends on a *road*
  only (`!way.ship`), never on a ship.
- **Bandit or pirate** (`botRob`): the better of `botRobberHex` and the
  pirate. A pirate hex scores `15 + 2 x threat` for the strongest victim
  (+25 if it holds cloth) minus 30 per own ship on the hex. It never counts
  freezing a rival's route.
- **Gold choices**: `botGold` picks the most needed card of `botNeed`, lowering
  that need by 4 per pick.
- **Longest Route**: `botLongest` (plan mode) may lay ships; off on maps with
  `no_route`.
- **mist**: `mistAim` adds 45 per hidden hex at a corner.
- **castaways**: `castawaysAim` adds 150 (point), 90 (card), 60 (harbor) for a
  ship edge holding a find; `castawaysGoals` places a held harbor on
  `harborSpots()[0]`, the first legal edge, and not the best.
- **weavers**: `weaversAim` adds `60 + 22 x pips` for an unlinked village with
  more than 1 cloth.
- **corsairs**: `corsairsGoals` builds the next line ship, but holds the
  last one until 4 warships (or the deck is empty with no knight held);
  buys development cards once the line has 3 ships and warships + knights held
  are under 5; `botKnightNow` plays a knight whenever one arms a ship.
- **works**: `worksGoals` claims at once the claimable work whose cost cards
  the seat makes most of (`min(pips, 10)` each), then puts `ActBuildWork`
  before every other goal; `worksAim` adds 60 for a free mark corner.
- **islets, archipelago, divide, open**: no hooks; the base route search
  with `seaValue` is all.

## 7. Ideas to test in the bots

Ordered by guessed gain; none measured.

1. **Move ships** each turn. *Tried 2026-12-26, no gain; see Results.*
   (`botMain`, after builds): take the movable ship
   (`state.shipMoves`) whose new edge scores highest with the map's `aim`
   (gift edge, fog edge, village corner, a spot nearer a target), provided its
   old edge is not part of a village link or the corsair line. Free points on
   castaways, free reveals on mist.
2. **Corsairs: start the knight pipeline at turn 1 and attack at 5 or 6
   warships**, not 4 (table above). Keep buying while `warships + knights < 6`.
3. **Castaways**: score a find at the plan value of a point (`PlanPoint`) per
   find and race the shore; choose the harbor edge by matching resource
   production (2:1) instead of `spots[0]`.
4. **Pirate as a blocker**: add to `botRob` the value of freezing the leader's
   frontier ship or the edges its next piece needs; add a no-cost penalty for
   the pirate sitting on the bot's own planned route.
5. **Card cost instead of depth discount** in `botRoute`: value a route by
   (4 + 2k) / VP gained, using the formula of section 1, not 10 / (10 + 4k).
6. **Wool weight** on sea maps (`ResourceWeight`, wool 7 to 9 or 10) as ships
   take it.
7. **Works**: before claiming, check the need is stable (a mark can be
   cut off by a rival's building); race check: stop paying levels when a rival
   with a higher level reaches 10 VP sooner.
8. **Weavers**: rank villages by pips and linked rivals, ending the game when
   ahead on points + cloth/2 once 4 of 8 villages are empty.
9. **Mist**: count hidden hexes revealed per piece (up to 4) and use the
   seat-size land share (64 to 67%) in `mistAim` instead of a flat 45 per hex.
10. **Spend over the limit on a useful ship** when a route's first piece is a
    ship.

## Results, 2026-12-26

The planner of [01-base.md](01-base.md) (`default`) against the fixed build
order the bots played before (`classic`), 4 seats, usual points, 200 games
each way, seed 300000. An even match is 25%; at 200 games an edge under about
8 can be luck.

| Map | Edge | New bots alone | Old bots alone | Turns a game | Verdict on the new bots |
|---|---|---|---|---|---|
| islets | +10.0 | 26.5% | 16.5% | 93 | likely better |
| archipelago | +16.0 | 33.5% | 17.5% | 85 | clearly better |
| mist | +32.0 | 45.5% | 13.5% | 85 | clearly better |
| divide | +17.0 | 33.5% | 16.5% | 87 | clearly better |
| castaways | +38.0 | 50.0% | 12.0% | 91 | clearly better |
| weavers | +26.0 | 44.0% | 18.0% | 71 | clearly better |
| corsairs | +5.0 | 29.0% | 24.0% | 91 | no clear difference |
| works | +31.0 | 44.0% | 13.0% | 99 | clearly better |
| open | +18.0 | 33.0% | 15.0% | 88 | clearly better |

**Corsair Coast plays the fixed order.** Weighed builds came out from 20
points behind to about even there, whatever the settings. In 60 games of each kind the
planner freed more strongholds (137 against 112) but reached 9 points some 11
turns later, and a win needs both. Its small edge above comes only from the
resource weights, and is within luck. Arming 3 or 5 warships before the attack in place of 4, and
buying knight cards from the start, did no better either (150 games each).

**Moving ships** for free toward finds, villages and hidden hexes made no
difference on castaways, mist or weavers (100 games each way), so the bots
still do not.

## Sources

- Our rules: [../docs/spec/02-seafarers.md](../docs/spec/02-seafarers.md),
  including S-13 Engine status.
- Our code: `server/engine/bot_routes.go`, `bot.go`, `bot_plan.go`,
  `sea_modes.go`, `sea_maps.go`, `mist.go`, `castaways.go`, `weavers.go`,
  `corsairs.go`, `works.go`.
- Searches for published Seafarers strategy turned up rules summaries only;
  the pages that looked like guides did not open, so none is cited.
