package engine

import (
	rand "math/rand/v2"
)

// Catan for Two (docs/spec/04, T-4.4), a variant for exactly two seats on the
// 3-4 player island, with any Traders & Barbarians scenario or none.
//
// Two neutral colors stand on the island with a settlement each. They belong
// to nobody and collect nothing, but whenever a player builds a road or a
// settlement one goes up for a neutral too, where that player says, and a
// neutral may take the longest route. Every turn has two production phases.
// Trade tokens buy a forced trade or send the bandit home.
//
// A neutral's pieces are Vertex.Neutral and Edge.Neutral with its number, 1 or
// 2, as Side, so every rule that asks for an owner passes them by and
// every rule that asks for an empty place is blocked by them. What a neutral
// may build is worked out on a copy of the board where it owns its pieces
// (neutralBoard), by the same rules as for a player.
//
// Everything here is public and lives in State.Duel.

const (
	// DuelSeats is the seats the variant is for, and DuelNeutrals the colors
	// nobody plays.
	DuelSeats    = 2
	DuelNeutrals = 2
	// DuelTokens is the trade tokens there are, and DuelStart what each player
	// starts with.
	DuelTokens = 20
	DuelStart  = 5
	// What earns tokens: a settlement beside the desert (a swamp in Rivers of
	// Catan), on the coast, or on a commodity hex in Traders & Barbarians, and a
	// played Knight card handed in.
	DuelDesert    = 2
	DuelCoast     = 1
	DuelCommodity = 1
	DuelKnight    = 2
	// DuelSwap is the cards a forced trade moves each way.
	DuelSwap = 2
	// DuelRolls is the production phases of a turn.
	DuelRolls = 2
	// Barbarian Attack: what a knight lost or a prisoner missed pays here, in
	// gold and in tokens, and the neutral knight's roll for prisoners.
	DuelRansomGold   = 2
	DuelRansomTokens = 1
	DuelNeutralFace  = 3
)

// Action types.
const (
	// ActForcedTrade takes two random cards from the rival; the choice
	// ChoiceHandOver then gives two back.
	ActForcedTrade = "forced_trade"
	// ActSendRobber spends tokens to send the bandit to hex (the desert) or, in
	// the scenarios without one, to move a barbarian.
	ActSendRobber  = "send_robber"
	// ActCashKnight hands in a played Knight card for tokens.
	ActCashKnight  = "cash_knight"
)

// Kinds of choice. For the neutral colors' pieces Sides is the places open to each
// neutral, and the answer names the neutral as target, 0 or 1; a neutral knight
// belongs to neither and takes edge alone.
const (
	ChoiceNeutralRoad       = "neutral_road"       // edge and target
	ChoiceNeutralBridge     = "neutral_bridge"     // edge and target
	ChoiceNeutralSettlement = "neutral_settlement" // vertex and target
	ChoiceNeutralKnight     = "neutral_knight"     // edge: a castle side
	ChoiceHandOver          = "hand_over"          // give: Count cards for the rival

	// Cities & Knights (X-22): a neutral color's knight put up, promoted,
	// driven off and gone over to a player.
	ChoiceNeutralPost       = "neutral_post"       // vertex and target
	ChoiceNeutralPromotion  = "neutral_promotion"  // vertex and target
	ChoiceNeutralRetreat    = "neutral_retreat"    // vertex
	ChoiceNeutralDesertion  = "neutral_desertion"  // vertex
)

// TakeAll is the take of a forced trade over the whole hand, commodities too.
const TakeAll = "all"

// NeutralKnightMax is the highest level a neutral color's knight reaches.
const NeutralKnightMax = 2

// neutralSeat is the owner of Barbarian Attack's neutral knight.
const neutralSeat = -1

// duelFish is the tokens each player starts with in Fishing on Catan, which
// has no trade tokens.
var duelFish = []int{ 1 , 1 , 2 , 2 , 3 }

// duelCorners is where the neutral settlements start: the hex, by its index on
// the standard island, and its corner. The bottom of the top row's middle hex,
// and the top of the bottom row's.
var duelCorners = [ DuelNeutrals ][ 2 ]int{ { 1 , 3 } , { 17 , 0 } }

// Neutral is a color nobody plays: the pieces it has left and how long its
// longest route is.
type Neutral struct {
	Color       int `json:"color"`
	Roads       int `json:"roads"`
	Bridges     int `json:"bridges,omitempty"`
	Settlements int `json:"settlements"`
	RoadLength  int `json:"road_length"`
}

// Duel is the table's side of the variant. Supply is the trade tokens nobody
// holds; Route the neutral with the longest route, 0 or 1, or -1. The rest is
// about the turn under way: Rolls the production phases begun and First the
// number of the first, Spent whether tokens have bought an action, and Cashed
// whether a Knight card was handed in. Knight is whether Barbarian Attack's
// neutral knight has been placed.
type Duel struct {
	Supply   int       `json:"supply"`
	Neutrals []Neutral `json:"neutrals"`
	Route    int       `json:"route"`
	Rolls    int       `json:"rolls"`
	First    int       `json:"first"`
	Spent    bool      `json:"spent"`
	Cashed   bool      `json:"cashed"`
	Knight   bool      `json:"knight,omitempty"`
}

// DuelLegal is the variant's moves open to the seat: what an action costs it
// in tokens now, whether it may force a trade, whether it may send the bandit
// away and to which hexes (-1 is off the island; none in the scenarios that move
// a barbarian), and whether it may hand in a Knight card. In Cities & Knights
// CanTrade is for resources, CanTradeAll for the whole hand at twice the cost,
// and Cash the corners of the knights it may take off the board.
type DuelLegal struct {
	Cost     int   `json:"cost"`
	CanTrade bool  `json:"can_trade"`
	CanTradeAll bool `json:"can_trade_all"`
	CanSend  bool  `json:"can_send"`
	SendTo   []int `json:"send_to"`
	CanCash  bool  `json:"can_cash"`
	Cash     []int `json:"cash,omitempty"`
}

// startDuel places the neutral settlements and hands out the tokens, or in
// Fishing on Catan the fish.
func ( state *State ) startDuel() {
	if !state.Options.Duel { return }
	duel := &Duel{ Supply: DuelTokens , Neutrals: []Neutral{} , Route: -1 }
	taken := []int{}
	for _ , player := range state.Players { taken = append( taken , player.Color ) }
	for side , place := range duelCorners {
		color := 0
		for has( taken , color ) { color++ }
		taken = append( taken , color )
		neutral := Neutral{ Color: color , Roads: PiecesRoads , Settlements: PiecesSettlements - 1 }
		if state.rivers() { neutral.Bridges = PiecesBridges }
		duel.Neutrals = append( duel.Neutrals , neutral )
		corner := &state.Board.Vertices[ state.Board.Hexes[ place[ 0 ] ].Vertices[ place[ 1 ] ] ]
		corner.Neutral , corner.Side = true , side + 1
	}
	state.Duel = duel
	for seat := range state.Players {
		if state.fishing() {
			state.Players[ seat ].Fish = append( []int{} , duelFish... )
			for _ , worth := range duelFish { state.Fishing.removeToken( worth ) }
			continue
		}
		state.gainTokens( seat , DuelStart )
	}
}

// removeToken takes one token of this worth out of the pile.
func ( fishing *Fishing ) removeToken( worth int ) {
	for i , token := range fishing.Pile {
		if token == worth {
			fishing.Pile = append( append( []int{} , fishing.Pile[ :i ]... ) , fishing.Pile[ i + 1: ]... )
			return
		}
	}
}

// clearDuel readies the variant for the next turn.
func ( state *State ) clearDuel() {
	if state.Duel == nil { return }
	state.Duel.Rolls , state.Duel.First , state.Duel.Spent , state.Duel.Cashed = 0 , 0 , false , false
}

// ---- production --------------------------------------------------------------

// betweenRolls is the gap between the two production phases of a turn, where
// a development card may be played and nothing else done but roll again.
func ( state *State ) betweenRolls() ( result bool ) {
	result = state.Duel != nil && state.Duel.Rolls > 0 && state.Duel.Rolls < DuelRolls
	return
}

// repeats is whether the dice must be rolled again for matching the turn's
// first roll. The event deck's cards stand as drawn.
func ( state *State ) repeats( dice [ 2 ]int ) ( result bool ) {
	result = state.betweenRolls() && state.Events == nil && dice[ 0 ] + dice[ 1 ] == state.Duel.First
	return
}

// rolledPhase counts a production phase and says what follows it: the second
// one, or the action phase.
func ( state *State ) rolledPhase( sum int ) ( phase string ) {
	phase = PhaseMain
	if state.Duel == nil { return }
	state.Duel.Rolls++
	if state.Duel.Rolls == 1 { state.Duel.First = sum }
	if state.betweenRolls() { phase = PhaseRoll }
	return
}

// ---- neutral building --------------------------------------------------------

// neutralBoard is the game with each neutral's pieces its own, under the seat
// numbers after the players'. Only the board is copied: it answers where a
// neutral may build and how long its route is, and nothing is changed on it.
func ( state *State ) neutralBoard() ( shadow *State ) {
	copied := *state
	shadow = &copied
	shadow.Board.Vertices = append( []Vertex{} , state.Board.Vertices... )
	shadow.Board.Edges = append( []Edge{} , state.Board.Edges... )
	for i := range shadow.Board.Vertices {
		if corner := &shadow.Board.Vertices[ i ]; corner.Side > 0 { corner.Owner , corner.Neutral = state.neutralOwner( corner.Side - 1 ) , false }
	}
	for i := range shadow.Board.Edges {
		if side := &shadow.Board.Edges[ i ]; side.Side > 0 { side.Owner , side.Neutral = state.neutralOwner( side.Side - 1 ) , false }
	}
	return
}

// neutralOwner is a neutral's seat number on neutralBoard.
func ( state *State ) neutralOwner( side int ) ( seat int ) { seat = len( state.Players ) + side; return }

// neutralSpots is where each neutral may build now, and whether any may.
func ( state *State ) neutralSpots( kind string ) ( sides [][]int , any bool ) {
	shadow := state.neutralBoard()
	for side , neutral := range state.Duel.Neutrals {
		spots := []int{}
		if kind == ChoiceNeutralRoad && neutral.Roads > 0 { spots = shadow.roadSpots( state.neutralOwner( side ) , -1 ) }
		if kind == ChoiceNeutralBridge && neutral.Bridges > 0 { spots = shadow.bridgeSpots( state.neutralOwner( side ) ) }
		if kind == ChoiceNeutralSettlement && neutral.Settlements > 0 { spots = shadow.settlementSpots( state.neutralOwner( side ) , false ) }
		if kind == ChoiceNeutralPost && state.knightsLeft( state.neutralOwner( side ) , 1 ) > 0 { spots = shadow.recruitSpots( state.neutralOwner( side ) ) }
		if kind == ChoiceNeutralPromotion { spots = state.neutralPromotable( side ) }
		sides = append( sides , spots )
		any = any || len( spots ) > 0
	}
	return
}

// neutralRoad has seat, who just built a road, build one for a neutral. With
// nowhere to put it nothing is built.
func ( state *State ) neutralRoad( seat int ) {
	if state.Duel == nil { return }
	sides , any := state.neutralSpots( ChoiceNeutralRoad )
	if any { state.askNeutral( Choice{ Kind: ChoiceNeutralRoad , Seat: seat , Count: 1 , Sides: sides } ) }
}

// neutralBridge is neutralRoad for a bridge, or for a road when no neutral bridge
// has a place.
func ( state *State ) neutralBridge( seat int ) {
	if state.Duel == nil { return }
	sides , any := state.neutralSpots( ChoiceNeutralBridge )
	if !any {
		state.neutralRoad( seat )
		return
	}
	state.askNeutral( Choice{ Kind: ChoiceNeutralBridge , Seat: seat , Count: 1 , Sides: sides } )
}

// neutralSettlement is neutralRoad for a settlement, or for a road when no
// neutral settlement has a place.
func ( state *State ) neutralSettlement( seat int ) {
	if state.Duel == nil { return }
	sides , any := state.neutralSpots( ChoiceNeutralSettlement )
	if !any {
		state.neutralRoad( seat )
		return
	}
	state.askNeutral( Choice{ Kind: ChoiceNeutralSettlement , Seat: seat , Count: 1 , Sides: sides } )
}

// askNeutral asks where a neutral's piece goes, or puts it in its only place.
func ( state *State ) askNeutral( choice Choice ) {
	only , side := []int{} , 0
	for i , spots := range choice.Sides {
		if len( spots ) > 0 { side = i }
		only = append( only , spots... )
		for _ , spot := range spots {
			if !has( choice.Spots , spot ) { choice.Spots = append( choice.Spots , spot ) }
		}
	}
	if len( only ) == 1 {
		state.placeNeutral( choice.Seat , choice.Kind , side , only[ 0 ] )
		return
	}
	state.ask( choice )
}

// placeNeutral puts up a neutral's road, bridge or settlement.
func ( state *State ) placeNeutral( seat int , kind string , side int , spot int ) {
	neutral := &state.Duel.Neutrals[ side ]
	if kind == ChoiceNeutralPost {
		state.log( seat , kind , map[ string ]any{ "vertex": spot , "side": side } )
		state.Board.Vertices[ spot ].Knight = &KnightPiece{ Seat: state.neutralOwner( side ) , Level: 1 }
	} else if kind == ChoiceNeutralPromotion {
		piece := state.Board.Vertices[ spot ].Knight
		piece.Level++
		state.log( seat , kind , map[ string ]any{ "vertex": spot , "side": side , "level": piece.Level } )
	} else if kind == ChoiceNeutralSettlement {
		corner := &state.Board.Vertices[ spot ]
		corner.Neutral , corner.Side = true , side + 1
		neutral.Settlements--
		state.log( seat , "neutral_settlement" , map[ string ]any{ "vertex": spot , "side": side } )
		// Barbarian Attack: this settlement brings an attack of its own.
		if state.siege() && state.Siege.Supply > 0 {
			if state.Phase != PhaseChoice { state.interrupt( PhaseSteps ) }
			state.queue( StepLanding )
		}
	} else {
		edge := &state.Board.Edges[ spot ]
		edge.Neutral , edge.Side = true , side + 1
		if kind == ChoiceNeutralBridge {
			edge.Kind = KindBridge
			neutral.Bridges--
		} else {
			neutral.Roads--
		}
		state.log( seat , kind , map[ string ]any{ "edge": spot , "side": side } )
	}
	state.updateLongestRoad()
	state.dropFreeRoads()
}

// dropFreeRoads ends a road building card whose last road a neutral's piece has
// left with nowhere to go.
func ( state *State ) dropFreeRoads() {
	if state.FreeRoads == 0 || state.freePieceFits( state.Actor ) { return }
	state.FreeRoads = 0
	if state.Phase == PhaseRoadBuilding {
		state.resume()
		return
	}
	kept := []string{}
	for _ , step := range state.Steps {
		if step != PhaseRoadBuilding { kept = append( kept , step ) }
	}
	state.Steps = kept
}

// ---- trade tokens ------------------------------------------------------------

// gainTokens gives seat tokens from the supply, as far as it goes.
func ( state *State ) gainTokens( seat int , count int ) ( got int ) {
	if state.Duel == nil || state.fishing() { return }
	got = min( count , state.Duel.Supply )
	state.Duel.Supply -= got
	state.Players[ seat ].TradeTokens += got
	return
}

// tokenSpot is the tokens a settlement on vertex earns.
func ( state *State ) tokenSpot( vertex int ) ( count int ) {
	if state.Duel == nil || state.fishing() { return }
	board := &state.Board
	corner := board.Vertices[ vertex ]
	barren , commodity := false , false
	for _ , hex := range corner.Hexes {
		terrain := board.Hexes[ hex ].Terrain
		barren = barren || terrain == Desert || terrain == Swamp
		commodity = commodity || commodityHex( terrain )
	}
	if barren { count += DuelDesert }
	if len( corner.Hexes ) < 3 { count += DuelCoast }
	if commodity { count += DuelCommodity }
	return
}

// settledTokens pays seat for the settlement it just put on vertex.
func ( state *State ) settledTokens( seat int , vertex int ) {
	if got := state.gainTokens( seat , state.tokenSpot( vertex ) ); got > 0 { state.log( seat , "tokens" , map[ string ]any{ "count": got } ) }
}

// tokenTime is whether seat may use its tokens or hand in a Knight card now:
// before the turn's first roll or in its action phase.
func ( state *State ) tokenTime( seat int ) ( result bool ) {
	if state.Duel == nil || state.fishing() || seat != state.Actor { return }
	result = ( state.Phase == PhaseRoll && !state.betweenRolls() ) || ( state.Phase == PhaseMain && !state.marching() )
	return
}

// tokenCost is what an action costs seat: 1, or 2 when it leads. Hidden
// cards do not count.
func ( state *State ) tokenCost( seat int ) ( cost int ) {
	cost = 1
	if state.Points( seat , false ) > state.Points( state.rival( seat ) , false ) { cost = 2 }
	return
}

// rival is the other player.
func ( state *State ) rival( seat int ) ( other int ) { other = ( seat + 1 ) % len( state.Players ); return }

// canSpend is whether seat may buy an action with tokens now.
func ( state *State ) canSpend( seat int ) ( result bool ) {
	result = state.tokenTime( seat ) && !state.Duel.Spent && state.Players[ seat ].TradeTokens >= state.tokenCost( seat )
	return
}

// spendTokens pays for an action and says what it was for.
func ( state *State ) spendTokens( seat int , kind string , args map[ string ]any ) {
	state.spendCost( seat , state.tokenCost( seat ) , kind , args )
}

func ( state *State ) spendCost( seat int , cost int , kind string , args map[ string ]any ) {
	state.Players[ seat ].TradeTokens -= cost
	state.Duel.Supply += cost
	state.Duel.Spent = true
	args[ "tokens" ] = cost
	state.log( seat , kind , args )
}

// checkSpend refuses when canSpend does not hold, saying why.
func ( state *State ) checkSpend( seat int ) ( err error ) {
	switch {
	case state.Duel == nil || state.fishing():
		err = refuse( "this game has no trade tokens" )
	case !state.tokenTime( seat ):
		err = refuse( "you cannot do that now" )
	case state.Duel.Spent:
		err = refuse( "you have already spent trade tokens this turn" )
	case !state.canSpend( seat ):
		err = refuse( "you do not have the trade tokens for that" )
	}
	return
}

// forcedTrade takes two random cards from the rival, or their only one, and
// then has seat hand two over. In Cities & Knights it is over resources alone,
// the rival's commodities set aside, or with take TakeAll over the whole hand
// at twice the cost (X-22).
func ( state *State ) forcedTrade( rng *rand.Rand , seat int , take string ) ( err error ) {
	if err = state.checkSpend( seat ); err != nil { return }
	other , cost := state.rival( seat ) , state.tokenCost( seat )
	theirs := &state.Players[ other ].Hand
	args := map[ string ]any{ "target": other }
	plain := state.Cities != nil && take != TakeAll
	aside := Res{}
	switch {
	case plain:
		for card := NumResources; card < NumCards; card++ { aside[ card ] = theirs[ card ] }
	case state.Cities != nil:
		cost *= 2
		args[ "all" ] = true
		if state.Players[ seat ].TradeTokens < cost {
			err = refuse( "you do not have the trade tokens for that" )
			return
		}
	}
	if theirs.Total() == aside.Total() {
		err = refuse( "the other player has no cards" )
		if plain { err = refuse( "the other player has no resources" ) }
		return
	}
	state.Trade = nil
	state.spendCost( seat , cost , "forced_trade" , args )
	*theirs = theirs.Minus( aside )
	for i := 0; i < DuelSwap && theirs.Total() > 0; i++ { state.takeRandom( rng , seat , other ) }
	*theirs = theirs.Plus( aside )
	mine := state.Players[ seat ].Hand.Total()
	if plain { mine = state.Players[ seat ].Hand.resources() }
	state.ask( Choice{ Kind: ChoiceHandOver , Seat: seat , Count: min( DuelSwap , mine ) , Other: other , Plain: plain } )
	return
}

// robberHomes is where tokens may send the bandit: the desert, a swamp in
// Rivers of Catan, or off the island (-1) in Merchant Trains. None when it is
// there already.
func ( state *State ) robberHomes() ( hexes []int ) {
	hexes = []int{}
	if state.siege() || state.commerce() || state.fishing() { return }
	// Until the barbarians first land the bandit is off the island (C-9.6).
	if state.Cities != nil && state.Cities.Attacks == 0 { return }
	if state.trains() {
		if state.Board.Robber >= 0 { hexes = append( hexes , -1 ) }
		return
	}
	for i , hex := range state.Board.Hexes {
		if ( hex.Terrain == Desert || hex.Terrain == Swamp ) && i != state.Board.Robber { hexes = append( hexes , i ) }
	}
	return
}

// canSend is whether the bandit, or the barbarian that moves in its place, has
// somewhere to go.
func ( state *State ) canSend() ( result bool ) {
	switch {
	case state.siege():
		for _ , from := range state.captives() {
			for _ , to := range state.Siege.Coast {
				if to != from && state.Siege.Camps[ to ] < SiegeFull { result = true }
			}
		}
	case state.commerce():
		result = len( state.openRaiderSpots() ) > 0
	default:
		result = len( state.robberHomes() ) > 0
	}
	return
}

// sendRobber is the Move Robber action: home with the bandit, robbing nobody.
// Barbarian Attack moves a barbarian from one coastal hex to another instead, and
// Traders & Barbarians one to a side with no road and no barbarian.
func ( state *State ) sendRobber( seat int , hex int ) ( err error ) {
	if err = state.checkSpend( seat ); err != nil { return }
	if !state.canSend() {
		err = refuse( "there is nowhere to send it" )
		return
	}
	switch {
	case state.siege():
		state.spendTokens( seat , "send_barbarian" , map[ string ]any{} )
		state.Siege.Bribe = &Bribe{ Seat: seat , Left: 1 , From: []int{} , To: []int{} }
		state.nextBribe()
	case state.commerce():
		state.spendTokens( seat , "send_barbarian" , map[ string ]any{} )
		state.Commerce.Raid = &Raid{ Seat: seat , From: -1 , Open: true }
		state.ask( Choice{ Kind: ChoiceRaidFrom , Seat: seat , Spots: append( []int{} , state.Commerce.Raiders... ) } )
	default:
		homes := state.robberHomes()
		if len( homes ) == 1 { hex = homes[ 0 ] }
		if !has( homes , hex ) {
			err = refuse( "choose one of the hexes the bandit may be sent to" )
			return
		}
		state.spendTokens( seat , "send_robber" , map[ string ]any{ "hex": hex } )
		state.Board.Robber = hex
	}
	return
}

// openRaiderSpots is raiderSpots without the sides that carry a road.
func ( state *State ) openRaiderSpots() ( edges []int ) {
	edges = []int{}
	for _ , edge := range state.raiderSpots() {
		if side := state.Board.Edges[ edge ]; side.Owner < 0 && !side.Neutral { edges = append( edges , edge ) }
	}
	return
}

// cashKnight hands in one of seat's played Knight cards for tokens, once a
// turn. It can cost the largest army. In Cities & Knights it takes one of
// seat's knights off the board, awake or not, for its level in tokens (X-22).
func ( state *State ) cashKnight( seat int , vertex int ) ( err error ) {
	switch {
	case state.Duel == nil || state.fishing():
		err = refuse( "this game has no trade tokens" )
	case !state.tokenTime( seat ):
		err = refuse( "you cannot do that now" )
	case state.Duel.Cashed:
		err = refuse( "you have already handed in a knight this turn" )
	case state.Cities != nil:
		if state.knightAt( seat , vertex ) == nil { err = refuse( "choose one of your knights to take off the board" ) }
	case state.Players[ seat ].Knights == 0:
		err = refuse( "you have no played knight to hand in" )
	}
	if err != nil { return }
	state.Duel.Cashed = true
	if state.Cities != nil {
		piece := state.liftKnight( vertex )
		got := state.gainTokens( seat , piece.Level )
		state.log( seat , "cash_knight" , map[ string ]any{ "count": got , "vertex": vertex , "level": piece.Level } )
		state.updateLongestRoad()
		return
	}
	state.Players[ seat ].Knights--
	got := state.gainTokens( seat , DuelKnight )
	state.log( seat , "cash_knight" , map[ string ]any{ "count": got } )
	state.reviewArmy()
	return
}

// reviewArmy settles the largest army after its holder lost a knight: with
// fewer than the rival, or fewer than ArmyMin, it goes to the rival if they have
// enough and to nobody if not. A tie leaves it where it is.
func ( state *State ) reviewArmy() {
	holder := state.LargestArmy
	if holder < 0 { return }
	other := state.rival( holder )
	mine , theirs := state.Players[ holder ].Knights , state.Players[ other ].Knights
	if mine >= ArmyMin && mine >= theirs { return }
	state.LargestArmy = -1
	if theirs >= ArmyMin && theirs > mine {
		state.updateLargestArmy( other )
		return
	}
	state.log( -1 , "largest_army" , map[ string ]any{ "from": holder } )
}

// ---- Barbarian Attack --------------------------------------------------------

// neutralLance has seat, who put up the game's first knight, put up the neutral
// one on a castle side.
func ( state *State ) neutralLance( seat int ) {
	if state.Duel == nil || state.Duel.Knight { return }
	spots := state.freeSides( true )
	if len( spots ) == 0 { return }
	state.Duel.Knight = true
	state.ask( Choice{ Kind: ChoiceNeutralKnight , Seat: seat , Spots: spots } )
}

// solace is what a knight lost or a prisoner missed pays seat: SiegeGold, or
// here less gold and a token.
func ( state *State ) solace( seat int ) ( args map[ string ]any ) {
	gold := SiegeGold
	args = map[ string ]any{}
	if state.Duel != nil {
		gold = DuelRansomGold
		if got := state.gainTokens( seat , DuelRansomTokens ); got > 0 { args[ "tokens" ] = got }
	}
	state.Players[ seat ].Gold += gold
	args[ "gold" ] = gold
	return
}

// ---- Cities & Knights (X-22) -------------------------------------------------

// A neutral color's knights stand on Vertex.Knight like a player's, with the
// neutral's number on neutralBoard as their Seat, so they block and cut routes
// by the usual rules. They are never awake, and no rule counts them in the
// defense.

// neutralSide is the neutral a knight's Seat stands for, -1 for a player's.
func ( state *State ) neutralSide( seat int ) ( side int ) {
	side = -1
	if state.Duel != nil && seat >= len( state.Players ) { side = seat - len( state.Players ) }
	return
}

// neutralPost has seat, who just put up a knight, put one up for a neutral, or
// a road when neither has a knight or a place for one.
func ( state *State ) neutralPost( seat int ) {
	if state.Duel == nil { return }
	sides , any := state.neutralSpots( ChoiceNeutralPost )
	if !any {
		state.neutralRoad( seat )
		return
	}
	state.askNeutral( Choice{ Kind: ChoiceNeutralPost , Seat: seat , Count: 1 , Sides: sides } )
}

// neutralPromotable is the neutral's knights that may go up a level: never past
// strong, and only while it has the piece.
func ( state *State ) neutralPromotable( side int ) ( spots []int ) {
	owner := state.neutralOwner( side )
	spots = state.knightSpots( owner , func( piece KnightPiece ) bool { return piece.Level < NeutralKnightMax && state.knightsLeft( owner , piece.Level + 1 ) > 0 } )
	return
}

// neutralPromotion has seat, who just promoted a knight, promote a neutral's.
// With none that can go up nothing happens.
func ( state *State ) neutralPromotion( seat int ) {
	if state.Duel == nil { return }
	sides , any := state.neutralSpots( ChoiceNeutralPromotion )
	if any { state.askNeutral( Choice{ Kind: ChoiceNeutralPromotion , Seat: seat , Count: 1 , Sides: sides } ) }
}

// logDisplaced says that seat drove piece off its corner.
func ( state *State ) logDisplaced( seat int , piece KnightPiece , args map[ string ]any ) {
	if side := state.neutralSide( piece.Seat ); side >= 0 {
		args[ "side" ] = side
		state.log( seat , "displace_neutral" , args )
		return
	}
	args[ "target" ] = piece.Seat
	state.log( seat , "displace_knight" , args )
}

// rehomeNeutral is rehome for a neutral's knight. The player who drove it off
// chooses its new place.
func ( state *State ) rehomeNeutral( spot int , side int , piece KnightPiece ) {
	open , _ := state.neutralBoard().reach( piece.Seat , spot )
	switch len( open ) {
	case 0:
		state.log( -1 , "neutral_lost" , map[ string ]any{ "vertex": spot , "side": side , "level": piece.Level } )
		state.updateLongestRoad()
	case 1:
		state.retreatNeutral( open[ 0 ] , piece )
	default:
		state.ask( Choice{ Kind: ChoiceNeutralRetreat , Seat: state.Actor , Count: 1 , Spots: open , Knight: &piece } )
	}
}

func ( state *State ) retreatNeutral( spot int , piece KnightPiece ) {
	state.log( -1 , "neutral_retreat" , map[ string ]any{ "vertex": spot , "side": state.neutralSide( piece.Seat ) } )
	state.placeKnight( spot , piece )
}

// neutralTreason takes a neutral's weakest knight for seat, who chooses among
// equals.
func ( state *State ) neutralTreason( seat int , side int ) {
	owner , weakest := state.neutralOwner( side ) , KnightMax
	for _ , spot := range state.knightSpots( owner , anyKnight ) { weakest = min( weakest , state.knightOn( spot ).Level ) }
	spots := state.knightSpots( owner , func( piece KnightPiece ) bool { return piece.Level == weakest } )
	if len( spots ) == 1 {
		state.desert( owner , seat , spots[ 0 ] )
		return
	}
	state.ask( Choice{ Kind: ChoiceNeutralDesertion , Seat: seat , Count: 1 , Other: owner , Spots: spots } )
}

// neutralRemovable is the neutrals' open roads that no knight of theirs needs
// to stand on, which a Diplomacy card may take up like anybody's.
func ( state *State ) neutralRemovable() ( edges []int ) {
	if state.Duel == nil { return }
	shadow := state.neutralBoard()
	for i , edge := range state.Board.Edges {
		if edge.Side > 0 && shadow.openPiece( i ) && !shadow.strands( state.neutralOwner( edge.Side - 1 ) , i ) { edges = append( edges , i ) }
	}
	return
}

// ---- choices -----------------------------------------------------------------

// chooseDuel answers a choice of the kinds above; handled is false for others.
func ( state *State ) chooseDuel( choice Choice , action Action ) ( handled bool , err error ) {
	seat := choice.Seat
	handled = true
	switch choice.Kind {
	case ChoiceNeutralRoad , ChoiceNeutralBridge , ChoiceNeutralSettlement , ChoiceNeutralPost , ChoiceNeutralPromotion:
		spot := action.Edge
		if choice.Kind != ChoiceNeutralRoad && choice.Kind != ChoiceNeutralBridge { spot = action.Vertex }
		if action.Target < 0 || action.Target >= len( choice.Sides ) || !has( choice.Sides[ action.Target ] , spot ) {
			err = refuse( "choose a neutral color and one of the places open to it" )
			return
		}
		state.placeNeutral( seat , choice.Kind , action.Target , spot )
	case ChoiceNeutralKnight:
		if !has( choice.Spots , action.Edge ) {
			err = refuse( "choose one of the sides shown" )
			return
		}
		state.Siege.Knights = append( state.Siege.Knights , Lance{ KnightPiece: KnightPiece{ Seat: neutralSeat } , Edge: action.Edge } )
		state.log( seat , "neutral_knight" , map[ string ]any{ "edge": action.Edge } )
	case ChoiceNeutralRetreat , ChoiceNeutralDesertion:
		if !has( choice.Spots , action.Vertex ) {
			err = refuse( "choose one of the places shown" )
			return
		}
		if choice.Kind == ChoiceNeutralRetreat {
			state.retreatNeutral( action.Vertex , *choice.Knight )
		} else {
			state.desert( choice.Other , seat , action.Vertex )
		}
	case ChoiceHandOver:
		if choice.Plain && action.Give.resources() != action.Give.Total() {
			err = refuse( "hand over resources only, no commodities" )
			return
		}
		hand := &state.Players[ seat ].Hand
		if !action.Give.valid() || action.Give.Total() != choice.Count || !hand.Has( action.Give ) {
			err = refuse( "hand over exactly the number of cards asked" )
			return
		}
		*hand = hand.Minus( action.Give )
		state.Players[ choice.Other ].Hand = state.Players[ choice.Other ].Hand.Plus( action.Give )
		entry := state.log( seat , "gift" , map[ string ]any{ "target": choice.Other , "count": choice.Count } )
		entry.Private = map[ string ]any{ "cards": action.Give }
		entry.Only = []int{ seat , choice.Other }
	default:
		handled = false
	}
	return
}

// anyDuel is an answer always allowed.
func ( state *State ) anyDuel( choice Choice , action *Action ) ( handled bool ) {
	handled = true
	switch choice.Kind {
	case ChoiceNeutralRoad , ChoiceNeutralBridge , ChoiceNeutralSettlement , ChoiceNeutralPost , ChoiceNeutralPromotion:
		for side , spots := range choice.Sides {
			if len( spots ) == 0 { continue }
			action.Target , action.Edge , action.Vertex = side , spots[ 0 ] , spots[ 0 ]
			return
		}
	case ChoiceNeutralKnight:
		action.Edge = first( choice.Spots )
	case ChoiceNeutralRetreat , ChoiceNeutralDesertion:
		action.Vertex = first( choice.Spots )
	case ChoiceHandOver:
		left := choice.Count
		for r , n := range state.Players[ choice.Seat ].Hand {
			take := min( n , left )
			action.Give[ r ] , left = take , left - take
		}
	default:
		handled = false
	}
	return
}

// duelLegal is the variant's moves open to seat, nil without it.
func ( state *State ) duelLegal( seat int ) ( legal *DuelLegal ) {
	if state.Duel == nil || state.fishing() { return }
	legal = &DuelLegal{ Cost: state.tokenCost( seat ) , SendTo: []int{} }
	if !state.tokenTime( seat ) { return }
	legal.CanCash = !state.Duel.Cashed && state.Players[ seat ].Knights > 0
	if state.Cities != nil && !state.Duel.Cashed {
		legal.Cash = state.knightSpots( seat , anyKnight )
		legal.CanCash = len( legal.Cash ) > 0
	}
	if !state.canSpend( seat ) { return }
	theirs := state.Players[ state.rival( seat ) ].Hand
	legal.CanTrade = theirs.Total() > 0
	if state.Cities != nil {
		legal.CanTrade = theirs.resources() > 0
		legal.CanTradeAll = theirs.Total() > 0 && state.Players[ seat ].TradeTokens >= 2 * legal.Cost
	}
	legal.CanSend = state.canSend()
	legal.SendTo = state.robberHomes()
	return
}

// ---- the longest route -------------------------------------------------------

// updateDuelRoad is updateLongestRoad with the neutrals in the running: the
// same rules, the holder being a player or a neutral.
func ( state *State ) updateDuelRoad() {
	players := len( state.Players )
	lengths := make( []int , players + len( state.Duel.Neutrals ) )
	for seat := range state.Players {
		lengths[ seat ] = state.roadLength( seat )
		state.Players[ seat ].RoadLength = lengths[ seat ]
	}
	shadow := state.neutralBoard()
	for side := range state.Duel.Neutrals {
		lengths[ players + side ] = shadow.roadLength( players + side )
		state.Duel.Neutrals[ side ].RoadLength = lengths[ players + side ]
	}
	holder := state.LongestRoad
	if state.Duel.Route >= 0 { holder = players + state.Duel.Route }
	most := 0
	for _ , length := range lengths { most = max( most , length ) }
	if holder >= 0 && lengths[ holder ] == most && most >= LongestMin { return }
	leaders := []int{}
	for who , length := range lengths {
		if length == most { leaders = append( leaders , who ) }
	}
	next := -1
	if most >= LongestMin && len( leaders ) == 1 { next = leaders[ 0 ] }
	if next == holder { return }
	from := state.LongestRoad
	state.LongestRoad , state.Duel.Route = -1 , -1
	if next >= players {
		state.Duel.Route = next - players
		state.log( -1 , "neutral_route" , map[ string ]any{ "length": most , "side": state.Duel.Route , "from": from } )
		return
	}
	state.LongestRoad = next
	state.log( next , "longest_road" , map[ string ]any{ "length": most , "from": from } )
}
