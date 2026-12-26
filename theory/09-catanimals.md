# Catanimals strategy

Everything in this file is **[derived]**: our own reasoning from the rules and
the numbers below. Catanimals is specced but not built in the engine, so
nothing here has been tested and no bot plays it. The aim is to say how to
play it well and what a bot would need. The base game's ideas in
[01-base.md](01-base.md) still apply, and the rules are in
[../docs/spec/09-catanimals.md](../docs/spec/09-catanimals.md). How results
are judged is in [bot-testing.md](bot-testing.md).

The scenario adds five animals, one per resource. A building scores points in
the resources of the hexes it touches and of a 2:1 harbor beside it (a
settlement 1 per hex or harbor, a city 2). Reaching 3 points in a resource
takes its animal, and it moves only to a player with strictly more (CA-3.2).
Each animal is 1 VP. The points depend only on where the buildings stand, not
on dice.

## 1. The numbers that drive it

- **Five animals are 5 of 12 VP**, 42% of the 3-4 player target (CA-1), and 5
  of 11 with 5-6 players.
- **A corner scores 2 points on average.** 18 producing hexes with 6 corners
  each give 108 hex-corner pairs over 54 corners (standard board, deserts
  count nothing, CA-3.1). Interior corners score 3, coastal ones 1 or 2, plus
  1 for a 2:1 harbor in its resource. A city doubles all of it.
- **Brick and ore are short.** Each has 3 hexes, so 18 hex-corner pairs against
  24 for wood, wool and wheat. Their animals take fewer buildings to claim,
  and also fewer to lose: there are fewer corners to fight over.
- **Ways to reach 3 in one resource**, with buildings you would build anyway:

| Route | Buildings |
|---|---|
| Three settlements, one hex each | 3 buildings |
| A city on one hex + a settlement on another | 2 buildings |
| A city on a corner touching two hexes of the resource | 1 city |
| A settlement on a corner with two such hexes and a 2:1 harbor of it | 1 settlement |
| A city on a hex of the resource beside its own 2:1 harbor | 1 city (4 points) |

The harbor routes are the cheap ones: a coastal corner with 1 hex of the
resource and its 2:1 harbor scores 2 as a settlement and 4 as a city. Because
the starting settlements count (CA-3.1, an interpretation), an animal can be
taken in the setup.

- **A taken animal costs the holder 1 and gives you 1**, a 2 VP swing, the same
  as Largest Army changing hands, and there are five of them.
- **A city upgrade is the best animal move.** It adds +1 VP and +1 point in
  every resource the corner touches, up to 3 resources at once. Upgrading a
  3-resource corner moves up to 3 animals toward you.

## 2. Opening

1. **Production still comes first**, but add a bonus for the animal points:
   each point toward 3 in an unclaimed resource is worth about 1/3 VP, and a
   claim in the setup is worth a full VP at no cost.
2. **Spread over resources you lack for production anyway.** Variety in the
   base game ([01-base.md](01-base.md) section 2) gives you one point or more
   in several resources, which is also where animals are close. A player on
   all five resources has points everywhere and can contest any animal.
3. **A harbor corner is worth more than in the base game** when the 2:1 harbor
   is of a resource you make: 1 extra point now and 2 once a city. A 3:1
   harbor scores nothing (CA-3.1).
4. **Second placement.** Take the corner that gets a resource to 2 points
   with an unclaimed animal still available; a later city can finish it.

## 3. Mid-game

- **Claim the free animals first.** An unclaimed animal needs 3 points, a held
  one needs more than the holder. At 3 points the holder is easy to pass.
- **Count the cost to take one.** To take an animal you need h + 1 points where
  h is the holder's count. A city upgrade adds the points of its resource hexes
  and harbor, so look for corners that touch the resource twice or more.
- **Do not duel over an animal you cannot win.** If the holder has 4 and you
  have 1, a rival who can reach 3 elsewhere is a better target than the
  holder. Contest the animals where the gap is 1 or 2.
- **Cities where the animals are.** When choosing which settlement to upgrade,
  take the one whose upgrade claims or takes an animal, even over a higher
  producing one. An upgrade that takes an animal is 2 VP of progress (city
  +1, animal +1) plus the swing.
- **Blocking spots.** Buildings can only be added, so the way to keep a rival
  from an animal is to occupy the corners that touch the resource, or to
  settle there for the distance rule. This is the same logic as blocking a
  good harbor in the base game.
- **Longest Road and Largest Army** are 2 VP each and still matter. Animals
  cost no extra pieces, so they speed up everything else rather than replace
  it.

## 4. Endgame

- **Count animals like Longest Road.** Each is one VP, held until someone
  gets strictly more. A rival 1 point behind an animal can take it with one
  upgrade; check this before you pass the turn.
- **Last VPs.** With 10 VP and an animal one upgrade away, the upgrade
  can be the winning move: +1 city VP and +1 for the animal.
- **No hidden points.** Resource points are public (CA-8), so a rival's
  closeness to an animal is always known.

## What a bot would need

Hooks: `spotValue` (corner score), `botGoals` (the city goal picks the best
settlement by `spotValue`), `citySpots`, `botSetupSettlement`, `state.Points`
(threat and robber targeting already read it), `botRobberHex`.

1. **Animal state.** The holder per animal (CA-8). Resource points can be
   recomputed from the board, so write a helper `animalPoints(seat, resource)`
   and a function `animalGain(seat, vertex, build)` returning the change in
   animals held: +1 per animal claimed or taken, -1 per animal this build
   makes the seat lose (none, until buildings can fall, CA-3.3).
2. **`spotValue` term.** Add `AnimalWeight x animalGain` plus a partial-credit
   term of AnimalWeight / 3 per point gained in a resource that is unclaimed
   or held by someone within 2 points. Start with AnimalWeight = 10 dots
   (a VP is about that much on a corner), and tune it by arena.
3. **City goal.** In `botGoals` the city goal uses `spotValue` of the upgrade,
   so with the term above the best city spot becomes the one that claims
   animals. Let the settlement-first rule (`SettleFirstUntil`) stay.
4. **Setup.** `botSetupSettlement` uses the same term, so a corner touching
   two hexes of a resource plus its harbor is rated as a claimed animal.
5. **Robber and victims.** `threat` uses public points, which will include
   animals once the engine counts them. No change needed. A rival one upgrade
   from an animal, close to winning, can be added to the threat value.
6. **Trades.** `botRespond` already refuses players within 2 points of
   winning; with animals that margin should use points including them.
7. **Tests.** A holder always has 3 or more points; nobody has more points than
   the holder; a tie never moves an animal; a city upgrade adds the points of
   each producing hex and special harbor it touches (CA-8).
