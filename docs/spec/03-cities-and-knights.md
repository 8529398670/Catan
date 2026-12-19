# Cities & Knights

Rules spec for the Cities & Knights expansion (3-4 players, plus the 5-6 player
extension), written in our own words for the engine. Source: the 2025
Cities & Knights rulebook and the 2025 Cities & Knights 5-6 rulebook
(`local/rulebooks/03-cities-and-knights/`). The 2020 rules-and-almanac booklet and the
2023 5-6 booklet (`local/rulebooks/03-cities-and-knights/archive/`) supply edge-case
clarifications; where editions differ, the difference is listed under
"Edition differences" (C-17).

Cities & Knights is played on top of the base game. This file only describes
what is added or changed; unless stated otherwise, every base rule in
`docs/spec/01-base.md` (ids `B-n`) still holds. Rule ids (`C-3.2`) can be cited from code comments and tests.

Rulings from the publisher's FAQ
(`local/rulebooks/08-faq/md/Cities-and-Knights-FAQ.md`) are marked "(FAQ)".

Convention: text marked **Interpretation** is not stated by the rulebooks. It
is the usual reading, chosen to make the engine deterministic, and should be
revisited if an official ruling appears. Text marked **Silent** names a gap
with no obvious reading. Text marked **Open point** names a place where the
rulebooks are ambiguous or disagree; it gives both readings and the one the
spec picks.

## C-1 Glossary

| Term | Meaning |
|---|---|
| Resource | One of brick, wood, wool, wheat, ore (base game cards). |
| Commodity | One of paper, cloth, coin. Card type that only cities produce. Held in the same hand as resources. |
| Hand | Resource cards plus commodity cards. Progress cards are a separate hand and are never part of this. |
| Track | One of three city improvement tracks: science, trade, politics. |
| Level | A player's position on a track, 0 (none bought) to 5. |
| Metropolis | A marker placed on one of a player's cities. At most one per track exists. |
| Knight | A piece with strength 1 (basic), 2 (strong) or 3 (mighty) and an active/inactive state. |
| Active / inactive | Knight state. Only active knights defend against barbarians or perform actions. |
| Pillage | Barbarian effect that turns a city back into a settlement. |
| Event die | The third die. Faces: ship, or one of three track symbols. |
| Red die | One of the two numeric dice. Its value is used for the progress card draw and for production. |
| Defender token | 1 VP token awarded for winning a barbarian battle with the strictly highest knight contribution. |
| Contribution | The sum of strengths of one player's active knights at the moment of a barbarian attack. |
| Route | A connected chain of one player's roads (and ships, with Seafarers). Used for knight movement and Longest Route. |
| Open road | A road that Diplomacy may remove (C-11.3). |

Terminology across editions: progress card names changed in 2025 (C-17.2);
the 2020 booklet says "lumber"/"grain", "Longest Road", "flip-chart" and
"Defender of Catan card".

## C-2 Components and data

### C-2.1 Pieces and cards

| Item | 3-4p | Added by 5-6 | Notes |
|---|---|---|---|
| Commodity cards | 12 paper, 12 cloth, 12 coin | +6 of each | Face-up supply stacks. |
| Resource cards | as base (B-2.3) | as base 5-6 | Unchanged. |
| Progress cards | 54 (18 per deck) | none | Three face-down decks. |
| Improvement boards | 1 per player | +1 per extra player | Three tracks each. |
| Improvement cubes | 3 per player | same | One per track, starting at level 0. |
| Knights | 6 per player: 2 basic, 2 strong, 2 mighty | same | 24 total (4 colors), 36 for 6 colors. |
| City walls | 3 per player | same | |
| Metropolis pieces | 3 | none | One each for science, trade, politics. |
| Defender tokens | 6 | +2 | 1 VP each. The 2025 books call them "VP tokens". |
| Merchant | 1 | none | Single shared piece. |
| Dice | 2 numeric (red + one other) + 1 event | none | |
| Barbarian ship, barbarian track | 1 each | none | Track is part of the sea frame. |
| Settlements / cities / roads | 5 / 4 / 15 | same | As base. |

Not used: the base development deck and the Largest Army award (the Knight
development cards do not exist here).

### C-2.2 Commodities and city production

Settlements produce as in the base game (B-4.1): 1 resource per producing
hex. A city produces the following per producing hex:

| Hex | Settlement | City |
|---|---|---|
| Hills | 1 brick | 2 brick |
| Forest | 1 wood | 1 wood + 1 paper |
| Pasture | 1 wool | 1 wool + 1 cloth |
| Fields | 1 wheat | 2 wheat |
| Mountains | 1 ore | 1 ore + 1 coin |
| Desert | nothing | nothing |

Only cities yield commodities, and only from forest, pasture or mountains
hexes. Fields and hills never give one.

### C-2.3 City improvement tracks

Commodity used for each track: science = paper, trade = cloth,
politics = coin. Buying level *n* costs *n* cards of that commodity.
Cumulative cost to reach level 5: 15 commodities.

| Level | Cost | Progress draw range (red die) | Science name | Trade name | Politics name | Extra |
|---|---|---|---|---|---|---|
| 0 | none | none (no draw) | Basic City | Basic City | Basic City | |
| 1 | 1 | 1-2 | School | Market | Town Hall | |
| 2 | 2 | 1-3 | Library | Trading House | Embassy | |
| 3 | 3 | 1-4 | Aqueduct | Merchant Guild | Fortress | Track ability (C-2.3.1) |
| 4 | 4 | 1-5 | Theater | Bank | Courthouse | May claim metropolis (C-7.3) |
| 5 | 5 | 1-6 | University | Great Exchange | High Assembly | Permanent metropolis (C-7.3) |

The draw range at level *n* is the red die values 1 through *n* + 1. Level 5
therefore draws on every red value.

#### C-2.3.1 Level 3 abilities

Gained permanently on reaching level 3 of the track.

| Track | Ability |
|---|---|
| Science | After production on any roll except a 7: a player who got no cards at all picks any single resource from the supply. |
| Trade | During the player's own action phase, they may trade 2 identical commodities to the supply for 1 card of any other type, resource or commodity. |
| Politics | Allows promoting strong knights (level 2) to mighty (level 3). |

**Interpretation (Science):** the ability applies on every player's roll, not
only the owner's, and "no cards" includes the case where a hex they border was
blocked by the robber or where the shortage rule (B-4.1) denied them their
cards. Resources only, never a commodity.

### C-2.4 Knights

| Level | Name | Strength | Per player |
|---|---|---|---|
| 1 | Basic | 1 | 2 |
| 2 | Strong | 2 | 2 |
| 3 | Mighty | 3 | 2 |

Each knight stands on a corner of the board and is either active or
inactive. A promoted or removed knight returns to its owner's stock and can be
used again.

### C-2.5 Event die and barbarian track

Event die faces: 3 ship faces and 3 track faces (one each for science,
trade and politics). A ship result has probability 1/2 per roll.

The barbarian track is a row of spaces on the sea frame with a start space
at one end and an attack space at the other. The robber begins the game off
the island, parked beside the attack end of the track.

**Interpretation:** the track pictured on the frame needs 7 ship results from
the start space to reach the attack space (counted from the physical frame; the
transcribed rulebooks do not give the number). Treat the length as a game
constant.

### C-2.6 Progress card deck composition

Each deck is shuffled separately at setup. Cards are identified by deck and
name; the count is the number of copies. Effects are in C-11.

| Deck | Cards (copies) | Total |
|---|---|---|
| Science (green) | Alchemy 2, Crane 2, Engineering 1, Invention 2, Irrigation 2, Medicine 2, Mining 2, Road Building 2, Smithing 2, Printing (VP) 1 | 18 |
| Trade (yellow) | Commercial Harbor 2, Guild Dues 2, Merchant 6, Merchant Fleet 2, Resource Monopoly 4, Trade Monopoly 2 | 18 |
| Politics (blue) | Constitution (VP) 1, Diplomacy 2, Encouragement 2, Espionage 3, Intrigue 2, Sabotage 2, Taxation 2, Treason 2, Wedding 2 | 18 |

### C-2.7 Costs

| Build | Cost | VP |
|---|---|---|
| Road, settlement, city | as base (B-2.5) | as base |
| City wall | 2 brick | 0 |
| Recruit knight (basic, inactive) | 1 wool + 1 ore | 0 |
| Promote knight one level | 1 wool + 1 ore | 0 |
| Activate knight | 1 wheat | 0 |
| City improvement, level *n* of a track | *n* commodities of that track's type | 0 (metropolis: 2) |
| Development card | cannot be bought | |

### C-2.8 Victory points

| Source | VP |
|---|---|
| Settlement | 1 |
| City | 2 |
| Metropolis (on top of its city) | 2 |
| Merchant (while controlled) | 1 |
| Defender token | 1 each |
| Longest Route | 2 |
| Victory Point progress card (Printing, Constitution) | 1 each |

Victory target: 13 (C-13). A city holding a metropolis is worth 4.

## C-3 Setup

### C-3.1 Board and frame

1. Use the C&K sea frame (the one with the barbarian track) instead of the
   base 1-2 frame. The standard variable board procedure of B-3.1 applies.
2. The rulebook recommends this fixed board for a first game (19 hexes, rows
   top to bottom, left to right):

| Row | Hexes |
|---|---|
| 1 | hills 6, mountains 2, hills 5 |
| 2 | forest 3, mountains 9, desert, forest 10 |
| 3 | forest 8, fields 4, hills 11, pasture 3, fields 8 |
| 4 | pasture 10, fields 5, mountains 6, pasture 4 |
| 5 | fields 9, pasture 12, forest 11 |

   Harbor positions on this layout are only pictured; the frame holds 9
   harbors as in B-2.4 (4 generic 3:1, one 2:1 per resource). Read from the
   2025 figure, clockwise from the upper left, approximately: 2:1 brick
   (hills 6 / forest 3), 2:1 ore (hills 6 / mountains 2), 2:1 wood (hills 5 /
   forest 10), 3:1 (fields 8 / pasture 4), 3:1 (forest 11), 2:1 wheat
   (fields 9 / pasture 12), 3:1 (fields 9), 2:1 wool (forest 8 / pasture 10),
   3:1 (forest 8).
3. The ship starts on the start space of the track. The robber stays off the
   island, beside the attack end of the track (it is placed on the desert at
   the first attack, C-9.6).

### C-3.2 Supply

1. Resource cards and commodity cards in eight face-up stacks.
2. Each progress deck shuffled and placed face down.
3. Defender tokens in a pile; the three metropolis pieces, the merchant, the
   Longest Route award and the dice beside the board.
4. Each player takes their color's pieces (C-2.1), an improvement board, and
   places the three cubes at level 0.

### C-3.3 Starting placement

1. Each player rolls; the highest goes first. Play proceeds clockwise.
2. Round 1, in turn order: each player places a settlement on a legal corner
   (distance rule, B-5.3) and a road on an edge touching it.
3. Round 2, in reverse turn order: each player places a **city** (not a
   settlement) on a legal corner and a road touching it. The distance rule
   applies against all existing buildings. The city is an additional piece; it
   does not upgrade the first settlement.
4. After placing the city, the player takes 1 resource card for each hex
   touching it (hexes producing a resource only; the desert gives nothing).
   Each hex yields 1 card regardless of city doubling.
5. The first player starts the first turn.

Only resource cards are taken at setup, never commodities: the 2025 book
says resource cards explicitly. The second road goes on an edge touching the
newly placed city.

## C-4 Rule changes against the base game

| Topic | Base rule | Cities & Knights |
|---|---|---|
| Turn phases | production, action (B-4) | roll, production, action (C-5) |
| Dice | two numeric dice | two numeric dice plus the event die (C-5.1) |
| Victory target | 10 (B-8) | 13 (C-13) |
| Development cards | B-5.5, B-7 | removed; replaced by progress cards (C-10, C-11) |
| Largest Army | B-7.2 | removed |
| Longest Route | B-5.2 | kept; knights also cut routes (C-4.1) |
| City production | 2 resources (B-4.1) | resources and commodities (C-2.2) |
| Setup | two settlements (B-3.2) | settlement then city (C-3.3) |
| Rolling a 7 | B-4.2 | C-5.2.2 (walls, robber locked until the first attack) |
| Hand | resources only | resources plus commodities |
| Knight development card | moves robber | not present; knights on the board chase the robber (C-8.3) |

### C-4.1 Knights as obstacles

Knights, active or inactive, interact with routes as a building would:

- A road may not be built or extended through a corner holding another
  player's knight (B-5.1 treats it like an opponent's building).
- A knight on a corner blocks any settlement there (the corner is occupied).
- An opponent's knight cuts Longest Route paths at its corner (B-5.2).
  A player's own knights do not cut their own paths.

**Interpretation:** knights are not buildings for the distance rule; a
settlement may be placed next to a corner holding a knight. The 2025 book
limits the word "buildings" to settlements and cities (p7), which supports
this reading.

## C-5 Turn structure

A turn has three phases, in order: roll, production, action. Then the turn
passes clockwise. (5-6 players: C-14.)

### C-5.1 Roll phase

1. **Optional pre-roll play:** the active player may play an Alchemy card
   (C-11.1) and no other progress card.
2. **Roll** all three dice.
3. **Resolve the event die first**, before the numeric dice take effect:
   - Ship: move the ship one space toward the attack space. If it is now on the
     attack space, resolve a barbarian attack (C-9) immediately.
   - Track symbol: run the progress draw (C-5.1.1).
4. The numeric total is applied in the production phase.

#### C-5.1.1 Progress card draw

Triggered by a track symbol on the event die. For the track shown:

1. Go through the players clockwise, beginning with the roller: if the red die value lies in the player's draw range for that
   track (C-2.3, level 0 has no range), they take the top card of that
   track's progress deck.
2. Victory Point cards are placed face up at once, even when not the player's
   turn, and are not counted toward the hand limit (C-10).
3. A non-active player with more than 4 progress cards discards down to 4
   immediately, choosing which; the active player may exceed 4 until the end of
   their action phase, by then playing or discarding down to 4.
4. A discarded progress card goes face down under its own deck, like a
   played one (C-10).

The same hand-limit handling applies to cards drawn after a tied barbarian
defense (C-9.3).

**Interpretation:** the draw order only matters when a deck runs short.

### C-5.2 Production phase

#### C-5.2.1 Normal roll (total not 7)

As B-4.1, with the changes of C-2.2. The shortage rule applies separately to
every card type, commodities included (**interpretation**: the rulebook does
not restate it for commodities).

A hex holding the robber does not produce.

Level-3 science ability (C-2.3.1) is checked after production.

#### C-5.2.2 Total of 7

Nothing produces. In order:

1. **Discard.** Each player whose hand (resources plus commodities) exceeds
   7 + 2 per city wall they own returns half of their hand, rounded down, to the
   supply, choosing which cards. Progress cards never count.
2. **Robber.** If the first barbarian attack has not yet happened (C-9.6), skip
   this step: the robber does not move and nothing is stolen. Otherwise the
   active player must move the robber to a different hex and steal 1 random
   hand card (resource or commodity) from one opponent with a building on that
   hex, as in B-4.2 steps 2-3.

### C-5.3 Action phase

In any order, any number of times: trade (C-6), build (C-7), recruit/promote/activate
knights (C-7.4), take knight actions (C-8), buy city improvements (C-7.2),
play progress cards other than Alchemy (C-10).

Then, if the active player has not won, the turn passes to the next seat.

## C-6 Trading

Base rules (B-6) apply with these extensions.

| Trade | Rule |
|---|---|
| Domestic | Any mix of resources and commodities between the active player and one other player. Progress cards cannot be traded. Same base restrictions (both sides give, no same-for-same). |
| 4:1 with supply | 4 identical cards of one type (resource or commodity) for 1 card of any other type, resource or commodity. |
| 3:1 harbor | Needs a building on a generic harbor. 3 identical cards of any type for 1 other card of any type. |
| 2:1 special harbor | Needs a building on that harbor. 2 of the harbor's resource for 1 other card of any type (resource or commodity). Commodities are not eligible. |
| 2:1 trade-track ability | See C-2.3.1; any 2 identical commodities for 1 other card. |
| 2:1 merchant | See C-12; 2 of the resource produced by the merchant's hex for 1 other card. Resources only. |
| 2:1 Merchant Fleet | See C-11.2; 2 of the named type for 1 other card, any number of times this turn. |

When several rates apply to a given give-type, use the best. The player may
take a commodity only if the supply has it (3-4p: 12 per type; 5-6p: 18).

The Merchant, Merchant Fleet, trade ability and harbors apply only when the
active player trades with the supply, not with other players.

## C-7 Building and improvements

### C-7.1 City walls

- Only under a city the player owns, one per city, at most 3 walls in play for
  the player.
- Each wall raises that player's hand limit for a 7 by 2 (C-5.2.2).
- If a walled city is pillaged (C-9.4), the wall is removed and returns to the
  player's stock.
- A wall does not protect the city from pillage and is not a building.

### C-7.2 City improvements

- The player must have at least one city on the board.
- Level *n* of a track is bought by discarding *n* commodities of that track's
  type to the supply and advancing the cube from level *n*-1. Levels cannot be
  skipped.
- Reaching level 3 grants the permanent ability of C-2.3.1.
- Levels 4 and 5 interact with the metropolis rule (C-7.3).
- If the player loses their last city (C-9.4) they keep all levels, but buy no
  more until they again own a city.

### C-7.3 Metropolises

Each track has one metropolis. Controlling one gives its owner 2 VP and the
marker sits on one of their cities.

1. The first player to buy level 4 on a track takes that track's metropolis
   (temporary control) and places it on one of their cities that holds no
   metropolis. A player may hold several metropolises, each on a different
   city.
2. The first player to buy level 5 on a track gets permanent control of its
   metropolis. If someone else holds it (at level 4), it is taken from them
   and placed on one of the buyer's cities without a metropolis; if the buyer
   already holds it, it stays where it is. Once a player is at level 5 on that
   track, nobody can take it. A later player reaching level 5 gains nothing.
3. A metropolis can never be pillaged, but the city under it counts toward the
   barbarian strength.
4. A player may buy level 4 or level 5 on a track only if they own a city
   with no metropolis on it. Exception: the current holder of that track's
   metropolis may buy level 5 without one, since the piece stays put.

Passing a metropolis from one player to another leaves the old city a plain
city.

**Open point (point 4):** the 2025 book places the "no available city, no
purchase" sentence next to the rule that whoever gets to level 4 or 5 on a
track before anyone else takes the metropolis, so it can be read as
applying only when the purchase would grant a metropolis (a player buying level 4 while someone else holds it would
then need no free city). The 2020 almanac (p8) states it generally: no level
above 3 without a city that could take a metropolis. The spec picks the
general reading (point 4 as written).

**Silent:** whether a level 4 holder who is out-leveled may later reclaim it;
since only level 5 can take it and level 5 is permanent, the question does not
arise in practice.

### C-7.4 Knights

#### C-7.4.1 Recruit

Pay 1 wool + 1 ore. Take a **basic** knight from stock and place it,
inactive, on an empty corner that touches at least one of the player's roads.
The distance rule does not apply. If the player has no basic knight in stock
they must promote one first.

#### C-7.4.2 Promote

Pay 1 wool + 1 ore. Replace one of the player's knights on the board with the
next strength up from stock. Its active or inactive status is unchanged. Not
possible if no piece of the next strength is in stock. A knight can be
promoted at most once per turn. Promoting strong to mighty needs level 3 on
politics.

**Interpretation:** the once-per-turn limit counts promotions of that
knight position across the whole turn, including free ones (Smithing).

#### C-7.4.3 Activate

Pay 1 wheat. Turn one inactive knight active. A knight activated during a
given action phase cannot take a knight action in that same phase. Therefore:

- A knight may be recruited and activated in one turn, but acts only on a
  later turn.
- A knight that has just acted (and so became inactive) may be activated again
  the same turn, but it cannot act again that turn.

Formally: a knight may act in an action phase only if it was active when that
phase began and it has not acted in it yet. The one exception is a knight gained
with Treason (C-11.3): if it was active when it changed sides, it may act at once
(FAQ).

## C-8 Knight actions

An active knight (per C-7.4.3) performs one action. It becomes inactive
afterward in every case below. The three actions follow.

All movement is along the owner's **routes**: from the knight's corner, step
along the owner's roads (ships with Seafarers), corner to corner.
Intermediate corners may hold the owner's own pieces (buildings or knights)
but may not hold an opponent's piece (building or knight).

### C-8.1 Move

Destination: an empty corner (no building, no knight) reachable by a route
path. Place the knight there, inactive.

A player cannot build a settlement on a corner holding their own knight. The
knight must first leave with a Move action; if it has no legal destination,
the settlement cannot be built there. (Stated in the 2020 booklet, p10; the
2025 book only says knights block building sites.)

### C-8.2 Displace

Destination: a corner holding an opponent's knight that is strictly weaker
than the moving knight, reachable by a route path. The mover takes the corner
and becomes inactive. The displaced knight must then move to an empty corner
reachable from the corner it was displaced from, along **its own owner's**
routes, with the same rules as C-8.1 (its own status is unchanged). If it has
no such corner, it leaves the board and goes back to its owner's
stock. A player cannot displace their own knight, and a basic knight cannot
displace anything.

### C-8.3 Chase away the robber

Requires the robber to be on the board (after the first attack, C-9.6) on a
hex that the knight's corner touches. Move the robber to a different hex and
steal as in C-5.2.2 step 2 (one random card from one opponent with a building
there). The knight's strength does not matter. The new hex may be the desert,
as for a 7 (B-4.2); the 2020 booklet asked for a numbered hex (C-17.1).

## C-9 Barbarian attack

Triggered the moment the ship lands on the attack space (C-5.1).

### C-9.1 Strengths

- Barbarians: the number of cities on the board, across all players. A city
  with a metropolis counts like any other city.
- Defenders: the sum of strengths of all active knights on the board, across
  all players, including players with no cities.

### C-9.2 Barbarians win (barbarian strength > defender strength)

Every player's contribution (C-1) is computed. Pillage proceeds as follows.

1. Among players who own at least one pillageable city (a city without a
   metropolis), find the lowest contribution. A player with no active knights
   contributes 0 and so ranks lowest.
2. Every player at that lowest value is pillaged once: they choose one of
   their pillageable cities and it is reduced to a settlement (C-9.4). If
   several players tie, each loses one city.
3. If nobody owns a pillageable city, nothing happens.

Players with no cities, or only metropolises, are skipped in step 1; the
rulebook describes this as moving on to the next lowest contributor.

The owner chooses which of their cities is pillaged (FAQ; the rulebook does not
say who decides).

### C-9.3 Defenders win (defender strength >= barbarian strength)

1. If one player has the strictly highest contribution, they take a Defender
   token (1 VP). The point is earned even when no token remains: the tokens are
   only a way to keep count (FAQ).
2. If several players tie for the highest contribution, nobody gets a token.
   Instead each tied player, in turn order starting with the active player,
   draws the top card of a progress deck of their own choice. VP cards and
   the hand limit are handled as in C-5.1.1.
3. If the highest contribution is 0 (no active knights at all, possible only
   when there are no cities), nobody is rewarded (**interpretation**; the
   rulebook does not address it).

### C-9.4 Pillaging a city

- Replace the city with a settlement from the player's stock.
- If that city had a wall, the wall is removed and returns to stock.
- If the player has no settlement in stock, the city piece is kept on the board
  and treated as a settlement; it must be upgraded to a city before any other
  settlement of theirs can be upgraded.
- The returned city piece goes back to stock when replaced normally.
- Improvements, progress cards, and everything else are kept (C-7.2).

### C-9.5 After the attack

Whatever the outcome, the ship returns to the start space and every knight on
the board becomes inactive.

### C-9.6 First attack and the robber

Until the first attack has finished, the robber is off the island and cannot
be moved: a 7 forces discards only (C-5.2.2), and no card, knight action or
progress card may move the robber or steal because of it. At the first attack,
whatever the outcome, the robber is placed on the desert and from then on
behaves as in the base game.

If the first attack occurs on a roll whose production total is 7, the robber
is already active when that 7 is resolved (the event die resolves first).

## C-10 Progress cards: general rules

- Obtained only by drawing (C-5.1.1 and C-9.3). Cannot be bought, traded or
  stolen by the robber.
- Hand limit 4 (VP cards excluded), enforced as in C-5.1.1.
- Alchemy may only be played before the roll. Every other card, including one
  drawn this same turn, only during the action phase, any number per turn, in
  any order, mixed freely with other actions.
- VP cards (Printing, Constitution) are placed face up immediately when drawn
  and are not part of the hand. They cannot be stolen.
- A played card goes face down to the bottom of its own deck. It is considered
  played even if it had no effect.
- Decks are therefore recycled; **interpretation:** a draw from an empty deck
  yields nothing.
- A card that names resources affects only resource cards, and one that
  names commodities only commodity cards (2020 booklet, p7). Cards that say
  "cards" or "resource and/or commodity" affect both.
- Cards are played only on the player's own turn (in 5-6, also in their
  player 2 phase, C-14.2).

## C-11 Progress card catalog

Every card is a one-shot effect resolved when played. "You" is the player who
played the card. "VP" comparisons use all public VP.

### C-11.1 Science

| Card (copies) | Effect |
|---|---|
| Alchemy (2) | Before the roll only: choose the values of both numeric dice. The event die is rolled normally, so the red value you chose is used for any progress draw. A 7 may be chosen. |
| Crane (2) | One city improvement bought this turn costs 1 commodity less. One Crane per purchase; it may bring level 1 to 0 cost. |
| Engineering (1) | Build one city wall free. Wall rules (C-7.1) still apply. |
| Invention (2) | Swap the number tokens of any two hexes except tokens 2, 6, 8, 12. You need not border either hex. The robber stays put. |
| Irrigation (2) | Take 2 wheat for each fields hex bordering at least one of your buildings. Cities do not double this. Take what remains if the supply is short. |
| Medicine (2) | Upgrade one settlement to a city for 1 wheat + 2 ore. One card per upgrade. |
| Mining (2) | Take 2 ore for each mountains hex bordering at least one of your buildings. Cities do not double this. Take what remains if the supply is short (**interpretation**, by analogy with Irrigation). |
| Road Building (2) | Place 2 roads free, obeying road rules (B-5.1). The two roads need not touch each other. |
| Smithing (2) | Promote up to 2 of your knights one level each, free. Promotion rules (C-7.4.2) apply. |
| Printing (1) | Victory Point card: 1 VP, shown face up on draw. |

**Interpretation (Irrigation, Mining):** the robber does not block these cards,
because they are not production; the rulebook does not say.

Invention may move a token onto or off the hex that holds the robber (2020
almanac, p14); the robber stays on its hex and the new token rules the
production there. **Interpretation:** the desert has no token and cannot be
chosen.

### C-11.2 Trade

| Card (copies) | Effect |
|---|---|
| Commercial Harbor (2) | At any moment in the turn you play it, make one offer to each other player: a resource card from your hand. That player must give you one commodity of their choice, or if they have none you keep your card. One offer per player. |
| Guild Dues (2) | Pick a player with strictly more VP than you. Look at their hand (resources and commodities) and take any 2 cards. If they hold fewer than 2, take what they have (**interpretation**; the card does not say). |
| Merchant (6) | Take control of the merchant and place it on a land hex bordering one of your buildings. See C-12. |
| Merchant Fleet (2) | Name one resource or commodity. For the rest of this turn, you may trade 2 of that type to the supply for 1 other card, any number of times. |
| Resource Monopoly (4) | Name a resource. Every other player gives you 2 of it, or their only one if they hold just one. |
| Trade Monopoly (2) | Name a commodity. Every other player gives you 1 of it if they have one. |

**Interpretation (Commercial Harbor):** offers are settled one player at a time
in turn order, and the card player picks which resource each offer carries.
A player with no resource cards makes no offers.

### C-11.3 Politics

| Card (copies) | Effect |
|---|---|
| Constitution (1) | Victory Point card: 1 VP, shown face up on draw. |
| Diplomacy (2) | Remove one open road of any player (C-11.3.1). A removed opponent road returns to that player's stock. If it was your own road, you may then build one road free. |
| Encouragement (2) | Activate all your knights free. The knights activated may not act this action phase (C-7.4.3). |
| Espionage (3) | Look at another player's progress cards (not VP cards, which are already public). You may take 1 of them into your hand; it may be played this same turn, even another Espionage (2020 almanac, p17). |
| Intrigue (2) | Displace an opponent's knight as in C-8.2 without using a knight of yours. The target must stand on a corner reachable by your routes. Playable even if you have no knights on the board (2020 almanac, p16). |
| Sabotage (2) | Every other player with VP greater than or equal to yours discards half their hand (resources and commodities, rounded down), their choice. |
| Taxation (2) | Playable only after the first attack. Move the robber to a different hex and take 1 random hand card from each player (not progress cards) with a building on it. One card per player however many buildings they have there. |
| Treason (2) | Pick another player. They choose and remove one of their knights from the board. Afterwards you may put one of your own knights on the board, of strength no greater than the removed knight's, using the usual recruit placement rules; it copies the removed knight's active or inactive state, and an active one may act this same turn (FAQ). Replacing a mighty knight with a mighty knight is allowed even without politics level 3. The target loses a knight even if you cannot place one. |
| Wedding (2) | Every player with more VP than you gives you 2 hand cards of their choice (all of them if they have fewer). |

**Interpretation (Intrigue):** "reachable" means the target's corner is touched
by a road of yours, or lies on a path of your routes. If the displaced knight
has nowhere to go it is removed (C-8.2).

**Interpretation (Treason):** if no knight of equal or lesser strength is in
your stock, you place nothing; you may not place a stronger one.

**Interpretation (Taxation):** the move and steal may not be used before the
first attack (C-9.6). The robber must move to a different hex.

#### C-11.3.1 Open road (Diplomacy)

A road is **open** when at least one of its two end corners is a dead end for
the road's owner: no other road, building or knight of that owner touches the
corner. A road that forms part of an unbroken route linking two of the owner's
pieces (buildings or knights) is not open, and a rival's building or knight that
interrupts that route does not open it (FAQ). Roads that form a loop are open as
ships are in S-6.3 (FAQ).

- A road may not be removed if one of its owner's knights would then touch no
  road of theirs. A settlement or city may be left without one (FAQ).
- A player who takes up a road of their own keeps Longest Route while it is in
  hand. Who holds the tile is decided when the road is down again, so a route at
  least as long as before keeps it (FAQ). If no road can be built, it is decided
  at once.

**Open point (perspective):** the 2025 card text says the end must not touch
"your" roads or buildings, which can be read as the card player's pieces. The
2020 almanac (p16) tests for pieces of the road's own color. The spec picks
the owner of the road (so a road can be open even though the card player's
pieces are elsewhere). The 2025 end test names only roads and buildings;
the spec follows the 2020 almanac and also counts the owner's knight at that
corner as closing the end, as does the FAQ. Removing a rival's road can change
Longest Route at once (B-5.2).

## C-12 The merchant

- Control starts when a Merchant card is played (C-11.2); the player takes the
  piece and places it on a land hex bordering one of their buildings.
- While you control it you receive 1 VP and may trade with the supply 2:1 for
  the resource that hex produces (resources only, not a commodity). The 2:1
  trade yields 1 card of any other type.
- Another player playing a Merchant card takes control and the VP, placing it
  by the same rule. The current owner replaying one just moves it.
- The robber does not affect the merchant.
- There is no way to give up control otherwise.

**Silent:** whether the merchant may be placed on the desert, which produces
nothing. The usual reading permits it but it grants only the 1 VP.

## C-13 Winning

A player with 13 or more VP at any moment of their own turn wins at once. VP
sources are in C-2.8. All VP are public in this expansion (VP progress cards
are face up), so there is no hidden VP.

A player who reaches 13 outside their turn (for example by the Defender token)
wins only when it is their turn and they still hold 13.

**Interpretation:** the check is continuous within the player's own turn (as
in B-8), not just at the end of the action phase.

### C-13.1 Longest Route

B-5.2 applies unchanged except for the knight cut (C-4.1). The Longest Route
award is 2 VP.

## C-14 Five and six players

Board and count changes follow base B-9, the extra components in C-2.1, and
the C&K frame.

### C-14.1 Setup changes

1. Build the larger board per the base 5-6 rules, with the C&K sea frame.
2. Add 18 commodity cards (6 per type) and 2 Defender tokens.
3. The robber is placed beside the track, as in 3-4p; at the first attack it
   goes on a desert (see the open point below).
4. The first player gets the player 1 marker; the player three seats to
   their left gets the player 2 marker.
5. Number tokens come from the base 5-6 set (B-2.2).

**Open point (robber, 5-6):** the 2025 5-6 book does not mention the robber,
so the 3-4p rule applies, but that rule names "the desert" while the 5-6
board has two. The 2023 booklet started the robber on either desert (older
model). The spec picks: at the first attack, the active player (whose roll
triggered it) chooses which desert takes the robber.

### C-14.2 Paired turns

| Phase | Player 1 | Player 2 |
|---|---|---|
| Roll | yes | no |
| Production | yes | no |
| Action | full (trade with players and supply) | trade with supply only |

- Player 1's turn is the ordinary turn of C-5. If player 1 reaches 13 VP the
  game ends at once and player 2 does not act.
- Otherwise player 2 takes an action phase: build, recruit, promote,
  activate, knight actions, improvements, progress cards (other than
  Alchemy, which is a pre-roll card), and trading with the supply and harbors.
  Domestic trades are forbidden.
- Player 2 wins immediately on reaching 13 VP in their phase.
- Afterwards both markers move one seat left.

Knight rule: a knight activated in a player 2 phase can act at its owner's
next action phase. Barbarian attacks, draws and hand limits behave as in C-9
and C-5.1.1 whatever the roller.

**Silent:** whether player 2, holding more than 4 progress cards from a draw
made during player 1's roll, may wait until the end of their own action phase
to discard. **Interpretation:** the "own turn" allowance applies only to the
roller; everyone else discards at once, player 2 included.

**Open point (player 2 and forced exchanges):** player 2 is barred from
domestic trades. Commercial Harbor makes forced one-for-one exchanges with
each opponent, which can be read as trading with players. The spec picks:
progress card effects are not trades, so player 2 may play Commercial
Harbor (and Guild Dues, Wedding and the like) in their phase.

## C-15 Combining with Seafarers

Not part of the base expansion, but the rulebook lists its adjustments. They
are recorded here; C-18 says how the engine plays them on each sea map. The 3D
edition's combined rules (Seafarers + Cities & Knights, "Seafarers Variant")
agree with them and add the points marked 3D.

- Recommended scenarios: ones without hidden or many small islands (2025
  names Heading for New Shores and Through the Desert as good fits; The Fog
  Islands and The Four Islands as poor ones).
- Ships behave like roads for every C&K rule. Knights may move along routes of
  roads and ships and may end on a sea-hex corner.
- A knight may be moved to a sea-hex corner but not recruited there (kept
  from the 2020 booklet, p13; the 2025 book is silent). Road Building may place 2 roads, 2
  ships, or one of each (2020 almanac, p15).
- A ship move must not cut a knight off from a route of its color (2020:
  from a settlement or city of its color).
- A rival's knight on a route interrupts it as a settlement does, and the
  ships beside that knight may not be moved (3D).
- Knights on sea corners may chase away the pirate like the robber.
- The pirate starts on the attack (final) space of the barbarian track and
  enters play only after the first attack, placed as the scenario says.
- Attacks count every city and knight on every island.
- Gold fields produce only resources, never commodities; the merchant cannot
  be placed there.
- Taxation moves only the robber. Diplomacy: removing your own road allows only
  a road, removing your own ship allows only a ship. It may take an open ship
  beside the pirate (FAQ).
- Raise the scenario's victory target by 2.

## C-16 Optional variants (2020 booklet only)

Agreed before the game. Not in the 2025 rulebook.

| Variant | Effect |
|---|---|
| Knight-errant | Before rolling, an active knight may chase away the robber and becomes inactive. |
| Easy start | Each player re-rolls a 7 in their first two turns; the event die is not rolled in those turns (no ship movement, no draws). |
| Nasty | When barbarians land, each player in turn order, starting with the roller, declares how many of their active knights join the defense; only committed knights count toward both strength and contribution. |

## C-17 Edition differences

### C-17.1 General

| Topic | 2020 booklet | 2025 rulebook |
|---|---|---|
| First player | Highest roll places first; the turn overview says the player who placed the last city starts, which is the same player (round 2 runs in reverse). | Highest roll. No rule change. |
| Robber at start | On the desert, frozen until the first attack. | Beside the barbarian track; placed on the desert at the first attack. |
| Defender award | "Defender of Catan" VP cards (6). | Defender tokens (6). |
| Improvement names | Science level 1 Abbey; politics Church, Cathedral. | Science level 1 School; politics Embassy, Courthouse. |
| Trade ability | Text names the Trading House (level 2) but the illustration puts it at level 3. | Level 3 on the Trade track. |
| Metropolis wording | Taken at level 4, can be stolen by a level 5 player, immune at level 5. | Same mechanics, phrased as temporary at 4 and permanent at 5. |
| Progress hand limit | Discard immediately if a fifth card arrives off-turn. | Off-turn: discard down; own turn: until end of action phase. |
| Variants | Knight-errant, Easy start, Nasty. | Not printed. |
| Seafarers combination | Shorter list; knights may not be recruited on sea corners; a knight must stay linked to a settlement or city of its color; Road Building may place ships. | Adds pirate setup, gold fields, Taxation, Diplomacy, victory target +2; a knight must stay linked to a route of its color. |
| Chase the robber before first attack | Forbidden explicitly. | Implied by the robber being off the island. |
| Chase the robber: destination | Any numbered hex (not the desert). | Any other hex (desert allowed, as for a 7). |
| Level 4 and 5 purchase without a free city | Forbidden in general. | Stated beside the first-to-reach rule; see the open point in C-7.3. |

### C-17.2 Progress card names

| 2020 name | 2025 name |
|---|---|
| Alchemist | Alchemy |
| Inventor | Invention |
| Engineer | Engineering |
| Smith | Smithing |
| Printer | Printing |
| Master Merchant | Guild Dues |
| Bishop | Taxation |
| Deserter | Treason |
| Diplomat | Diplomacy |
| Warlord | Encouragement |
| Saboteur | Sabotage |
| Spy | Espionage |

Effects are the same except:

- **Treason / Deserter:** 2020 asks for equal strength, falling back to a
  basic knight when the matching level is unavailable; 2025 allows equal or
  lower strength.
- **Diplomacy / Diplomat:** 2025 grants one immediate free road on removing
  your own; 2020 lets you place the removed road elsewhere or decline. 2025
  adds the "continuous route between two pieces" clause to what counts as open.
- **Intrigue:** 2020 also says the player may place a basic knight afterward;
  the 2025 card does not.

### C-17.3 5-6 player extension

| Topic | 2023 booklet | 2025 rulebook |
|---|---|---|
| Turn model | Paired players. | Paired players, same rules. |
| Earlier editions | Used a special building phase, now dropped. | n/a |
| Defender award | 2 extra cards. | 2 extra tokens. |
| Robber start | Either desert. | Beside the track, as in 3-4p. |
| Knight activation by player 2 | Spelled out: acts at next turn. | Implied by C-7.4.3. |

## C-18 Engine status

The engine plays this expansion (option `cities`) on the standard, large and
huge boards, 2-6 players, with or without paired turns:

- `cities.go`: the option, setup with a city, commodities, improvements,
  metropolises, walls and the choices put to players.
- `knights.go`: recruiting, activating, promoting, moving, displacing and
  chasing the robber.
- `barbarians.go`: the event die, the ship, the attack and its results.
- `progress.go`: the decks, drawing, the hand limit and every card.
- `bot_cities.go`: the computer players (`docs/strategy/03-cities-and-knights.md`).

Readings and limits:

- With Seafarers (C-15) it is played on all nine sea maps, to 2 points more
  than the map's own. The rulebooks recommend `islets` and `divide` and give no
  rules for single scenarios, so what each of the others needs is our own
  reading, in X-26.
- It is played with each of the five Traders & Barbarians scenarios (X-17 to
  X-21); the readings are in X-26. With Barbarian Attack its knights stand on
  sides.
- At sea a knight changes between roads and ships where its owner has a
  building, as the route itself does (S-6.1), or where it sets out.
- The bandit waits with the pirate for the first attack. It then lands where
  the map starts it, or on a desert as in C-14.1 when that is where it starts.
  On a map that starts without one (`open`) both stay off until a 7 or a card
  brings them in.
- A knight beside both the bandit and the pirate chases the one its player
  names, and only that one moves.
- A seat that a roll pays gold has received something: the level 3 science
  ability gives it nothing more.
- A progress card that would change nothing cannot be played.
- `State.Cities.Tokens` counts the Defender tokens left and stops at 0; points go
  on being awarded (C-9.3).
- Treason places the strongest knight the player may have; the player picks
  only the corner, or takes none.
- In paired turns (B-9.1) the second player has until the end of their own
  phase to get down to the hand limit for cards gained in it, and drops at
  once what the roll of the first player drew them.
- On boards with two deserts the player whose turn it is picks the desert
  where the robber arrives after the first attack.
- The table calls the mode Cities & Knights, the name players know, and shows
  our own names for its levels and knights; the progress cards keep the names
  used here.
