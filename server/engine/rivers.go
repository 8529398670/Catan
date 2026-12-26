package engine

import (
	rand "math/rand/v2"
)

// Rivers of Catan (docs/spec/04, T-8), a scenario on the base island, with a bigger
// one for five and six seats (T-12.4).
// Two rivers (three on the bigger island) run across it; a road or settlement on a river hex
// pays gold, bridges cross the river and pay more, and the gold totals
// decide who holds the Wealthiest tile (+1) and the Poor tiles (-2 each).
//
// The river leaves every river hex by one side (from the rulebooks' setup
// pictures), into the next hex of its strip or, from the last one, into the
// sea. Those sides are the bridge sites (Board.Bridges): seven, as the 2020
// rulebook counts, or ten on the bigger island. Roads never go on them.

// ScenarioRivers is the Options.Scenarios id for Rivers of Catan.
const ScenarioRivers = "rivers"

// Scenarios is every scenario's id, in the order the page lists them.
var Scenarios = []string{ ScenarioFishing , ScenarioRivers , ScenarioTrains , ScenarioBarbarians , ScenarioCommerce , ScenarioLandHo , ScenarioPirateLairs , ScenarioFish , ScenarioSpices , ScenarioVoyage }

// ScenarioWinPoints is the points a scenario is played to when the host sets
// none, without the harbor masters award; 0 for the usual.
func ScenarioWinPoints( id string ) ( points int ) {
	switch id {
	case ScenarioTrains:
		points = TrainsWinPoints
	case ScenarioBarbarians:
		points = SiegeWinPoints
	case ScenarioCommerce:
		points = CommerceWinPoints
	case ScenarioLandHo:
		points = LandHoWinPoints
	case ScenarioPirateLairs:
		points = PirateLairsWinPoints
	case ScenarioFish:
		points = FishWinPoints
	case ScenarioSpices:
		points = SpiceWinPoints
	case ScenarioVoyage:
		points = VoyageWinPoints
	}
	return
}

// ScenarioMaxSeats is the most seats scenario id takes: all have a board for
// five and six (T-12, E-22) but Land Ho!.
func ScenarioMaxSeats( id string ) ( seats int ) {
	seats = 6
	if id == ScenarioLandHo { seats = ScenarioSeats }
	return
}

// ValidScenario is whether id names a scenario.
func ValidScenario( id string ) ( result bool ) {
	for _ , known := range Scenarios {
		if known == id { result = true }
	}
	return
}

const (
	// Swamp is a river hex that produces nothing.
	Swamp = "swamp"
	// KindBridge is a bridge on an edge: a road that only goes on a bridge
	// site.
	KindBridge = "bridge"

	PiecesBridges = 3
	// What a piece on a river hex pays, and a bridge.
	RiverGold  = 1
	BridgeGold = 3
	// BridgeGoldTrade is BridgeGold with Traders & Barbarians (X-10).
	BridgeGoldTrade = 2
	// What the wealth tiles are worth.
	WealthiestWorth = 1
	PoorWorth       = 2
	// ScenarioSeats is the most seats a 3-4 player board takes; with more a
	// scenario uses its 5-6 player one, if it has one (ScenarioMaxSeats).
	ScenarioSeats = 4
)

var CostBridge = Res{ 1 , 2 , 0 , 0 , 0 }

// riverHex is one hex of a river strip, by its board coordinates, and the
// side the river leaves it by: side n is the one from corner n to the next,
// so 0 is the upper right and they go clockwise.
type riverHex struct {
	x , y   int
	terrain string
	out     int // -1 when it ends there, inland (X-11)
}

// riversPlan is the scenario's island for a number of seats: its size, the
// river strips, each from its source down to the sea, what the other hexes are
// dealt, and whether the 2 shares the 12's hex. The bandit starts on the last
// strip's swamp.
type riversPlan struct {
	size   layout
	strips [][]riverHex
	open   map[ string ]int
	shared bool
}

// riversSmall is T-8.1: the four-hex strip on the left, the three-hex one on
// the right.
var riversSmall = riversPlan{
	size: standardLayout,
	strips: [][]riverHex{
		{ { -3 , -3 , Mountains , 2 } , { -2 , 0 , Hills , 2 } , { -1 , 3 , Pasture , 2 } , { 0 , 6 , Swamp , 3 } },
		{ { 1 , -3 , Mountains , 2 } , { 2 , 0 , Hills , 2 } , { 3 , 3 , Swamp , 1 } },
	},
	open: map[ string ]int{ Hills: 1 , Forest: 4 , Pasture: 2 , Fields: 4 , Mountains: 1 },
	shared: true,
}

// riversLarge is T-12.4, for five and six: the three-hex strip runs up to the
// north coast, the 5-6 one east to the sea, and the four-hex one south.
var riversLarge = riversPlan{
	size: largeLayout,
	strips: [][]riverHex{
		{ { -2 , -3 , Mountains , 0 } , { -1 , -6 , Hills , 0 } , { 0 , -9 , Swamp , 5 } },
		{ { 1 , 0 , Mountains , 1 } , { 3 , 0 , Pasture , 1 } , { 5 , 0 , Pasture , 0 } },
		{ { -3 , 0 , Mountains , 2 } , { -2 , 3 , Hills , 2 } , { -1 , 6 , Pasture , 2 } , { 0 , 9 , Swamp , 3 } },
	},
	open: map[ string ]int{ Hills: 3 , Forest: 6 , Pasture: 3 , Fields: 6 , Mountains: 2 },
}

// NewRiversBoard lays out the Rivers of Catan island for this many seats: the
// river strips in their places, the rest at random, the numbers on every hex
// but the swamps (with up to four seats the 2 shares the 12's hex), and the
// robber on a swamp.
func NewRiversBoard( rng *rand.Rand , seats int ) ( board Board ) {
	plan := riversSmall
	if seats > ScenarioSeats { plan = riversLarge }
	board = buildGrid( plan.size.rows )
	board.Robber , board.Pirate = -1 , -1
	board.Robber = board.layRivers( plan.strips )
	terrains := []string{}
	for _ , name := range []string{ Forest , Pasture , Fields , Hills , Mountains } {
		for i := 0; i < plan.open[ name ]; i++ { terrains = append( terrains , name ) }
	}
	rng.Shuffle( len( terrains ) , func( i int , j int ) { terrains[ i ] , terrains[ j ] = terrains[ j ] , terrains[ i ] } )
	for i := range board.Hexes {
		if board.Hexes[ i ].Terrain != "" { continue }
		board.Hexes[ i ].Terrain , terrains = terrains[ 0 ] , terrains[ 1: ]
	}
	// The 2 is set aside, then joins the 12 (T-8.1).
	numbers := []int{}
	for _ , number := range plan.size.numbers {
		if number != 2 || !plan.shared { numbers = append( numbers , number ) }
	}
	placeNumbers( &board , rng , numbers )
	for i := range board.Hexes {
		if plan.shared && board.Hexes[ i ].Number == 12 { board.Hexes[ i ].Second = 2 }
	}
	placeHarbors( &board , rng , plan.size.harbors )
	return
}

// layRivers puts the river strips on the board with their bridge sites, and
// returns the last strip's swamp, -1 without any.
func ( board *Board ) layRivers( strips [][]riverHex ) ( swamp int ) {
	swamp = -1
	at := map[ [ 2 ]int ]int{}
	for i , hex := range board.Hexes { at[ [ 2 ]int{ hex.X , hex.Y } ] = i }
	for _ , strip := range strips {
		for _ , place := range strip {
			index := at[ [ 2 ]int{ place.x , place.y } ]
			hex := &board.Hexes[ index ]
			hex.Terrain , hex.River = place.terrain , true
			if place.out >= 0 { board.Bridges = append( board.Bridges , board.edgeBetween( hex.Vertices[ place.out ] , hex.Vertices[ ( place.out + 1 ) % 6 ] ) ) }
			if place.terrain == Swamp { swamp = index }
		}
	}
	return
}

// edgeBetween is the edge joining two vertices, -1 for none.
func ( board *Board ) edgeBetween( a int , b int ) ( index int ) {
	index = -1
	for _ , edge := range board.Vertices[ a ].Edges {
		if board.Edges[ edge ].other( a ) == b { index = edge }
	}
	return
}

// bridgeSite is whether edge is one a bridge goes on.
func ( board *Board ) bridgeSite( edge int ) ( result bool ) {
	result = has( board.Bridges , edge )
	return
}

// onRiver is whether any of these hexes is a river hex.
func ( board *Board ) onRiver( hexes []int ) ( result bool ) {
	for _ , hex := range hexes {
		if board.Hexes[ hex ].River { result = true }
	}
	return
}

// rivers is whether the game is Rivers of Catan.
func ( state *State ) rivers() ( result bool ) {
	result = state.Options.Plays( ScenarioRivers )
	return
}

// startRivers gives each player their bridges and turns gold on.
func ( state *State ) startRivers() {
	state.GoldOn = true
	for i := range state.Players { state.Players[ i ].Bridges = PiecesBridges }
}

// earn pays seat gold for a piece just built and logs it.
func ( state *State ) earn( seat int , gold int ) {
	if gold <= 0 { return }
	state.Players[ seat ].Gold += gold
	state.log( seat , "river_gold" , map[ string ]any{ "gold": gold } )
}

// riverPays is whether roads and settlements on the river pay: not with all
// five scenarios (X-11).
func ( state *State ) riverPays() ( result bool ) {
	result = state.rivers() && !state.ultimate()
	return
}

// riverRoad pays for a road on an edge of a river hex (T-8.2, T-8.4), or a ship
// (X-15).
func ( state *State ) riverRoad( seat int , edge int ) {
	if state.riverPays() && state.Board.onRiver( state.Board.Edges[ edge ].Hexes ) { state.earn( seat , RiverGold ) }
}

// riverToll is what taking up a road or ship on edge costs in Rivers of Catan
// (X-21, X-15).
func ( state *State ) riverToll( edge int ) ( gold int ) {
	if state.riverPays() && state.Board.onRiver( state.Board.Edges[ edge ].Hexes ) { gold = RiverGold }
	return
}

// riverSettlement pays for a settlement on a corner of a river hex.
func ( state *State ) riverSettlement( seat int , vertex int ) {
	if state.riverPays() && state.Board.onRiver( state.Board.Vertices[ vertex ].Hexes ) { state.earn( seat , RiverGold ) }
}

// bridgeSpot is whether seat may build a bridge on edge: an empty bridge
// site joined to seat's own road, bridge or building, not through a rival's
// building nor by a damaged road (T-4.3.1).
func ( state *State ) bridgeSpot( seat int , edge int ) ( result bool ) {
	board := &state.Board
	if !state.rivers() || edge < 0 || edge >= len( board.Edges ) || board.Edges[ edge ].Owner >= 0 || board.Edges[ edge ].Neutral || !board.bridgeSite( edge ) || state.overrunEdge( edge ) { return }
	result = state.joins( seat , edge , -1 , false )
	return
}

func ( state *State ) bridgeSpots( seat int ) ( spots []int ) {
	spots = []int{}
	if !state.rivers() { return }
	for _ , edge := range state.Board.Bridges {
		if state.bridgeSpot( seat , edge ) { spots = append( spots , edge ) }
	}
	return
}

// buildBridge is seat building a bridge (T-8.3): it is paid for, earns
// BridgeGold, and counts as a road for the longest route.
func ( state *State ) buildBridge( seat int , edge int ) ( err error ) {
	if !state.rivers() {
		err = refuse( "this game has no bridges" )
		return
	}
	if err = state.mainPhase(); err != nil { return }
	player := &state.Players[ seat ]
	if player.Bridges == 0 {
		err = refuse( "you have no bridges left" )
		return
	}
	if !state.bridgeSpot( seat , edge ) {
		err = refuse( "you cannot build a bridge there" )
		return
	}
	if err = state.pay( seat , CostBridge ); err != nil { return }
	state.log( seat , "build_bridge" , map[ string ]any{ "edge": edge } )
	state.layBridge( seat , edge )
	return
}

// layBridge is a bridge of seat's, paid for, going up on edge, and the gold it
// earns.
func ( state *State ) layBridge( seat int , edge int ) {
	state.Board.Edges[ edge ].lay( seat , KindBridge )
	state.Players[ seat ].Bridges--
	gold := BridgeGold
	if state.commerce() && !state.ultimate() { gold = BridgeGoldTrade }
	state.earn( seat , gold )
	state.piecePlaced( seat , edge )
	state.neutralBridge( seat )
}

// wealth is whether seat holds the Wealthiest tile (strictly the most gold)
// and a Poor tile (tied for the least, everyone at 0 included) (T-8.5). There
// are no Poor tiles with a scenario that spends or pays gold of its own (X-8,
// X-10), but for all five together (X-11).
func ( state *State ) wealth( seat int ) ( wealthiest bool , poor bool ) {
	if !state.rivers() { return }
	gold := state.Players[ seat ].Gold
	wealthiest , poor = true , true
	for other , player := range state.Players {
		if other == seat { continue }
		if player.Gold >= gold { wealthiest = false }
		if player.Gold < gold { poor = false }
	}
	if ( state.siege() || state.commerce() ) && !state.ultimate() { poor = false }
	return
}

// wealthPoints is what the wealth tiles add to seat's points.
func ( state *State ) wealthPoints( seat int ) ( points int ) {
	wealthiest , poor := state.wealth( seat )
	if wealthiest { points += WealthiestWorth }
	if poor { points -= PoorWorth }
	return
}

// ---- bots ----------------------------------------------------------------------

// What a gold coin is worth to a bot, in the tenths of a pip spotValue uses.
const riverGoldValue = 12

// riverValue is what a settlement on vertex is worth beyond its resources in
// Rivers of Catan: the gold it pays.
func ( state *State ) riverValue( vertex int ) ( value int ) {
	// A city pays none (T-8.2).
	if state.Board.Vertices[ vertex ].Owner >= 0 { return }
	if state.riverPays() && state.Board.onRiver( state.Board.Vertices[ vertex ].Hexes ) { value = riverGoldValue * RiverGold }
	return
}

// botBridge is the bridge seat would build: the open site that most lengthens
// its route, or -1.
func ( state *State ) botBridge( seat int ) ( edge int ) {
	edge = -1
	if state.Players[ seat ].Bridges == 0 { return }
	best := -1
	for _ , spot := range state.bridgeSpots( seat ) {
		state.Board.Edges[ spot ].lay( seat , KindBridge )
		length := state.roadLength( seat )
		state.Board.Edges[ spot ].lift()
		if length > best { best , edge = length , spot }
	}
	return
}
