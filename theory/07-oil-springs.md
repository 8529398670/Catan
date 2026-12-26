# Oil Springs strategy

Everything in this file is **[derived]**: our own reasoning from the rules and
from the numbers below, checked by hand or by a throwaway dice calculation
where stated. Oil Springs is specced but not built in the engine, so nothing
here has been tested and no bot plays it. The aim is to say how to play it
well and what a bot would need. The base game's ideas in
[01-base.md](01-base.md) still apply. The rules are in
[../docs/spec/07-oil-springs.md](../docs/spec/07-oil-springs.md); how results
are judged is in [bot-testing.md](bot-testing.md).

## 1. The numbers that drive it

Win target 12 VP, checked after the turn's disaster (OS-1, OS-9.1).

**Oil prices, in cards.** A bank trade costs 4 cards for 1, so 1 oil converted
into 2 cards (OS-5.1) is worth far more than a bank card. Rough values:

| Use of 1 oil | Return | Moves the marker |
|---|---|---|
| Convert | 2 cards | yes, 1 |
| Sequester | 1/3 VP; a VP is about 5 cards (a city upgrade) | no |
| Metropolis (2 oil + brick, wheat, ore) | +1 VP over the city, +1 production | yes, 2 |

So converting is the best rate (2 cards), sequestering about 1.7 cards, and a
metropolis about 1 card per oil beyond its own cards. The metropolis also
makes a corner flood-proof, which the other two do not.

**Oil income** (fixed 3-4 player board, OS-3.2). The springs are on 10, 5 and 9
with 3, 4 and 4 dots, 11 in all. A settlement on the 5 or 9 gets 4/36 = 0.11
oil a roll, a city 0.22, a metropolis 0.33. A city on a 4-dot spring needs 2
hits for 3 oil, which is 18 rolls on average, about 4.5 rounds at 4 seats.
Holding is capped at 4 (OS-4.2), so income beyond one use or sequester a turn
is wasted.

**Disaster dice**, per disaster, on the fixed board (19 hexes, tokens counted
from OS-3.2):

| Roll | Chance | Result |
|---|---|---|
| 7 | 6/36 = 16.7% | flood |
| 10, 5 or 9 landing on a spring | 13.4% | 3 oil lost, hex stays alive |
| any other number with a live hex | 69.9% | a hex dies |

The spring figure is 3/36 x 1/2 + 4/36 x 1/3 + 4/36 x 1/2, since the 10 and 9
are shared with one other hex each and the 5 with two. A throwaway simulation
of the dice alone (20,000 runs, no players) ended the island after 7.7
disasters on average, that is the 5th dead hex, about 38 oil used in total. It
ignores that a number with no live hex does nothing, so it is only a guide.

**Flood exposure.** A flood removes every coastal settlement and downgrades
every coastal city, so each coastal building costs its owner 1 VP, while a
metropolis costs 0. On the standard map 30 of the 54 corners are coastal.
Expected loss per disaster is about (coastal buildings) / 6 VP, and everyone
pays it, not just the player who used the oil.

## 2. Opening

1. **Production still first.** A spring corner is an ordinary corner plus oil,
   but oil gives one build (the metropolis) and one conversion a turn at most,
   so one spring is enough. A second spring corner mainly denies others.
2. **Interior corners are worth more here.** A coastal settlement is a 1 VP
   liability on every flood (1 in 6 disasters); an interior one is not.
   Prefer interior corners when the production is equal, and go coastal for
   harbors only when the harbor is worth it.
3. **A spring on a high number beats a spring on 10.** The 5 and 9 are 4-dot,
   the 10 is 3-dot (OS-3.2). On the variable board (OS-3.4) the springs sit on
   the second-best and second-worst numbers, so judge each by its dots.
4. **Second settlement beside a spring** earns 1 oil at the start
   (OS-3.5, an interpretation), a small head start to a first conversion.

## 3. Mid-game: use, convert or sequester

- **Convert early and in small amounts.** Oil is worth 2 cards each and
  piles to the cap of 4, so a player at the cap loses income. Convert when it
  completes a build this turn.
- **Metropolis when the city is already built.** The cost in cards is 3 for
  +1 VP, the cheapest VP in the game, and 2 oil is 40% of a disaster. It also
  adds 1 to the hex's output (3 instead of 2). Build it on a coastal city first: it removes that
  building from the flood.
- **Sequester when the marker is high.** It never moves the marker, so it is
  the way to turn oil into points without feeding disasters. The one-a-turn
  limit and the use-or-sequester exclusion (OS-6.1) mean a turn is either
  one or the other.
- **The Champion tile** is 1 VP for the first player to sequester 3 oil
  (OS-6.2). It moves only to a player with strictly more, so the first to 3
  keeps it against equal rivals. Whoever has a city on a 4-dot spring and
  a free turn gets there first.
- **Pulling the trigger.** The player who moves the marker from 4 to 5 sets off
  a disaster after their turn. Do it when your own exposure is lower than the
  table's (mostly interior or metropolises), or when you are not winning and a
  dead hex hurts a leader. Do not do it when you are coastal and others are
  not.
- **Marker at 4.** Anyone can set off a disaster with 1 oil. Treat it as the
  state where the next turn's player decides, and shield or sequester before
  passing.

## 4. Endgame

- **Do not win into a flood.** A turn that reaches 12 is checked after its
  disaster (OS-9.1). If you push the marker to 5 on the winning turn and you
  are coastal, the flood can drop you back to 10. Win with the marker below 5,
  or with the exposed buildings already metropolises.
- **The island clock.** At 4 dead hexes one more ends the game with no winner
  (OS-9.2), and about 7 in 10 disasters kill a hex. A leader should finish
  before that; a trailing player does not gain by pushing the marker then,
  since nobody wins, except for the Champion's consolation.

## What a bot would need

Existing hooks: `botGoals` (a scenario adds goals through `state.mode()`
as `mode.goals`), `spotValue`, `botNeed`, `botDiscard`, `botTradeToward`,
`botRobberHex`.

1. **Metropolis goal.** In `botGoals`, add a goal of kind metropolis with cost
   brick + wheat + ore + 2 oil, after the city goal, placed on the city with
   the best `spotValue` (and coastal ones first). Skip it when
   `5 - marker < 2`.
2. **Convert goal.** When the best goal is short by 2 cards of one type and the
   bot holds oil and marker allows, convert 1 oil. When it holds 3 or 4 oil
   and no build needs it, convert anyway so income is not wasted.
3. **Sequester rule.** If the bot did not use oil this turn and holds oil it
   has no goal for, sequester 1. Raise the priority when the marker is 3 or 4
   or when the bot is the sole possible Champion.
4. **Marker rule.** Before using the oil that would reach 5, compute the flood
   loss as the bot's coastal settlements and cities and compare with rivals'.
   Allow it only when the bot's loss is not above the average rival's, or when
   it is not winning this turn. Never reach 5 with 12 VP reachable and coastal
   exposure.
5. **`spotValue` terms.** For a spring corner, add the oil share: dots x 0.8 of
   a resource dot (a card is 1 dot, oil 2 cards but capped), only for the first
   spring. Subtract a coastal penalty (about 1 VP of flood risk spread over the
   game, tuned by arena) for corners with fewer than three land hexes.
6. **Discard.** `botDiscard` counts oil as a card (OS-4.4). Rank it with its
   conversion value, so oil is the last thing thrown away.
7. **Robber.** `botRobberHex` can sit on a spring; give it the oil weight
   from rule 5. Oil can be robbed (OS-4.4): choose oil when the victim is at
   the cap's edge and the bot has room.
8. **Trading.** `botRespond` should value oil at 2 cards for a player who can
   convert and 0 at the cap. Do not sell it to the bank (OS-4.3).
9. **Game clock.** Read lost tokens: with 4 lost, stop pushing the marker unless
   the bot would win that turn without exposure.
10. **Tests.** Oil conserved (OS-12); no bot moves the marker past 5; no win
   check before the disaster.
