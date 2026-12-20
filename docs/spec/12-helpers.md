# The Helpers

Rules spec for The Helpers (2nd edition, 2022) and Helpers of Catan (1st
edition, 2013 in English), written in our own words for the engine. Sources:
the two English rulebooks, both checked against the page images
(`local/rulebooks/07-scenario-packs/Helpers-2nd-Edition.pdf`, 12 pages, and
`archive/Helpers-of-Catan-1st-Edition.pdf` beside it, 2 pages). Rulings from
the publisher's FAQ (`local/rulebooks/08-faq/md/Helpers-FAQ.md`) are marked
"(FAQ)". The FAQ is about the 1st edition; its rulings are applied to the
matching 2nd edition helper.

Rule ids (`HE-3.1`) can be cited from code comments and tests. Base-game
rules are cited as `B-x.y` (see `docs/spec/01-base.md`) and are not restated.
Everything not mentioned here follows the base game. The text describes the
2nd edition; HE-6 lists what the 1st does differently. Where the books are
silent, the choice made here is marked "Interpretation" or listed in HE-8.

The small 2024 release "Leader of the Flock" is not covered. No rulebook for it
has been found.

## HE-1 Overview

Players: 3-6. Win target: 10 VP, unchanged. Helpers are worth no VP.

Every player always has exactly one helper, which gives a special advantage.
After using it, they keep it for one more use or swap it for another.

| Term | Meaning |
|---|---|
| Helper | A two-sided tile. Both sides have the same advantage. |
| Sun side, moon side | Sun: not used yet. Moon: used once and kept. |
| Display | The helpers nobody holds, sun side up, open to all. |
| Public VP | VP without hidden Victory Point cards. |

## HE-2 Setup

1. Set up the board as usual.
2. With N players, put helpers 1 to N on a stack, the highest number on top.
3. Pick N of the other helpers at random for the display.
4. The rest are out of the game.
5. In placement round 2 (B-3.2), each player takes the top helper of the stack
   right after placing their second settlement and road.

Round 2 runs in reverse turn order, so the last player gets helper N and the
first player gets helper 1.

| Players | Stack | Display | Out of the game |
|---|---|---|---|
| 3 | 1-3 | 3 | 6 |
| 4 | 1-4 | 4 | 4 |
| 5 | 1-5 | 5 | 2 |
| 6 | 1-6 | 6 | 0 |

The display keeps this size all game, because every swap is one for one.

Variant: use all 12 helpers. The display then holds 12 - N.

Interpretation: on a fixed board, where the pieces are already placed, the
helpers are dealt the same way, last player first.

## HE-3 Using a helper

### HE-3.1 When

| Helper | When it can be used |
|---|---|
| Hilda (3), Thorolf (5) | Right after any player's production roll (HE-4) |
| Digur (10) | Once in one's own turn, before the roll or after it is resolved |
| Ryan (7) | Once in one's own turn, after the roll is resolved |
| All others | Once in one's own turn |

Interpretation: "all others" means the action phase, since nothing but a
development card and Digur may come before the roll (B-4).

- A helper is used at most once per turn.
- A helper **cannot be used in the turn it was received**. It can be used from
  the next player's turn on, if its timing allows that (FAQ).
- Using a helper is optional, except for Thorolf.
- It does not use up the development card allowance (B-7).

Interpretation: a starting helper can be used from the first turn of the game.

Interpretation: a helper whose advantage would have no effect cannot be used,
such as Högni with no road to move. Asla is an exception (HE-4).

### HE-3.2 After use

At once, before the turn goes on:

| Side up | Choice |
|---|---|
| Sun | Flip it to the moon side and keep it, or swap it |
| Moon | Swap it |

To swap, the player returns the helper to the display and takes a different
one, sun side up. The one just returned cannot be taken back.

A player who flipped a helper is bound to it until the second use (FAQ).
There is no other way to change helpers. They cannot be traded or stolen.

## HE-4 The twelve helpers

Names are the printed ones, used here to tell them apart.

| No. | Name | Advantage in short |
|---|---|---|
| 1 | Asla | Forced trade with 1 or 2 opponents |
| 2 | Yngvi | Road with one resource replaced |
| 3 | Hilda | A resource when a roll gives you nothing |
| 4 | Högni | Move an end road |
| 5 | Thorolf | Protection or a resource on a 7 |
| 6 | Diara | Development card: one resource replaced, best of three |
| 7 | Ryan | Take a card from someone ahead |
| 8 | Gregor | Spend a Knight for a cheaper building |
| 9 | Stina | 2:1 trades with one resource |
| 10 | Digur | Robber to the desert, for a resource |
| 11 | Kaja | The resource of the robber's hex |
| 12 | Carla | Replace a development card |

For all of them:

- Anything taken from the supply must be there (as in B-6). Interpretation: if
  the one type a helper gives is out, it cannot be used.
- Cards gained from a helper can be spent in the same turn.
- Building with a helper still needs a piece in stock (B-5).

### HE-4.1 Asla

1. Name one resource type.
2. Ask one opponent. If they have it, they must hand over 1 card, and get 1
   card of the user's choice back. It may be the same type.
3. Optionally ask a second opponent for the same type, in the same way.

An opponent without that type gives and gets nothing. If nobody had it, the
helper still counts as used (reading of an FAQ answer, see HE-8).

Interpretation: the card to give back is chosen after the card is received, so
the user always has one. The second opponent is chosen after the first answer
is known.

### HE-4.2 Yngvi

Build one road (B-5.1) for 2 cards: 1 wood or 1 brick, plus any 1 card in
place of the other. Two wood or two brick are fine.

### HE-4.3 Hilda

After any player's roll that is not a 7, a user who received no resources from
it takes 1 resource of choice from the supply.

- It does not matter why they got nothing. A number of theirs that is blocked
  by the robber counts (FAQ).
- It comes before anyone uses another helper.
- The flip or swap is settled before the roller goes on, so it can happen in
  an opponent's turn.

Interpretation: a yield lost to the shortage rule (B-4.1) counts as receiving
nothing.

### HE-4.4 Högni

Take one of the user's end roads off the board and place it elsewhere for free,
under the normal rules for a new road (B-5.1).

- An end road has one end that touches no other road or building of its owner.
  Opponents' pieces are ignored for this.
- The move may leave a settlement without any road (FAQ).
- Check Longest Route afterwards. The user can lose it (B-5.2).

Interpretation: the road comes off first, so the new place must connect to
what is left. It must be a different edge.

### HE-4.5 Thorolf

When anybody rolls a 7, the holder **must** use him, at step 1 of B-4.2:

- with 8 or more cards, they discard nothing;
- with 7 or fewer, they take 1 resource of choice from the supply.

Then he is flipped or swapped, and only then does the robber move.

Interpretation: the hand is counted once, at the roll. A card taken this way
never causes a discard. If the game uses another discard limit, that limit
replaces 7.

A Thorolf received in the same turn does nothing on that 7 (HE-3.1). This can
only happen when Digur was used before the roll and swapped for him.

### HE-4.6 Diara

Buy one development card (B-5.5). One of its three resources may be replaced
by any 1 other card. Then look at the top 3 cards of the deck, keep 1 and
shuffle the other 2 back in.

- The kept card follows the usual rule for new cards (B-7). Victory Point
  cards count at once and can win the game (FAQ).
- Interpretation: with fewer than 3 cards left, look at what there is.

### HE-4.7 Ryan

After the roll is resolved, choose an opponent with **more public VP** than
the user. Look at their resource cards and take 1 of choice.

Interpretation: the roll may be a 7; it is resolved once the robber has moved
and stolen. Only an opponent with at least one card can be chosen.

### HE-4.8 Gregor

Remove one of the user's **played** Knights from the game (FAQ) and build one of
these at once:

| Build | Price |
|---|---|
| Settlement | 1 wood + 1 brick |
| City | 2 ore + 1 wheat |

Placement follows B-5.3 and B-5.4. The Knight no longer counts for Largest
Army, so the user may lose it (FAQ).

Interpretation: after losing a Knight, the holder of Largest Army keeps it
with 3 or more Knights if nobody has more. Otherwise it goes to the one player
with the most, if that is 3 or more, and to nobody on a tie. This follows the
rule for a broken Longest Route (B-5.2).

### HE-4.9 Stina

Name one resource type. Trade it with the supply at 2:1 as many times as
wanted, all in one go. Each pair may buy a different resource. The rate is not
kept for the rest of the turn.

### HE-4.10 Digur

Send the robber to the desert, then take 1 resource of the type the hex it left
produces.

- Not possible while the robber is in the desert.
- Not possible between the roll and its resolution.
- Nobody is robbed, whoever lives beside the desert.
- The user needs no building beside the hex it left (FAQ).

Used before the roll, it frees the hex for that roll.

Interpretation: with two deserts (5-6 players) the user picks either one.

### HE-4.11 Kaja

Take 1 resource from the supply, of the type produced by the robber's hex. If
the robber is in the desert, take any type.

Interpretation: no building beside that hex is needed, as with Digur.

### HE-4.12 Carla

Put one unplayed development card under the deck and draw the top card. The new
card cannot be played this turn, except that a Victory Point card may be
revealed to win (B-7.6).

Interpretation: the card given up may have been bought this turn. With an empty
deck the helper cannot be used, as the same card would come back.

## HE-5 Five and six players

| Turn style | Rule |
|---|---|
| Paired turns (B-9.1) | Player 2 may use a helper in their action phase |
| Special building phase (B-9.2) | No helpers during that phase |

Interpretation: for helpers, a paired turn is one turn. If player 2 uses Hilda
after player 1's roll, they cannot use her again in their own action phase that
follows, nor the helper they swapped her for.

Interpretation: player 2 may use Asla, although they cannot trade with
players. The rulebook allows player 2 a helper without exceptions.

## HE-6 The 1st edition

Ten helpers, called by other names. Each one exists in the 2nd edition.

| 1st edition | Mark | 2nd edition |
|---|---|---|
| Nassir | A1 | Asla (1) |
| William | A2 | Yngvi (2) |
| Marianne | A3 | Hilda (3) |
| Louis | A4 | Högni (4) |
| Sean | A5 | Thorolf (5) |
| Candamir | A6 | Diara (6) |
| Hilde | A | Ryan (7) |
| Vincent | A | Gregor (8) |
| Jean | A | Stina (9) |
| Lin | A | Digur (10) |
| none | | Kaja (11), Carla (12) |

Differences:

| Topic | 1st edition | 2nd edition |
|---|---|---|
| Sides | A (blue) and B (red) | Sun and moon |
| Stack | All six numbered ones, A1 on top | 1 to N, highest on top |
| Who gets number 1 | The last player | The first player |
| Display | The other four, plus what is left of the stack: 10 - N | N at random |
| Sean / Thorolf | Optional | Compulsory |
| Jean / Stina | 2:1 for the named type for the rest of the turn | All at once |

The ban on taking back the helper just returned (HE-3.2) is spelled out only in
the 1st edition. The 2nd says to select a new one.

Interpretation: with Jean, the flip or swap happens when she is used. The 2:1
rate lasts until the end of the turn anyway.

## HE-7 With other expansions

Both editions are made for the base game and Seafarers. The only rule given:
Högni may move a road that ends at one of its owner's ships, as the two are
not connected unless the owner has a settlement between them (1st edition;
same as S-6.2, which says building).

The rest is interpretation:

| Expansion | Reading |
|---|---|
| Seafarers, Högni and Yngvi | Roads only, not ships. |
| Seafarers, Hilda | A card from a gold field (S-4.1) is a received resource. |
| Seafarers, Digur and Kaja | They look at the robber, never the pirate. If the robber stands on a gold field, the user picks the type. |
| Maps with no desert or no robber | Leave out Digur, and with no robber Kaja too. Otherwise a player could be stuck with them. |
| Friendly Robber (T-4.1) | Digur's move to the desert is always allowed. |
| Cities & Knights | Not to be combined. It has no development cards for Diara, Gregor and Carla. |

## HE-8 Open points

- **Asla when nobody has the resource.** The FAQ asks whether the user may
  then "keep the card" and answers no. The spec takes this to mean that the
  use counts. It could also mean that she must be swapped, not flipped.
- **Which VP Ryan compares.** The 1st edition means the points showing on the
  board, the 2nd only says victory points. The spec uses public VP for both.
- **Hilda: may or must.** Only Thorolf is marked as compulsory, so the spec
  makes Hilda optional.
- **Two players.** Not covered by either edition.

## HE-9 Data summary

What a game state needs beyond the base game, all of it public:

| State | Values |
|---|---|
| Helper per player | number, side, received this turn or not, used this turn or not |
| Display | set of helper numbers |
| Edition and variant | 1st; 2nd; 2nd with all 12 |
| Pending choice | flip or swap, and by whom |
| Jean's rate | resource type, until the end of the turn |

Two helpers can make the game wait for a player whose turn it is not: Hilda
and Thorolf, for the resource and for the flip or swap.

Useful tests: every player has exactly one helper at all times; the display
never changes size; a use of the moon side is always followed by a swap; a
helper received this turn is never used; Thorolf's holder never discards on a
7, except when he arrived that same turn; moving an end road leaves the number
of roads on the board unchanged.

## HE-10 Engine status

Not built. Nothing in `server/engine/` implements this yet.
