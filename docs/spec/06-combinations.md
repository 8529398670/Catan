# Combinations

Rules spec for the official combination sheets, written in our own words for
the engine. Source: the 25 combination sheets in `local/rulebooks/06-combinations/`
(local only). Sheets cover: Traders & Barbarians (T&B) scenarios combined with
each other, T&B scenarios with Seafarers, T&B scenarios with Cities & Knights,
and Explorers & Pirates (E&P) with other expansions.

Rule ids (`X-4.2`) can be cited from code comments and tests. Each
section `X-n` is one sheet. Other files are cited by prefix: base game (B-),
Seafarers (S-), Cities & Knights (C-), Traders & Barbarians (T-), Explorers &
Pirates (E-); X-0.4 maps the names the sheets use to those files' section ids.

## X-0 Conventions

### X-0.1 Reading these sections

- A combination is a delta over its component scenarios. Anything not listed
  stays as in the component rules. Where both components agree (for example
  neither has the Robber), the sheets say nothing and neither do we.
- "Interpretation" marks a point where the sheet is silent, ambiguous or
  internally inconsistent and this spec picks a reading. An engine may expose
  these as options.
- "Open point" marks a place where the sheet contradicts itself, another
  sheet or an expansion rulebook. It states both readings and names the one
  this spec uses.
- Several sheets give no victory target. Where so, the target is stated as
  "not stated"; the interpretation then is to use the largest target among the
  components, plus any increment given for the group.
- Counts of terrain to remove or replace assume the standard component mix of
  the named scenario (see T-, S-, B-).

### X-0.2 Recurring vocabulary

| Term | Meaning |
|---|---|
| Path | In T&B, a movement link between hexes or around a hex. Wagons and barbarians use paths; knights in the barbarian attack scenario stand on paths. |
| Wagon (baggage train) | The T&B trade-scenario piece that walks between the three trade hexes, spending movement points (T-11.6). |
| Trade hexes | Castle, marble quarry, glassworks (T&B scenario, T-11.2). The 2025 book calls them commodity hexes. |
| Castle hex | The separate Barbarian Attack hex where knights are recruited (T-10.1). Distinct from the T&B castle. |
| Camel | Caravans scenario marker that boosts a road or settlement. The 2025 book calls it a wagon of a merchant train (T-9.4, T-9.5). |
| Fish / fishing ground / lake | Fishermen scenario items (T-7). |
| Gold | Currency of Rivers, Barbarian Attack and the T&B scenario (T-6). |
| Swamp | Rivers scenario hex at the end of a river (T-8.1). |
| Oasis | Caravans scenario center hex, no number token. The 2025 book calls it the watering hole (T-9.1). |
| Paired token | A hex carrying two number tokens (typically 2 and 12), producing when either is rolled. |
| Conquered hex | A hex held by barbarians in the barbarian attack scenario; its adjacent buildings stop producing. |

### X-0.3 Group summary

| Group | Sheets | Outcome |
|---|---|---|
| T&B x T&B | X-1 .. X-11 | 10 pairings playable (one with caveats), plus the all-in-one "Ultimate" blend |
| T&B x Seafarers | X-12 .. X-16 | General adjustments plus per-scenario verdicts; many Seafarers scenarios unsuitable |
| T&B x C&K | X-17 .. X-22 | All playable; one fan variant for two players |
| E&P x others | X-23 .. X-25 | Seafarers impossible; C&K and parts of T&B possible with changes |

### X-0.4 Names and cross-references

The sheets use the older (2020-era) names. This table maps them to the
current names and the sections of the other spec files.

| Sheet name | Current name | Spec |
|---|---|---|
| The Fishermen of Catan | Fishing on Catan | T-7 |
| The Rivers of Catan | Rivers of Catan | T-8 |
| The Caravans | Merchant Trains | T-9 |
| Barbarian Attack | Barbarian Attack | T-10 |
| Traders and Barbarians (scenario) | Traders & Barbarians | T-11 |
| T&B 5-6 player extension | Five and six players | T-12 |
| Catan for 2 | Catan for Two | T-4.4 |
| Harbormaster | Strongest Ports | T-4.2 |
| Poor Settler / Wealthiest Settler | Poor / Wealthiest Catanian | T-8.5 |
| Knightly Consecration (Barbarian Attack card) | Knighthood | T-10.4 |
| Treason (Barbarian Attack card) | same; not the C&K Treason, which is the old Deserter | T-10.4 |
| Heading for New Shores | same | S-8.1 |
| The Four Islands | same | S-8.2 |
| The Fog Island | The Fog Islands | S-8.3 |
| Through the Desert | same | S-8.4 |
| The Forgotten Tribe | same | S-9.1 |
| Cloth for Catan | same | S-9.3 |
| The Pirate Islands | same | S-9.4 |
| The Wonders of Catan | same | S-9.5 |
| New World | New World variant | S-9.6 |
| Alchemist, Inventor, Smith | Alchemy, Invention, Smithing | C-11.1 |
| Medicine, Mining, Irrigation, Road Building | same | C-11.1 |
| Bishop, Deserter, Diplomat | Taxation, Treason, Diplomacy | C-11.3 |
| Intrigue | same | C-11.3 |
| Merchant | same | C-11.2, C-12 |
| Aqueduct | science level 3 ability | C-2.3.1 |
| Metropolis | same | C-7.3 |
| E&P scenario 4 (fish and spice missions) | Spices for Catan | E-20 |
| E&P gold when nothing is produced | Gold compensation | E-5.2 |
| Fast Gold | same | E-6.3, E-14.4 |

### X-0.5 Edition baseline

Open point: the sheets were written against the older printings. Their
board edits name hexes by position, terrain and number on the old scenario
maps, and their stated victory targets assume the old component targets.
The 2025 maps in S-, T- and E- differ in places (for example the Barbarian
Attack token layout of T-10.1 and several Seafarers maps), so a sheet's
"replace the hills 12" may name a hex that the 2025 map does not have.
Reading A: apply the sheet to the old map it was written for. Reading B:
apply it to the 2025 map, matching by terrain and number where possible.
This spec records the sheet data as printed and picks reading A: an
implementation authors each modified board as data from the old map (or
from the sheet's own figure) rather than patching the 2025 map.

---

## Group A: T&B scenario with T&B scenario

### X-1 Barbarian Attack + Traders & Barbarians

**Combines:** barbarian attack scenario (T-10) and the trade-wagon scenario (T-11).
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
6. Rolling 7: no barbarian moves. After discards, the roller may take one
   card from the hand of any player they choose.
7. Rolling 2 or 12: no re-roll (the T&B re-roll rule is off).

### X-2 Caravans + Barbarian Attack

**Combines:** caravans scenario (T-9) and barbarian attack scenario (T-10).
**Verdict:** playable, no rule changes.
**VP target:** not stated.

- The caravan has only two usable camel start hexes (the third leads to sea).
  Caravan resources are the same ones used for knights, so players trade off.
- Camel points on the far side of the board offset the knight-access
  advantage of the castle side.
- Barbarians never block camel placement.

### X-3 Caravans + Traders & Barbarians

**Combines:** caravans scenario (T-9) and trade-wagon scenario (T-11).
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

**Combines:** fishermen scenario (T-7) and barbarian attack scenario (T-10).
**Verdict:** playable. **VP target:** not stated.

1. The lake is not used.
2. The "pay 2 fish to remove the Robber" option does not exist (no Robber).
   Instead, 2 fish let you move one of your knights up to 5 hexes.
   Interpretation: knights move edge to edge (T-10.5), so "5 hexes" is read
   as 5 edges, the same reach that 1 wheat buys for one knight.
3. No road may be built beside a coastal hex held by barbarians, even if fish
   are offered.
4. Fishing grounds beside a conquered hex are treated like harbors in the
   same situation (same usability rules as harbors).

### X-5 Fishermen + Caravans

**Combines:** fishermen scenario (T-7) and caravans scenario (T-9).
**Verdict:** playable. **VP target:** 12, checked during the owner's own turn.

- The lake replaces a forest hex and is placed adjacent to the oasis.
- The lake takes no number token (it fishes on its own fixed numbers, T-7.1),
  so one token is spare: token 12 goes onto the hex that carries token 2.
  That hex produces on either number.

### X-6 Fishermen + Rivers

**Combines:** fishermen scenario (T-7) and rivers scenario (T-8).
**Verdict:** playable. **VP target:** not stated.

- No lake.
- 6 fish buy a bridge.

### X-7 Fishermen + Traders & Barbarians

**Combines:** fishermen scenario (T-7) and trade-wagon scenario (T-11).
**Verdict:** playable. **VP target:** not stated.

- No lake.
- No Robber, so the "2 fish to chase the Robber" option is replaced: 2 fish
  may stand in for the wheat that buys a further 2-hex wagon step.

### X-8 Rivers + Barbarian Attack

**Combines:** rivers scenario (T-8) and barbarian attack scenario (T-10).
**Verdict:** playable; slightly easier to resist barbarians since an extra
coastal hex (the swamp) is safe and has no token.
**VP target:** not stated.

**Board.**

- Remove 2 mountains, 2 hills, 2 pasture, 1 desert.
- 4-hex river starts at the Barbarian Attack castle hex and crosses the
  island, ending at the opposite coast. The 3-hex river runs alongside it
  along the east coast. The swamp with the estuary sits on the hex that has
  token 2 in the barbarian attack layout (the sheet points to an illustration
  in the rulebook; layout data not recoverable from text).
- Open point: the sheet does not say which river's swamp takes the token-2
  position. Reading A: the 4-hex river's, since the sentence follows its
  description, which puts that estuary opposite the castle. Reading
  B: the 3-hex river's, since on the 2025 map (T-10.1) the 2 hex sits at the
  lower right, on the east coast, near the castle rather than opposite it.
  This spec picks reading B. It fits the hex count and the numbers exactly: the
  long river ends in a swamp where the desert was, opposite the castle, the
  short one runs down the east coast to the 2, and every hex without a swamp
  keeps its token. With reading A the swamp opposite the castle would have to
  hold the 2, which lies elsewhere.
- Token 2 is moved to the hex holding 12. That hex produces on either number,
  and receives a barbarian on either number.

**Rules.**

1. The "Poor Settler" negative VP tile is not used. Reason given: gold
   gained by knight losses would unpredictably shift gold standings.
2. Otherwise unchanged.

### X-9 Rivers + Caravans

**Combines:** rivers scenario (T-8) and caravans scenario (T-9).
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

**Combines:** rivers scenario (T-8) and trade-wagon scenario (T-11).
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

**Combines:** fishermen, rivers, caravans, barbarian attack, trade-wagon
(T-7 to T-11). Fan-made blend credited on the sheet; included here as an official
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
  use only the fishermen pieces (the second lake and the extra fishing
  grounds) and the extra river tile (3 hexes: mountains, pasture, pasture;
  T-12.2).
- Tokens: use all 28 tokens of the 5-6 set, laid by the same spiral rule,
  but with the tokens lettered R and K trading places in the letter sequence.
- A fixed layout is offered as a less random alternative; the sheet gives it
  only as a picture, and which hex is which cannot be read reliably. With the
  fixed layout the sheet swaps the tokens R and N instead.
- Open point: the sheet names two different swaps (R and K for the dice-built
  boards, R and N for the fixed board). Reading A: each applies to its own
  board, as printed. Reading B: one of them is a misprint. This spec picks
  reading A.

**Board assembly by dice.** A regular die and a colored die (green, purple
or orange) select one of 18 pre-arranged partial boards per size; remaining
positions are filled randomly from the remaining hexes, castle-type hexes kept
adjacent.

| Size | Frame positions | Pre-placed per board | Left empty | Frame rows (top to bottom) |
|---|---|---|---|---|
| 3-4 players | 27 | 14 | 13 | 3, 4, 5, 6, 5, 4 |
| 5-6 players | 37 | 17 | 20 | 4, 5, 6, 7, 6, 5, 4 |

Pre-placed set, 3-4 players: 2 castle-type, 2 quarry/glassworks-type, 1 lake,
1 watering hole, 1 desert, 2 mountains, 2 hills, 1 pasture, 2 swamp (river
hexes). Pre-placed set, 5-6 players: 2 castle-type, 2 quarry/glassworks-type,
2 lakes, 1 watering hole, 3 mountains, 2 hills, 3 pasture, 2 swamps, no
desert.

Count check (derived, not printed). 3-4: the 19 base hexes minus the 5
removed leave 14; adding 7 river hexes, the lake, the oasis, the Barbarian
Attack castle and the 3 trade hexes gives 27. Producing hexes are those 27
minus 2 swamps, desert, lake, oasis, castle and the 3 trade hexes: 18, one
per token. 5-6: the 30 base hexes minus the 10 removed leave 20; adding 10
river hexes, 2 lakes, the oasis, the castle and the 3 trade hexes gives 37,
of which 28 produce, one per token. So the trade hexes take no token, and the
two corner hexes read as "quarry/glassworks" are the quarry and the
glassworks, not fishermen hexes (fishing grounds sit on the frame, not among
the land hexes). The watering hole is the oasis.

Pre-placed boards. Each cell is one code; rows run top to bottom, separated
by spaces, hexes left to right. Codes: `.` empty (fill randomly), `C`
Barbarian Attack castle, `K` T&B castle, `Q` quarry or glassworks (not told
apart on the sheet), `L` lake, `O` oasis, `D` desert, `m` `h` `p` `s` river
hexes (mountains, hills, pasture, swamp). Read from small art on the sheet:
the T&B castle, the quarry/glassworks pair and the oasis identities are
uncertain and should be checked against the physical sheet.

3-4 players (rows of 3, 4, 5, 6, 5, 4):

| Die | Color | Board |
|---|---|---|
| 1 | green | `K.. sC.. h..Ds mL.OpQ ...h. Q.m.` |
| 1 | purple | `Kmm DChh ..Ops ....sQ ...L. Q...` |
| 1 | orange | `K.m .CDh m.O.s .h...Q .p.L. Qs..` |
| 2 | green | `K.. .CD. m.mhs .hO..Q .p.L. Qs..` |
| 2 | purple | `K.. C.D. .shms .L.OpQ ...h. Q.m.` |
| 2 | orange | `K.. sC.. .hODs ..m.pQ ..Lh. Q.m.` |
| 3 | green | `K.. sCD. mhO.. .hm..Q .p.L. Qs..` |
| 3 | purple | `K.. .C.. ..ODs .L.mpQ ..hh. Qsm.` |
| 3 | orange | `K.m C.h. mDs.. .hOL.Q .p... Qs..` |
| 4 | green | `K.. CD.. ..O.. mhps.Q ...L. Qshm` |
| 4 | purple | `K.m CsLh .p..s .h.O.Q m..D. Q...` |
| 4 | orange | `K.. C... ..OD. .L...Q .sphm Qshm` |
| 5 | green | `K.. CD.. ..mhs .L.O.Q .sphm Q...` |
| 5 | purple | `Km. .Ch. ...pD ..OmsQ ..hL. Qs..` |
| 5 | orange | `K.. .C.m m..hD .hOs.Q .p.L. Qs..` |
| 6 | green | `K.. C... mhps. ..O.LQ .mhs. QD..` |
| 6 | purple | `K.. .C.. m.LsD .hO.hQ .p..m Qs..` |
| 6 | orange | `K.. Cm.. .hO.s .s..pQ .LDh. Q.m.` |

5-6 players (rows of 4, 5, 6, 7, 6, 5, 4; this frame is smaller than the one
of the fixed board):

| Die | Color | Board |
|---|---|---|
| 1 | green | `...Q ..... ..ppm. Q.LO.L. shm... .mhps ..CK` |
| 1 | purple | `m..Q p.... p..... QL.O... s..L.. hmhps m.CK` |
| 1 | orange | `..pQ .Lp.. ..m... Q..O.L. shm... .mhps ..CK` |
| 2 | green | `m.sQ p.h.. p.m... QL.O.L. ...... .mhps ..CK` |
| 2 | purple | `mhsQ .L... ..ppm. Q.LO... ...... .mhps ..CK` |
| 2 | orange | `mppQ ..... ...... Q..O... sL..L. hmhps m.CK` |
| 3 | green | `..sQ .mh.. .hm... QpmO... s.p... .LpL. ..CK` |
| 3 | purple | `mhsQ .m... .h..L. Qp.O.p. s...p. .L.m. ..CK` |
| 3 | orange | `mppQ .m... .h.... Qp.OmL. s...h. .L..s ..CK` |
| 4 | green | `...Q .mLp. .h..p. Qp.Omm. s...h. .L..s ..CK` |
| 4 | purple | `...Q .mmpp .hL... Qp.O..m s....h .L..s ..CK` |
| 4 | orange | `..pQ .mp.. .hm.L. Qp.O..m s....h .L..s ..CK` |
| 5 | green | `..sQ .L.p. ....h. Q.LOmm. ..p.h. .p..s m.CK` |
| 5 | purple | `..sQ ...p. .L..h. Q..O.mm ....Lh .mpps ..CK` |
| 5 | orange | `..sQ ...p. ...Lh. Q..Omm. shm.p. ...Lp ..CK` |
| 6 | green | `..sQ ...p. ....h. Q..OLm. shmppm ..L.. ..CK` |
| 6 | purple | `..sQ .L.p. ....h. Q..O.m. s...L. hmpp. m.CK` |
| 6 | orange | `..sQ .L.p. ....h. Q..O.mm s...Lp h...p m.CK` |

Every 3-4 board holds 14 pre-placed hexes and every 5-6 board 17, matching
the sets above.

---

## Group B: T&B scenario with Seafarers scenario

### X-12 T&B (trade-wagon) + Seafarers

**Combines:** trade-wagon scenario (T-11) with Seafarers scenarios (S-8, S-9).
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

**Combines:** fishermen scenario (T-7) with Seafarers scenarios (S-8, S-9).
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
| The Forgotten Tribe | Playable. Swap the fields hex numbered 12 for the lake. Fishing grounds on main-island coast, free. Their positions affect later harbor placement. 2 fish may take the Robber off the board even though the scenario rule (robber only on numbered hexes, S-9.1) would forbid it. A Robber moved the ordinary way (a 7 or a Knight) stays on the main island, and one that was off the board comes back onto the main island. |
| Cloth for Catan | Playable. No lake. 3 fishing grounds on each of the two main islands. 2 fish may remove the Pirate only when ordinary Robber-move conditions would be met. |
| The Pirate Islands | Not suitable (fixed starting settlements and limited coast on the east island). |
| The Wonders of Catan | Playable. No lake. Fishing grounds on main and small island coasts, free. The "Old Boot" holder still wins on completing the wonder, but needs 11 VP and a higher wonder level than every rival. |
| New World | Playable. No lake. Place fishing grounds after the harbor chips, using the same procedure. |

### X-14 Caravans + Seafarers

**Combines:** caravans scenario (T-9) with Seafarers scenarios (S-8, S-9).
**VP target:** scenario target + 2.

**General rules.**

1. Camels are generalized trade routes: they may go beside roads, ships, land
   routes and sea routes alike.
2. A ship counts as a road for camel purposes, and the sheet says it counts
   double for Longest Road.
   Open point: reading A: a ship with a camel beside it counts as 2 edges, as
   a road with a camel does (T-9.5). Reading B: every ship counts as 2 edges,
   camel or not. The sheet's sentence follows the camel-placement rule, and
   reading B would reward ships over roads for no stated reason, so this spec
   picks reading A.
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

**Combines:** rivers scenario (T-8) with Seafarers scenarios (S-8, S-9).
**VP target:** unchanged. Needs a large land mass, otherwise gold access is
unequal.

**General rules.**

1. Building a ship at the river earns 1 gold (like a road). Moving a ship
   away from a river site costs 1 gold.
2. No ship may be built at a river mouth; those two sites are for bridges.
   (Open point: the publisher's FAQ allows ships there. This spec follows the
   combination sheet.)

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

**Combines:** barbarian attack scenario (T-10) with Seafarers scenarios (S-8,
S-9).
**Premise:** needs a continuous land mass whose coastal hexes carry distinct
numbers. Scenarios lacking that cannot be combined.
**VP target:** unchanged unless noted. The sheet warns that splitting effort
between defense and expansion makes the extra VP harder to earn.

**General rules.**

1. Ships may be built on edges of conquered hexes (unlike roads).
2. A ship route may be extended only if one of your ships touches an
   unconquered settlement of yours. A route starting at a conquered
   settlement, or cut off from an unconquered own settlement, cannot grow or
   be changed. A conquered settlement between roads and ships interrupts Longest
   Route, but the pieces beside it do not become open (FAQ).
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
- The four development cards that the scenario lays on the board as
  pickups (S-9.1) are taken from the Barbarian Attack deck. A player whose
  ship reaches one reveals it and resolves it at once (Barbarian Attack cards
  are always played on arrival, T-10.4).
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

- Open point: the sheet calls the new main-island hex a "fortress hex", the
  same word it uses for the pirate fortresses on the western islands. Reading
  A: it is the Barbarian Attack castle hex (knights must be recruited
  somewhere on the main island, and the hex takes no token, like the castle).
  Reading B: it is an extra pirate fortress. Nothing in the sheet gives it any
  fortress rules, so this spec picks reading A.
- The terrain and token edits fit the 2025 main island (S-9.4) exactly: the
  pasture 12 is the third hex of row 4, the forest 5 at the east end of row 3
  becomes pasture, and the 17 tokens are the same set, with 12 joining 2 on one hex.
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

- Setup: rebuild the center of the main island. The row whose west end is
  the mountains 12 becomes, west to east: hills 11, fields 6, fields 10,
  mountains 6, pasture 3, forest 9 (six hexes, so the mountains 12 leaves the
  board). The row whose west end is the mountains 3 becomes: mountains 3,
  fields 4, castle hex, pasture 5, hills 4. The freed token 12 goes on the
  pasture hex that bears 2. Checked against the 2025 map (S-9.5 rows 3 and 4):
  the edit swaps one mountains hex for the castle and reuses the same eleven
  tokens, so it applies to that map as printed.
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

**Combines:** trade-wagon scenario (T-11) with Cities & Knights (C-).
**Verdict:** playable. **VP target:** 15.

**Setup.**

- Standard T&B setup, but remove the desert, 1 pasture and 1 forest first.
- T&B development cards are not used. No Robber, no Longest Road.
- All other T&B and C&K components are set up normally.

**Rules.**

1. Both sets of rules apply except where noted. (Open point: the sheet's
   sentence names "Cities & Knights" and "Barbarian Attack" as the rule sets
   that keep applying, although Barbarian Attack is not part of this pairing.
   Reading A: a slip for the T&B scenario, which the rest of the sheet uses.
   Reading B: Barbarian Attack rules apply too. This spec picks reading A.)
   Two kinds of barbarians exist:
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
5. Alchemist (Alchemy, C-11.1): may fix the production roll before the turn
   only; it cannot fix the roll used to drive off barbarians.
6. A wagon may drive off barbarians from the start, before the fleet's first
   attack (FAQ).
7. When a 2 or a 12 is rolled again (T-11.4), only the two production dice are;
   the event die stands (FAQ).
8. Diplomacy may remove an open road with a barbarian on it (FAQ). The barbarian
   stays.

### X-18 Barbarian Attack + Cities & Knights

**Combines:** barbarian attack scenario (T-10) with Cities & Knights (C-).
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
   A knight cannot both move more than 3 paths and displace. The displaced
   knight's owner puts it on the nearest free path (FAQ).
10. Battle: each active knight contributes its strength; participating
    deactivates it. To win, total committed strength must exceed the number of
    barbarians. (Open point: the sheet compares against the barbarians "on the
    game area". Reading A: the barbarians on the hex being fought, as in
    Barbarian Attack's per-hex expulsion (T-10.5). Reading B: every barbarian
    on the board. This spec picks reading A; reading B would make most battles
    unwinnable once barbarians spread.)
11. Prisoners are shared as in barbarian attack; an odd leftover prisoner goes
    to the player who contributed the most strength.
12. Losses after victory: roll for the casualty type. Basic knight: removed.
    Strong knight: demoted to basic if one is available, else removed. Mighty
    knight: demoted to strong, else to basic, else removed. Compensation is 3
    gold regardless of outcome.
13. Every 3 prisoners score 1 VP. The 36 barbarian pieces are not a cap; if they
    run out, swap 3 barbarians for a "Savior of Catan" card, or track VP with
    T&B trade tokens. (Open point: the 2025 Barbarian Attack scores 1 VP per
    2 prisoners, T-10.5. Reading A: 3 is this combination's own rate. Reading
    B: 3 restates the old scenario rate and the current rate of 2 applies.
    This spec picks reading A, as the sheet states it as a scoring rule.)
14. Progress cards (2025 names and ids in brackets):
    - Inventor [Invention, C-11.1]: exchange only 2 of the 5 black number
      tokens at the center.
    - Bishop [Taxation, C-11.3]: pick a hex and draw from each player with an
      unconquered building touching it.
    - Intrigue [C-11.3]: remove any one barbarian and keep it as a prisoner.
    - Deserter [Treason, C-11.3]: the replacement knight stands where the
      deserted one stood.
    - Diplomat [Diplomacy, C-11.3.1]: may remove an open road with a knight on
      it (FAQ); the knight stays.
    - Merchant [C-12]: if the merchant's terrain hex is conquered, the
      merchant is lost.

### X-19 Caravans + Cities & Knights

**Combines:** caravans scenario (T-9) with Cities & Knights (C-).
**Verdict:** playable. **VP target:** 15.

- Camel placement is bid with brick and wood instead of wool and wheat
  (T-9.3 bids wool and wheat), to spread the demand across resources. The
  sheet words this as the "nomads" collecting brick and wood;
  interpretation: the nomads are the bidding for camel placement, the only
  place the caravans scenario consumes wool and wheat.

### X-20 Fishermen + Cities & Knights

**Combines:** fishermen scenario (T-7) with Cities & Knights (C-).
**Verdict:** playable. **VP target:** not stated.

**Fish uses (changed or added).**

| Spend | Effect |
|---|---|
| 3 fish | Draw one card at random (resource or commodity) from one opponent |
| 4 fish | Take one resource of your choice from the supply; a commodity cannot be taken |
| 7 fish | Take any one progress card of your choice (in place of the development card of T-7.5) |

**Classification.** Fish are neither resources nor commodities. Progress
cards that act on resources or commodities, yellow ones especially, never
touch fish. An aqueduct owner who receives only fish on a production roll
still gets one resource of their choice.

The 3 and 4 fish actions are the ordinary fishing actions of T-7.5 (steal a
random card from an opponent; take a resource from the supply), clarified for
commodities: the steal may hit a commodity, the supply pick may not.
Interpretation: the 7 fish card is chosen from any of the three progress
decks.
The 3 fish steal is open from the first turn, before the fleet's first attack
(FAQ).

### X-21 Rivers + Cities & Knights

**Combines:** rivers scenario (T-8) with Cities & Knights (C-).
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
6. Diplomat (Diplomacy, C-11.3.1): cannot remove, move or place bridges. Removing a road at the
   river, own or foreign, costs 1 gold. Taking one of your own non-river
   roads and placing it at the river counts as new building and earns 1 gold.
   Consequently, relocating a river road to another river spot is free
   (the gold is repaid).
7. Intrigue (C-11.3): also usable when one of your bridges touches the intersection of
   the knight to be driven off.

### X-22 Catan for Two + Cities & Knights (fan variant)

**Combines:** the two-player variant with trade tokens (T-4.4) with Cities &
Knights (C-).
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

**Progress cards** (sheet names; X-0.4 gives the 2025 names).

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
- **H Progress cards** (sheet names; X-0.4 gives the 2025 names).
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
  metropolis, Defender of Catan). The sheet frames this as a recommendation
  and works the example for scenario 4 as 22 VP.
  Open point: the 2025 scenario 4 (Spices for Catan, E-20) has a target of 15,
  so the formula gives 20, not 22; the sheet's 22 matches an older target of
  17. Reading A: use the formula with the current target (20). Reading B: use
  the printed 22. This spec picks reading A, since the sheet gives the
  formula as the rule and the 22 only as its worked result.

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
  The sheet's figure shows the island's tokens in seven rows of two (three
  in row 4), top to bottom: 11 9 / 3 8 / 4 10 / 6 12 8 / 2 4 / 11 6 / 3 5,
  with the 6 of row 4 at the frame. Arrow positions: above row
  1, between its two hexes; upper left of the row 1 "11"; upper left of the
  row 3 "4"; lower left of the row 5 "2"; lower left of the row 7 "3"; below
  row 7, between its two hexes. Each ground touches three corners. These are the
  older start island; the 2025 maps (E-17, E-18) differ in a few tokens and
  terrains (X-0.5), but the "12" in the middle of row 4 and the "11" and "5"
  positions used below are the same.
- Optional lake: place it on the marked "12" position, and remove a mountains
  hex from the start-island pool. (On the 2025 fixed maps that position is
  the mountains 12.)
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

The engine (`server/engine/`) plays the pairs of Traders & Barbarians scenarios
(`pairs.go`), for up to 4 players, and all five together (`ultimate.go`), for
up to 6. The option is `scenarios`, with the ids in any order:

| Pair | Points |
|---|---|
| X-1 Barbarian Attack + Traders & Barbarians | 14 |
| X-2 Caravans + Barbarian Attack | 12 |
| X-3 Caravans + Traders & Barbarians | 15 |
| X-4 Fishermen + Barbarian Attack | 12 |
| X-5 Fishermen + Caravans | 12 |
| X-6 Fishermen + Rivers | 10 |
| X-7 Fishermen + Traders & Barbarians | 13 |
| X-8 Rivers + Barbarian Attack | 12 |
| X-9 Rivers + Caravans | 12 |
| X-10 Rivers + Traders & Barbarians | 13 |
| X-11 all five, 3-6 players | 15 |

And these with Cities & Knights, for 3-6 players:

| Combination | Options | Points |
|---|---|---|
| Seafarers (C-15) | `cities`, `sea` any map | the map's and 2 more |
| Traders & Barbarians (X-17) | `cities`, `scenarios` `commerce` | 15 |
| Barbarian Attack (X-18) | `cities`, `scenarios` `barbarians` | 13 |
| Caravans (X-19) | `cities`, `scenarios` `trains` | 15 |
| Fishermen (X-20) | `cities`, `scenarios` `fishing` | 13 |
| Rivers (X-21) | `cities`, `scenarios` `rivers` | 13 |
| Catan for Two (X-22), 2 players | `cities`, `duel` | 13 |
| Explorers & Pirates (X-24), 2-6 players, `land_ho` 2-4 | `cities`, `scenarios` any one of its five | the scenario's and 5 more: `land_ho` 13, `pirate_lairs` 17, `fish_for_catan` 20, `spices_for_catan` 20, `explorers_and_pirates` 22 |

And these with Seafarers, for 2-6 players (`commerce_sea.go`, `fishing_sea.go`,
`trains_sea.go`, `rivers_sea.go`, `siege_sea.go`):

| Combination | Options | Points |
|---|---|---|
| Traders & Barbarians (X-12) | `scenarios` `commerce`, `sea` `islets`, `divide` or `open` | the map's and 3 more |
| Fishermen (X-13) | `scenarios` `fishing`, `sea` any map but `corsairs` | the map's |
| Caravans (X-14) | `scenarios` `trains`, `sea` `islets`, `archipelago`, `divide`, `castaways` or `open` | the map's and 2 more |
| Rivers (X-15) | `scenarios` `rivers`, `sea` `islets`, `mist`, `divide`, `castaways` or `open` | the map's |
| Barbarian Attack (X-16) | `scenarios` `barbarians`, `sea` `islets`, `mist`, `divide`, `castaways`, `corsairs` or `works` | the map's, and 2 more on `corsairs` and `works` |

And Fishermen with Explorers & Pirates (X-25.1, `explorers_fishing.go`), for 2-4
players: `scenarios` `fishing` and any one of the five, to the scenario's own
points. The event deck (X-25 b) goes with those five as well, with or without
Fishermen.

That is every combination the sheets allow. Not built: Rivers and Caravans with
Explorers & Pirates (X-25.2, X-25.3), which the sheet advises against, and what
it rules out (X-23 and the rest of X-25). `combinations.go` has the one
list of what does not go together (`clashes`), the scenarios that can be played
together (`ScenarioSets`) and the choice of board (`newBoard`). `Clash` gives the
reason when a game is created, and `Normalize` drops what clashes. The form on
the Games screen (`static/js/games.js`) reads the same list from
`GET /api/games/setup` and greys those choices out. `SeaScenarios` has the sea
maps each scenario goes with.

Readings (interpretation where the sheets are silent):

- X-1 to X-10: where a sheet gives no target, the pair is played to the higher
  of its two scenarios' own. The sheets have no board for five or six, so
  neither have the pairs. Nor do they go with Cities & Knights, Catan for Two,
  a sea map or the beginner board. The event deck, harbor masters and Friendly
  Robber work as with one scenario.
- X-1: every barbarian is counted on its hex (`Siege.Camps`) and has an entry
  with the path it stands beside (`Commerce.Raiders`, -1 in the middle, and its
  hex in `Commerce.Homes`). The player whose building, card or wagon brought it
  picks the path (choice `post`).
- X-1: a barbarian the wagon drives off goes to any hex with a number and room,
  its own included (choice `push`), then beside a path. It may not go to the
  quarry or the castle, which have no number. The hexes Treason and Capture
  can name are the same ones.
- X-1: Capture and Treason take from a hex the barbarian on the player's own
  road first, then one beside another path, then one in the middle.
- X-1: players start with the 5 gold of T-11. Knights and wagon move at the end
  of the turn in any order.
- X-2: the oasis is on the coast, where the desert was. That gives the two
  start sides the sheet speaks of.
- X-4: the knight that 2 fish move may be one that has marched or will march
  this turn. It can move at any time in the owner's turn, after marching began
  too, but not onto a castle side. A card bought with fish is played at once, as
  that scenario's cards are.
- X-4: a conquered building catches no fish. That is how a harbor is treated.
- X-6: the bridge bought with fish pays its 3 gold, and a road bought with fish
  on a river hex its 1.
- X-7: the fish and the grain share the one boost a turn. One fishing ground
  lies a hex over from its usual place, clear of the quarry's closed coast.
- X-8: the swamp on the old 2 is not attacked. The hex with the 12 starts with
  one barbarian and gets one on a 2 or a 12.
- X-11: the harbor masters award (option `ports`) is always on and its points
  count toward the 15, which takes no extra point for it. Not with Cities &
  Knights, Catan for Two, a sea map or the beginner board. With two seats it
  is played as with three.
- X-11, boards: one of the sheet's 18 for the number of seats, picked at
  random. The river strips are found among its river letters. A red number
  next to another is avoided by the choice of start corner and direction; on
  two of the 5-6 boards one such pair cannot be avoided. The fixed 5-6 board is
  not offered, since the sheet has it only as a picture, so only the R and K
  swap is used.
- X-11, 5-6 numbers: the values of the lettered tokens are the ones B-12 says
  are missing, so their order in `ultimateLarge` is **unverified**. The set of
  28 numbers is right; only the order along the ring may differ from the
  printed one. Check it against the token backs.
- X-11: barbarians land only on coastal hexes with a number. A landing roll
  that matches none lands nothing (log `landing_missed`), and is not rolled
  again. A landed barbarian's path is picked as in X-1.
- X-11: the Robber starts on the desert, or off the island on the 5-6 boards,
  which have none. After a 7 it may go to a fishing ground (`Board.Berth`, move
  field `ground`): the ground then pays no fish, and a player with a building
  there may be robbed. A wagon beside its hex may try to drive it off like a
  barbarian (`drive_off` with edge -1) to a hex that makes neither cards nor
  fish. That robs nobody.
- X-11: fish buy what they do in T-7, the 2 fish for the Robber included. There
  is no knight move (X-4) and no wagon boost (X-7) for them.
- X-11: both the Wealthiest Settler and the Poor Settlers count (T-8). X-10
  drops the second, but this sheet does not say so.
- X-11: a camel takes 1 off what its path costs a wagon, which can make a side
  with a player's own road free.
- X-11: a barbarian the wagon pushes goes to another free side of its hex, or
  to the middle when there is none (log `raider_inland`).
- X-11: one grain lets every knight of the player go up to 5 sides for the rest
  of that turn (`Siege.Spurred`).
- X-11: when a camel was earned, the first `end_turn` ends the action phase and
  holds the vote; then knights, then the wagon, and a second `end_turn` ends the
  turn. Once the wagon has set out no knight moves, and it cannot set out while
  a knight is still on the castle.
- X-10: a barbarian may stand on a bridge site. The 3 points to cross a river
  replace the 2 of a side with no road.
- X-22: a neutral knight has the number of its color after the players' seats (2
  or 3) in `board.vertices.knight.seat`. Recruiting asks the player to place one
  (choice `neutral_post`); with no free corner or no basic knight in stock it
  asks for a neutral road.
- X-22: any promotion of a player's knight, to strong or to mighty, raises one
  basic neutral knight to strong (choice `neutral_promotion`).
- X-22: the player who drives a neutral knight off picks where it goes (choice
  `neutral_retreat`). Of equally weak neutral knights, the player of Treason
  picks the one that leaves (`neutral_desertion`).
- X-22: taking one's own knight off for tokens is the sheet's form of handing in
  a played knight (T-4.4), so it is done once a turn at most (`cash_knight` with
  `vertex`).
- X-22: the second roll matches the first when the sums do. The Robber cannot
  be sent home before the first attack, while it is off the island. Diplomacy
  may also take up a neutral color's open road.
- X-24: the sheet's worked 22 is what the formula gives for
  `explorers_and_pirates`, with its target of 17; `spices_for_catan` is played
  to 20.
- X-24: in `land_ho` the settlement every player starts with is a city. In the
  others the settlement of the second setup round is.
- X-24: a 7 moves a pirate ship from the start, before the first attack too.
  No Robber ever lands.
- X-24: Medicine for a harbor settlement is `play_card` with `answer` `harbor`.
  Taxation takes a card, or a gold from a player with none, from everybody with
  a ship beside the pirate. `land_ho` has no pirate ships: there Taxation draws a
  card from everybody with a building beside a hex, once the barbarians have
  attacked, as on `corsairs`.
- X-24: the Merchant stands on no gold field or spice farm, which make no
  resource.
- X-25: the lake is always there. It lies on the mountains 12, so no terrain has
  to leave a pool.
- X-25: a player's starting settlement beside a ground or the lake draws its
  fish token, as the second settlement does in T-7.
- X-25: there is no Robber to send off and no card to buy, so 2 fish pay the
  pirate for all the player's ships until the end of the turn (`spend_fish`
  `pass`) and 7 give a ship that has moved its movement points back, once a ship
  a turn (`sail`). Both can be bought after ships have moved.
- X-25: the sheets have no grounds for the 5-6 maps, so with Fishermen there are
  at most four players. Three expansions do not go together: no Cities & Knights
  beside the pair.
- X-25 b: a 7 of the event deck stays a 7. Every other card is only its number
  (event `fair`).
- C-15: the rulebooks have no rules for single Seafarers scenarios. The points
  below that name a sea map (S-13) are ours; a map not named needs nothing
  beyond C-15.
- C-15, `corsairs` and `works`: the 2 points go on the number. The stronghold
  and the highest or finished work are still needed, and what a work asks for
  is unchanged.
- C-15: Diplomacy cannot remove a ship the map holds in place: one in a corsair
  line or in a link to a village.
- C-15, `castaways`: a card found on a shore is a progress card, and its finder
  picks the track it is drawn from.
- C-15, `weavers`: the city is the building placed in the third setup round. A
  knight can drive the pirate off only once its owner trades with a village,
  like any other move of it. A rival's knight on the way does not undo a link
  to a village. Village cloth is not a card, so a roll that pays only cloth
  still gives the level 3 science card.
- C-15, `corsairs`: there are no knight cards to arm ships. Each level of a
  seat's active knights arms one ship of its line, from home outward, wherever
  the knights stand. An assault does not put them to sleep; the barbarians'
  landing does, and the ships are plain again until they are woken.
- C-15, `corsairs`: the fleet sails in with the first barbarian attack, unless
  every stronghold is free by then. Until then a 7 robs nobody. Taxation may be
  played from then on; it moves nothing and draws a card from every rival with
  a building at the chosen hex.
- C-15, `corsairs`: no knight stands on a stronghold that has not been won. A
  knight left without a route when ships sink goes back to the supply.
- X-12: the maps are `islets` for Heading for New Shores, `divide` for Through the
  Desert and `open` for New World. Like X-13, never with Cities & Knights as
  well, and a sea map takes one scenario only.
- X-12: everything in T-11 that the sheet does not change stays: the second
  starting building is a city, 5 gold at the start, the 25 cards, no Longest
  Route. A 2 or a 12 is rolled again only when no hex on the board has it.
- X-12: a side along the coast costs a wagon the same as one at sea or inland. A
  closed side takes no ship, as it takes no road (rule 3). The closed sides of
  a commodity hex stay closed on every map.
- X-12: the target can come to 18 with the harbor masters award, so 18 is the
  most a game can be played to.
- X-12, `islets`: the main island is the one of T-11.1, barbarians included, or
  of T-12.7 with five or six seats. The small islands have their usual numbers,
  2 and 12 among them.
- X-12.1, `divide`: the board is dealt anew each game, as for this map without
  the scenario, so the sheet's fixed hexes and tokens are a pattern and not a
  list. The main island is 2 hexes bigger (7 with five or six seats), the
  commodity hexes replace some of its hexes, spread as evenly as its coast
  allows, and the other tokens keep the sheet's proportions: for its 12
  hexes they are the same ones. One hex has both the 2 and the 12.
- X-12.2, `open`: the block has 48 hexes, sides of 4 and 5 by turns, which is the
  sheet's 50 less 2. About six in ten are land.
- X-12, five and six seats: the sheets say nothing. `divide` and `open` use the
  seven commodity hexes of T-12.7, with quarries and glassworks by turns round
  the palace; the block of `open` then has 61 hexes, sides of 5.
- X-12, `divide` and `open`: a barbarian starts about halfway between each two
  commodity hexes (every other one of the six with five or six seats).
- X-13: never with Cities & Knights as well. The sheets join two expansions.
- X-13: five and six players use the 8 grounds and 43 tokens of T-12 on the
  map's own larger board, with one lake where the map has one.
- X-13, `islets`: the lake takes the place of the desert, or of the hex with the
  2 on a map without one. The bandit starts off the board when its desert became
  the lake.
- X-13: a ground fills its sea hex: it takes no harbor there, those placed
  during play in `castaways` included, and the pirate does not start on one. The
  pirate may be moved to one later, which does not stop the fishing.
- X-13, `divide` and `works`: about a third of the grounds lie off islands other
  than the main one. `mist` and `weavers` give each of their two big islands
  half.
- X-13, `archipelago`: the two smallest islands have 4 and 8, and 6 and 10. The
  others have a 5 or a 9 each.
- X-13, `mist`: finding the lake pays one token to whoever turned it over, under
  the limit of T-7, and takes no number disc.
- X-13, `weavers`: 2 fish send the pirate away only for a player who trades with
  a village, as for any other move of it.
- X-13: a ship bought with fish can be bought before the roll, like a road, and
  counts as built that turn, so it does not move again in it.
- X-14: the maps are the five the sheet calls playable: `islets` for Heading for
  New Shores, `archipelago` for The Four Islands, `divide` for Through the
  Desert, `castaways` for The Forgotten Tribe and `open` for New World. The ones
  it only advises against are left out too. Never with Cities & Knights as well.
- X-14: the boards are dealt anew each game, so the sheet's fixed hexes are a
  pattern and not a list. The oasis takes the place of a desert if there is one,
  or else of a fields hex and the 2, which joins the 12 on one hex. The sheet's
  own words for `castaways` move the 12 to the 2, which comes to the same.
- X-14: on `islets`, `divide` and `castaways` the oasis is the hex nearest the
  middle of the main island with land all round it; on `archipelago` and `open`
  the land hex nearest the middle of all the land. That stands for the move of
  X-14.1, whose swap of a hills hex and harbor has no counterpart here.
- X-14: five and six players use the two oases and 33 wagons of T-12.5, in the
  two halves of the main island or of the land, at least 3 hexes apart.
- X-14: the bandit starts off the board (T-9.1), but on `divide` on its desert and
  on `castaways` on the oasis. The pirate starts off the board on `archipelago`
  (X-14.1) and, as always, on `open`.
- X-14: wagons may go on any side of the board, those along its outer rim
  included, and on no bridge site or fog, as these maps have neither.
- X-14, `castaways`: an oasis has no number, but a settlement may be built beside
  it, unlike beside the bare hexes of that map.
- X-15: the maps are the five the sheet calls playable: `islets` for Heading for
  New Shores, `mist` for The Fog Island, `divide` for Through the Desert,
  `castaways` for The Forgotten Tribe and `open` for New World. Never with
  Cities & Knights as well.
- X-15: the boards are dealt anew each game, so the rivers have no fixed place.
  Each bends by one side at most from hex to hex, and none touches another. The
  side each leaves a hex by is a bridge site, as in T-8.3.
- X-15: five and six players add the third strip of T-12.4 (mountains and two
  pastures, with no swamp), which takes the place of hexes like its own.
- X-15: a ship at the river earns its gold however it was paid for, in setup
  too. The sheet does not say what a ship that moves to the river does: it
  earns 1, so a move between two river sides costs nothing. A player with no gold
  cannot take a ship away from the river.
- X-15: where the sheet has fewer hexes of a kind than it removes, the commonest
  resource is removed instead.
- X-15, `islets`: the hexes are those of T-8.1: 2 hills, 2 pastures, 2 mountains
  and the desert make way, or another hex on a map without one. With up to four
  seats the 2 joins the 12. The bandit starts on a swamp.
- X-15, `mist`: the map has two starting islands, so each gets a river, and with
  five or six seats one of them two. A bridge that reaches the fog turns it over,
  as a road does.
- X-15, `divide`: the swamps take the two ends of the desert. The 4-hex river
  ends against the land beyond, whichever hex lies there, and the 3-hex one in
  the sea.
- X-15, `mist` and `castaways`: one 2 and one 12 are set aside with five and six
  seats too.
- X-15, `castaways`: a swamp has no number, but a settlement may be built beside
  it and the bandit may return to it, as with the oasis in X-14.
- X-15, `open`: the swamps of the sheet's two rivers take the place of sea. The
  rivers run out at the rim near opposite ends of the map. No harbor is on a
  side of a river hex.
- X-16: the boards are dealt anew each game, so the sheet's hexes have no fixed
  place. A castle lies as near the middle of the home island as it can, in place
  of the kind of hex the sheet removes, or of the commonest resource when there
  is none. Five and six players have two castles and the 48 barbarians of T-12.6.
- X-16: the coast is every numbered hex of the home island with the sea, or the
  fog, on a side at the start, also once the fog beside it is turned over. It is
  checked clockwise from the castle. Knights stand on sides of the home island's
  hexes and of the castle only.
- X-16: a building beside a conquered hex and the sea, with no other land, is
  conquered. Fog counts as sea here.
- X-16: a ship may be built or moved only if ships join it to an unconquered
  building of its owner's. A conquered building does not make the pieces beside
  it open, but the longest route does not change between road and ship there.
- X-16, `islets`: the main island is that of T-10.1, or T-12.6, as it stands.
- X-16, `mist`: each of the two starting islands has a castle and a coast. With
  several hexes of one number, the barbarian goes to the hex with the fewest, and
  the roller settles a tie (choice `landing`). A total that no hex can take is
  rolled again, and the attack ends early when no hex is left.
- X-16, `divide`: the castle takes one end of the desert belt, and with five and
  six seats one takes each end. A coast with fewer than ten hexes leaves out
  numbers, and a longer one repeats some, but not the 2 or the 12.
- X-16, `divide` and `castaways`: an attack is three rolls with different totals,
  as in T-10.3. A number on several hexes goes to one of them as in `mist`,
  except the 2 and the 12 of `castaways`, which land on both.
- X-16, `castaways`: a Capture found with no barbarian to take is replaced by the
  next card, as when one is bought.
- X-16, `corsairs`: the hex the sheet calls a fortress is the castle (reading A).
  A Knighthood arms the first ship that is not armed yet. The fleet sails as
  usual.
- X-16, `works`: a desert counts as conquered for the buildings beside it, but a
  building is conquered only if a hex with barbarians touches it too. Building
  beside a desert is still allowed, as the rampart needs it. The 12 barbarians
  on each desert are the supply.
- X-20 and X-21 give no target, so they keep the 13 of Cities & Knights
  (X-0.1).
- Five and six players use each scenario's own larger board (T-12).
- The bandit waits for the fleet's first attack (C-14.1). With Rivers it then
  lands on a swamp. Fishermen and Caravans have no desert, so it stays off the
  island until the next 7 or a Taxation card.
- X-17: with three or four players the island has 3 forests and 4 fields, as
  the setup takes out a forest and no field (T-11.1 has it the other way
  round). The larger island is the one of T-12.7.
- X-17: `chase_raider` names the knight and the barbarian beside it. The player
  then picks where it goes, and robs the owner of a road there of a card at
  random, as after a 7 (T-11.4).
- X-17: Taxation moves a barbarian the same way in place of the bandit, and may
  be played before the fleet's first attack. No bandit lands with that attack.
- X-17: knights, cards and improvements come before the wagon sets out, like
  the rest of the action phase (T-11.6). A knight may pass through a plaza but
  not stop in it.
- X-17: Alchemy cannot choose a 2 or a 12 where those are rolled again
  (T-11.4).
- X-18: the knights are in `Siege.Knights` with a level and a state, and the
  moves that name one take an `edge`. They march and the coast is checked at
  the end of the turn, as in T-10.5.
- X-18: the ship's barbarian lands before the roll pays out, so a hex that
  falls to it makes nothing on that roll. Where two coastal hexes have the
  number (five and six players) each gets one.
- X-18: a 7 on the roll that follows an improvement is rolled again, as it is
  nobody's number.
- X-18: a knight woken this turn fights at the end of it. Only one awake when
  the turn began may go further than 3 sides or displace. Going further puts it
  to sleep, so it does not fight that turn, and no longer costs a grain.
- X-18: the sheet's "deactivating it" is the knight that displaces, as in C-8.2.
  The displaced knight keeps its state and goes to the nearest free side that is
  not the castle's, of its owner's choosing among equals (`nearestSides`). With
  none within 3 it leaves the board, without the 3 gold.
- X-18: the active knights round a hex fight for it whenever their strength is
  enough, in the fixed order of the hexes, and then sleep, so each fights for
  one hex a turn. Only those that fought can be hit. The weakest are dealt with
  first, so a basic knight that leaves makes room for a strong one.
- X-18: prisoners are kept as a count and the pieces go back to the supply,
  which therefore never runs out.
- X-18: a metropolis is not placed on a conquered city. A player whose every
  city has only conquered hexes cannot improve. No wall is built on a corner of
  a conquered hex. The harbor of a metropolis stays open.
- X-18: Taxation and Intrigue need no fleet's attack first. Irrigation, Mining
  and the merchant do not count conquered hexes.
- X-18: the knight gained with Treason stands where the other stood at once,
  with no choice to decline it. Where its player has no piece of that level or
  a lower one, none does.
- X-20: a progress card bought with fish that is worth a point is laid open at
  once, like a drawn one.
- X-21: the 5 gold is offered for each city the fleet would take, also when
  the player has only one that can fall. Diplomacy cannot remove a road at the
  river for a player without the 1 gold.
- X-19: the wagon vote at the end of a turn comes after the player has dropped
  progress cards over the hand limit.
- A city built with Medicine counts as a building: it earns a wagon (X-19) and
  sets off a barbarian attack (X-18).

Of the components the engine has Seafarers (S-13), Cities & Knights (C-18), the
Traders & Barbarians variants and scenarios (T-14) and the Explorers &
Pirates scenarios (E-25). This
file is a reference for future work on the combination layer.

Design notes for that future layer (interpretation, not from the sheets):

- Model each combination as a named ruleset overlay: a list of component
  scenarios, a victory target, a setup recipe, and a set of rule overrides.
- Keep unsupported pairings (for example E&P with Seafarers) as explicit
  "rejected" entries so the UI can explain why they are unavailable.
- Board layouts that the sheets give only as pictures (the fixed 5-6
  board of X-11, the old-map edits of X-0.5) need to be authored as data from
  the physical sheets and maps. The 36 dice-selected boards of X-11 are
  tabulated above but were read from small art. On all 36 the rivers connect;
  the rest of the reading is unchecked.
