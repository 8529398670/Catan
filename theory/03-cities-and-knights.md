# Cities & Knights strategy

The base game's ideas in [01-base.md](01-base.md) still apply; this covers what
changes. The rules are in
[../docs/spec/03-cities-and-knights.md](../docs/spec/03-cities-and-knights.md), and how to
read the results tables is in [bot-testing.md](bot-testing.md).

How the bots play the expansion (`server/engine/bot_cities.go`):

- **Defense**: each bot aims for its share of the barbarians' strength plus
  one when it has a city to lose. That keeps it from being the weakest in a
  lost attack and in the running for the point in a won one. Knights cost
  grain to keep awake, so it wakes them from four ship faces before landing.
- **Improvements**: weighed with the base builds (`weighedCities`,
  `bot_plan.go`). Each is worth 50 tenths of a dot, less late in the game, half
  as much again when it brings the track's ability, and a share of the
  metropolis's 2 points that grows as it gets near.
- **Knight corners**: one it could never settle before one it could.
- **Progress cards**: played when they do some good now, not held.

## The planner, 2026-12-26

`default`, which weighs its builds and its hand, against `classic`, the fixed
order: 4 seats, 600 games each way, seed 300000. It won 35.2% alone and the old
bots 16.5%, an edge of +18.7, clearly better.

Counting the improvements and knights among the plans is what did it: with the
base builds alone the planner was level with the old bots (-2.4). Around the
chosen weights (200 games each way), improvements at half their worth lost
(-7.0); at nearly double (-2.0), a surer metropolis (+0.5), and knights at half
(-1.0) or double (+1.5) made no clear difference.

The results below are from the earlier bots.

## Results, 2026-12-17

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

## Harbors, 2026-12-17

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

## At sea, 2026-12-19

On the sea maps the bots add three things: ships in their routes, a
knight that chases the pirate off their own ships, and gold counted as a
resource hex when they pick numbers to swap or dice to set. The default still plays well
there: `scripts/arena.sh -cities -sea <map>`, the map's usual points, 4 seats,
150 games each way against `simple`.

| Map | default alone | simple alone | Turns a game | Verdict |
|---|---|---|---|---|
| islets | 58.7% | 8.7% | 98 | default clearly better |
| divide | 56.7% | 7.3% | 93 | default clearly better |
| archipelago | 56.7% | 4.7% | 89 | default clearly better |
| mist | 49.3% | 10.7% | 92 | default clearly better |
| castaways | 45.3% | 6.7% | 100 | default clearly better |
| weavers | 38.0% | 23.3% | 76 | default likely better |
| corsairs | 46.7% | 14.0% | 90 | default clearly better |
| works | 42.0% | 14.7% | 105 | default clearly better |
| open | 52.0% | 10.7% | 93 | default clearly better |

`islets` and `divide` were measured on 2026-12-18. On `corsairs` the knights arm
the line, so the bots aim for at least 7 levels of active ones once it has 3
ships. They play Taxation there where most players pay.

No weights have been tuned for the combination.

## With the Traders & Barbarians scenarios, 2026-12-19

The bots play the scenario's part as they do without Cities & Knights, and add
four things: 7 fish take the progress card they value most, 5 gold saves a city
from the fleet unless paying would cost them more than a point of wealth, wagon
votes are bid in brick and wood, and a wagon earned with Medicine is bid for
like any other. In Traders & Barbarians they also drive a barbarian off their
own road or out of their wagon's way with a ready knight, and play Taxation
where they would have moved one on a 7.

In Barbarian Attack there is no fleet to prepare for. They keep enough strength
awake to free the worst coastal hex beside their buildings, 3 at least, and put
knights first once such a hex has two barbarians. They march where that
strength frees a hex, take Intrigue's barbarian from a hex of their own, and
play Taxation where most players pay. They never go further than 3 sides, which
would put the knight to sleep, and never displace a rival.

`scripts/arena.sh -cities -scenario <scenario>`, 4 seats, 150 games each way
against `simple`.

| Scenario | Points | default alone | simple alone | Turns a game | Verdict |
|---|---|---|---|---|---|
| fishing | 13 | 44.0% | 14.0% | 76 | default clearly better |
| rivers | 13 | 46.0% | 9.3% | 72 | default clearly better |
| trains | 15 | 48.0% | 11.3% | 86 | default clearly better |
| commerce | 15 | 47.3% | 11.3% | 74 | default clearly better |
| barbarians | 13 | 36.7% | 15.3% | 73 | default clearly better |

No weights have been tuned for these either.
