# Frenemies strategy

Everything in this file is **[derived]**: our own reasoning from the rules and
the numbers below. Frenemies is specced but not built in the engine, so nothing
here has been tested and no bot plays it. The aim is to say how to play it well
and what a bot would need. The base game's ideas in [01-base.md](01-base.md)
still apply, and the rules are in
[../docs/spec/11-frenemies.md](../docs/spec/11-frenemies.md). How results are
judged is in [bot-testing.md](bot-testing.md).

The scenario pays favor tokens for three kind acts: a robber that hits nobody
(1 token), a card given away (1), and a road that joins your network to a
rival's for the first time (3 for you, 1 for them). Tokens are hidden and drawn
at random, and are cashed in one favor per turn. The target is 11 VP (FR-1).

## 1. The numbers that drive it

**What is in the bag** (4 players, FR-2.1): 58 tokens.

| Guild | Tokens | Share | Cost of a favor | Favor |
|---|---|---|---|---|
| Traders (wagon) | 8 | 13.8% | 1 | swap a card, up to twice |
| Merchants (ship) | 8 | 13.8% | 1 | any 1 card |
| Road builders (shovel) | 8 | 13.8% | 1 | a road |
| Scholars (book) | 17 | 29.3% | 2 | a development card |
| Master builders (compass) | 17 | 29.3% | 2 | 1 VP |

**Value of a token, in cards.** Our own estimates: wagon 1, ship 1, shovel 2
(a road is a wood and a brick), book 1.5 (a development card costs 3 cards),
compass 2.5 (a VP is about 5 cards, a city upgrade). The weighted average is
(8 + 8 + 16 + 25.5 + 42.5) / 58 = 1.72 cards a token. A compass pair is the one
favor worth more than its cost in plain cards, and it ends games.

**What earns tokens.**

| Act | You get | Costs you |
|---|---|---|
| First join of two networks (FR-3.3) | 3 tokens (about 5.2 cards) | a road, 2 cards, and 1 token to them |
| Harmless robber, 7 or Knight (FR-3.1) | 1 token | the theft and the block |
| Gift (FR-3.2) | 1 token | 1 card, only to an opponent with at most your public VP |

A join is worth a net gain of about 3 cards to the builder and 1.7 to the
opponent. A road that pays two opponents gives both 1 token.

**Pairs matter.** Books and compasses are redeemed in twos. In 3 draws the
chance of at least one compass is 64.7%, of at least two 20.7%; in 5 draws 45.8%
(binomial at 17/58, an approximation of drawing without replacement).
Exchanging one token a turn (FR-4.3) is the way to fish for the second: each
exchange is a 29% chance of a compass.

**The limit is one favor or exchange a turn** (FR-4.1). Tokens gained this turn
cannot be used, and nothing caps how many you hold. So the binding resource is
turns, not tokens. A 4-player game is about 21 own turns (84 turns, see
[bot-testing.md](bot-testing.md)); tokens beyond the turns left are worth
nothing.

## 2. Opening

1. **Place to meet someone.** A join needs your road to reach a rival's network
   at a corner. Settle where a road or two will touch a neighbour's settlement,
   rather than in an empty corner far away, other things equal.
2. **Starting roads point at a neighbour** when the production of the
   direction is equal ([01-base.md](01-base.md) section 2, item 6). Joins made
   in setup pay nothing and count as made (FR-3.3), so do not rush to join in
   setup: a join made in the main phase pays 3.
3. **Early 7s.** At the start about 4 to 6 of the 19 hexes have no building
   next to them (8 settlements touch at most 24 hex slots, probably about 14 different hexes). So a 7 or Knight in the first rounds almost always has a
   harmless hex available, and the desert always has. A token is worth about 1.7
   cards against a stolen card plus a block.
## 3. Mid-game: which tokens to earn

- **Joins first.** A join is the largest payout (3 tokens for a 2-card road),
  and it is also a normal road toward a settlement. Choose the route that
  reaches a rival's network on the way to your next spot. Each rival can be
  joined once per pair of networks, so with 3 rivals the first 3 joins are the
  big ones; a second network of your own can earn them again.
- **Do not join the leader for free.** The opponent gets 1 token, and a leader
  with a compass pair near wins. Prefer joining the player furthest behind,
  unless the leader's network is the only one in reach.
- **Gifts when you have a spare.** One card for 1.7 cards of tokens is a gain,
  at most once a turn. Give a card you have spare (the one `botSpare` picks)
  to the player with the lowest points, and only a type they do not need next:
  a card that completes their build costs you more than the token pays.
  Because it must go to a player at or below your VP, a leader cannot gift
  upward, and a trailing player's gifts all go to players behind them.
- **The harmless robber.** Take the token unless the leader is within 3 VP of
  winning or the best block is worth more than a token plus the card you
  would not steal. Early on the harmless hex is almost always there; late it
  is rarely there, so tokens from the robber dry up as the board fills.
- **Which to spend.** Priority: a compass pair for a VP that wins or is
  needed; then a shovel when a road is a goal this turn; then a ship when one
  card short of a build (a build that would otherwise wait is worth more than
  1 card); then a book pair when ore, wool and grain are all in short supply;
  wagon last, when 2 cards of a surplus type can be turned into a needed one.
- **Hold pairs, spend singles.** A lone compass or book is a half pair. Keep
  it until the second arrives, unless turns are running out. Use the exchange
  (FR-4.3) when you hold a single wagon, ship or shovel and have no favor to
  buy: trade it back for a chance at a compass.

## 4. Endgame

- **A compass pair is a VP at any time**, even on the winning turn, and it can
  win the game on the spot (FR-4.2). Count your compasses and your expected
  compasses with the number of turns left.
- **Do not feed the leader.** A rival one VP from winning with a compass in
  hand is dangerous: do not join them or gift them.
- **Public VP include VP markers**, so a rival's markers are visible and
  count in the gift test and in your threat estimate.

## What a bot would need

Hooks: `botGoals` and `botNeed`, `botRoute` (road target), `botSpare`,
`botOffer`, `botRobberHex`, `botKnightNow`, `botCard`, `botMostWanted`, and
`state.Points` for public VP.

1. **State.** Token counts per guild (supply, held, usable, redeemed) as in FR-8.
2. **Join test.** A function `joinPays(seat, edge)` that applies the board test
   of FR-3.3 (look at the far end, find opponents whose network the builder's
   does not already meet). Add `3 x 1.7` cards of value to the edge in
   `botRoute` and to the road goal's rank; add the opponent's 1 token as a
   cost scaled by their rank (more for the leader).
3. **Road choice.** `roadTarget` and `botSetupRoad` should favor the edge whose
   far end first joins a neighbour's network, after the production check.
4. **Robber.** In `botRobberHex`, add a candidate "harmless hex" with value
   `TokenCards` (1.7, a profile field) in place of the steal and block terms.
   Choose it unless the best `blockValue` exceeds it or the leader is within 3
   VP. On the desert, steal nothing (FR-3.1). `botKnightNow` should count
   the token when the robber hex is harmless, so a Knight is played for a token
   too.
5. **Gift.** In the offer step, if a spare card exists (`botSpare` of 1) and an
   opponent with public VP at most the bot's exists, offer it to the one with
   the fewest VP, naming a type that the board shows they make little of.
   Accept a gift if offered. Never gift if every candidate is within 2 of
   winning (`LeaderMargin`).
6. **Redeem.** Before building, in this order: compass pair when it wins or
   when the next-best build is more than 5 cards away; shovel if the first goal
   is a road; ship if `goals[0].cost.Minus(hand)` is one card; book pair if
   `botCard` would buy; wagon if a bank trade (`botTradeToward`) is needed.
   One favor or exchange a turn; never with tokens gained this turn.
7. **Exchange.** If nothing is worth redeeming and a single non-pair token is
   held, exchange it; keep any compass or book.
8. **Tests.** Supply + held + redeemed is the total of FR-2.1; a road that only
   links the builder's own networks pays nothing; a token drawn this turn
   cannot be redeemed; one favor per turn; a gift only to an opponent at or
   below the giver's public VP (FR-8).
