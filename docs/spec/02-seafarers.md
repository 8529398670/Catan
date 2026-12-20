# Seafarers

Rules spec for the Seafarers expansion (3-4 players) and the Seafarers 5-6
player extension, all scenarios, written in our own words for the engine.
Source: the 2025 Seafarers rulebook and the 2025 Seafarers 5-6 rulebook
(`local/rulebooks/02-seafarers/`, local only). The 2021 rules and
scenarios and the 2023 5-6 rules and scenarios were used for "Edition
differences" (S-11), for rulings the 2025 books shortened, and for data the
2025 transcriptions lack (wonder costs, S-2.3); each such use is marked.
Rulings from the publisher's FAQ (`local/rulebooks/08-faq/md/Seafarers-FAQ.md`)
are marked "(FAQ)".

This file builds on `01-base.md`. Base rules are cited by id (`B-5.1`) and are
not repeated; only changes and additions are listed. Rule ids (`S-3.2`) can be cited from code comments and tests.

Where a rulebook is silent or unclear, the text says so and gives the usual
reading, marked **Interpretation**. Open questions are collected in S-12.

## S-1 Glossary

| Term | Meaning |
|---|---|
| Sea hex | Water tile. Produces nothing, carries no number, cannot hold a building or road. Ships and the pirate live on or around it. |
| Frame | The border pieces around the board. Treated as sea for the pirate (S-5) and for harbor placement. |
| Gold field | Land hex that pays out a resource of the holder's choice (S-4.1). |
| Ship | Water-going counterpart of a road (S-6). Costs 1 wood + 1 wool, worth 0 VP. |
| Route | A connected chain of the player's own roads and/or ships. |
| Pirate | A second blocker piece that sits on sea hexes (S-5). In Pirate Islands it is a moving fleet instead (S-9.4). |
| Island | A group of land hexes connected by shared edges. Scenarios name them: main, home, small, unexplored, foreign. |
| Home island | In scenarios with free starting placement: an island holding at least one of the player's starting settlements. Differs per player. |
| Unexplored island/region | Any island (or marked land strip) where the player has no settlement yet and which a scenario pays a bonus for. |
| Bonus VP token | A VP token placed under the settlement that earned it (S-3.3). |
| Port (harbor) | As B-2.4, but supplied as loose tokens placed per scenario; some are drawn at random and placed face up. |
| Fog space | An empty board position that is filled by a hex drawn from a face-down stack during play (S-9.2). |
| Village | In Cloth for Catan: a number disc on a corner of a village island (S-9.3). |
| Fortress | In Pirate Islands: a settlement stacked on 3 lair tokens (S-9.4). |

Terminology: "ports" in 2025, "harbors" in older editions; "VP tokens" in 2025,
"Catan chits" before; "Longest Route" in 2025, "Longest Trade Route" before.

## S-2 Components and data

### S-2.1 Seafarers box contents (3-4 players)

| Item | Count |
|---|---|
| Land/sea hexes | 30: sea 19, hills 2, forest 1, pasture 1, fields 1, mountains 2, gold 2, desert 2 |
| Number discs | 10: one each of 2, 3, 4, 5, 6, 8, 9, 10, 11, 12 |
| Port tokens | 10: five 3:1, five 2:1 (one per resource) |
| Ships | 60 (15 per color, 4 colors) |
| VP tokens | 32 |
| Cloth tokens | 50 (two-sided) |
| Pirate lair tokens | 12 |
| Pirate | 1 |
| Frame pieces | 6 |
| Wonder markers | 4 (one per color) |
| Wonder tiles | 5: Great Wall, Great Bridge, Grand Monument, Grand Theater, Grand Castle |
| Great Wall markers / Great Bridge markers | 5 / 2 |
| Beachhead markers | 4 (one per color) |
| "X" markers | 4 |
| Player aids | 4 |

The scenarios also draw on the base box (remaining terrain, discs, cards,
pieces, robber, dice). Each scenario lists its own hex, disc and port totals
(S-8 to S-10); the disc totals combine the base and Seafarers sets. Gold has no
card type of its own: there are still only five resources.

### S-2.2 Seafarers 5-6 box contents

| Item | Count |
|---|---|
| Hexes | 10: sea 7, gold 2, desert 1 |
| Port token | 1 (2:1) |
| Ships | 30 (two more colors, 15 each) |
| Wonder markers, beachhead markers | 2 each |
| Wonder tiles | 2: Lighthouse, Great Library |
| Lighthouse markers | 2 |
| "X" markers | 4 more |
| VP tokens / cloth tokens / lair tokens | 16 / 20 / 6 |
| Paired-player markers | 2 (marked 1 and 2) |
| Frame pieces | 2 |
| Player aids | 2 |

A 5-6 game uses the number discs of the base game and its 5-6 extension (S-2.1
of this file does not apply to discs). The 5-6 scenarios use a 6 x 2:1 plus
5 x 3:1 port mix (the extra 2:1 is a second wool port) except where a scenario
below says otherwise.

### S-2.3 Costs and pieces

| Item | Cost | VP |
|---|---|---|
| Ship | 1 wood + 1 wool | 0 |
| All base items | as B-2.5 | as B-2.5 |
| Wonder level (Wonders scenario only) | 5 resources printed on the wonder tile; see the table below | see S-9.5 |

Wonder level costs. The 2025 transcription does not record the costs printed
on the tiles. The 2021 wonder cards (and the two extra 2023 5-6 cards) print
these per-level costs, which an engine should use until the 2025 tile costs
are checked (S-12):

| 2025 tile | 2021 card | Cost of each level |
|---|---|---|
| Great Wall | Great Wall | wood + 3 brick + wheat |
| Great Bridge | Great Bridge | 3 wood + wheat + wool |
| Grand Monument | Monument | 3 wheat + 2 ore |
| Grand Theater | Theater | wood + brick + 3 wool |
| Grand Castle | Cathedral | brick + wheat + 3 ore |
| Lighthouse (5-6) | none (2023 5-6 adds a second Great Bridge card) | unknown |
| Great Library (5-6) | none (2023 5-6 adds a second Cathedral card) | unknown |

The Grand Castle/Cathedral pairing rests on the identical requirement (1 city
and at least 6 VP); the other pairs share their names.

Per-player supply: 15 ships in addition to the base 15 roads, 5 settlements,
4 cities. A player with no ship left in stock cannot build one; moving a ship on the
board is still possible.

## S-3 Setup (all scenarios)

### S-3.1 Frame and board

1. Flip the base frame pieces to their plain-sea side (no printed coast or
   ports) and join them with the Seafarers frame pieces into the shape the
   scenario map shows.
2. Place hexes and number discs per the scenario. A scenario gives either a
   fixed layout (data below) or a variable setup (regions to fill at random,
   with constraints). The rulebook recommends the fixed layout for first play.
3. Place ports on the positions the scenario map marks. In the 2025 3-4
   player fixed setups of scenarios 1-4 each position shows a port type,
   so types are fixed. Scenarios 5-8 (3-4 players) and the 5-6 maps show
   blank "?" ports instead: shuffle the scenario's port tokens and lay them
   face up at random on those positions. The variable setups of scenarios
   1-4 also shuffle the types (S-8.1 to S-8.4). New World has no positions;
   players place ports themselves (S-9.6).
4. Place the robber and the pirate where the scenario says. Scenarios without a
   desert put the robber on a numbered hex (with disc 12) or leave it out of
   the game, as stated.

Layout tables in this file list land hexes row by row, top to bottom, each row
west to east, as `terrain+number`. They omit sea hexes and the half-hex
offsets between rows, so a faithful engine board needs the PDF maps. Terrain
codes: Hl hills, Fo forest, Pa pasture, Fi fields, Mo mountains, Go gold,
De desert, `~` sea, `?` empty fog space. A star after a hex marks the robber
start.

Port lists under each map give the port and the hex(es) it sits beside, as
read from the figures. They are approximate (the transcriptions say so) and
must be checked against the PDF before use as fixtures. "Random" means the
type is drawn at setup (step 3).

### S-3.2 Starting pieces

Use the base variable setup (B-3.2): turn order by roll, round 1 forward,
round 2 reverse, resources from the second settlement. Changes:

- A starting settlement that touches the coast may be paired with a ship
  instead of a road, on an empty sea edge next to it.
- Where the scenario restricts the starting island (main island, large island,
  home islands) the settlement must follow that restriction.
- Resources from the second settlement include gold: the player picks the
  resource (**Interpretation**; the rulebook only describes gold for rolled
  production).
- Scenarios with extra starting placement (Cloth for Catan, Pirate Islands)
  describe it in their own sections.

### S-3.3 Bonus VP tokens

Several scenarios pay bonus VP for the first settlement the player builds on
a region (small island, unexplored island or region). Rules common to all:

- The bonus is earned by building a settlement, not by upgrading or by road
  or ship contact.
- Once per region per player. Other players having settled there earlier does
  not matter.
- The tokens go under the settlement. They count toward the owner's VP like any
  other points, in addition to the settlement's own 1 VP. Upgrading the
  settlement to a city leaves the tokens in place.
- In scenarios with free starting placement (S-8.2, S-10.5), starting
  settlements fall on home islands, which pay nothing. Only islands that were
  not home islands for that player pay.

## S-4 Production changes

### S-4.1 Gold fields

When a gold hex's number is rolled and the hex is not blocked by the robber,
each building touching it earns its owner a free choice of resource: 1 card
per settlement, 2 per city, with the two cards of a city allowed to be
different types. Gold otherwise behaves as an ordinary producing hex.

**Interpretation:** the player chooses after the roll; the shortage rule
(B-4.1) applies to the types actually chosen, after all choices are made. The
rulebook does not discuss this combination. If several players choose, an
engine may resolve in turn order starting with the roller.

### S-4.2 Sea hexes and deserts

Sea hexes never produce. Deserts produce nothing, as before.

## S-5 Robber and pirate

### S-5.1 Activating

Two triggers exist: rolling a 7 (B-4.2, step 2) and playing a Knight (B-7.1).
In both, the player now chooses between moving the robber (as in the base game)
or moving the pirate. The discard step of a 7 is unchanged (B-4.2 step 1) and
happens first.

### S-5.2 Moving the pirate

- Destination: any sea hex, or the frame. The destination must differ from the
  pirate's current position (**Interpretation**: assumed to mirror the robber's
  rule in B-4.2).
- If the destination is a sea hex, the mover may pick one opponent who has at
  least one ship on any edge of that hex and take 1 random resource card
  from them. Several ships of one player still yield a single card. Moving to
  the frame steals nothing. If no opponent qualifies or the chosen opponent
  has no cards, no steal happens (**Interpretation**, as B-4.2).
- Buildings adjacent to the pirate's hex are irrelevant to the pirate; only
  ships matter. The robber keeps its base rules.
- The Friendly Robber variant (T-4.1) holds for the pirate too: it keeps off the
  ships of a protected player (FAQ).

### S-5.3 Effect on ships

- A ship may not be built on any edge of the hex the pirate occupies.
- A ship may not be moved onto such an edge or away from one.
- Ships already on an edge of that hex stay in place and still count (for
  Longest Route and for production-related connections).
- The pirate does not block hexes from producing; it only matters for ships.

## S-6 Ships

### S-6.1 Building

A ship goes on an empty edge that borders at least one sea hex (edges between
two sea hexes, and coastal edges between land and sea). Additional conditions:

1. No road and no other ship on that edge. A coastal edge holds a road or a
   ship, never both.
2. It must touch one of the player's own ships or buildings at a corner.
   Touching only a road is not enough.
3. It may not pass through a corner holding an opponent's building (the
   continuation rule of B-5.1, for ships).
4. Not on an edge of the pirate's hex (S-5.3).

**Interpretation:** an edge where a hex meets the frame is treated as a sea
edge, whether the hex is land or sea.

Branching is allowed. Costs and the supply limit: S-2.3.

### S-6.2 Roads and ships stay separate

A road and a ship that reach the same corner are not connected. They join only
if the player has a building at that corner. This governs both what a ship may
attach to (2 above) and what the Longest Route follows (S-7).

### S-6.3 Moving a ship

One ship per turn, in the action phase, in addition to any building. Conditions:

1. It was not built this turn.
2. It is open. A ship is open when one of its end corners holds none of the
   player's other ships or buildings (nor, with Cities & Knights, a knight of
   theirs), or when it is part of a loop as below.
3. It is not part of a continuous chain of the player's ships joining two of
   the player's buildings, even if an opponent's building now sits on that
   chain and cuts the connection. (Where several ships form such a line, none
   of them can move.)
4. Neither its old nor its new edge borders the pirate's hex.

**Loops** (FAQ). A chain that comes back on itself has no loose end, yet some of
its ships are open as long as it joins no more than one building (or knight) of
the player's:

- When the loop runs through that building, the two ships beside the building
  are open, and the rest are not.
- When the loop runs through no building, every ship of the loop is open. A ship
  that only ties the loop to a building is not.

Once one of them has been taken away, the ordinary test applies to what is left.
The same definition decides which roads are open (C-11.3.1).

Moving means picking the ship up and re-placing it on any edge that satisfies
S-6.1 as a fresh placement. A ship moved to a new location may immediately
trigger location effects (S-9.2, S-9.5).

### S-6.4 Road Building card

The card (B-7.3) lets the player place two free pieces, each independently a
road or a ship, including one of each. All normal placement rules apply.

### S-6.5 Knight card

Playing a Knight ends in S-5 (robber or pirate), with the effects of B-7.1
(the Knight stays face up for Largest Army). Pirate Islands changes the
Knight's use entirely (S-9.4).

## S-7 Longest Route

Replaces B-5.2. The award is the same (2 VP, 5 or more needed, strict
overtaking, same recomputation after a break). Changes:

- Route length counts roads and ships together, each as 1.
- A route may change between roads and ships only at a corner where the player
  has a settlement or city. Two chains meeting at an empty corner do not join.
- Opponent buildings cut a route as in B-5.2, whether the route is of roads or
  ships.
- Cloth for Catan removes the award (S-9.3).

**Interpretation:** the length is still the longest path using no edge twice;
a chain of ships and a chain of roads sharing an own building may form one
path through that building.

## S-8 Basic scenarios (1-4)

Every scenario section has the same shape: players, VP target, board data,
setup, special rules, special VP. Counts come from the 2025 rulebook.

Common rules for all scenarios: win by reaching the target VP at any time
during one's own turn. The target counts every VP source of that scenario.

### S-8.1 Scenario 1: Heading for New Shores

| | 3 players | 4 players |
|---|---|---|
| VP target | 14 | 14 |
| Bonus VP | 2 per small island (first settlement), S-3.3 | same |
| Hexes | sea 13, gold 2, Hl 4, Fo 3, Pa 5, Fi 4, Mo 4, De 0 (35) | sea 14, gold 2, Hl 5, Fo 5, Pa 5, Fi 5, Mo 5, De 1 (42) |
| Discs (2,3,4,5,6,8,9,10,11,12) | 1,2,3,3,2,3,2,3,2,1 (22) | 2,3,3,3,3,3,3,3,3,1 (27) |
| Ports | 5 x 2:1, 3 x 3:1 | 5 x 2:1, 4 x 3:1 |
| VP tokens | 18 | 24 |

Rules:

- Starting settlements and their road/ship go on the main island. Small
  islands are the dark-outlined groups on the map; every other land is the
  main island.
- Robber start: 3 players on the hills hex with disc 12 (a small island
  hex); 4 players on the desert. The pirate starts on the marked sea hex.
- Variable setup: shuffle the main-island hexes into the main island region,
  the ports onto its port positions, and the discs onto its land hexes
  (skipping the desert; no two red numbers adjacent); shuffle the remaining
  hexes and discs across the outlined small-island positions, again with no
  two red numbers adjacent. The robber goes on whichever hex got disc 12
  (3 players) or on the desert (4 players); the pirate on its marked hex.

Fixed layout, 3 players (main island rows; small islands listed after):

| Row | Main island | Small island hexes in the row |
|---|---|---|
| 1 | | Hl12* ; Go5 (NW island) |
| 2 | | Pa4, Mo9 (NE island) |
| 3 | Fi4, Pa6 | Fi3 (NE) |
| 4 | Pa2, Mo5, Fo10 | Go4 (NE) |
| 5 | Hl8, Pa10, Pa9, Fo8 | |
| 6 | Fi11, Mo3, Hl11 | Mo8 (SE island) |
| 7 | Fi6, Fo5 | Hl10 (SE) |

Pirate: sea east of Go4. Islands: NW {Hl12, Go5}, NE {Pa4, Mo9, Fi3, Go4}, SE
{Mo8, Hl10}.

Ports, 3 players (8): 2:1 wheat west of Fi4; 3:1 east of Pa6; 2:1 wool east
of Fo10/Fo8; 2:1 ore west of Hl8; 3:1 west of Fi11; 2:1 brick west of Fi6;
2:1 wood south of Fi6/Fo5; 3:1 east of Fo5.

Fixed layout, 4 players:

| Row | Main island | Small island hexes in the row |
|---|---|---|
| 1 | | Mo8, Pa11 (NW island); Go4 (NE island) |
| 2 | | Hl5, Mo2 (NE) |
| 3 | Pa5, Fo6, Mo4 | Fo9 (NE) |
| 4 | Fi12, Hl11, Fi3, Pa9 | Go10 (NE) |
| 5 | Hl6, Fo10, De*, Fi11, Fo5 | |
| 6 | Mo3, Pa4, Hl9, Pa8 | Hl3 (SE island) |
| 7 | Fi8, Fo2, Mo10 | Fi6 (SE) |

Pirate: sea east of Go10. Islands: NW {Mo8, Pa11}, NE {Go4, Hl5, Mo2, Fo9,
Go10}, SE {Hl3, Fi6}.

Ports, 4 players (9): 3:1 west of Pa5; 2:1 ore on the north coast by
Fo6/Mo4; 3:1 north-east of Mo4; 2:1 wool west of Fi12; 2:1 brick west of
Mo3; 3:1 west of Fi8; 2:1 wood south of Fo2; 3:1 east of Mo10; 2:1 wheat east
of Pa8/Fo5.

### S-8.2 Scenario 2: The Four Islands

| | 3 players | 4 players |
|---|---|---|
| VP target | 13 | 13 |
| Bonus VP | 2 per unexplored island | same |
| Hexes | sea 15, Hl 4, Fo 4, Pa 4, Fi 4, Mo 4 (35) | sea 12, Hl 4, Fo 5, Pa 5, Fi 5, Mo 4 (35) |
| Discs | 1,2,2,3,2,2,3,2,2,1 (20) | 1,2,3,3,2,2,3,3,3,1 (23) |
| Ports | 5 x 2:1, 4 x 3:1 | 5 x 2:1, 4 x 3:1 |
| VP tokens | 18 | 24 |

Rules:

- Each player's starting settlements go on one island or two different
  islands; those are the player's home islands. Home islands differ per
  player. All other islands are unexplored for that player.
- Robber starts on the hex with disc 12; the pirate on the marked sea hex.
- Variable setup: keep the sea hexes and the four island outlines, shuffle
  terrain and discs inside them, avoiding low numbers (2, 3, 11, 12) on
  forest and pasture. Ports may be shuffled across the fixed port positions.
  The robber goes on whichever hex got disc 12.
- Bonus limit: a player with one home island can earn at most 6 bonus VP
  (three other islands), with two home islands at most 4 (2021 rules p.11,
  same rule).

Fixed layout, 3 players (row 4 is all sea):

| Row | West part | East part |
|---|---|---|
| 1 | | Fi4, Pa3 (NE) |
| 2 | Mo4, Fo9 (NW) | Fi9, Hl5 (NE) |
| 3 | Pa6, Mo10 (NW) | Fo8, Hl11 (NE) |
| 4 | | |
| 5 | Fi11, Mo8, Fo3 (SW) | Hl10, Hl6 (SE) |
| 6 | Fo5, Pa9 (SW) | Mo2, Fi5 (SE) |
| 7 | Pa12* (SW) | |

Islands: NW {Mo4, Fo9, Pa6, Mo10}; NE {Fi4, Pa3, Fi9, Hl5, Fo8, Hl11}; SW
{Fi11, Mo8, Fo3, Fo5, Pa9, Pa12}; SE {Hl10, Hl6, Mo2, Fi5}. Pirate: sea at
the bottom of the frame, below the SW island, left of centre.

Ports, 3 players (9): 3:1 west of Pa6; 2:1 ore south-east of Mo10; 3:1
north-east of Hl5; 2:1 brick south of Fo8; 2:1 wood north of Mo8; 3:1 west of
Fo5; 3:1 north-west of Mo2; 2:1 wool south-east of Pa9/Pa12; 2:1 wheat east
of Hl6.

Fixed layout, 4 players:

| Row | West part | East part |
|---|---|---|
| 1 | Pa8 (NW) | Fo9, Fo11 (NC) |
| 2 | Hl10 (NW) | Mo3, Fi12*, Pa5 (NC) |
| 3 | Fi5, Fo3 (NW) | Hl5, Mo10 (NC) |
| 4 | | Fo6 (NC) |
| 5 | Hl4, Pa9 (SW) | Fo9, Pa11 (SE) |
| 6 | Fi6, Mo4, Hl2 (SW) | Mo8 (SE) |
| 7 | Pa10, Fi11 (SW) | Fi4 (SE) |

Islands: NW {Pa8, Hl10, Fi5, Fo3}; north-centre {Fo9, Fo11, Mo3, Fi12, Pa5,
Hl5, Mo10, Fo6}; SW {Hl4, Pa9, Fi6, Mo4, Hl2, Pa10, Fi11}; SE {Fo9, Pa11,
Mo8, Fi4}. Pirate: sea at the bottom of the frame, in the gap between the two
southern islands (just east of Fi11).

Ports, 4 players (9): 2:1 wheat west of Hl10; 3:1 south-west of Fo3/Fi5; 3:1
west of Fo6; 2:1 wood east of Mo10; 2:1 ore north-west of Pa11; 3:1 east of
Mo8; 2:1 brick west of Hl4/Fi6; 3:1 north-east of Mo4/Pa9; 2:1 wool west of
Pa10.

### S-8.3 Scenario 3: The Fog Islands

| | 3 players | 4 players |
|---|---|---|
| VP target | 12 | 12 |
| Bonus VP | none | none |
| Face-up hexes | sea 16, Hl 2, Fo 4, Pa 4, Fi 2, Mo 2 (30) | sea 13, Hl 3, Fo 4, Pa 4, Fi 3, Mo 3 (30) |
| Face-down hexes | sea 2, gold 2, Hl 2, Fo 1, Pa 1, Fi 2, Mo 2 (12) | same |
| Face-up discs (2..12) | 0,1,1,2,2,2,2,1,2,1 (14) | 1,2,2,2,2,2,2,2,1,1 (17) |
| Face-down discs | 0,2,1,1,1,1,1,1,1,1 (10) | 0,1,1,1,1,1,1,1,2,1 (10) |
| Ports | 5 x 2:1, 3 x 3:1 | 5 x 2:1, 4 x 3:1 |

Rules:

- 12 board positions are left empty (the fog). The face-down hexes are
  shuffled into one stack and the face-down discs into another.
- Start: settlements on either island, same or different (no home/foreign
  distinction needed because there is no bonus).
- Discovery procedure: S-9.2.
- Variable setup: keep the sea hexes and the two island outlines and shuffle
  the face-up land hexes and discs inside them; here red numbers may end up
  adjacent. Port positions stay fixed but their types may be shuffled. The
  robber goes on whichever hex got disc 12.
- Robber on the hex with disc 12; pirate on the marked sea hex.

Fixed layout, 3 players (`?` = fog space; the fog is a diagonal band from
upper left to lower right between the islands):

| Row | West island | Fog | East island |
|---|---|---|---|
| 1 | | ?, ? | Hl6, Fo11 |
| 2 | | ?, ?, ? | Fo5, Fi3 |
| 3 | | ? | Pa8, Pa9 |
| 4 | Fo6, Pa5 | ? | Mo4 |
| 5 | Hl11, Fo9 | ? | |
| 6 | Mo8, Fi10 | ?, ? | |
| 7 | Pa12* | ?, ? | |

Pirate: the sea hex east of row 7's last fog space (lower right).

Ports, 3 players (8): 3:1 north-west of Hl6; 2:1 wool east of Fo11; 2:1
wheat east of Pa8/Pa9; 3:1 east of Mo4; 2:1 ore west of Fo6; 2:1 wood west of
Hl11; 3:1 west of Pa12; 2:1 brick east of Fi10 (south-east of Mo8).

Fixed layout, 4 players:

| Row | West island | Fog | East island |
|---|---|---|---|
| 1 | | ? | Hl4, Fi10, Mo3 |
| 2 | | ?, ? | Pa9, Fo6, Hl12* |
| 3 | | ? | Pa10, Mo8 |
| 4 | Mo3 | ?, ? | Fi11 |
| 5 | Fi6, Fo4 | ?, ? | Fo5 |
| 6 | Hl9, Pa8 | ?, ? | |
| 7 | Pa2, Fo5 | ?, ? | |

Pirate: sea at the bottom, below the last fog pair in row 7, right of centre.

Ports, 4 players (9): 2:1 wool on the north coast by Hl4/Fi10; 2:1 wheat on
the north coast by Mo3 (row 1); 3:1 east of Mo3 (row 1); 2:1 brick east of
Hl12/Mo8; 3:1 east of Fi11/Fo5; 2:1 wood west of Mo3 (row 4); 2:1 ore west of
Fi6/Hl9; 3:1 west of Pa2; 3:1 south-west of Pa2/Fo5.

### S-8.4 Scenario 4: Through the Desert

| | 3 players | 4 players |
|---|---|---|
| VP target | 14 | 14 |
| Bonus VP | 2 per unexplored region | same |
| Hexes | sea 10, gold 2, Hl 3, Fo 5, Pa 4, Fi 4, Mo 4, De 3 (35) | sea 12, gold 2, Hl 5, Fo 5, Pa 5, Fi 5, Mo 5, De 3 (42) |
| Discs | 1,2,3,3,3,3,3,2,1,1 (22) | 1,3,3,3,3,3,3,3,3,2 (27) |
| Ports | 5 x 2:1, 3 x 3:1 | 5 x 2:1, 4 x 3:1 |
| VP tokens | 24 | 32 |

Rules:

- Three deserts split the big island into a main island (south and east) and a
  short strip along the north-west. Starting settlements must be on the main
  island. In the tables below the columns group hexes by region, not by
  position: in rows 1-3 the strip hex lies west of the desert, and the
  small-island hexes lie east of the main island.
- Unexplored regions: the strip (3 hexes) and each small island, four regions
  in either layout (strip, NE island, E island, SE island). Each pays the bonus
  once per player, so at most 8 bonus VP are available to one player.
- Robber starts on the middle desert; the pirate on the marked sea hex at the
  top, above the row 1 desert.
- Variable setup: place the three deserts; shuffle main-island hexes, discs
  and ports into the main-island area; shuffle the remaining hexes and discs
  into the unexplored positions. No adjacent red numbers, and no red number
  on gold. Robber and pirate as in the fixed setup.

Fixed layout, 3 players:

| Row | Main island / deserts | Unexplored regions |
|---|---|---|
| 1 | De | Go4 (strip); Mo8 (NE island) |
| 2 | De*, Fo4 | Fo3 (strip); Pa12 (NE island) |
| 3 | De, Hl5, Pa6 | Fi6 (strip) |
| 4 | Mo3, Fo10 | Go5 (E island) |
| 5 | Fo11, Hl6, Fi2, Hl9 | |
| 6 | Mo10, Fi9, Fo8 | Fi9 (SE island) |
| 7 | Pa8, Pa4 | Mo5 (SE island) |

Ports, 3 players (8): 2:1 wood north-east of Fo4; 3:1 east of Fo10; 3:1
east of Hl9; 2:1 wheat west of Mo3; 2:1 wool west of Mo10; 2:1 ore west of
Pa8; 2:1 brick south of Pa8/Pa4; 3:1 east of Pa4.

Fixed layout, 4 players:

| Row | Main island / deserts | Unexplored regions |
|---|---|---|
| 1 | De, Fo5 | Go10 (strip); Mo9 (NE island) |
| 2 | De*, Hl3, Pa6 | Mo11 (strip); Fi4 (NE island) |
| 3 | De, Mo8, Fi10, Fo4 | Fi8 (strip); Hl2 (NE island) |
| 4 | Fo10, Hl11, Pa9 | |
| 5 | Hl12, Hl6, Fi5, Fo8 | Go5, Pa3 (E island) |
| 6 | Pa3, Pa11, Mo4 | |
| 7 | Fo9 | Mo6, Fi12 (SE island) |

Ports, 4 players (9): 2:1 brick east of Fo5; 3:1 north-east of Pa6/Fo4; 3:1
east of Pa9; 2:1 wool west of Fo10; 3:1 east of Fo8; 2:1 wheat west of Pa3
(row 6); 2:1 ore south-west of Pa11 (west of Fo9); 2:1 wood east of Fo9; 3:1
south-west of Fo9.

## S-9 Advanced scenarios (5-8) and New World

### S-9.1 Scenario 5: The Forgotten Tribe

| | 3-4 players (same board) |
|---|---|
| VP target | 13 |
| Hexes | sea 19, gold 2, Hl 5, Fo 5, Pa 5, Fi 5, Mo 5, De 3 (49) |
| Discs | 1,2,2,2,2,2,2,2,2,1 (18) |
| Ports | 5 x 2:1, 1 x 3:1 (6, all placed on the map as pickups) |
| VP tokens | 8 |

Setup:

- Starting settlements go on the large central island.
- Place the 8 VP tokens, the 6 ports (random, face up), and the 4 top cards
  of the development deck (face down, unseen) on the marked coastal edges
  around the outer strips and islets.
- Robber on any desert; pirate on the marked sea hex.

Special rules:

- Settlements may be built only on hexes that carry a number disc. This rules
  out deserts and the unnumbered strip and islet hexes. On this map sea
  separates every unnumbered hex from the large island, so each corner
  touches either numbered hexes only or unnumbered hexes only (plus sea); in
  practice settlements stay on the large island.
- The robber may only be sent to numbered hexes, by a 7 or a Knight alike.
  Deserts carry no number, so once moved off its starting desert it never
  returns there; in practice it stays on the large island.
- When a player builds or moves a ship onto an edge holding an item, the player
  takes it:
  - VP token: kept face up, 1 VP each.
  - Development card: treated as bought this turn (playable from the next
    turn; a Victory Point card may be revealed at once if it wins). The usual
    one-card-per-turn limit applies (2021 rules p.20).
  - Port: kept and put face up on an edge next to one of the player's own coastal
    settlements, with at least one edge between any two ports. If no valid
    spot exists yet, the player holds the port aside until one does. A placed
    port works at once, including in the turn it was taken.
- A port token is placed on the edge of a coastal settlement, not on one of its
  corners (**Interpretation**: one port covers one coastal edge, whose two
  corners give the rate).

Fixed layout: a large island of three rows plus unnumbered strips and islets.
Large island (18 numbered hexes; the three at the east end of rows 3, 4, 5 are
the "restricted" group):

| Row | Hexes |
|---|---|
| 3 | Fi6, Fo9, Mo11, Hl5, Fo6, Mo4 (restricted: Mo4) |
| 4 (offset half a hex) | Pa10, Hl8, Pa4, Fi12, Fo5, Pa2 (restricted: Pa2) |
| 5 | Fo11, Fi9, Mo3, Pa8, Hl10, Fi3 (restricted: Fi3) |

Unnumbered land, west to east: north strip (row 1) Go, Mo, ~ (pirate), De,
Mo, Fi; south strip (row 7) De, Hl, ~, Hl, De*, Go. Rows 2 and 6 are sea.
East of the large island, across sea, lie two single-hex islets: a pasture
(row 3) and a forest (row 5). Robber starts on the south strip's right-hand
desert in the fixed layout.

Pickups (approximate positions):

| Item | Positions |
|---|---|
| Development cards (4) | at the far west and far east ends of row 1 and of row 7 |
| VP tokens (8) | row 1: north edges of Go, De and Fi (3); one on each islet (2); row 7: by the west De, by the south-west corner of the east Hl, and by Go (3) |
| Ports (6, random face up) | north-west of the row 1 Go; north-west of the row 1 De; the pasture islet's north-east; the forest islet's south-east; the row 7 west De's south-west; the row 7 east Hl's south-east |

Variable setup: shuffle the large island's hexes and discs freely; none of the
three restricted hexes may take 5, 6, 8 or 9.

### S-9.2 Fog discovery (Fog Islands)

Applies in scenario 3 (S-8.3), including the starting placement round.

1. When a player places a road or ship so that one of its end corners touches
   an empty fog space, that space is discovered.
2. Turn the top face-down hex over and put it into the empty space.
3. A land hex gets a disc drawn at random from the face-down disc stack, and
   the discoverer takes 1 resource card of the hex's type. A sea hex gets no
   disc and no reward. A desert (5-6 version only) gets no disc and gives
   nothing.
4. Discovery does not need a building and does not change who owns the hex.

**Interpretation:** every empty space touching either end corner of the new
piece is discovered, one after another, each paying its own reward. Moving a
ship counts as placing it. A gold hex's reward is a card of the discoverer's
choice. The rulebook says nothing about the case in which the face-down stack
or disc stack runs out; with the counts given they cannot.

### S-9.3 Scenario 6: Cloth for Catan

| | 3-4 players |
|---|---|
| VP target | 14, or village exhaustion (below) |
| Hexes | sea 18, gold 2, Hl 3, Fo 4, Pa 4, Fi 5, Mo 4, De 2 (42) |
| Discs | 2,3,3,3,3,3,3,3,3,2 (28, of which 8 are the villages) |
| Ports | 5 x 2:1, 4 x 3:1 |
| Cloth tokens | 50 (5 beside each village, 10 as general supply) |

Setup:

- Two large islands (north and south, 10 land hexes each) and four one-hex
  village islands between them. Each village island hex is a gold or desert hex
  with two village discs, one on a corner above the hex and one below it.
- Village discs: 11 and 8 (gold), 10 and 9 (desert), 4 and 5 (desert), 6 and 3
  (gold). Place 5 cloth tokens by each village; the remaining 10 form the
  general supply.
- Starting settlements: on either large island (one or both). Each player places
  three settlements. Settlements 1 and 2 follow B-3.2 steps 2-3 but with no
  resources paid. The third settlement plus road/ship is placed in a single
  round starting with the first player and going clockwise; starting
  resources are given for this third settlement.
- The Longest Route award is out of play for the whole game.
- Robber: on one of the two large-island hexes with disc 12 (players choose
  which). Pirate: sea hex east of the east village island.

Fixed layout:

| Row | Hexes |
|---|---|
| 1 | Fo4, Pa6, Hl5, Pa11, Fi8 (north island) |
| 2 | Fi3, Fo12 (north); Fo3, Mo9 (north) |
| 3 | Fi12* (north); Go (village island, discs 11, 8) |
| 4 | De (village, 10, 9); De (village, 4, 5) |
| 5 | Go (village, 6, 3); Mo2 (south island) |
| 6 | Hl9, Fi2 (south); Pa11, Mo4 (south) |
| 7 | Pa10, Fo6, Mo5, Fi10, Hl8 (south) |

Each row also holds sea between its parts. Village islands: Go (11, 8) in the
centre of row 3; De (10, 9) west of centre and De (4, 5) east of centre in
row 4; Go (6, 3) in the centre of row 5. For each village island the first
disc sits on the corner above the hex, the second on the corner below it.
Village-island rows are approximate in the transcription. The 2021 map (same
hexes and discs, drawn rotated) puts the two discs on opposite corners of
each village hex.

Ports (9, random face up): north-west of Fo4/Pa6; west of Fi3; north of
Pa11 (row 1); east of Mo9; west of Hl9; south of Pa10/Fo6; east of Mo2;
south-east of Mo4/Hl8; south of Fi10/Hl8.

Special rules:

- Settlements cannot be built on the village islands. The robber cannot be
  moved to them.
- Trade relation: a player gets one with a village the moment the player has a
  route (own ships, joined to one of the player's buildings) that reaches the
  village's corner. At that moment the player takes 1 cloth token from the
  village's stock (none if the stock is empty; the general supply is not
  used here, **Interpretation**). The 2025 text says "route"; the 2021 text
  says shipping route. Roads cannot reach a village anyway: a village island
  is a single hex with no buildings, so no road could connect there.
- Production: when a village's number is rolled, each player with a relation to
  it takes 1 cloth token from that village's stock. If the stock is too small
  for everyone, the shortfall is taken from the general supply. A village whose
  stock is empty produces nothing at all, and the general supply is not used.
- A connection that links a building to a village is closed: none of its ships
  may be moved. The player may still add ships to it or branch off it, and may
  move those added ships under S-6.3.
- Cloth is worth 1 VP per pair; an odd token is worth nothing.
- Pirate: a player cannot move it until that player has at least one village
  relation. When moving it, the player may take either 1 random resource card
  or 1 cloth token from one opponent with a ship on an edge of the pirate's new
  hex.
- Ending: the game ends immediately when a player has 14 VP during their own
  turn. It also ends at the close of any turn in which at least 5 villages have
  an empty cloth stock; then the player with most VP wins, ties broken by
  cloth token count. A tie in both is not resolved by the rulebook (S-12).
- Variable setup: keep the frame, sea, village islands, village discs and
  cloth stocks; shuffle the large-island hexes and discs over the large-island
  positions and the ports over the port positions.

**Interpretation:** "cloth token" in the trade-relation stock and the player's
own pile are tracked separately; cloth is not a resource card, cannot be
discarded on a 7, traded, or stolen by anything except the pirate move above.

### S-9.4 Scenario 7: The Pirate Islands

| | 3-4 players |
|---|---|
| VP target | 10 and own fortress captured |
| Hexes | sea 19, gold 2, Hl 5, Fo 5, Pa 5, Fi 5, Mo 5, De 3 (49) |
| Discs | 1,2,3,3,3,3,3,3,2,1 (24); six hexes carry no disc |
| Ports | 5 x 2:1, 3 x 3:1 |
| Lair tokens | 9 (3 players), 12 (4 players) |

Setup:

- The main island lies to the east (17 hexes); small islands to the west.
  Each player starts with one settlement and one ship already placed on the main
  island's west coast, then places two further starting settlements with
  road/ship on the main island as usual, so each player begins with 3
  settlements. The ordinary Longest Route and Largest Army awards are removed.
- Four fortress sites (3-player game: three) on the west islands. A fortress is
  1 settlement of the player's color on 3 lair tokens. It produces nothing
  until captured, and it gives its color no VP until then
  (**Interpretation**: it becomes the player's settlement only on capture,
  rule 8). Each color also has a beachhead marker on a coastal corner of the
  west islands, on the way to its fortress (the 2021 book calls it the
  intersection marked with the player's circle). In a 3-player game the
  white fortress, beachhead and pre-placed pieces are left out.
- Development deck: 3 players, remove the Victory Point cards; 4 players, keep
  them but treat them as Knights.
- No robber; the pirate is the fleet.
- Ports: 8, random, on the main island coast.

Piece positions (approximate, from the figure):

| Color | Fortress | Beachhead | Pre-placed settlement and ship |
|---|---|---|---|
| Red | north-east corner of Go11 (row 1) | north-east of Mo6 (row 1) | between Fi4 and Mo9 (rows 1-2) |
| White (4 players only) | east of Fi4 (row 3) | north of Mo8 (row 4) | between Fo3 and Fi6 (rows 3-4) |
| Blue | east of Fi10 (row 5) | south of Mo8 (row 4) | between Fi6 and Pa11 (rows 4-5) |
| Orange | south-east of Go3 (row 7) | south-east of Mo6 (row 7) | west of Fi10 and Mo5 (rows 6-7) |

The pirate fleet starts on the sea hex at the south end of the central
channel, west of Fi10 (row 7).

Ports (8, random face up): north-west of Fi4; north of Hl5; east of Hl5;
east of Fo10; east of Pa12; south-east of Pa9; east of Fo2; south of
Hl4/Fi10.

Fixed layout (6 hexes carry no disc: the three deserts, the central pasture, and
the two western hills):

| Row | West islands | Centre | Main island |
|---|---|---|---|
| 1 | Go11, Mo6 | ~ | Fi4, Hl5 |
| 2 | Hl | De | Mo9, Fo10 |
| 3 | Fi4 | De | Fo3, Pa8, Fo5 |
| 4 | Mo8 | ~ | Fi6, Hl9, Pa12 |
| 5 | Fi10 | De | Pa11, Fo8, Pa9 |
| 6 | Hl | Pa | Mo5, Fo2 |
| 7 | Go3, Mo6 | ~ | Fi10, Hl4 |

Special rules:

1. **Pirate fleet move.** On every roll, immediately after the dice are
   thrown and before production or 7-resolution, move the pirate along its fixed
   clockwise loop of sea hexes, advancing as many hexes as the smaller die shows. On
   doubles, use that common value. The loop circles the central desert and
   pasture hexes, running through the sea channel that separates the western
   islands from the main island. The 2021 map draws it as 14 arrows (so
   **Interpretation**: a 14-hex loop); the exact hexes must be taken from the
   PDF (S-12).
2. **Attack.** If the fleet stops on a hex that touches one of a player's
   buildings, that player is attacked at once, again before production or the 7.
   The die value used for movement is the pirate's strength. The player's
   strength is the number of warships they have. Pirate stronger: the player
   discards 1 random resource card plus 1 more random card per city owned.
   Player stronger: the player picks any 1 resource from the supply.
   Equal: nothing. **Interpretation:** every player with at least one
   building on a corner of the fleet's hex is attacked, once each, however
   many buildings they have there; the order does not matter.
3. **Rolling a 7.** Discard step as usual, then the roller takes 1 random card from
   any other player (no building or ship condition).
4. **Ships.** A player may build one line of ships only: no branching. It starts
   at one of the player's coastal buildings on the main island, passes the
   player's beachhead marker, and ends at the fortress of the player's color.
   It must follow a shortest path (no detours to obstruct others) and may not
   continue past the fortress (2021 rules p.24). Other ship routes around the
   main island are allowed. A ship that is not a warship is stood upright.
5. **Beachhead settlement.** Once the line reaches the beachhead marker, the
   player may pay for a settlement there. Only one (it may be upgraded to a
   city). No other settlement may be built on the pirate islands
   (**Interpretation**: the rulebook allows normal building on the main
   island only and names the beachhead as the one exception). Per the 2021
   book this settlement also exposes the player to fleet attacks on the west
   side of the loop.
6. **Warships.** Knight cards have no other use. When the player reveals a Knight (or,
   with 4 players, a Victory Point card), the ship of that player's line
   nearest to the line's starting building becomes a warship (turn it on its
   side) and the card leaves the game.
7. **Attacking a fortress.** At the end of each of the player's action phases
   in which the line touches the fortress of the player's color, the player
   attacks: roll one die (the fortress strength). If warships in the line
   exceed it, remove one lair token. If fewer, remove the 2 ships nearest the
   fortress. If equal, remove the 1 ship nearest the fortress. The turn then
   ends, so there is at most one attack per turn. After a loss the line must
   be rebuilt to the fortress before the next attack. Whether the attack is
   compulsory is an open point (S-12); this spec follows 2025 (compulsory).
8. **Capture.** When all 3 lair tokens are gone, the fortress becomes the
   player's settlement: 1 VP, produces, can be upgraded. When every fortress
   has been captured, the pirate is taken off the board.
9. **Win.** Own fortress captured and at least 10 VP, at any time in one's turn.

No variable setup is recommended.

### S-9.5 Scenario 8: The Wonders of Catan

| | 3-4 players |
|---|---|
| VP target | Complete a wonder, or 10 VP and the highest completed wonder level |
| Bonus VP | 1 per small island (S-3.3) |
| Hexes | sea 19, gold 2, Hl 5, Fo 5, Pa 5, Fi 5, Mo 5, De 3 (49) |
| Discs | 2,3,3,3,3,3,3,3,3,1 (27) |
| Ports | 5 x 2:1, 4 x 3:1 |
| Markers | Great Wall 5, Great Bridge 2, "X" 4, one wonder marker per player |
| VP tokens | 8 |

Setup:

- Starting settlements go on the large main island but not on a corner that has
  a Great Wall or Great Bridge marker, or on an "X" corner beside a Great
  Bridge marker. (**Interpretation**: the ban is for the starting round only;
  the rulebook states it under setup.)
- Wonder tiles go beside the board. Each player takes the wonder marker of their
  color. No pirate in this scenario. The robber starts on a desert.
- Variable setup: shuffle the main-island hexes, discs and ports in the outlined
  area; the two land hexes next to the deserts must not get 6 or 8.

Fixed layout:

| Row | Hexes |
|---|---|
| 1 | Go8, Hl2 (NW islet); Mo10 (main) |
| 2 | Fo11 (main); De (N desert) |
| 3 | Mo12, Fi6, Hl11, Fi10, Pa3, Fo9 (main); De* (middle desert) |
| 4 | Mo3, Fi4, Mo6, Pa5, Hl4 (main); De (S desert) |
| 5 | Hl8, Pa9 (main); Hl10 (main); Go6 (SE islet) |
| 6 | Fo3, Fo8, Fi9 (main); Fo4 (SE islet) |
| 7 | Mo5, Pa11, Pa2 (main); Fi5 (SE islet) |

Small islands: NW {Go8, Hl2}; SE {Go6, Fo4, Fi5}. The three deserts sit along
the east edge of the main island, outside its outline; Mo10 (row 1) and Hl10
(row 5) belong to the main island. Each row also holds sea between its parts
(row 1 between Hl2 and Mo10, row 5 between Pa9 and Hl10).

Markers (approximate positions, from the figure):

- Great Wall (5): on corners along the west side of the desert group, from
  the east side of Fo9 past the north and south deserts to beside Hl4.
- Great Bridge (2): in the sea gap at the south-west of the main island, one
  just east of Fo3 and one just west of Pa11.
- "X" (4): beside the bridge markers, at north-east of Fo3, south-west of
  Fo3, north-west of Fo8/Pa11 and south-west of Pa11.

Ports (9, random face up): north-east of Mo12/Fi6; west of Mo3; west of Hl8;
south-west of Mo6/Fi4; north-west of Fi10 (west of Fo11); north-east of
Fo11; north-east of Fi9 (east of Hl10); south-east of Fi9; south of
Pa11/Pa2.

**Wonder tiles and requirements:**

| Wonder | Requirement to claim |
|---|---|
| Great Wall | a building on a corner with a Great Wall marker |
| Great Bridge | a building on a corner with a Great Bridge marker |
| Grand Monument | a city on a port, plus a route of 5 or more roads/ships |
| Grand Theater | 2 cities |
| Grand Castle | 1 city and at least 6 VP |
| Lighthouse (5-6) | a building on a corner with a Lighthouse marker |
| Great Library (5-6) | 2 cities |

Procedure:

1. A player who meets a wonder's requirement may claim it by taking the tile.
   Nobody else may then build that wonder. A player may claim only one wonder
   in the game.
2. To begin, pay the starting cost printed on the tile; put the player's wonder
   marker on level 1.
3. There are 4 levels. Each level costs the same 5 resources. As many levels as
   the player can afford may be built in one turn; the marker advances one level
   per payment.
4. Completing level 4 completes the wonder.

Win during your own turn: complete your wonder, or hold at least 10 VP while
your completed level is strictly higher than every other player's
(**Interpretation**: "higher than any other player").

**Interpretation:** the starting payment is the level 1 payment, so a wonder
takes four payments in all and a claimed but unpaid wonder is at level 0
(S-12). "Route of 5 or more" is satisfied by the player's longest route
length as in S-7 (the 2021 card asked for 5 consecutive unbranched roads or
ships, which the S-7 longest path also measures). Wonder costs: S-2.3.

### S-9.6 New World variant

Free-play setup that follows scenario 9 of older printings.

| | 3-4 players | 5-6 players |
|---|---|---|
| VP target | 12 | 12 (**Interpretation**, not restated) |
| Bonus VP | 1 per unexplored island | same |
| Frame | 42 positions in rows 5,6,7,6,7,6,5 | 63 positions in rows 8,9,10,9,10,9,8 |
| Hexes | sea 19, Hl 4, Fo 5, Pa 5, Fi 5, Mo 4 (42) | sea 21, gold 4, Hl 7, Fo 7, Pa 7, Fi 7, Mo 7, De 3 (63) |
| Discs | 1,3,3,3,2,2,3,3,2,1 (23) | 2,3,4,5,5,5,5,4,4,2 (39) |
| Ports | 5 x 2:1, 5 x 3:1 | 6 x 2:1, 5 x 3:1 |
| VP tokens | 16 | 30 |

Setup:

1. Shuffle all hexes and lay them face up inside the frame. The group may agree
   to swap hexes to change island count or size.
2. Shuffle discs and place one on each land hex. If two red numbers (6, 8)
   touch, swap one with a neighbouring non-red hex's disc until none touch.
   (The 3-4 text recommends the separation; the 5-6 text only says to proceed as
   in Seafarers.) Gold should not carry red numbers.
3. Players alternate drawing a port at random and laying it face up on a
   coastline edge (land against sea, or land against frame). Every new port
   keeps at least one empty edge between itself and any other port.
4. Robber and pirate start on the frame at the marked spots (3-4: pirate west
   beside row 4, robber east beside row 4; 5-6: pirate west beside row 4,
   robber east beside row 5). Each enters the board the first time it is
   moved (2021 rules p.30); until then neither blocks or robs anything.
5. Starting placement follows S-8.2: home islands and unexplored islands.
6. Hex mix and counts may be freely changed by agreement.

## S-10 Five and six players

### S-10.1 Components and board

Use the base 5-6 extension (B-9) together with this chapter. Frame, hexes and
discs come from the base, the Seafarers box and the 5-6 box. Seafarers' own
number discs are not used. The 5-6 scenarios are listed in S-10.3.

### S-10.2 Turn structure

Paired turns exactly as B-9.1:

- Player 1 plays a full Seafarers turn (production, then action). If the player
  meets the scenario's win condition, the game ends before player 2 acts.
- If not, player 2 (three seats to the left of player 1) takes an action phase
  with no player-to-player trade (trading with the supply and ports is fine).
  Building, moving one ship, and playing one development card are allowed.
- Player 2 may win by meeting the win condition in that phase.
- Then both markers move one seat left.
- A development card bought as one role may be played in the other role.

(Older 5-6 printings use a special building phase instead; see S-11.)

### S-10.3 Scenario list for 5-6

The scenarios use the Seafarers rules unless noted. VP targets, bonus VP and
special rules are those of the matching 3-4 scenario: the 2025 5-6 book says
the scenarios play as in Seafarers apart from the exceptions it lists, and
the 2023 book refers each scenario's rules back to its 3-4 counterpart (The
Six Islands to The Four Islands). Neither book restates the numbers. Starting
placement is always as in Seafarers (S-3.2) plus the counterpart's
restrictions.

| # | 5-6 scenario | Counterpart |
|---|---|---|
| 1 | Heading for New Shores (S-10.4) | S-8.1 |
| 2 | The Six Islands (S-10.5) | S-8.2 |
| 3 | The Fog Islands (S-10.6) | S-8.3 |
| 4 | Through the Desert (S-10.7) | S-8.4 |
| 5 | The Forgotten Tribe (S-10.8) | S-9.1 |
| 6 | Cloth for Catan (S-10.9) | S-9.3 |
| 7 | The Pirate Islands (S-10.10) | S-9.4 |
| 8 | The Wonders of Catan (S-10.11) | S-9.5 |
| - | New World | S-9.6 |

### S-10.4 Heading for New Shores (5-6)

Hexes: sea 16, gold 3, Hl 7, Fo 7, Pa 7, Fi 7, Mo 7, De 2 (56). Discs
3,4,4,4,4,4,4,4,4,3 (38). Ports 6 x 2:1, 5 x 3:1 (11). VP tokens 48.

The main island is the base 5-6 variable board of 30 hexes in rows
3-4-5-6-5-4-3 (B-3.1), centred in the frame and filled by the base 5-6
variable setup (hexes, discs, and its 11 ports shuffled onto the marked
positions). Ten fixed small-island hexes:

| Row | West small islands | Main island | East small islands |
|---|---|---|---|
| 1 | Go9 | 3 hexes | Mo6 |
| 2 | Mo11 | 4 hexes | |
| 3 | Pa8 | 5 hexes | Hl12 |
| 4 | | 6 hexes | (pirate on the sea at the east edge) |
| 5 | Hl4 | 5 hexes | Fi3 |
| 6 | Fo2 | 4 hexes | |
| 7 | Go5 | 3 hexes | Go10 |

Islands: north-west {Go9, Mo11, Pa8}; south-west {Hl4, Fo2, Go5}; four
single-hex islands Mo6, Hl12, Fi3, Go10. The main-island hexes are those of
the base 5-6 set (hills 5, forest 6, pasture 6, fields 6, mountains 5,
desert 2) with its 28 discs. Robber: on a main-island desert
(**Interpretation**: the 2025 book does not place it; the base variable setup
puts it on the desert; the 2023 map put it on Hl12).

Ports (11, random face up), around the main island: top centre; north-west
and north-east corners; west and east of row 3; west and east of row 5;
west and east of rows 6-7; two on the bottom edge.

### S-10.5 The Six Islands (5-6)

Hexes: sea 24, Hl 6, Fo 7, Pa 7, Fi 6, Mo 6 (56). Discs 2,3,4,4,4,3,4,4,2,2
(32). Ports 6 x 2:1, 5 x 3:1. VP tokens 48. Row 4 is all sea.

| Island | Hexes (row by row) |
|---|---|
| North-west | Pa12*, Mo4 / Fo8, Mo10 / Hl11, Fi9 |
| North-centre | Fo6 / Mo11, Hl10 / Pa3, Fo4 |
| North-east | Mo9, Pa6 / Fi3, Hl10 / Fo4 |
| South-west | Hl4 / Fo9, Fi12 / Pa5, Mo6 |
| South-centre | Pa8, Fo10 / Fi5, Mo3 / Pa2 |
| South-east | Fo5, Fi6 / Hl8, Pa9 / Hl5, Fi2 |

The north islands use rows 1-3, the south islands rows 5-7, west to east in
each row. Pirate: west edge sea, row 4. Robber on the pasture with disc 12.
Rules as The Four Islands (S-8.2): one or two home islands, 2 bonus VP per
other island.

Ports (11, random face up): north of Mo4/Pa12; north-east of Fo6; north-east
of Pa6; east of Mo10; west of Fo4 (north-east island); south of Fi9; west
of Fo9; east of Fi12 (north-east of Mo6); west of Fi5; east of Pa9;
south-west of Hl5.

### S-10.6 The Fog Islands (5-6)

Face-up hexes: sea 14, Hl 5, Fo 5, Pa 5, Fi 5, Mo 4 (38). Face-down: sea 3,
gold 3, Hl 2, Fo 2, Pa 2, Fi 2, Mo 3, De 1 (18). Face-up discs
1,2,3,2,3,3,3,3,2,2 (24); face-down 2,2,1,2,1,1,1,1,2,1 (14). Ports 6 x 2:1,
5 x 3:1. The fog is 18 empty positions in a diagonal band.

| Row | West island | Fog | East island |
|---|---|---|---|
| 1 | Fo10 | ?, ? | Fo9, Fi2 |
| 2 | Pa6 | ?, ?, ? | Fi5, Mo12 |
| 3 | Fi12*, Hl4 | ?, ?, ? | Pa4, Hl8 |
| 4 | Mo11, Pa5 | ?, ? | Fo6, Pa3 |
| 5 | Fi6, Fo3 | ?, ?, ? | Mo9, Fi4 |
| 6 | Hl9, Pa8 | ?, ?, ? | Hl10 |
| 7 | Hl11, Mo10 | ?, ? | Fo8 |

Pirate: bottom edge below the fog band, right of centre. The robber is on the
fields hex with disc 12. Discovery: S-9.2. The face-down stack holds the only
desert and all three gold hexes.

Ports (11; the map prints the types): west island: 3:1 north-west of Pa6;
2:1 wool east of Hl4; 2:1 ore west of Mo11; 3:1 west of Hl9; 3:1 south-east
of Pa8/Mo10. East island: 2:1 wood by Fo9/Fi2 (north coast); 3:1 east of
Mo12; 2:1 wool west of Pa4; 2:1 brick east of Pa3; 2:1 wheat east of Fi4;
3:1 west of Hl10.

### S-10.7 Through the Desert (5-6)

Hexes: sea 20, gold 3, Hl/Fo/Pa/Fi/Mo 7 each, De 5 (63). Discs
3,4,4,4,4,4,4,4,4,3 (38). Ports 6 x 2:1, 5 x 3:1 (11, random). VP tokens 48.
Bonus: 2 VP per unexplored region.

Five deserts (row 2) form a band along the top of the main island. Map, west
to east in each row (regions transcribed approximately; verify against the
PDF):

| Row | Hexes |
|---|---|
| 1 | Go4, Mo6, Hl11 (NW strip); Fo12, Fi5, Mo3, Hl6 (NE strip) |
| 2 | Fo5, Pa2 (NW strip); De, De, De, De, De |
| 3 | Fi2, Fo8, Pa9, Fo10 (main); Go10 (far-east islet) |
| 4 | Mo4, Fo5, Fi10, Hl5, Pa10, Fo4, Hl8 (main) |
| 5 | Pa12, Fi3, Hl12, Mo6, Hl11, Mo3, Fi9 (main); Mo8 (far-east islet) |
| 6 | Hl9, Mo11 (main); Pa11, Fo3 (SE island) |
| 7 | Pa6 (main); Pa8, Fi2 (south islet); Go4 (south-centre islet); Fi9 (SE island) |

Unexplored regions: NW strip {Go4, Mo6, Hl11, Fo5, Pa2}; NE strip {Fo12, Fi5,
Mo3, Hl6}; Go10; Mo8; SE island {Pa11, Fo3, Fi9}; south islet {Pa8, Fi2};
Go4 (south-centre). That is seven regions, each worth 2 bonus VP once per
player. The main island is rows 3-6 plus Pa6 in row 7.

Robber on any desert; pirate on the sea hex in row 7 between the
south-centre Go4 and the SE island's Fi9.

Ports (11, random face up): on the west, north and south shores of the main
island, plus one by Fo10/Hl8 on the east; the transcription gives no
closer positions.

### S-10.8 The Forgotten Tribe (5-6)

Hexes: sea 22, gold 3, Hl 7, Fo 7, Pa 7, Fi 7, Mo 6, De 4 (63). Discs
1,4,4,4,3,3,3,3,3,1 (29). Ports 5 x 2:1, 3 x 3:1 (8, as pickups). VP tokens 10.
Development cards 6.

Large island (29 numbered hexes in rows 3-5):

| Row | Hexes |
|---|---|
| 3 | Fi3, Hl5, Mo11, Pa8, Hl4, Fo10, Fi4, Hl3, Fo8, Mo5 |
| 4 | Fo11, Pa12, Fo5, Fi10, Pa5, Hl9, Fi2, Pa9, Hl10 |
| 5 | Fo6, Mo4, Fi9, Hl8, Fo11, Mo3, Pa4, Fi6, Fo3, Mo6 |

Rows 2 and 6 are sea; row 4 is offset half a hex. Unnumbered strips, west to
east: north (row 1) De, De, ~, Go, Go, ~, Pa, Pa; south (row 7) De, De,
~ (pirate), Mo, Hl, ~, Fi, Go. There are no east islets. The pirate is on
the south strip's sea hex between the deserts and Mo; the robber on any
desert.

Pickups (approximate positions):

| Item | Positions |
|---|---|
| Development cards (6) | north strip: west end, east end, north-east of the second Go; south strip: west end, east end, south-west of Mo |
| VP tokens (10) | north strip: by the first De (north-west), by the second De (north-east), on each Go (2), by the first Pa; south strip: south-east of the second De, below Mo, below Hl, below Fi, below Go |
| Ports (8) | north strip: 2:1 wheat by the second De (its north-east side); 3:1 north-west of the first Go; 2:1 wood above the first Pa; 3:1 above the second Pa. South: 2:1 brick below the first De; 2:1 wool below the second De; 2:1 ore below Hl; 3:1 below Fi |

The 5-6 figure prints port types; the 3-4 rule (S-9.1) lays them out at
random face up, and this spec keeps that (S-12).

### S-10.9 Cloth for Catan (5-6)

Hexes: sea 24, gold 2, Hl 4, Fo 6, Pa 5, Fi 6, Mo 5, De 4 (56). Discs
3,4,4,4,4,4,4,4,4,3 (38). Ports 6 x 2:1, 5 x 3:1. Cloth tokens 70.

Twelve villages (not eight) on six village islands, 5 cloth each, general
supply 10. Village islands and their discs (first disc on the corner above
the hex, second below), by position: west-centre Go (4, 9); centre-left
upper De (2, 5); centre-left lower De (6, 12); centre-right upper De (10, 8);
centre-right lower De (9, 10); east-centre Go (4, 5). Outer ring:

| Row | Hexes |
|---|---|
| 1 | Fo4, Pa6, Hl5, Fi12, Hl3, Pa11, Fi8 |
| 2 | Fi3, Fo12 (west); Fo3, Mo9 (east) |
| 3 | Fi11* (west); Pa3 (east) |
| 5 | Mo8 (west); Mo2 (east) |
| 6 | Hl9, Fi2 (west); Pa11, Mo4 (east) |
| 7 | Pa10, Fo6, Mo5, Fo11, Fo8, Fi10, Hl6 |

Row 4 holds only sea and village islands. Robber on Fi11 (west, row 3); the
players do not choose a 12 hex as in 3-4. Pirate on the sea at the east edge,
row 4.

Ports (11, random face up): north of Fo4/Pa6; north of Hl5/Fi12; north of
Hl3/Pa11; west of Fi3; east of Mo9; west of Hl9; east of Mo2; south of
Pa10/Fo6; south of Mo5/Fo11; south of Fi10; south-east of Mo4/Hl6.

The end-of-game village count is not restated for 5-6 (S-12).

### S-10.10 The Pirate Islands (5-6)

Hexes: sea 26, gold 4, Hl 4, Fo 6, Pa 6, Fi 5, Mo 7, De 5 (63). Discs
1,4,4,4,4,4,3,3,4,1 (32). Ports 5 x 2:1, 4 x 3:1 (9). Lair tokens 18 (6
fortresses; 15 are used with 5 players).

- Six fortresses on the west islands, six beachheads, six pre-placed
  settlement-plus-ship pairs on the main island's west coast. In a 5-player
  game the purple set is left out (2023: brown).
- The main island has 24 hexes, all numbered; the west holds four islands.
- Rules as S-9.4, except: when the pirate fleet finishes its move on the hex
  marked "!" on the map, no attack occurs for that roll.
- Development deck: the VP cards-as-Knights rule applies for 4 or more
  players (**Interpretation**; the 5-6 book defers to Seafarers).

Main island rows:

| Row | Hexes |
|---|---|
| 1 | Pa5, Fi4, Hl9 |
| 2 | Mo3, Hl10, Fo11 |
| 3 | Fo12, Fo6, Pa4, Fo10 |
| 4 | Fi6, Fi4, Mo5, Pa8 |
| 5 | Pa2, Pa10, Hl3, Pa5 |
| 6 | Fi11, Mo9, Hl8 |
| 7 | Fo9, Fi5, Fo4 |

West islands and channel by row (west to east):

| Row | West islands | Central channel |
|---|---|---|
| 1 | Go3, Mo6 | ~ |
| 2 | ~ | De (upper) |
| 3 | Go11, De, Mo8 | ~ |
| 4 | ~ (the "!" hex is on the west side of the loop here) | De (middle) |
| 5 | Go11, De, Mo6 | ~ |
| 6 | ~ | De (lower) |
| 7 | Go3, Mo8 | ~ (pirate start) |

Every west-island hex except the two deserts carries a disc; there are 5
deserts and no other unnumbered hex. The pirate starts at the bottom of the
channel, west of Fo9, and circles the three central deserts clockwise,
passing the "!" hex.

Piece positions (approximate):

| Color | Fortress | Beachhead | Pre-placed settlement and ship |
|---|---|---|---|
| Red | north-west Go3 | north-east of the row 1 Mo6 | top of the west coast, by Pa5 |
| White | just south of red's | just south of red's | by Mo3 |
| Blue | upper Go11 | east of the upper Mo8 | by Fi6/Fo12 |
| Orange | lower Go11 | east of the lower Mo6 | by Fi6/Pa2 |
| Green | south-west Go3, north corner | north of the south Mo8 | by Fo9, north-west corner |
| Purple (6 players only) | south-west Go3, south-west corner | south of green's | by Fo9, south-west corner |

Ports (9, random face up): north of Pa5/Fi4; north of Fi4/Hl9; east of Hl9;
east of Fo11; east of Pa8; east of Hl8; east of Fo4; south of Fo9/Fi5; south
of Fi5/Fo4.

### S-10.11 The Wonders of Catan (5-6)

Hexes: sea 24, gold 3, Hl 6, Fo 7, Pa 7, Fi 6, Mo 6, De 4 (63). Discs
2,3,4,4,4,4,4,4,4,2 (35). Ports 6 x 2:1, 5 x 3:1. VP tokens 18. All seven
wonder tiles are in play (S-9.5 table). Markers: Great Wall 5, Great Bridge 2,
Lighthouse 2, "X" 8 (4 beside the lighthouse markers, 4 beside the bridges).
The robber starts on any desert (middle one on the fixed layout). Bonus VP:
1 per small island.

| Row | Hexes |
|---|---|
| 1 | Go8 (NW islet); Pa10; Fi12 |
| 2 | Hl11; Fo11; De, De |
| 3 | Hl2, Pa5, Fi6, Hl5, Fi3, Pa8, Fo11; De* |
| 4 | Fi9, Mo3, Fo4, Mo6, Fi10, Pa9, Hl10; De |
| 5 | Hl8, Pa5; ~; Hl4, Fo8, Mo12 |
| 6 | Go6 (W islet); Fo10, Mo3; ~; Mo9, Fi4; Fo4 (SE islet) |
| 7 | Mo5, Fo9; ~; Pa2, Pa11; Go6 (SE islet) |

Small islands: NW {Go8}; W {Go6}; SE {Fo4, Go6}. All other land except the
four deserts (two in row 2, one each in rows 3 and 4, at the east edge) is
the main island (by the figure's list of small islands), including Pa10 and
Fi12 in row 1.

Markers (approximate positions):

- Great Wall (5): along the west side of the desert group, beside Fo11 (row
  3), Hl10 (row 4) and the deserts.
- Lighthouse (2): in the water above the main island, among Pa10, Hl11 and
  Fo11 (rows 1-2).
- Great Bridge (2): in the sea south of Mo3/Pa2 (rows 6-7).
- "X" (8): by the lighthouses at north-east of Pa10, south-east of Pa10/Hl11,
  north-west of Fo11/Fi12 and south of Fo11/Hl5; by the bridges at north-east
  of Mo3 (row 6), south-east of Fo9, north-west of Pa2 and south-west of Pa2.

Ports (11, random face up): west of Hl11 (north-west of Pa5); west of Hl2;
north of Fi6 (between Hl11 and Fi6); north of Fi3/Pa8; west of Hl8; south of
Mo6; west of Fo10; east of Mo12; east of Fi4; south of Mo5/Fo9; south of
Pa2/Pa11.

Starting corners are barred as in S-9.5, now including lighthouse-marker
corners and their "X" neighbours (**Interpretation**: the 5-6 book adds the
lighthouse "X" markers but restates no setup rule).

## S-11 Edition differences

| Topic | 2021 (rules revised 2009) | 2023 (5-6 only) | 2025 |
|---|---|---|---|
| Names | Catan chits, harbors, Longest Trade Route, "Fog Island", "Forgotten Tribes" | same as 2021 | VP tokens, ports, Longest Route, "Fog Islands", "Forgotten Tribe" |
| Pirate placement | sea hexes only | - | sea hex or the frame |
| Starting corner ban in Wonders | marked by colored squares and exclamation points; also no starting settlements on small islands | - | markers "X", Great Wall and Great Bridge corners |
| Wonders | 5 wonder cards, first player to start may pick any; requirements and per-level costs printed on cards (S-2.3); each player gets a chit as level marker; start by laying a ship on the card (free), then pay level 1; Monument needs 5 consecutive unbranched roads/ships | 7 cards: the 5 plus a second Great Bridge and a second Cathedral; 4 strait squares and 8 "!" corners on the 5-6 map | claim only after meeting the requirement; tiles; per-player wonder marker; pay the tile cost and put the marker on space 1; 5-6 adds Lighthouse and Great Library instead |
| Forgotten Tribe | robber may not enter the small islands and may not return to its start desert; no settlements on unproductive small islands | - | settlements and robber only on numbered hexes (same effect: the robber never returns to a desert) |
| Cloth for Catan | game also ends as soon as 3 or fewer villages still hold cloth (equivalent to 5 empty of 8), no end-of-turn wording; robber on the fields 12; no Longest Route VP | 12 villages in 5-6; robber on the Fi11 | Longest Route tile removed; end test at the end of the turn, 5 or more villages empty; players choose which 12 hex holds the robber |
| Gold | same procedure | - | same |
| New World | 9 ports (5+4); 1 VP per foreign island; target 12; a second adjacent red number is redrawn from the stack | 11 ports in 5-6; 50 chits | 10 ports (5+5) in 3-4; same VP and target; adjacent red numbers fixed by swapping with a neighbouring black number; 30 VP tokens in 5-6 |
| Pirate Islands warship card | discarded (and never reshuffled) | - | removed from the game |
| Pirate Islands fortress attack | the player "can" attack at the end of the turn | - | the player attacks at the end of the action phase |
| Port types on fixed maps | every scenario shuffles harbor tokens face down and lays them out at random unless stated | random | scenarios 1-4 (3-4 players) print fixed types; the rest random |
| Scenario without a desert | robber starts off the board (Heading for New Shores 3 players; the 2021 text misprints this as the pirate) | - | robber starts on the hex with disc 12 |
| Through the Desert, 3 players | north-east island pasture carries 11 (discs: 11 x2, 12 x0); robber on any desert | - | that pasture carries 12 (11 x1, 12 x1); robber on the middle desert |
| Map drawing | 3-4 maps drawn with flat-top hex columns, rotated against 2025; same hexes and discs per scenario | 5-6 maps drawn the same way; same hex sets as 2025 except The Fog Island | row-based maps |
| 5-6 Fog Islands map | - | one face-up east island (with a face-up desert) plus two face-up gold hexes on the west edge, 25 fog spaces, 25-hex face-down stack, robber on the desert, 9 harbors | west and east islands, 18 fog spaces, desert and gold only face down, robber on Fi12, 11 ports |
| Other 5-6 setup details | - | Heading for New Shores: robber on Hl12, pirate at top centre; Six Islands: robber on Pa2, 60 chits; Through the Desert: 20 chits; Pirate Islands: brown left out with 5 players | S-10: robber on a main-island desert (S-10.4), on Pa12 (S-10.5); 48 VP tokens each; purple left out |
| 5-6 turn structure | not in 2021 | paired players, replacing the older special building phase | paired players |
| 5-6 ports | not applicable | 11 (6 x 2:1 with a second wool, 5 x 3:1) in most scenarios; 9 in Fog Island and Pirate Islands; 8 in Forgotten Tribe | per scenario in S-10: 11 in most, 9 in Pirate Islands, 8 in Forgotten Tribe; Fog Islands lists 11 |
| 5-6 scenario list | nine scenarios, New World is #9 | same as 2021 | eight scenarios plus New World as a variant |
| Pirate "!" hex | - | present | present |

The older 5-6 rules before 2023 use the special building phase (B-9.2). The
2021 text is explicit that a ship counts for the route only if joined to a road
through a building; the 2025 text states the same.

## S-12 Open points and interpretations

1. Wonder resource costs: the 2025 tile costs are not in the transcription.
   S-2.3 uses the 2021 card costs (and pairs Grand Castle with Cathedral by
   requirement). Lighthouse and Great Library have no recorded cost. Check
   the 2025 tiles before relying on these.
2. Port positions on fixed maps are only approximate in the transcriptions;
   the lists in S-8 to S-10 are readings of the figures, not exact edges.
3. Pirate Islands: the hex-by-hex pirate path cannot be read from the figure
   (the 2021 and 2023 maps draw 14 arrows, read here as a 14-hex loop);
   whether the usual no-ship-near-pirate rule applies to the fleet is not
   stated (assumed not to apply).
4. Revealing a Knight or Victory Point card as a warship: whether it uses the
   one-card-per-turn allowance is not stated (assumed yes).
5. Cloth for Catan in 5-6: win threshold for exhausted villages is not stated.
   Literal reading: still 5; proportional reading: 8 of 12.
6. VP targets for the 5-6 scenarios are not restated in the 5-6 book; both
   5-6 books say the 3-4 rules apply, so the 3-4 targets are used (S-10.3).
7. Fog discovery at setup, with moved ships, and for multiple empty spaces at
   a corner: assumed to discover all (S-9.2).
8. Ship edges against the frame: legal (S-6.1), confirmed by the FAQ.
9. Gold at setup and gold shortage handling: see S-3.2 and S-4.1.
10. Forgotten Tribe port tokens: the exact edge the token occupies is assumed
    to be one coastal edge (S-9.1).
11. Layout tables were transcribed from figures; verify counts against the
    scenario component totals before using them as test fixtures. (Checked
    in this revision: every 2025 table in S-8 to S-10 matches its scenario's
    hex and disc totals.)
12. Pirate Islands fortress attack: 2021 says the player may attack at the
    end of the turn; 2025 says the player attacks at the end of the action
    phase. Readings: optional, or compulsory every turn the line touches the
    fortress. The spec picks the 2025 reading (compulsory, S-9.4 rule 7); an
    engine may expose the 2021 option as a house rule.
13. Wonders start payment: 2025 says pay the tile cost and put the marker on
    space 1; 2021 made the start free and level 1 a separate payment.
    Readings: the start payment builds level 1 (four payments in all), or it
    only opens the wonder and four more payments follow. The spec picks the
    first (S-9.5); the marker sits on space 1 after one payment either way.
14. Forgotten Tribe ports: the 2025 text lets a captured port go next to a
    coastal settlement; whether a city qualifies is not stated (assumed yes,
    as a city is an upgraded settlement). The 5-6 figure prints port types,
    while the 3-4 rule lays them out at random face up; the spec uses random
    for both.
15. Cloth for Catan: a tie in VP and in cloth tokens at village exhaustion
    has no tie-break (assumed shared win).
16. Heading for New Shores 5-6: the 2025 book does not place the robber;
    assumed on a main-island desert as in the base 5-6 variable setup (the
    2023 map put it on the Hl12 small island).
17. Through the Desert 5-6: which hexes the region outlines enclose is
    marked approximate in the transcription (S-10.7).

## S-13 Engine status

The engine (`server/engine/`) plays Seafarers with 2 to 6 seats on nine maps.
The game option `sea` picks the map; empty is the base game. Each map is dealt
fresh by our own generator (`sea_maps.go`) under our own name, so the fixed
layout tables in S-8 to S-10 are not used, only their rules.

| `sea` | Map | Rules | Points |
|---|---|---|---|
| `islets` | Outlying Isles | S-8.1 | 14 |
| `archipelago` | Archipelago | S-8.2 | 13 |
| `mist` | Into the Mist | S-8.3, S-9.2 | 12 |
| `divide` | The Great Waste | S-8.4 | 14 |
| `castaways` | Castaway Shores | S-9.1 | 13 |
| `weavers` | Weaver Isles | S-9.3 | 14 |
| `corsairs` | Corsair Coast | S-9.4 | 10 and the own stronghold |
| `works` | Great Works | S-9.5 | 10 and the highest work, or a finished work |
| `open` | Open Sea | S-9.6 | 12 |

Open ships and roads, loops included (S-6.3), are `openPiece` (`sea.go`).

What all maps share is in `sea.go`, the table of maps and their hooks in
`sea_modes.go`, and the larger modes in `mist.go`, `castaways.go`,
`weavers.go`, `corsairs.go` and `works.go`. The bots' sailing is in
`bot_routes.go`.

Every map can also be played with Cities & Knights, to 2 points more (C-15,
C-18, X-26), and every map but Corsair Coast with Fishing on Catan (X-13).
Heading for New Shores, Through the Desert and New World also go with the
Traders & Barbarians scenario (X-12), and those three, The Four Islands and The
Forgotten Tribe with Merchant Trains (X-14). Rivers of Catan goes with the same
three, The Fog Island and The Forgotten Tribe (X-15), and Barbarian Attack with
Heading for New Shores, The Fog Island, Through the Desert, The Forgotten Tribe,
The Pirate Islands and The Wonders of Catan (X-16).

Choices the engine makes where this spec is open or leaves it to the table:

- A ring of sea hexes surrounds every map, so there are no frame edges.
- Gold is chosen by everyone owed at the same time. What is owed is capped by
  what the bank holds, the player whose turn it is first.
- Open Sea harbors are laid by the generator rather than by the players. Its
  bandit and pirate start off the board.
- A harbor found on Castaway Shores is kept until its owner places it, at any
  time in an action phase of theirs.
- On Weaver Isles the game ends once five of every eight villages are empty
  (8 of 12 with 5-6 seats). A tie in points and in cloth is a shared win.
- On Corsair Coast the attack on the stronghold is compulsory, and a seat's
  line starts from the ship placed for it.
- Great Works costs are our own: five cards a level, not the printed ones. A
  work is claimed for free and takes four payments.
