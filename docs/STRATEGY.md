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
| each resource's dots | dots × `ResourceWeight[r]` × board scarcity of r |
| new resource for this seat | +3 dots (`DiversityBonus`) |
| 3:1 harbor | +1.5 dots (`HarborGeneric`) |
| 2:1 harbor | +0.6 dots per dot of that resource the seat makes or would make (`HarborSpecific`) |

All of these are fields of `DefaultBot` in `server/engine/bot_profiles.go`.

- `ResourceWeight` is wood 10, brick 10, wool 7, grain 10, ore 9 (tenths):
  wool is in only one build besides the card, so it counts for less.
- Scarcity is read from the actual board: average share of dots ÷ this
  resource's share, clamped to 1.0–1.3. Rare resources count up to 30% more;
  common ones are never counted down. (The first version clamped to 0.6–1.8
  and lost to this one; see section 10.)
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

## 10. The arena: which ideas actually win

`scripts/arena.sh` plays bot profiles against each other. Every tunable
number and switch of a bot is a field of `BotProfile`
(`server/engine/bot_profiles.go`); `default` is what the game's bots play,
and each other profile changes one idea from this document.

How a comparison is counted (`server/engine/arena.go`):

- A in one seat, B in all the others, then B alone against A, on the **same
  boards** (game *i* uses seed *i* both ways round).
- The lone seat moves round the table game by game, so neither side gets the
  first move more often.
- With N seats, a profile no better than the rest wins 1/N of its games
  alone (25% at 4 seats). Each rate comes with a 95% Wilson interval.
- "Clearly better" needs both directions to agree outside their intervals;
  "likely better" needs one. 1,000 games each way take a few seconds.

```bash
scripts/arena.sh -list                    # the profiles
scripts/arena.sh -b cities_first          # default vs one profile
scripts/arena.sh -all -games 2000         # every profile vs default
scripts/arena.sh -all -seats 3 -seed 100000
```

To test a new idea: add a field to `BotProfile` if the idea needs one, use
it in `bot.go`, add a `variant(...)` in `bot_profiles.go`, run the arena,
and record the result below.

### Results, 2026-12-04

2,000 games each way per row, base rules, every profile against `default`.
"Edge" is the profile's win rate alone minus default's win rate alone, in
percentage points. A naive bot gives the scale: default wins 81% alone
against three of them, and they win 2% alone against default.

| Profile | What it changes | Edge, 4 seats | Edge, 3 seats | Verdict |
|---|---|---|---|---|
| simple | raw dots, no bank trades, holds knights, ignores the leader | -78.8 | -78.3 | default far better |
| no_bank | never trades with the bank | -51.8 | -52.3 | default far better |
| harbor_lover | harbors worth 3× | -28.6 | -35.9 | default far better |
| no_diversity | no bonus for a missing resource | -17.9 | -24.7 | default far better |
| blind_robber | bandit ignores who leads | -4.6 | -4.3 | default better |
| big_diversity | missing-resource bonus 3× | -2.2 | -3.3 | default slightly better |
| no_spend | does not spend down before a 7 | -1.6 | -2.6 | default slightly better |
| hold_knights | keeps knights for its own hex or the army | -1.7 | +0.8 | no difference |
| long_roads / short_roads | looks 6 or 2 roads ahead | -2.5 / +0.1 | -0.6 / -1.2 | no difference |
| cities_first / settle_first | city before settlement, or the reverse | +1.2 / -0.2 | -1.1 / -0.2 | no difference |
| ore_grain | ore and grain dots worth more | +1.7 | -1.2 | no difference |
| no_harbors | harbors worth nothing | +0.8 | +0.7 | no difference |
| flat_weights | every resource's dots equal | +3.1 | +1.2 | not confirmed (see below) |
| **no_scarcity** | ignores how much of each resource the board makes | +1.5 | +3.3 | **slightly better than default** |

Rerun on fresh boards (seed 100000, 4,000 games each way):

| Profile | 4 seats | 3 seats |
|---|---|---|
| no_scarcity | +3.0, clearly better | +1.6, no clear difference |
| flat_weights | +1.0, no clear difference | +2.0, no clear difference |

What this says about the theory:

1. **Bank trading is the biggest single skill** for these bots: without it a
   bot wins about a quarter as often. The "trade only when it completes a
   build this turn" rule is worth keeping.
2. **Resource variety matters a lot.** Dropping the bonus costs ~20 points;
   tripling it costs a little. The current +3 dots is near a good value.
3. **Harbors are easily overvalued.** At 3× they wreck the opening; at 0
   nothing is lost. The sources that call harbors essential are probably
   describing late-game trading with a human's judgement, which our harbor
   term does not capture.
4. **Aim the bandit at the leader**: worth ~4-5 points.
5. **Scarcity: favour rare resources a little, never punish common ones.**
   The first weighting (0.6–1.8×) lost to no weighting at all. Tuned to
   1.0–1.3×, it beats both (next subsection).
6. **Build order and road look-ahead barely matter** within the ranges tried,
   and neither does the expansion vs ore/grain weighting. The opening
   (production + variety) and the bank decide most games between bots.

These are results among bots, which do not trade with each other; a table of
people trading freely may value harbors and scarcity differently.

### Scarcity tuning, 2026-12-04

The weight is average share ÷ this resource's share of the board's dots,
moved `ScarcityStrength` percent of the way from 1, then clamped to
`ScarcityLow`..`ScarcityHigh`. Six versions against the first default, 4,000
games each way, at 3 and 4 seats, on two fresh sets of boards (4 runs each):

| Profile | Weighting | Mean edge vs first default | Runs ahead |
|---|---|---|---|
| **up_only (now default)** | clamp 1.0–1.3 | **+3.5** | 4 of 4 |
| scarcity_quarter | first clamp, 25% strength | +2.7 | 4 of 4 |
| scarcity_half | first clamp, 50% strength | +2.7 | 4 of 4 |
| scarcity_soft | clamp 0.9–1.1 | +2.2 | 4 of 4 |
| no_scarcity | none | +2.2 | 4 of 4 |
| scarcity_mild | clamp 0.8–1.3 | +1.9 | 4 of 4 |

Then head to head, 8,000 games each way:

| Match | 4 seats | 3 seats |
|---|---|---|
| up_only vs no_scarcity | +2.5, up_only clearly better | +1.2, no clear difference |
| up_only vs scarcity_quarter | +1.1, no clear difference | +0.4, no clear difference |
| new default vs first default (`old_scarcity`), after the road fix below | +2.9, clearly better | +5.2, clearly better |

Up-only won every comparison it played and came out ahead of no
scarcity, so it is the default now. The lesson for people: on a board short
of brick or ore, a spot on that resource is worth a little more, but do not
pass up a good common-resource number because the board has plenty of it.

The sweep also caught a bot bug, now fixed and tested
(`TestBotRoadTargetStopsAtRivals`): looking for a road, the bot walked along
its own road through a rival's settlement and aimed beyond it, so about once
in 4,000 games it played road building with nowhere legal to build. A full
sweep after the fix had no refused moves.

After the change, every profile against the new default (2,000 games each
way, 4 seats, seed 900000): the big results stand (no_bank -52, harbor_lover
-25, no_diversity -18, blind_robber -4.5); every scarcity variant is now
within ±1.6, none clearly better; `flat_weights` is again ahead (+3.0,
"likely"), as it was in the first sweep but not on fresh boards, so it is
the next thing to settle.

## 11. Cities & Knights

How the bots play the expansion (`server/engine/bot_cities.go`):

- **Defense**: each bot aims for its share of the barbarians' strength plus
  one when it has a city to lose. That keeps it from being the weakest in a
  lost attack and in the running for the point in a won one. Knights cost
  grain to keep awake, so it wakes them from four ship faces before landing.
- **Improvements**: the one it can pay for that gets furthest, or else the
  one it is fewest cards short of.
- **Knight corners**: one it could never settle before one it could.
- **Progress cards**: played when they do some good now, not held.

### Results, 2026-12-17

`scripts/arena.sh -cities`, 13 points, 4 seats, 300 games each way per
profile, about 90 turns a game. At 300 games only large edges show.

| Profile | Edge | Verdict |
|---|---|---|
| simple | -55.7 | default clearly better |
| no_bank | -38.3 | default clearly better |
| harbor_lover | -30.0 | default clearly better |
| no_diversity | -13.7 | default likely better |
| no_harbors | +10.0 | no_harbors likely better |
| every other profile | -6.0 to +8.7 | no clear difference |

The base game's ideas mostly carry over: bank trades and a mix of resources
still decide games. Harbors are the exception. On 2,000 fresh games each way
(seed 500000) `no_harbors` won 26.8% alone against 22.7%, an edge of +4.1, so
the default valued harbors too highly when it placed here.

### Harbors, 2026-12-17

`CitiesHarbors` scales both harbor weights in this mode only. On 8,000 games
each way (seed 700000) against the old default (100%), a half, a third and
nothing all won clearly (+4.1, +4.6 and +4.3) and were within luck of each
other. The default is now a third (33%). Against it (seed 800000):

| Profile | Edge | Verdict |
|---|---|---|
| ck_harbors_full (100%), 4 seats, 8,000 games | -4.7 | default clearly better |
| ck_harbors_full (100%), 3 seats, 4,000 games | -4.4 | default clearly better |
| ck_harbors_half (50%), 4 seats, 8,000 games | -0.6 | no clear difference |
| ck_harbors_none (0%), 4 seats, 8,000 games | +0.4 | no clear difference |

Harbors matter less here because commodities come from cities, not trades,
and the merchant and progress cards give cheaper rates anyway. The base game
keeps its own weights.

## 12. Next steps

1. **Settle resource weights**: `flat_weights` (all resources equal) keeps
   coming out a few points ahead at 4 seats; play it 8,000+ games each way on
   several seed sets, and try wool at 8 or 9 instead of 7.
2. **Pair scoring for setup**, as JSettlers does.
3. **Scored move choice**: replace the fixed goal order with a value function
   like Catanatron's, then a shallow search over it.
4. **Hidden VP estimate** and one-turn win planning.
5. **Sea maps**: the bots sail, pick up gold and play every sea map's own
   goals to a finish (`bot_routes.go` and each map's file), but none of those
   weights has been tuned. `scripts/arena.sh` takes a sea map to test on.
6. **Cities & Knights weights**: test `ore_grain` there on more games; the
   harbor weights are settled (section 11).

## Sources

- Catanatron value function: https://raw.githubusercontent.com/bcollazo/catanatron/master/catanatron/catanatron/players/value.py
- Catanatron write-up and results: https://github.com/bcollazo/catanatron/blob/master/docs/BLOG_POST.md and https://github.com/bcollazo/catanatron/blob/master/docs/RESULTS_LOG.md
- JSettlers opening, robber and trading code: https://github.com/jdmonin/JSettlers2 (`OpeningBuildStrategy.java`, `RobberStrategy.java`, `SOCRobotNegotiator.java`, `SOCRobotDM.java`)
- Roelofs, MCTS in Settlers (seat and strategy findings): https://project.dke.maastrichtuniversity.nl/games/files/bsc/Roelofs_Bsc-paper.pdf
- Dice probabilities and robber damage: https://divisbyzero.com/2010/01/06/playing-the-probabilities-in-settlers-of-catan/
- Colonist strategy guides: https://blog.colonist.io/catan-strategies-beginner-intermediate-advanced and https://blog.colonist.io/guide-to-catan-starting-strategies
- Development card value analysis: https://rstudio-pubs-static.s3.amazonaws.com/111576_4a1fda1f78a44857bc07eb6951db4b1d.html
- Human win rates: https://catanvanguard.substack.com/p/breaking-the-binary-mindset
