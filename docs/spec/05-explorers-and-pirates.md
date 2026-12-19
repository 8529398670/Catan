# Explorers & Pirates

Rules spec for the Explorers & Pirates expansion (3-4 players, the 5-6
extension, and all five scenarios), written in our own words for the engine.
Sources: the 2025 rulebook, mission guide and 5-6 booklet
(`local/rulebooks/05-explorers-and-pirates/`). The 2020 rules and the 2022/2023 5-6
booklet are used for the "Edition differences" section and to settle a few
points the 2025 text leaves open. Rulings from the publisher's FAQ
(`local/rulebooks/08-faq/md/Explorers-and-Pirates-FAQ.md`) are marked "(FAQ)".

Rule ids (`E-7.2`) can be cited from code comments and tests. Base
rules are cited as `B-x.y` (see `docs/spec/01-base.md`). Statements marked
**Interpretation** are not spelled out in the 2025 text; they give the usual
reading, and each one is collected in E-24.

## E-1 Glossary

| Term | Meaning |
|---|---|
| Starting island | The fixed land area on the west of the board where everyone begins. |
| Unexplored hex | A face-down hex in one of the two outer regions. Nothing about it is known until a ship flips it. |
| Explored hex | A hex that is face up: all starting-island hexes, plus any flipped one. |
| Parrot / goose | The two back designs of the unexplored hexes and of their number discs. Parrot hexes fill the green region (north-east), goose hexes the orange region (south-east). Parrot hexes only ever get parrot discs; likewise goose. |
| Sea edge | An edge on which ships travel: any edge of a sea hex, including edges where a sea hex meets land or the frame. Edges between two land hexes are not sea edges. |
| Touch (a ship touching X) | One of the two endpoints of the ship's edge is a corner of hex X (or is the corner holding building X). This is the test for loading, unloading, exploring, settling, fighting and delivering. |
| Harbor settlement | A 2 VP building that replaces a coastal settlement and serves as a port for ships. |
| Settler | A transported piece that turns into a settlement. |
| Crew | A small piece used to fight pirate lairs and to befriend spice farms. |
| Ship | A piece occupying one sea edge. It carries cargo and moves in the Movement phase. |
| Slot | One unit of carrying space. Ships and harbor settlements each have 2 slots. |
| Large piece | Settler or fish haul. Takes both slots. |
| Small piece | Crew or spice sack. Takes one slot. |
| MP | Movement point. One MP moves a ship one sea edge. |
| Gold | Coins from the supply (denominations 1 and 3). Also payable between players. |
| Pirate ship | A player's token that sits on a sea hex. At most one is on the board at any time. |
| Pirate lair | A token on a gold field hex. While present the hex is locked. |
| Hero | The winner of the crew contest after a lair is captured. |
| Council of Catan | A special sea hex with two docks where fish and spices are delivered. |
| Dock (anchor) | One of the two marked delivery points on the Council hex. |
| Mission track | A row of 7 spaces plus a start space "S", on a frame piece, scoring VP for progress. |
| Bonus tile | A 1 VP tile awarded to the leader of one mission track. |
| Active player | The player whose turn it is. With paired turns (E-22) this changes to player 2 during their part. |

## E-2 Components and data

### E-2.1 Per-player pieces (3-4 players)

| Piece | Count | Notes |
|---|---|---|
| Roads | 15 | From the base game. |
| Settlements | 5 | From the base game. No cities exist in this expansion. |
| Harbor settlements | 4 | Only by upgrade (E-7.3). |
| Ships | 3 | |
| Settlers | 2 | |
| Crews | 9 | Not used in scenario 1. |
| Pirate ship | 1 | Not used in scenario 1. |
| Mission markers | 3 | One per mission track in play. |
| Start gold | 2 | Each player also takes a cost aid card. |

Colors: 4 (blue, red, white, orange). Extra colors in 5-6 games: purple and green.

### E-2.2 Neutral supply

| Item | Count (3-4p) | Added by 5-6 |
|---|---|---|
| Resource cards | 19 of each of 5 types | none extra |
| Gold coins | 36 of value 3, 40 of value 1 | +6 of 3, +6 of 1 |
| Fish hauls | 6 | +2 |
| Spice sacks | 24 | +12 |
| Pirate lair tokens | 6 | +2 |
| Bonus tiles | 3: Greatest Pirate Scourge (lairs), Best Fisher (fish), Greatest Spice Merchant (spices) | none |
| Council of Catan hex | 1 | none |
| Sea hexes (face up, not part of the parrot/goose decks) | 23 | +9 |
| Sea frame pieces | 8 (one carries the fixed pasture) | from CATAN 5-6 |
| Mission track frame pieces | 3 (lairs, fish, spices) | none |
| Player aids (cost cards) | 4 | +2 |
| Trade-rate tile | 1 | none |

The base game also supplies 6 frame pieces (laid face down), 2 dice, all
roads and settlements and the 95 resource cards.

### E-2.3 Hexes and discs

Starting island: 14 base-game land hexes (2 hills, 4 forests, 3 pastures, 2
fields, 3 mountains) plus 1 pasture printed on a frame piece, which always sits
at the island's west edge with disc 6. Total 15 hexes.

Starting island discs (15): 3 x2, 4 x2, 5, 6 x2, 8 x2, 9, 10 x2, 11 x2, 12.
Base-game leftovers (desert, extra hill/pasture/fields, discs 2 and one each
of 5 and 9) are not used.

Unexplored hexes (3-4p):

| Hex type | Parrot | Goose |
|---|---|---|
| Hill | 1 | 1 |
| Forest | 1 | 1 |
| Pasture | 1 | 1 |
| Fields | 1 | 2 |
| Mountains | 2 | 1 |
| Sea | 2 | 2 |
| Gold field | 3 | 3 |
| Fish shoal | 3 (faces 1, 2, 3) | 3 (faces 4, 5, 6) |
| Spice farm | 3 | 3 |
| Total | 17 | 17 |

Discs for unexplored land hexes: parrot 3, 4, 5, 6, 9, 10; goose 4, 5, 8, 9,
10, 11. Gold fields take their number from a lair token (E-12) rather than a
disc. Fish shoals, spice farms and sea hexes have no number.

Each scenario uses a subset (see E-17 to E-21). In the full scenario one sea
of each deck is set aside, so 16 + 16 unexplored hexes are in play.

### E-2.4 Costs

| Build | Cost | VP | Where |
|---|---|---|---|
| Road | brick + wood | 0 | Land only |
| Settlement | brick + wood + wool + wheat | 1 | Land only |
| Harbor settlement | 2 wheat + 2 ore | 2 (replaces the settlement's 1) | Upgrade of a coastal settlement |
| Ship | wood + wool | 0 | Sea edge touching an own harbor settlement |
| Settler | brick + wood + wool + wheat | 0 | Harbor slot, or ship slot touching a harbor settlement |
| Crew | wool + ore | 0 | Same as settler |
| Extra ship movement | 1 wool | 0 | Per ship, once per turn (E-8.2) |

### E-2.5 Trade-rate tile

| Give | Get | Limit |
|---|---|---|
| 3 cards of one resource | 1 card of another resource, or 1 gold | none |
| 2 gold | 1 resource card of choice | 2 times per turn |

### E-2.6 Mission tracks

Each track has a start space S and 7 numbered spaces. The pirate-lairs track
pays 1, 1, 2, 2, 2, 3, 3 VP on spaces 1 to 7. The sources show the same layout
shape for the fish and spice tracks but do not give their VP values
legibly; see E-24 item 11.

## E-3 Relationship to the base rules

Everything in `docs/spec/01-base.md` applies unless this table says otherwise.

| Base rule | Status here |
|---|---|
| B-2.1 to B-2.4 terrain, tokens, supply, harbors | Replaced by E-2, E-16 to E-21. No base harbors; the frame is turned face down. |
| B-3 setup | Replaced by E-16 (and fixed setups in scenario 1). |
| B-4 turn | Three phases instead of two (E-4). |
| B-4.1 production | Kept, with gold additions (E-5). Harbor settlements produce 1, not 2. |
| B-4.2 rolling a 7 | Discard kept; robber replaced by the pirate ship (E-10), and absent in scenario 1. |
| B-5.1 road, B-5.3 settlement | Kept, with the exploration limits of E-7.1. |
| B-5.2 Longest Route, B-5.4 city, B-5.5 and B-7 development cards, B-7.2 Largest Army | Removed. |
| B-6 domestic trade | Kept; gold may be part of any trade (E-6.1). |
| B-6 maritime and harbor rates | Replaced by E-6.2. |
| B-8 winning | Replaced by E-15. |
| B-9 5-6 players | Replaced by E-22. |

Interpretation: the base shortage rule (B-4.1) applies to resource cards
produced from hexes. The sources do not say what happens when the gold
supply runs out; treat coins as unlimited (denominations are interchangeable).

## E-4 Turn structure

A turn has three phases, in this order:

1. **Production** (E-5): roll two dice; resolve.
2. **Action**: trade (E-6) and build (E-7) in any order, any number of times.
3. **Movement** (E-8 to E-14): move ships, load and unload, explore, found
   settlements from settlers, fight pirates, run missions.

The turn then passes clockwise. Victory is checked continuously (E-15).

Interpretation: no trading or building happens in the Movement phase, except
founding a settlement from a settler (E-8.5), which is a movement action. The
2020 rules say this outright; the 2025 text implies it.

## E-5 Production

### E-5.1 Normal roll (2-6, 8-12)

Every explored hex bearing the rolled number produces. Each settlement or
harbor settlement touching it pays its owner 1 card of the hex's resource (a
harbor settlement does not pay double). No hex is ever blocked.

Gold fields produce only after their lair is captured (E-12.4), and then pay
2 gold per adjacent building instead of a card.

### E-5.2 Gold compensation

If the active player ends production without having received a resource card
from the roll, they take 1 gold from the supply. Gold from a captured gold field
(E-12.4) does not count as one, so the 1 gold comes on top of it (FAQ).

Interpretation: this applies to the roller only, and not on a 7. The 2020
text excludes the 7 explicitly; the roller-only reading follows the worked
example in both 2025 books, where only the roller is paid and the fourth
player, who also got nothing, is not mentioned.

### E-5.3 Rolling a 7

1. **Discard.** As B-4.2 step 1: every player with more than 7 resource
   cards returns half, rounded down. Gold is not discarded and does not count.
2. **Pirate.** The roller activates their pirate ship (E-10.2). In scenario 1
   there is no pirate: the 7 stops after the discard and nothing is taken.

Nothing else is produced on a 7.

## E-6 Trade

### E-6.1 Between players

As B-6 (only the active player's trades, with a player who agrees), except
that offers may mix resource cards and gold. Gold alone for gold alone is not
excluded by the sources.

### E-6.2 With the supply

Both exchanges of E-2.5 are available in the Action phase. The 3:1 exchange is
unlimited. The 2-gold exchange is allowed twice per turn.

Interpretation: the 2-gold exchange belongs to the Action phase only.

### E-6.3 Fast Gold

Players who befriended Fast Gold spice farms (E-14.4) may also sell 1
resource card to the supply for 1 gold, once or twice per Action phase.

## E-7 Building

All building is in the Action phase, paid to the supply.

### E-7.1 Where land pieces may go

Roads and settlements follow B-5.1 and B-5.3, with these extra limits:

- Only on explored hexes. An edge or corner that is shared with an unexplored
  hex is closed to building, even if it also borders an explored hex.
- Nothing on a gold field until its lair is captured (E-12.4), counting both
  its edges and its corners.
- Nothing on a spice farm until the building player has a crew there (E-14.2).
- At the Council hex, only where it meets a land hex (E-16.4).

Harbor settlements count as buildings for the distance rule, for connecting
roads, and for blocking opposing roads (B-5.1).

### E-7.2 Roads and settlements by land

Normal base-game connection rules. Roads cannot cross water, so a player's
first settlement in each unexplored region must come from a settler (E-8.5);
after that, roads and settlements may grow from it as usual (2020 p9 says
this outright). A coast edge can hold a road and ships at the same time: one road
and up to two ships (E-8.2, FAQ).

### E-7.3 Harbor settlement

Replace one of the player's own coastal settlements (one touching a sea hex or
the frame). The settlement goes back to stock and may be rebuilt. At most 4
harbor settlements exist per player. Scores 2 VP in place of 1.

### E-7.4 Ship

Place on an empty sea edge that touches one of the player's harbor
settlements, and not on an edge of an unexplored hex. If all 3 ships are on
the board, first remove one (its cargo returns to the matching supplies) and
then pay for the new one. Building a ship near a pirate costs no tribute
(E-10.3).

### E-7.5 Settler and crew

Placed on an empty slot of one of the player's harbor settlements, or into a
ship that touches one. Never placed on land or on a ship away from a harbor
settlement. If every slot in reach is full, the player may first discard one
piece from a slot, returning it to its supply. A settler needs both slots of
its carrier; a crew needs one.

## E-8 Ship movement and cargo

### E-8.1 Carrying space

Each ship and each harbor settlement has 2 slots. Allowed contents: one large
piece, or up to two small pieces in any mix (two crews, two sacks, or one of
each). Scenario 1 has only settlers.

### E-8.2 Moving

- Movement is in the Movement phase only. A ship has 4 MPs per turn; stepping
  to an adjacent sea edge costs 1. Direction changes and reversals are
  allowed.
- Paying 1 wool for a ship gives it extra MPs this turn, once per ship. The
  2025 text says up to 6 edges instead of 4; the player aid says 1-2 extra
  spaces. Interpretation: +2 MPs on top of the ship's base total (2020
  explicit), so with both Swift Voyage hexes a ship reaches 8.
- Spice-farm Swift Voyage adds +1 MP per friendly hex (E-14.4).
- Up to 2 ships (any owners) may share an edge. A ship may pass over a full
  edge but may not end there.
- A ship's movement is finished before the next ship's begins, but loading
  and unloading may happen mid-move at no MP cost.
- Exploring ends the ship's movement (E-9).
- Tribute applies near an opposing pirate (E-10.3).

### E-8.3 Loading and unloading

At no MP cost, for a ship touching one of the player's own harbor
settlements: move a piece from the harbor's slots to the ship, from the ship
to the harbor, or swap pieces between them. Ships cannot swap directly with
each other; to pass cargo between two ships, relay it through a harbor
settlement both touch.

### E-8.4 Cargo to and from hexes

A ship touching an explored hex may hand pieces to or from it as the missions
allow: crews onto a lair hex or spice farm, a sack from a spice farm, a fish
haul from a shoal, deliveries onto the Council hex.

Crews left on a captured lair may be picked up again by their owner's ships
touching the hex, starting from a later turn (2025 rulebook p13). Crews on a
lair that is not yet captured stay there (interpretation: the books only
free them after the capture). Crews on a spice farm never leave (E-14.2).

### E-8.5 Founding a settlement from a settler

If a ship carrying a settler touches an explored land hex's corner, its owner
may found a settlement on that corner: the settler and the ship go back to the
player's stock and a settlement (from stock) takes the corner. The corner must
obey the distance rule (B-5.3) and the building limits of E-7.1. No road is
needed. Interpretation: the settlement limit of 5 still applies.

## E-9 Exploration

When a ship ends up touching a corner of an unexplored hex, its owner must
flip that hex face up. The ship's movement is over for the turn. This
triggers the moment the ship occupies such an edge, even in mid-move (the
2025 mission guide, p7, says "as soon as"; the 2020 text says after moving).

Interpretation: after exploring, the ship cannot move further but may still
take no-MP actions where it stands (load, unload, found a settlement from a
settler, place a crew). The 2020 Swift Voyage note assumes a ship can
deliver a crew to the farm it has just discovered.

Open point (E-24 item 16): one edge's two endpoints can touch two different
unexplored hexes at once. The books do not cover this. This spec flips every
unexplored hex the ship touches, each paying its own reward; the other
reading is that the player flips only one of them, chosen by the player.

Reveal by type:

| Hex | Additional step |
|---|---|
| Land (terrain) | Draw a disc from the shuffled face-down stack with the same back design (parrot or goose); place it number-side up on the hex. |
| Gold field | Place the top lair token, face down, on the hex. |
| Spice farm | Put one spice sack per player in the game on the hex. |
| Fish shoal, sea | None. |

Then the explorer takes the reward: 1 card of the resource the hex produces;
if the hex produces nothing (sea, gold field, shoal, farm), 2 gold.

The first piece on a new island must arrive by settler (E-8.5), since roads
cannot be built next to unexplored hexes.

## E-10 Pirate ship

Not used in scenario 1.

### E-10.1 Placement restrictions

A pirate ship may only stand on an explored sea hex that does not touch the
starting island, and never on the frame. This excludes the Council hex.
Interpretation: "touch" means sharing at least one edge with a starting-island
land hex; fish shoal hexes are valid; face-down hexes are not.

### E-10.2 Activating (after a 7, or after a successful chase)

The acting player, in order:

1. If their own pirate ship is on the board, lift it; if an opponent's is on
   the board, return it to that opponent; if none is there, nothing is lifted.
2. Place their own pirate ship on a legal hex different from where it just
   was (E-10.1).
3. Choose one opponent who has at least one ship on an edge of that hex, and
   take 1 random resource card from them. If that player has no cards, take 1
   gold from them instead (if they have none either, nothing). Ships of the
   acting player never count. Buildings are irrelevant.
4. If a fish haul is on the hex, remove it to the supply (E-13).

Interpretation: "different hex" also holds when the placed ship replaces an
opponent's; the 2020 rules allowed the vacated hex.

### E-10.3 Tribute

An opposing pirate's presence taxes ship movement. For each ship the player
moves onto, off of, or along an edge of the pirate's hex this turn, they pay
1 gold to the supply, once per ship per turn however often it crosses. The
owner of the pirate pays nothing. A newly built ship pays nothing, but must
pay if it then moves. A player who cannot pay may not make that move.

### E-10.4 Chasing the pirate away

In the Movement phase, for each of the player's battle-ready ships, roll one
die. A ship qualifies as battle-ready only while unmoved this turn, and it must touch the
pirate's hex (an endpoint of its edge is one of the hex's six corners).

- A roll of 6 chases the pirate away. Spice-farm Pirate Bonus (E-14.4) widens
  this: the number on each friendly farm also succeeds, so owning both
  farms gives 4, 5 or 6.
- On success the pirate's owner gets it back and the chaser performs
  E-10.2 steps 2 to 4 with their own pirate.
- Battle-ready ships may move afterward. If the chase failed, tribute applies
  as usual.

Interpretation: after one success no more dice are rolled for that pirate.

## E-11 Missions: general

A scenario lists the missions in play (0 to 3). Each mission has a track
(E-2.6) and a bonus tile.

- Every player puts a marker on S of each track in play.
- "Progress" means moving the marker one space forward. A marker landing on a
  space occupied by others goes on top of the pile.
- Track VP: the VP shown at the marker's space (0 on S).
- The bonus tile (1 VP) belongs to the player furthest along the track. If
  several share the furthest space, the one at the bottom of that pile (the
  first to arrive) holds it. Interpretation: no one holds a tile while every
  marker is still on S.
- Interpretation: a marker cannot go past space 7; further progress is lost.

## E-12 Pirate lairs mission

Track: pirate lairs (7 spaces). Bonus tile: Greatest Pirate Scourge.

### E-12.1 Locked gold fields

On exploration (E-9) a gold field gets a lair token face down and the
discoverer takes 2 gold. The lair makes the hex unbuildable (E-7.1) and
unproductive.

### E-12.2 Placing crews

A ship carrying crews and touching a lair hex may unload them onto the lair.
The lair holds at most 3 crews, owned by any mix of players. Crews may be
put down only on an uncaptured lair or on a spice farm (E-14.2), never on any
other hex.

### E-12.3 Capture and resolution

The lair is captured when the third crew lands. Resolution waits until the
active player's Movement phase is over, then runs as follows:

1. In seat order beginning with the active player, each player with at
   least one crew on the lair ("involved") takes 2 gold and makes 1 progress.
2. Each involved player rolls one die and adds their own crew count on the lair.
3. The highest total is the hero. Ties go to the player who has more crews
   there; if still tied, only the tied players roll again until it is
   decided. A sole involved player is the hero without rolling.
4. The hero makes 1 further progress and returns one of their crews on the
   lair to their stock.
5. Flip the lair token: its number goes onto the hex. The hex becomes an
   ordinary producing hex, and buildings may be placed next to it.

Remaining crews stay on the hex until their owners reload them (E-8.4).

### E-12.4 Production of captured gold fields

When the lair's number is rolled, every settlement or harbor settlement on a
corner of the hex yields its owner 2 gold.

## E-13 Fish for Catan mission

Track: fish for Catan. Bonus tile: Best Fisher. Fish shoals are sea hexes
that carry a die face (1-6), have no number token, and are not pirate-locked.

### E-13.1 Discovery

Revealing a shoal gives the finder 2 gold and nothing else (E-9).

### E-13.2 Spawning hauls

Once per Movement phase, at a moment when no ship is mid-move (before the
first move, or between ships), the active player may roll one die. If the result matches
the face of an explored shoal, put a fish haul on that hex, unless the hex
already has a haul, holds a pirate ship, or the supply has no haul left. A
roll matching an unexplored or absent shoal does nothing.

### E-13.3 Catching and delivering

A haul is a large piece. A ship with both slots free touching a shoal that
has a haul may load it. A ship carrying a haul and touching a dock of the
Council hex may deliver: the haul returns to the supply and the owner makes 1
progress. After loading or delivering, the ship may keep moving. Loading needs no
movement points, so a ship that has used all of its own may still take a haul
aboard (FAQ). Interpretation: so may the ship whose move ended with the cast
(E-13.2).

A pirate arriving on a shoal removes any haul sitting there (E-10.2). It never
takes hauls already in ships.

## E-14 Spices for Catan mission

Track: spices for Catan. Bonus tile: Greatest Spice Merchant (older: Best
Spice Merchant). Sacks are small pieces.

### E-14.1 Discovery

Revealing a spice farm gives the finder 2 gold, and the farm receives one
sack for each player (E-9).

### E-14.2 Befriending a farm

A player with a crew-carrying ship touching a farm may unload one crew onto
it, once per farm per player. The crew stays on the farm for the rest of the
game. In exchange they load 1 sack from the farm onto that same ship (2020
p19 says so; the 2025 text implies it). The crew leaving always frees a
slot, so there is room. From then on:

- the player may build roads and settlements on that farm hex (E-7.1);
- the player owns that farm's advantage (E-14.4).

Interpretation: spice farms have no number and produce nothing, so buildings
on them only matter for scoring and for connecting routes.

### E-14.3 Delivering

A ship with sacks touching a Council dock may deliver them: the owner makes 1
progress per sack. Interpretation: delivered sacks return to the supply (2020:
removed from the game; the counts in play make the difference moot).

### E-14.4 Advantages

There are 6 farms in play: each unexplored region holds exactly one farm of
each type below. Owning the farm in both regions doubles the effect.

| Advantage | One farm | Both farms |
|---|---|---|
| Swift Voyage | All ships have +1 MP | +2 MP |
| Pirate Bonus | Chase succeeds on a 6 or on the farm's printed number (5 on one farm, 4 on the other) | Succeeds on 4, 5 or 6 |
| Fast Gold | Once per Action phase, sell 1 card for 1 gold | Twice per Action phase |

Advantages take effect immediately, including for the ship that unloaded the
crew (2020: unless that ship just explored the farm).

## E-15 Winning

A player wins the moment they have at least the scenario's target in VP at
any point during their own turn, in any phase. That includes progress from a
lair resolution at the end of their Movement phase. The game stops right
then. As in B-8, a player who reaches the target outside their own turn
(for example through another player's lair resolution) does not win then;
they win at the start of their next turn if they still have it (they can
lose a bonus tile in between).

VP sources: settlement 1; harbor settlement 2; mission track VP (per track);
bonus tile 1 each. There are no hidden VP.

| Scenario | Target |
|---|---|
| 1 Land Ho! | 8 |
| 2 Pirate Lairs | 12 |
| 3 Fish for Catan | 15 |
| 4 Spices for Catan | 15 |
| 5 Explorers & Pirates | 17 |

## E-16 Common setup procedure

### E-16.1 Frame and board

1. Lay the base-game frame pieces face down so no coast or harbor shows, then
   join them with this expansion's frame pieces per the scenario map.
2. Starting island: 14 land hexes from the base game, then the discs of E-2.3.
   The island's west-edge pasture with disc 6 is part of the frame. In scenarios
   3 to 5 the 14 land hexes are placed at random; in scenario 1 the
   terrain is fixed; in scenario 2 it is fixed with random placement as an
   option (disc positions never change).
3. Unexplored regions: shuffle the parrot hexes in play and lay them face down
   in the green region, and the goose hexes in the orange region, per the
   scenario's counts. Fill all other board spaces with sea hexes.
4. Supply: resource cards in 5 face-up stacks; parrot discs and goose discs
   each shuffled face down; lair tokens shuffled face down; hauls, sacks and
   coins in piles; trade-rate tile visible.

### E-16.2 Players

Highest die roll is the first player (seat order clockwise). Each takes a
color's pieces (E-2.1), a cost aid and 2 gold. Markers go on S of each track
in play.

### E-16.3 Placing starting pieces (scenarios 2-5)

1. In turn order each player places a harbor settlement, no road, on one of
   the marked corners of the starting island's east coast (distance rule
   applies).
2. In reverse turn order each player places a settlement, no road, on any
   legal starting-island corner (marked corners allowed).
3. The first player puts a road touching their settlement and a ship carrying
   a settler on a sea edge touching their harbor settlement; the rest follow
   clockwise.
4. Each player takes 1 card for every producing starting-island hex touching
   their settlement. The harbor settlement gives nothing.
5. The first player begins with Production.

Net starting score is 3 VP per player.

### E-16.4 Council of Catan hex

It counts as a sea hex. Building there (roads, settlements, harbor
settlements, and placing a newly built ship) is allowed only on the one edge
and two corners where it meets the starting island (2020: no roads on its 5
sea-only edges, no buildings on its 4 sea-only corners). Ships move along
all its edges normally, since they must reach the docks. No pirate ship may
be placed on it, because it borders the starting island.

Two docks (anchor symbols) mark where fish and spices are delivered. The
scenario 4 map draws them on the hex's top and bottom corners. A ship may
deliver when one end of it touches an anchor, so when it lies on any of the
three sides that meet at a docked corner (E-24 item 9).

Position: in the first sea space east of the starting island, directly east
of the easternmost land hex of the fixed pasture's row (row 4 of the 3-4p
island, row 5 of the 5-6p island), sharing one edge with that hex.

### E-16.5 Two players

Pieces of the unused colors take part as neutral obstacles. In the
variable setup, after both harbor settlements are down, the first and then the
second player each place a neutral harbor settlement; after both settlements
are down, the second and then the first player each place a neutral
settlement. No neutral ships, roads or settlers. Neutral pieces score for
nobody.

Interpretation: neutral harbor settlements also go on marked corners, and
the distance rule applies to neutral pieces. Spice-sack counts use the real
number of players (2).

## E-17 Scenario 1: Land Ho!

Players: 2-4. Target 8 VP. No missions, tracks, tiles or lairs.

### In play

Harbor settlements, ships, settlers (not crews), exploration, settler
settlements, gold compensation, 3:1 and gold trades. No pirate: a 7 only
causes discards. Harbor settlements and ships carry only a settler.

Discovering a sea hex pays 2 gold; a land hex pays its card.

### Starting island (fixed)

| Row | Hexes (terrain and disc) |
|---|---|
| 1 | mountains 11, forest 9 |
| 2 | fields 3, pasture 8 |
| 3 | hills 4, pasture 10 |
| 4 | pasture 6 (frame), mountains 12, forest 8 |
| 5 | fields 10, pasture 4 |
| 6 | forest 11, hills 6 |
| 7 | mountains 3, forest 5 |

### Unexplored hexes

| | Sea | Hill | Forest | Pasture | Fields | Mountain | Total |
|---|---|---|---|---|---|---|---|
| Parrot | 2 | 1 | 1 | 1 | 1 | 2 | 8 |
| Goose | 2 | 1 | 1 | 1 | 2 | 1 | 8 |

Face-up sea hexes elsewhere on the board: 19. Discs for the unexplored hexes: parrot 3, 4, 5, 6, 9, 10; goose 4, 5, 8, 9,
10, 11.

Region shapes (face-down hexes per row, top to bottom, west to east; "gap"
is a face-up sea space inside the region):

| Region | Row 1 | Row 2 | Row 3 |
|---|---|---|---|
| Parrot (north-east) | 2 | 3 | 3: 1, gap, 2 |
| Goose (south-east) | 3: 1, gap, 2 | 3 | 2 |

### Setup

Fixed start: each player's pieces begin on the board at set spots: a
settlement with a road on the island's west or south side, and a harbor
settlement with a settler ship on the east coast. Spots (corners named by
the three hexes meeting there; approximate, read from the printed map):

| Color | Settlement | Harbor settlement | Start cards |
|---|---|---|---|
| Blue | mountains 11 / fields 3 / pasture 8 | east coast near hills 6 / forest 5 | ore, wheat, wool |
| Red | forest 11 / hills 6 / mountains 3 | east coast near forest 9 / pasture 8 | ore, brick, wood |
| White | pasture 6 / mountains 12 / fields 10 | east coast near forest 8 / pasture 4 | wool, ore, wheat |
| Orange | west coast, hills 4 / pasture 6 | east coast near pasture 10 / forest 8 | wool, brick |

Unused colors in a 3-player game are left out entirely. With two players the
other colors' roads, settlements and harbor settlements stay down as
obstacles, without ships.

## E-18 Scenario 2: Pirate Lairs

Players: 2-4. Target 12 VP. Missions: pirate lairs.

### In play

Everything in E-17 plus crews (E-7.5, slots of E-8.1), pirate ships (E-10),
the pirate-lairs mission (E-12), gold fields.

### Starting island (fixed, may be shuffled)

| Row | Hexes |
|---|---|
| 1 | pasture 11, forest 9 |
| 2 | fields 3, pasture 8 |
| 3 | hills 4, mountains 10 |
| 4 | pasture 6 (frame), mountains 12, forest 8 |
| 5 | fields 10, pasture 4 |
| 6 | forest 11, mountains 6 |
| 7 | hills 3, forest 5 |

For variety the 14 land hexes may be placed at random; discs stay put.

### Hexes

| | Sea | Hill | Forest | Pasture | Fields | Mountain | Gold | Total |
|---|---|---|---|---|---|---|---|---|
| Parrot | 2 | 1 | 1 | 1 | 1 | 2 | 3 | 11 |
| Goose | 2 | 1 | 1 | 1 | 2 | 1 | 3 | 11 |

Face-up sea hexes elsewhere: 20. Discs as E-17. All 6 lair tokens go in a face-down pile.

Region shapes (as in E-17):

| Region | Row 1 | Row 2 | Row 3 |
|---|---|---|---|
| Parrot | 3 | 4 | 4: 2, gap, 2 |
| Goose | 4: 2, gap, 2 | 4 | 3 |

Start corners: 14 marked corners on the island's east coast, two beside each
row's easternmost hex (E-16.3).

### Setup

Variable setup (E-16.3) with the pirate-lairs track. Frame: 1 track piece.
Tiles: Greatest Pirate Scourge.

## E-19 Scenario 3: Fish for Catan

Players: 2-4. Target 15 VP. Missions: pirate lairs, fish for Catan.

### In play

E-18 plus the Council hex (E-16.4), fish shoals and hauls (E-13). The
starting island is randomized (E-16.1).

### Hexes

| | Sea | Hill | Forest | Pasture | Fields | Mountain | Gold | Shoal | Total |
|---|---|---|---|---|---|---|---|---|---|
| Parrot | 0 | 1 | 1 | 1 | 1 | 2 | 3 | 2 | 11 |
| Goose | 0 | 1 | 1 | 1 | 2 | 1 | 2 | 3 | 11 |

Face-up sea hexes elsewhere: 19 (the Council hex takes the place of one of
scenario 2's 20). The 2 parrot shoals are picked at random from the 3
available; the third is left in the box unseen, so one of the faces 1 to 3
is never in play. Likewise only 2 of the 3 goose gold fields are used (2020
p16: the spare is put away unseen). All 6 lair tokens are still stacked, so
with 5 gold fields one token is never drawn. No deck sea hexes are used.

Region shapes: as E-18 (parrot 3, 4, 4 with a gap in row 3; goose 4 with a
gap, 4, 3).

### Setup

E-18 setup, plus a second marker per player on the fish track and 6 fish hauls
beside the board. Tiles: Pirate Scourge and Fisher. The Council hex is not
drawn on the printed map; place it as in E-16.4.

## E-20 Scenario 4: Spices for Catan

Players: 2-4. Target 15 VP. Missions: fish for Catan, spices for Catan. No gold
fields, lairs or pirate-lairs track.

### In play

Pirates, crews, Council hex, fish (E-13), spices (E-14).

### Hexes

| | Sea | Hill | Forest | Pasture | Fields | Mountain | Shoal | Farm | Total |
|---|---|---|---|---|---|---|---|---|---|
| Parrot | 1 | 1 | 1 | 1 | 1 | 2 | 3 | 3 | 13 |
| Goose | 1 | 1 | 1 | 1 | 2 | 1 | 3 | 3 | 13 |

Face-up sea hexes elsewhere: 22, not counting the Council hex. The printed parrot disc table for this scenario lists a second 9 and sums to
7 against a stated total of 6. The parrot disc set (E-2.3) has only one 9, so
treat the table as a misprint.

Region shapes:

| Region | Row 1 | Row 2 | Row 3 |
|---|---|---|---|
| Parrot | 4 | 5 | 4: 2, gap, 1, gap, 1 |
| Goose | 4: 2, gap, 1, gap, 1 | 5 | 4 |

The Council hex is drawn on this map, beside row 4 of the island (E-16.4).

### Setup

Variable setup. Frame: 2 track pieces (fish, spices). Hauls 6, sacks 24.
Tiles: Fisher and Spice Merchant.

## E-21 Scenario 5: Explorers & Pirates (full game)

Players: 2-4. Target 17 VP. Missions: all three tracks (lairs, fish, spices). Starting island randomized.

### Hexes (as 2025 rulebook)

| | Parrot | Goose |
|---|---|---|
| Unexplored hexes in play | 16 | 16 |
| Land (terrain) | 6 | 6 |
| Gold fields | 3 | 3 |
| Fish shoals | 3 | 3 |
| Spice farms | 3 | 3 |
| Sea | 1 | 1 |

All 6 lair tokens, all 6 hauls and all 24 sacks are in play. The Council
hex sits per E-16.4. Three tracks run at once (lairs, fish and spices), with all
three bonus tiles.

Region shapes (from the map; remaining spaces are the Council hex and sea):

| Region | Row 1 | Row 2 | Row 3 |
|---|---|---|---|
| Parrot | 5 | 6 | 5: 2, gap, 1, gap, 2 |
| Goose | 5: 2, gap, 1, gap, 2 | 6 | 5 |

The rulebook prints no hex-count table for this scenario. The map shows 23
face-up sea hexes besides the Council hex, all that E-2.2 supplies. The set-aside parrot and goose
sea hexes go back in the box (2020 used one of them face up as filler).

### Setup

Variable setup (E-16.3), all markers on S of the three tracks.

## E-22 Five and six players

Applies to scenarios 2 to 5. No scenario 1 set-up exists for 5-6 players.
Everything above holds unless changed here.

### E-22.1 Added components

| Item | Count |
|---|---|
| Parrot hexes | 4 (forest, fields, mountains, gold field) |
| Parrot discs | 3 (2, 5, 9) |
| Goose hexes | 4 (hill, pasture, mountains, gold field) |
| Goose discs | 3 (3, 4, 10) |
| Sea hexes | 9 |
| Extra player colors | purple, green (each has full piece set) |
| Paired-turn markers | 2 |
| Extras | fish hauls 2, sacks 12, coins 12, lair tokens 2 (numbers 9 and 10 per the 2022 booklet) |

### E-22.2 Board

Starting island: 22 hexes: 21 land hexes placed at random plus the frame
pasture with disc 6. Land mix: 3 hills, 5 forests, 5 pastures, 3 fields, 5
mountains, plus the fixed pasture. Disc layout by row (west to east):

| Row | Discs |
|---|---|
| 1 | 2, 9 |
| 2 | 11, 8 |
| 3 | 4, 10 |
| 4 | 10, 3, 8 |
| 5 | 6 (frame pasture), 5, 4, 5 |
| 6 | 3, 10, 6 |
| 7 | 8, 4 |
| 8 | 11, 6 |
| 9 | 12, 9 |

Start corners: 18 marked corners on the east coast, two per island row.

Unexplored counts (each of parrot and goose, from the booklet's tables):

| Scenario | Sea | Land | Gold fields | Shoals | Farms | Total per deck | Face-up sea elsewhere |
|---|---|---|---|---|---|---|---|
| 2 | 1 | 9 | 4 | 0 | 0 | 14 | 28 |
| 3 | 0 | 9 | 4 | 3 | 0 | 16 | 32 |
| 4 | 1 | 9 | 0 | 3 | 3 | 16 | 32 |
| 5 | 1 | 9 | 4 | 3 | 3 | 20 | 33 (one set-aside deck sea fills the last spot) |

Parrot land mix: 1 hill, 2 forests, 1 pasture, 2 fields, 3 mountains.
Goose land mix: 2 hills, 1 forest, 2 pastures, 2 fields, 2 mountains. (Per
the scenario tables.) Parrot discs in play: 2, 3, 4, 5, 5, 6, 9, 9, 10. Goose
discs: 3, 4, 4, 5, 8, 9, 10, 10, 11.

Scenario 2 uses 8 lair tokens and the lairs track only; scenario 3 uses 8
lair tokens, 8 hauls, lairs and fish tracks; scenario 4 uses 8 hauls, 36
sacks, fish and spice tracks; scenario 5 uses all, with the counts of E-2.2
and E-22.1. Spice farms remain 3 per deck.

Council hex: scenarios 3 to 5, level with row 5 of the island. Scenario 2
has none.

Unlike the 3-4 player scenario 3, the 5-6 scenario 3 uses all 3 shoals and
all 4 gold fields of each deck, so every shoal face 1 to 6 is in play.

Region shapes (face-down hexes per row, top to bottom; the 2025 and 2022
maps agree):

| Scenario | Parrot rows | Goose rows |
|---|---|---|
| 2 | 2 (with a gap between), 4, 5, 3 (with gaps) | 3 (with gaps), 5, 4, 2 (with a gap between) |
| 3 and 4 | 3 (1, gap, 2), 5, 4 (3, gap, 1), 4 (1, gap, 2, gap, 1) | 4 (1, gap, 2, gap, 1), 4 (3, gap, 1), 5, 3 (1, gap, 2) |
| 5 | 3 (with gaps), 6, 7, 4 (1, gap, 1, gap, 1, gap, 1) | 4 (1, gap, 1, gap, 1, gap, 1), 7, 6, 3 (with gaps) |

Exact columns, from the 2025 maps. A column counts half hexes east of the
frame pasture, so neighbors in a row are 2 apart; the island's rows 1 to 5
start at columns 4, 3, 2, 1 and 0, and its last hexes stand at 6, 5, 4, 5 and
6. The goose region is the parrot region turned upside down (its row 9 is row
1, and so on), and the island is the same both ways apart from its discs.

| Scenario | Row 1 | Row 2 | Row 3 | Row 4 | Last column, rows 1 to 5 |
|---|---|---|---|---|---|
| 2 | 12, 16 | 11, 13, 15, 17 | 10, 12, 14, 16, 18 | 11, 15, 19 | 16, 17, 18, 19, 18 |
| 3 and 4 | 12, 16, 18 | 11, 13, 15, 17, 19 | 10, 12, 14, 20 | 11, 15, 17, 21 | 18, 19, 20, 21, 20 |
| 5 | 12, 16, 20 | 11 to 21 | 10 to 22 | 11, 15, 19, 23 | 20, 21, 22, 23, 22 |

The Council hex is at column 8 of row 5. Filling the rest with sea gives the
face-up sea counts of the table above (28, 32, 32 and 33), which confirms the
reading.

### E-22.3 Paired turns

Seating: the first player is player 1; the player three seats to their left is
player 2. This offset is the same in 5- and 6-player games. Each gets a marker.

A round of the paired turn:

1. Player 1 plays a full turn (Production, Action, Movement) exactly as in
   E-4, trading with players and the supply.
2. If player 1 has not won, player 2 gets an Action and a Movement phase (no
   Production). Player 2 may build, trade only with the supply, and use all
   Movement-phase actions. Player 2 cannot trade with other players.
3. Both markers move one seat left, and the dice pass.

If player 1 reaches the target at any time, the game ends immediately, before
player 2 acts. Player 2 wins the same way during their own part.

Interpretation: during player 2's Movement phase the "active player" for
lair resolution (E-12.3) and tribute is player 2. Player 2's part counts as
their own turn for every per-turn limit: two 2-gold exchanges (E-6.2), Fast
Gold (E-6.3), one wool boost per ship (E-8.2), one tribute per ship
(E-10.3), one fish roll (E-13.2), and for winning (E-15). Player 2 rolls no
production, so gets no gold compensation (E-5.2).

## E-23 Edition differences

| Topic | 2020 (2022 for 5-6) | 2025 |
|---|---|---|
| Wording | lumber, grain, trade and build phase, mission and VP cards, Best Spice Merchant, settler ship | wood, wheat, Action phase, track frame pieces and bonus tiles, Greatest Spice Merchant |
| Mission records | cards with an S space | frame pieces with an S space |
| Extra colors (5-6) | green and brown (2022 booklet) | purple and green |
| Starting road and ship | The player who placed the last settlement goes first, then clockwise | The first player goes first, then clockwise |
| Wool for movement | +2 MPs per ship per turn | Up to six edges instead of four (aid card: +1-2 spaces) |
| Swift Voyage plus wool | Explicit: max 8 MPs | Not stated |
| No trade/build in Movement | Explicit | Not stated |
| Gold compensation on a 7 | Explicitly none | Not stated |
| Pirate placement | Any allowed sea hex, including the vacated one | Different sea hex |
| Pirate victim | Opponent with a ship on an edge of the hex | Opponent with a ship on the hex |
| Delivered sacks | Removed from the game | Not stated |
| Council hex | No roads on its 5 sea-only edges, no buildings on its 4 sea-only corners | Build only where it meets land |
| Unexplored land mix | 12 land hexes: 4 mountains, 2 fields, 2 hills, 2 forests, 2 pastures | 3 mountains, 3 fields, 2 hills, 2 forests, 2 pastures |
| Lair numbers | Each token has a number on its back; the 2022 5-6 booklet names its 2 extra tokens 9 and 10 | Each token has a number on its back; the values are not listed (5-6 adds 2 tokens) |
| 5-6 turns | Special building phase (older 5-6 booklets) | Paired players (E-22.3); the 2022/2023 5-6 booklet already used paired turns |
| 5-6 scenario 1 | Not provided (booklet advises skipping it) | Not provided |
| Unexplored discs | 6 per back design; values not listed | 6 per back design, values listed (E-2.3) |
| Coins | 48 of value 1, 40 of value 3 | 40 of value 1, 36 of value 3 |
| Lair capture reward | Text says the 2 gold comes at resolution, but its worked example pays it the moment the third crew lands | 2 gold and progress both at resolution, after the Movement phase |
| 2-player neutral pieces | Starting player first for both; neutral settlements follow right after the neutral harbor settlements, before the real settlements | Neutral harbor settlements after both real ones (first player first); neutral settlements after both real settlements (second player first) |
| Scenario 5 deck seas | One set-aside orange-sun sea hex fills a gap face up | Both set-aside deck seas go back in the box |
| Dropping cargo | A piece may be returned from a ship to the supply at any time | Only to make room when building a settler or crew (E-7.5) |

Interpretation of the green/orange mapping: 2020 green-moon hexes are the
north region and orange-sun hexes the south region, matching today's parrot
(green) and goose (orange) regions.

The 2022/2023 5-6 booklet also confirms: all 3-4 player rules apply to 5-6;
player 2 may trade with the supply only; the board includes the scenarios
described in E-22.2.

## E-24 Ambiguities and interpretations

1. Gold compensation on a 7 and for non-rollers: E-5.2. When the roller's only
   income is gold-field gold they still get it: settled by the FAQ, E-5.2.
2. Pirate's "different hex" when replacing an opponent's: E-10.2.
3. Whether further dice are rolled once a chase succeeds: E-10.4.
4. "Ship on the hex" for stealing: edge of the hex itself, E-10.2.
5. Wool boost versus Swift Voyage, stacking to 8 MPs: E-8.2.
6. Movement phase forbids trade and build: E-4.
7. Gold coin supply is not limited: E-3.
8. The ship that receives the sack after befriending: settled by 2020
   (same ship), E-14.2.
9. Dock positions on the Council hex and which ships may deliver there:
   settled by the scenario 4 map, which draws the anchors on the top and
   bottom corners, E-16.4.
10. Marker cannot advance beyond space 7: E-11.
11. VP dots for the fish and spice tracks are not legible in the sources.
    Interpretation: the same 1, 1, 2, 2, 2, 3, 3 pattern as the lairs track.
12. Lair token numbers for the base 6 tokens are printed on the tokens and not
    in the sources. Interpretation: 3, 4, 5, 9, 10 and 11, the middle
    numbers left over beside the two stacks' discs, avoiding 6 and 8.
13. Exact starting-corner coordinates on the east coast: only counts (14 and
    18) are known; derive positions from the printed map. The 2025 5-6 maps
    show 18 (two per row); the 2022 transcription reads about 16 grey
    circles, which is an approximate count. This spec uses 18.
14. Player 2 as active player for lair resolution, and per-turn limits in
    player 2's part: E-22.3.
15. Whether crews left on a captured lair may be taken by other players:
    owner only (the 2025 text speaks of your own crews), E-8.4. Crews on an
    uncaptured lair cannot be taken back: E-8.4.
16. A ship touching two unexplored hexes at once: E-9 (both readings stated
    there; this spec flips both).
17. Fish delivery progress: the 2025 rulebook (p14) says the marker moves
    "one additional space"; the mission guide (p15) and 2020 say one space.
    This spec reads one space per haul. The mission guide (p12) similarly
    words the lair progress for involved players as "additional"; still one
    space.
18. Building a ship on a sea-only edge of the Council hex: the 2025 text
    limits building ships, like roads, to where the hex meets land. This
    spec follows it literally (E-16.4); the other reading is that it only
    restates the road and settlement limit.
19. The 2025 Pirate Bonus text says "robber" for the doubled case; it means
    the pirate ship.
20. The two pirate farms carry the chase numbers 5 and 4, and the sources do
    not say which region holds which. Interpretation: 5 in the parrot
    region, 4 in the goose region.

## E-25 Engine status

The engine (`server/engine/`) has scenario 1, Land Ho! (E-17), as the
scenario `land_ho` (shown as Land Ho!), in `server/engine/explorers.go`, with
its bots in `server/engine/bot_explorers.go` and its table in
`static/js/explorers.js`. That covers the map and the starting pieces for 2-4
players (E-17), harbor settlements, ships and settlers (E-7.3 to E-7.5),
movement, boosting with wool, loading and landing (E-8.2 to E-8.5),
exploring with the two hidden stacks and their discs (E-9), gold for a roll
that pays nothing, buying with gold, the 3:1 cap, a 7 without the robber,
and 8 points to win.

Scenario 2, Pirate Lairs (E-18), is the scenario `pirate_lairs` (shown as
Pirate Lairs), in `server/engine/pirates.go` beside the Land Ho! code, for
2-4 players: the map with its 14 marked starting corners, the three setup
rounds and the two-player neutral pieces (E-16.3, E-16.5), crews and their
carrying space (E-7.5, E-8.1), pirate ships on a 7 with robbing, tribute
and chasing (E-10), lairs on gold fields with the locked corners and sides,
landing and taking back crews, and the end-of-turn capture with the hero
roll (E-12, E-8.4), the lairs track with its bonus tile (E-11), captured
gold fields paying 2 gold a building, and 12 points to win. The lair
tokens follow E-24 item 12.

Scenario 3, Fish for Catan (E-19), is the scenario `fish_for_catan` (shown
as Fish for Catan), in `server/engine/fish.go` on top of the Pirate Lairs code,
for 2-4 players: the Pirate Lairs map with the council hex east of the
island (E-16.4), the island's land shuffled with its discs in place, the
hidden hexes of E-19 with two of the three parrot shoal faces picked at
random, shoals that pay 2 gold and show their face, casting for fish once a
movement phase, which also ends the move of the ship under way (E-13.2),
hauls taking both carrying spaces, loading them from a shoal and
delivering them at a dock (E-13.3), pirates scaring a haul off their hex
(E-10.2 step 4), the fish track and its bonus tile beside the lairs track,
no ships built on the council's sea-only sides (E-24 item 18), and 15
points to win. The docks are the council hex's top and bottom corners
(E-24 item 9), and a ship with an end on one delivers. Hauls may also be
left at and loaded from harbor settlements.

Scenario 4, Spices for Catan (E-20), is the scenario `spices_for_catan`
(shown as Spices for Catan), in `server/engine/spice.go` on top of the Pirate
Lairs and Fish for Catan code, for 2-4 players: the map of E-20 with its two
hidden stacks of 13, the council hex and the shoals with all three parrot
faces, spice farms in place of gold fields and lairs, befriending a farm with
a crew, which puts a sack of spice on the same ship (E-14), the farms' locked
corners and sides for those without a crew there, delivering sacks at a
dock, the three farm bonuses (a move more for every ship, a better chance
when chasing the pirate ship, and selling cards for gold), the spice track
and its bonus tile beside the fish track, and 15 points to win. The pirate
farms' numbers follow E-24 item 20.

Scenario 5, Explorers & Pirates (E-21), is the scenario
`explorers_and_pirates` (shown as Explorers & Pirates), in
`server/engine/voyage.go`, for 2-4 players: its own map and two hidden
stacks of 16, with the lairs, fish and spice missions of the scenarios
before it all in play, their three tracks and bonus tiles, and 17 points to
win. It has no rules of its own.

Simplifications there: a ship with a free path to a side sails it free
even when a shorter one passes the pirate; nothing is discarded to make
room for a new piece (E-7.5) and pieces are not swapped directly between
two ships; with 2-4 players the starting island of Pirate Lairs is not
reshuffled.

Five and six players (E-22) have scenarios 2 to 5, in
`server/engine/explorers_large.go`: the four maps, the island dealt at random
in each, the bigger hidden stacks with their discs, 8 lair tokens, 8 hauls, 36
sacks and all six shoal faces. Turns are paired (E-22.3): the second player
has an action and a movement phase with limits of their own and no trading with
players. The host may turn pairing off; the special building phase is refused.
The bigger map follows the seats taken when the game starts, so a table for
six that starts with four plays the 3-4 player one. Land Ho! stays at 2-4.

Check `server/engine/explorers.go`, `explorers_large.go`, `pirates.go`,
`fish.go`, `spice.go` and `voyage.go` before relying on this note.
