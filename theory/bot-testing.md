# Testing the bots

What published bot research found, how we test our own bots, and the results.

## What the bot research found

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
over 7 cards, development cards held, and knights played. Our bots score
their builds and their hand (`bot_plan.go`) but do not search ahead yet
(`TODO.md`).

## Testing the bots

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

## The arena: which ideas actually win

`scripts/arena.sh` plays bot profiles against each other. Every tunable
number and switch of a bot is a field of `BotProfile`
(`server/engine/bot_profiles.go`); `default` is what the game's bots play,
and each other profile changes one idea from these documents.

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

To try other numbers without writing a profile, change fields by name:
`scripts/arena.sh -a default:PlanCard=20,PlanGain=10 -b default`.

To test a new idea: add a field to `BotProfile` if the idea needs one, use
it in `bot.go`, add a `variant(...)` in `bot_profiles.go`, run the arena,
and record the result below, or in the expansion's own file when it is
played with that expansion.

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

### The planner, 2026-12-26

Until now the bots built in a fixed order. They now weigh every build by worth
over waiting time, and judge trades, discards and cards by what the hand is
worth ([01-base.md](01-base.md)). `classic` is the old bot. Fresh boards, seed
300000:

| Seats | Games each way | New alone | Old alone | Fair | Edge |
|---|---|---|---|---|---|
| 3 | 1,000 | 51.5% | 19.5% | 33.3% | +32.0 |
| 4 | 2,000 | 34.6% | 16.4% | 25.0% | +18.2 |
| 6 | 500 | 21.8% | 13.4% | 16.7% | +8.4 |

Every sea map and scenario is in its own file.

What each part is worth, with that part changed, against `default` unless
noted (500-600 games each way, 4 seats, edge of the changed bot; about 5
points is luck):

| Change | Edge | |
|---|---|---|
| judge cards by need, not by the hand's worth (`no_hands`), against classic | +7.6 | default had +21.2 |
| never go for Longest Road (`no_route`) | -7.1 | worse |
| hold knights (`hold_knights`) | -6.8 | worse |
| save less (`PlanHold` 85) / more (115) | -7.3 / -5.2 | worse |
| development cards worth more (70) / less (20) | -5.5 / -2.5 | worse / no clear difference |
| patience 0.5 rounds in place of 0.8 | -3.0 | no clear difference |
| a point worth 120 in place of 80 | -1.7 | no clear difference |
| second plan 60%, trade gain 40%, route 50%, road 100% | -2.0 to 0.0 | no difference |

What it says:

1. **Judging the whole hand is the biggest gain.** It makes the bot trade only
   for cards that bring a build nearer.
2. **Longest Road is worth chasing, but not dearly.** Valued at 70% of its
   points in the first version, it dragged the bots below the old ones; at 30%
   it wins.
3. **Impatience wins.** Early versions that waited 2 to 6 rounds for bigger
   builds lost.
4. **Every resource counts the same.** Wool at 7 and ore at 9 (`old_weights`)
   lost to equal weights by 4.8 at 4 seats and 2.8 at 3 (2,000 games each way,
   fresh boards), which settles the `flat_weights` question above.
5. **Scoring an opening corner by how fast it pays for each build** added
   nothing to `spotValue` (-0.4 and +0.3), and was taken out.

## Sources

- Catanatron value function: https://raw.githubusercontent.com/bcollazo/catanatron/master/catanatron/catanatron/players/value.py
- Catanatron write-up and results: https://github.com/bcollazo/catanatron/blob/master/docs/BLOG_POST.md and https://github.com/bcollazo/catanatron/blob/master/docs/RESULTS_LOG.md
- Human win rates: https://catanvanguard.substack.com/p/breaking-the-binary-mindset
