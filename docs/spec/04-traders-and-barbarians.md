# Traders & Barbarians expansion

Rules spec for the Traders & Barbarians expansion (3-4 players, plus its 5-6
player companion), written in our own words for the engine. Source: the 2025
expansion rulebook and the 2025 5-6 rulebook (`local/rulebooks/04-traders-and-barbarians/`).
The 2020 editions (and the 2023 5-6 booklet) are used only for the "Edition
differences" section and to fill gaps, and every such use is marked. Rulings
from the publisher's FAQ
(`local/rulebooks/08-faq/md/Traders-and-Barbarians-FAQ.md`) are marked "(FAQ)".

Rule ids (`T-7.3`) can be cited from code comments and tests. Base-game
rules are cited as `B-x.y` (see `docs/spec/01-base.md`) and are not restated.
Seafarers and Cities & Knights are out of scope for this file.

## T-1 Structure of the expansion

The expansion adds four **variants** (small rule changes that stack on any
game) and five **scenarios** (a fixed board plus a rule set, played one at a
time). Everything not mentioned here follows the base game.

| Kind | Name | Players | Win target (VP) |
|---|---|---|---|
| Variant | T-4.1 Friendly Robber | any | unchanged |
| Variant | T-4.2 Harbors of Catan (Strongest Ports) | any | base + 1 |
| Variant | T-4.3 Event cards | any | unchanged |
| Variant | T-4.4 Catan for Two | 2 | unchanged |
| Scenario | T-7 Fishing on Catan | 3-4 (5-6 via T-12) | 10 (11 with the old boot) |
| Scenario | T-8 Rivers of Catan | 3-4 (5-6 via T-12) | 10 |
| Scenario | T-9 Merchant Trains | 3-4 (5-6 via T-12) | 12 |
| Scenario | T-10 Barbarian Attack | 3-4 (5-6 via T-12) | 12 |
| Scenario | T-11 Traders & Barbarians | 3-4 (5-6 via T-12) | 13 |

The rulebook says scenarios may be combined with each other but gives no
combined rules; this spec covers one scenario at a time. Variants may be freely
mixed with each other and with any one scenario (T-5).

## T-2 Glossary

| Term | Meaning |
|---|---|
| Gold, coin | Currency counter introduced by Rivers, Barbarian Attack and Traders & Barbarians. Not a resource card (T-6). |
| Trade token | Token used only by Catan for Two (T-4.4). |
| Event deck | The 37-card deck that replaces dice in the event-card variant (T-4.3). |
| Fish token | Hidden counter worth 1-3 fish, spent for special actions (T-7). Not a resource. |
| Old boot | A fish-deck token that raises its holder's win target by 1 (T-7.4). |
| River hex, swamp | Terrain tiles of the Rivers scenario (T-8). A swamp is a river hex that produces nothing. |
| Bridge site | A board edge crossed by a river, the only place a bridge can go (T-8.3). |
| Wagon (Merchant Trains) | Tile laid on an edge to form a merchant train starting at the watering hole (T-9). Not the same piece as the Traders & Barbarians wagon. |
| Watering hole | Merchant Trains central hex, replacing the desert. |
| Coastal hex | In Barbarian Attack, one of the outer-ring land hexes carrying a unique number. Barbarians land only on these. |
| Conquered hex / conquered building | Barbarian Attack states: a hex holding 3 barbarians, and a building whose neighboring land hexes are all conquered (T-10.3). |
| Prisoner | A defeated barbarian kept by a player. Two prisoners are worth 1 VP. |
| Commodity | Token carried by a wagon in the Traders & Barbarians scenario: tools, sand, marble or glass (T-11.2). |
| Plaza | The central node of a commodity hex. |
| MP | Movement point of a wagon (T-11.5). |
| Player 1 / player 2 | The two seats acting in one paired turn with 5-6 players (T-12.1). |

## T-3 Shared components

| Component | Count | Used by |
|---|---|---|
| Gold counters | 40 (15 worth 5, 25 worth 1) | T-8, T-10, T-11 |
| Trade tokens | 20 | T-4.4 |
| Event cards | 37 (36 plus New Year) | T-4.3 |
| Strongest Ports tile | 1 | T-4.2 |
| Fish tokens | 29 (11 x 1 fish, 10 x 2, 8 x 3) plus 1 old boot | T-7 |
| Fishing ground tiles | 6 (numbers 4, 5, 6, 8, 9, 10) | T-7 |
| Lake hex | 1 (numbers 2, 3, 11, 12) | T-7 |
| River tiles | 2 (a 3-hex and a 4-hex strip) | T-8 |
| Bridges | 12 (3 per color) | T-8 |
| Wealthiest tile / Poor tiles | 1 (+1 VP) / 4 (-2 VP each) | T-8 |
| Merchant Train wagons | 22 | T-9 |
| Watering hole hex | 1 | T-9 |
| Castle hex (Barbarian Attack) | 1 | T-10 |
| Knights (Barbarian Attack) | 24 (6 per color) | T-10 |
| Barbarians | 36 (T-10), 3 (T-11) | T-10, T-11 |
| Scenario development cards | 26 (T-10), 25 (T-11) | T-10, T-11 |
| Commodity hexes | quarry, glassworks, castle | T-11 |
| Commodity tokens | 36 (12 per source hex) | T-11 |
| "X" markers | 9 | T-11 |
| Wagon boards, cubes, wagons (T&B) | 4 each (1 per color) | T-11 |

Numbers of the 5-6 add-on pieces are in T-12.2.

## T-4 Variants

### T-4.1 Friendly Robber

Players: any. No new components. Applies to every robber placement caused by a
7 (B-4.2) or a Knight (B-7.1):

1. The robber may not be moved onto a hex that touches a building of a player
   who has only 2 VP (a protected player; see the open point below).
2. If that leaves no legal hex, the robber goes to the desert (or stays there).
   The mover may then steal only from a player with a building next to the
   desert who has more than 2 VP.
3. The discard step of a 7 is unchanged.
4. The mover's own buildings do not keep the robber off a hex. If every other hex
   is protected, it goes beside one of theirs (FAQ). Interpretation: a mover who
   has 2 VP or fewer is a protected player like any other.
5. With Seafarers the same protection covers ships against the pirate (FAQ).

Open point: the rulebooks say a player "with only 2 VP" without saying (a)
whether that means exactly 2 or at most 2, or (b) whether hidden Victory Point
cards count. The 2020 introduction settles (a): protection lasts until a
player has more than 2 VP. The FAQ speaks of 2 or fewer as well. This spec protects a player with **2 VP or fewer**, counting
**public VP only** (hidden Victory Point cards excluded). Reasons: a player can
drop below 2 (a Poor tile in T-8 can leave a player at 0 VP), and leaving such
a player unprotected defeats the variant's purpose; and the mover must be able
to check legality without seeing hidden cards, as in the expansion's other VP
comparisons (T-4.4 costs, T-7.4 old boot). The other readings (exactly 2,
total VP) are rejected.
Interpretation: the 2020 text protects players next to a *settlement*; the 2025
text says any building. A player with a city has at least 3 VP anyway.
Interpretation: in scenarios with no desert the fallback spot is the one that
scenario defines for "move the robber to the desert": a swamp in T-8 (T-8.6),
off the board in T-7 and T-9 (as for Robber Flees, T-4.3, and T-9.6).
T-10 and T-11 have no robber, so the variant has no effect there.

Combines with everything without further changes.

### T-4.2 Harbors of Catan (Strongest Ports)

Players: any. Adds one 2 VP tile, placed beside the board at setup.

- **Port VP** of a player = 1 for each of their settlements and 2 for each of
  their cities standing on a harbor corner (the VP those buildings are worth).
  With Cities & Knights a metropolis counts 2, like any city (FAQ).
  A harbor won on The Forgotten Tribe (S-9.1) counts only once it is placed (FAQ).
- The first player with 3 or more port VP takes the tile (2 VP).
- Whenever another player's port VP becomes strictly greater than the holder's,
  the tile moves to that player at once. Ties leave it where it is.
- **Win target rises by 1** (11 in the base game). The same +1 applies whenever
  this variant is added to any scenario or other combination (T-5).

Interpretation: when port VP change (for example buildings conquered in T-10
are worth 0), re-evaluate like B-5.2. If the holder falls below 3 and nobody
else has 3 or more, the tile leaves play until a player reaches 3 alone.
Interpretation: only the building's own VP counts; extra VP from Merchant Train
placement (T-9.5) are not port VP.

The 2020 edition calls this "Harbormaster" and uses a card instead of a tile;
the counting is identical (T-13).

### T-4.3 Event cards

Players: any. Replaces the two production dice with a deck.

**Deck construction** (also repeated whenever the New Year card is drawn):

1. Take the 36 non-New-Year cards, shuffle them.
2. Put 5 of them face down as the bottom of the deck, unseen.
3. Put the New Year card face down on those 5.
4. Stack the other 31 cards, face down, over the New Year card.

**Production phase replacement.** At the start of each turn's production,
reveal the top card. First resolve its event (if any), then run production as
if the dice had shown the number on the card (B-4.1, or B-4.2 for 7). If the
revealed card is New Year, build a fresh deck as above, reveal its top card and
resolve that card instead.

Because 5 cards are always buried below the New Year card, the last cards of a
cycle are never seen and distribution is not exactly flat.

Interpretation: with the deck in play no dice are rolled, so the "roll again"
rule for 2 and 12 in T-11.4 has nothing to act on. A drawn 2 or 12 in that
scenario simply produces nothing, since no hex carries those numbers. The
rulebook does not address this combination.

**Card list.** The production number on each card is not printed in the 2025
transcription; the figures below come from the 2020 booklet and its deck
manifest, whose totals match the 2025 card count (36 + 1). Treat the numbers
as an interpretation carried over from 2020.

| Card (2025 name) | Copies | Number(s) | Effect |
|---|---|---|---|
| Robber Attacks | 6 | 7 | Resolve exactly as a rolled 7 (B-4.2). |
| Epidemic | 2 | 6, 8 | This turn, a city on a producing hex yields 1 card instead of 2. |
| Earthquake | 1 | 6 | See T-4.3.1. |
| Good Neighbors | 1 | 6 | Each player passes one resource card of their choice to their left neighbor (a player with none passes nothing). |
| Tournament | 1 | 5 | Whoever has played the most Knights (ties share) gains any 1 resource from the supply. |
| Trade Advantage | 1 | 5 | The holder of Longest Route steals 1 random resource card from any player. |
| Calm Seas | 2 | 9, 12 | Whoever owns the most harbor buildings (ties share) gains any 1 resource from the supply. |
| Robber Flees | 2 | 4, 4 | Move the robber to the desert, no steal. With no desert, remove it from the board. |
| Helpful Neighbor | 2 | 10, 11 | Every player at the top of the VP ranking hands one card of their own pick to some lower-ranked player (the giver names the recipient). A giver with an empty hand skips it. |
| Conflict | 1 | 3 | The Largest Army holder steals 1 random resource card from any player. With no holder, a single player with strictly more played Knights than anyone else may do the same. |
| Plentiful Year | 1 | 2 | Every player gains any 1 resource from the supply. |
| A Beautiful Day | 16 | 3, 4, 5 x2, 6 x2, 8 x4, 9 x3, 10 x2, 11 | No event. |
| New Year | 1 | none | Rebuild the deck, then reveal. |

Check: the numbers sum to the standard 2d6 distribution (1, 2, 3, 4, 5, 6, 5, 4,
3, 2, 1 for 2 through 12).

Interpretation: "you have the tile" in the 2025 Conflict and Trade Advantage
text is read as "the tile holder acts", whoever's turn it is (as in 2020).
Interpretation: Calm Seas counts buildings (a city counts once), not port VP.
Interpretation: Good Neighbors and Helpful Neighbor hand over cards
simultaneously, chosen before any card moves. VP comparison uses total VP.

#### T-4.3.1 Earthquake

Each player turns one of their own undamaged roads sideways, if they have one.
A damaged road still counts for Longest Route. While a player has any damaged
road they cannot build roads. Repair costs 1 brick + 1 wood per road, paid in the
action phase.

- **Settlements.** A damaged road gives no right to settle at its ends. A player
  may settle on such a corner if an undamaged road or a ship of theirs reaches it
  too (FAQ).
- **Bridges** (T-8.3) may be built while a road is damaged, but only from a
  building, a bridge or an undamaged road (FAQ; counting a bridge is our
  reading, since the event never damages one).
- **Ships** may be built while a road is damaged (FAQ).
- **Road Building** may repair a damaged road (FAQ). Interpretation: each repair
  takes the place of one of the card's two roads, and as no road can be built
  until all are repaired, repairs come first.
- **Diplomacy** (C-11.3.1) cannot turn a player's own damaged road into a new one
  (FAQ). Interpretation: they cannot pick it at all; a rival's may be removed.

Open point: the 2025 card bars every settlement beside a damaged road, whoever
builds it. The FAQ asks only whether the builder has another sound way there.
This spec follows the FAQ.

Interpretation: damage is cumulative if a player is hit again before repairing.

**Scenario overrides (2025):**

| Scenario | Override |
|---|---|
| T-7, T-8, T-9 | None, except that Robber Flees follows its no-desert wording. |
| T-10 | Conflict: whoever has strictly the most knights on the board takes 1 random card from an opponent they select. Robber Attacks: the discard step of B-4.2, then the active player takes 1 random card from an opponent they select. Robber Flees: nothing happens. |
| T-11 | Earthquake: a damaged road costs 2 MP to cross (same as no road). Robber Attacks: use T-11.4. Robber Flees: no effect. |

Interpretation: Tournament has no effect in T-10 (no Knight cards exist there)
and only if nobody has played a Knight in T-11 (see T-11.8).

### T-4.4 Catan for Two

Players: exactly 2 real players plus 2 neutral colors. Uses the 3-4 player
variable board (B-3.1). Components: 20 trade tokens.

**Setup**

1. Each player takes 5 trade tokens; the other 10 form a supply.
2. The two unused color sets become the neutral players.
3. Each neutral player places one settlement, no road, on one of two fixed
   corners: the bottom corner of the middle hex of row 1, and the top corner of
   the middle hex of row 5 (these touch row 2 hexes 2-3 and row 4 hexes 2-3
   respectively). The two corners are point-symmetric, one per neutral.
4. Normal starting placement (B-3.2) for the two real players.
5. Each real settlement placed on a corner touching the desert earns 2 trade
   tokens; on a coastal corner, 1. A corner that is both earns 3 (the 3 is
   explicit only in 2020; the arithmetic is the usual reading). This also
   applies to setup placements.

**Production.** Each turn performs two production phases in a row before the
action phase. The second roll must differ from the first; reroll until it
does. Each is resolved fully, including any 7, before the next. The turn's one
development card may be played between the two, for example a Knight to move the
robber (FAQ). Neutral
settlements never receive resources.

**Neutral building.** Each time the active player builds a road, they also
build one free neutral road, and each time they build a settlement they also
build one free neutral settlement, in each case for a neutral of their choice
and obeying the usual placement rules. If no neutral settlement can be placed
legally, they place a neutral road instead. In Rivers of Catan a bridge calls for
a neutral bridge in the same way, or a neutral road if no neutral bridge fits
(FAQ); each neutral has 3 bridges. A road built with a card or with fish counts
too (FAQ). Neutrals never receive gold (FAQ). Cities and development cards do not
trigger neutral building (explicit in 2020). A neutral may take Longest Route.

Interpretation: a neutral road must touch that neutral's own road or building.
A neutral settlement obeys the distance rule and must touch that neutral's own
road (normal placement, B-5.3); so until a neutral has a road leading to a
legal corner, the settlement trigger produces a neutral road instead.
Interpretation: if no legal neutral road exists either, nothing is placed.
Interpretation: neutrals cannot win, hold tiles other than Longest Route, or
trade.

**Trade tokens.** Earned by: settlements on desert/coast (above); and once per
turn, discarding one of your played Knight cards for 2 tokens (this can cost
you Largest Army: recompute per B-7.2, requiring at least 3 and a strict lead).
Spent on one action per turn, in the action phase or before rolling:

| Action | Effect |
|---|---|
| Forced trade | Draw 2 cards blindly from your opponent and hand over 2 cards you pick. An opponent holding a single card loses it, yet you still hand over 2. |
| Move robber | Relocate the robber onto the desert; nothing is stolen. |

Cost: 1 token if your VP are at most the opponent's, otherwise 2. Hidden
Victory Point cards do not count for this comparison. Spent tokens return to
the supply.

Interpretation: if you hold fewer than 2 cards for a forced trade, give what
you have. If the opponent has no cards, the action is not available.

**Event cards.** With T-4.3, draw one card per production phase (two per
turn). A second card with the same number as the first is used as drawn.
(2020 phrased this as "apply the same result twice"; the result is the same.)

**Per-scenario adaptations** are listed inside each scenario section. The
general combination note limits the variant to setups that keep Largest Army
(the Knight-discard token source needs it), yet both editions give a Catan for
Two adaptation for T-10, which has no Knight cards; there the only token
sources are settlements and the T-10.6 compensation.

## T-5 Combining variants and scenarios

- Variants stack freely. Each scenario section lists its adaptations for
  T-4.3 and T-4.4.
- Win target = the scenario's target (T-1), +1 for Harbors of Catan, +1 for the
  old boot (T-7.4). Both can apply: Fishing with Harbors and the boot needs 12.
- Catan for Two does not change the win target.
- The 2025 rulebook defers Seafarers and Cities & Knights combinations to
  online documents; they are not specified here.

## T-6 Gold (shared by T-8, T-10, T-11)

Gold is a count per player. It is not a resource card: it is not part of the
hand for the 7 discard check, cannot be stolen, and is not taken by Monopoly.

| Action | Rule |
|---|---|
| Buy a resource | Hand 2 gold to the supply and pick any one resource from it. At most twice per turn. May use gold received this turn. |
| Trade with a player | Gold may be given or received in domestic trades (B-6) like a resource. |
| Maritime, general | Give 4 identical resource cards, receive 1 gold instead of a resource. |
| Maritime, 3:1 harbor | Give 3 identical, receive 1 gold. |
| Maritime, 2:1 harbor | Give 2 of that harbor's resource, receive 1 gold. |

Interpretation: the 2025 trade-rate table lists a 2:1 gold rate; the 2020
booklet said 2:1 harbors could not buy gold (T-13). Follow 2025. A 2:1 harbor
still requires the matching resource.
Interpretation: gold supply is unbounded for engine purposes; the physical
denominations (5 and 1) are a convenience.

## T-7 Fishing on Catan

Players: 3-4. Win target: 10, or 11 while holding the old boot (+1 with T-4.2).
Components: lake hex, 6 fishing grounds, 29 fish tokens, old boot, 4 aids.

### T-7.1 Board

1. Variable board (B-3.1) with the desert replaced by the lake hex.
2. The lake and 6 random land hexes fill the 7 inner positions: row 2 hexes
   2-3, row 3 hexes 2-4, row 4 hexes 2-3. The other 12 hexes form the outer
   ring. So the lake is never coastal.
3. Number tokens go on all 18 land hexes in the usual order (none on the lake;
   the lake instead carries the fixed numbers 2, 3, 11, 12).
4. One random fishing ground goes on each of the six frame spots shown in the
   setup figure: roughly above row 1's middle hex, at the right of row 2, at
   the right of row 4, below row 5's middle hex, at the left of row 5 and at the
   left of row 1. (Positions read from an illustration; approximate.) Each
   ground has a fixed number: 4, 5, 6, 8, 9, 10.
5. Fish tokens plus the old boot are mixed face down as a draw pile.
6. The robber starts off the board and enters on the first 7 or Knight.

Each fishing ground touches several coastal corners (3 per the 2020 text;
treat as 3). A building on such a corner is "adjacent to" that ground.

### T-7.2 Starting bonus

A player whose second starting settlement touches a fishing ground or the lake
receives 1 random fish token on top of the usual starting resources.
Interpretation: one token regardless of how many grounds are adjacent.

### T-7.3 Fish production

- A fishing ground produces on its number. The lake produces on 2, 3, 11 or 12.
- Each adjacent settlement yields 1 random fish token, each city 2.
- Tokens are drawn singly, in seat order, with the player on turn drawing first.
- A drawn old boot is revealed and placed face up. Fish tokens stay hidden.
- If the draw pile empties, shuffle the spent tokens into a new pile.
- Hand limit: at most 7 fish tokens, not counting the boot. Once per turn, a
  player at 7 who would receive more may swap one of their fish tokens for a
  fresh draw, and then stops drawing.
- A building touching both a harbor and a fishing ground gains both benefits.

The robber may sit on the lake and then blocks all four of its numbers. It may
not be placed on a fishing ground.

### T-7.4 Old boot

The holder needs 1 more VP to win (not a negative VP). During their own turn
the holder may hand the boot to a player whose VP is at least theirs
(Victory Point cards in hand not counted). It follows that a player alone in
the lead cannot pass it (2020 says so outright). The boot is not a fish token
and is not part of the 7-token limit.

### T-7.5 Spending fish

During your turn, any number of times, you may buy these actions. Each
purchase is paid by discarding fish tokens whose total fish is at least the
price; any excess is lost, and one token cannot be split across purchases.

| Fish | Action |
|---|---|
| 2 | Take the robber off the board (it returns on the next 7 or Knight). No steal. |
| 3 | Take 1 card at random from the hand of an opponent you name. |
| 4 | Gain any single resource from the supply. |
| 5 | Build one road for free, following B-5.1. |
| 7 | Take one development card for free (B-5.5). |

Fish tokens sit outside the hand: they are ignored by the 7 discard check,
and can be neither stolen nor traded.

### T-7.6 Adaptations

| With | Change |
|---|---|
| T-4.4 Catan for Two | No trade tokens. Each player starts with 5 fish tokens: two 1-fish, two 2-fish, one 3-fish. Fish arrive only from production, not from the T-7.2 start bonus or any other source. The player with strictly fewer VP pays 1 fewer fish per action. |
| T-4.3 Event cards | Robber Flees removes the robber from the board (no desert exists). |
| 5-6 players | T-12.3. |

Interpretation: the discounted price never goes below 1 fish.

## T-8 Rivers of Catan

Players: 3-4. Win target: 10 (11 with T-4.2). Components: 2 river tiles,
12 bridges, gold, 1 Wealthiest tile, 4 Poor tiles.

### T-8.1 Board

Use the 3-4 player variable frame. Remove 2 hills, 2 pastures, 2 mountains and
the desert from the base hexes. The 7 river hexes plus the 12 remaining base
hexes (1 hills, 4 forest, 2 pasture, 4 fields, 1 mountains) make 19.

River hexes: a 4-hex strip (mountains, hills, pasture, swamp) and a 3-hex strip
(mountains, hills, swamp). Fixed positions (row, then hex left to right;
"open" = random remaining hex; positions read from an illustration):

| Row | Contents, left to right |
|---|---|
| 1 | O O O |
| 2 | Rm O Rm O |
| 3 | O Rh O Rh O |
| 4 | O Rp O Rs |
| 5 | O Rs O |

Key: O = open (random remaining hex); Rm, Rh, Rp, Rs = river mountains,
hills, pasture, swamp.

The 4-hex strip is the left chain (row 2 hex 1, row 3 hex 2, row 4 hex 2,
row 5 hex 2); the 3-hex strip is the right chain (row 2 hex 3, row 3 hex 4,
row 4 hex 4).

Tokens: set aside the 2. Place the other 17 in the usual order from a corner
hex, skipping swamps, then put the 2 on the same hex as the 12. That hex
produces on both 2 and 12. Swamps produce nothing. The robber starts on either
swamp (the setup figure shows it on the row 4 swamp). Gold and the Wealthiest
tile go beside the board. Each player takes their 3 bridges and 1 Poor tile:
everyone starts with 0 gold, so everyone starts tied for least and holds a
Poor tile (T-8.5) until setup placements change that.

### T-8.2 Setup placements

Normal starting placement with these changes:

- A road may never be built on a bridge site.
- Each settlement on a corner touching a river hex earns 1 gold; each road on
  an edge touching a river hex earns 1 gold. (1 gold per piece, however many
  river hexes it touches; upgrading a settlement to a city earns nothing: 2020.)
- Evaluate the wealth tiles (T-8.5) afterwards.

### T-8.3 Bridges

- Cost: 2 brick + 1 wood. Worth 0 VP. Each player has 3.
- Placed on an empty bridge site (an edge the river crosses or meets).
- Must connect to the player's own road, settlement or city, and may not pass
  an opponent's building (like B-5.1). A damaged road does not connect it
  (T-4.3.1).
- A bridge counts as a road for Longest Route (B-5.2). 2020 also treats it as a
  road for settlement building; this spec therefore lets a bridge carry road
  connection both ways (roads, bridges and settlements may attach to it).
- Building one earns 3 gold.
- The Road Building card (B-7.3) cannot place bridges.

Interpretation: the 2020 text counts 7 bridge sites on its own (different)
river layout and defines a site as a path the river crosses; the 2025 text
names no number and also counts edges the river only meets. The 2025 setup
picture shows each river leaving every river hex by one side: into the next
hex of its strip, which is its lower-right side, or from a swamp into the
sea, by the lower-left side on the left strip and the right side on the
right one. Each mountains hex holds the river's spring. This spec takes those
sides as the bridge sites, 7 in all (4 on the left strip, 3 on the right),
matching the 2020 count.

### T-8.4 Gold

Gold income: 1 for each road or settlement built on a river hex (after
setup too), 3 for each bridge. Spending and trading follow T-6, including the
Rivers-specific 2025 maritime table. No player starts with gold.

### T-8.5 Wealth tiles

Evaluate whenever any gold total changes.

- **Wealthiest tile (+1 VP):** held by the player with strictly the most gold.
  If two or more tie for most, the tile is in the supply.
- **Poor tile (-2 VP):** each player tied for the fewest gold holds one,
  including everyone at 0. A player who stops being lowest returns it.

Edge case: if everyone ties, everyone holds a Poor tile and no one the
Wealthiest tile. The 2025 set has 4 Poor tiles, which covers 4 players.

### T-8.6 Adaptations

| With | Change |
|---|---|
| T-4.4 Catan for Two | A settlement on a swamp corner earns 2 trade tokens besides its gold. Effects that move the robber to the desert use a swamp instead. Building a bridge means building one for a neutral too (T-4.4). |
| T-4.3 Event cards | Robber Flees removes the robber from the board. |
| 5-6 players | T-12.4. |

## T-9 Merchant Trains

Players: 3-4. Win target: 12 (13 with T-4.2). Components: watering hole
hex, 22 wagons, aids.

### T-9.1 Board

Variable board with the desert replaced by the watering hole, placed in the
center (row 3 hex 3). All 18 other hexes are random, and all 18 tokens go on
them as usual. The robber starts off board and enters on the first 7 or Knight;
it may then go to any numbered hex, not the watering hole (2020).

### T-9.2 Earning a wagon

A player who builds at least one building (settlement or city) in their action
phase earns exactly one wagon for that turn, however many buildings they built.
Setup placements earn none.

### T-9.3 Voting round

Held at the end of the turn, if a wagon was earned and the supply has one.

1. Seat by seat, the player on turn going first, each player may lay
   any number of wool and/or wheat cards face up. At least one card is needed
   to take part. Each card is one vote. Each player bids once and cannot add
   cards later in the round (2020).
2. All of a player's votes are assigned to a single legal location; votes
   cannot be split.
3. Resolve in order: a player holding a majority of all votes picks the
   location; failing that, the location with the highest vote total gets the
   wagon; failing that, the top individual voter picks; failing that, the
   active player picks, even with no bid.
4. All bid cards return to the supply.

Interpretation: "majority" means more than half of all votes cast (the 2020
text: more than all others combined).

### T-9.4 Placing wagons

- A wagon lies on one edge, which may already carry a road but not another
  wagon. It has a front and a back.
- There are 3 starting locations: the edges that lead away from the watering
  hole at three alternate corners of it (in the 2025 figure: its upper-left,
  upper-right and bottom corners). The first wagon of a train goes on one of
  these, pointing away; each train uses a different start.
- Every other wagon extends a train from its front, laid on an adjacent edge,
  pointing away from the last wagon.
- A train's first wagon may not lie on an edge of the watering hole itself;
  a train that later comes back to the hole may run along its edges (2020).
- Trains never branch. When two trains meet at a corner they merge into one
  train from the next wagon placed (2020). A train is finished when it cannot
  be extended; if the supply empties all trains stop.
- Legal locations at any time: the free start edges and the extension edges
  of each unfinished train (at most 2 per train).

Interpretation: coastal edges are legal for extension (2020 states it).

### T-9.5 Effects

- A road on the same edge as a wagon counts as 2 edges toward Longest Route
  (B-5.2). Wagons alone form no route.
- A settlement or city on a corner that touches two wagons is worth +1 VP
  (so a settlement is worth 2, a city 3). The bonus is flat, not per pair.

Interpretation: "between two wagons" = at least two wagon-bearing edges meet at
that corner.

### T-9.6 Adaptations

| With | Change |
|---|---|
| T-4.4 Catan for Two | Each voting round places 2 wagons. The player with more votes places both, on two different trains. On a tie each player places one, active player first. The robber's desert destination becomes "off the board". |
| T-4.3 Event cards | Robber Flees removes the robber (as the rule for no desert). |
| 5-6 players | T-12.5. |

## T-10 Barbarian Attack

Players: 3-4. Win target: 12 (13 with T-4.2). Components: castle hex,
24 knights, 36 barbarians, gold, 26 scenario development cards (4 Capture,
14 Knighthood, 4 Swift Knight, 4 Treason). Not used: the base development
cards, Largest Army, the robber, one forest hex, one 11 token.

### T-10.1 Board

19 hexes: the 18 remaining base hexes plus the castle. Outer ring (12) = desert,
castle, and 10 random hexes (2 hills, 2 forest, 3 pasture, 2 fields, 1 mountains).
Inner (7) = 1 hills, 1 forest, 1 pasture, 2 fields, 2 mountains. Fixed number
tokens:

| Row | Hexes (R = outer, I = inner) |
|---|---|
| 1 | R 3, R 8, desert |
| 2 | R 9, I 4, I 5, R 10 |
| 3 | R 12, I 6, I 10, I 8, R 11 |
| 4 | R 4, I 9, I 3, R 5 |
| 5 | castle, R 6, R 2 |

(Positions read from an illustration.) The outer numbered hexes, each with a
distinct number, are the **coastal hexes**; the desert and castle are not.
Barbarian placement: one on the 2 hex, one on the 12 hex; the other 34 stay in
supply. The development cards are shuffled into a deck.

Starting placement (B-3.2) changes: the second placement is a city, not a
settlement. The resources collected are 1 card per adjacent hex (no doubling).
Players start at 3 VP and with no gold.
Interpretation: setup placements trigger no barbarian attack. Neither edition
says so outright, but both describe attacks as part of a normal turn (2025
puts them under the action phase), and no setup figure shows extra barbarians.

The castle has 6 edges. Opposite edges share a color class: upper-left and
lower-right (purple, die 1 or 6); upper-right and lower-left (green, 2 or 5);
right and left (brown, 3 or 4).

### T-10.2 Rolling a 7

No production. Players with more than 7 cards discard half (B-4.2 step 1).
There is no robber step. The roller then steals 1 random resource card from
any player of their choice (no adjacency needed).

### T-10.3 Barbarian attack

Triggered immediately, interrupting the turn, each time a player places a
building (new settlement or city upgrade). If the barbarian supply is empty no
attack happens. Otherwise:

1. Roll the dice until the total is not 7. Find the coastal hex with that
   number. If it is not conquered and holds fewer than 3 barbarians, add one
   from the supply. (If it is already full or conquered, nothing is added and
   there is no reroll.)
2. If the supply still has a barbarian, repeat, requiring a non-7 total that
   differs from the first.
3. If the supply still has a barbarian, repeat once more, requiring a non-7
   total differing from both earlier results.

**Conquered hex.** A hex that reaches 3 barbarians is conquered: turn its token
face down. It no longer produces, receives no more barbarians, and nothing may
be built on its edges or corners.

**Conquered building.** A settlement or city touching no unconquered land hex
(only conquered hexes and the sea) is conquered: stand it on end. It gives 0 VP
and its harbor cannot be used. Buildings touching the desert or castle can
never be conquered. A conquered building cannot be upgraded because its corner
is blocked.

Open point: the ban covers every corner of a conquered hex, so read literally
it also stops a city upgrade on a corner that a conquered hex shares with
unconquered hexes (the settlement there is not conquered). 2020 words the ban
as roads and settlements only. This spec follows the 2025 wording: no
settlement, city or road on any edge or corner of a conquered hex while it
stays conquered.

### T-10.4 Development cards

Buying a development card (B-5.5) forces an immediate play and discard; any
number can be bought per turn, one at a time. This does not use up the normal
one-card-per-turn limit. If the deck empties, reshuffle the discards.

| Card | Effect |
|---|---|
| Capture | Remove one barbarian from any coastal hex and keep it as a prisoner. If no coastal hex holds a barbarian, discard the card and draw a replacement. |
| Knighthood | Put a knight from your stock on a free castle-hex edge. |
| Swift Knight | Put a knight from your stock on any free edge. |
| Treason | Take 2 gold. Move 2 barbarians from two different coastal hexes to two other unconquered coastal hexes; if the board has too few, bring the rest from the supply. |

Removing a barbarian from a conquered hex (Capture or Treason) un-conquers it:
turn the token up and stand up adjacent conquered buildings. A move that puts
a third barbarian on a hex conquers it. A hex already holding 3 cannot receive
one.

Interpretation: "two other hexes" means two distinct destinations differing
from the two sources.
Interpretation: if a player has no knight left in stock when a placement card
is played, nothing is placed.

### T-10.5 End of turn

After the action phase, in this order.

**Move knights.** Each knight of yours may move up to 3 edges, or up to 5 if you
spend 1 wheat for that knight. Movement is edge to adjacent edge (edges sharing
a corner), ignoring roads, buildings and other knights along the way. A knight
must end on an edge with no knight and not on a castle-hex edge. A knight
currently on a castle edge has to move.

**Expel barbarians.** Check each coastal hex in clockwise order starting with the
"4" hex next to the castle. For this board the order is 4, 12, 9, 3, 8, 10, 11,
5, 2, 6 (derived from the layout). A hex is liberated when it has at least 1
barbarian and strictly more knights on its edges than barbarians. A knight on an
edge shared by two hexes is on both.

For each victory:

1. **Prisoners.** The barbarians on the hex become prisoners. A player with a
   knight on the hex is involved.
   - One involved player takes all.
   - With several involved: each takes 1. If any are left over (this means
     two involved and three barbarians), the involved player with more
     knights there takes it; on a tie, each rolls and the highest takes it,
     the other getting 3 gold.
   - With fewer prisoners than involved players: each rolls; prisoners go to
     the highest rolls in order (rerolling ties). Involved players left
     without a prisoner each get 3 gold.
2. **Liberate.** Turn the hex's token face up; stand up adjacent conquered
   buildings.
3. **Knight losses.** An involved player rolls a die; it selects an edge
   orientation by the castle table in T-10.1. Every knight on that hex whose
   edge has that orientation returns to its owner's stock, and that owner
   takes 3 gold per knight lost.

Prisoner VP: every full pair of prisoners held is worth 1 VP; an odd one is 0.

Interpretation: the 2025 text does not say who rolls for knight losses; the
2020 text says one of the involved players. Use that.
Interpretation: the orientation of an edge on the board is its direction class
(three classes in the hex grid), matched to the castle's drawn directions.

### T-10.6 Adaptations

| With | Change |
|---|---|
| T-4.4 Catan for Two | After the first knight of the game is built, the builder places a free neutral knight. Either player may move it on their turn, after moving their own knights. Placing a settlement and its neutral settlement triggers two attacks, yours first. The trade-token "move robber" action (usual cost, 1 or 2 tokens) instead shifts one barbarian between two different coastal hexes. In prisoner rolls the neutral knight counts as a fixed 3; if you get no prisoner, take 2 gold and 1 trade token. The neutral knight is never removed; each of your knights lost gives 2 gold and 1 trade token instead of 3 gold. |
| T-4.3 Event cards | See T-4.3.1. |
| 5-6 players | T-12.6. |

Interpretation: Catan for Two starting tokens use only settlements, so a
starting city might not earn tokens at all. The rulebook is silent; usual
reading: no tokens for cities.
Open point: where the neutral knight goes. 2020 puts it on a castle edge;
2025 only says it follows normal placement rules, and a knight can normally
enter by Knighthood (castle edge) or Swift Knight (any free edge). This spec
places it on a free castle edge, as in 2020.
Interpretation: the barbarian moved with trade tokens may not land on a hex
already holding 3 (the general T-10.4 limit); landing as the third conquers.

## T-11 Traders & Barbarians (scenario)

Players: 3-4. Win target: 13 (14 with T-4.2). Components: 3 commodity
hexes, 36 commodity tokens, 9 X markers, 3 barbarians, per player 1 wagon
board with cube and wagon, 25 development cards, gold. Not used: the base
development cards, Longest Route, the robber, a pasture, a fields hex, the
desert, the 2 and 12 tokens.

### T-11.1 Board

Terrain: 3 hills, 4 forest, 3 pasture, 3 fields, 3 mountains, plus the quarry,
castle and glassworks. 16 land hexes receive the other tokens (none on
commodity hexes; no 2 or 12). Fixed commodity hexes:

| Row | Hex |
|---|---|
| 1 | hex 3: quarry |
| 3 | hex 1: castle |
| 5 | hex 3: glassworks |

The rest are random. Each commodity hex sits in an island corner, turned so
that its 3 path-free sides face the frame; those 3 sides carry the X markers
(quarry: upper-left, upper-right, right; castle: upper-left, left, lower-left;
glassworks: right, lower-right, lower-left). The 3 barbarians start on 3 fixed edges:
between row 1 hex 2 and row 2 hex 3; between row 3 hex 2 and row 4 hex 1; on the
edge between row 4 hexes 3 and 4 (approximate, from the illustration).

### T-11.2 Commodity hexes and tokens

Each commodity hex has a central plaza joined to 4 of its corners by interior
paths. Roads may use the interior paths but never the edges with X markers;
settlements may use the 4 land corners (distance rule applies) but never the
plaza.

| Hex | Accepts | Source of |
|---|---|---|
| Quarry | tools | sand, marble |
| Glassworks | sand | glass, tools |
| Castle | marble, glass | tools, sand |

Each hex has a face-down stack of 12 tokens, 6 of each commodity it provides
(the token back shows its source hex).

### T-11.3 Setup

Starting placement (B-3.2) changes as in T-10.1: the second placement is a city,
1 card per adjacent hex. Each player also takes 5 gold, a
wagon board with the cube on level 1, and puts their wagon on their city's
corner.

### T-11.4 Production

- A roll of 2 or 12 is rolled again (no hex has them).
- A 7: no production; discard as B-4.2 step 1; then the roller moves a
  barbarian to an edge not holding one. If that edge has a road, the roller
  steals 1 random resource card (not gold) from its owner.

Barbarians may stand on edges with or without roads, one per edge. Roads may
be built on barbarian-occupied edges.

### T-11.5 Wagon board

| Level | 1 | 2 | 3 | 4 | 5 |
|---|---|---|---|---|---|
| Movement points | 4 | 5 | 6 | 7 | 7 |
| Drive-off rolls | none | 6 | 5-6 | 4-6 | 3-6 |
| Gold per delivery | 1 | 2 | 3 | 4 | 5 |
| Cost to reach this level | n/a | wood, wool, ore | wood, wool, ore | 2 wood, wool, ore | 2 wood, wool, ore |

Upgrade costs: the first upgrade (1 wood + 1 wool + 1 ore) is confirmed by the
2025 worked example; the other three were read from a picture of the board,
so treat them as less certain: the second also costs 1 wood + 1 wool + 1 ore,
the third and fourth cost 2 wood + 1 wool + 1 ore each. Reaching level 5 also
grants 1 VP. Upgrades are bought in the action phase, one level at a time
(2020: during trading and building); the new column applies from that turn's
end-of-turn phase. The drive-off range applies only from level 2.

### T-11.6 Moving a wagon (end of turn)

Optional. Move from corner to adjacent corner. Spend MPs for each edge:

| Edge | MP |
|---|---|
| No road | 2 |
| Your own road | 1 |
| Another player's road | 1, and you pay that player 1 gold |
| Barbarian on the edge | +2 more |

- You cannot cross an edge you cannot pay for in full.
- Buildings and other wagons do not block.
- Once per move spend 1 wheat for +2 MP, usable at any time during the move,
  even after the regular MPs are used up (2020). Points cannot be bought ahead
  for a later turn (FAQ).
- You may stop at any corner. Unused MPs are lost. Entering a plaza ends the
  move.
- **Drive off:** at a corner touching a barbarian, roll a die; if it is in the
  level's range, move that barbarian to any edge without one (no steal). You may
  keep moving. Each barbarian can be tried once per turn. Once the wagon's
  movement has ended none can be (FAQ).

Interpretation: a barbarian may stand on any side a road could go on,
interior paths included, never on a side with an X marker. A wagon never
takes a side with an X marker either: it would lead only to a corner
nothing can use.
Interpretation: a drive-off may be tried before the first step too, and starting
one ends the action phase as a step does. The movement has ended when the wagon
is in a plaza or has no points left, and no further move from Swift Journey is
to come. Buying points with wheat takes it up again.

Open point: the FAQ says a barbarian may not be driven off unless the wagon then
uses the path. The 2025 book says only that the wagon may keep moving. This spec
follows the book, as a player cannot be held to a step they may no longer be able
to pay for.

Open point: the 2025 rule text and 2020 allow the wheat boost once per turn,
but the 2025 Traders & Barbarians player aid prints it as usable up to twice
per turn. The FAQ explains the second: a Swift Journey move has to be paid for
again. This spec follows it: once per move.

### T-11.7 Commodities

On ending a move in a plaza:

1. If your wagon carries a token this hex accepts: turn it face down in your
   area (1 VP) and take gold per your level.
2. If your wagon is then empty, draw the top token from this hex's stack and
   place it face up on your board. You carry only one token at a time.

A token the plaza does not accept stays on the wagon. A player with no token
who reaches any plaza draws one.

Interpretation: a stack that is empty yields nothing.
Interpretation: delivery is made whenever the hex takes the token. 2025 says
"may", but delivering is never worse (it adds a point and gold and frees the
wagon for a new token), so the engine does not ask.

### T-11.8 Development cards

| Card | Count | Effect |
|---|---|---|
| Knight | 16 | Relocate a barbarian onto a barbarian-free edge. Landing on a road lets you draw one random resource from that road's owner. |
| Road Building | 3 | Build 2 free roads. |
| Swift Journey | 3 | After your wagon move this turn, move again. |
| Victory Point | 3 | 1 VP each. May be played at any time, even when bought this turn, to win. Otherwise keep them hidden. |

B-7 timing limits otherwise apply.

Interpretation: Largest Army is not removed by the rulebook, so these Knights
count toward it as played cards (B-7.2) and can be discarded in T-4.4. The
2025 text does not say either way.
Interpretation: a second wagon move from Swift Journey restores the full MP
budget, and wheat may be spent again for it (FAQ). The card may also be
played after the first move has reached a plaza (FAQ). The second move begins when
the first has ended in a plaza or cannot pay for the next side; the first
move's unused points are then lost.

### T-11.9 Adaptations

| With | Change |
|---|---|
| T-4.4 Catan for Two | A settlement on a commodity-hex corner earns 1 trade token (even in setup). The Move Robber action instead moves a barbarian to an edge with neither road nor barbarian. Gold paid for crossing neutral roads is split: half (rounded up) to the supply, half (rounded down) to the other player. |
| T-4.3 Event cards | See T-4.3.1. |
| 5-6 players | T-12.7. |

Open point: the 2025 Catan for Two text pays for the barbarian move with
"1 commodity token", while 2020 pays with trade tokens. This spec reads the
2025 wording as a slip and charges trade tokens at the usual 1-or-2 cost
(T-4.4); paying with a carried commodity is rejected.

## T-12 Five and six players

### T-12.1 Paired turns

Same as B-9.1: player 1 plays a full turn; player 2 (third seat to the left)
gets just the action and end-of-turn phases. Player 2 does not trade with
other players (trading with the supply is fine). Win checks apply to each
player at their own phases; if player 1 wins, player 2 never plays. Development
cards bought in one role can be played in the other. Player 2 may use fish,
gold, wagon boards, knights and the old boot normally. Variants (T-4) are not
addressed in the 5-6 book. The special building phase (B-9.2) is not used: the
2025 book has paired turns only.

### T-12.2 Added components

| Item | Add-on |
|---|---|
| Paired player markers | 2 |
| Barbarians | 12 |
| Gold | 20 (8 x 5, 12 x 1) |
| Wagons (Merchant Trains) | 11 |
| Watering holes | 1 |
| Castle hexes (Barbarian Attack) | 1 |
| Knights | 12 |
| Fishing grounds | 2 (numbers 5 and 9) |
| Lake | 1 (numbers 4 and 10) |
| Fish tokens | 14 (4 x 1, 5 x 2, 5 x 3) |
| River tile | 1 (3 hexes: mountains, pasture, pasture) |
| Poor tiles | 2 |
| Bridges | 6 |
| Commodity hexes | 5 (2 quarries, 2 glassworks, 1 castle) |
| Commodity tokens | 18 (6 of each source) |
| Frame pieces | 2 |
| Wagon boards, cubes, wagons | 2 each |
| Development cards (T&B) | 12 |

Use the 5-6 frame and token set (28 tokens).

### T-12.3 Fishing

Frame from all pieces. Both lakes replace the 2 deserts; the 2 lakes and 12
random hexes fill the 14 inner positions. Add a fishing ground to every frame
section lacking a harbor (8 in all: the 6 base grounds plus the 5 and 9).
Fish tokens: 43 plus the boot. Two lakes exist, one producing on 2, 3, 11 and
12, the other on 4 and 10; the robber may stand on either. Player 2 may spend
fish and pass the old boot in their action phase.

Where the setup picture puts the eight grounds, clockwise: above the top row,
between its second and third hexes, right of rows 1, 3 and 6, below the
bottom row, and left of rows 7, 5 and 3. Each touches three coastal corners.

### T-12.4 Rivers

Return 2 hills, 3 pastures, 3 mountains and 2 deserts. Place three strips
(10 river hexes). All 28 tokens are used, skipping swamps; the "2 on the 12"
rule does not apply.

| Row | Contents, left to right |
|---|---|
| 1 | O Rs O |
| 2 | O Rh O O |
| 3 | O Rm O O O |
| 4 | O Rm O Rm Rp Rp |
| 5 | O Rh O O O |
| 6 | O Rp O O |
| 7 | O Rs* O |

Same key as T-8.1; the starred swamp holds the robber at the start. The
3-hex base strip (swamp, hills, mountains) runs down from row 1 hex 2 to row 3
hex 2; the 4-hex base strip (mountains, hills, pasture, swamp) runs down from
row 4 hex 2 to row 7 hex 2; the 5-6 strip (mountains, pasture, pasture) fills
row 4 hexes 4-6. The 20 open hexes are 3 hills, 6 forest, 3 pasture, 6 fields
and 2 mountains.

Bridge sites, read from the setup picture as in T-8.3, are the sides each
river leaves its hexes by, 10 in all: the 3-hex base strip runs up the island,
by the upper-right side of its mountains and hills and the upper-left side of
its swamp; the 4-hex one runs down as in T-8.1; the 5-6 strip runs right, by
the right side of its first two hexes and the upper-right side of the last.

Poor tiles total 6. Player 2 may spend gold as normal.

### T-12.5 Merchant Trains

Return both deserts; two watering holes at row 3 hex 2 and row 5 hex 4. Six
start edges. When player 2 builds, they run their own voting round and count
as the active player.

### T-12.6 Barbarian Attack

Return a forest, a pasture, the 2 and 12 tokens (one of each), the development
cards, Largest Army and robber. Two castles and two deserts as shown; both
castles are turned the same way, so their edge colors (T-10.1) agree. Supply:
48 barbarians; the two added colors take 6 knights each.

| Row | Hexes (R outer, I inner) |
|---|---|
| 1 | R 12, R 9, R 3 |
| 2 | R 4, I 5, I 10, R 8 |
| 3 | R 5, I 11, I 6, I 3, desert |
| 4 | castle, I 8, I 10, I 4, I 6, castle |
| 5 | desert, I 3, I 8, I 11, R 9 |
| 6 | R 6, I 4, I 9, R 10 |
| 7 | R 2, R 5, R 11 |

Outer random: 3 hills, 3 forest, 2 pasture, 2 fields, 2 mountains. Inner random:
2 hills, 2 forest, 3 pasture, 4 fields, 3 mountains. Two coastal hexes carry 5
and two carry 9, so a roll of 5 or 9 adds a barbarian to each (an attack can
add up to 5). Expel check starts at the "5" next to the castle, clockwise; the
order derived from the layout is 5, 4, 12, 9, 3, 8, 9, 10, 11, 5, 2, 6.
Open point: whether the game starts with a barbarian on the 2 and the 12. The
5-6 book defers to the 3-4 rules but its setup picture shows no barbarians.
This spec applies the 3-4 start (one barbarian each on the row 7 "2" and the
row 1 "12"). Interpretation: each of two hexes with a rolled number is handled
separately (either may be full or conquered).

### T-12.7 Traders & Barbarians

37 hexes (rows 4-5-6-7-6-5-4) on the 5-6 frame plus the 2 added frame pieces:
7 commodity hexes, 2 deserts, and all 28 other terrain hexes of the base and
5-6 sets (unlike T-11, no pasture or fields hex is left out). The commodity
hexes are the 3-4 quarry and glassworks, the 2 added quarries and 2 added
glassworks, and the added castle; the 3-4 castle hex is not used. Layout
(X = three outward X markers, the 4-path type; others have 6 paths):

| Row | Hexes |
|---|---|
| 1 | quarry (X), 6, 10, glassworks |
| 2 | 4, desert, 3, 12, 8 |
| 3 | 3, 5, 10, 5, 9, 11 |
| 4 | glassworks, 8, 12, castle, 2, 6, quarry |
| 5 | 11, 9, 4, 9, 5, 3 |
| 6 | 6, 2, 11, desert, 4 |
| 7 | quarry, 10, 8, glassworks (X) |

Still 3 barbarians (starting edges as drawn: row 1 between the 10 and 12 below,
row 4 between the 8 and the 11, and beside the row 6 desert). 2 and 12 produce
normally (no reroll). Commodity stacks are by type: all quarries share one
stack of 18, all glassworks another; the castle has 18. Shuffle the 12 added
development cards into the deck (per 2020 manifest: 6 Knight, 3 Road
Building, 3 Swift Journey). Roads and settlements may use commodity hex
paths as drawn: 4 interior paths on the X hexes, 6 on the others. Player 2 may
spend gold, upgrade and move their wagon. Only the two 4-path hexes carry X
markers (6 in play). The 6-path hexes have no X edges: roads may use all their
edges and paths, and settlements all their corners (never the plaza), which
is what lets players reach the harbors beside them (2023 says so outright).

## T-13 Edition differences

| Topic | 2020 | 2025 |
|---|---|---|
| Names | Fishermen, Caravans (camels, oasis), Harbormaster, Poor/Wealthiest Settler, Intrigue, baggage train cards | Fishing on Catan, Merchant Trains (wagons, watering hole), Strongest Ports, Poor/Wealthiest Catanian, Capture, wagon board |
| Harbors win target | explicit per scenario | base +1 |
| Event deck | Neighborly Assistance, Catan Prospers; Conflict ties ignored; Trade Advantage falls back to most roads; Calm Sea counts harbors | Helpful Neighbor, A Beautiful Day; Conflict by tile or strict leader; no fallback; Calm Seas counts buildings |
| Catan for Two with events | draw two cards | same, spelled out |
| Fishing | shortage means nobody receives fish; lake off the coast; cap swap | refill from discards; boot-passing in own turn |
| Gold and 2:1 harbors | 2:1 gives no gold | 2:1 gives 1 gold for 2 |
| Poor tiles | 3 | 4 |
| Rivers layout | two horizontal strips (rows 2 and 4) | two vertical-ish strips (see T-8.1) |
| Caravan voting | need a bid to negotiate; majority or coalition | single majority, location tally |
| Knight loss pairing | die 1/4, 2/5, 3/6 | die 1/6, 2/5, 3/4 |
| T&B board | 5 baggage train cards per color | wagon board with cube |
| 5-6 | 2023 booklet: paired turns, but T&B player 2 may not buy with gold | 2025: player 2 may buy with gold |
| Dev cards in T-10 | Intrigue x4 | Capture x4 |
| Event deck options | New Year may optionally be shuffled into the bottom 5; or play all 36 cards and reshuffle, without New Year | fixed construction only |
| Friendly Robber | protects players next to a settlement | next to any building |
| Fishing start bonus | second settlement next to a fishing ground | fishing ground or lake |
| Robber entry (T-7, T-9) | first 7 only | first 7 or Knight |
| Old boot passing | after the production roll | any time in your turn |
| T&B Knight cards | 15 in the manifest (25 cards in all is stated, but the manifest adds up to 24) | 16, total 25 |
| T&B delivery | mandatory at the matching plaza | optional |
| 5-6 Barbarian Attack expel order | from either castle, each side of the island in turn | from the "5" beside a castle, once round clockwise |
| 5-6 T&B commodity stacks | each type split into 3 piles, any pile may be drawn | one stack per type |

## T-14 Engine status

The engine (`server/engine/`) has all four variants, gold, and all five scenarios for 3-6 players: Fishing on Catan (T-7),
Rivers of Catan (T-8), Merchant Trains (T-9), Barbarian Attack (T-10) and
Traders & Barbarians (T-11), with their 5-6 boards (T-12).
All five can also be played with Cities & Knights (X-17 to X-21), and any two of
them together (X-1 to X-10), or all five (X-11). Fishing on Catan can be
played on the sea maps (X-13), Traders & Barbarians on three of them (X-12),
Merchant Trains on five (X-14), Rivers of Catan on five (X-15) and Barbarian
Attack on six (X-16).
The status of these is in X-26.

- Catan for Two (T-4.4): option `duel` (`duel.go`, bots in `bot_duel.go`, page
  in `static/js/duel.js`), for exactly 2 seats on the standard board, alone or
  with any scenario here, and with the event deck, harbor masters and Friendly
  Robber. Not with a sea map, Cities & Knights, the beginner board or an
  Explorers & Pirates scenario.
  - Table state is `State.Duel`: the token supply, the two neutrals (color,
    pieces left, route length), which of them holds the longest route, and what
    the turn has used. A player's tokens are `Player.TradeTokens`; all of it is
    public. Tokens earned stop at what the supply has.
  - A neutral's piece is `Neutral` with its number, 1 or 2, in `Side`. Where
    one may build, and its route, are worked out on a copy of the board where
    it owns its pieces (`neutralBoard`), with the players' own rules.
  - A road (bought, or free from a card or fish) asks `neutral_road`, a
    settlement `neutral_settlement` (or `neutral_road`); the answer names the
    neutral as `target`. A bridge asks `neutral_bridge` (or `neutral_road`). A
    single legal place is filled without asking. Setup pieces bring nothing.
  - Both productions are the move `roll`: after the first is resolved the phase
    is `roll` again, with nothing to do but play a development card or roll.
    Trade tokens wait for the action phase.
  - Moves `forced_trade`, `send_robber`, `cash_knight`; `legal.duel` says which
    are open and the price. With two swamps the player picks one.
  - Fishing: `legal.fish_prices` has each seat's own prices.
  - Merchant Trains: a vote there names no place. If only one train has room
    left for the second wagon, it is not placed.
  - Barbarian Attack: the neutral knight may move once none of the player's own
    knights has to leave the castle, and after it moves theirs stay put. The
    prisoners it wins leave the game.
  - Traders & Barbarians: the toll split (half up to the supply) is counted over
    the neutral roads of one wagon move.

- Five and six players (T-12): each scenario file holds a plan for the 3-4
  board and one for the 5-6 board, picked by the seats the game starts with
  (`riversPlan`, `fishingPlan`, `siegePlan`, `commercePlan`; the trains have
  `trainHolesLarge`). `Options.Normalize` sets the board to `large`, or `huge`
  for Traders & Barbarians, and drops the special building phase, which a new
  game with any scenario refuses. A table can still turn paired turns off.
  - A lake's numbers are `Hex.Lake`, as the two differ.
  - A vote for a wagon goes round from the player acting, who is player 2 in
    their part of a paired turn; so does the sharing out of prisoners.
  - Watering holes and castles are known by their terrain, not by index.
  - An open commodity hex has six paths in `Board.Plazas`; `closedSide` and
    `closedCorner` only apply to the ones with four. `Commerce.Stacks` has one
    stack a kind (`stackOf`), and `piles` gives each plaza its stack's count.

- Friendly Robber (T-4.1): table option `friendly_robber` (`state.go`:
  `Spared`; `rules.go`: `robberSpots`, `victims`). It spares a player with 2
  or fewer public points. One difference: when every hex touches a spared
  player, the robber may go to any other hex instead of the desert.
- Harbors of Catan (T-4.2): option `ports` (`traders.go`: `updatePorts`,
  checked after every move). Creating a game with it raises the default win
  target by 1; a host who sets the points sets them as given.
- Event cards (T-4.3, T-4.3.1): option `events` (`traders.go`), base boards
  only (refused with sea maps and with Cities & Knights). The roll draws a
  card; the page shows a pair of dice adding up to its number. Simultaneous
  hand-overs (Good Neighbors, Helpful Neighbor) are held aside until every
  giver has chosen. A damaged road stops its owner's road building until
  repaired, and neither a settlement nor a bridge can start from it (`joins`,
  `settlementSpot`). Move `repair_road` is paid for in the action phase, and free
  while a Road Building card is being used (`freeRepair`).
- Gold (T-6): `gold.go`, off unless `State.GoldOn` is set, which Rivers of
  Catan does; there is no table option of its own. `Player.Gold` is public. Move `buy_resource` (2 gold,
  `GoldBuys` a turn, counted in `GoldBought`); `give_gold` / `want_gold` on
  `bank_trade` (want only), `offer_trade` and counters. The bank's rate for a
  coin is the seat's `Rates` for the kind given. Bots buy toward their next
  build and leave gold out of trades with players.

- Rivers of Catan (T-8): option `scenarios: ["rivers"]` (`rivers.go`), 3-4
  seats on the standard board and 5-6 on the large one, not with the beginner
  board; on a sea map see X-15 and with Cities & Knights X-21. River hexes are `Hex.River`; the hex with the 12 carries
  the 2 in `Hex.Second`; the bridge sites are `Board.Bridges` (T-8.3 above).
  A road never goes on a bridge site (`roadSide`). A road or settlement on a
  river hex pays 1 gold, in setup and after (log `river_gold`); move
  `build_bridge` (2 brick, 1 wood) pays 3, counts as a road for the longest
  route and joins roads and settlements, and is not a road for the
  earthquake. Wealth tiles are worked out from the gold totals whenever
  points are counted (`wealth`). With the event deck, Bandit Retreats takes
  the bandit off the island. Bots value river corners and build bridges.

- Fishing on Catan (T-7): option `scenarios: ["fishing"]` (`fishing.go`), 3-4
  seats on the standard board and 5-6 on the large one, with the same limits as Rivers. The lake is
  terrain `lake`, on one of the 7 inner hexes, and produces on 2, 3, 11 and
  12 (`Hex.Lake`); the grounds are `Board.Grounds`, each with its number and its three
  corners, at the six frame spots of T-7.1 (no harbor goes on their sides).
  The pile and the boot's holder are `State.Fishing`, never in a view; a
  seat sees its own tokens' worth (`fish`), everyone sees how many each
  holds (`fish_count`) and who has the boot. The swap at the limit takes the
  smallest token, automatically. Move `spend_fish` (field `fish`: robber,
  steal, resource, road, card) is allowed on the seat's own turn before or
  after the roll and pays with the tokens that waste the fewest fish (fewest
  tokens on a tie); move `pass_boot` takes `target`. The boot adds 1 to the
  holder's win target (`wins`). Bots value fishing corners, pass the boot to
  the leader, take the bandit off their own hexes, and spend fish on cards,
  a missing resource, or a road or a theft when at the limit.

- Merchant Trains (T-9): option `scenarios: ["trains"]` (`trains.go`), 3-4
  seats on the standard board and 5-6 on the large one, with the same limits as Rivers; a new game
  defaults to 12 points (13 with the harbor masters). The watering hole is
  terrain `watering_hole` on the middle hex; the bandit starts off the island
  and never stands on the hole. `State.Trains` (public, `view.trains`) holds
  the start edges (the edges leading away from the hole's upper
  left, upper right and bottom corners), the supply, each train as its edges
  from the hole out with its front corner, and the bids of a round under way.
  Building a settlement or city in the main phase sets `Earned`; `end_turn`
  then runs the voting round before the turn passes: seat by seat from the
  player on turn, choice `bid` (`give`: wool and grain, none to pass; `edge`:
  one of its spots), a seat with neither passing by itself; the cards go to
  the bank at once. Then T-9.3's order decides, with choice `wagon` for a
  seat that picks. A train's places are the free edges at its front, so it
  never branches, and two trains whose fronts meet share their one free
  edge. A road under a wagon counts 2 toward the longest route
  (`routeWorth`), and a building on a corner with two or more wagons is
  worth 1 more (`trainPoints`), which does not count for the harbor masters.
  Bots bid one card for a wagon on their road and two for one that earns a
  point, and pick that place when they win; of places worth the same, the one
  nearest their own buildings.

- Barbarian Attack (T-10): option `scenarios: ["barbarians"]` (`siege.go`), 3-4
  seats on the standard board and 5-6 on the large one, with the same limits as Rivers (on a sea map see X-16); a new game
  defaults to 12 points (13 with the harbor masters). The island is the
  fixed one of T-10.1 with the terrains dealt at random to the coast and the
  middle; the castle is terrain `castle`; there is no robber, and a 7 robs
  anybody (`StealAny`). Gold is on. `State.Siege` (public, `view.siege`)
  holds the coastal hexes in expel order, the barbarians on each hex
  (`camps`) and in the supply, the knights as `{seat, edge}`, and the played
  cards; a view adds the conquered hexes (`taken`) and buildings (`fallen`),
  which are worked out from the camps, never stored. The second setup
  placement is a city. A settlement or city built in the main phase queues
  `StepLanding` (log `landing`). The deck holds the scenario's cards by our
  ids `capture`, `muster` (Knighthood), `rider` (Swift Knight) and `bribe`
  (Treason); `buy_card` plays one at once and asks its choice (`capture`,
  `muster`, `rider`, `bribe_from`, `bribe_to`), answered at once when there
  is a single spot; when the deck runs out the played cards are shuffled
  into a new one. `move_knight` takes `from` and `edge`, both edges; the
  first march ends the action phase (`Siege.Marching`), so building, buying
  and trading are refused after it. `end_turn` is refused while a knight of
  the player's stands on a castle side (`legal.siege.bound`), then frees the
  coastal hexes in order. A prisoner roll-off rerolls ties among the tied
  seats only. With the event deck, Robber Flees does nothing and Conflict
  goes to the single player with the most knights standing. Bots take and
  move barbarians away from their own buildings toward their rivals', place
  and march knights where they free a hex or guard their buildings, and pay
  a grain for a long march only when it gains clearly.

- Traders & Barbarians (T-11): option `scenarios: ["commerce"]`
  (`commerce.go`), 3-4 seats on the standard board and 5-6 on the huge one,
  with the same limits as Rivers; a new game defaults to 13 points (14 with the harbor masters). The
  commodity hexes are terrains `quarry`, `glassworks` and `palace` (the
  castle) at the fixed corners of T-11.1; each has a plaza, an extra vertex
  at its centre, and four path edges to its corners that touch other hexes
  (`Board.Plazas`). Its coast sides are closed (`closedSide`: no road, no
  wagon, no harbor) and its coast corners and plaza take no building
  (`closedCorner`). `State.Commerce` (`view.commerce`) holds the barbarians
  as edges (`raiders`), the carts by seat (corner, level, load, delivered)
  and the wagon phase of the turn; the stacks' order is never in a view,
  which counts them (`piles`). The second setup placement is a city and
  parks the seat's wagon there; everyone starts with 5 gold. A 2 or 12 is
  rolled again (not with the event deck, nor where a hex carries it). A 7, after the discards, and a
  Knight card ask `raid_from` and `raid_to` (edges); landing on another
  player's road takes a random card from its owner. Moves `upgrade_wagon`,
  `move_wagon` (vertex), `boost_wagon` and `drive_off` (edge); the first of
  the last three ends the action phase (`marching`). A successful drive-off
  asks `drive`. The deck is 16 Knight, 3 Road Building, 3 `journey` (Swift
  Journey) and 3 Victory Point; Knights still count toward the largest army.
  There is no longest route. With the event deck, a damaged road costs a
  wagon what no road does and Robber Flees does nothing. Bots drive the
  cheapest way to a plaza that takes their load (or the nearest with a
  stack), spend a grain when it reaches the plaza this turn, try every
  barbarian in reach, upgrade the wagon as a build goal, and put barbarians
  on the roads of the player they most want to hold back.

The table shows our own names for these variants, the event cards and the
scenarios: River Crossings, with the Richest and Poorest tiles, Fishing
Grounds, Caravan Trails, with its oasis and caravan wagons, and Raider
Coast, with its keep, raiders and captives and the cards Ambush, Call to
Arms, Outrider and Bribe, and Trade Wagons, with its Palace in place of the
castle and the card Second Wind.
