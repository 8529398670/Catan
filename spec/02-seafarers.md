# Seafarers

Rules spec for the Seafarers expansion (3-4 players) and the Seafarers 5-6
player extension, all scenarios, written in our own words for the engine.
Source: the 2025 Seafarers rulebook and the 2025 Seafarers 5-6 rulebook
(`official-docs/rules/02-seafarers/`, local only). The 2021 and 2023 editions were read only
to fill "Edition differences" (S-11).

This file builds on `01-base.md`. Base rules are cited by id (`B-5.1`) and are
not repeated; only changes and additions are listed. Rule ids (`S-3.2`) are
stable: cite them from code comments and tests.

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

A 5-6 game uses the number discs of the base game and its 5-6 extension (S-2.1
of this file does not apply to discs). The 5-6 scenarios use a 6 x 2:1 plus
5 x 3:1 port mix (the extra 2:1 is a second wool port) except where a scenario
below says otherwise.

### S-2.3 Costs and pieces

| Item | Cost | VP |
|---|---|---|
| Ship | 1 wood + 1 wool | 0 |
| All base items | as B-2.5 | as B-2.5 |
| Wonder level (Wonders scenario only) | 5 resources printed on the wonder tile; not captured in the transcription (S-12) | see S-9.5 |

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
3. Place ports: each scenario has fixed port positions; the port types are
   normally shuffled and dealt face up onto those positions. Fog Islands and
   Four Islands also allow shuffling.
4. Place the robber and the pirate where the scenario says. Scenarios without a
   desert put the robber on a numbered hex or leave it unused, as stated.

Layout tables in this file list land hexes row by row, top to bottom, each row
west to east, as `terrain+number`. They omit sea hexes and the half-hex
offsets between rows, so a faithful engine board needs the PDF maps. Terrain
codes: Hl hills, Fo forest, Pa pasture, Fi fields, Mo mountains, Go gold,
De desert, `~` sea. A star after a hex marks the robber start.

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
- In scenarios with free starting placement (S-8.2, S-8.5), starting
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
2. At least one of its two end corners is open: that corner holds none of the
   player's other ships or buildings.
3. It is not part of a continuous chain of the player's ships joining two of
   the player's buildings, even if an opponent's building now sits on that
   chain and cuts the connection. (Where several ships form such a line, none
   of them can move.)
4. Neither its old nor its new edge borders the pirate's hex.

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
- Variable setup: shuffle the main-island hexes, ports and discs across the
  main island region (no two red numbers adjacent); shuffle the small-island
  hexes and discs across the outlined small-island positions.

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

Port positions for these and the other fixed maps are in the PDF figures; the
local transcription records them only approximately, so they are not
reproduced.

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
- Variable setup: keep the four island outlines, shuffle terrain and discs
  inside them, avoiding low numbers (2, 3, 11, 12) on forest and pasture.
  Ports may be shuffled across the fixed port positions.

Fixed layout, 3 players:

| Island | Hexes |
|---|---|
| North-west | Mo4, Fo9, Pa6, Mo10 |
| North-east | Fi4, Pa3, Fi9, Hl5, Fo8, Hl11 |
| South-west | Fi11, Mo8, Fo3, Fo5, Pa9, Pa12* |
| South-east | Hl10, Hl6, Mo2, Fi5 |

Pirate: bottom edge of the board, below the south-west island.

Fixed layout, 4 players:

| Island | Hexes |
|---|---|
| North-west | Pa8, Hl10, Fi5, Fo3 |
| North-centre | Fo9, Fo11, Mo3, Fi12*, Pa5, Hl5, Mo10, Fo6 |
| South-west | Hl4, Pa9, Fi6, Mo4, Hl2, Pa10, Fi11 |
| South-east | Fo9, Pa11, Mo8, Fi4 |

Pirate: bottom edge of the board, in the gap separating the two southern islands.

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
- Red numbers may touch in the face-up islands. Ports keep fixed positions but
  their types may be shuffled.
- Robber on the hex with disc 12; pirate on the marked sea hex.

Fixed layout, 3 players (east and west islands; the fog is a diagonal band of
12 empty positions between them):

| Island | Hexes |
|---|---|
| East | Hl6, Fo11, Fo5, Fi3, Pa8, Pa9, Mo4 |
| West | Fo6, Pa5, Hl11, Fo9, Mo8, Fi10, Pa12* |

Fixed layout, 4 players:

| Island | Hexes |
|---|---|
| East | Hl4, Fi10, Mo3, Pa9, Fo6, Hl12*, Pa10, Mo8, Fi11, Fo5 |
| West | Mo3, Fi6, Fo4, Hl9, Pa8, Pa2, Fo5 |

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
  island.
- Unexplored regions: the strip (3 hexes) and each small island, four regions
  in either layout (strip, NE island, E island, SE island). Each pays the bonus
  once per player, so at most 8 bonus VP are available to one player.
- Robber starts on the middle desert; the pirate on the marked sea hex at the
  top.
- Variable setup: place the three deserts; shuffle main-island hexes and ports
  into the main-island area; shuffle the remaining hexes and discs into the
  unexplored positions. No adjacent red numbers, and no red number on gold.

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
  out deserts and the unnumbered strip and islet hexes.
- The robber may only be sent to numbered hexes, by a 7 or a Knight alike.
- When a player builds or moves a ship onto an edge holding an item, the player
  takes it:
  - VP token: kept face up, 1 VP each.
  - Development card: treated as bought this turn (playable from the next
    turn; a Victory Point card may be revealed at once if it wins).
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

Unnumbered land: north strip (row 1) Go, Mo, De, Mo, Fi with a sea hex holding
the pirate; south strip (row 7) De, Hl, Hl, De*, Go with a sea hex between;
east of the large island two single-hex islets, a pasture (beside row 3) and a
forest (beside row 5). Robber starts on the south strip's right-hand desert in
the fixed layout. Pickup placement (approximate): 4 development cards at the
two ends of each strip, 8 VP tokens (3 north strip, 2 on the islets, 3 south
strip), 6 ports around the strips and islets.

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

Village-island rows are approximate in the transcription.

Special rules:

- Settlements cannot be built on the village islands. The robber cannot be
  moved to them.
- Trade relation: a player gets one with a village the moment the player has a
  route (own ships, joined to one of the player's buildings) that reaches the
  village's corner. At that moment the player takes 1 cloth token from the
  village's stock.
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
  cloth token count.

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
  1 settlement of the player's color on 3 lair tokens. Each color also has a
  beachhead marker in the sea next to its fortress.
- Development deck: 3 players, remove the Victory Point cards; 4 players, keep
  them but treat them as Knights.
- No robber; the pirate is the fleet.
- Ports: 8, random, on the main island coast.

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
   islands from the main island.
2. **Attack.** If the fleet stops on a hex that touches one of a player's
   buildings, that player is attacked at once, again before production or the 7.
   The die value used for movement is the pirate's strength. The player's
   strength is the number of warships they have. Pirate stronger: the player
   discards 1 random resource card plus 1 more random card per city owned.
   Player stronger: the player picks any 1 resource from the supply.
   Equal: nothing.
3. **Rolling a 7.** Discard step as usual, then the roller takes 1 random card from
   any other player (no building or ship condition).
4. **Ships.** A player may build one line of ships only: no branching. It starts
   at one of the player's coastal buildings on the main island, passes the
   player's beachhead marker, and ends at the fortress of the player's color.
   It must follow a shortest path (no detours to obstruct others). Other ship
   routes around the main island are allowed. A ship that is not a warship is
   stood upright.
5. **Beachhead settlement.** Once the line reaches the beachhead marker, the
   player may pay for a settlement there. Only one (it may be upgraded to a
   city).
6. **Warships.** Knight cards have no other use. When the player reveals a Knight (or,
   with 4 players, a Victory Point card), the ship of that player's line
   nearest to the line's starting building becomes a warship (turn it on its
   side) and the card leaves the game.
7. **Attacking a fortress.** At the end of the action phase in which the line
   touches the fortress of the player's color, the player attacks: roll one die
   (the fortress strength). If warships in the line exceed it, remove one lair
   token. If fewer, remove the 2 ships nearest the fortress. If equal, remove
   the 1 ship nearest the fortress. The turn then ends.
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
the east edge of the main island.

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

**Interpretation:** the starting payment is the level 1 payment. "Route of 5
or more" is satisfied by the player's longest route length as in S-7.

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
4. Robber and pirate start on the frame at the marked spots (3-4: pirate west,
   robber east; 5-6: pirate west beside row 4, robber east beside row 5).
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
special rules are those of the matching 3-4 scenario (**Interpretation**: the
5-6 book restates none of them).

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
3-4-5-6-5-4-3 (B-3.1), centred in the frame. Ten fixed small-island hexes:

| Island | Hexes |
|---|---|
| North-west (west side) | Go9, Mo11, Pa8 |
| South-west (west side) | Hl4, Fo2, Go5 |
| East, single hexes | Mo6, Hl12, Fi3, Go10 |

Pirate: sea at the east edge, beside the middle row. Ports are random on 11
positions around the main island.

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

Pirate: west edge sea, row 4. Robber on the pasture with disc 12.

### S-10.6 The Fog Islands (5-6)

Face-up hexes: sea 14, Hl 5, Fo 5, Pa 5, Fi 5, Mo 4 (38). Face-down: sea 3,
gold 3, Hl 2, Fo 2, Pa 2, Fi 2, Mo 3, De 1 (18). Face-up discs
1,2,3,2,3,3,3,3,2,2 (24); face-down 2,2,1,2,1,1,1,1,2,1 (14). Ports 6 x 2:1,
5 x 3:1. The fog is 18 empty positions.

| Island | Hexes (row by row) |
|---|---|
| West | Fo10 / Pa6 / Fi12*, Hl4 / Mo11, Pa5 / Fi6, Fo3 / Hl9, Pa8 / Hl11, Mo10 |
| East | Fo9, Fi2 / Fi5, Mo12 / Pa4, Hl8 / Fo6, Pa3 / Mo9, Fi4 / Hl10 / Fo8 |

Pirate: bottom edge, right of centre. The robber is on the fields hex with
disc 12. Discovery: S-9.2.

### S-10.7 Through the Desert (5-6)

Hexes: sea 20, gold 3, Hl/Fo/Pa/Fi/Mo 7 each, De 5 (63). Discs
3,4,4,4,4,4,4,4,4,3 (38). Ports 6 x 2:1, 5 x 3:1 (11, random). VP tokens 48.
Bonus: 2 VP per unexplored region.

Five deserts form a band at the top of the main island. Unexplored regions
(transcribed approximately; verify against the PDF): north-west strip
{Go4, Mo6, Hl11, Fo5, Pa2}, north-east strip {Fo12, Fi5, Mo3, Hl6}, Go10
(far east), Mo8 (far east), south-east island {Pa11, Fo3, Fi9}, south islet
{Pa8, Fi2}, and Go4 (south-centre). Main island rows:

| Row | Hexes |
|---|---|
| 3 | Fi2, Fo8, Pa9, Fo10 |
| 4 | Mo4, Fo5, Fi10, Hl5, Pa10, Fo4, Hl8 |
| 5 | Pa12, Fi3, Hl12, Mo6, Hl11, Mo3, Fi9 |
| 6 | Hl9, Mo11 |
| 7 | Pa6 |

Robber on any desert; pirate on the marked sea hex in row 7.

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

Unnumbered strips: north has De, De, Go, Go, Pa, Pa; south has De, De, Mo, Hl,
Fi, Go. Pickups: 6 development cards (3 per strip), 10 VP tokens (5 per
strip), 8 ports. The pirate is on the south strip's sea hex; the robber on any
desert.

### S-10.9 Cloth for Catan (5-6)

Hexes: sea 24, gold 2, Hl 4, Fo 6, Pa 5, Fi 6, Mo 5, De 4 (56). Discs
3,4,4,4,4,4,4,4,4,3 (38). Ports 6 x 2:1, 5 x 3:1. Cloth tokens 70.

Twelve villages (not eight) on six village islands, 5 cloth each, general
supply 10. Village islands and their discs: Go (4, 9), De (2, 5), De (6, 12),
De (10, 8), De (9, 10), Go (4, 5). Outer ring:

| Row | Hexes |
|---|---|
| 1 | Fo4, Pa6, Hl5, Fi12, Hl3, Pa11, Fi8 |
| 2 | Fi3, Fo12 (west); Fo3, Mo9 (east) |
| 3 | Fi11* (west); Pa3 (east) |
| 5 | Mo8 (west); Mo2 (east) |
| 6 | Hl9, Fi2 (west); Pa11, Mo4 (east) |
| 7 | Pa10, Fo6, Mo5, Fo11, Fo8, Fi10, Hl6 |

Robber on Fi11 (the 12 hex is not used here). Pirate on the east edge, row 4. 

The end-of-game village count is not restated for 5-6 (S-12).

### S-10.10 The Pirate Islands (5-6)

Hexes: sea 26, gold 4, Hl 4, Fo 6, Pa 6, Fi 5, Mo 7, De 5 (63). Discs
1,4,4,4,4,4,3,3,4,1 (32). Ports 5 x 2:1, 4 x 3:1 (9). Lair tokens 18 (6
fortresses).

- Six fortresses on the west islands, six beachheads, six pre-placed
  settlement-plus-ship pairs on the main island's west coast. In a 5-player
  game the purple set is left out.
- The main island has 24 hexes; the west holds four islands.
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

West islands: Go3 with Mo6 (north-west); Go11, De, Mo8 (upper); Go11, De, Mo6
(lower); Go3, Mo8 (south-west). Three more deserts line the central channel
(upper, middle, lower). The pirate starts at the bottom of the channel and
circles clockwise.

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
| 5 | Hl8, Pa5; Hl4, Fo8, Mo12 |
| 6 | Go6 (W islet) / Fo10, Mo3, Mo9, Fi4 / Fo4 (E islet) |
| 7 | Mo5, Fo9, Pa2, Pa11 / Go6 (E islet) |

Starting corners are barred as in S-9.5, now including lighthouse-marker
corners and their "X" neighbours (**Interpretation**).

## S-11 Edition differences

| Topic | 2021 (rules revised 2009) | 2023 (5-6 only) | 2025 |
|---|---|---|---|
| Names | Catan chits, harbors, Longest Trade Route, "Fog Island", "Forgotten Tribes" | same as 2021 | VP tokens, ports, Longest Route, "Fog Islands", "Forgotten Tribe" |
| Pirate placement | sea hexes only | - | sea hex or the frame |
| Starting corner ban in Wonders | marked by colored squares and exclamation points; also no starting settlements on small islands | - | markers "X", Great Wall and Great Bridge corners |
| Wonders | 5 wonder cards, first player to start may pick any; requirements printed on cards; each player gets a chit as level marker; start by laying a ship on the card | 7 cards (2 extra for 5-6) | claim only after meeting the requirement; tiles; per-player wonder marker; level marker on space 1 |
| Forgotten Tribe | robber cannot return to its start desert; no settlements on unproductive small islands | - | settlements and robber only on numbered hexes; robber may return |
| Cloth for Catan | game also ends when 3 or fewer villages still hold cloth (equivalent to 5 empty of 8); no Longest Route VP | 12 villages in 5-6; robber on the Fi11 | tile removed; end test written as 5 or more villages empty |
| Gold | same procedure | - | same |
| New World | 9 ports (5+4); 1 VP per foreign island; target 12 | 11 ports in 5-6 | 10 ports (5+5) in 3-4; same VP and target |
| Pirate Islands warship card | discarded | - | removed from the game |
| 5-6 turn structure | not in 2021 | paired players, replacing the older special building phase | paired players |
| 5-6 ports | not applicable | 11 (6 x 2:1 with a second wool, 5 x 3:1) in most scenarios; 9 in Fog Island and Pirate Islands; 8 in Forgotten Tribe | per scenario in S-10: 11 in most, 9 in Pirate Islands, 8 in Forgotten Tribe; Fog Islands lists 11 |
| 5-6 scenario list | nine scenarios, New World is #9 | same as 2021 | eight scenarios plus New World as a variant |
| Pirate "!" hex | - | present | present |

The older 5-6 rules before 2023 use the special building phase (B-9.2). The
2021 text is explicit that a ship counts for the route only if joined to a road
through a building; the 2025 text states the same.

## S-12 Open points and interpretations

1. Wonder resource costs are not in the transcriptions (printed on tiles).
2. Port positions on fixed maps are only approximate in the transcriptions.
3. Pirate Islands: the hex-by-hex pirate path cannot be read from the figure;
   whether the usual no-ship-near-pirate rule applies to the fleet is not
   stated (assumed not to apply).
4. Revealing a Knight or Victory Point card as a warship: whether it uses the
   one-card-per-turn allowance is not stated (assumed yes).
5. Cloth for Catan in 5-6: win threshold for exhausted villages is not stated.
   Literal reading: still 5; proportional reading: 8 of 12.
6. VP targets for the 5-6 scenarios are not restated in the 5-6 book.
7. Fog discovery at setup, with moved ships, and for multiple empty spaces at
   a corner: assumed to discover all (S-9.2).
8. Ship edges against the frame: assumed legal (S-6.1).
9. Gold at setup and gold shortage handling: see S-3.2 and S-4.1.
10. Forgotten Tribe port tokens: the exact edge the token occupies is assumed
    to be one coastal edge (S-9.1).
11. Layout tables were transcribed from figures; verify counts against the
    scenario component totals before using them as test fixtures.

## S-13 Engine status

The engine (`server/engine/`) implements only the base game (B-3 to B-8).
None of Seafarers is implemented: no ships, gold, pirate, scenarios, bonus
VP, or 5-6 paired turns. Check `server/engine/rules.go` before relying on
this list.
