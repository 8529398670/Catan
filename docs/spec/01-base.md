# Base game

Rules spec for the base game and its 5-6 player extension, written in our own
words for the engine. Source: the 2025 base rulebook and 2025 5-6 rulebook
(`local/rulebooks/01-base/`, fetched by `scripts/rulebooks/fetch-rulebooks.sh`). Where the 2020-2022
editions differ, the difference is noted under "Edition differences". Rulings
taken from the 2020 almanac are marked "(almanac)", and those from the
publisher's FAQ (`local/rulebooks/08-faq/md/CATAN-FAQ.md`) "(FAQ)". Points where the books
are silent or disagree are collected in B-12.

Rule ids (`B-3.2`) can be cited from code comments and tests.

## B-1 Glossary

| Term | Meaning |
|---|---|
| Hex | One terrain tile. Each land hex except the desert carries a number token (2-12, never 7). |
| Corner (intersection, vertex) | A point where up to three hexes meet (on the coast, one or two land hexes and the sea). Settlements and cities sit on corners. |
| Edge (path) | The side shared by two hexes (or a hex and the sea). Roads sit on edges, at most one road per edge. |
| Building | A settlement or a city. |
| Harbor (port) | A coastal trade site touching two coastal corners. A building on either corner gives its owner the harbor's rate. |
| Supply (bank) | The face-up resource stacks and the face-down development deck. |
| Hand | A player's hidden resource cards. Development cards are kept separately and are not part of the hand. |
| VP | Victory point. |

Terminology across editions: brick, wood (older: lumber), wool, wheat (older:
grain), ore. Longest Route (older: Longest Road). Invention (older: Year of
Plenty). Knight (pre-2020: Soldier). Number disc (older: number token). The
2025 books say a development card is "built"; older books say "bought". The
2020 books group Road Building, Year of Plenty and Monopoly as "progress
cards".

## B-2 Components and data

### B-2.1 Terrain

| Terrain | Produces | Count (3-4p) | Added by 5-6 |
|---|---|---|---|
| Hills | brick | 3 | +2 |
| Forest | wood | 4 | +2 |
| Pasture | wool | 4 | +2 |
| Fields | wheat | 4 | +2 |
| Mountains | ore | 3 | +2 |
| Desert | nothing | 1 | +1 |

Total: 19 hexes (3-4p), 30 hexes (5-6p).

### B-2.2 Number tokens

| Value | 2 | 3 | 4 | 5 | 6 | 8 | 9 | 10 | 11 | 12 |
|---|---|---|---|---|---|---|---|---|---|---|
| 3-4p set (18) | 1 | 2 | 2 | 2 | 2 | 2 | 2 | 2 | 2 | 1 |
| 5-6p set (28, replaces the 3-4p set) | 2 | 3 | 3 | 3 | 3 | 3 | 3 | 3 | 3 | 2 |

Pips (ways to roll it with 2d6, out of 36): 2/12 = 1, 3/11 = 2, 4/10 = 3,
5/9 = 4, 6/8 = 5. The 6 and 8 are printed red ("red numbers"). A 7 comes up
6 times in 36.

### B-2.3 Supply counts

| Item | 3-4p | 5-6p |
|---|---|---|
| Resource cards | 19 of each of 5 types (95) | 24 of each (120) |
| Development cards | 25 | 34 |
| Pieces per player | 15 roads, 5 settlements, 4 cities | same |
| Colors | 4 (2025: red, orange, white, blue) | 6 (2025 adds purple and green; 2022 added green and brown) |
| Bonus tiles | Longest Route, Largest Army (2 VP each) | same |

Development deck composition:

| Card | 3-4p | 5-6p |
|---|---|---|
| Knight | 14 | 20 |
| Victory Point | 5 | 5 |
| Road Building | 2 | 3 |
| Invention | 2 | 3 |
| Monopoly | 2 | 3 |

The 5-6 box adds 6 Knights and one each of Road Building, Invention and
Monopoly; it adds no Victory Point cards.

### B-2.4 Harbors

3-4p: 9 harbors: 4 generic (3:1) and one 2:1 for each resource. Each
harbor touches exactly two coastal corners.

5-6p: 11 harbors: 5 generic (3:1) and 6 special (2:1): one for each resource
plus a second wool harbor. The two extra harbors (one 3:1, one 2:1 wool) come
with the 5-6 frame pieces.

### B-2.5 Costs

| Build | Cost | VP |
|---|---|---|
| Road | brick + wood | 0 |
| Settlement | brick + wood + wool + wheat | 1 |
| City (upgrade) | 2 wheat + 3 ore | 2 (replaces the settlement's 1) |
| Development card | wool + wheat + ore | hidden |

## B-3 Setup

### B-3.1 Board

Variable (standard) board:

1. Build the frame. 2025: the sea frame pieces (harbors printed on them) are
   shuffled and joined in random order, so harbors move only together with
   their frame piece. For 5-6p the four small 5-6 pieces go between the large
   pieces.
2. Lay all land hexes at random inside it: rows 3-4-5-4-3 (3-4p) or
   3-4-5-6-5-4-3 (5-6p).
3. Lay number tokens in the fixed letter order (A, B, C ... and for 5-6p on
   to Y, then Za, Zb, Zc) in a counterclockwise spiral that starts at any of
   the six corner hexes of the outer ring: first the whole outer ring, then
   the next ring inward starting from the hex next to the starting corner,
   then the centre. Every desert is skipped (it gets no token and does not
   consume a letter).
4. The robber starts on the desert (5-6p: either desert, B-12).

Token order for the spiral:

| Letters | A | B | C | D | E | F | G | H | I | J | K | L | M | N | O | P | Q | R |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 3-4p value | 5 | 2 | 6 | 3 | 8 | 10 | 9 | 12 | 11 | 4 | 8 | 10 | 9 | 4 | 5 | 6 | 3 | 11 |

The rulebooks do not claim it, but for 3-4p this order never puts two red
numbers (6, 8) on touching hexes, from any of the six start corners and with
the desert anywhere (checked by enumerating all 114 cases). The values printed
on the backs of the 28 lettered 5-6p tokens are not in our transcriptions
(B-12), so the 5-6p spiral cannot be reproduced from this spec yet.

Beginner (fixed) board, 3-4p, 2025 (row 1 is the top row; each row is read west to east):

| Row | Hexes |
|---|---|
| 1 | desert, fields 8, pasture 11 |
| 2 | hills 6, pasture 3, forest 4, mountains 9 |
| 3 | forest 10, fields 5, hills 12, forest 11, pasture 5 |
| 4 | fields 2, hills 9, mountains 4, forest 8 |
| 5 | mountains 6, fields 3, pasture 10 |

Harbor sites, going clockwise and starting top left (positions read from the illustration):
3:1 beside the desert; 2:1 wool on the top coast between fields 8 and pasture
11; 3:1 upper right between pasture 11 and mountains 9; 3:1 right at pasture
5; 2:1 brick lower right between forest 8 and pasture 10; 2:1 wood bottom
between fields 3 and pasture 10; 3:1 lower left at mountains 6; 2:1 wheat left
at fields 2; 2:1 ore upper left at hills 6.

Starting pieces (a settlement is named by the hexes around its corner, a road
by the two hexes either side of its edge). The first settlement listed is the
one that pays starting resources (B-3.2 step 4):

| Color | Paying settlement | Its road | Other settlement | Its road |
|---|---|---|---|---|
| Red | fields 8, pasture 11, forest 4 | fields 8 / forest 4 | fields 2, hills 9, mountains 6 | fields 2 / mountains 6 |
| Orange | hills 6, pasture 3, fields 5 | hills 6 / fields 5 | forest 4, mountains 9, forest 11 | forest 4 / mountains 9 |
| White | fields 5, hills 12, hills 9 | fields 5 / hills 9 | mountains 4, forest 8, pasture 10 | mountains 4 / pasture 10 |
| Blue | hills 9, mountains 4, fields 3 | hills 9 / fields 3 | forest 11, pasture 5, forest 8 | forest 11 / forest 8 |

Beginner (fixed) board, 5-6p, 2025 (same layout as the 2022 5-6 beginner
board):

| Row | Hexes |
|---|---|
| 1 | hills 10, pasture 6, desert |
| 2 | hills 6, fields 2, mountains 9, hills 11 |
| 3 | forest 3, mountains 11, forest 5, fields 10, pasture 4 |
| 4 | desert, pasture 5, fields 4, mountains 6, pasture 3, fields 8 |
| 5 | forest 12, mountains 10, pasture 2, hills 4, forest 11 |
| 6 | forest 8, fields 3, forest 9, fields 5 |
| 7 | hills 9, pasture 12, mountains 8 |

Harbor sites, going clockwise and starting top left (read from the illustration): 3:1 at
hills 10; 2:1 wool between pasture 6 and the desert; 3:1 between the desert
and hills 11; 3:1 at fields 8; 2:1 brick between forest 11 and fields 5; 2:1
wool between fields 5 and mountains 8; 2:1 wood between pasture 12 and
mountains 8; 3:1 at hills 9; 2:1 wheat between forest 8 and hills 9; 3:1 at
forest 12; 2:1 ore at forest 3.

| Color | Paying settlement | Its road | Other settlement (coastal) | Its road |
|---|---|---|---|---|
| Green | mountains 11, forest 5, fields 4 | mountains 11 / forest 5 | hills 10, pasture 6 | hills 10 / pasture 6 |
| White | forest 5, fields 10, mountains 6 | forest 5 / fields 10 | hills 11, pasture 4 | hills 11 / pasture 4 |
| Red | pasture 5, fields 4, mountains 10 | pasture 5 / mountains 10 | hills 6, forest 3 | hills 6 / forest 3 |
| Orange | fields 4, mountains 6, pasture 2 | fields 4 / pasture 2 | forest 8, hills 9 | forest 8 / hills 9 |
| Blue | mountains 6, pasture 3, hills 4 | mountains 6 / pasture 3 | fields 8, forest 11 | fields 8 / forest 11 |
| Purple (2022: brown) | pasture 2, hills 4, forest 9 | hills 4 / forest 9 | fields 5, mountains 8 | fields 5 / mountains 8 |

Road positions on both fixed boards are read from illustrations and are
approximate.

### B-3.2 Turn order and starting pieces

1. Each player rolls; the highest roll goes first. Play passes clockwise
   (seat order) for the whole game.
2. Placement round 1, in turn order: each player places one settlement on any
   legal corner (B-5.3, distance rule only, no road needed) and one road on an
   edge touching that settlement.
3. Placement round 2, in reverse turn order (the last player places twice in a
   row): same, a second settlement plus a road touching it. The second
   settlement need not connect to the first; the distance rule still applies.
4. Each player takes one resource for every producing hex touching their
   second settlement (the desert gives nothing).
5. The first player then starts the first normal turn.

With the fixed board the starting pieces are pre-placed instead (B-3.1):
each player takes the resources of the hexes around their paying settlement,
then the first player is chosen by rolling. In a 3-player game on the fixed
board, the white pieces are left out (2025). For 5 players on the fixed board
see B-9.3.

### B-3.3 Random number placement (almanac variant)

Instead of the spiral (B-3.1 step 3), the tokens may be laid in random order,
one per land hex, the desert skipped. Two red numbers (6, 8) may not end up
on touching hexes; swap tokens until none do. (almanac, 2020 p.13)

## B-4 Turn structure

A turn has two phases, always in this order:

1. **Production.** Optionally play one development card first (B-7). Then roll
   two dice (the roll is mandatory) and resolve the total: B-4.1 on 2-6 or
   8-12, B-4.2 on 7.
2. **Action.** In any order and as many times as affordable: trade (B-6), build
   (B-5), and play a development card if none was played this turn.

The player then ends the turn, and the seat to the left (next clockwise)
becomes active. No trading or building happens before the roll.

### B-4.1 Production

Every hex whose token matches the roll and that does not hold the robber
produces. For each such hex, each building touching it earns its owner
resources of that hex's type: 1 per settlement, 2 per city. Production pays
every player, not only the one who rolled.

Shortage rule, applied per resource type for the whole roll: if the supply
cannot pay every player what they earned in that type, nobody gets any of it.
Exception: if only one player earned that type this roll, they take whatever
is left and the rest of their yield is lost. A shortage in one type never
affects the other types. (almanac p.10)

### B-4.2 Rolling a 7

Nothing produces. Resolve in order:

1. **Discard.** Every player holding more than 7 resource cards (8 or more)
   returns floor(n / 2) of them to the supply, cards of their own choice.
   Development cards never count. All discards finish before the robber moves.
2. **Robber.** The roller must move the robber to a different land hex (the
   desert is allowed; leaving it where it is is not).
3. **Steal.** The roller picks one opponent who has a building touching the
   new hex and who holds at least one resource card, and takes one card at
   random from that player's hand. If no such opponent exists, nothing is
   stolen. The roller's own buildings on the hex are irrelevant. (See B-12
   for empty hands.)

Then the action phase follows. A hex holding the robber does not produce on
its number, for as long as the robber stays there.

### B-4.3 Open and hidden information

- The number of resource cards in each hand is public: a player must state
  it truthfully when asked (almanac p.8). Which cards they are is hidden.
- Unplayed development cards are hidden; played Knights lie face up.
- Victory Point cards stay hidden until they win the game (B-7.6).

## B-5 Building

All building happens in the active player's action phase. Pay the cost
(B-2.5) to the supply, then place the piece. A player with no piece of that
kind left in their stock cannot build it: with all 5 settlements on the
board, one must be upgraded to a city before another settlement can be
built. Roads and cities, once placed, stay until the game ends.

### B-5.1 Road

- Goes on an empty edge. Edges along the coast (a land hex on one side, sea
  on the other) are allowed.
- Must touch the player's own road or building at one end.
- The connection may not pass through a corner occupied by an opponent's
  building: a road continuing from an own road across such a corner is
  illegal.

### B-5.2 Longest Route (2 VP)

- A player's route length is the longest path through their own roads that
  uses no edge twice (a path may revisit a corner); side branches do not add
  to it. The path is cut at any corner holding an opponent's building; the
  player's own buildings never cut it.
- The award needs a length of at least 5.
- The first player to reach 5 takes the award. It moves only when another
  player's length becomes strictly greater than the holder's; a tie keeps it
  where it is. The award moves at once, whoever's turn it is.
- When a route is broken (an opponent builds a settlement on it), recompute
  everyone. If the holder still has 5 or more and nobody is strictly longer,
  they keep it, even if tied for longest (almanac p.9). Otherwise: if exactly
  one player has the longest route with length 5 or more, they take it; if
  several tie for longest, or nobody reaches 5, the award goes out of play
  until one player alone holds the longest route of 5 or more. (See B-12.)

### B-5.3 Settlement

- Goes on an empty corner (inland or coastal).
- **Distance rule:** none of the (up to three) corners adjacent to it may hold
  any building, of any player.
- Outside setup it must touch at least one of the player's own roads.

### B-5.4 City

- Replaces one of the player's own settlements; the settlement returns to
  their stock and can be built again.
- No other placement rule.

### B-5.5 Development card

Draw the deck's top card into the player's development hand (hidden). If
the deck is empty, no more can be bought; played cards never return to the
deck. Development cards cannot be traded, given away or stolen.

## B-6 Trading

Only the active player trades, and only during their action phase (after the
roll). Others may trade with the active player but never with each other or
with the supply.

| Trade | Rule |
|---|---|
| Domestic | Any agreed exchange of resource cards between the active player and one other player. Both sides must give at least one card, and the trade may not swap a resource for the same resource (no gifts in disguise). |
| Maritime 4:1 | Give 4 of one resource to the supply, take 1 of any other resource. Always available. |
| Generic harbor 3:1 | With a building on a 3:1 harbor: give 3 of one resource, take 1 other. |
| Special harbor 2:1 | With a building on a 2:1 harbor: give 2 of that harbor's resource, take 1 other. |

- The rate is set per resource given: 2:1 for the resource of a special
  harbor the player holds, else 3:1 if they hold a generic harbor, else 4:1. A
  special harbor gives no better rate on any other resource.
- Several sets may be traded at once (with the 2:1 ore harbor, 4 ore buys 2
  cards).
- A harbor can be used in the same turn the building on it was placed
  (almanac p.6).
- A maritime trade can only take what the supply still has.
- Only resource cards are traded; development cards never.

## B-7 Development cards

- At most one development card may be played per turn, either before the roll
  or during the action phase. Revealing Victory Point cards does not use this
  allowance (B-7.6).
- A card may not be played on the turn it was bought. (Victory Point cards are
  the exception, B-7.6.)
- A played card is out of the game (Knights stay face up in front of their
  owner).

### B-7.1 Knight

Move the robber and steal exactly as in B-4.2 steps 2-3 (no discard). The
card stays face up in front of the player and counts toward Largest Army. It
may be played before the roll.

### B-7.2 Largest Army (2 VP)

The first player with 3 played Knights takes the award. It moves only when
another player's played-Knight count becomes strictly greater than the
holder's.

### B-7.3 Road Building

Place 2 roads free, one after the other, each following B-5.1 (so the second
may extend the first). They count for Longest Route at once. If the player
has fewer than 2 roads in stock or legal spots, they place what they can (B-12).

### B-7.4 Invention

Gain 2 resources of the player's choice from the supply (same or different
types). They may be spent in the same turn. Only cards the supply still has
can be taken (B-12).

### B-7.5 Monopoly

Name one resource type. Every other player gives the card player all of
their cards of that type; a player with none gives nothing.

### B-7.6 Victory Point

Worth 1 VP each. Kept hidden; revealed only to claim the win. Any number may
be revealed in one turn, including cards bought that turn.

## B-8 Winning

The game ends immediately when the active player has 10 or more VP during
their own turn (hidden VP cards count), at any moment of that turn. A player
who reaches 10 VP outside their own turn (for example when Longest Route
passes to them) does not win until it is their turn and they still have 10.
For 5-6 players see B-9.1.

VP sources: settlement 1, city 2, Longest Route 2, Largest Army 2, each
Victory Point card 1.

## B-9 Five and six players

Board, tokens and extra cards: see B-2 and B-3.1. A 5-player game leaves one
color out. The robber starts on either desert (B-12).

### B-9.1 Paired turns (2022 and 2025 editions)

Two seats act per turn.

- The player whose turn it is (player 1) plays a normal turn: production and
  action phase.
- If player 1 has not won, player 2 takes an action phase only: build, trade
  with the supply and harbors, and play one development card. Player-to-player
  trades are **not** allowed for player 2. Player 2 does not roll.
- Player 2 is the seat three places to the left of player 1 (in a 6-player
  game, directly opposite; in a 5-player game, the third seat to the left).
- After player 2 finishes, both roles move one seat to the left.
- The one-card limit applies to each action phase separately, so a player
  can play one card as player 1 and another when they are player 2.
- The bought-this-turn restriction (B-7) applies per action phase: a card
  bought as player 2 can be played in that player's next phase as player 1,
  and vice versa.
- Player 1 reaching 10 VP ends the game at once, before player 2 acts; if
  both have 10 in the same turn, player 1 wins (2022 p.7).
- Player 2 wins immediately on reaching 10 VP during their action phase,
  including a total already reached before that phase began.

### B-9.2 Special building phase (editions before 2022)

The older 5-6 rules (not in `local/rulebooks/`; linked from docs/rulebooks/index.md) use this
instead of paired turns. After the active player
ends their turn, every other player in turn order may build (and buy
development cards) but may not trade at all, including with the supply or
harbors, and may not play development cards.

- A card bought in this phase counts as bought before the buyer's next own
  turn, so it can be played there, even when that turn comes right after (FAQ).
- Nobody wins in this phase. A player who reaches the target waits for their
  own turn (FAQ).

### B-9.3 Five players on the fixed board

Draw the unused color at random (one road of each color, players draw one
each, the leftover is unused). The unused color's two settlements stay on
the board without their roads: they belong to nobody, produce nothing and
still block building under the distance rule. Its other pieces go back in
the box.

## B-10 Edition differences

| Topic | 2020 rules | 2025 rules |
|---|---|---|
| Card names | Longest Road, Year of Plenty, grain, lumber | Longest Route, Invention, wheat, wood |
| 5-6 players | Paired turns (2022 5-6 rules); special building phase before that (B-9.2) | Paired turns (B-9.1) |
| Turn sequence | Roll, then trade, then build, in that order; combining trade and build in any order is the almanac's recommended variant | Action phase: trade and build in any order |
| Harbors on the variable board | Frame joined in fixed order; 9 loose harbor pieces shuffled onto the harbor sites (or, as a lighter option, shuffle the frame order and skip the pieces) | Harbors printed on the frame pieces; the frame pieces are shuffled |
| 5-6 harbors | 2022: small frames in fixed joints, 2 of them with harbors; shuffling all 11 harbor pieces is optional | Small frames shuffled with the large ones |
| Beginner board, 3-4p | A different fixed layout (transcribed in the 2020 archive file) | The board in B-3.1 |
| Beginner start | Oldest player goes first; 3 players leave out red | Roll for first player; 3 players leave out white |
| Random number placement | Allowed as a variant (B-3.3) | Not mentioned |

Gameplay rules for 3-4 players are otherwise unchanged between these editions.

## B-11 Engine status

The engine (`server/engine/`) implements B-3 to B-9.3:

- Board (`board.go`): standard (19 hexes) and large (30 hexes, 28 tokens, 11
  harbors) layouts. Number tokens are dealt at random with no two red numbers
  touching (B-3.3 style, also avoiding equal neighbours when it can), not by
  the letter spiral. Harbor kinds are shuffled and spaced evenly round the
  coast, not placed on the printed frame sites. The robber starts on the
  first desert.
- First player is chosen at random, not by a roll (`New`, `state.go`).
- The shortage rule (B-4.1) is in `produce` (`apply.go`); Longest Route ties
  (B-5.2) in `updateLongestRoad` (`rules.go`).
- 5-6 players: bank 24 per resource, 34-card deck, and paired turns (B-9.1)
  in `endTurn` (`apply.go`).
- Fixed boards (`fixed.go`, option `fixed`): the 2025 3-4p beginner board,
  or the 5-6p one for five or more seats, with the starting pieces placed
  and the paying settlements paid; play starts on the first player's roll.
  Seats take the starting positions in table order (colors are the seats'
  own, not the printed ones). Three seats leave out white, two play red and
  blue, five leave out a random color whose settlements stay as neutral
  blockers (`Vertex.Neutral`). A harbor described as "between X and Y" goes on
  X's coast side at the corner X and Y share; one "at X" goes on X's coast
  side facing most directly outward. Base game only: not with a sea map or
  Cities & Knights. First player is random, as for the variable board.
- Special building phase (B-9.2, option `building`, in place of paired
  turns): `passTurn` (`apply.go`) gives each other seat in turn order a main
  phase with `State.Building` set, in which only building, buying and ending
  are allowed (`buildingMoves`); nobody wins in it (B-8). On sea maps ships
  may be built but not moved. Not with Cities & Knights.
- House options beyond these rules (`Options`, `state.go`): win target 8-18,
  discard limit 7-12, a friendly robber that spares players with 2 or fewer
  public points, a 37-hex "huge" board, and paired turns switched off.

Check `server/engine/rules.go` before relying on this list.

## B-12 Open points

Where the rulebooks are silent or can be read two ways, the spec picks one:

- **Robbing an empty hand.** The almanac (p.8) says a robbed player with no
  cards yields nothing, which implies such a player may be chosen. The spec
  lets the roller choose only among opponents holding cards; with none,
  nothing is stolen. The only effect of the difference is who the roller can
  avoid robbing.
- **Longest Route after a break.** 2025 (p.8) only says the tile leaves when
  the holder "no longer meets the requirements", which could mean any tie
  loses it. The 2020 almanac (p.9) says a tied holder keeps it. The spec
  follows the almanac (B-5.2), and the FAQ agrees.
- **Same resource on both sides of a domestic trade.** The books forbid giving
  a resource for the same resource (3 ore for 1 ore). The spec reads it as: no
  resource type may appear on both sides of one trade.
- **Invention with a short supply.** Not covered. The spec allows only cards
  the supply has.
- **Road Building with fewer than 2 legal roads.** Not covered. The spec
  places as many as possible, and the card cannot be played at all when not
  even one road can be placed.
- **Ties on the starting roll.** Not covered. The spec rerolls the tied
  players.
- **5-6 robber start.** The 2022 rules allow either desert; the 2025 5-6 book
  defers to the base setup, which assumes one desert. The spec allows either.
- **5-6 token values.** The letter-to-value table for the 28 5-6p tokens is
  printed only on the token backs and is missing from our transcriptions.
  X-11 needs it, and the engine has an unverified order there (X-26).
