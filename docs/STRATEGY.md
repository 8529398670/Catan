# Strategy theory and the bots

This file collects what is known about strong play in the base game and
records how the computer players (`server/engine/bot.go`) use it. It is a
working document: when a bot rule changes, or a self-play test shows a rule
helps or hurts, update the section here.

Sources are listed at the end. Claims marked **[derived]** are our own
reasoning from the rules or the numbers, not something a source tested.

## 1. Probability basics

- A number token with *n* dots comes up *n* times in 36 rolls of two dice:
  2 and 12 have 1 dot, 3/11 have 2, 4/10 have 3, 5/9 have 4, 6/8 have 5.
- A corner's expected income per roll is the sum of its dots / 36. A city
  doubles it. The best corners on a typical board are 12-13 dots (5-4-4,
  5-4-3) [divisbyzero, Colonist].
- Repeated numbers add income but not coverage: the chance that a given roll
  pays you at all depends on how many *different* numbers you sit on.
- A 7 comes up 1 roll in 6. Over a 4-player round of turns there is about a
  52% chance at least one 7 is rolled **[derived]**, so a hand over the
  discard limit at the end of your turn is usually a hand you lose half of.

## 2. Opening placement

What strong players and the published bots agree on:

1. **Production first.** Dots are the main term in every placement scorer.
2. **Variety.** Aim to touch all five resources across both settlements.
   Catanatron's value function adds a flat bonus per distinct resource.
   Colonist's advice: you cannot count on trading for a missing resource.
3. **Scarcity.** The board has 3 brick and 3 ore hexes against 4 of each other
   terrain. A resource that sits only on low numbers on this particular
   board is worth more per dot.
4. **Second placement complements the first.** Fill the resources and numbers
   the first settlement missed. JSettlers scores the *pair*: the expected
   number of rolls to afford a settlement, a city, a card and a road.
5. **Harbors.** Take a harbor as part of the second pick when it costs little
   production, best a 2:1 on a resource you will make plenty of. A harbor is
   a poor first pick.
6. **Starting road** points at the best open corner two steps away that a
   rival is not about to take.
7. **Seat order.** Later seats get the better second pick (snake order).

### What our bot does

`spotValue` scores a corner in tenths of a weighted dot:

| Term | Value |
|---|---|
| each resource's dots | dots × `botResourceWeight[r]` × board scarcity of r |
| new resource for this seat | +3 dots (`botDiversityBonus`) |
| 3:1 harbor | +1.5 dots (`botHarborGeneric`) |
| 2:1 harbor | +0.6 dots per dot of that resource the seat makes or would make (`botHarborSpecific`) |

- `botResourceWeight` is wood 10, brick 10, wool 7, grain 10, ore 9 (tenths):
  wool is in only one build besides the card, so it counts for less.
- Scarcity is read from the actual board: average share of dots ÷ this
  resource's share, clamped to 0.6–1.8.
- The second settlement is scored with the first one's production already
  counted, so the diversity bonus naturally pushes it toward what is missing.
- The setup road heads for the best free corner within 4 roads, discounted by
  distance (`roadTarget`).

**Not yet done:** scoring the two settlements as a pair, and guessing which
corners rivals will take before our second pick.

## 3. Mid-game building

- Cities and settlements are the only VP that cannot be taken away; both are
  worth more than they cost in production terms. A city is the cheapest
  production increase in the game (5 cards, doubles one corner).
- Two broad plans: **expansion** (wood/brick, roads, settlements, often
  Longest Road) and **ore/grain** (cities and development cards, often
  Largest Army). Neither dominates; bot research (Roelofs) found agents
  drifting into both depending on the board. Five settlements cap a pure
  expansion plan at about 7 points, so every winner builds cities.
- Development cards: 14 knights, 5 VP, 2 each of road building, year of
  plenty and monopoly in the 25-card deck. A card is a VP 20% of the time and
  a knight 56%. Buy them with a wool/ore/grain surplus and no better build.
- Longest Road matters most once there is nowhere left to settle
  (Catanatron weights road length 100× higher when it has no buildable spots).

### What our bot does (`botGoals`, `botMain`)

Each step of its turn the bot makes a goal list, best first:

1. **City** on its best-producing settlement.
2. **Settlement** on the best open, connected spot. While it has fewer than
   4 buildings, a settlement comes *before* a city (new numbers and
   resources beat doubling one corner early).
3. **Road** toward the best spot within 4 roads, only when no spot is open.
4. **Development card**, when the deck has any.

Then, in order:

- Play a development card if one is worth it (see section 5).
- Build the first goal it can afford.
- Otherwise make **one bank trade** that moves toward a goal, but only when
  its spare cards (beyond that goal's cost) can cover everything still
  missing this turn, giving from the resource it has the most spare of at its
  best harbor rate. At most 4 bank trades a turn.
- If still holding more than the discard limit, spend on a road (toward a
  spot if possible) rather than risk the 7.
- End the turn.

## 4. The bandit and 7s

- Put the bandit where it costs rivals most: expected damage is dots ×
  (settlements + 2 × cities) / 36. Aim at the leader. Never block yourself.
- Rob the leader; among equals, the one with most cards.
- Keep your hand at or under the discard limit when your turn ends.
- When discarding, throw away what your next builds need least.

### What our bot does

- `botRobberHex`: for each allowed hex, adds dots × (1 or 2 for a city) ×
  (4 + rival's public points²) for every rival building, subtracts 100× for
  its own buildings, and a little extra if the rival has cards to steal.
  Squaring points makes the leader the clear target.
- `botVictim`: highest public points, then most cards.
- `botDiscard`: one card at a time from the resource with the lowest need
  score (`botNeed`: what its goal list still lacks, weighted toward the first
  goal), ties to the resource it holds most of.

## 5. Development cards in play

- **Knight**: play it before rolling when the bandit sits on one of your own
  producing hexes; otherwise play it in the main phase. A knight in hand does
  nothing, and each one counts toward Largest Army (3+, more than the holder).
- **Year of plenty**: take the two cards missing from the first goal.
- **Road building**: play when there is a spot worth reaching.
- **Monopoly**: best when rivals hold many cards. Our bot only uses what a
  person at the table can see: it plays monopoly when rivals hold on average
  3+ cards each, naming the resource its first goal lacks most.
- **Victory point** cards stay hidden and count automatically on your turn.

## 6. Trading

- Bank 4:1, 3:1 at a generic harbor, 2:1 at a matching one.
- Trade with players fighting each other, not with the leader or with a
  direct rival for a spot or award. Trade for what you can use this turn.
- JSettlers refuses players close to winning; Catanatron's first bots that
  did not trade lost noticeably.

### What our bot does

- **Answering an offer** (`botRespond`): accept when the cards it gets are
  worth more to its goals than the cards it gives (by `botNeed`), it is not
  asked for more than one card beyond what it receives, and the offering
  player is not within 2 points of winning. Otherwise decline.
- **Making offers**: not yet. Bots trade only with the bank, so a game never
  waits on a person to answer a bot.

## 7. Endgame

- Count rivals' public points and remember hidden VP cards: a player with
  several unplayed development cards is closer than the board shows.
- At 8-9 points you attract the bandit and trade refusals; plan the last two
  points so they land on the same turn where possible.

**Not yet done in the bot:** estimating rivals' hidden VP cards, and holding
back a build to win in one turn.

## 8. What the bot research found

| Bot | Result |
|---|---|
| Catanatron "weighted random" (prefers city, settlement, card) vs random | 61% in 1v1 over 10,000 games |
| Catanatron value function vs random and weighted random, 3 players | 991 of 1,000 games |
| Catanatron alpha-beta depth 2 vs value function | 53 to 47 |
| Human leaders over a long run, 4 players | about 35-41% wins against a 25% baseline |

Catanatron's value function is a weighted sum of: public points (dominant),
own production, minus rival production, tiles touched, production reachable
within 1 road, buildable spots, longest road (heavier when nowhere is
buildable), hand closeness to a city/settlement, cards in hand, a penalty
over 7 cards, development cards held, and knights played. Our goal list
covers most of these as rules rather than a score; moving to a scored
search is the natural next step (section 10).

## 9. Testing the bots

`go test ./server/engine -run TestBotsFinishGames -v` plays 40 bot-only
games each at 2, 3, 4, 5 and 6 seats, with standard and house rules, and
prints the average game length and wins by seat. It fails if any bot move is
refused or a game does not finish.

First results (2026-12-04, 40 games each):

| Seats | Board | Average turns | Wins by seat |
|---|---|---|---|
| 2 | standard | 75 | 27 / 13 |
| 3 | standard | 77 | 11 / 15 / 14 |
| 4 | standard | 84 | 10 / 12 / 6 / 12 |
| 4 | huge, 12 points | 76 | 8 / 10 / 11 / 11 |
| 5 | large | 75 | 4 / 10 / 10 / 7 / 9 |
| 6 | huge, paired | 69 | 8 / 5 / 6 / 5 / 7 / 9 |

"Turns" counts every player's turn, so 84 turns at 4 seats is about 21
rounds each. 40 games is too few to read anything into the seat spread.

In a real game the host adds bots from the table's lobby ("Add bot"); the
server plays their moves 0.8 s apart (`routes/bots.go`, `BotPause`) so
people can follow along.

## 10. Next steps

1. **A/B harness**: give `BotNext` a profile of weights so two bot versions
   can play each other for a few thousand games and report win rates.
2. **Pair scoring for setup**, as JSettlers does.
3. **Scored move choice**: replace the fixed goal order with a value function
   like Catanatron's, then a shallow search over it.
4. **Bots offering trades** to people, with a time limit so a game never
   stalls.
5. **Hidden VP estimate** and one-turn win planning.

## Sources

- Catanatron value function: https://raw.githubusercontent.com/bcollazo/catanatron/master/catanatron/catanatron/players/value.py
- Catanatron write-up and results: https://github.com/bcollazo/catanatron/blob/master/docs/BLOG_POST.md and https://github.com/bcollazo/catanatron/blob/master/docs/RESULTS_LOG.md
- JSettlers opening, robber and trading code: https://github.com/jdmonin/JSettlers2 (`OpeningBuildStrategy.java`, `RobberStrategy.java`, `SOCRobotNegotiator.java`, `SOCRobotDM.java`)
- Roelofs, MCTS in Settlers (seat and strategy findings): https://project.dke.maastrichtuniversity.nl/games/files/bsc/Roelofs_Bsc-paper.pdf
- Dice probabilities and robber damage: https://divisbyzero.com/2010/01/06/playing-the-probabilities-in-settlers-of-catan/
- Colonist strategy guides: https://blog.colonist.io/catan-strategies-beginner-intermediate-advanced and https://blog.colonist.io/guide-to-catan-starting-strategies
- Development card value analysis: https://rstudio-pubs-static.s3.amazonaws.com/111576_4a1fda1f78a44857bc07eb6951db4b1d.html
- Human win rates: https://catanvanguard.substack.com/p/breaking-the-binary-mindset
