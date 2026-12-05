# Combinations

Rules spec for the official combination sheets, written in our own words for
the engine. Source: the 25 combination sheets in `official-docs/rules/06-combinations/`
(local only). Sheets cover: Traders & Barbarians (T&B) scenarios combined with
each other, T&B scenarios with Seafarers, T&B scenarios with Cities & Knights,
and Explorers & Pirates (E&P) with other expansions.

Rule ids (`X-4.2`) are stable: cite them from code comments and tests. Each
section `X-n` is one sheet. Other files are cited by prefix and topic only:
base game (B-), Seafarers (S-), Cities & Knights (C-), Traders & Barbarians
(T-), Explorers & Pirates (E-).

## X-0 Conventions

### X-0.1 Reading these sections

- A combination is a delta over its component scenarios. Anything not listed
  stays as in the component rules. Where both components agree (for example
  neither has the Robber), the sheets say nothing and neither do we.
- "Interpretation" marks a point where the sheet is silent, ambiguous or
  internally inconsistent and this spec picks a reading. An engine may expose
  these as options.
- Several sheets give no victory target. Where so, the target is stated as
  "not stated"; the interpretation then is to use the largest target among the
  components, plus any increment given for the group.
- Counts of terrain to remove or replace assume the standard component mix of
  the named scenario (see T-, S-, B-).

### X-0.2 Recurring vocabulary

| Term | Meaning |
|---|---|
| Path | In T&B, a movement link between hexes or around a hex. Wagons and barbarians use paths; knights in the barbarian attack scenario stand on paths. |
| Wagon (baggage train) | The T&B trade-scenario piece that walks between the three trade hexes, spending movement points. |
| Trade hexes | Castle, marble quarry, glassworks (T&B scenario). |
| Castle hex | The separate Barbarian Attack hex where knights are recruited. Distinct from the T&B castle. |
| Camel | Caravans scenario marker that boosts a road or settlement. |
| Fish / fishing ground / lake | Fishermen scenario items. |
| Gold | Rivers scenario currency. |
| Swamp | Rivers scenario hex at the end of a river. |
| Oasis | Caravans scenario center hex, no number token. |
| Paired token | A hex carrying two number tokens (typically 2 and 12), producing when either is rolled. |
| Conquered hex | A hex held by barbarians in the barbarian attack scenario; its adjacent buildings stop producing. |

### X-0.3 Group summary

| Group | Sheets | Outcome |
|---|---|---|
| T&B x T&B | X-1 .. X-11 | 10 pairings playable (one with caveats), plus the all-in-one "Ultimate" blend |
| T&B x Seafarers | X-12 .. X-16 | General adjustments plus per-scenario verdicts; many Seafarers scenarios unsuitable |
| T&B x C&K | X-17 .. X-22 | All playable; one fan variant for two players |
| E&P x others | X-23 .. X-25 | Seafarers impossible; C&K and parts of T&B possible with changes |

---

## Group A: T&B scenario with T&B scenario

### X-1 Barbarian Attack + Traders & Barbarians

**Combines:** barbarian attack scenario (T-) and the trade-wagon scenario (T-).
**Verdict:** playable, harsh. Players choose between fighting barbarians with
knights (prisoners give VP), pushing barbarians onto rivals with wagons, or
mixing both.
**VP target:** 14, checked during the owner's own turn.

**Board.**

- Lay out the barbarian attack board. In its outer ring, remove one forest,
  one pasture and the desert; put the three trade hexes there.
- Quarry takes the desert spot, castle takes the "12" spot, glassworks takes
  the "2" spot. The Barbarian Attack castle hex goes to its normal place,
  opposite the quarry. Other outer hexes are random. Inner area unchanged.
- Castle and glassworks carry tokens and produce (glassworks: wood, castle:
  wool). The quarry produces nothing.

**Setup changes.**

- One barbarian on the T&B castle, one on the glassworks, placed on the hex
  center (not on a path). Do not use the T&B initial barbarian placement.
- Use the Barbarian Attack development deck. The T&B development cards,
  Longest Road, Largest Army and the Robber are all out.

**Rules.**

1. Barbarians on coastal hexes are attached to a path next to that hex. A
   normal hex has 6 paths; a trade hex has 7. Path-attached barbarians have
   the effects described in the T&B scenario; otherwise barbarian attack
   rules apply unchanged.
2. The "Treason" development card places barbarians the same way: pick a hex,
   then attach to a path.
3. A path holds at most one barbarian. If every path of the target hex is
   taken, the barbarian goes to the hex center. The two starting barbarians
   (castle, glassworks) sit at center and are not path-attached; later
   arrivals on those hexes are attached normally. Center placement has no
   effect on commodity cards stored there.
4. Conquest of the castle or glassworks affects only production and the VP of
   adjacent buildings. Commodity delivery and acceptance are unaffected.
5. Treason and wagon pushes may target any hex, including inland ones. Prefer
   a path if one is free. Barbarians placed this way can be defeated by
   knights exactly like coastal ones.
6. Rolling 7: no barbarian moves. After discards, the roller steals one card
   from a player of their choice.
7. Rolling 2 or 12: no re-roll (the T&B re-roll rule is off).

### X-2 Caravans + Barbarian Attack

**Combines:** caravans scenario (T-) and barbarian attack scenario (T-).
**Verdict:** playable, no rule changes.
**VP target:** not stated.

- The caravan has only two usable camel start hexes (the third leads to sea).
  Caravan resources are the same ones used for knights, so players trade off.
- Camel points on the far side of the board offset the knight-access
  advantage of the castle side.
- Barbarians never block camel placement.

### X-3 Caravans + Traders & Barbarians

**Combines:** caravans scenario (T-) and trade-wagon scenario (T-).
**Verdict:** only partly recommended: no Longest Road to boost, and the
result is cluttered.
**VP target:** 15, checked during the owner's own turn.

**Board.**

- Remove 1 hills, 1 pasture, 1 forest, 1 desert. Add castle, quarry,
  glassworks, oasis.
- Trade hexes are placed as in the T&B setup; oasis at board center; others
  random. Number tokens go out as in the base game, so all three trade hexes
  get tokens; the oasis alone has none.
- For terrain type the castle counts as pasture, quarry as hills, glassworks
  as forest. The T&B ban on building next to trade hexes touching the center
  hex or two sea-bordering hexes still holds.

**Rules.**

1. Camels have no effect on roads (there is no Longest Road); they only add
   VP to settlements and cities per the caravans scenario.
2. Barbarians do not stop camel use.
3. No other changes.

### X-4 Fishermen + Barbarian Attack

**Combines:** fishermen scenario (T-) and barbarian attack scenario (T-).
**Verdict:** playable. **VP target:** not stated.

1. The lake is not used.
2. The "pay 2 fish to remove the Robber" option does not exist (no Robber).
   Instead, 2 fish let you move one of your knights up to 5 hexes.
3. No road may be built beside a coastal hex held by barbarians, even if fish
   are offered.
4. Fishing grounds beside a conquered hex are treated like harbors in the
   same situation (same usability rules as harbors).

### X-5 Fishermen + Caravans

**Combines:** fishermen scenario (T-) and caravans scenario (T-).
**Verdict:** playable. **VP target:** 12, checked during the owner's own turn.

- The lake replaces a forest hex and is placed adjacent to the oasis.
- Token 12 sits beside token 2 on the lake hex; it produces on either number.

### X-6 Fishermen + Rivers

**Combines:** fishermen scenario (T-) and rivers scenario (T-).
**Verdict:** playable. **VP target:** not stated.

- No lake.
- 6 fish buy a bridge.

### X-7 Fishermen + Traders & Barbarians

**Combines:** fishermen scenario (T-) and trade-wagon scenario (T-).
**Verdict:** playable. **VP target:** not stated.

- No lake.
- No Robber, so the "2 fish to chase the Robber" option is replaced: 2 fish
  may stand in for the wheat that buys a further 2-hex wagon step.

### X-8 Rivers + Barbarian Attack

**Combines:** rivers scenario (T-) and barbarian attack scenario (T-).
**Verdict:** playable; slightly easier to resist barbarians since an extra
coastal hex (the swamp) is safe and has no token.
**VP target:** not stated.

**Board.**

- Remove 2 mountains, 2 hills, 2 pasture, 1 desert.
- 4-hex river starts at the Barbarian Attack castle hex and crosses the
  island, ending at the opposite coast. The 3-hex river runs alongside it
  along the east coast. The swamp with the estuary sits on the hex that has
  token 2 in the base layout (the sheet refers to a figure; layout data not
  recoverable from text).
- Token 2 is moved to the hex holding 12. That hex produces on either number,
  and receives a barbarian on either number.

**Rules.**

1. The "Poor Settler" negative VP tile is not used. Reason given: gold
   gained by knight losses would unpredictably shift gold standings.
2. Otherwise unchanged.

### X-9 Rivers + Caravans

**Combines:** rivers scenario (T-) and caravans scenario (T-).
**Verdict:** playable. **VP target:** not stated.

**Board.**

- Remove 2 mountains, 2 hills, 2 pasture, 1 fields, desert.
- Rivers as in the rivers setup; oasis at center; other hexes random.
- Set tokens 2 and 12 aside. Distribute the remainder freely without placing
  two red (6/8) tokens adjacent (the usual alphabetical order cannot be used
  with two tokens missing). Then put 2 and 12 beside the two hexes that carry
  3. Each such hex produces on either of its two numbers.

**Rules.**

1. Camels may go on bridge sites, whether or not a bridge is built there.
2. A camel on a bridge site acts as a camel on a road does.

### X-10 Rivers + Traders & Barbarians

**Combines:** rivers scenario (T-) and trade-wagon scenario (T-).
**Verdict:** playable; wagons advance slowly early, and bridges both help
players and attract barbarians. **VP target:** not stated.

**Board.**

- Remove 2 mountains, 2 hills, 3 pasture, 1 forest, 1 fields, 1 desert.
- Place the three trade hexes per T&B setup; then both rivers, not touching
  each other (few legal arrangements). Rivers need not reach the sea.
- Set token 2 aside, place the rest in the normal order. Swamps get no token;
  castle, quarry, glassworks do. Then place token 2 beside 12; that hex
  produces on 2 or 12, with no re-roll.
- Terrain equivalence: castle counts as pasture, quarry as hills, glassworks
  as forest. Same building ban next to the center/sea-adjacent trade hexes as
  in X-3.

**Gold changes.**

| Item | Value in this combination |
|---|---|
| Starting gold | 3, plus any earned for river-side first placements |
| City placed at the river during setup | +1 gold |
| Upgrade to city at the river later | no gold (as usual) |
| Bridge built | 2 gold |

**Wagon movement across rivers.**

| Crossing | Movement points |
|---|---|
| River with no bridge | 3 |
| Any bridge (own or foreign) | 1 |

- Using a foreign bridge: pay its owner 2 gold as a bridge toll instead of the
  road toll.

**Scoring.** Only the Wealthiest Settler VP is awarded; the Poor Settler
penalty is dropped (gold is spent moving wagons).

### X-11 Traders & Barbarians Ultimate (all five scenarios)

**Combines:** fishermen, rivers, caravans, barbarian attack, trade-wagon (all
T-). Fan-made blend credited on the sheet; included here as an official
combination sheet in the folder. Two versions: 3-4 players and 5-6 players.
**VP target:** 15 (first to reach it wins; players should keep a VP record).

**Common rules (both sizes).**

1. Enlarge the board by spacing out the sea frame (gap between odd numbers).
2. Remove 2 hills, 2 mountains and 1 pasture from the pool (3-4 players).
   Longest Road and Largest Army are out; Harbormaster is in. Only the
   Barbarian Attack development cards are used.
3. All number tokens are used. Pick any corner hex and place tokens along the
   ring in either direction, skipping non-producing hexes (swamps, deserts,
   castles and similar). If the chosen corner is non-producing, begin on the
   adjacent producing hex in the chosen direction. No barbarians start on the
   board.
4. Setup: each player places one settlement and one city.
5. The Robber exists. It blocks production on its hex (it may stand on the
   lake or on the fishing frame) and adds 2 to the movement cost of a wagon
   moving through that hex. It is moved by a roll of 7, by spending fish (off
   board), or by a wagon push (then only onto non-producing hexes).
6. Starting gold: 5 per player. River-side settlements and roads never give
   gold in this game. Bridges still give 3.
7. Camel bidding: only wool may be bid.
8. One wheat accelerates all of a player's knights up to 5 steps (replacing
   one wheat per knight). Paying wheat to speed the wagon is no longer
   allowed.
9. Wagon at a river: 4 movement points without a bridge; 1 with a bridge;
   crossing a bridge also costs 1 gold, like a road toll.
10. Barbarians arriving are attached to one path each (a path holds only one,
    whichever hex it borders). Each such barbarian adds 2 to the movement
    cost of that path. A wagon that pushes one moves it to another side of
    the same hex. A camel lowers a path's cost by 1.
11. Turn end sequence (in this order): place camels, move knights, move wagon.
12. All other points follow the component scenarios.

**5-6 player additions.**

- Rules above apply, plus the T&B 5-6 extension.
- Remove 2 hills, 3 mountains, 3 pasture, 2 deserts. From the 5-6 extension
  use only the fishermen hexes and the extra river hex.
- Tokens: use the same ordering rule with the letter order switched (the sheet
  swaps two letters; the exact letters in its text are ambiguous as
  transcribed: interpretation, reverse the usual order).
- A fixed layout is offered as a less random alternative; the sheet gives it
  only as a picture, and which hex is which cannot be read reliably.

**Board assembly by dice.** A regular die and a colored die (three colors)
select one of 18 pre-arranged partial boards per size; remaining positions
are filled randomly, castle-type hexes kept adjacent.

| Size | Frame positions | Pre-placed per board | Left empty | Frame rows (top to bottom) |
|---|---|---|---|---|
| 3-4 players | 27 | 14 | 13 | 3, 4, 5, 6, 5, 4 |
| 5-6 players | 37 | 17 | 20 | 4, 5, 6, 7, 6, 5, 4 |

Pre-placed set, 3-4 players: 2 castle-type, 2 quarry/glassworks-type, 1 lake,
1 watering hole, 1 desert, 2 mountains, 2 hills, 1 pasture, 2 swamp (river
hexes). Pre-placed set, 5-6 players: 2 castle-type, 2 quarry/glassworks-type,
2 lakes, 1 watering hole, 3 mountains, 2 hills, 3 pasture, 2 swamps, no
desert.

Interpretation: the 36 per-roll arrangements are board data. They are not
reproduced here; transcribe them into a data file from the sheet when this
mode is implemented. The local transcription flags several hex identities
(commodity castle, quarry versus glassworks versus fishermen corner hexes,
watering hole) as read from small art and uncertain; verify against physical
tiles.

---

## Group B: T&B scenario with Seafarers scenario

### X-12 T&B (trade-wagon) + Seafarers

**Combines:** trade-wagon scenario (T-) with Seafarers scenarios (S-).
**Verdict:** only boards that are one roughly round or triangular land mass
work, since the three trade hexes need roughly equal routes.

**General rules for all Seafarers pairings with this scenario.**

1. A wagon may cross sea hexes (as if on a ferry). Costs per crossing step:
   2 movement points unaided; with a ship, only 1 point, and an additional
   gold when the ship belongs to someone else.
2. Neither Robber nor Pirate is used.
3. Barbarians may be set on sea routes. Every road rule applies equally to
   ships.
4. Unless a scenario says otherwise, add 3 to the scenario's VP target.

**Scenario table.**

| Seafarers scenario | Status |
|---|---|
| Heading for New Shores | Playable. Build the main island with the T&B layout. |
| Through the Desert | Playable with the changes in X-12.1. |
| New World | Playable with the fan layout in X-12.2. |
| Four Islands, Fog Island, Forgotten Tribe, Cloth for Catan, Pirate Islands | Not workable. |
| The Wonders of Catan | Not mentioned on this sheet. Interpretation: not supported. |

#### X-12.1 Through the Desert

Main island changes (east and west of the desert belt):

- Upper-left hills becomes the quarry. Lower-left pasture becomes the castle.
  Center-right forest becomes the sawmill (the sheet's name for the third
  trade hex; interpretation: the glassworks). Center-left fields (token 9)
  becomes forest.
- Retoken the main island, excluding the land north of the belt. Order: begin
  at the upper-left mountains, go left to right, then continue on the next row
  down, and so on:

| Seq | Hex | Token |
|---|---|---|
| 1 | mountains | 4 |
| 2 | hills | 11 |
| 3 | pasture | 6 |
| 4 | fields | 5 |
| 5 | forest | 8 |
| 6 | fields | 9 |
| 7 | sawmill | none |
| 8 | forest | 10 |
| 9 | hills | 3 |
| 10 | forest | 2 and 12 (paired) |
| 11 | mountains | 8 |
| 12 | castle | none |
| 13 | hills | 6 |
| 14 | pasture | 5 |

(Local transcription shows blanks for the sawmill and castle token entries;
no number is given for them. Interpretation: no token.) Everything else about
the scenario is unchanged.

#### X-12.2 New World (fan layout)

Credited on the sheet to a community contributor. The ordinary Seafarers board
is not round or triangular, so the frame is rebuilt.

- Frame, clockwise, 12 pieces: [S-cost-frame with hex, S-short, base, S-long,
  base, base] repeated twice. ("base" = the 3-4 player base frame piece.)
- Trade hexes sit against frame pieces 1-2, 5-6 and 9-10, so each has three
  edges against the frame. A wagon can travel between any two via 13 paths
  (including paths inside the trade hexes).
- The frame holds 50 hexes; remove just 2 hexes even though 3 were added.
  Everything else is random; harbors as in the New World scenario.
- Target: the contributor computes 10 + 2 (scenario bonus) + 3 (this
  combination) = 15, or 16 with Harbormaster. Interpretation: apply the group
  rule of +3 to the Seafarers target for this scenario (S-); the contributor's
  sums are commentary.
- Wagons earn at most 2-3 VP because routes are long. Adding barbarian attack
  (castle on a far-left wheat hex) raised the target to 18 with Harbormaster.
- If play is too easy, remove resource hexes or gold rather than deserts.

### X-13 Fishermen + Seafarers

**Combines:** fishermen scenario (T-) with Seafarers scenarios (S-).
**VP target:** unchanged from the Seafarers scenario.

**General rules.**

1. 5 fish may buy a ship.
2. Ships do not affect fishing.
3. If a Pirate is in play, 2 fish may remove the Pirate from the board
   instead of the Robber.
4. If the lake is used, it must be fully surrounded by land. No ships on the
   lake. (A lake hex that also touches the sea may host ships on its sea
   sides.)

**Per scenario.**

| Scenario | Status and rules |
|---|---|
| Heading for New Shores | Playable, no changes. |
| The Four Islands | Playable. No lake. Starting layout suggested: the two small islands get fishing grounds 4/8 and 6/10; the two larger ones get 5 and 9 respectively. Island placement free. |
| The Fog Island | Playable. Shuffle the lake into the undiscovered-land stack in place of the desert. Discovering the lake yields a fish token. Fishing grounds go on the main-island coast, positions free. |
| Through the Desert | Playable. Fishing grounds spread freely over the main and foreign islands. The lake replaces the fields hex bearing 2. |
| The Forgotten Tribe | Playable. Swap the fields hex numbered 12 for the lake. Fishing grounds on main-island coast, free. Their positions affect later harbor placement. 2 fish may remove the Robber despite the scenario's ban; any ordinary Robber move must not leave or re-enter other than the main island. |
| Cloth for Catan | Playable. No lake. 3 fishing grounds on each of the two main islands. 2 fish may remove the Pirate only when ordinary Robber-move conditions would be met. |
| The Pirate Islands | Not suitable (fixed starting settlements and limited coast on the east island). |
| The Wonders of Catan | Playable. No lake. Fishing grounds on main and small island coasts, free. The "Old Boot" holder still wins on completing the wonder, but needs 11 VP and a higher wonder level than every rival. |
| New World | Playable. No lake. Place fishing grounds after the harbor chips, using the same procedure. |

### X-14 Caravans + Seafarers

**Combines:** caravans scenario (T-) with Seafarers scenarios (S-).
**VP target:** scenario target + 2.

**General rules.**

1. Camels are generalized trade routes: they may go beside roads, ships, land
   routes and sea routes alike.
2. A ship counts as a road for camel purposes and is worth double toward the
   Longest Road count (interpretation of the sheet's wording: ship length is
   doubled in the route length).
3. Design tension: caravans reward compact building, many Seafarers scenarios
   reward spreading out.

**Per scenario.**

| Scenario | Status and rules |
|---|---|
| Heading for New Shores | Playable with only the general rules. |
| The Four Islands | Playable with island changes in X-14.1. |
| The Fog Island | Rejected (too luck-driven). |
| Through the Desert | Well playable. Oasis replaces the fields hex bearing 2; that 2 token moves onto the hills hex bearing 12 (which then holds both). |
| The Forgotten Tribe | Well playable. Oasis replaces the central fields hex with 12. Token 12 is set beside the 2; that hex produces on either. The Robber starts on the oasis and may return there later. |
| Cloth for Catan | Not recommended (island arrangement shared with the Forgotten Tribe layout). |
| The Pirate Islands | Not recommended: partly fixed starts, different goal, and no Longest Road leaves camels only affecting buildings. |
| The Wonders of Catan | Not recommended: caravan resources distort the wonder race. |
| New World | Playable. Put the oasis as close to the center as possible. |

#### X-14.1 The Four Islands changes

- On the northeast island the desert becomes the oasis; then shift the oasis
  one hex southwest, onto the marked spot.
- On the southeast island, swap the hills hex bearing 2 with the sea hex two
  hexes further west.
- The harbor at hills 2 / hills 8 on the southwest island moves to sit
  beside fields 10 and the relocated hills 2.
- The Pirate begins off board; it returns on the first 7 or the first played
  knight card.
- A Pirate on a sea hex does not stop camel placement on that hex's edges.

### X-15 Rivers + Seafarers

**Combines:** rivers scenario (T-) with Seafarers scenarios (S-).
**VP target:** unchanged. Needs a large land mass, otherwise gold access is
unequal.

**General rules.**

1. Building a ship at the river earns 1 gold (like a road). Moving a ship
   away from a river site costs 1 gold.
2. No ship may be built at a river mouth; those two sites are for bridges.

**Per scenario.**

| Scenario | Status |
|---|---|
| Heading for New Shores | Well playable, no changes. |
| The Four Islands | Not recommended. |
| The Fog Island | Playable, partly recommended; see X-15.1. |
| Through the Desert | Playable; see X-15.2. |
| The Forgotten Tribe | Well playable; see X-15.3. |
| Cloth for Catan | Not recommended. |
| The Pirate Islands | Do not combine (fixed layout, different goal). |
| The Wonders of Catan | Not recommended (blocked early sites near where rivers fall; goal is not purely VP). |
| New World | Playable but discouraged; see X-15.4. |

#### X-15.1 Fog Island

- Use the variable setup. From the main-island pool remove 3 mountains,
  2 hills, 1 pasture, 1 fields.
- Place both rivers first, not touching. Only one placement reaches the sea
  with both: the 3-hex river runs down the right edge (replacing the forest 3,
  pasture 6 and mountains 5 positions, swamp at lower right); the 4-hex river
  crosses horizontally and meets the left edge (replacing forest 6, mountains
  9, pasture 10, fields 6, swamp at the left edge).
- Other hexes random. Tokens random, setting 2 and 12 aside, no adjacent red
  numbers; swamps get no token.
- Then give 2 and 12 to the lower-probability mountains hex and the
  lower-probability fields hex (one each). Order of preference for placing
  them: 3/11, then 4/10, 5/9, 6/8. Probability ties are broken randomly. Such
  a hex produces on either number.
- Robber starts on a swamp. Gold fields keep giving one resource of choice, not
  gold.

#### X-15.2 Through the Desert

- Variable setup. Remove 2 mountains, 2 hills, 1 pasture and 2 deserts.
- The two rivers and the remaining desert form the central desert belt:
  desert in the middle; swamp of the 4-hex river on its right, swamp of the
  3-hex river on its left. The 3-hex river should reach the sea; the 4-hex one
  ends against the gold fields.
- Other hexes and tokens by normal variable-setup rules. Robber starts on the
  desert. Gold fields give a resource, not gold.
- Balance note on the sheet: river gold strengthens the far side of the belt;
  account for it when placing starting buildings.

#### X-15.3 The Forgotten Tribe

- Variable setup. Remove 2 mountains, 2 hills, 2 pasture, 1 fields.
- Rivers anywhere, both reaching the sea, not touching. Rest random.
- Tokens random with 2 and 12 aside, no adjacent red numbers, no token on
  swamps. Then the extra 2 and 12 go onto the least probable among the three
  mountains and fields hexes, using the preference order and tie-break of
  X-15.1. The sheet words this in the singular; interpretation: the two tokens
  go to two different hexes, one after the other.
- Robber starts on a swamp.

#### X-15.4 New World

- Remove 2 mountains, 2 hills, 1 pasture, 2 ocean hexes from the main pool.
- Rivers random, ideally on opposite sides, ideally both reaching the frame.
  Then follow ordinary scenario preparation for hexes and tokens.
- Harbor chips must not touch the river.

### X-16 Barbarian Attack + Seafarers

**Combines:** barbarian attack scenario (T-) with Seafarers scenarios (S-).
**Premise:** needs a continuous land mass whose coastal hexes carry distinct
numbers. Scenarios lacking that cannot be combined.
**VP target:** unchanged unless noted. The sheet warns that splitting effort
between defense and expansion makes the extra VP harder to earn.

**General rules.**

1. Ships may be built on edges of conquered hexes (unlike roads).
2. A ship route may be extended only if one of your ships touches an
   unconquered settlement of yours. A route starting at a conquered
   settlement, or cut off from an unconquered own settlement, cannot grow or
   be changed.
3. No Robber, no Pirate.

**Per scenario.**

| Scenario | Status |
|---|---|
| Heading for New Shores | Playable; see X-16.1. |
| The Four Islands | Not workable. |
| The Fog Island | Playable with reduced quality; see X-16.2. |
| Through the Desert | Playable; see X-16.3. |
| The Forgotten Tribe | Playable; see X-16.4. |
| Cloth for Catan | Not workable (no continuous land). |
| The Pirate Islands | Playable; see X-16.5. |
| The Wonders of Catan | Changes in X-16.6. |
| New World | Not workable. |

#### X-16.1 Heading for New Shores

- Build the main island as in barbarian attack.
- Barbarians arrive on the main island alone, and knights live only there.
- The four small islands are settled as in the Seafarers scenario. Building
  or upgrading there still lands new barbarians on the main island.

#### X-16.2 The Fog Island

All main-island hexes are coastal, so safe hexes are few and the game turns
from defense into evasion.

- Setup: replace the hills hex bearing 12 with the castle hex; add the token
  12 to the fields hex bearing 2. Seafarers VP rules unchanged.
- No barbarians on the 2/12 hex at start. Landings happen on the main island
  only, including when someone builds on the fog island.
- Landing procedure (used in several scenarios here): whenever a settlement is
  built or upgraded, roll until 3 barbarians have landed on 3 different hexes.
  A number that appears on two hexes sends the barbarian to whichever of the
  two has fewer; on a tie, the roller chooses.
- Suggested: during setup each player places a settlement and then a city.

#### X-16.3 Through the Desert

- Replace the western desert with the castle hex. Retoken the main island
  (excluding land north of the belt), reading left to right by rows from the
  upper-left hills:

| Row | Hex and token, in order |
|---|---|
| 1 | hills 9 |
| 2 | mountains 8, hills 2 |
| 3 | pasture 12, fields 5, forest 4, fields 8, forest 5 |
| 4 | fields 10, hills 6, forest 9, mountains 3 |
| 5 | pasture 4, hills 11, pasture 6 |

  Each coastal number appears once.
- Landings are confined to the main island, even when building on foreign
  lands.

#### X-16.4 The Forgotten Tribe

- Setup: upper-left fields becomes pasture; center-left pasture becomes the
  castle hex; center-right mountains becomes desert. Retoken the main island:

| Row | Hex and token, in order |
|---|---|
| 1 (from upper left) | pasture 9, forest 8, mountains 10, hills 3, forest 4, mountains 2 |
| 2 (from center left) | hills 4, pasture 8, fields 5, forest 6 |
| 3 (from lower left) | forest 12, fields 6, mountains 5, pasture 2, hills 11, fields 12 |

- Coastal result: 2 and 12 each appear twice; all other numbers once. Put one
  barbarian on each of those four hexes at start.
- The four special cards used by this scenario are drawn from the Barbarian
  Attack deck; when the draw reaches one, reveal and resolve it at once.
- Rolling 2 or 12 puts a barbarian on both hexes carrying that number.

#### X-16.5 The Pirate Islands

- Setup: pasture hex bearing 12 becomes the fortress hex; the forest northeast
  of it becomes pasture. Retoken the main island from the northwest fields
  hex:

| Row | Hex and token, in order |
|---|---|
| 1 | fields 10, hills 4 |
| 2 | mountains 5, forest 9 |
| 3 | forest 2 + 12, pasture 8, pasture 5 |
| 4 | fields 6, hills 9, fortress (no token) |
| 5 | pasture 11, forest 5, pasture 9 |
| 6 | mountains 8, forest 4 |
| 7 | fields 3, hills 10 |

- Use the barbarian attack development deck in full, with nothing removed even
  for 3 players. A drawn "Knightly Consecration" also lets the drawer convert a
  ship to a warship; reshuffle on depletion as in barbarian attack.
- Ships and warships may be built or converted only while the west-coast
  coastal settlement is unconquered.
- No barbarians at start on the hex carrying 2/12. No city in setup.
- Landings are confined to the eastern main island, by the landing procedure of
  X-16.2, even when building on the pirate island. No barbarians land when a
  pirate fortress is recaptured.
- Game ends when a player has retaken the fortress of their own color and has
  at least 12 VP.

#### X-16.6 The Wonders of Catan

- Setup: rebuild the center of the main island. Row with the western
  mountains 12, ordered west to east: hills 11, fields 6, fields 10, mountains
  6, pasture 3, forest 9. Row with the western mountains 3: mountains 3, fields
  4, castle hex, pasture 5, hills 4. Token 12 goes on the pasture hex that
  bears 2.
- A wonder may be built only while its build requirements hold; if they stop
  holding, building pauses until they hold again.
- Starting barbarians: every desert hex receives 12 barbarians (as printed;
  the figure looks unusual and is not confirmed elsewhere). Desert hexes count
  as already conquered, so buildings beside deserts are not protected. When new
  barbarians land, they come out of the desert piles evenly; tied piles let the
  active player choose.
- Landings never touch the two small islands; building on them still triggers
  landings on the main island.
- Landing procedure as X-16.2, extended to numbers appearing on two or three
  hexes: spread evenly; tie goes to the roller.
- End: wonder completed, or 12 VP plus a higher wonder level than every
  rival.

---

## Group C: T&B scenario with Cities & Knights

### X-17 Traders & Barbarians + Cities & Knights

**Combines:** trade-wagon scenario (T-) with Cities & Knights (C-).
**Verdict:** playable. **VP target:** 15.

**Setup.**

- Standard T&B setup, but remove the desert, 1 pasture and 1 forest first.
- T&B development cards are not used. No Robber, no Longest Road.
- All other T&B and C&K components are set up normally.

**Rules.**

1. Both sets of rules apply except where noted. Two kinds of barbarians exist:
   the C&K invading fleet that attacks periodically and is fought the C&K way,
   and the 3 T&B barbarians that obstruct wagons.
2. Setup phase: no change.
3. Gold buys resources only, never commodities.
4. Knights keep all their C&K functions. With no Robber to drive off, a knight
   may instead drive off a barbarian on an adjacent path or road. Cost and
   shape mirror driving off the Robber: the knight deactivates, the barbarian
   is relocated under T&B rules, and if relocated onto a road its owner may
   draw a card. A barbarian can thus be driven off by a strong wagon or by a
   knight.
5. Alchemist progress card: may fix the production roll before the turn only;
   it cannot fix the roll used to drive off barbarians.

### X-18 Barbarian Attack + Cities & Knights

**Combines:** barbarian attack scenario (T-) with Cities & Knights (C-).
**Verdict:** hard but playable. **VP target:** 13.

**Setup.**

- Barbarian attack setup. No barbarian hex or barbarian fleet from C&K, no T&B
  knights, no barbarian attack development deck.

**Rules.**

1. All C&K and barbarian attack rules apply except as changed here. Barbarians
   work per barbarian attack; they are fought by C&K knights, used per
   barbarian attack.
2. Setup phase: no change. Gold buys resources only.
3. Dice: roll the three C&K dice. When the event die shows the black ship,
   put one barbarian on the coastal hex matching the roll, unless that hex
   already has 3.
4. City walls do not protect against conquest.
5. Knights are bought at C&K prices but placed on a free path at the castle
   hex, per barbarian attack. Knights only occupy paths, never intersections.
6. Each city improvement purchase triggers a dice roll; place a barbarian on
   the matching coastal hex under the same cap of 3.
7. A metropolis cannot be conquered. It may stop producing, but its VP stay,
   even if all its neighbors are sea or conquered coast. If the owner has no
   other unconquered city, such a stranded metropolis cannot be improved further.
8. Knight moves: each knight, active or not, may move up to 3 paths per turn
   (after trade and build), free of road ownership. An active knight may go 2
   more paths before deactivating (interpretation of the sheet's phrasing:
   total up to 5 for an active knight).
9. Displacement: an active knight can displace a weaker one, deactivating it.
   A knight cannot both move more than 3 paths and displace.
10. Battle: each active knight contributes its strength; participating
    deactivates it. To win, total committed strength must exceed the number of
    barbarians on the board.
11. Prisoners are shared as in barbarian attack; an odd leftover prisoner goes
    to the player who contributed the most strength.
12. Losses after victory: roll for the casualty type. Basic knight: removed.
    Strong knight: demoted to basic if one is available, else removed. Mighty
    knight: demoted to strong, else to basic, else removed. Compensation is 3
    gold regardless of outcome.
13. Every 3 prisoners score 1 VP. The 36 barbarian pieces are not a cap; if they
    run out, swap 3 barbarians for a "Savior of Catan" card, or track VP with
    T&B trade tokens.
14. Progress cards:
    - Inventor: exchange only 2 of the 5 black number tokens at the center.
    - Bishop: pick a hex and draw from each player with an unconquered
      building touching it.
    - Intrigue: remove any one barbarian and keep it as a prisoner.
    - Deserter: the replacement knight stands where the deserted one stood.
    - Merchant: if the merchant's terrain hex is conquered, the merchant is lost.

### X-19 Caravans + Cities & Knights

**Combines:** caravans scenario (T-) with Cities & Knights (C-).
**Verdict:** playable. **VP target:** 15.

- The sheet's "nomads" collect brick and wood instead of wool and wheat, to
  even out resource supply. The sheet does not say which piece this is;
  interpretation: look it up in the caravans scenario (T-).

### X-20 Fishermen + Cities & Knights

**Combines:** fishermen scenario (T-) with Cities & Knights (C-).
**Verdict:** playable. **VP target:** not stated.

**Fish uses (changed or added).**

| Spend | Effect |
|---|---|
| 3 fish | Draw one card (resource or commodity) from one opponent |
| 4 fish | Draw a resource only, not a commodity |
| 7 fish | Take any one progress card |

**Classification.** Fish are neither resources nor commodities. Progress
cards that act on resources or commodities, yellow ones especially, never
touch fish. An aqueduct owner who receives only fish on a production roll
still gets one resource of their choice.

The sheet's text writes the draw-a-card cost as 3 and the resource-only cost as 4,
which reads oddly (the narrower option should plausibly cost less). It is
recorded as printed.

### X-21 Rivers + Cities & Knights

**Combines:** rivers scenario (T-) with Cities & Knights (C-).
**Verdict:** the sheet gives no verdict line; treated as playable.
**VP target:** not stated.

1. Setup: placing the first city at the river gives 1 gold (first city only,
   in setup).
2. Gold buys resources only, not commodities. Commodities can be sold for gold.
3. Gold is neither resource nor commodity: progress cards never affect it,
   yellow ones included; the aqueduct cannot give it.
4. Knights treat bridges as roads for movement.
5. Barbarian raid: when a city would be lost, its owner may pay 5 gold to
   avoid the loss. Costly, and may leave the owner as the poor settler.
6. Diplomat: cannot remove, move or place bridges. Removing a road at the
   river, own or foreign, costs 1 gold. Taking one of your own non-river
   roads and placing it at the river counts as new building and earns 1 gold.
   Consequently, relocating a river road to another river spot is free
   (the gold is repaid).
7. Intrigue: also usable when one of your bridges touches the intersection of
   the knight to be driven off.

### X-22 Catan for Two + Cities & Knights (fan variant)

**Combines:** the two-player variant of the base game with trade tokens
(B-, T-) with Cities & Knights (C-).
Contributed variant, document version 1.3, dated 2008. Neutral parties: two
non-playing colors that only block.
**VP target:** 13.

**Neutral knights.**

1. Placing: each time an active player places a knight, they also place a
   same-level knight for one neutral color. Several knights placed at once may
   be split between the two neutrals freely.
2. If a matching neutral knight cannot be placed (no free site or none of that
   level in stock), place a road for a neutral color instead, one per knight.
   A settlement is never an allowed substitute.
3. Neutral knights are never activated and never count in the barbarian
   defense. They exist to block sites. An active player's city, wall or
   knight activation never triggers anything for the neutrals.
4. Promotion: promoting one of your knights also promotes a neutral knight by
   the same step, capped at strong (2 flags); never to mighty. If none can be
   promoted, nothing happens. Several promotions may be split across the
   neutrals.
5. Actions: normal C&K knight actions apply. Active players can displace
   neutral knights with stronger knights. If a displaced neutral knight cannot
   legally be re-placed on a neutral road, it is removed.

**Trade tokens.**

| Gain | Tokens |
|---|---|
| Building a settlement next to the desert | 2 |
| Building a coastal settlement | 1 |
| Removing a basic (1 flag) knight | 1 |
| Removing a strong (2 flag) knight | 2 |
| Removing a mighty (3 flag) knight | 3 |

- Knight removal for tokens works whether the knight is active or passive.
  Only voluntary removal counts. Knights lost to Intrigue, Deserter or any
  opponent action pay nothing.
- Supply is 20 tokens; when empty, only returned tokens refill it.
- Actions: forced trade and sending the Robber back to the desert keep their
  usual token prices (see the two-player T&B rules). Forced trade over
  resources only: the target sets aside commodities face down, you draw 2, you
  return 2 resource cards. Forced trade over the whole hand costs double; both
  sides may then use commodities. Declare which kind before acting. One
  token action per turn still applies.

**Dice.** Each turn, roll twice, using all three C&K dice. If the second roll
matches the first, redo it with the two number dice only. The event die is
rolled exactly twice per turn and resolves immediately each time.

**Progress cards.**

| Card | Change |
|---|---|
| Deserter | May target a neutral party's knight; choose the party, then take its weakest knight (owner's choice on ties). Replacing the knight afterwards places nothing for neutrals. |
| Diplomat | Relocating one of your roads builds nothing for neutrals. |
| Intrigue | May also drive off a neutral knight. |
| Alchemist | Playable only before the first of the two rolls. |
| Smith | Promotes neutral knights alongside yours when possible, capped at strong; no effect if none qualifies. |
| Road Building | Two roads are also built for the neutrals, split freely. |

---

## Group D: Explorers & Pirates with other expansions

### X-23 Explorers & Pirates + Seafarers

**Verdict:** cannot be combined. Both expansions define how ships create new
building access, and the two systems conflict: Seafarers chains static ships
and uses them in place of roads; E&P ships sail freely and carry settlers or
crews. The sheet adds that the combination would be pointless since a settler
ship reaches new sites faster and cheaper.

Engine: reject the pairing.

### X-24 Explorers & Pirates + Cities & Knights

**Verdict:** possible but complex; use E&P scenario 4 (fish and spice
missions) for a first attempt. Targets are computed (see rule J).
(E-, C-.)

Rules, labeled A to J as on the sheet.

- **A Cities.** Cities are allowed. A coastal settlement may become either a
  city or a harbor settlement, chosen at upgrade time. Converting afterwards in
  either direction is forbidden.
- **B Start island.** In the base-game hex pool for the start island, swap one
  forest for one fields.
- **C Setup.** Each player places a city in place of the usual starting
  settlement, so they begin with one harbor settlement and one city.
- **D Knights.** Knights cannot be shipped and stay on their island. They do
  not fight for pirate lairs and cannot act as merchants in spice villages.
  Knights are never built on, or moved to, an intersection touching an
  undiscovered hex.
- **E Barbarians.** The barbarian strength counts all cities (start island and
  discovered land). Harbor settlements do not count. Knight strength counts.
- **F Crews.** Crews do not defend cities against barbarians.
- **G Commodities.** No buying commodities with gold. With the Fast Gold
  advantage, a commodity may be sold for 1 gold in place of a resource.
- **H Progress cards.**
  - Medicine: pay 1 ore and 1 wheat to convert a settlement to a harbor
    settlement. Converting a settlement to a city costs 2 ore and 1 wheat.
  - Bishop: no Robber exists; place or move your pirate ship instead. If you
    place it onto a sea hex occupied by another player's pirate ship, that
    ship returns to its owner's supply.
  - Mining / Irrigation: a harbor settlement next to mountains / fields also
    gets ore / wheat.
  - Deserter: knights only; crews cannot desert.
  - Inventor: may swap any tokens except 2, 6, 8, 12, including tokens on the
    start island, discovered areas, and defeated pirate lairs.
  - Road Building: roads only, no ships.
- **I Aqueduct.** On a production roll (ignoring 7) that yields nothing, take
  any one resource per C&K, and also 1 gold per E&P.
- **J End of game.** Suggested target: the E&P scenario target plus 5 (cities,
  metropolis, Defender of Catan). With E&P scenario 4 this gives 22 VP.
  The sheet frames this as a recommendation.

### X-25 Explorers & Pirates + Traders & Barbarians

Sheet sections a to g, one verdict each. Where numbers refer to a figure, the
board data is not recoverable from text.

| Item | Verdict |
|---|---|
| a. Friendly Robber | Impossible (no Robber in E&P). |
| b. Event cards | Usable if you ignore the printed events and read only the numbers (many reference Robber, knight cards, harbors). |
| c. Harbormaster | Pointless (no harbors in E&P). |
| d. Fishermen | Works with changes below. |
| e. Rivers | Possible in theory, advised against. |
| f. Caravans | Possible in theory, advised against. |
| g. Barbarian Attack and trade-wagon | Cannot be combined with E&P. |

#### X-25.1 Fishermen

- Place the 6 fishing grounds at the marked positions on the left part of the
  E&P start island (drawn in the sheet as arrows around the edge).
- Optional lake: place it on the marked "12" position, and remove a mountains
  hex from the start-island pool.
- Fish actions: 2 fish let your ships pass the pirate hex without paying gold;
  5 fish build a road instead of a ship; 7 fish give one of your ships an
  extra move.
- Fish are not resources, so a player who caught a fish but received no
  resources still gets the E&P consolation gold.

#### X-25.2 Rivers (not advised)

- Gold from rivers follows the same rule as E&P's consolation gold.
- Cost: two swamps remove two producing hexes, and the long river's swamp
  would cover a harbor-settlement site, hurting one player in a 4-player game.
- If tried anyway (2-3 players): short river's swamp on the upper "11"
  position, long river's swamp on the "5" position. Remove the terrain types
  shown on the rivers plus 1 mountains and 1 pasture from the start-island
  pool.

#### X-25.3 Caravans (not advised)

- The E&P start island is smaller than the caravans one.
- If tried anyway: oasis on the "12" position; remove 1 mountains from the
  start-island pool. No Longest Road in E&P, so camels do nothing for roads.

---

## X-26 Engine status

The engine currently implements only the base game (B-). None of the
combinations above is implemented, and none of their components (Seafarers,
Cities & Knights, Traders & Barbarians, Explorers & Pirates) is implemented
either. This file is a reference for future work; the combination layer
should be built only after the component expansions it depends on.

Design notes for that future layer (interpretation, not from the sheets):

- Model each combination as a named ruleset overlay: a list of component
  scenarios, a victory target, a setup recipe, and a set of rule overrides.
- Keep unsupported pairings (for example E&P with Seafarers) as explicit
  "rejected" entries so the UI can explain why they are unavailable.
- Board layouts that the sheets give only as pictures (X-8, X-11) need to be
  authored as data from the physical sheets.
