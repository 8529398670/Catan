# Traders & Barbarians strategy

The base game's ideas in [01-base.md](01-base.md) still apply; this covers what
changes. The rules are in
[../docs/spec/04-traders-and-barbarians.md](../docs/spec/04-traders-and-barbarians.md)
(rule ids such as T-7.3 are cited below), the Cities & Knights version of the
same exercise is [03-cities-and-knights.md](03-cities-and-knights.md), and
how to read arena tables is in [bot-testing.md](bot-testing.md). Pairs and
other mixtures are in [06-combinations.md](06-combinations.md). Claims marked
**[derived]** are our own reasoning from the rules or the numbers; nothing
here has been measured in the arena.

## The numbers that drive strategy

| Scenario | Target | Points the scenario adds | Money-like resource |
|---|---|---|---|
| Fishing (T-7) | 10 (11 with the old boot) | none directly | fish tokens |
| Rivers (T-8) | 10 | Wealthiest +1, Poor -2 (T-8.5) | gold |
| Merchant Trains (T-9) | 12 | +1 per building on a corner of two wagons | none |
| Barbarian Attack (T-10) | 12 | a pair of prisoners 1; a conquered building 0 | gold |
| Traders & Barbarians (T-11) | 13 | 1 per delivery, 1 for wagon level 5 | gold |

Harbors of Catan adds 1 to any target (T-4.2). A scenario's own building
points start from the base game: Barbarian Attack and Traders & Barbarians
begin with a settlement and a city, 3 points (T-10.1, T-11.3).

**Fish.** 29 tokens, 11 of 1 fish, 10 of 2, 8 of 3, 55 fish in all, mixed with
the old boot into 30 face-down items (T-3, T-7.1). One draw is worth 55/30 =
1.83 fish; the boot comes up on 1 draw in 30 **[derived]**. Prices (T-7.5) in
cards per fish **[derived]**, taking a development card as 3 cards, a road as 2
(brick, wood) and a stolen card as 1:

| Fish | Buys | Cards per fish |
|---|---|---|
| 7 | development card | 0.43 |
| 5 | road | 0.40 |
| 3 | steal a card (also hurts a rival) | 0.33 |
| 4 | any resource | 0.25 |
| 2 | robber off the board | n/a |

A fishing ground pays on 3 to 5 dots (numbers 4 to 10, T-3). One hit is
1.83 fish, so one dot of fishing is about 0.8 of a resource dot when spent on
cards and roads, and 0.46 when spent on single resources **[derived]**. The
lake pays on 2, 3, 11, 12, 6 dots in all. A token cannot be split, so a 3-fish
token paid for a 2-fish price wastes a fish; hold a mix.

**Gold.** Two gold buys one resource, twice a turn (T-6); four cards buy one
gold at the bank. A bridge costs 3 cards (2 brick, 1 wood), counts as a road for
the route and pays 3 gold, worth 1.5 cards at the buy rate; its net cost is
1.5 cards against 2 for a road **[derived]**, but a player has 3 bridges and
there are 7 sites (T-8.3). Wealth tiles (T-8.5): the Poor tile goes to everyone
tied for fewest gold, so at 0 gold against a rival with 1 you are 2 points
down; the Wealthiest tile needs strictly the most. Going from last to first is
a 3 point swing.

**Event deck.** 36 cards (T-4.3). Counts per number are the dice's: 2 once, 3
twice, 4 three times, 5 four, 6 five, 7 six, 8 five, 9 four, 10 three, 11
twice, 12 once. Five random cards sit under the New Year card and are never
drawn, so a cycle shows 31 cards. Over a cycle the 7s drawn have mean 5.17 and
standard deviation 0.78 (hypergeometric), against 2.07 for dice
**[derived]**. Because the unseen pool is the cards not yet drawn this cycle
(`Left` + 5), the chance the next card is a 7 is (7s not yet seen) / (`Left` +
5): after 20 draws with 3 sevens seen it is 3/16 = 19%, with 1 seen 5/16 = 31%
**[derived]**.

**Barbarian Attack.** Each building placed by anyone (T-10.3) draws up to 3
different non-7 totals, one barbarian each on the coastal hex with that
number. The ten coastal hexes carry 2 to 6 and 8 to 12 once each, so a hex
with *n* dots is chosen first with probability *n*/30 and appears in an
attack with these probabilities (drawing without replacement in proportion to
dots; the ten values add up to 3):

| Hex number | 6 or 8 | 5 or 9 | 4 or 10 | 3 or 11 | 2 or 12 |
|---|---|---|---|---|---|
| In one attack | 0.470 | 0.394 | 0.309 | 0.215 | 0.112 |

Six attacks put 2.8 expected barbarians on a 6 or an 8 (3 conquers it), and 34
barbarians stay in the supply after the two starting ones, so landings alone
would empty it in about 11 attacks if none were wasted on full hexes
**[derived]**. Four seats needing 9 more points each at 1 to 2 points a
building make 18 to 36 attacks, so most of the board is contested; prisoners
leave the supply for good. Corners that touch the desert,
the castle or any of the 7 inner hexes can never be conquered, because
barbarians land only on coastal hexes (T-10.1, T-10.3) **[derived]**.

**Wagons.** Delivery is 1 point at every level, so the point rate is deliveries
per turn. A side costs 2 movement points bare, 1 on your own road (T-11.6), so
the sides one turn covers are:

| Level | Points | Bare sides | Own-road sides | Gold a delivery | Cost to reach |
|---|---|---|---|---|---|
| 1 | 4 | 2 | 4 | 1 | n/a |
| 2 | 5 | 2 | 5 | 2 | wood, wool, ore |
| 3 | 6 | 3 | 6 | 3 | wood, wool, ore |
| 4 | 7 | 3 | 7 | 4 | 2 wood, wool, ore |
| 5 | 7 | 3 | 7 | 5 | 2 wood, wool, ore, and +1 point |

One grain adds 2 points to a move (T-11.6), a whole extra bare side or two
road sides. The 36 commodity tokens (12 a hex) are the supply of deliveries,
so the whole table can make at most about 36 **[derived]**.

## Variants

### Friendly Robber (T-4.1)

A player with 2 or fewer public points is off limits, which is everyone after
setup; the third building ends it, so early 7s fall on whoever builds first
**[derived]**. When every hex touches a protected player the engine lets the
robber go to any hex but the desert, where T-4.1 says the desert (T-14).

### Harbors of Catan (T-4.2)

The tile is 2 points at 3 port points (settlement on a harbor 1, city 2),
passed when a rival is strictly higher; the target rises 1, so holding it nets
1 point **[derived]**. A city on a harbor you hold is the cheapest way to 3.
Harbors were easy to overvalue as production ([bot-testing.md](bot-testing.md));
this tile is a point, and worth valuing as one when a seat is 1 or 2 short.

### Event cards (T-4.3)

Expected production is unchanged; 7s become regular. The effects are small:
Epidemic (6, 8) costs a city one card, Earthquake (6) damages a road each
until mended for 1 brick and 1 wood (T-4.3.1), Calm Seas (9, 12), Tournament
(5), Trade Advantage (5) and Conflict (3) give or steal about a card, Robber
Flees (4, 4) sends the robber to the desert. **[derived]** Keep 1 brick and 1
wood spare when roads are in the plan, and count the cycle: once all six 7s
are seen, a hand over the limit is safe until New Year.

### Catan for Two (T-4.4)

Two productions a turn, the second different from the first. Per turn the
chance of at least one 7 is 32.2% (30.6% for two free rolls), and a given
number appears with probability 27.3% for a 6 or 8, 22.3% for a 5 or 9 and
17.0% for a 4 or 10 **[derived]**.
Hands grow twice as fast: spend before ending.
Tokens: 2 for a settlement on the desert, 1 on the coast, 3 for both, plus 2
once a turn for handing in a played Knight (T-4.4). A forced trade (draw 2
blind, give 2 chosen) costs 1 token for the player behind, 2 for the leader,
so the trailing player buys it twice as cheaply. A neutral settlement and road
follow each of yours: they block corners, so build where the free neutral
piece lands on the rival's way **[derived]**. Handing in a Knight may lose
the army, so it is for knights that cannot win it (T-4.4).

## Scenarios

### Fishing on Catan (T-7)

Fish are an income the robber cannot block on a ground (T-7.3) and that the
7 discard and theft never touch (T-7.5). A settlement on a ground gets 1 draw a hit, a city 2. Priorities
**[derived]**:

1. A second settlement on a ground or the lake also gives a starting token
   (T-7.2). Count grounds as 0.5 to 0.8 of a resource dot, and the high
   numbers (5, 6, 8, 9) first.
2. Spend in bundles that match prices: 7 for a card, 5 for a road. The 4-fish
   resource is the worst rate, used only to finish a build. Steal (3) at the
   leader, a robber removal (2) only when the robber sits on your hex.
3. Hold at most 7 tokens (T-7.3); at the limit a draw swaps for the smallest.
4. The old boot is a 1 point handicap. Pass it to a player with equal or more
   points whenever you can (T-7.4): the leader is the best target because it
   delays them. A seat that is the sole leader cannot pass it.

### Rivers of Catan (T-8)

Gold and the wealth tiles are worth up to 3 points of swing. Everyone starts
tied at 0 and holds a Poor tile (T-8.1), so the first coin is worth a 2 point
lift **[derived]**.

1. Setup: a settlement or a road on a river hex pays 1 gold each (T-8.2);
   a seat still at 0 while another has gold holds -2 points. Take a river
   corner or build a river road early.
2. A road on a river hex pays 1 gold after setup too (T-8.4): 2 cards for
   a road and about half a card back.
3. Bridges (3 gold each, up to 9) are the main income and also route length.
4. Do not spend gold below a rival's total. Buying a resource for 2 gold is
   half a card per coin, but dropping from second to last costs 2 points.
5. The robber starts on a swamp (T-8.1) and a 7 works as in the base game.

### Merchant Trains (T-9)

A building earns one wagon (T-9.2); the vote is a cheap point
**[derived]**. A train of *n* wagons gives *n* - 1 corners that touch two
wagons; 22 wagons make about 19, and as neighbours cannot both hold buildings
(distance rule) at most about 10 corners table-wide can be built on. First
come first served, so:

1. Build early near the watering hole; the three starts are its upper-left,
   upper-right and bottom corners (T-9.4), and trains grow outward.
2. Bid cards on a wagon that makes your own building worth a point; 2 cards
   for 1 point beats a 5-card city. Bid against a rival's wagon that would
   make theirs, to put the wagon on your side instead.
3. A road under a wagon counts 2 for the route (T-9.5): lay wagons on the
   longest road. With Cities & Knights the bid is brick and wood (X-19).
4. In the pairs with Barbarian Attack a conquered building earns no wagon
   bonus (X-2); see [06-combinations.md](06-combinations.md).

### Barbarian Attack (T-10)

Nothing that anyone builds is free: each building lands 3 barbarians. Both
the damage and the answer are in the numbers above.

1. **Where to build.** Prefer corners that touch an inner hex, the desert or
   the castle: they keep their point and their harbor when every hex round them
   is lost. A corner with only coastal hexes loses its whole point when the
   last of them is conquered (T-10.3), 2 points for a city.
2. **Whom to defend.** Barbarians go where the dice go, so a seat on 6 and 8
   coastal hexes is under attack 47% per building. Count the hexes next to
   your corners and defend the fullest first.
3. **Knights.** A development card is 3 cards and gives a knight 69% of the
   time (14 Knighthood and 4 Swift Knight of 26), a Capture 15% (a prisoner
   and a barbarian off the board) and Treason 15% (2 gold and two barbarians
   moved onto rivals' hexes). A liberation needs strictly more knights than
   barbarians on the hex's edges: 2 knights for 1 barbarian, 4 for a
   conquered hex. A conquered hex gives 3 prisoners (1 point and a spare) to
   a lone claimant; sharing pays 1 each. After a liberation a die takes out the
   knights on one of the hex's three edge directions, a third of them on
   average, and refunds 3 gold each (T-10.5).
4. **March.** Knights must leave the castle edges every turn, 3 edges or 5
   with a grain. Castle to far hexes takes several turns, so station on hexes
   that a number will fill and where your own corners are.
5. **Shared fights.** Every involved player takes a prisoner, and one left
   without gets 3 gold (T-10.5), so a knight beside a rival's fight is paid
   too. A published review also found that ignoring the barbarians lets the
   others pull ahead and that players often defend one another's hexes (see
   Sources).

### Traders & Barbarians (T-11)

The wagon is the engine of the scenario: every delivery is a point and gold.
A token from the quarry goes to the glassworks (sand) or the castle (marble)
with equal chance, from the glassworks to the castle (glass) or the quarry
(tools), from the castle to the quarry (tools) or the glassworks (sand), so
after a delivery the next plaza is a coin flip between the other two
**[derived]**. A leg is a point, so:

1. The second setup city is where the wagon starts (T-11.3); place it by the
   plaza route. Corners on a commodity hex's 4 land corners are legal.
2. Build roads on the shortest side of the triangle of plazas, not toward the
   best number: each own-road side saves 1 point of movement, and rivals who
   cross it pay you 1 gold (T-11.6).
3. Levels 2 and 3 cost 3 cards each and level 3 is the first to add a bare
   side; level 5 costs 4 and is worth a point by itself; level 4 adds only
   a point of movement **[derived]**.
4. Barbarians on a side cost 2 more points; drive off with level 2 or more
   (6 on one die at level 2, 3 to 6 at level 5), one try per barbarian a
   turn. A barbarian on a rival's road is a tax on them; do not remove it.
5. A 7 moves a barbarian and steals from the owner of a road it lands on.
   Land it on the leader's road and on the leader's wagon's path.
6. The deck is 16 Knights in 25 cards (T-11.8): the Largest Army is
   reachable and each Knight is also a barbarian move.

## What our bots do

The default profile (`DefaultBot`, `bot_profiles.go`) has no switch for any
scenario; the code reacts to the state. Goals come from `botGoals` in
`bot.go`: `botPlans` in `bot_plan.go` weighs each build by its worth over the
rounds it takes to pay for ([01-base.md](01-base.md)). The scenario's own
builds are weighed with the rest: `botBridge` (a bridge, 0.8 of a point) and
`botUpgradeGoal` (a wagon level, one point).

- **Friendly Robber.** Nothing of its own: `botRobberHex` and `botVictim` run
  on `state.robberSpots()` and `stealTargets()`, which already skip a spared
  player (`rules.go`).
- **Harbors of Catan, event cards.** No bot code reads `Options.Ports` or
  `Options.Events`. Harbors count only through `spotValue` (3:1 worth 15
  tenths, 2:1 worth 6 per dot, CitiesHarbors 33% in Cities & Knights). Event
  choices are answered by `botTradersChoice` (`traders.go`): the Earthquake
  damages the road joining the fewest of its own pieces; Good and Helpful
  Neighbors give `botSpare` (the card it needs least), Helpful to the
  lowest-threat player; Conflict and Trade Advantage rob the highest `threat`
  then the biggest hand; Plenty and Calm Seas take `botGold` by `botNeed`.
  `botRepair` mends a road before any build (`botMain`).
- **Catan for Two** (`bot_duel.go`). `neutralWorth` scores each neutral piece
  by the corners it closes for the rival (`cornerStake`, based on
  `duelReach`) and avoids its own; `botTokens` sends the robber home when
  it blocks its own hex (`blockValue` < 0), forces a trade when it has a
  card and the rival at least 2 (`DuelSwap`), and hands in a Knight only
  when the army is out of reach or safe without it.
- **Fishing** (`fishing.go`). `fishValue` adds 5 per dot of every
  ground or lake touching a corner (`fishPipValue`; a resource dot is about 10
  on that scale). `botFish`, before the
  roll and in the main phase, in order: pass the boot to the highest-points
  eligible player; robber off one of its hexes (2); pirate; a Knight march;
  bridge; development card (7, with the best `progressWorth` card in Cities &
  Knights); a resource when a goal is 1 card short; and only at 7 tokens a
  road or ship, a steal on the highest `threat`, or the most wanted resource.
- **Rivers** (`rivers.go`). `riverValue` adds 12 for a corner on a river hex
  (1 gold; not to a city spot, as an upgrade earns none, T-8.2). `botBridge` takes the site that most lengthens its route
  and is chosen even when nothing lengthens. `botMain` buys with gold
  (`botBuyToward`) toward the first goal short of a resource, with
  no regard for the wealth tiles; gold is never traded to players. In Cities
  & Knights `botCitiesChoice` pays 5 gold to save a city unless that costs more
  than 1 point of wealth.
- **Merchant Trains** (`trains.go`). `botTrainsChoice` ranks each place by
  `wagonValue` (10 for each of its own buildings it makes worth a point, 3
  for lying on its own road outside T&B), bids 1 card (2 when the value is 10
  or more) of `ballot()` and does not bid when the value is 0; ties go to the
  place nearest its buildings (`wagonAway`). It ignores rivals' bids and gains.
- **Barbarian Attack** (`bot_siege.go`). `siegeStake` counts a point per
  settlement and 2 per city on a hex. `lanceValue` rates a knight edge by the
  guard next to its buildings and more when it frees the hex; `botMarch` moves
  the best knight when the gain is over 1 (a grain for a far march only when
  worth it, toll 4); `botSiegeChoice` points Capture and Treason sources at its
  fullest own hex, Treason targets and landings at the hex with most rival
  stake. A card is a build goal (`ActBuyCard`); `cardWorth`
  counts no army here, as there is none to win. No term in
  `spotValue` or `botSetupSettlement` counts conquest risk.
- **Traders & Barbarians** (`bot_commerce.go`). `botWagon` drives to the
  plaza that takes its load (or the nearest with a stack) by `wagonCosts`,
  going round tolls it has no gold for and trading spare cards for a coin when
  that way is much longer (`TollDetour`),
  tries every barbarian in reach first (`drives[0]`, no matter whose road it
  stands on), drives the bandit off its own hex (`botDrivesBandit`, all five
  scenarios only), and spends a fish (X-7) or a grain when the extra points
  reach the plaza this turn. `botUpgradeGoal` is a build goal. `raiderWorth`
  places barbarians on the leader's roads and wagon sides; a Knight is played
  whenever a rival with cards owns a road a barbarian can reach
  (`botCommerceKnight`). No term in `spotValue` or `botSetupSettlement`
  looks at a plaza.

## Ideas to test in the bots

Ordered by expected gain **[derived]**; each is a new `BotProfile` field and a
variant to run in the arena with `-scenario <name>`.

1. **Barbarian Attack, corner exposure.** In `spotValue` (and for city
   spots), subtract the points a corner risks: settlement 1, city 2, times the
   chance its coastal hexes are all conquered, 0 for a corner touching an
   inner hex, desert or castle. Add it to the setup choice.
2. **Rivers, wealth awareness.** Keep a gold reserve that holds the seat off
   the Poor tile: do not run `botBuyToward` when it would leave the seat
   tied for fewest, and count `wealthPoints` in the value of a bridge. Give a
   river road a gold term in `botRoute` (1 gold now, 2 points at risk).
3. **Traders & Barbarians, setup and road plan.** Put the second city a few
   sides from the plazas, and score roads that lie on the plaza triangle.
   Set the upgrade's worth by level (the first step is cheap) rather than one
   point flat (`weighed`).
4. **Harbors of Catan.** Count port points: add the tile's worth to a harbor
   corner when the seat is 1 or 2 port points short and no rival leads, and
   subtract it when a rival is about to take it.
5. **Event deck counting.** Read the cards drawn since the last New Year and
   use (7s unseen)/(`Left` + 5) in `SpendOverLimit` and in `botDiscard`
   timing; hold cards when no 7 is left in the cycle.
6. **Merchant Trains, denial.** Subtract in `wagonValue` the point a wagon
   would give a rival's building; read `Trains.Bids` already laid and bid one
   card more than the highest rival bid for the place.
7. **Fishing value.** Test `fishPipValue` at 7 or 8 against 5 (the estimate
   above gives 4.6 to 7.9 on the bot's scale of 10 per resource dot).
8. **Drive-off choice.** In `botWagon` try a barbarian only when it stands on
   its own road or wagon path, against the try-all rule.

Tested and dropped: crediting Largest Army in `cardWorth` under
`state.commerce()`. With the wagon fix in, the bots did better without it by 5 to 7
points on two sets of boards (400 and 1,000 games each way).

## Results, 2026-12-26

The planner of [01-base.md](01-base.md) (`default`) against the fixed build
order the bots played before (`classic`), 4 seats, usual points, 200 games
each way, seed 300000. An even match is 25%; at 200 games an edge under about
8 can be luck.

| Scenario | Edge | New bots alone | Old bots alone | Turns a game | Verdict on the new bots |
|---|---|---|---|---|---|
| fishing | +14.0 | 32.0% | 18.0% | 69 | clearly better |
| rivers | +20.5 | 34.5% | 14.0% | 60 | clearly better |
| trains | +11.0 | 27.5% | 16.5% | 80 | likely better |
| barbarians | +17.5 | 35.0% | 17.5% | 53 | clearly better |
| commerce | +4.1 | 27.3% | 23.2% | 46 | small gain |

The commerce row is 1,000 games each way from seed 600000, played after the
wagon fix. Before it, about 1 game in 200 never ended: a wagon with no gold
waited for good at a rival's toll road. No game in 1,400 each way did so since.

Apart from the tolls, no weight of a scenario's own has been tuned. The
variants (friendly robber, harbor masters, event cards, Catan for Two) have not
been measured one by one.

## Sources

- Barbarian Attack review (knights, conquered hexes, defending one another's
  hexes; written for an older printing, so read its rules against T-10):
  https://www.unboxedtheboardgameblog.com/amp/2017/06/14/barbarian-attack
- Rules: [../docs/spec/04-traders-and-barbarians.md](../docs/spec/04-traders-and-barbarians.md);
  bots: `server/engine/bot.go`, `bot_plan.go`, `bot_commerce.go`,
  `bot_siege.go`, `bot_duel.go`, `fishing.go`, `rivers.go`, `trains.go`,
  `traders.go`.
