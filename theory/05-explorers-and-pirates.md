# Explorers & Pirates strategy

The base game's ideas in [01-base.md](01-base.md) still apply to the starting
island: dots, variety, the bank. This file covers what is new: harbor
settlements instead of cities, ships that carry pieces, hidden hexes, gold,
and three missions. The rules are in
[../docs/spec/05-explorers-and-pirates.md](../docs/spec/05-explorers-and-pirates.md)
(rule ids `E-x.y`); how to read arena results is in
[bot-testing.md](bot-testing.md). Claims marked **[derived]** are our own
reasoning from the rules, the code or the numbers; what has been measured is
under Results.

## 1. The numbers that drive strategy

| Build | Cost (cards) | VP | Rule |
|---|---|---|---|
| Road | brick, wood | 0 | E-2.4 |
| Settlement | brick, wood, wool, wheat (4) | 1 | E-2.4 |
| Harbor settlement (upgrade) | 2 wheat, 2 ore (4) | 2, replacing the 1 | E-7.3 |
| Ship | wood, wool (2), 3 pieces | 0 | E-7.4 |
| Settler | as a settlement (4), 2 pieces | 0 | E-7.5 |
| Crew | wool, ore (2), 9 pieces | 0 | E-7.5 |
| Extra ship move | 1 wool, +2 MP, once per ship | 0 | E-8.2 |

Targets: Land Ho! 8, Pirate Lairs 12, Fish 15, Spices 15, full game 17 (E-15).
Everyone starts on 3 VP (harbor settlement 2 + settlement 1). Exchanges
(E-2.5): 3 cards of a kind for 1 card or 1 gold, any number of times; 2 gold
for 1 card, twice a turn. A 7 stops after discards and the pirate (E-5.3); the
roller who gets no card from a roll takes 1 gold (E-5.2).

**VP budget [derived].** Buildings cap at 13 (4 harbor settlements = 8, 5
settlements = 5). Each mission track pays its space's VP: 0, 1, 1, 2, 2, 2, 3,
3 for spaces 0 to 7 (`trackPoints`; the fish and spice values are our reading,
E-24 item 11), plus a 1 VP bonus tile for the leader. So a track is worth 4
at most, and only progress to spaces 1, 3 and 6 adds VP; space 7 adds
nothing. Three tracks give 12, buildings at least 5 more for 17.

**Land Ho! [derived].** Start 3 VP, need 5. An upgrade is 4 cards per VP, the
cheapest VP there is, but needs a coastal settlement and at most 4 harbor
settlements exist. A new settlement by road is 6 cards per VP (road +
settlement) and by settler about 6 (settler + a share of a ship). 8 VP is
reachable as 4 harbor settlements.

**Production.** The starting island's 15 discs sum to 49 pips (3 x2, 4 x2, 5,
6 x2, 8 x2, 9, 10 x2, 11 x2, 12 = 4+6+4+10+10+4+6+4+1), 3.3 per hex. A corner
of three average hexes is about 10 pips, 10/36 = 0.28 cards a roll. A harbor
settlement pays 1 card a hex, not 2 (E-5.1); there are no cities, so
production grows only by new corners.

**Unexplored land is scarce [derived].** Each region has 6 land hexes with
discs (parrot 3, 4, 5, 6, 9, 10 = 21 pips; goose 4, 5, 8, 9, 10, 11 = 21 pips)
among 16 face-down hexes in the full game: 12 land hexes, 6 gold fields that
pay only after a lair falls, 6 shoals, 6 farms and 2 seas. A reveal pays 1
card on land (37.5%) and 2 gold otherwise (E-9), worth about one card either
way (2 gold buys a card at the exchange rate).

**Pirate odds [derived].** A chase roll succeeds on a 6, 1/6 per ship that has
not moved. At least one of *s* ships: 16.7%, 30.6%, 42.1% for 1, 2, 3. With one
pirate farm (6 or 5): 1/3 per ship, 55.6% for 2 ships; with both farms (4, 5, 6):
50% per ship, 87.5% for 3 ships. Tribute (E-10.3) is 1 gold per ship per turn.

**Lair economics [derived].** A crew is 2 cards. Alone, 3 crews take a lair:
you are the sole involved player, the hero without a roll (E-12.3): 2 gold,
2 progress, 1 crew back. That is 4 cards of crews for 2 progress and 2 gold,
and the gold field then pays you 2 gold per adjacent building a roll. Three
solo lairs: 12 cards for 6 progress, space 6 = 3 VP, plus the bonus tile
(4 VP). Joining a lair others fill costs one crew (2 cards) for 1 progress and
2 gold; the hero roll is a d6 plus your crews there, so extra crews help.

**Fish [derived].** The cast is one die a turn: a haul appears only if the
face matches a found shoal without a haul or the pirate. With *f* such
shoals the chance is *f*/6; in the 3-4 seat Fish scenario only 5 of the 6
faces are ever in play. A haul fills both slots and is 1 progress at a dock.

**Spice [derived].** Befriending needs a crew that stays on the farm (once
per farm per player) and returns one sack: at most 6 sacks a player, i.e. at
most space 6 (3 VP) on the spice track, via all six farms. Each farm also
gives a perk (Swift +1 MP to every ship, Pirate Bonus, Fast Gold).

## 2. Opening

1. Setup (E-16.3): place the harbor settlement first on a marked east-coast
   corner, the settlement second on the best three-hex corner (only the
   settlement pays start cards, E-16.3 step 4).
2. Put the first ship where it is nearest to face-down hexes: the first
   reveal pays and starts the landing plan. The setup ship carries a settler.
3. Aim for numbers and variety on the island as in [01-base.md](01-base.md);
   the island is the only steady source of cards until the first landing.
4. Gold from the first reveals pays for the 2-gold exchange (2 gold = 1
   card) and for tribute.

## 3. Mid-game priorities

1. Keep two ships out, a third for fish or lairs (3 pieces total).
2. Land settlers on the best corner you can reach face-up: land hexes are
   scarce, rivals take them. A settler founds a settlement without a road.
3. Upgrade coastal settlements to harbor settlements: +1 VP for 4 cards, and
   it carries two more pieces. Do it when no landing is open.
4. Missions: join lairs others fill, take lairs alone where rivals' crews are
   far; deliver spice two sacks to a trip; send an empty ship to a haul the
   turn after it spawns.
5. Place your own pirate after a 7 where it robs the leader, scares off a haul
   a rival is about to take, and stays away from your ships.
6. Keep the hand under 8 at a 7 (gold is not discarded).

## 4. Endgame

- A lair resolves at the end of the active player's movement phase, so the
  third crew is the moment to choose: your third crew resolves it on your turn.
- The bonus tile goes to the first player to reach the highest space, so a
  second player at the same space does not take it.
- You win only on your own turn, in any phase, including the lair resolution
  (E-15). A rival who reaches the target on your turn only wins at the start
  of their next turn if they still hold it, so you can take a tile in between.
- Count mission spaces 1, 3, 6: the cheap points are there.

## 5. The scenarios

**Land Ho!** (`land_ho`, E-17, 8 VP). No pirate, no crews, no tracks; a 7
only discards. Each hidden region has 2 sea hexes and 6 land hexes. The race is landings:
harbor settlements, ships, settlers. The two settlers return to stock when they
found, so trips can chain. Upgrade early; 4 harbor settlements are 8 VP alone.

**Pirate Lairs** (`pirate_lairs`, E-18, 12 VP). Crews, pirate, 3 gold fields a
region, 6 lair tokens (numbers 3, 4, 5, 9, 10, 11 in our engine, E-24 item 12).
The lairs track (max 4 with the tile) plus at least 5 VP of buildings. Take
lairs early and alone; a captured lair is a 2-gold producer.

**Fish for Catan** (`fish_for_catan`, E-19, 15 VP). Adds the Council hex, shoals
and the fish track. Two parrot shoals of three, three goose. Cast first, then
move. The Council docks are the hex's top and bottom corners. Pirate Lairs
tracks remain.

**Spices for Catan** (`spices_for_catan`, E-20, 15 VP). No gold fields or lairs;
fish and spice tracks. Six farms; the Swift perk helps every ship, so befriend
that farm first **[derived]**. One crew stays on each farm, up to 6.

**Explorers & Pirates** (`explorers_and_pirates`, E-21, 17 VP). All three
missions. 17 VP means about 9 from tracks and tiles at best and 5+ from
buildings, so a player strong on one mission must also settle. The hidden
land (12 hexes) is small; lairs open 6 more.

## 6. What our bots do

All in `server/engine/bot_explorers.go` unless named.

- **Goals** (`botExplorersGoals`): a settler when
  `botLandingKnown` and the carrier has room; a crew while `botCrewHexes` is
  non-empty and fewer than 2 crews are afloat; a ship while the fleet is under
  2 (3 with fish or open crew hexes), at `shipSpotsExplorers()[0]`; a harbor
  settlement at `portSpots()[0]`. `weighedVoyage` (`bot_plan.go`)
  weighs these with the base builds: a settler by the best landing it could
  reach, a harbor settlement as a point, a crew and a ship as 0.8 of one.
- **Moves** (`botFleet`), in order for each ship: sell a card held three times
  when Fast Gold allows; cast for fish before any ship has moved; deliver fish,
  deliver spice, catch a haul, chase an opposing pirate (1 die), land a settler
  at the best `spotValue`, put a crew on a lair or farm, load a settler or a
  haul onto an empty ship or crews while a hex waits, take a crew back from a
  captured lair; then sail the ship toward its best target.
- **Targets** (values minus 20 per MP): settler to the best landing side
  (`worth x 10 - 15 x MP`), fish to a dock 600, sacks to a dock 480 + 60 each,
  an empty ship to a haul 450, crews to a lair 500, a loaded harbor 400, a
  face-down hex 300. Wool boosts a ship that is 1 or 2 MP short.
- **Pirate placement** (`botExplorersChoice`): per candidate hex, +10 per
  rival ship touching it, +`threat` for each rival ship on its edge, -20 per
  own ship; best wins. It ignores hand size, hauls and routes.
- **Setup** (`botPirateSetup`): best `spotValue` corner for the harbor and
  the settlement, a neutral piece on the corner best for the next seat, the
  road toward the best open corner, the ship nearest hidden hexes.
- **Land Ho!** has fixed starts. Bank trades and discards are the base
  game's. Gold buys the most-missing card (`botBuyToward`) when a goal is
  short; with Fishing on Catan it pays the pirate off (`FishPass`).

## 7. Ideas to test in the bots

Ordered by guessed gain; none measured unless it says so.

1. **Build harbor settlements before settlers when no landing beats 4
   cards per VP**, and value a harbor settlement as +1 VP plus carrying room,
   chosen by its coast (toward the hidden hexes), not `portSpots()[0]`.
2. **Lair play**: a crew is 2 cards for 1 progress and 2 gold, so join lairs
   others are filling; land the third crew yourself only when you hold the most
   crews there (hero roll is d6 + crews); stop feeding a track at space 6.
3. **Place ships and pirate by purpose**: picking `shipSpotsExplorers` by
   distance to hidden hexes was tried on 2026-12-26 with no gain; in `botExplorersChoice` add value for
   cards in the victim's hand, a haul on the hex, and rival routes.
4. **Spice**: befriend the Swift farm first, deliver two sacks per trip, stop
   after six sacks; sell cards only when it completes a 2-gold buy.
5. **Chase odds**: chase only when the pirate hurts (tribute on your route or
   a haul); with a pirate farm the odds double, plan crews to it.
6. **Fish**: cast only when a ship can reach the shoal the same turn; pay
   tribute rather than detour.
7. **Wool boost** at 1 wool per +2 MP only when it completes a landing or
   delivery that turn.
8. **Mission stops**: do not chase progress past spaces 1, 3, 6 unless it
   keeps the tile.
9. **Endgame**: when a rival is within 2 VP, deny the track they lead, or
   take the last lair.

## Results, 2026-12-26

The planner of [01-base.md](01-base.md) (`default`) against the fixed build
order the bots played before (`classic`), 4 seats, usual points, 200 games
each way, seed 300000. An even match is 25%; at 200 games an edge under about
8 can be luck.

| Scenario | Edge | New bots alone | Old bots alone | Turns a game | Verdict on the new bots |
|---|---|---|---|---|---|
| land_ho | +23.0 | 40.0% | 17.0% | 35 | clearly better |
| pirate_lairs | +29.5 | 44.5% | 15.0% | 56 | clearly better |
| fish_for_catan | +29.5 | 42.0% | 12.5% | 64 | clearly better |
| spices_for_catan | +40.0 | 45.5% | 5.5% | 68 | clearly better |
| explorers_and_pirates | +42.5 | 50.5% | 8.0% | 73 | clearly better |

The old bots always put the scenario's builds before the base ones. Weighing
them together is the likely reason for the size of the gain **[derived]**.
Starting ships and harbor settlements nearest the hidden hexes, in place of the
first spot listed, made no difference in Pirate Lairs (100 games each way).

## Sources

- Our rules: [../docs/spec/05-explorers-and-pirates.md](../docs/spec/05-explorers-and-pirates.md),
  including E-25 Engine status.
- Our code: `server/engine/bot_explorers.go`, `explorers.go`, `pirates.go`,
  `fish.go`, `spice.go`, `voyage.go`, `bot.go`, `bot_routes.go`.
- Searches for published Explorers & Pirates strategy returned rules and
  product pages only; the guide pages did not open, so none is cited.
