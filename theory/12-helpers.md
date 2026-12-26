# The Helpers strategy

Everything in this file is **[derived]**: our own reasoning from the rules and
the numbers below. The Helpers are specced but not built in the engine, so
nothing here has been tested and no bot plays them. The aim is to say when each
of the twelve is worth taking and using, and what a bot would need. The base
game's ideas in [01-base.md](01-base.md) still apply. The rules are in
[../docs/spec/12-helpers.md](../docs/spec/12-helpers.md) (the 2nd edition; the
1st differs in HE-6). How results are judged is in
[bot-testing.md](bot-testing.md).

Each player holds one helper at all times. It has a once-a-turn advantage. After
a use the player flips it (one more use, then it must be swapped) or swaps it
for a helper on the open display (HE-3.2). A helper cannot be used the turn it
was received (HE-3.1).

## 1. The numbers that drive it

- **Uses are the scarce thing.** A helper is used at most once a turn, about 21
  own turns in a 4-player game, and each use after a swap needs a new turn. So
  the question is the worth of one use, in cards, and how often its condition
  holds.
- **The starting helper is weak, the display is better.** With N players the
  stack is helpers 1 to N (HE-2), so with 4 players the starting ones are
  Asla, Yngvi, Hilda, Högni. The display is N random ones from the rest, and is
  public. Plan the first swap before the first use.
- **A swap is free** except that you cannot take back what you just gave up
  (HE-3.2). So the cheapest policy is: use the starting helper once if it is
  useful, then swap for the best one on the display. Flip instead of swapping
  only when the second use is clearly good.
- **Dev deck odds** (full 25-card deck, 5 VP, 14 Knights): the chance that the
  top 3 contain at least one VP is 1 - C(20,3)/C(25,3) = 50.4%, and at least one
  Knight 92.8%. A plain buy is a VP 20% of the time.
- **Chance a roll gives you nothing** (after a non-7), with distinct dots
  covered of 13, 24 and 30: 17/30 = 57%, 6/30 = 20%, 0%.
- **Surplus trade rates**: with n cards of one type, 4:1 gives n/4, a 3:1
  harbor n/3, Stina n/2 (all rounded down). At n = 6 that is 1, 2, 3; at n = 8,
  2, 2, 4.
- **Thorolf's value on a 7.** With h cards at the roll he saves floor(h/2)
  when h is 8 or more (4 to 5 cards) and gives 1 card otherwise.

## 2. The twelve

Values are in cards and are our estimates. "Take" is about how good the helper
is to hold; "use" is when to fire it.

| No. | Helper | Take | Use it when |
|---|---|---|---|
| 1 | Asla | medium | one card of a type short of a build and an opponent likely holds it; ask the type they make most. The chance an opponent holds a given type is about 1 - 0.8^h for h cards (67% at 5, 79% at 7), assuming an even mix |
| 2 | Yngvi | low | the road is wanted and you hold only one of wood or brick; it saves nothing in cards, only converts |
| 3 | Hilda | low to medium | worth most with 13 dots or fewer (57% empty rolls); a use needs a non-7 roll with nothing for you |
| 4 | Högni | low | a road is stranded or a Longest Road is one move away; relocating an end road is worth about 2 cards |
| 5 | Thorolf | high for hoarders | automatic; keep a big hand to save 4-5 cards a 7 |
| 6 | Diara | highest | every build slot you can afford a development card; best of 3 gives a VP half the time |
| 7 | Ryan | medium | you are not the leader and someone ahead holds a card you need; worth 1 card, chosen after seeing the hand |
| 8 | Gregor | medium | you have a played Knight to spare and a build ready: settlement for 2 cards or city for 3, saving 2 either way |
| 9 | Stina | medium to high | 6 or more of one type and no 2:1 harbor on it; gains about 2 cards over a bank |
| 10 | Digur | medium | the robber sits on your best hex (before the roll), or on a hex of a type you want |
| 11 | Kaja | low | the robber's hex resource is one you need; otherwise a filler |
| 12 | Carla | low | you hold a development card you can never use well and the deck has cards left |

Notes by helper:

- **Asla** is the only helper that moves a card the bot cannot get any other
  way, but the answer can be nothing. Aim at players with big hands. It is a
  1:1 swap against 4:1 at the bank, so it can save up to 3 cards, twice.
- **Diara** replaces one of the three resources with any card, so it needs only
  2 of wool, grain and ore plus 1 of anything. Pick a VP card if one is among
  the three, else a Knight when Largest Army is open, else a card the bot can
  play now. Used twice it is about 1 VP expected, for 6 cards.
- **Thorolf** is compulsory (HE-4.5), which makes it a hoarding helper: with it
  a player can hold 8 or more cards through the 7 and still keep them. At 7 or
  fewer it gives 1 card. Flip it after use: the second use is as good.
- **Stina** works all at once, so fire it only when the stock is large; a 3:1 harbor on the
  same type removes most of the gain.
- **Digur** is also a counter to the robber: a player stuck under it uses Digur
  to free the hex and still get a card from the type it produced. Use it before
  the roll.
- **Gregor** costs a played Knight, which may lose Largest Army (HE-4.8). Use
  it when the bot is not holding the army by exactly 3, or when the build
  matters more.
- **Ryan** needs an opponent with more public VP, so it is never usable by the
  leader.

## 3. Opening

1. **Placement is unchanged.** Heavy production of one type suits Stina and
   Thorolf's hoarding; spread production suits Hilda and Asla. Do not change a
   corner for it.
2. **Look at the display before the first swap**: the helper to leave for is
   Diara if shown, then Stina or Thorolf for a hoarding board, else Gregor.
3. **Denial matters**: the display is open, so taking the best helper (Diara)
   keeps it from others; a swap returns the old helper to the display, where a
   rival may take it.

## 4. Mid-game and endgame

- **Use every turn it fits.** A helper left unused is nothing; most are worth
  1 to 2 cards a use, and the swap restarts the counter.
- **Swap after the second use** or after one use if the display has better.
  The moon side must swap (HE-3.2), which the bot can plan around.
- **Late game**: Diara and Carla may find a VP card; Gregor turns a played
  Knight into a finishing build; Digur frees the key hex; Ryan takes the card
  that completes a build from the leader.
- **Finishing**: a helper cannot be used the turn it is received, so swap for
  the finishing one (Diara, Gregor) a turn earlier.

## What a bot would need

Hooks: `botGoals` and `botNeed`, `botMostWanted`, `botSpare`, `botTradeToward`,
`botBuyToward`, `botCard`, `botRobberHex`, `botDiscard`, `botKnightNow`,
`state.Points`.

1. **State.** Helper per player, side, received this turn, used this turn;
   display; pending choice (HE-9).
2. **Worth function.** `helperWorth(seat, helper)` returns the cards gained by
   using it now, from the table above, with the conditions as checks on hand
   and board. A helper is used when its worth is above a threshold (1 card).
3. **Swap choice.** After a use: flip if worth of a second use soon exceeds the
   best display helper's worth by a margin, else swap for the display helper of
   highest expected worth, with Diara > Stina or Thorolf > the rest as the
   default order. The helper just returned cannot be chosen (HE-3.2).
4. **Per helper hooks.**
   - Asla: pick the type from `botGoals[0].cost.Minus(hand)`; give back the card
     from `botSpare`.
   - Yngvi: when `botBuyToward` shows the road goal is one card short.
   - Hilda and Thorolf: decisions off turn; the bot answers the pending prompt
     at once. Thorolf is automatic.
   - Högni: with `botRoute` showing a better edge than an end road.
   - Diara: the card choice calls the `botCard` logic for what to keep.
   - Ryan: pick the opponent with most public VP who holds a card in
     `botNeed`; the bot sees the hand.
   - Gregor: needs a played Knight and a goal of the settlement or city kind
     that is affordable at the helper price.
   - Stina: the type with the most spare cards (`botSpare`), trading down to
     what the first goal lacks.
   - Digur and Kaja: when `botRobberHex` shows the robber on the bot's own hex
     (Digur) or the hex type is the first goal's need (Kaja).
   - Carla: only when the held development card has no use under `botCard`.
5. **Hand limit.** With Thorolf, `SpendOverLimit` and the over-limit rule in
   `botMain` should not spend cards for fear of a 7.
6. **Trades.** `botRespond` unchanged; helpers cannot be traded (HE-3.2).
7. **Tests.** Every player has one helper; the display never changes size; a
   moon helper is always followed by a swap; a helper received this turn is
   never used; moving an end road leaves the number of roads unchanged (HE-9).
