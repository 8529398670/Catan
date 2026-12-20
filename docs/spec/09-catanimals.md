# Catanimals

Rules spec for the Catanimals scenario (2010), written in our own words for
the engine. Source: the German sheet
(`local/rulebooks/07-scenario-packs/Catanimals-German.pdf`, 1 page) and our
translation of it, both checked against the page image. There is no official
English text and no FAQ.

Rule ids (`CA-3.1`) can be cited from code comments and tests. Base-game
rules are cited as `B-x.y` (see `docs/spec/01-base.md`) and are not restated.
Everything not mentioned here follows the base game. Where the sheet is
silent, the choice made here is marked "Interpretation" or listed in CA-7.

## CA-1 Overview

| | 3-4 players | 5-6 players |
|---|---|---|
| Win target (VP) | 12 | 11 |
| Animals | 5 | 5 |
| VP per animal | 1 | 1 |
| Points needed to claim one | 3 | 3 |

There is one animal for each resource. Players collect points in a resource by
building beside its terrain and at its harbor, and the leader in each resource
holds its animal. An animal works like a small Longest Route.

| Term | Meaning |
|---|---|
| Animal | One of five tiles, one each for brick, wood, wool, wheat and ore. |
| Resource points | A player's count in one resource (CA-3.1). They are not victory points. |
| Special harbor | A 2:1 harbor (B-2.4). |

## CA-2 Setup

As the base game. All five animals start beside the board, held by nobody.

## CA-3 Rules

### CA-3.1 Resource points

Each building earns its owner points, depending on where it stands:

| Beside the building | Settlement | City |
|---|---|---|
| Each producing hex, in that hex's resource | 1 | 2 |
| A special harbor, in that harbor's resource | 1 | 2 |
| A 3:1 harbor | 0 | 0 |
| A desert or the sea | 0 | 0 |

- Hexes are counted one by one: a settlement between two forests earns 2 wood
  points.
- Number tokens, the robber and the cards a hex has paid do not matter.
- Points follow from the buildings on the board, so they are public and need
  no counters of their own.
- Interpretation: the two starting settlements count.

Example: a settlement touching a hill, a field and a pasture, on the 2:1 wool
harbor, earns 1 brick, 1 wheat and 2 wool. As a city it earns 2, 2 and 4.

### CA-3.2 Claiming and losing an animal

1. The first player with 3 points in a resource takes its animal.
2. It moves at once to a player whose points in that resource are strictly
   higher than the holder's. A tie leaves it where it is.
3. Each animal is worth 1 VP while held. A player may hold several.

One build can claim or move several animals at once. Only the builder's points
go up, so two players never qualify at the same moment.

Interpretation: an animal can already be claimed during the setup, for example
by a settlement between three forests.

### CA-3.3 Falling points

In the base game points never go down. Where an expansion can remove or
downgrade a building (CA-6), check each animal again, in the same spirit as
Longest Route (B-5.2). This is interpretation:

| After the loss | Result |
|---|---|
| The holder has 3 or more and nobody has more | The holder keeps it |
| One player has the most, with 3 or more, and it is not the holder | That player takes it |
| Several others tie for the most, all above the holder | Set aside until one player alone leads with 3 or more |
| Nobody has 3 | Set aside |

## CA-4 Winning

As B-8 with the target of CA-1. Animals count as soon as they are held, so
claiming one during your own turn can win the game, and losing one can put a
player back below the target.

VP sources: those of B-8, plus 1 per animal.

## CA-5 Five and six players

Only the target changes. It is lower than with 3-4 players, the reverse of
what one might expect, but the sheet is clear about it. A likely reason, not given
there, is that the same five animals are shared among more players.

## CA-6 With other expansions

The sheet allows any expansion scenario and raises that scenario's own target
by 1 or 2 VP, without saying when to use which.

Interpretation: add 2 with 3-4 players and 1 with 5-6, which matches the base
game's 12 and 11.

The rest of this section is interpretation too:

| Expansion | Reading |
|---|---|
| Seafarers | Gold hexes earn no points, because they have no resource of their own. Buildings on every island count. |
| Cities & Knights | The starting city counts as a city. A metropolis counts as a city. Commodities do not matter: a city on a pasture earns 2 wool points. A pillaged city (C-9.4) drops to a settlement's points. |
| Traders & Barbarians | Only hexes that produce one of the five resources earn points. |
| Explorers & Pirates | Not covered. Its harbor settlements need a decision first. |

## CA-7 Open points

- **Raising the target by 1 or 2.** Left open by the sheet; see CA-6.
- **Starting settlements.** The sheet gives points for building a settlement
  and does not mention the setup. The spec counts every building on the board,
  which also makes the points easy to check at a glance.
- **Taking an animal.** The sheet says a player "may" take it. The spec makes
  it automatic, since there is never a reason to decline.
- **Two players.** Not covered by the sheet.

## CA-8 Data summary

What a game state needs beyond the base game: the holder, if any, of each of
the five animals. Resource points can always be worked out from the board, but
the holder cannot, because ties depend on who got there first.

Useful tests: a holder always has 3 or more points; nobody has more points than
a holder; a tie never moves an animal; an upgrade to a city adds 1 point for
each producing hex and special harbor it touches.

## CA-9 Engine status

Not built. Nothing in `server/engine/` implements this scenario yet.
