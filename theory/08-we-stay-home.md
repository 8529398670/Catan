# We Stay Home strategy

Everything in this file is **[derived]**: our own reasoning from the rules and
the numbers below. We Stay Home is specced but not built in the engine, so
nothing here has been tested and no bot plays it. The aim is to say how to
play it well and what a bot would need. The base game's ideas in
[01-base.md](01-base.md) still apply, and the rules are in
[../docs/spec/08-we-stay-home.md](../docs/spec/08-we-stay-home.md). How
results are judged is in [bot-testing.md](bot-testing.md).

The one change that matters: the robber no longer steals, and instead pays
every player who has a building on a home hex 1 card of the hex it lands on
(2 for a player on both homes) (WH-4.1). A 7 still makes players over 7 cards
discard, and a hex blocked by the robber still produces nothing.

## 1. The numbers that drive it

**What a home is worth.** A 7 comes up 1 roll in 6, and a Knight adds more
moves on top. Counting 7s alone, a building on one home earns 1 card per 6
rolls, which is 1/6 = 6/36 of a card a roll: the same as 6 dots of
production (base income is dots / 36, see
[01-base.md](01-base.md) section 1). A player on both homes earns 12 dots'
worth.

| Corner | Dots from its hexes | Home bonus | Total |
|---|---|---|---|
| Ordinary, 3 producing hexes | 3 x 3.4 = 10.2 on average | 0 | 10.2 |
| Beside a home, 2 producing hexes | 2 x 3.4 = 6.8 | 6 | 12.8 |
| Beside a home, best 2 hexes (6 and 8) | 10 | 6 | 16 |

The average of 3.4 is the 58 pips of the standard tokens spread over the 17
producing hexes (the 2 moves to the 12, so the double hex has 2 dots, WH-4.2).
On average a home corner is worth about 2.6 dots more than an ordinary one,
and more than a mediocre pair of hexes. The bonus is per player, not per
building, so a second building on the same home adds nothing (WH-4.1).

**Who chooses the resource.** The player who moves the robber chooses its
hex, and so the card everyone on a home receives. On your own 7 or Knight you
pick what you need; on a rival's you get whatever hex they block, usually
one of yours or the leader's. So about 1 in N of the payments are yours to
choose (N players), the rest are random from your side.

**Discards and 7s.** Nobody is robbed, so 7s hurt only through the discard of
half a hand over 7 and the block. The leader fears the robber less than in the
base game, and trailing players gain less from it. Keep fewer cards than usual
anyway: a hand over 7 still loses half.

## 2. Opening

1. **Production first, then the home.** Treat the home as 6 extra dots on a
   corner you would take anyway. It breaks ties and decides between two
   similar corners; it does not justify a corner with 2 dots.
2. **Only one starting settlement may touch a home** (WH-3). Put it where the
   home is paired with the better other two hexes, and use the second
   settlement for variety and numbers.
3. **Home corners are contested.** The central home has 6 corners, but the
   distance rule leaves room for only 3 settlements at most (alternate
   corners). The outer home is on the coast, so its corners touch fewer producing hexes.
   Take one in the first round if the production is also good, because both
   homes are worth most to the player who is on them first.
4. **No home resource at setup** (WH-3): do not count a home corner for the
   starting hand.

## 3. Mid-game

- **Aim for both homes** once the first is in hand. The second home doubles the
  bonus to 12 dots, a larger gain than most upgrades: a city adds the corner's
  dots again (up to 10), a second home 6. Plan the road toward the other home
  as you would toward a good settlement spot, and settle there even with weak
  production. It is cheaper to be on both than to go on one and raise
  production by the same amount.
- **A city on a home gives nothing extra** (a city and a settlement pay the
  same, WH-4.1). Upgrade the home settlement last, after the settlements that
  have a larger yield from a city.
- **The robber move is now a production move.** When you move it, choose the
  hex that blocks the leader's best corner among the ones of the resource you
  want. If you own a home building, the payment follows the choice, so one
  move gets a card and blocks a rival. If you do not, still block the leader:
  there is no theft left to prefer.
- **Play Knights early.** A Knight is a free move: it pays you if you are on a
  home and blocks the leader, and it counts for Largest Army. Holding a Knight
  has even less point than in the base game.

## 4. Endgame

- **Payment can be the last card.** At the end, the robber lands on the hex
  whose resource completes your build. A leader on both homes can get 2 of a
  kind on their own turn: count it when planning the last build.
- **Blocking beats stealing.** With no theft, the robber's only way to hurt
  the leader is the block. Put it on the leader's best producing hex every
  time, even when a rival would receive the card.
- **Hidden points stay hidden**, as in the base game, so blocking the visible
  leader remains the rule.

## What a bot would need

Hooks: `botRobberHex` and `blockValue` (where to put the robber),
`botKnightNow`, `spotValue`, `botMostWanted` and `botNeed`.

1. **Robber spots.** `robberSpots` must exclude both homes after the first move
   (WH-4.1). Existing logic that subtracts 100x for the bot's own buildings
   in `blockValue` is wrong here when the bot's own building gives it a card
   from the payment; keep the penalty for blocking its own production, but
   add the payment term below.
2. **Payment term in `blockValue`.** For a hex of resource r, add
   `have_homes * need[r]` (from `botNeed`, scaled) for the bot, and subtract the
   same for each rival with homes weighted by their threat (the leader weight
   already in `threat`). This picks a hex that blocks the leader and pays the
   bot what it needs.
3. **`botVictim` is unused.** No target is chosen. Any code that picks a victim
   must be skipped in this mode, and the plush-robber code must not be on
   (WH-7).
4. **`spotValue` home term.** Add `HomeDots` (default 6 dots, in tenths, so 60)
   for a corner touching a home the seat is not yet on. Count it once per
   home. Add nothing for a second building on a home the seat already has.
   Count it only for the second starting settlement if the first was on a home
   (WH-3).
5. **Both homes goal.** In `botGoals`, once on one home, prefer the open
   settlement spot on the other home when its `spotValue` is within a margin
   of the best; and rank the road toward it with `botRoute`.
6. **Knights.** `botKnightNow` should play a Knight whenever the bot is on a
   home (it pays), not only when the robber sits on its own hex. `KnightAlways`
   already does this by default.
7. **Discard.** Unchanged: `botDiscard`. The 7 is less dangerous, but the
   discard half is the same, so keep `SpendOverLimit`.
8. **Tests.** 17 producing hexes and 18 tokens at setup; the robber is never on
   a home after its first move; nobody holds fewer cards after a move; no
   player receives more than 2 cards from one move (WH-8).
