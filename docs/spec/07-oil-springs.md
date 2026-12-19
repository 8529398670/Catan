# Oil Springs

Rules spec for the Oil Springs scenario (2011, 3-4 players, with its own 5-6
player rules), written in our own words for the engine. Source: the English
rulebook (`local/rulebooks/07-scenario-packs/Oil-Springs.pdf`, 6 pages) and
the publisher's two-question FAQ (`local/rulebooks/08-faq/md/Oil-Springs-FAQ.md`).
Rulings from the FAQ are marked "(FAQ)". Boards, track and token counts were
read from the page images.

Rule ids (`OS-5.2`) can be cited from code comments and tests. Base-game
rules are cited as `B-x.y` (see `docs/spec/01-base.md`) and are not restated.
Everything not mentioned here follows the base game. Where the rulebook is
silent, the choice made here is marked "Interpretation" or listed in OS-13.

## OS-1 Overview

| | 3-4 players | 5-6 players |
|---|---|---|
| Win target (VP) | 12 | 12 |
| When the target is checked | after the turn and its disaster (OS-9.1) | same |
| Oil springs | 3 | 4 |
| Oil in the game | 15 | 21 |
| Oil one player may hold | 4 | 6 |
| Metropolises available | 4 | 6 |
| Lost number tokens that end the game | 5 | 8 |

Three hexes (four with 5-6 players) produce oil. Oil can be turned into other
resources or used to build metropolises, and every fifth oil used brings a
disaster. Oil can also be put away for good, which earns points.

## OS-2 Glossary

| Term | Meaning |
|---|---|
| Oil | A sixth resource, held as public tokens instead of hidden cards (OS-4). |
| Oil spring | A hex covered by an Oil Spring tile. It has a number and produces oil only. |
| Oil supply | The oil tokens not held, sequestered or lost. |
| Use | Spend oil by converting it (OS-5.1) or building a metropolis (OS-5.2). Only use moves the marker. |
| Sequester | Take one own oil out of the game for points (OS-6). Not a use. |
| Lost oil | Oil taken out of the game by a disaster (OS-8.3). It earns nobody points. |
| Marker | The position 0-5 on the disaster track: the oil used since the last disaster. |
| Dead hex | A hex whose number token a disaster removed. It never produces again. |
| Metropolis | An upgraded city: 3 VP, 3 resources, safe from floods. Not the Cities & Knights piece of the same name (C-7.3). |
| Champion | Holder of the Champion of the Environment tile, worth 1 VP (OS-6.2). |

## OS-3 Setup

### OS-3.1 Components

| Component | Box | 3-4p | 5-6p |
|---|---|---|---|
| Oil tokens (the back shows the sequestered side) | 21 | 15 | 21 |
| Metropolis tokens | 6 | 4 | 6 |
| Oil Spring tiles | 4 | 3 | 4 |
| Champion tile | 1 | 1 | 1 |
| VP tokens, for sequestered oil | 7 | 5 reachable | 7 reachable |
| Disaster track with marker | 1 | 1 | 1 |

The four tiles are a desert one printed 5, a desert one printed 9, a forest
one and a pasture one. The last two have no number: the hex keeps its token.
With 3-4 players only one of the two desert tiles is used.

The VP tokens match the oil exactly: 15 oil make at most 5 sets of three, and
21 make 7, so they cannot run out.

### OS-3.2 Fixed board, 3-4 players

Each row is read west to east. Oil springs are in bold.

| Row | Hexes |
|---|---|
| 1 | pasture 11, pasture 12, fields 9 |
| 2 | hills 4, mountains 6, hills 5, **pasture 10** |
| 3 | **desert 5**, forest 3, fields 11, forest 4, fields 8 |
| 4 | hills 8, pasture 10, **forest 9**, mountains 3 |
| 5 | mountains 5, fields 2, forest 6 |

These are the 19 base hexes and the 18 base tokens (B-2), plus the 5 printed
on the desert's tile. The board therefore has three 5s.

Harbors, clockwise from the top left. Each is on the named side of the named
hex:

| Harbor | Hex | Side |
|---|---|---|
| 3:1 | pasture 11 (row 1) | upper left |
| 2:1 wool | pasture 12 | upper right |
| 3:1 | pasture 10 (row 2, the oil spring) | upper right |
| 3:1 | fields 8 | right |
| 2:1 brick | mountains 3 | lower right |
| 2:1 wood | fields 2 | lower right |
| 3:1 | mountains 5 | lower left |
| 2:1 wheat | hills 8 | left |
| 2:1 ore | hills 4 | left |

### OS-3.3 Fixed board, 5-6 players

The numbers and the four springs are fixed. The other terrain is dealt as for
any 5-6 game.

| Row | Numbers |
|---|---|
| 1 | 4, 5, 2 |
| 2 | 6, 11, 10, 8 |
| 3 | 3, 12, **desert 9**, 12, **pasture 4** |
| 4 | 9, **forest 10**, 3, 6, 9, 8 |
| 5 | 8, 5, 2, 5, 3 |
| 6 | 11, 4, 9, 6 |
| 7 | 11, **desert 5**, 10 |

These are the 28 tokens of B-2.2 plus the two printed numbers.

1. Both deserts go on the spots shown, under the two numbered tiles.
2. Deal the other 28 hexes at random.
3. If the hex on the forest spring's spot is not a forest, swap it with a
   forest. Do the same for the pasture spring with a pasture. (Interpretation:
   choose the hex to swap at random, and never one already on its spot.)

Harbors, clockwise from the top left, named by the number and row of their hex:

| Harbor | Hex | Side |
|---|---|---|
| 3:1 | 4 (row 1) | upper left |
| 2:1 wool | 5 (row 1) | upper right |
| 3:1 | 8 (row 2) | upper right |
| 3:1 | 8 (row 4) | right |
| 2:1 brick | 3 (row 5) | lower right |
| 2:1 wool | 10 (row 7) | right |
| 2:1 wood | desert 5 (row 7) | lower right |
| 3:1 | 11 (row 7) | lower left |
| 2:1 wheat | 11 (row 6) | left |
| 3:1 | 9 (row 4, west end) | lower left |
| 2:1 ore | 3 (row 3) | left |

The frame is small and mostly grayed out in the drawing, so these sides are
less certain than those of the 3-4 player board.

### OS-3.4 Variable board

The rulebook warns that this makes for a swingy game.

1. Lay out the board as in B-3.1.
2. Put a numbered tile on the desert: the 5 or the 9, whichever is not already
   on a hex next to it. If both or neither qualify, pick at random. With 5-6
   players both deserts get a tile, one each.
3. Put the pasture tile on the pasture with the second **highest** chance of
   being rolled.
4. Put the forest tile on the forest with the second **lowest** chance.
5. Where several hexes tie in step 3 or 4, take one that touches no other
   spring. If none does, swap number tokens until no two springs touch.

Chances are the pips of B-2.2. Interpretation: rank the different pip values,
not the hexes, so pastures on 6, 8, 9 and 4 give the 9. If all hexes of that
terrain have the same pips, any of them qualifies.

### OS-3.5 Start

- The robber starts off the board. The first 7 or Knight brings it on.
- The marker starts on 0, and all oil in play starts in the oil supply.
- Starting pieces are placed as in B-3.2; the rulebook's board shows none.
- Interpretation: a second settlement next to a spring takes 1 oil as one of
  its starting resources.

## OS-4 Oil

### OS-4.1 Production

- A spring produces when its number is rolled and the robber is not on it: 1
  oil for a settlement, 2 for a city, 3 for a metropolis.
- It produces oil only. The forest and pasture springs no longer give wood or
  wool (FAQ).
- The shortage rule of B-4.1 does not apply to oil. Deal it in
  single tokens, clockwise from the roller, round after round, until everyone has what they earned or the supply is empty.
- A player at the limit (OS-4.2) is passed over. Their excess stays in the
  supply and can go to the others.

### OS-4.2 Limit

A player may never hold more than 4 oil (6 with 5-6 players). Sequestered oil
does not count. Anything that would take a player past the limit is refused:

| Source | At the limit |
|---|---|
| Production | The excess is not taken. |
| Robbery | Oil cannot be chosen. |
| Trade with a player | The trade is not allowed if either side would end above the limit. |
| Invention | Oil can be picked only up to the limit. |
| Monopoly | See OS-4.5. |

### OS-4.3 Visibility and trading

- Oil is public: everyone sees how much each player holds.
- It can be traded with other players like any resource (B-6).
- It cannot be bought from the bank at any rate, 4:1 or harbor.
- Interpretation: it cannot be **given** to the bank either. The rulebook only
  forbids buying it, but selling would be a way to spend oil without moving
  the marker.

### OS-4.4 Rolling a 7 and the robber

- Each oil counts as one card toward the limit of 7 (B-4.2), and may be among
  the cards discarded. Discarded oil returns to the supply. It is not used, so
  the marker stays.
- The robber may stand on a spring, which then does not produce. It may not
  move to a dead hex.
- The thief chooses: 1 oil, or 1 random card from the hidden hand. Oil needs
  room under the limit. The same goes for a Knight.
- A player holding only oil can be robbed, unless the thief is at the limit.

### OS-4.5 Development cards

- **Invention** may take 1 or 2 oil from the supply.
- **Monopoly** may name oil. If the limit stops the player from taking
  everything, they take 1 from each opponent who has some, starting with the
  next player and going clockwise, round after round until they are full.

## OS-5 Using oil

Both uses are open to the player on turn in their action phase, as often as
they can pay and the marker allows (OS-7). The oil returns to the supply. A
player who has sequestered oil this turn cannot use any (OS-6.1).

### OS-5.1 Convert

Pay 1 oil, take 2 resources of one kind, not oil. Interpretation: the bank
must have both cards.

### OS-5.2 Build a metropolis

- Cost: 1 brick + 1 wheat + 1 ore + 2 oil.
- Upgrades one of the player's own cities, anywhere on the board. The city
  piece stays, with a metropolis token under it.
- Worth 3 VP in total, in place of the city's 2. Produces 3 of its hex's
  resource, or 3 oil at a spring.
- Not affected by floods (OS-8.2).
- A player may own several (FAQ). When the tokens run out, no more can be
  built. Nothing in the rules removes a metropolis, so tokens never come back.

## OS-6 Sequestering oil

### OS-6.1 Action

- On their turn a player may sequester 1 of their oil, at most once a turn.
- It leaves the game for good, and is kept face down in front of the player
  as a public count.
- It is not a use and never moves the marker.
- Using and sequestering exclude each other: a player who has done one this
  turn cannot do the other.

### OS-6.2 Points

| For | VP |
|---|---|
| Every 3 oil the player has sequestered | 1 |
| Being Champion | 1 |

The first player with 3 sequestered oil becomes Champion. The tile moves at
once to a player who has sequestered strictly more than the holder; a tie
leaves it where it is.

## OS-7 The disaster track

- Every oil used moves the marker up by 1. Trading, discarding, losing or
  sequestering oil does not.
- The marker cannot pass 5. At position `m`, only `5 - m` more oil can be
  used this turn. On 4 a metropolis (2 oil) cannot be built, but 1 oil can
  still be converted.
- At 5 a disaster is due. No more oil can be used this turn; the rest of the
  turn goes on as usual.
- The disaster (OS-8) is resolved after the turn ends and before the next
  player rolls. The marker then goes back to 0.
- The marker keeps its place between turns when no disaster was due.

## OS-8 Disasters

### OS-8.1 Roll

Roll two dice. This is not a production roll: nobody produces or discards, and
the robber stays put.

| Total | Effect |
|---|---|
| 7 | Flood (OS-8.2) |
| Anything else | Pollution on one hex with that number (OS-8.3) |

### OS-8.2 Flood

Every building on a coastal corner, of every player, is hit at once:

| Building | Result |
|---|---|
| Settlement | Removed and returned to its owner's stock |
| City | Becomes a settlement |
| Metropolis | Unharmed |

- Roads stay.
- An emptied corner is open to any player under the normal rules (B-5.3).
- Remove the settlements first, then reduce the cities, so the freed pieces
  can be used. Interpretation: if the owner still has no settlement in stock,
  the city piece stays and counts as a settlement, as in C-9.4.
- A removed settlement may have been cutting a route, and the harbor it stood
  on is lost. Recompute Longest Route (B-5.2) and trade rates.

### OS-8.3 Pollution

1. Find the hexes showing the rolled number, springs included. If there is
   none left, nothing happens. If there are several, pick one at random with
   equal chances.
2. **Not a spring:** remove its number token and put it on the disaster track.
   The hex is dead. Buildings, roads and harbors around it stay. If that was
   the last free space, the game ends (OS-9.2).
3. **A spring:** 3 oil from the supply are lost. The spring keeps its number,
   goes on producing and can be hit again.
4. If the supply is empty, the players lose the oil instead: one token each in
   turn, clockwise from whoever caused the disaster.
   Interpretation: this also covers a supply of 1 or 2, makes up a total of 3,
   skips players without oil, and stops when nobody has any.

Interpretation: a robber standing on the hex protects nothing. If the hex
dies, the robber stays there until it is next moved.

## OS-9 End of the game

### OS-9.1 Victory

This replaces B-8. Reaching 12 VP during a turn does not end the game. The
check comes after the turn and after its disaster, if there was one: if the
player whose turn it was still has 12 or more, they win.

A flood can therefore undo a winning turn: a player who reaches 12 and then
loses a coastal settlement and has a coastal city reduced is back on 10, and
play goes on.

Interpretation: only the player whose turn it was is checked, as in B-8.
Someone else on 12 has to still have it at the end of their own turn.

### OS-9.2 The island is abandoned

When the 5th number token is lost (the 8th with 5-6 players), the game ends at
once, before OS-9.1 is checked. Nobody wins outright, whatever the points. The
Champion gets a "pyrrhic victory"; if there is no Champion, nobody gets
anything.

## OS-10 Five and six players

Board, counts and limits are in OS-1 and OS-3. The rest is as above, plus the
following.

### OS-10.1 Special building phase

The rulebook predates paired turns (B-9.1) and is written for the special
building phase (B-9.2). The order is:

1. The active player's turn.
2. Its disaster, if due, and the victory check (OS-9.1).
3. The special building phase, for everyone except that player.
4. A disaster, if one became due in step 3.
5. The next player's turn.

In step 3:

- Oil cannot be converted or sequestered.
- Oil can be used for metropolises only, and the marker still cannot pass 5.
  All builders in the phase share what is left on the track.
- A disaster that becomes due waits until everyone has had their chance to
  build.

Interpretation: "the player who caused the disaster" (OS-8.3) is then the one
whose metropolis moved the marker to 5.

### OS-10.2 Paired turns

Not covered by the rulebook. Suggested reading, if the engine offers it:
player 2's action phase is a full one for oil (convert, build or sequester,
with their own once-a-turn limits), since B-9.1 lets them trade with the bank.
Each player's phase is followed by its own disaster and victory check, so that
player 2 starts with a marker below 5.

## OS-11 Wide-open variant

Three optional changes the rulebook offers for a harsher game:

| Change | Effect |
|---|---|
| Variable board | OS-3.4 |
| Use and sequester in the same turn | Drops the last point of OS-6.1; still at most 1 sequestered a turn |
| No oil limit | Drops OS-4.2 |

Each could be a table option of its own. The rulebook considers them less
balanced.

## OS-12 Data summary

| Build | Cost | VP |
|---|---|---|
| Metropolis (on a city) | brick + wheat + ore + 2 oil | 3 (replaces the city's 2) |

VP sources: those of B-8, plus metropolis 3, every 3 sequestered oil 1,
Champion 1.

What a game state needs beyond the base game:

- per player: oil held, oil sequestered, and whether they have used or
  sequestered oil this turn;
- per hex: spring or not, dead or not;
- per building: metropolis or not;
- for the table: oil supply, marker, number tokens lost, metropolis tokens
  left, Champion, and who moved the marker to 5.

All of it is public. Oil is conserved: supply + held + sequestered + lost is
always 15 (21 with 5-6 players), which makes a good test invariant.

## OS-13 Open points

Where the rulebook is silent or can be read two ways, the spec picks one.
Smaller choices are marked "Interpretation" where they come up.

- **Selling oil to the bank.** Only buying is forbidden. The spec forbids both
  (OS-4.3).
- **Small supply at a polluted spring.** The rulebook has players give up oil
  when the supply is empty, without saying how much, and does not mention a
  supply of 1 or 2. The spec always takes 3 in total (OS-8.3).
- **Abandoned island and 12 points.** The disaster that removes the last token
  can follow a turn that reached 12. The spec ends the game without a winner,
  because the victory check comes after the disaster (OS-9.2).
- **Points reached in the special building phase.** The rulebook does not say
  whether a builder can win there. The spec says no (OS-9.1), in line with the
  engine's B-9.2.
- **Second-ranked hex on a variable board.** Ranking by pip value or by hex
  gives different results when hexes tie. The spec ranks by pip value
  (OS-3.4).
- **Turn structure for 5-6 players.** Special building phase as printed, or
  paired turns as in current editions (OS-10). To be decided before the engine
  work.
- **A loose 3 token.** The 5-6 player drawing shows an extra 3 beside the
  board, which the text never explains. The 30 hexes are complete without it,
  so the spec ignores it.
- **Other expansions.** The rulebook gives no rules for combining this
  scenario with Seafarers, Cities & Knights or Traders & Barbarians. The spec
  covers it on its own.

## OS-14 Engine status

Not built. Nothing in `server/engine/` implements this scenario yet.
