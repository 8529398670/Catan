# We Stay Home

Rules spec for the #WeStayHome scenario (#wirbleibenzuhause, 2020), written in
our own words for the engine. Source: the German sheet
(`local/rulebooks/07-scenario-packs/We-Stay-Home-German.pdf`, 1 page) and our
translation of it, both checked against the page image. There is no official
English text and no FAQ.

Rule ids (`WH-4.1`) can be cited from code comments and tests. Base-game
rules are cited as `B-x.y` (see `docs/spec/01-base.md`) and are not restated.
Everything not mentioned here follows the base game. Where the sheet is
silent, the choice made here is marked "Interpretation" or listed in WH-7.

## WH-1 Overview

| | |
|---|---|
| Players | 3-4, as the base game; 5-6 are not covered (WH-5) |
| Win target (VP) | 10, unchanged |
| New pieces | 2 home hexes |
| Combines with | Seafarers, Cities & Knights (WH-6) |

Two hexes become homes, which have no number and never produce on a roll.
Moving the robber no longer steals. It pays everyone who lives beside a home
instead.

| Term | Meaning |
|---|---|
| Home hex | One of two land hexes without terrain or number token. |
| Central home | The home hex in the middle of the island, where the robber starts. |
| Outer home | The other one, which replaces a producing hex (WH-2 step 5). |
| Double hex | The hex carrying both the 2 and the 12. |

## WH-2 Setup

1. Put a home hex in the middle of the island. It takes the place of the
   desert, which is not used.
2. Deal the other 18 hexes at random.
3. Lay the 18 number tokens as on the variable board (B-3.1).
4. Move the 2 from its hex to the hex with the 12, which now has both.
5. Replace the hex that lost its 2 with the second home hex.
6. The robber starts on the central home.

The result is 2 homes and 17 producing hexes. One terrain, decided by chance,
has a hex fewer than usual.

With the token spiral of B-3.1 the 2 always lands in the outer ring, so the
outer home is on the coast and the two homes never touch. With random numbers
(B-3.3), which is how the engine deals, they could. Interpretation: deal the 2
to a coastal hex, to keep the printed setup's shape.

Harbors stay where they are, including any beside the outer home.

## WH-3 Starting pieces

As B-3.2, with one limit: at most one of a player's two starting settlements
may touch a home hex. It is a limit, not a duty; a player may stay away from
both.

- A home hex gives no starting resource.
- The limit ends with the setup. Later settlements and cities may go beside
  either home.

## WH-4 Rule changes

### WH-4.1 Moving the robber

This replaces B-4.2 steps 2 and 3, and the same steps of a Knight (B-7.1).
The discard step of a 7 is unchanged.

1. The active player moves the robber to a different land hex that is not a
   home. The robber starts on the central home and can never come back to
   either.
2. Nobody is robbed.
3. Every player, the active one included, gets 1 resource of the robber's new
   hex for each home hex they have at least one building on.

| The player has buildings on | Cards |
|---|---|
| No home | 0 |
| One home, any number of buildings | 1 |
| Both homes | 2 |

A city counts the same as a settlement here. Buildings on the robber's new hex
do not matter for the payment.

Interpretation: the first move may not go from the central home to the outer
one. The sheet bars the robber from homes once it has left the first one, and
such a move would pay nobody.

Interpretation: the shortage rule of B-4.1 applies to this payment.

### WH-4.2 Production

- The double hex produces on a 2 and on a 12, so it has 2 pips.
- Home hexes never produce on a roll.
- The robber blocks its hex as usual (B-4.2). On the double hex it blocks both
  numbers.

## WH-5 Five and six players

Not covered: the sheet assumes one desert, one 2 and one 12. Suggested
reading, if the engine offers it: the two homes take the places of the two
deserts, no token is moved and no hex is removed, and the robber starts on
either home. WH-3 and WH-4 then apply unchanged, without a double hex.

## WH-6 With other expansions

The sheet allows Seafarers and Cities & Knights but gives no details.
Everything in this section is interpretation.

### WH-6.1 Seafarers

- The robber on a gold hex pays a resource of each receiving player's choice,
  one choice per card (S-4.1).
- The robber on a desert pays nothing.
- The pirate (S-5) keeps its own rules, stealing included. It is not the
  robber, and no land hex is involved that could pay.
- Maps without a single central desert need their own placement of the homes.
  Decide that per map before building it.

### WH-6.2 Cities & Knights

- The robber stays off the island until the first attack (C-9.6). It then
  enters on the central home, which stands in for the desert. Entering pays
  nothing.
- A knight that chases the robber (C-8.3) moves it by WH-4.1: no theft, and
  the homes are paid.
- Taxation (C-11.3) does the same instead of taking cards.
- The payment is always a resource, never a commodity.
- The starting city counts as a starting settlement for WH-3.

## WH-7 Open points

- **Whose theft is dropped.** The sheet cancels the theft in its section on
  moving the robber. The spec reads that as covering every robber move and no
  pirate move (WH-6).
- **A building between two touching homes.** This cannot happen with the setup
  of WH-2. On another map, the spec lets it count for both homes, and does not
  allow a starting settlement there, since the sheet speaks of one settlement
  at one of the homes.
- **Friendly Robber (T-4.1).** Not to be combined. Its fallback sends the
  robber to the desert, which is gone, and there is no theft to soften.
- **Plush robbers (`10-plush-robbers.md`).** Not to be combined: they are only
  handed out for thefts.

## WH-8 Data summary

What a game state needs beyond the base game:

- per hex: home or not, and room for a second number;
- for the table: nothing else. The payment follows from the buildings and the
  robber's new hex.

Useful tests: 17 producing hexes and 18 tokens after the setup; nobody's hand
shrinks when the robber moves; the robber is never on a home after its first
move; no player gets more than 2 cards from one move.

## WH-9 Engine status

Not built. Nothing in `server/engine/` implements this scenario yet.
