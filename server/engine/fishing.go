package engine

import (
	rand "math/rand/v2"
	slices "slices"
	sort "sort"
)

// Fishing on Catan (docs/spec/04, T-7), a scenario on the base island.
// A lake takes the desert's place inside the island and six fishing grounds
// lie off the coast; the bigger island for five and six seats has two lakes
// and eight grounds (T-12.3). Buildings beside them draw hidden fish tokens when their
// number comes up; fish buy the actions of T-7.5. One token in the pile is
// the old boot, which makes its holder need a point more to win.
//
// The fish pile is the table's secret and lives in State.Fishing, never on
// the board: every view carries the whole board.

// ScenarioFishing is the Options.Scenarios id for Fishing on Catan.
const ScenarioFishing = "fishing"

const (
	// Lake is an inner hex that replaces a desert. It has no number token: it
	// produces fish on each of Hex.Lake.
	Lake = "lake"
	// FishLimit is the most fish tokens a player may hold, the boot aside.
	FishLimit = 7
	// BootWorth is the points the old boot adds to its holder's target.
	BootWorth = 1
	// bootToken is the old boot in the pile.
	bootToken = 0
)

// LakeNumbers are the sums the base lake produces on, and SecondLakeNumbers
// those of the 5-6 player one (T-12.2).
var LakeNumbers = []int{ 2 , 3 , 11 , 12 }
var SecondLakeNumbers = []int{ 4 , 10 }

// fishingPlan is the scenario's island for a number of seats: its size, the
// numbers of each lake, the fishing grounds' fixed numbers, where the grounds
// lie, as the hex positions of the frame just off the coast, and how many
// tokens of each worth the pile holds. Each ground shares two sides, three
// corners, with the island.
type fishingPlan struct {
	size    layout
	lakes   [][]int
	numbers []int
	spots   [][ 2 ]int
	tokens  map[ int ]int
}

// fishingSmall is T-7.1: the grounds lie above the top row's middle, right of
// the second and fourth rows, below the bottom row's middle, left of the
// bottom and top rows.
var fishingSmall = fishingPlan{
	size:    standardLayout,
	lakes:   [][]int{ LakeNumbers },
	numbers: []int{ 4 , 5 , 6 , 8 , 9 , 10 },
	spots:   [][ 2 ]int{ { 1 , -9 } , { 5 , -3 } , { 5 , 3 } , { -1 , 9 } , { -4 , 6 } , { -4 , -6 } },
	tokens:  map[ int ]int{ 1: 11 , 2: 10 , 3: 8 },
}

// fishingLarge is T-12.3: the grounds go clockwise from above the top row's
// second and third hexes: right of rows 1, 3 and 6, below the bottom row, and
// left of rows 7, 5 and 3.
var fishingLarge = fishingPlan{
	size:    largeLayout,
	lakes:   [][]int{ LakeNumbers , SecondLakeNumbers },
	numbers: []int{ 4 , 5 , 5 , 6 , 8 , 9 , 9 , 10 },
	spots:   [][ 2 ]int{ { 1 , -12 } , { 4 , -9 } , { 6 , -3 } , { 5 , 6 } , { -1 , 12 } , { -4 , 9 } , { -6 , 3 } , { -6 , -3 } },
	tokens:  map[ int ]int{ 1: 15 , 2: 15 , 3: 13 },
}

// fishingFor is the plan for this many seats.
func fishingFor( seats int ) ( plan fishingPlan ) {
	plan = fishingSmall
	if seats > ScenarioSeats { plan = fishingLarge }
	return
}

// What fish buy (T-7.5).
const (
	FishRobber   = "robber"
	FishSteal    = "steal"
	FishResource = "resource"
	FishRoad     = "road"
	FishCard     = "card"
	// In pairs of scenarios: a knight of Barbarian Attack moved (X-4) and
	// the wagon's grain (X-7), both in place of FishRobber, and a bridge
	// (X-6).
	FishMarch    = "march"
	FishBoost    = "boost"
	FishBridge   = "bridge"
	// On a sea map (X-13): the pirate sent away, and a ship.
	FishPirate   = "pirate"
	FishShip     = "ship"
	// With Explorers & Pirates (X-25): a way past the pirate for all the
	// player's ships this turn, and a second voyage for one of them.
	FishPass     = "pass"
	FishSail     = "sail"
)

// FishBuys is every purchase, cheapest first, and FishPrices what each costs.
// State.fishKinds is those a game has.
var FishBuys = []string{ FishRobber , FishPirate , FishMarch , FishBoost , FishPass , FishSteal , FishResource , FishRoad , FishShip , FishBridge , FishCard , FishSail }
var FishPrices = map[ string ]int{ FishRobber: 2 , FishPirate: 2 , FishMarch: 2 , FishBoost: 2 , FishPass: 2 , FishSteal: 3 , FishResource: 4 , FishRoad: 5 , FishShip: 5 , FishBridge: 6 , FishCard: 7 , FishSail: 7 }

// Ground is a fishing ground: where it lies off the coast (hex coordinates of
// the frame), its number, and the three corners it touches, the middle one
// second.
type Ground struct {
	X        int   `json:"x"`
	Y        int   `json:"y"`
	Number   int   `json:"number"`
	Vertices []int `json:"vertices"`
}

// Fishing is the table's side of the scenario: the face-down pile (the boot
// is bootToken), the tokens spent, and who holds the boot, -1 for nobody.
type Fishing struct {
	Pile  []int `json:"pile"`
	Spent []int `json:"spent,omitempty"`
	Boot  int   `json:"boot"`
	// Finders is who found the lake with the move under way (fishing_sea.go).
	Finders []int `json:"finders,omitempty"`
}

// lakeNumbers is the sums hex produces fish on, none but for a lake. A lake
// saved before there were two kinds has no list: it is the base one.
func ( hex Hex ) lakeNumbers() ( numbers []int ) {
	if hex.Terrain != Lake { return }
	numbers = hex.Lake
	if len( numbers ) == 0 { numbers = LakeNumbers }
	return
}

// NewFishingBoard lays out the Fishing on Catan island for this many seats:
// the base hexes with a lake in each desert's place, somewhere inside, the
// numbers on the other hexes, the grounds round the coast with their numbers
// shuffled, and the harbors on the rest of the coast. The bandit starts off
// the island.
func NewFishingBoard( rng *rand.Rand , seats int ) ( board Board ) {
	plan := fishingFor( seats )
	board = buildGrid( plan.size.rows )
	board.Robber , board.Pirate = -1 , -1
	near := board.neighbors()
	inner := []int{}
	for i := range board.Hexes {
		if len( near[ i ] ) == 6 { inner = append( inner , i ) }
	}
	rng.Shuffle( len( inner ) , func( i int , j int ) { inner[ i ] , inner[ j ] = inner[ j ] , inner[ i ] } )
	for i , numbers := range plan.lakes {
		hex := &board.Hexes[ inner[ i ] ]
		hex.Terrain , hex.Lake = Lake , append( []int{} , numbers... )
	}
	terrains := []string{}
	for _ , name := range []string{ Forest , Pasture , Fields , Hills , Mountains } {
		for i := 0; i < plan.size.terrain[ name ]; i++ { terrains = append( terrains , name ) }
	}
	rng.Shuffle( len( terrains ) , func( i int , j int ) { terrains[ i ] , terrains[ j ] = terrains[ j ] , terrains[ i ] } )
	for i := range board.Hexes {
		if board.Hexes[ i ].Terrain == Lake { continue }
		board.Hexes[ i ].Terrain , terrains = terrains[ 0 ] , terrains[ 1: ]
	}
	placeNumbers( &board , rng , plan.size.numbers )
	skip := board.addGrounds( rng , plan.spots , plan.numbers )
	placeHarborsAvoiding( &board , rng , plan.size.harbors , skip )
	return
}

// addGrounds lays the fishing grounds at these places off the coast, the
// numbers shuffled, and returns the sides they touch, which take no harbor.
func ( board *Board ) addGrounds( rng *rand.Rand , spots [][ 2 ]int , dealt []int ) ( skip map[ int ]bool ) {
	numbers := append( []int{} , dealt... )
	rng.Shuffle( len( numbers ) , func( i int , j int ) { numbers[ i ] , numbers[ j ] = numbers[ j ] , numbers[ i ] } )
	at := map[ [ 2 ]int ]int{}
	for i , vertex := range board.Vertices { at[ [ 2 ]int{ vertex.X , vertex.Y } ] = i }
	skip = map[ int ]bool{}
	for k , spot := range spots {
		ground := Ground{ X: spot[ 0 ] , Y: spot[ 1 ] , Number: numbers[ k ] }
		// The corners on the island are a run of three round the frame
		// hex: start after the first that is missing, so the run is in order.
		present := [ 6 ]int{}
		start := 0
		for corner , offset := range cornerOffsets {
			index , found := at[ [ 2 ]int{ spot[ 0 ] + offset[ 0 ] , spot[ 1 ] + offset[ 1 ] } ]
			present[ corner ] = -1
			if found { present[ corner ] = index } else { start = corner }
		}
		for step := 1; step <= 6; step++ {
			if index := present[ ( start + step ) % 6 ]; index >= 0 { ground.Vertices = append( ground.Vertices , index ) }
		}
		for i := 0; i + 1 < len( ground.Vertices ); i++ { skip[ board.edgeBetween( ground.Vertices[ i ] , ground.Vertices[ i + 1 ] ) ] = true }
		board.Grounds = append( board.Grounds , ground )
	}
	return
}

// fishing is whether the game is Fishing on Catan.
func ( state *State ) fishing() ( result bool ) {
	result = state.Options.Plays( ScenarioFishing ) && state.Fishing != nil
	return
}

// startFishing shuffles the fish tokens and the boot into the pile.
func ( state *State ) startFishing( rng *rand.Rand ) {
	pile := []int{ bootToken }
	for worth , count := range fishingFor( len( state.Players ) ).tokens {
		for i := 0; i < count; i++ { pile = append( pile , worth ) }
	}
	sort.Ints( pile )
	rng.Shuffle( len( pile ) , func( i int , j int ) { pile[ i ] , pile[ j ] = pile[ j ] , pile[ i ] } )
	state.Fishing = &Fishing{ Pile: pile , Boot: -1 }
}

// fishTotal is the fish seat's tokens are worth together.
func ( state *State ) fishTotal( seat int ) ( total int ) {
	for _ , worth := range state.Players[ seat ].Fish { total += worth }
	return
}

// drawToken takes the top of the pile, shuffling the spent tokens back in
// when it is empty; -1 when there is nothing at all. rng may be nil (the
// setup bonus, which the full pile always covers): the spent tokens then go
// back in the order they were spent.
func ( state *State ) drawToken( rng *rand.Rand ) ( token int ) {
	fishing := state.Fishing
	if len( fishing.Pile ) == 0 {
		fishing.Pile , fishing.Spent = fishing.Spent , nil
		if rng != nil { rng.Shuffle( len( fishing.Pile ) , func( i int , j int ) { fishing.Pile[ i ] , fishing.Pile[ j ] = fishing.Pile[ j ] , fishing.Pile[ i ] } ) }
	}
	if len( fishing.Pile ) == 0 {
		token = -1
		return
	}
	token = fishing.Pile[ 0 ]
	fishing.Pile = fishing.Pile[ 1: ]
	return
}

// giveFish draws count tokens for seat, one at a time (T-7.3). The boot is
// laid open. At the limit the seat swaps its smallest token for a fresh draw
// once a turn and then stops; otherwise what is over the limit is not drawn.
// It returns the tokens kept and whether the boot came.
func ( state *State ) giveFish( rng *rand.Rand , seat int , count int ) ( got []int , boot bool ) {
	player := &state.Players[ seat ]
	got = []int{}
	for i := 0; i < count; i++ {
		full := len( player.Fish ) >= FishLimit
		if full && player.FishSwap == state.TurnNo + 1 { break }
		token := state.drawToken( rng )
		if token < 0 { break }
		if token == bootToken {
			state.Fishing.Boot , boot = seat , true
			continue
		}
		if !full {
			player.Fish = append( player.Fish , token )
			got = append( got , token )
			continue
		}
		smallest := 0
		for j , worth := range player.Fish {
			if worth < player.Fish[ smallest ] { smallest = j }
		}
		state.Fishing.Spent = append( state.Fishing.Spent , player.Fish[ smallest ] )
		player.Fish[ smallest ] = token
		got = append( got , token )
		// Stored one up, so the setup's turn 0 is not "already swapped".
		player.FishSwap = state.TurnNo + 1
		break
	}
	sort.Ints( player.Fish )
	return
}

// logFish says what seat drew: how many in public, their worth to the seat.
func ( state *State ) logFish( seat int , got []int , boot bool ) {
	if len( got ) == 0 && !boot { return }
	args := map[ string ]any{ "count": len( got ) }
	if boot { args[ "boot" ] = true }
	entry := state.log( seat , "fish" , args )
	if len( got ) > 0 {
		entry.Private = map[ string ]any{ "fish": got }
		entry.Only = []int{ seat }
	}
}

// fishCorner is whether a building on vertex fishes: it touches a ground or
// the lake.
func ( state *State ) fishCorner( vertex int ) ( result bool ) {
	for _ , ground := range state.Board.Grounds {
		if has( ground.Vertices , vertex ) { result = true }
	}
	for _ , hex := range state.Board.Vertices[ vertex ].Hexes {
		if state.Board.Hexes[ hex ].Terrain == Lake { result = true }
	}
	return
}

// fishStart is the setup bonus (T-7.2): one token for a second settlement
// that fishes, however many grounds it touches.
func ( state *State ) fishStart( seat int , vertex int ) {
	// Catan for Two pays fish for production alone.
	if !state.fishing() || state.Duel != nil || !state.fishCorner( vertex ) { return }
	got , boot := state.giveFish( nil , seat , 1 )
	state.logFish( seat , got , boot )
}

// produceFish pays out the grounds and the lakes on sum (T-7.3): a token for
// each settlement beside them and two for each city, drawn one at a time
// round the table from the player on turn. The bandit on a lake, or on a ground
// (X-11), stops that one.
func ( state *State ) produceFish( rng *rand.Rand , sum int ) {
	if !state.fishing() { return }
	owed := make( []int , len( state.Players ) )
	pay := func( vertex int ) {
		corner := state.Board.Vertices[ vertex ]
		// A conquered building has no more of its ground than of a harbor
		// (X-4).
		if corner.Owner < 0 || state.fallen( vertex ) { return }
		owed[ corner.Owner ]++
		if corner.City { owed[ corner.Owner ]++ }
	}
	for i , ground := range state.Board.Grounds {
		if ground.Number != sum || state.Board.Berth == i + 1 { continue }
		for _ , vertex := range ground.Vertices { pay( vertex ) }
	}
	for index , hex := range state.Board.Hexes {
		if index == state.Board.Robber || !has( hex.lakeNumbers() , sum ) { continue }
		for _ , vertex := range hex.Vertices { pay( vertex ) }
	}
	count := len( state.Players )
	got , boots := make( [][]int , count ) , make( []bool , count )
	for more := true; more; {
		more = false
		for i := 0; i < count; i++ {
			seat := ( state.Turn + i ) % count
			if owed[ seat ] == 0 { continue }
			owed[ seat ]--
			kept , boot := state.giveFish( rng , seat , 1 )
			got[ seat ] = append( got[ seat ] , kept... )
			boots[ seat ] = boots[ seat ] || boot
			// A seat that stopped drawing owes nothing more.
			if len( kept ) == 0 && !boot { owed[ seat ] = 0 }
			if owed[ seat ] > 0 { more = true }
		}
	}
	for i := 0; i < count; i++ {
		seat := ( state.Turn + i ) % count
		state.logFish( seat , got[ seat ] , boots[ seat ] )
	}
}

// bootBurden is what the boot adds to seat's target.
func ( state *State ) bootBurden( seat int ) ( points int ) {
	if state.fishing() && state.Fishing.Boot == seat { points = BootWorth }
	return
}

// fishTime refuses unless the actor is on their own turn, before or after the
// roll, or has the paired part of one (T-12.3), with nothing else waiting.
func ( state *State ) fishTime() ( err error ) {
	if !state.fishing() {
		err = refuse( "this game has no fish" )
		return
	}
	if state.Building || ( state.Phase != PhaseMain && state.Phase != PhaseRoll ) || ( state.Phase == PhaseRoll && state.betweenRolls() ) { err = refuse( "you cannot do that now" ) }
	return
}

// payFish is the tokens of seat that pay price with the least fish lost,
// then the fewest tokens; ok is false when they are not enough.
func payFish( tokens []int , price int ) ( picked []int , ok bool ) {
	best , best_count := -1 , 0
	for mask := 1; mask < 1 << len( tokens ); mask++ {
		total , count := 0 , 0
		for i , worth := range tokens {
			if mask & ( 1 << i ) != 0 {
				total += worth
				count++
			}
		}
		if total < price { continue }
		if best < 0 || total < best || ( total == best && count < best_count ) {
			best , best_count = total , count
			picked = picked[ :0 ]
			for i := range tokens {
				if mask & ( 1 << i ) != 0 { picked = append( picked , i ) }
			}
		}
	}
	ok = best >= 0
	return
}

// fishKinds is what fish buy in this game: with a pair of scenarios that has
// no bandit something of the other's in its place (X-4, X-7), and with rivers
// a bridge (X-6). A sea map has ships and usually a pirate (X-13). All five together have the bandit, and none of the rest
// (X-11).
func ( state *State ) fishKinds() ( kinds []string ) {
	for _ , kind := range FishBuys {
		switch kind {
		case FishRobber:
			if !state.bandit() { continue }
		case FishPirate:
			if !state.piratePlays() { continue }
		case FishShip:
			if state.mode() == nil { continue }
		case FishMarch:
			if !state.siege() || state.ultimate() { continue }
		case FishBoost:
			if !state.commerce() || state.ultimate() { continue }
		case FishBridge:
			if !state.rivers() || state.ultimate() { continue }
		case FishCard:
			if state.explorers() { continue }
		case FishPass:
			if !state.pirates() { continue }
		case FishSail:
			if !state.explorers() { continue }
		}
		kinds = append( kinds , kind )
	}
	return
}

// fishPrice is what kind costs seat: a fish less in Catan for Two for the
// player with fewer points, hidden cards not counted.
func ( state *State ) fishPrice( seat int , kind string ) ( price int , known bool ) {
	if !contains( state.fishKinds() , kind ) { return }
	price , known = FishPrices[ kind ]
	if known && state.Duel != nil && state.Points( seat , false ) < state.Points( state.rival( seat ) , false ) { price-- }
	return
}

// fishPrices is fishPrice for every purchase, for the page.
func ( state *State ) fishPrices( seat int ) ( prices map[ string ]int ) {
	prices = map[ string ]int{}
	for _ , kind := range state.fishKinds() { prices[ kind ] , _ = state.fishPrice( seat , kind ) }
	return
}

// fishBuyable is whether seat could make this purchase now, what it is aimed
// at aside: the tokens cover it and the thing bought exists.
func ( state *State ) fishBuyable( seat int , kind string ) ( result bool ) {
	price , known := state.fishPrice( seat , kind )
	if !known || state.fishTime() != nil || state.fishLate( kind ) || seat != state.Actor || state.fishTotal( seat ) < price { return }
	player := state.Players[ seat ]
	switch kind {
	case FishRobber:
		result = state.onBoard()
	case FishPirate:
		result = state.pirateFishable( seat )
	case FishShip:
		result = player.Ships > 0 && len( state.shipSpots( seat , -1 ) ) > 0
	case FishSteal:
		result = len( state.fishVictims( seat ) ) > 0
	case FishResource:
		result = state.Bank.resources() > 0
	case FishRoad:
		result = player.Roads > 0 && len( state.roadSpots( seat , -1 ) ) > 0
	case FishCard:
		result = state.cardsLeft() > 0 || len( state.fishCards() ) > 0
	case FishMarch:
		result = len( state.fishMarches( seat ) ) > 0
	case FishBoost:
		result = state.boostable( seat )
	case FishBridge:
		result = player.Bridges > 0 && len( state.bridgeSpots( seat ) ) > 0
	case FishPass:
		result = state.passable( seat )
	case FishSail:
		result = len( state.again( seat ) ) > 0
	}
	return
}

// fishLate is whether kind is too late this turn: once knights march or a
// wagon rolls nothing more is built or bought, but fish may still help them on.
func ( state *State ) fishLate( kind string ) ( result bool ) {
	result = state.marching() && kind != FishMarch && kind != FishBoost && kind != FishPass && kind != FishSail
	return
}

// fishMarches is the knights of seat's fish can move, each with the sides in
// reach: up to MarchFar away, as for a grain (X-4).
func ( state *State ) fishMarches( seat int ) ( moves []LanceMove ) {
	moves = []LanceMove{}
	if !state.siege() { return }
	for _ , lance := range state.Siege.Knights {
		if lance.Seat != seat { continue }
		near , far := state.marchSpots( lance.Edge )
		if len( near ) + len( far ) > 0 { moves = append( moves , LanceMove{ From: lance.Edge , Near: near , Far: far } ) }
	}
	return
}

// fishCards is the kinds of progress card fish can buy in Cities & Knights:
// any still in a deck, in place of a development card (X-20).
func ( state *State ) fishCards() ( kinds []string ) {
	kinds = []string{}
	if state.Cities == nil { return }
	for _ , card := range progressCards {
		if contains( state.Cities.Decks[ card.track ] , card.kind ) { kinds = append( kinds , card.kind ) }
	}
	return
}

// fishVictims is whom seat may take a card from with fish: anyone else
// holding one.
func ( state *State ) fishVictims( seat int ) ( seats []int ) {
	seats = []int{}
	for other , player := range state.Players {
		if other != seat && player.Hand.Total() > 0 { seats = append( seats , other ) }
	}
	return
}

// spendFish is seat buying one action with fish (T-7.5). The tokens that
// pay with the least waste go; an action that cannot happen costs nothing.
func ( state *State ) spendFish( rng *rand.Rand , seat int , action Action ) ( err error ) {
	if err = state.fishTime(); err != nil { return }
	kind := action.Fish
	price , known := state.fishPrice( seat , kind )
	if !known {
		err = refuse( "choose what to buy with fish" )
		return
	}
	if state.fishLate( kind ) {
		err = refuse( "it is too late for that: your action phase is over" )
		return
	}
	player := &state.Players[ seat ]
	picked , ok := payFish( player.Fish , price )
	if !ok {
		err = refuse( "you do not have the fish for that" )
		return
	}
	resource := Resource( action.Resource )
	switch kind {
	case FishRobber:
		if !state.onBoard() {
			err = refuse( "the bandit is not on the island" )
			return
		}
	case FishPirate:
		if !state.pirateFishable( seat ) {
			err = refuse( "you cannot send the pirate away now" )
			return
		}
	case FishShip:
		if player.Ships == 0 {
			err = refuse( "you have no ships left" )
			return
		}
		if !state.shipSpot( seat , action.Edge , -1 ) {
			err = refuse( "you cannot build a ship there" )
			return
		}
	case FishSteal:
		if !has( state.fishVictims( seat ) , action.Target ) {
			err = refuse( "you cannot take a card from that player" )
			return
		}
	case FishResource:
		if resource < 0 {
			err = refuse( "choose a resource" )
			return
		}
		if state.Bank[ resource ] == 0 {
			err = refuse( "the bank does not have that" )
			return
		}
	case FishRoad:
		if player.Roads == 0 {
			err = refuse( "you have no roads left" )
			return
		}
		if !state.roadSpot( seat , action.Edge , -1 ) {
			err = refuse( "you cannot build a road there" )
			return
		}
	case FishCard:
		if state.Cities != nil {
			if !contains( state.fishCards() , action.Card ) {
				err = refuse( "choose a progress card still in its deck" )
				return
			}
		} else if state.cardsLeft() == 0 {
			err = refuse( "there are no development cards left" )
			return
		}
	case FishMarch:
		reach := false
		for _ , move := range state.fishMarches( seat ) {
			if move.From == action.From && ( has( move.Near , action.Edge ) || has( move.Far , action.Edge ) ) { reach = true }
		}
		if !reach {
			err = refuse( "choose one of your knights, and a free side up to 5 away that is not the castle's" )
			return
		}
	case FishBoost:
		if !state.boostable( seat ) {
			err = refuse( "you cannot spend fish on your wagon now" )
			return
		}
	case FishBridge:
		if player.Bridges == 0 {
			err = refuse( "you have no bridges left" )
			return
		}
		if !state.bridgeSpot( seat , action.Edge ) {
			err = refuse( "you cannot build a bridge there" )
			return
		}
	case FishPass:
		if !state.passable( seat ) {
			err = refuse( "there is no pirate to pay off now" )
			return
		}
	case FishSail:
		if !has( state.again( seat ) , action.Ship ) {
			err = refuse( "choose a ship of yours that has moved this turn, and only once" )
			return
		}
	}
	paid := 0
	kept := []int{}
	for i , worth := range player.Fish {
		if has( picked , i ) {
			paid += worth
			state.Fishing.Spent = append( state.Fishing.Spent , worth )
		} else {
			kept = append( kept , worth )
		}
	}
	player.Fish = kept
	args := map[ string ]any{ "buy": kind , "paid": paid }
	switch kind {
	case FishRobber:
		args[ "hex" ] = state.Board.Robber
		state.standBandit( -1 )
		state.log( seat , "spend_fish" , args )
	case FishPirate:
		args[ "hex" ] = state.Board.Pirate
		state.Board.Pirate = -1
		state.log( seat , "spend_fish" , args )
	case FishShip:
		args[ "edge" ] = action.Edge
		state.log( seat , "spend_fish" , args )
		state.placeShip( seat , action.Edge )
	case FishSteal:
		args[ "target" ] = action.Target
		state.log( seat , "spend_fish" , args )
		state.takeRandom( rng , seat , action.Target )
	case FishResource:
		player.Hand[ resource ]++
		state.Bank[ resource ]--
		args[ "resource" ] = action.Resource
		state.log( seat , "spend_fish" , args )
	case FishRoad:
		args[ "edge" ] = action.Edge
		state.Board.Edges[ action.Edge ].lay( seat , KindRoad )
		player.Roads--
		state.log( seat , "spend_fish" , args )
		state.riverRoad( seat , action.Edge )
		state.piecePlaced( seat , action.Edge )
		state.neutralRoad( seat )
	case FishMarch:
		args[ "from" ] , args[ "to" ] = action.From , action.Edge
		state.log( seat , "spend_fish" , args )
		state.Siege.Knights[ state.lanceAt( action.From ) ].Edge = action.Edge
		// One that marched this turn stays marked where it now stands.
		for i , edge := range state.Siege.Moved {
			if edge == action.From { state.Siege.Moved[ i ] = action.Edge }
		}
	case FishBoost:
		state.log( seat , "spend_fish" , args )
		state.boost( seat )
	case FishBridge:
		args[ "edge" ] = action.Edge
		state.log( seat , "spend_fish" , args )
		state.layBridge( seat , action.Edge )
	case FishPass:
		state.Explorers.Pass = true
		args[ "hex" ] = state.Explorers.Pirate
		state.log( seat , "spend_fish" , args )
	case FishSail:
		args[ "ship" ] = action.Ship
		state.log( seat , "spend_fish" , args )
		state.sailAgain( action.Ship )
	case FishCard:
		if state.Cities != nil {
			state.log( seat , "spend_fish" , args )
			track := progressTrack( action.Card )
			state.dealCard( seat , track , slices.Index( state.Cities.Decks[ track ] , action.Card ) )
			break
		}
		// Barbarian Attack's cards are played as they are bought.
		if state.siege() {
			state.log( seat , "spend_fish" , args )
			state.dealSiege( rng , seat )
			break
		}
		card := state.Deck[ 0 ]
		state.Deck = state.Deck[ 1: ]
		player.Dev = append( player.Dev , DevCard{ Kind: card , Turn: state.TurnNo } )
		entry := state.log( seat , "spend_fish" , args )
		entry.Private = map[ string ]any{ "card": card }
		entry.Only = []int{ seat }
	}
	return
}

// bootTargets is whom seat may hand the boot to: anyone with at least as many
// points, hidden cards not counted (T-7.4).
func ( state *State ) bootTargets( seat int ) ( seats []int ) {
	seats = []int{}
	if !state.fishing() || state.Fishing.Boot != seat { return }
	mine := state.Points( seat , false )
	for other := range state.Players {
		if other != seat && state.Points( other , false ) >= mine { seats = append( seats , other ) }
	}
	return
}

// passBoot is seat handing the boot on during its turn.
func ( state *State ) passBoot( seat int , target int ) ( err error ) {
	if err = state.fishTime(); err != nil { return }
	if state.Fishing.Boot != seat {
		err = refuse( "you do not have the old boot" )
		return
	}
	if !has( state.bootTargets( seat ) , target ) {
		err = refuse( "the boot can only go to a player with at least as many points" )
		return
	}
	state.Fishing.Boot = target
	state.log( seat , "pass_boot" , map[ string ]any{ "target": target } )
	return
}

// ---- bots ----------------------------------------------------------------------

// What a pip of fish is worth to a bot, in the units spotValue uses: a token
// is about half a resource.
const fishPipValue = 5

// fishMarchGain is how much better off a knight must be for a bot to move it
// with fish, as lanceValue counts: about what freeing a hex is worth.
const fishMarchGain = 10

// fishValue is what a settlement on vertex is worth beyond its resources in
// Fishing on Catan: the grounds and the lake it touches.
func ( state *State ) fishValue( vertex int ) ( value int ) {
	if !state.fishing() { return }
	for _ , ground := range state.Board.Grounds {
		if has( ground.Vertices , vertex ) { value += pips( ground.Number ) * fishPipValue }
	}
	for _ , hex := range state.Board.Vertices[ vertex ].Hexes {
		if state.Board.Hexes[ hex ].Terrain == Lake { value += state.Board.Hexes[ hex ].pips() * fishPipValue }
	}
	return
}

// botFish is a purchase or a boot pass worth making now, if any. The boot
// goes to the leader; the bandit off one of the bot's hexes; a card or a road
// when the tokens would otherwise be wasted at the limit; a resource that
// completes the next build.
func ( state *State ) botFish( p *BotProfile , seat int ) ( action Action , ok bool ) {
	if state.fishTime() != nil || seat != state.Actor { return }
	if targets := state.bootTargets( seat ); len( targets ) > 0 {
		best := targets[ 0 ]
		for _ , other := range targets {
			if state.Points( other , false ) > state.Points( best , false ) { best = other }
		}
		action , ok = Action{ Type: ActPassBoot , Target: best } , true
		return
	}
	buy := func( kind string ) bool { return state.fishBuyable( seat , kind ) }
	if robber := state.Board.Robber; robber >= 0 && buy( FishRobber ) {
		for _ , vertex := range state.Board.Hexes[ robber ].Vertices {
			if state.Board.Vertices[ vertex ].Owner == seat && state.Board.Hexes[ robber ].pips() > 0 {
				action , ok = Action{ Type: ActSpendFish , Fish: FishRobber } , true
				return
			}
		}
	}
	if buy( FishPirate ) && state.shipsBeside( seat , state.Board.Pirate ) > 0 {
		action , ok = Action{ Type: ActSpendFish , Fish: FishPirate } , true
		return
	}
	if state.Phase != PhaseMain || state.marching() { return }
	if buy( FishMarch ) {
		if move , gain := state.botRide( seat , state.fishMarches( seat ) , 0 ); gain >= fishMarchGain {
			action , ok = Action{ Type: ActSpendFish , Fish: FishMarch , From: move.From , Edge: move.Edge } , true
			return
		}
	}
	if buy( FishBridge ) {
		if edge := state.botBridge( seat ); edge >= 0 {
			action , ok = Action{ Type: ActSpendFish , Fish: FishBridge , Edge: edge } , true
			return
		}
	}
	if buy( FishCard ) {
		action , ok = Action{ Type: ActSpendFish , Fish: FishCard } , true
		for _ , kind := range state.fishCards() {
			if action.Card == "" || progressWorth( kind ) > progressWorth( action.Card ) { action.Card = kind }
		}
		return
	}
	player := state.Players[ seat ]
	if buy( FishResource ) {
		for _ , goal := range state.botGoals( p , seat ) {
			short := Res{}
			for r := 0; r < NumResources; r++ { short[ r ] = max( 0 , goal.cost[ r ] - player.Hand[ r ] ) }
			if short.Total() != 1 { continue }
			for r := 0; r < NumResources; r++ {
				if short[ r ] > 0 && state.Bank[ r ] > 0 {
					action , ok = Action{ Type: ActSpendFish , Fish: FishResource , Resource: ResourceNames[ r ] } , true
					return
				}
			}
		}
	}
	if len( player.Fish ) < FishLimit { return }
	if buy( FishRoad ) || buy( FishShip ) {
		if way := state.botRoute( p , seat , -1 ); way.edge >= 0 && state.fits( seat , way , -1 ) {
			action , ok = Action{ Type: ActSpendFish , Fish: FishRoad , Edge: way.edge } , true
			if way.ship { action.Fish = FishShip }
			return
		}
	}
	if buy( FishSteal ) {
		victims := state.fishVictims( seat )
		best := victims[ 0 ]
		for _ , other := range victims {
			if state.threat( p , other ) > state.threat( p , best ) { best = other }
		}
		action , ok = Action{ Type: ActSpendFish , Fish: FishSteal , Target: best } , true
		return
	}
	if buy( FishResource ) {
		action , ok = Action{ Type: ActSpendFish , Fish: FishResource , Resource: ResourceNames[ state.botMostWanted( p , seat ) ] } , true
		if state.Bank[ Resource( action.Resource ) ] == 0 { ok = false }
	}
	return
}
