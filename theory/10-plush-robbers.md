# Plush robbers strategy

Everything in this file is **[derived]**: our own reasoning from the rules and
the numbers below. The plush robbers are specced but not built in the engine,
so nothing here has been tested and no bot plays them. The aim is to say how
to play them well and what a bot would need. The base game's ideas in
[01-base.md](01-base.md) still apply (the 7, the robber and discards are in
its sections 1 and 4), and the rules are in
[../docs/spec/10-plush-robbers.md](../docs/spec/10-plush-robbers.md). How
results are judged is in [bot-testing.md](bot-testing.md).

The scenario adds 2 plush robbers (3 with 5-6 players). A player who has a card
stolen takes one. One plush robber raises the hand a player may keep through a
7 from 7 to 10 cards (PR-4.1). Two keep the robber off the player's hexes
unless they are the sole leader in public VP (PR-4.2). They are worth no VP.

## 1. The numbers that drive it

- **What a discard costs.** At 8 to 10 cards a player discards half, rounded
  down: 4, 4, 5 cards. A 7 comes up 1 roll in 6, so a player holding 9 cards
  all the time loses about 4/6 = 0.67 cards a roll, and 52% of rounds at 4
  seats contain at least one 7 ([01-base.md](01-base.md) section 1). One plush
  robber removes that loss for hands of 8 to 10 cards.
- **A saved hand is a build.** Ten safe cards is a city (5) plus a settlement
  (4) held at once, which a player without a plush robber can only do by
  spending first. In practice the plush robber is worth 2 to 3 cards of
  holding room.
- **How many thefts there are.** About 14 sevens in a 85-roll game (1 in 6),
  plus Knights, so on the order of 17 to 20 thefts across the table, minus
  the sevens with nothing to steal. The pool of 2 is empty after the first two
  thefts, and then plush robbers only change hands (PR-3.2).
- **Where it comes from once the pool is empty.** The victim takes it from the
  thief first. A thief who holds one loses it by stealing, and a thief who
  holds none lets the victim choose any holder. So the plush robbers drift to
  victims and away from thieves and from whoever the victim names.
- **The protection is narrow.** It needs 2 of the 2 (or 3) plush robbers and
  a non-sole lead, so at most one player has it at a time (PR-4.2), and it
  lapses when they take the lead alone, steal, or are named by a victim.

## 2. Opening

1. **No change to placement.** Plush robbers appear only after a theft. Pick
   corners as in [01-base.md](01-base.md) section 2.
2. **A busy corner is cheaper than before.** A player robbed on a high-dot hex
   at least gets a plush robber (while the pool lasts), so a 5- or 6-dot spot
   that draws the robber costs a little less. Do not change a placement for
   this; it only breaks ties.

## 3. Mid-game

- **Hold more cards.** With a plush robber a player can save up to 10 cards
  through 7s, so stop the habit of spending down to 7 (the bot's
  `SpendOverLimit` rule, [01-base.md](01-base.md) section 3) and buy the bigger
  item instead. Without one, keep to 7.
- **Choose victims with the plush robber in mind.** Every theft helps the
  victim: a bigger hand, and a step toward protection. Avoid robbing a player
  who holds exactly 1 when you can (your theft makes 2 and bars the robber
  from their hexes), and one whose hand is 8 to 10 cards, who gains the most
  from the extra room.
- **If you are the thief and hold one**, your theft hands it to the victim
  after the pool is empty, so stealing costs you the plush robber. Compare the
  card gained with the room you lose: with a hand of 8 to 10 it is not worth
  a card.
- **If you are the victim and may choose** (PR-3.2 step 3), take from the
  player who benefits most: a holder of 2 loses protection, a holder of 1 near
  a discard loses their room.
- **Keep the lead shared, not alone, if you hold two.** A holder of two plush
  robbers who takes sole lead (by one point) becomes a target. Tie for the lead
  when you can, or have a fall-back. Conversely, deny a rival the pair by not
  robbing them when they hold one.
- **Robber placement is more constrained.** The protected player's hexes are
  closed (PR-4.2). Use the next best hex. If none are legal, protection is
  ignored (PR-4.2). Public VP decides the lead, so count hidden cards out.

## 4. Endgame

- **The sole leader is never protected.** At 8 to 9 VP, a player who is alone
  in front is the robber's target whatever they hold, so plan to win in one
  turn rather than sit at the front with a pair.
- **Large hands near the end.** With a plush robber the last two builds can be
  saved for one turn (a city and a settlement, 9 cards, is within 10) without
  discard risk. Without one, spend before the 7.
- **A theft changes the finish.** Taking a card from the leader also gives them
  a plush robber, and so room to hold a winning hand. Block them with the
  robber, and steal from the leader only when the card matters more.

## What a bot would need

Hooks: `botRobberHex` and `blockValue`, `botVictim`, `stealTargets`,
`botDiscard`, and the over-limit rule in `botMain` (`SpendOverLimit`).

1. **Discard limit.** Wherever the bot compares its hand with the limit (the
   `SpendOverLimit` branch of `botMain`, and the 7 check), use 10 for a holder
   of 1 or more plush robbers, and the existing limit otherwise. For C&K add
   2 per wall (PR-5).
2. **Robber spots.** `robberSpots` must drop the hexes of a protected player.
   This is a rule check, not a bot choice. `blockValue` can stay as it is,
   since it only scores what is legal.
3. **`botVictim`.** Add a plush term: after the theft, victim count = held + 1.
   Among victims of similar threat, prefer one for whom the count stays
   under 2, and avoid one with 8 to 10 cards. When the
   bot holds a plush robber and the pool is empty, add a cost for the one it
   would give up.
4. **Choice of source (PR-3.2 step 3).** A new choice for a robbed bot: name
   the holder of 2 first, else the holder of 1 with the biggest hand, else the
   leader by `threat`.
5. **Hold, don't spend.** `botMain`'s end-of-turn rule that spends cards when
   over the limit should use the new limit, so a holder keeps up to 10.
6. **Trading.** `botRespond` and `botOffer` need no change. Cards are still
   cards, but the bot with a plush robber can afford to hold a deal open.
7. **Tests.** Pool + held is always 2 (3 with 5-6 players); a theft changes at
   most one plush robber's place; a holder with 10 cards discards nothing and
   with 11 discards 5 (PR-7).
