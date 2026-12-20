# Plush robbers

Rules spec for the plush robbers (Die Stoffräuber, 2011), written in our own
words for the engine. Source: the German sheet
(`local/rulebooks/07-scenario-packs/Plush-Robbers-German.pdf`, 1 page) and our
translation of it, both checked against the page image. There is no official
English text and no FAQ.

Rule ids (`PR-3.1`) can be cited from code comments and tests. Base-game
rules are cited as `B-x.y` (see `docs/spec/01-base.md`) and are not restated.
Everything not mentioned here follows the base game. Where the sheet is
silent, the choice made here is marked "Interpretation" or listed in PR-6.

## PR-1 Overview

| | 3-4 players | 5-6 players |
|---|---|---|
| Plush robbers in play | 2 | 3 |
| Win target (VP) | 10, unchanged | 10, unchanged |

Whoever is robbed gets a plush robber as comfort. One lets its owner keep a
bigger hand on a 7. Two keep the real robber away, except from a sole leader.
They are worth no points.

| Term | Meaning |
|---|---|
| Plush robber | A tile held by a player or waiting in the pool. All are alike. |
| Pool | The plush robbers nobody holds yet. |
| Robber | The base game's robber (B-4.2), which stays in the game. |
| Victim, thief | The player who lost a card to a robbery, and the one who took it. |

## PR-2 Setup

As the base game. The plush robbers start in the pool beside the board.

## PR-3 Getting a plush robber

### PR-3.1 When

Each time a card is stolen after a 7 (B-4.2 step 3) or a Knight (B-7.1), the
victim gets one plush robber. If no card was stolen, nobody gets one.
Discards, trades and Monopoly do not count.

### PR-3.2 From where

Take the first source that has one:

1. the pool;
2. the thief;
3. any other player, chosen by the victim.

If the victim already holds every plush robber, nothing happens. Once the pool
is empty it stays empty: from then on they only change hands.

## PR-4 What they do

### PR-4.1 One or more: a bigger hand

When a 7 is rolled, a player with at least one plush robber discards only with
11 or more cards, instead of 8 or more. Further plush robbers do not raise
this again.

Interpretation: a player who does have to discard returns half of the whole
hand, rounded down, as in B-4.2 step 1. With 11 cards that is 5.

Discards come before the theft, so a plush robber gained from a 7 does not
help with the discard of that same 7.

### PR-4.2 Two or more: protection

The robber may not be moved to a hex with a building of a player who

- holds 2 or more plush robbers, and
- is not the sole leader in VP. Sharing the lead is fine.

Details:

- At most one player can be protected at a time, since there are only 2 or 3
  plush robbers.
- Protection is checked when the robber moves. A robber already beside the
  player's buildings stays there and goes on blocking.
- It ends at once when the player falls below 2 plush robbers or takes the
  sole lead, and returns the same way.

Interpretation: VP here means public VP, without hidden Victory Point cards,
as for the Friendly Robber (T-4.1). Otherwise a refused move would reveal a
hidden card.

Interpretation: the ban holds for every mover, the protected player included.

Interpretation: if no legal hex is left, protection is ignored for that move.

## PR-5 With other expansions

The sheet says nothing about other expansions, so all of this is
interpretation.

| Expansion | Reading |
|---|---|
| Seafarers | A card stolen with the pirate (S-5.2) also earns a plush robber, as it follows from a 7 or a Knight. Protection covers the robber only, not the pirate. |
| Cities & Knights | City walls add to the bigger hand: 10 + 2 per wall (C-5.2.2). A theft by a knight chasing the robber (C-8.3) counts, and so does a stolen commodity. Taxation (C-11.3) earns no plush robber, but has to respect protection. |
| Friendly Robber (T-4.1) | Works alongside. A hex is closed if either rule closes it. |
| We Stay Home (`08-we-stay-home.md`) | Not to be combined: there are no thefts. |

## PR-6 Open points

- **Which points decide the lead.** The sheet only speaks of victory points.
  The spec uses public ones (PR-4.2).
- **Size of a discard above 10.** The sheet gives the limit but not what
  happens beyond it. The spec discards half of the hand, not just the excess.
- **Two players.** Not covered by the sheet.

## PR-7 Data summary

What a game state needs beyond the base game: plush robbers held by each
player, and the number in the pool. Both are public. A choice by the victim
(PR-3.2 step 3) can come up during another player's turn, and the turn waits
for it. It needs no prompt when only one other player holds any.

Useful tests: pool + held is always 2 (3 with 5-6 players); the pool never
grows; a theft changes at most one plush robber's place; with 10 cards a
holder discards nothing and with 11 they discard 5.

## PR-8 Engine status

Not built. Nothing in `server/engine/` implements this yet.
