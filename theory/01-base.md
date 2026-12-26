# Base game strategy

What is known about strong play in the base game, and how the computer players
(`server/engine/bot.go`) use it. The rules themselves are in
[../docs/spec/01-base.md](../docs/spec/01-base.md). Claims marked **[derived]** are our
own reasoning from the rules or the numbers, not something a source tested.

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
| each resource's dots | dots × `ResourceWeight[r]` × board scarcity of r |
| new resource for this seat | +3 dots (`DiversityBonus`) |
| 3:1 harbor | +1.5 dots (`HarborGeneric`) |
| 2:1 harbor | +0.6 dots per dot of that resource the seat makes or would make (`HarborSpecific`) |

All of these are fields of `DefaultBot` in `server/engine/bot_profiles.go`.

- `ResourceWeight` is 10 (tenths) for every resource. Wool at 7 and ore at 9,
  the first setting, lost to this.
- Scarcity is read from the actual board: average share of dots ÷ this
  resource's share, clamped to 1.0–1.3. Rare resources count up to 30% more;
  common ones are never counted down. (The first version clamped to 0.6–1.8
  and lost to this one; see [bot-testing.md](bot-testing.md).)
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

### What our bot does (`botPlans`, `botMain`)

Each step of its turn the bot lists every kind of build open to it
(`weighed`, `bot_plan.go`) with two numbers:

- **Worth**, in tenths of a dot. A point is 80 (`PlanPoint`). A city or
  settlement adds the value of its corner (`spotValue`), which shrinks to
  nothing as the leader nears the win (`gameLeft`).
- **Wait**: the rounds until its hand, its expected production and its trade
  rates pay for all of it (`botWait`). A road toward a spot counts every road
  on the way and the settlement at the end.

| Build | Worth |
|---|---|
| City on its best settlement | point + corner |
| Settlement on the best open spot | point + corner |
| Road toward the best spot within 4 roads | 80% of that settlement |
| Road toward Longest Road, when at most 3 short | 30% of its 2 points |
| Development card | 40 + a fifth of a point + a share of Largest Army |

The score is worth ÷ (wait + 0.8 rounds), and the highest comes first.

**Saving.** A lesser build it could pay for now is left out when doing it
first is worse than waiting for the best: it compares the scores of both
orders, with the hand each would leave. Over the discard limit, waiting counts
for 20% less.

Then, in order: play a development card if one is worth it (section 5), build
the first goal it can afford, ask the other players for a card (section 6),
and make a bank trade when its spare cards can complete a goal this turn (at
most 4 a turn). If it still holds more than the discard limit it builds a
road; then it ends the turn.

**What a hand is worth** (`botScale.of`): the best plan's score with those
cards, 30% of the next best plan's from what is left over, and a little per
card. Offers, discards, year of plenty and monopoly are all judged by it.

What the arena says about each part is in
[bot-testing.md](bot-testing.md#the-planner-2026-12-26).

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
- `botDiscard`: one card at a time, each time the one whose loss leaves the
  hand worth most (`leastLoss`).

## 5. Development cards in play

- **Knight**: play it before rolling when the bandit sits on one of your own
  producing hexes; otherwise play it in the main phase. A knight in hand does
  nothing, and each one counts toward Largest Army (3+, more than the holder).
- **Year of plenty**: take the two cards that raise the worth of the hand most
  (`bestPair`).
- **Road building**: play when there is a spot worth reaching.
- **Monopoly**: best when rivals hold many cards. Our bot only uses what a
  person at the table can see: it shares out each rival's hand size by what
  that rival's buildings make (`bestMonopoly`), names the resource that helps
  its own hand most, and plays it when it expects 2.5 cards or more.
- **Victory point** cards stay hidden and count automatically on your turn.

## 6. Trading

- Bank 4:1, 3:1 at a generic harbor, 2:1 at a matching one.
- Trade with players fighting each other, not with the leader or with a
  direct rival for a spot or award. Trade for what you can use this turn.
- JSettlers refuses players close to winning; Catanatron's first bots that
  did not trade lost noticeably.

### What our bot does

- **Answering an offer** (`botRespond`): accept when the cards it gets are
  worth more: its hand must be worth 20% more after the trade (`PlanGain`). It is not
  asked for more than one card beyond what it receives, and the offering
  player is not within 2 points of winning. Otherwise decline.
- **Making offers** (`botOffer`): when it cannot build, and before it goes to
  the bank, a bot asks the table for a card one of its goals lacks, if that
  goal is at most 2 cards short. It offers one card it needs least, then two
  of a kind where the bank asks for more than two. At most 2 offers a turn,
  and not the same one again for two rounds. It makes no offer when every
  rival is within 2 points of winning or has no cards.
- **Closing** (`botClose`): with whoever agreed and has the fewest points, a
  person before a bot, never with someone within 2 points of winning. It
  takes a counter offer that is worth more to its goals than it costs.
- **Waiting for people**: the offer stays open until each person it would
  trade with has answered, or one accepts, for at most 30 seconds
  (`OfferWait` in `server/models/offer.go`). After an offer that ran out, the
  bot makes no more that turn. A take-back starts the 30 seconds again.

Arena results (default is 2 offers a turn; games each way):

| Against | Table | Default alone | Other alone | Verdict |
|---|---|---|---|---|
| no_offers | 4 seats, 3,000 games | 46.1% | 13.4% | default clearly better |
| no_offers | 3 seats, 1,500 games | 51.0% | 21.1% | default clearly better |
| no_offers | 4 seats, Cities & Knights, 600 games | 37.5% | 18.2% | default clearly better |
| no_offers | 4 seats, islets, 600 games | 44.0% | 14.0% | default clearly better |
| one_offer | 4 seats, 3,000 games | 31.2% | 19.4% | default clearly better |
| three_offers | 4 seats, 3,000 games | 23.1% | 28.2% | three_offers clearly better |
| offer_last_card | 4 seats, 3,000 games | 25.3% | 25.1% | no clear difference |

Three offers a turn wins a little more, but each one can keep people waiting,
so the game's bots stay at two.

## 7. Endgame

- Count rivals' public points and remember hidden VP cards: a player with
  several unplayed development cards is closer than the board shows.
- At 8-9 points you attract the bandit and trade refusals; plan the last two
  points so they land on the same turn where possible.

**Not yet done in the bot:** estimating rivals' hidden VP cards, and holding
back a build to win in one turn.

## Sources

- Catanatron value function: https://raw.githubusercontent.com/bcollazo/catanatron/master/catanatron/catanatron/players/value.py
- Catanatron write-up and results: https://github.com/bcollazo/catanatron/blob/master/docs/BLOG_POST.md and https://github.com/bcollazo/catanatron/blob/master/docs/RESULTS_LOG.md
- JSettlers opening, robber and trading code: https://github.com/jdmonin/JSettlers2 (`OpeningBuildStrategy.java`, `RobberStrategy.java`, `SOCRobotNegotiator.java`, `SOCRobotDM.java`)
- Roelofs, MCTS in Settlers (seat and strategy findings): https://project.dke.maastrichtuniversity.nl/games/files/bsc/Roelofs_Bsc-paper.pdf
- Dice probabilities and robber damage: https://divisbyzero.com/2010/01/06/playing-the-probabilities-in-settlers-of-catan/
- Colonist strategy guides: https://blog.colonist.io/catan-strategies-beginner-intermediate-advanced and https://blog.colonist.io/guide-to-catan-starting-strategies
- Development card value analysis: https://rstudio-pubs-static.s3.amazonaws.com/111576_4a1fda1f78a44857bc07eb6951db4b1d.html
