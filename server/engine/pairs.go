package engine

import (
	rand "math/rand/v2"
)

// Two Traders & Barbarians scenarios played together (docs/spec/06, X-1 to
// X-10), on the 3-4 player island. The sheets change little beyond the board,
// so each scenario's own file still carries its rules: State.rivers,
// State.fishing and the rest are true for both scenarios of a pair, and what a
// pair changes is said where the rule is. This file has the list of pairs, the
// boards, and Barbarian Attack with Traders & Barbarians (X-1), whose
// barbarians stand on a hex and beside one of its paths at once.

// ScenarioPairs is the pairs there are, each in the order of Scenarios, and
// the points it is played to: the sheet's, or else the higher of the parts'
// (X-0.1).
var ScenarioPairs = map[ [ 2 ]string ]int{
	{ ScenarioFishing , ScenarioRivers }:      WinningPoints ,     // X-6
	{ ScenarioFishing , ScenarioTrains }:      12 ,                // X-5
	{ ScenarioFishing , ScenarioBarbarians }:  SiegeWinPoints ,    // X-4
	{ ScenarioFishing , ScenarioCommerce }:    CommerceWinPoints , // X-7
	{ ScenarioRivers , ScenarioTrains }:       TrainsWinPoints ,   // X-9
	{ ScenarioRivers , ScenarioBarbarians }:   SiegeWinPoints ,    // X-8
	{ ScenarioRivers , ScenarioCommerce }:     CommerceWinPoints , // X-10
	{ ScenarioTrains , ScenarioBarbarians }:   SiegeWinPoints ,    // X-2
	{ ScenarioTrains , ScenarioCommerce }:     15 ,                // X-3
	{ ScenarioBarbarians , ScenarioCommerce }: 14 ,                // X-1
}

// Plays is whether id is one of the scenarios in these options.
func ( options Options ) Plays( id string ) ( result bool ) {
	result = id != "" && ( options.Scenario == id || options.Scenario2 == id )
	return
}

// pair is the two scenarios as ScenarioPairs has them.
func ( options Options ) pair() ( key [ 2 ]string ) {
	key = [ 2 ]string{ options.Scenario , options.Scenario2 }
	return
}

// orderScenarios puts the two scenarios in the order of Scenarios, the only
// one first.
func ( options *Options ) orderScenarios() {
	place := func( id string ) ( at int ) {
		at = len( Scenarios )
		for i , known := range Scenarios {
			if known == id { at = i }
		}
		return
	}
	if place( options.Scenario2 ) < place( options.Scenario ) { options.Scenario , options.Scenario2 = options.Scenario2 , options.Scenario }
}

// ---- the boards ----------------------------------------------------------------

// pairPlan is a pair's island, as hex indexes in buildGrid order on the 19
// hexes: the river strips, the commodity hexes and which of them produce, the
// oasis and the castle (-1 for none), whether a lake lies beside the oasis,
// and what the other hexes are dealt: land, or with Barbarian Attack outer to
// the coast and inner to the middle. The numbers are set hex by hex, or else
// discs to deal. joined is the numbers put beside another once the rest lie:
// each the number, and the one whose hex it shares. spots is the fishing
// grounds.
type pairPlan struct {
	strips  [][]riverHex
	places  []commercePlace
	making  map[ string ]string
	oasis   int
	castle  int
	lake    bool
	land    map[ string ]int
	outer   map[ string ]int
	inner   map[ string ]int
	set     []int
	discs   []int
	joined  [][ 2 ]int
	spots   [][ 2 ]int
}

// commodityLand is the terrain a commodity hex with a number counts as (X-3,
// X-10).
var commodityLand = map[ string ]string{ Palace: Pasture , Quarry: Hills , Glassworks: Forest }

// middleHex is the middle of the island, and cornerHex the coastal hex where
// Barbarian Attack has its desert.
const (
	middleHex = 9
	cornerHex = 2
)

// discsWithout is the base game's numbers but for these.
func discsWithout( gone ...int ) ( discs []int ) {
	for _ , number := range standardLayout.numbers {
		if !has( gone , number ) { discs = append( discs , number ) }
	}
	return
}

// pairPlans is the island of every pair in ScenarioPairs.
var pairPlans = map[ [ 2 ]string ]pairPlan{
	// X-6: the rivers' island with the fishing grounds, and no lake.
	{ ScenarioFishing , ScenarioRivers }: {
		strips: riversSmall.strips , oasis: -1 , castle: -1 ,
		land: riversSmall.open , discs: discsWithout( 2 ) , joined: [][ 2 ]int{ { 2 , 12 } } ,
		spots: fishingSmall.spots ,
	},
	// X-5: the lake in place of a forest, beside the oasis.
	{ ScenarioFishing , ScenarioTrains }: {
		oasis: middleHex , castle: -1 , lake: true ,
		land: map[ string ]int{ Hills: 3 , Forest: 3 , Pasture: 4 , Fields: 4 , Mountains: 3 } ,
		discs: discsWithout( 12 ) , joined: [][ 2 ]int{ { 12 , 2 } } ,
		spots: fishingSmall.spots ,
	},
	// X-4: Barbarian Attack's island with the fishing grounds, and no lake.
	{ ScenarioFishing , ScenarioBarbarians }: {
		oasis: -1 , castle: siegeSmall.castles[ 0 ] ,
		outer: siegeSmall.outer , inner: siegeSmall.inner , set: siegeSmall.numbers ,
		spots: fishingSmall.spots ,
	},
	// X-7: the trade island with the fishing grounds, and no lake. One ground
	// lies a hex over from its usual place: there it would touch the quarry,
	// whose coast is closed.
	{ ScenarioFishing , ScenarioCommerce }: {
		places: commerceSmall.places , oasis: -1 , castle: -1 ,
		land: commerceSmall.land , discs: commerceSmall.discs ,
		spots: [][ 2 ]int{ { -1 , -9 } , { 5 , -3 } , { 5 , 3 } , { -1 , 9 } , { -4 , 6 } , { -4 , -6 } } ,
	},
	// X-9: the rivers as usual and the oasis between them. The 2 and the 12
	// join the two 3s.
	{ ScenarioRivers , ScenarioTrains }: {
		strips: riversSmall.strips , oasis: middleHex , castle: -1 ,
		land: map[ string ]int{ Hills: 1 , Forest: 4 , Pasture: 2 , Fields: 3 , Mountains: 1 } ,
		discs: discsWithout( 2 , 12 ) , joined: [][ 2 ]int{ { 2 , 3 } , { 12 , 3 } } ,
	},
	// X-8: the long river from the castle across to where the desert was, the
	// short one beside it down the east coast to where the 2 was.
	{ ScenarioRivers , ScenarioBarbarians }: {
		strips: [][]riverHex{
			{ { -1 , 3 , Mountains , 0 } , { 0 , 0 , Hills , 0 } , { 1 , -3 , Pasture , 0 } , { 2 , -6 , Swamp , 0 } },
			{ { 4 , 0 , Mountains , 3 } , { 3 , 3 , Hills , 3 } , { 2 , 6 , Swamp , 3 } },
		},
		oasis: -1 , castle: siegeSmall.castles[ 0 ] ,
		land: map[ string ]int{ Hills: 1 , Forest: 3 , Pasture: 2 , Fields: 4 , Mountains: 1 } ,
		set: siegeSmall.numbers , joined: [][ 2 ]int{ { 2 , 12 } } ,
	},
	// X-10: the rivers as usual pass between the commodity hexes, which have
	// numbers and produce.
	{ ScenarioRivers , ScenarioCommerce }: {
		strips: riversSmall.strips , places: commerceSmall.places , making: commodityLand , oasis: -1 , castle: -1 ,
		land: map[ string ]int{ Hills: 1 , Forest: 3 , Pasture: 1 , Fields: 3 , Mountains: 1 } ,
		discs: discsWithout( 2 ) , joined: [][ 2 ]int{ { 2 , 12 } } ,
	},
	// X-2: the oasis on the coast, where the desert was, so a train has two
	// places to start.
	{ ScenarioTrains , ScenarioBarbarians }: {
		oasis: cornerHex , castle: siegeSmall.castles[ 0 ] ,
		outer: siegeSmall.outer , inner: siegeSmall.inner , set: siegeSmall.numbers ,
	},
	// X-3: every hex but the oasis has a number.
	{ ScenarioTrains , ScenarioCommerce }: {
		places: commerceSmall.places , making: commodityLand , oasis: middleHex , castle: -1 ,
		land: map[ string ]int{ Hills: 2 , Forest: 3 , Pasture: 3 , Fields: 4 , Mountains: 3 } ,
		discs: discsWithout() ,
	},
	// X-1: Barbarian Attack's island with the commodity hexes where the
	// desert, the 12 and the 2 were. The quarry has no number.
	{ ScenarioBarbarians , ScenarioCommerce }: {
		places: commerceSmall.places , making: map[ string ]string{ Palace: Pasture , Glassworks: Forest } , oasis: -1 , castle: siegeSmall.castles[ 0 ] ,
		outer: map[ string ]int{ Hills: 2 , Forest: 1 , Pasture: 2 , Fields: 2 , Mountains: 1 } , inner: siegeSmall.inner , set: siegeSmall.numbers ,
	},
}

// dealTerrain is these terrains, shuffled.
func dealTerrain( rng *rand.Rand , counts map[ string ]int ) ( list []string ) {
	for _ , name := range []string{ Forest , Pasture , Fields , Hills , Mountains } {
		for i := 0; i < counts[ name ]; i++ { list = append( list , name ) }
	}
	rng.Shuffle( len( list ) , func( i int , j int ) { list[ i ] , list[ j ] = list[ j ] , list[ i ] } )
	return
}

// NewPairBoard lays out the island of a pair of scenarios, named as in
// ScenarioPairs. The bandit starts on a swamp when there are rivers, or off
// the island, where it stays with Barbarian Attack and Traders & Barbarians.
func NewPairBoard( rng *rand.Rand , pair [ 2 ]string ) ( board Board ) {
	plan := pairPlans[ pair ]
	board = buildGrid( standardLayout.rows )
	board.Robber , board.Pirate = -1 , -1
	swamp := board.layRivers( plan.strips )
	if plan.castle < 0 && len( plan.places ) == 0 { board.Robber = swamp }
	if plan.oasis >= 0 { board.Hexes[ plan.oasis ].Terrain = WateringHole }
	if plan.castle >= 0 { board.Hexes[ plan.castle ].Terrain = CastleHex }
	// The Barbarian Attack island keeps its desert unless something took it.
	if plan.set != nil && plan.places == nil && plan.strips == nil && plan.oasis < 0 { board.Hexes[ cornerHex ].Terrain = Desert }
	for _ , place := range plan.places {
		hex := &board.Hexes[ place.hex ]
		hex.Terrain , hex.Yields = place.kind , plan.making[ place.kind ]
	}
	near := board.neighbors()
	if plan.lake {
		beside := near[ plan.oasis ]
		hex := &board.Hexes[ beside[ rng.IntN( len( beside ) ) ] ]
		hex.Terrain , hex.Lake = Lake , append( []int{} , LakeNumbers... )
	}
	land , outer := dealTerrain( rng , plan.land ) , dealTerrain( rng , plan.outer )
	if plan.inner != nil { land = dealTerrain( rng , plan.inner ) }
	for i := range board.Hexes {
		hex := &board.Hexes[ i ]
		if hex.Terrain != "" { continue }
		if len( near[ i ] ) < 6 && plan.outer != nil {
			hex.Terrain , outer = outer[ 0 ] , outer[ 1: ]
		} else {
			hex.Terrain , land = land[ 0 ] , land[ 1: ]
		}
	}
	if plan.set != nil {
		for i := range board.Hexes {
			if board.Hexes[ i ].Terrain != Swamp { board.Hexes[ i ].Number = plan.set[ i ] }
		}
	} else {
		placeNumbers( &board , rng , plan.discs )
	}
	for _ , join := range plan.joined {
		for i := range board.Hexes {
			hex := &board.Hexes[ i ]
			if hex.Number == join[ 1 ] && hex.Second == 0 {
				hex.Second = join[ 0 ]
				break
			}
		}
	}
	skip := map[ int ]bool{}
	if plan.spots != nil { skip = board.addGrounds( rng , plan.spots , fishingSmall.numbers ) }
	for i := range board.Edges {
		for _ , place := range plan.places {
			if hexes := board.Edges[ i ].Hexes; len( hexes ) == 1 && hexes[ 0 ] == place.hex { skip[ i ] = true }
		}
	}
	placeHarborsAvoiding( &board , rng , standardLayout.harbors , skip )
	for _ , place := range plan.places { board.addPlaza( place.hex , place.kind , false ) }
	return
}

// ---- Barbarian Attack with Traders & Barbarians (X-1) ----------------------------

// In this pair every barbarian on the island is in both scenarios' books:
// Siege.Camps counts those on each hex, and Commerce.Raiders has one entry for
// each with the path it stands beside, -1 in the middle of the hex, its hex in
// Commerce.Homes.

// Kinds of choice of this pair.
const (
	ChoicePost = "post" // edge: the path of hex Other a barbarian that came there stands beside
	ChoicePush = "push" // hex: where a barbarian the wagon drove off goes
)

// posted is whether the game is Barbarian Attack with Traders & Barbarians.
func ( state *State ) posted() ( result bool ) {
	result = state.siege() && state.commerce()
	return
}

// field is the hexes barbarians fight over: the coast, and with Traders &
// Barbarians every hex with a number, since Treason and the wagons can send
// them inland.
func ( state *State ) field() ( hexes []int ) {
	hexes = append( hexes , state.Siege.Coast... )
	if !state.posted() { return }
	for i , hex := range state.Board.Hexes {
		if hex.Number > 0 && !has( hexes , i ) { hexes = append( hexes , i ) }
	}
	return
}

// postedStart enters the first barbarians, in the middle of their hexes.
func ( state *State ) postedStart() {
	for hex , count := range state.Siege.Camps {
		for i := 0; i < count; i++ {
			state.Commerce.Raiders = append( state.Commerce.Raiders , -1 )
			state.Commerce.Homes = append( state.Commerce.Homes , hex )
		}
	}
}

// encamp puts a barbarian from the supply, or one being moved, on hex. It
// waits for its path (nextPost) when it has one.
func ( state *State ) encamp( hex int ) {
	state.Siege.Camps[ hex ]++
	if !state.posted() { return }
	commerce := state.Commerce
	commerce.Raiders , commerce.Homes = append( commerce.Raiders , -1 ) , append( commerce.Homes , hex )
	commerce.Posts = append( commerce.Posts , len( commerce.Raiders ) - 1 )
}

// decamp takes a barbarian off hex for seat: one on a road of seat's if there
// is one, else one beside another path, else one in the middle.
func ( state *State ) decamp( seat int , hex int ) {
	state.Siege.Camps[ hex ]--
	if !state.posted() { return }
	pick , best := -1 , -1
	for i , home := range state.Commerce.Homes {
		if home != hex { continue }
		worth , edge := 0 , state.Commerce.Raiders[ i ]
		if edge >= 0 {
			worth = 1
			if state.Board.Edges[ edge ].Owner == seat { worth = 2 }
		}
		if worth > best { pick , best = i , worth }
	}
	if pick >= 0 { state.strike( pick ) }
}

// clearCamp takes every barbarian off hex.
func ( state *State ) clearCamp( hex int ) {
	state.Siege.Camps[ hex ] = 0
	if !state.posted() { return }
	for i := len( state.Commerce.Homes ) - 1; i >= 0; i-- {
		if state.Commerce.Homes[ i ] == hex { state.strike( i ) }
	}
}

// strike takes a barbarian out of Raiders and Homes.
func ( state *State ) strike( index int ) {
	commerce := state.Commerce
	commerce.Raiders = append( append( []int{} , commerce.Raiders[ :index ]... ) , commerce.Raiders[ index + 1: ]... )
	commerce.Homes = append( append( []int{} , commerce.Homes[ :index ]... ) , commerce.Homes[ index + 1: ]... )
}

// postSpots is the paths of hex a barbarian may stand beside: its sides, but
// for closed ones, and the ways to its plaza, with no barbarian yet.
func ( state *State ) postSpots( hex int ) ( edges []int ) {
	edges = []int{}
	for i , edge := range state.Board.Edges {
		if has( edge.Hexes , hex ) && !state.Board.closedSide( i ) && state.raiderAt( i ) < 0 { edges = append( edges , i ) }
	}
	return
}

// nextPost has the actor choose the path of the next barbarian waiting for
// one; with none free it stays in the middle of its hex. asked is whether
// there is something to wait for.
func ( state *State ) nextPost() ( asked bool ) {
	if !state.posted() { return }
	commerce := state.Commerce
	for len( commerce.Posts ) > 0 {
		hex := commerce.Homes[ commerce.Posts[ 0 ] ]
		if spots := state.postSpots( hex ); len( spots ) > 0 {
			state.ask( Choice{ Kind: ChoicePost , Seat: state.Actor , Other: hex , Spots: spots } )
			asked = true
			return
		}
		commerce.Posts = commerce.Posts[ 1: ]
	}
	commerce.Posts = nil
	return
}

// pushSpots is the hexes a barbarian may be driven to: any of the field with
// room.
func ( state *State ) pushSpots() ( hexes []int ) {
	hexes = []int{}
	for _ , hex := range state.field() {
		if state.Siege.Camps[ hex ] < SiegeFull { hexes = append( hexes , hex ) }
	}
	return
}

// pushRaider starts sending the barbarian seat's wagon drove off elsewhere.
func ( state *State ) pushRaider( seat int , edge int ) {
	commerce := state.Commerce
	index := state.raiderAt( edge )
	hex := commerce.Homes[ index ]
	state.Siege.Camps[ hex ]--
	commerce.Raiders[ index ] , commerce.Homes[ index ] = -1 , -1
	commerce.Raid = &Raid{ Seat: seat , From: index }
	state.ask( Choice{ Kind: ChoicePush , Seat: seat , Other: edge , Spots: state.pushSpots() } )
}

// choosePair answers this pair's choices; handled is false for other kinds.
func ( state *State ) choosePair( choice Choice , action Action ) ( handled bool , err error ) {
	switch choice.Kind {
	case ChoicePost:
		handled = true
		if !has( choice.Spots , action.Edge ) {
			err = refuse( "choose one of the sides shown" )
			return
		}
		commerce := state.Commerce
		commerce.Raiders[ commerce.Posts[ 0 ] ] = action.Edge
		commerce.Posts = commerce.Posts[ 1: ]
		state.log( choice.Seat , "post" , map[ string ]any{ "hex": choice.Other , "edge": action.Edge } )
		// A Treason card may have another barbarian to move.
		if !state.nextPost() { state.nextBribe() }
	case ChoicePush:
		handled = true
		if !has( choice.Spots , action.Hex ) {
			err = refuse( "choose one of the hexes shown" )
			return
		}
		commerce := state.Commerce
		index := commerce.Raid.From
		commerce.Raid = nil
		commerce.Homes[ index ] = action.Hex
		commerce.Posts = append( commerce.Posts , index )
		state.Siege.Camps[ action.Hex ]++
		args := map[ string ]any{ "hex": action.Hex }
		if state.Siege.Camps[ action.Hex ] == SiegeFull { args[ "conquered" ] = true }
		state.log( choice.Seat , "push" , args )
		state.nextPost()
	}
	return
}

// anyPair is an answer always allowed: the first spot.
func ( state *State ) anyPair( choice Choice , action *Action ) ( handled bool ) {
	handled = true
	switch choice.Kind {
	case ChoicePost:
		action.Edge = first( choice.Spots )
	case ChoicePush:
		action.Hex = first( choice.Spots )
	default:
		handled = false
	}
	return
}

// botPairChoice puts a barbarian where it does the rivals most harm: on their
// hexes, then on their roads.
func ( state *State ) botPairChoice( p *BotProfile , choice Choice , action *Action ) ( handled bool ) {
	if handled = state.anyPair( choice , action ); !handled { return }
	seat := choice.Seat
	best , score := -1 , 0
	for _ , spot := range choice.Spots {
		worth := 0
		if choice.Kind == ChoicePost {
			worth = state.raiderWorth( p , seat , spot , false )
		} else {
			worth = 3 * state.rivalStake( seat , spot ) - 6 * state.siegeStake( seat , spot ) + state.Siege.Camps[ spot ]
		}
		if best < 0 || worth > score { best , score = spot , worth }
	}
	if choice.Kind == ChoicePost { action.Edge = best } else { action.Hex = best }
	return
}
