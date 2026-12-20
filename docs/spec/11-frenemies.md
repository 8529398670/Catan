# Frenemies

Rules spec for Frenemies (Catan Scenarios, 2012), written in our own words for
the engine. Source: the English sheet
(`local/rulebooks/07-scenario-packs/Frenemies.pdf`, 2 pages), checked against
the page images. Rulings from the publisher's FAQ
(`local/rulebooks/08-faq/md/Frenemies-FAQ.md`) are marked "(FAQ)".

Rule ids (`FR-3.1`) can be cited from code comments and tests. Base-game
rules are cited as `B-x.y` (see `docs/spec/01-base.md`) and are not restated.
Everything not mentioned here follows the base game. Where the sheet is
silent, the choice made here is marked "Interpretation" or listed in FR-7.

## FR-1 Overview

Players: 3-4, or 5-6 with the larger board. Win target: **11 VP** for every
player count.

Being kind pays. A player who spares others with the robber, gives a card away
or joins their roads to a neighbour's draws favor tokens. Tokens buy free
roads, cards, trades and VP.

| Term | Meaning |
|---|---|
| Favor token | A token of one of five guilds (FR-2.1). |
| Token supply | The hidden, shuffled tokens nobody holds. Draws are random. |
| Guild hall | Where redeemed tokens go. They are out of the game. |
| VP marker | Worth 1 VP, held face up for the rest of the game. |
| Network | One player's roads and buildings that hang together (FR-3.3). |
| Public VP | VP without hidden Victory Point cards. VP markers count. |

## FR-2 Components and setup

Set up as the base game. Nobody starts with tokens.

### FR-2.1 Tokens

| Guild | Symbol | In one set | Tokens per favor |
|---|---|---|---|
| Traders | wagon | 8 | 1 |
| Merchants | ship | 8 | 1 |
| Road builders | shovel | 8 | 1 |
| Scholars | book | 17 | 2 |
| Master builders | compass | 17 | 2 |
| **Total** | | **58** | |

Some tokens are printed with a dot and are used only at certain player counts.
The sheet gives totals, from which 14 of the 58 have a dot:

| Players | Tokens used | Total |
|---|---|---|
| 3 | one set without the dotted ones | 44 |
| 4 | one set | 58 |
| 5 | one set plus the dotted ones of a second | 72 |
| 6 | two sets without the dotted ones | 88 |

Interpretation: the sheet does not say which tokens have dots. The spec takes
2 each of wagon, ship and shovel and 4 each of book and compass, which is the
split closest to the full set and adds up to 14. That gives:

| Players | Wagon | Ship | Shovel | Book | Compass |
|---|---|---|---|---|---|
| 3 | 6 | 6 | 6 | 13 | 13 |
| 4 | 8 | 8 | 8 | 17 | 17 |
| 5 | 10 | 10 | 10 | 21 | 21 |
| 6 | 12 | 12 | 12 | 26 | 26 |

There are 8 VP markers per set, 16 with 5-6 players. The compasses run out
first, so the number of markers is never a limit.

### FR-2.2 Holding tokens

- Tokens are kept face down. Their owner may look at them at any time (FAQ).
- They cannot be traded, given away or stolen, and do not count as cards on a 7.
- There is no limit on how many a player holds.

Interpretation: how many tokens each player has is public, like the size of a
hand (B-4.3). Which guilds they belong to is not.

## FR-3 Earning tokens

There are three ways. Each token earned is drawn at random from the supply.

Interpretation: if the supply is empty, the token is lost. Redeemed tokens are
not shuffled back in.

### FR-3.1 A harmless robber: 1 token

After a 7 (B-4.2) or a Knight (B-7.1), the mover draws 1 token if the robber
goes

- to a hex with no building beside it, the desert included; or
- to the desert with buildings beside it, and the mover steals nothing.

So on the desert, and only there, the mover may decline to steal. On any
other hex with an opponent to rob, the theft stays compulsory.

Interpretation: "no building" includes the mover's own. The robber on a hex
beside only the mover's buildings earns nothing, unless that hex is the desert.

Interpretation: on the desert, no theft earns the token whatever the reason,
also when the neighbours have no cards to take.

The robber still has to move (B-4.2 step 2), so it cannot stay on the desert to
earn another token. On the 5-6 board it may go from one desert to the other.

### FR-3.2 A gift: 1 token

In their action phase, the active player may offer one resource card, for
nothing in return, to an opponent with **at most as many public VP** as they
have. This is an exception to the ban on gifts in B-6.

1. The offer names the resource openly (FAQ).
2. The opponent accepts, declines, or asks for a different resource, which the
   giver is free to refuse.
3. After a refusal the giver may make another offer, to anyone who qualifies.
4. On acceptance the card changes hands and the giver draws 1 token.

Only one card may be given away per turn. Refused offers do not count.

A Monopoly may take the card back later (FAQ).

### FR-3.3 Joining networks: 3 tokens and 1 token

A network is a connected group of one player's roads and buildings. A player
may have several. Two networks of different players are joined when they meet
at a corner.

When a player builds a road that joins one of their networks to an opponent's
network for the first time, that opponent draws 1 token, and then the builder
draws 3.

- Only first joins pay. Further roads that make the same two networks meet
  again pay nothing.
- Another network of the same builder, not joined to that opponent's network
  so far, can still earn its own first join.
- Reaching the networks of two opponents with one road pays each of them 1
  token, in the order the builder picks. The builder still draws only 3.
- Joining two networks of one's own pays nothing.
- Joins made during setup pay nothing, and count as made.

Interpretation: free roads (B-7.3 and FR-4.2) count like paid ones. With Road
Building, each road is judged separately.

Interpretation: an opponent's building cuts a network, as it cuts a route
(B-5.1, B-5.2).

**How to test it.** Look at the board just before the road is placed. Opponents
at the end the road starts from are already joined, so only the far end
matters:

1. If the far end has a road or building of the builder, and no opponent's
   building, nothing is paid. The new road only links the builder's own
   networks, and one of them already met whoever else is there.
2. Otherwise, take each opponent with a road or building at the far end. The
   join is new if the builder's network, the one the road extends, does not
   already meet that opponent's network at any corner.

An opponent's building at the far end keeps the builder's networks apart, so an
own road on its other side does not prevent a new join.

A corner has three edges, so at most two opponents can be at the far end.

Interpretation: this looks only at the current board, not at history. When an
opponent's settlement splits a network, a part that lost its contact can be
joined again for tokens.

Interpretation: an opponent draws at most 1 token per road, even in the rare
case where two separate networks of theirs meet at that corner.

## FR-4 Using tokens

### FR-4.1 Once per turn

On their own turn a player may do **one** of these, once:

- redeem tokens for one favor (FR-4.2); or
- exchange one token (FR-4.3).

The limit comes from the FAQ, which settles a difference between the German and
English sheets.

Tokens gained during one's own turn cannot be used in that turn. Tokens
gained during someone else's turn can be used at once on the next own turn
(FAQ).

Interpretation: both belong to the action phase. Only a development card may be
played before the roll (B-4).

### FR-4.2 Favors

Return the tokens to the guild hall, face up, and take the favor at once. It
cannot be saved for later.

| Guild | Cost | Favor |
|---|---|---|
| Traders | 1 wagon | Swap 1 resource card with the supply for 1 of another type, then optionally do it once more. |
| Merchants | 1 ship | Take 1 resource of choice from the supply. |
| Road builders | 1 shovel | Build 1 road for free (B-5.1). |
| Scholars | 2 books | Take the top development card without paying. |
| Master builders | 2 compasses | Take 1 VP marker. |

- Traders and merchants can only take what the supply still has.
- A development card drawn this way counts as bought this turn, so it cannot
  be played before the next turn (B-7).
- A VP marker is public and counts at once. It can win the game on the spot.

Interpretation: a favor that would have no effect cannot be chosen. Examples
are a road with no legal place or no road left in stock, or a development card
from an empty deck.

### FR-4.3 Exchanging a token

Draw one token from the supply, then put one token back into it, which may be
the one just drawn. The supply is shuffled again.

Interpretation: the player must hold at least one usable token, and the one
put back is either usable or the one just drawn. Another token gained this turn
cannot be put back. With an empty supply there is no exchange.

## FR-5 Five and six players

The 5-6 board and rules apply (B-9), with the token counts in FR-2.1.

With the special building phase (B-9.2), tokens cannot be used during that
phase. They can be earned in it, by joining networks, and used on the next own
turn.

Interpretation, for paired turns (B-9.1), which the sheet predates:

- Player 2 may use tokens in their action phase, as it is a full one.
- Player 2 may not give a card away, since they cannot trade with players.
- "Gained this turn" is counted per action phase, like newly bought cards.

## FR-6 With other expansions

The sheet says nothing about other expansions, so all of this is
interpretation.

| Expansion | Reading |
|---|---|
| Win target | 1 more than the other scenario's target, as 11 is 1 more than 10. |
| Seafarers | Ships belong to networks, linked to roads only through a building (S-6.2). A ship that joins networks pays like a road, also when it was moved there (S-6.3). The free road may be a ship. Moving the pirate (S-5.2) never earns a token. |
| Friendly Robber (T-4.1) | Works alongside. A robber sent to the desert by that rule can earn the token. |
| Cities & Knights | Not to be combined for now. It has no development cards for the scholars to give, and its commodities would need a decision. |

## FR-7 Open points

- **Which tokens have a dot.** Only the total is known (FR-2.1). The split
  matters little, but a photo of the real tokens would settle it.
- **An empty token supply.** Not covered. The spec gives no token (FR-3).
- **Before the roll.** The sheet allows tokens on one's turn without naming a
  phase. The spec says action phase (FR-4.1).
- **Networks that were split.** Not covered (FR-3.3).
- **Two players.** Not covered by the sheet.

## FR-8 Data summary

What a game state needs beyond the base game:

| State | Visible to |
|---|---|
| Token supply: count per guild | total only |
| Tokens per player and guild, split into usable and gained this turn | owner; total for everyone |
| VP markers per player | everyone |
| Redeemed tokens per guild | everyone |
| This turn: token action used, gift made | everyone |
| An open gift offer: giver, receiver, resource | everyone |

Joined networks need no state, since they follow from the board (FR-3.3).

Useful tests: supply + held + redeemed always equals the total in FR-2.1; a
road that only links the builder's own networks never pays; a road pays the
builder 0 or 3 tokens; the second road that joins the same two networks pays
nothing; a token drawn this turn cannot be redeemed; one favor per turn; an
opponent with more public VP cannot receive a gift.

## FR-9 Engine status

Not built. Nothing in `server/engine/` implements this scenario yet.
