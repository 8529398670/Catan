package engine

import (
	maps "maps"
	rand "math/rand/v2"
)

// Traders & Barbarians, the scenario (docs/spec/04, T-11), on a 3-4 player island
// with three commodity hexes in its corners: the quarry, the glassworks and
// the palace (the rulebook's castle). Each has a plaza in its middle, joined
// to its four land corners by paths that roads and wagons may use; its three
// sides on the coast are closed. The island for five and six seats (T-12.7)
// has seven: three quarries, three glassworks, and the palace in the middle.
// All but two of them are open: six paths and no closed side.
//
// Every player has a wagon. At the end of a turn the player may drive it
// corner to corner, paying movement points for each side (fewer along roads,
// more past a barbarian), and a wagon that ends in a plaza delivers the
// commodity it carries if that hex takes it (a point and gold) and picks up
// the next one from the hex's stack. Upgrading the wagon gives it more
// movement, more gold a delivery, and a better chance of driving barbarians
// off its way.
//
// Three barbarians stand on sides of the island. A 7 or a Knight card moves
// one, robbing the owner of a road it lands on. There is no robber and no
// longest route; the 2 and the 12 are rolled again on the smaller island,
// which has no hex for them. Gold is on.
//
// Everything here is public but the order of the commodity stacks, which
// lives in State.Commerce and never goes into a view.

// ScenarioCommerce is the Options.Scenarios id for Traders & Barbarians.
const ScenarioCommerce = "commerce"

// The commodity hexes' terrains. None has a number or produces.
const (
	Quarry     = "quarry"
	Glassworks = "glassworks"
	Palace     = "palace"
)

// The commodities a wagon carries (T-11.2).
const (
	GoodTools  = "tools"
	GoodSand   = "sand"
	GoodMarble = "marble"
	GoodGlass  = "glass"
)

const (
	// CommerceWinPoints is the scenario's points to win, without the harbor
	// masters award; CommerceGold each player's gold at the start.
	CommerceWinPoints = 13
	CommerceGold      = 5
	// CartTop is the highest wagon level, which is worth a point.
	CartTop = 5
	// What a side costs a wagon (T-11.6): RoadMP along a road, OpenMP
	// without one, RaiderMP more past a barbarian, and TollGold to the owner
	// of another player's road. BoostMP is what a grain adds once a turn.
	RoadMP   = 1
	OpenMP   = 2
	RaiderMP = 2
	TollGold = 1
	BoostMP  = 2
	// With Rivers of Catan (X-10): a river with no bridge, the toll for a
	// rival's bridge, and the gold at the start.
	RiverMP            = 3
	BridgeToll         = 2
	CommerceGoldRivers = 3
	// StackGoods is how many of each commodity a stack holds, and
	// StackGoodsLarge with five or six seats. The hexes of a kind share one.
	StackGoods      = 6
	StackGoodsLarge = 9
)

// CardJourney is the Swift Journey development card: the wagon moves again
// this turn (T-11.8).
const CardJourney = "journey"

// BoostCost is what BoostMP costs.
var BoostCost = Res{ 0 , 0 , 0 , 1 , 0 }

// cartMoves is a wagon's movement points by level, cartDrive the lowest die
// face that drives a barbarian off (0: it cannot try), and CartCosts what
// each level after the first costs to reach (T-11.5).
var (
	cartMoves = [ CartTop ]int{ 4 , 5 , 6 , 7 , 7 }
	cartDrive = [ CartTop ]int{ 0 , 6 , 5 , 4 , 3 }
	CartCosts = [ CartTop - 1 ]Res{ { 1 , 0 , 1 , 0 , 1 } , { 1 , 0 , 1 , 0 , 1 } , { 2 , 0 , 1 , 0 , 1 } , { 2 , 0 , 1 , 0 , 1 } }
)

// goodsTrade is what each commodity hex takes and what its stack holds.
var goodsTrade = map[ string ]struct {
	takes []string
	gives []string
}{
	Quarry:     { takes: []string{ GoodTools } , gives: []string{ GoodSand , GoodMarble } },
	Glassworks: { takes: []string{ GoodSand } , gives: []string{ GoodGlass , GoodTools } },
	Palace:     { takes: []string{ GoodMarble , GoodGlass } , gives: []string{ GoodTools , GoodSand } },
}

// commodityHex is whether terrain is one of the commodity hexes.
func commodityHex( terrain string ) ( result bool ) {
	_ , result = goodsTrade[ terrain ]
	return
}

// takes is whether the hex of this kind accepts good.
func takes( kind string , good string ) ( result bool ) {
	for _ , wanted := range goodsTrade[ kind ].takes {
		if wanted == good { result = true }
	}
	return
}

// commercePlace is a commodity hex by its index in buildGrid order. An open
// one has six paths and no closed side (T-12.7).
type commercePlace struct {
	hex  int
	kind string
	open bool
}

// commercePlan is the island for a number of seats, as hex indexes in
// buildGrid order: the commodity hexes, the deserts, the pairs of hexes whose
// shared side a barbarian starts on, what the other hexes are dealt, and the
// numbers: set ones hex by hex, or else the discs to deal.
type commercePlan struct {
	rows    []int
	places  []commercePlace
	deserts []int
	raiders [][ 2 ]int
	land    map[ string ]int
	set     []int
	discs   []int
	harbors []int
	goods   int
	cards   map[ string ]int
}

// commerceSmall is T-11.1.
var commerceSmall = commercePlan{
	rows:    standardLayout.rows,
	places:  []commercePlace{ { hex: 2 , kind: Quarry } , { hex: 7 , kind: Palace } , { hex: 18 , kind: Glassworks } },
	raiders: [][ 2 ]int{ { 1 , 5 } , { 8 , 12 } , { 14 , 15 } },
	land:    map[ string ]int{ Hills: 3 , Forest: 4 , Pasture: 3 , Fields: 3 , Mountains: 3 },
	discs:   []int{ 3 , 3 , 4 , 4 , 5 , 5 , 6 , 6 , 8 , 8 , 9 , 9 , 10 , 10 , 11 , 11 },
	harbors: standardLayout.harbors,
	goods:   StackGoods,
	cards:   map[ string ]int{ Knight: 16 , RoadBuilding: 3 , CardJourney: 3 , VictoryPoint: 3 },
}

// commerceLarge is T-12.7: 37 hexes with the numbers in set places, all 28
// land hexes of the 5-6 player game, and its 11 harbors.
var commerceLarge = commercePlan{
	rows: hugeLayout.rows,
	places: []commercePlace{
		{ hex: 0 , kind: Quarry } , { hex: 3 , kind: Glassworks , open: true } ,
		{ hex: 15 , kind: Glassworks , open: true } , { hex: 18 , kind: Palace , open: true } , { hex: 21 , kind: Quarry , open: true } ,
		{ hex: 33 , kind: Quarry , open: true } , { hex: 36 , kind: Glassworks },
	},
	deserts: []int{ 5 , 31 },
	raiders: [][ 2 ]int{ { 2 , 7 } , { 16 , 22 } , { 31 , 32 } },
	land:    map[ string ]int{ Hills: 5 , Forest: 6 , Pasture: 6 , Fields: 6 , Mountains: 5 },
	set: []int{
		0 , 6 , 10 , 0 ,
		4 , 0 , 3 , 12 , 8 ,
		3 , 5 , 10 , 5 , 9 , 11 ,
		0 , 8 , 12 , 0 , 2 , 6 , 0 ,
		11 , 9 , 4 , 9 , 5 , 3 ,
		6 , 2 , 11 , 0 , 4 ,
		0 , 10 , 8 , 0 ,
	},
	harbors: largeLayout.harbors,
	goods:   StackGoodsLarge,
	cards:   map[ string ]int{ Knight: 22 , RoadBuilding: 6 , CardJourney: 6 , VictoryPoint: 3 },
}

// commerceFor is the plan for this many seats.
func commerceFor( seats int ) ( plan commercePlan ) {
	plan = commerceSmall
	if seats > ScenarioSeats { plan = commerceLarge }
	return
}

// Kinds of choice the barbarians put to a player, each answered with edge,
// one of its spots.
const (
	ChoiceRaidFrom = "raid_from" // the barbarian moved after a 7 or a Knight
	ChoiceRaidTo   = "raid_to"   // where it goes; a road there is robbed
	ChoiceDrive    = "drive"     // where a barbarian driven off goes, no robbing
)

// Plaza is a commodity hex's middle: the hex, its corner in the board's
// vertices, which hex it is, and its paths, the edges to its land corners, or
// to all six when the hex is an open one.
type Plaza struct {
	Hex    int    `json:"hex"`
	Vertex int    `json:"vertex"`
	Kind   string `json:"kind"`
	Paths  []int  `json:"paths"`
}

// Cart is one player's wagon: the corner it stands on, its level (1 to
// CartTop), the commodity it carries ("" for none) and how many it has
// delivered, each a point.
type Cart struct {
	Vertex    int    `json:"vertex"`
	Level     int    `json:"level"`
	Load      string `json:"load,omitempty"`
	Delivered int    `json:"delivered,omitempty"`
}

// Raid is a barbarian being moved: by whom, which one (an index in Raiders,
// -1 until picked), and whether landing on a road robs its owner.
type Raid struct {
	Seat  int  `json:"seat"`
	From  int  `json:"from"`
	Steal bool `json:"steal,omitempty"`
	// Open keeps it to sides with no road (Catan for Two's tokens).
	Open  bool `json:"open,omitempty"`
}

// Commerce is the table's side of the scenario. Raiders is the edge each
// barbarian stands on; Stacks the commodities of each kind of hex, in the
// order the plazas first have them (stackOf), top first, never in a view,
// where Piles counts what is left at each plaza instead; Carts the wagons by
// seat.
//
// The rest is the turn of the player moving their wagon: Moving once the
// wagon has started, which ends the action phase; Legs the moves not yet
// begun (one a turn, and one more for each Swift Journey), Leg whether one
// is under way and MP what it has left, Begun how many have started; Boosted once that move has had its grain; and
// Tried the barbarians the wagon has tried to drive off.
type Commerce struct {
	Raiders []int      `json:"raiders"`
	// With Barbarian Attack (X-1, pairs.go) a barbarian in the middle of its
	// hex has edge -1; Homes is the hex of each, and Posts those waiting for
	// a path, as indexes in Raiders.
	Homes   []int      `json:"homes,omitempty"`
	Posts   []int      `json:"posts,omitempty"`
	Stacks  [][]string `json:"stacks,omitempty"`
	Piles   []int      `json:"piles,omitempty"`
	Carts   []Cart     `json:"carts"`
	Moving  bool       `json:"moving,omitempty"`
	Legs    int        `json:"legs"`
	Leg     bool       `json:"leg,omitempty"`
	MP      int        `json:"mp"`
	Boosted bool       `json:"boosted,omitempty"`
	Begun   int        `json:"begun,omitempty"`
	Tried   []int      `json:"tried,omitempty"`
	Raid    *Raid      `json:"raid,omitempty"`
	// Tolls is the neutral roads this move has taken in Catan for Two: the
	// gold for every second one goes to the other player.
	Tolls   int        `json:"tolls,omitempty"`
}

// WagonStep is a side the actor's wagon may take now: the corner it leads
// to, the edge, what it costs, and whether it starts a further move (Swift
// Journey) because the one before has ended or cannot pay for it. The
// turn's first move is not a further one.
type WagonStep struct {
	To    int  `json:"to"`
	Edge  int  `json:"edge"`
	MP    int  `json:"mp"`
	Gold  int  `json:"gold"`
	Fresh bool `json:"fresh,omitempty"`
}

// CommerceLegal is the wagon moves open to the seat: the sides it may take,
// whether a grain may add movement, the barbarians beside it it may try to
// drive off, and whether it may be upgraded now (UpgradeCost is the next
// level's price, nothing at the top).
type CommerceLegal struct {
	Steps       []WagonStep `json:"steps"`
	CanBoost    bool        `json:"can_boost"`
	Drives      []int       `json:"drives"`
	// DriveBandit is whether it may try to drive the bandit off (X-11).
	DriveBandit bool        `json:"drive_bandit,omitempty"`
	CanUpgrade  bool        `json:"can_upgrade"`
	UpgradeCost *Res        `json:"upgrade_cost,omitempty"`
}

// deal is the terrains of the hexes that are nothing else, shuffled; with swap a
// field in place of a forest (X-17).
func ( plan commercePlan ) deal( rng *rand.Rand , swap bool ) ( terrains []string ) {
	land := maps.Clone( plan.land )
	if swap {
		land[ Forest ]--
		land[ Fields ]++
	}
	for _ , name := range []string{ Forest , Pasture , Fields , Hills , Mountains } {
		for i := 0; i < land[ name ]; i++ { terrains = append( terrains , name ) }
	}
	rng.Shuffle( len( terrains ) , func( i int , j int ) { terrains[ i ] , terrains[ j ] = terrains[ j ] , terrains[ i ] } )
	return
}

// NewCommerceBoard lays out the island for this many seats (T-11.1, T-12.7):
// the commodity hexes in their places, the other terrains dealt at random,
// the numbers, the harbors on the coast but the closed sides, and a plaza in
// each commodity hex with its paths. With Cities & Knights a forest leaves the
// smaller island in place of a field (X-17).
func NewCommerceBoard( rng *rand.Rand , seats int , cities bool ) ( board Board ) {
	plan := commerceFor( seats )
	board = buildGrid( plan.rows )
	board.Robber , board.Pirate = -1 , -1
	terrains := plan.deal( rng , cities && seats <= ScenarioSeats )
	closed := map[ int ]bool{}
	for _ , place := range plan.places {
		board.Hexes[ place.hex ].Terrain = place.kind
		for i , edge := range board.Edges {
			if !place.open && len( edge.Hexes ) == 1 && edge.Hexes[ 0 ] == place.hex { closed[ i ] = true }
		}
	}
	for _ , hex := range plan.deserts { board.Hexes[ hex ].Terrain = Desert }
	for i := range board.Hexes {
		if board.Hexes[ i ].Terrain != "" { continue }
		board.Hexes[ i ].Terrain , terrains = terrains[ 0 ] , terrains[ 1: ]
	}
	if plan.set == nil {
		placeNumbers( &board , rng , plan.discs )
	} else {
		for i , number := range plan.set { board.Hexes[ i ].Number = number }
	}
	placeHarborsAvoiding( &board , rng , plan.harbors , closed )
	for _ , place := range plan.places { board.addPlaza( place.hex , place.kind , place.open ) }
	return
}

// addPlaza puts a corner in the middle of hex and a path from it to each of
// the hex's corners another hex shares, or to all six when it is open.
func ( board *Board ) addPlaza( hex int , kind string , open bool ) {
	corners := []int{}
	for i , corner := range board.Hexes[ hex ].Vertices {
		if open || len( board.Vertices[ corner ].Hexes ) >= 2 { corners = append( corners , i ) }
	}
	board.addPlazaTo( hex , kind , corners )
}

// addPlazaTo is addPlaza with paths to these corners of the hex, counted from 0
// at the top.
func ( board *Board ) addPlazaTo( hex int , kind string , corners []int ) {
	center := board.Hexes[ hex ]
	plaza := Plaza{ Hex: hex , Vertex: len( board.Vertices ) , Kind: kind , Paths: []int{} }
	board.Vertices = append( board.Vertices , Vertex{ X: center.X , Y: center.Y , Hexes: []int{ hex } , Harbor: -1 , Owner: -1 } )
	for _ , i := range corners {
		corner := center.Vertices[ i ]
		edge := len( board.Edges )
		board.Edges = append( board.Edges , Edge{ A: corner , B: plaza.Vertex , Hexes: []int{ hex } , Owner: -1 } )
		board.Vertices[ corner ].Edges = append( board.Vertices[ corner ].Edges , edge )
		board.Vertices[ plaza.Vertex ].Edges = append( board.Vertices[ plaza.Vertex ].Edges , edge )
		plaza.Paths = append( plaza.Paths , edge )
	}
	board.Plazas = append( board.Plazas , plaza )
}

// plazaAt is the index in Board.Plazas of the plaza on vertex, -1 for none.
func ( board *Board ) plazaAt( vertex int ) ( index int ) {
	index = -1
	for i , plaza := range board.Plazas {
		if plaza.Vertex == vertex { index = i }
	}
	return
}

// reaches is whether one of the plaza's paths leads to vertex.
func ( board *Board ) reaches( plaza Plaza , vertex int ) ( result bool ) {
	for _ , path := range plaza.Paths {
		if board.Edges[ path ].other( plaza.Vertex ) == vertex { result = true }
	}
	return
}

// closedSide is a commodity hex's side on the coast, with an X marker: one that
// does not join two corners its paths reach. No road or ship goes there and no
// wagon takes it (T-11.2, X-12). An open hex has none.
func ( board *Board ) closedSide( edge int ) ( result bool ) {
	side := board.Edges[ edge ]
	for _ , plaza := range board.Plazas {
		if len( plaza.Paths ) == 6 || !has( side.Hexes , plaza.Hex ) || side.A == plaza.Vertex || side.B == plaza.Vertex { continue }
		if !board.reaches( plaza , side.A ) || !board.reaches( plaza , side.B ) { result = true }
	}
	return
}

// closedCorner is a corner nothing is built on: a plaza, or a commodity hex's
// corner that its paths do not reach.
func ( board *Board ) closedCorner( vertex int ) ( result bool ) {
	for _ , plaza := range board.Plazas {
		if plaza.Vertex == vertex { return true }
		if len( plaza.Paths ) < 6 && has( board.Vertices[ vertex ].Hexes , plaza.Hex ) && !board.reaches( plaza , vertex ) { result = true }
	}
	return
}

// stackOf is the index in Commerce.Stacks of the stack a plaza hands out: the
// plazas of a kind share one (T-12.7), and the kinds are numbered as the
// plazas first have them.
func ( board *Board ) stackOf( plaza int ) ( index int ) {
	seen := map[ string ]int{}
	for _ , other := range board.Plazas {
		if _ , known := seen[ other.Kind ]; !known { seen[ other.Kind ] = len( seen ) }
	}
	index = seen[ board.Plazas[ plaza ].Kind ]
	return
}

// commerce is whether the game is the Traders & Barbarians scenario.
func ( state *State ) commerce() ( result bool ) {
	result = state.Options.Plays( ScenarioCommerce ) && state.Commerce != nil
	return
}

// startCommerce puts the barbarians on their sides, shuffles the commodity
// stacks, deals the scenario's deck in place of the base one, and gives
// everyone a wagon at level 1 and their starting gold. Gold is on.
func ( state *State ) startCommerce( rng *rand.Rand ) {
	board := &state.Board
	plan := commerceFor( len( state.Players ) )
	commerce := &Commerce{ Raiders: []int{} , Carts: make( []Cart , len( state.Players ) ) , Legs: 1 }
	if state.mode() != nil { commerce.Raiders = state.raiderStarts( plan ) }
	for _ , pair := range plan.raiders {
		// Barbarian Attack brings its own (X-1).
		if state.siege() || state.mode() != nil { break }
		for i , edge := range board.Edges {
			if len( edge.Hexes ) == 2 && has( edge.Hexes , pair[ 0 ] ) && has( edge.Hexes , pair[ 1 ] ) { commerce.Raiders = append( commerce.Raiders , i ) }
		}
	}
	for i , plaza := range board.Plazas {
		if board.stackOf( i ) < len( commerce.Stacks ) { continue }
		stack := []string{}
		for _ , good := range goodsTrade[ plaza.Kind ].gives {
			for n := 0; n < plan.goods; n++ { stack = append( stack , good ) }
		}
		rng.Shuffle( len( stack ) , func( i int , j int ) { stack[ i ] , stack[ j ] = stack[ j ] , stack[ i ] } )
		commerce.Stacks = append( commerce.Stacks , stack )
	}
	for i := range commerce.Carts { commerce.Carts[ i ] = Cart{ Vertex: -1 , Level: 1 } }
	gold := CommerceGold
	if state.rivers() && !state.ultimate() { gold = CommerceGoldRivers }
	for i := range state.Players { state.Players[ i ].Gold = gold }
	state.GoldOn = true
	state.Commerce = commerce
	// With Barbarian Attack its barbarians and its deck are the ones used
	// (X-1).
	if state.siege() {
		state.postedStart()
		return
	}
	state.Deck = []string{}
	for _ , kind := range []string{ Knight , RoadBuilding , CardJourney , VictoryPoint } {
		// Cities & Knights has its progress cards instead (X-17).
		if state.Cities != nil { break }
		for i := 0; i < plan.cards[ kind ]; i++ { state.Deck = append( state.Deck , kind ) }
	}
	rng.Shuffle( len( state.Deck ) , func( i int , j int ) { state.Deck[ i ] , state.Deck[ j ] = state.Deck[ j ] , state.Deck[ i ] } )
}

// parkCart puts seat's wagon on the corner of its starting city (T-11.3).
func ( state *State ) parkCart( seat int , vertex int ) {
	if !state.commerce() { return }
	state.Commerce.Carts[ seat ].Vertex = vertex
}

// commercePoints is what seat's deliveries and a wagon at the top level are
// worth.
func ( state *State ) commercePoints( seat int ) ( points int ) {
	if !state.commerce() { return }
	cart := state.Commerce.Carts[ seat ]
	points = cart.Delivered
	if cart.Level >= CartTop { points++ }
	return
}

// clearCommerce readies the wagons for the next turn.
func ( state *State ) clearCommerce() {
	if !state.commerce() { return }
	commerce := state.Commerce
	commerce.Moving , commerce.Leg , commerce.Boosted = false , false , false
	commerce.Tolls = 0
	commerce.Legs , commerce.MP , commerce.Begun = 1 , 0 , 0
	commerce.Tried = nil
}

// rerolls is whether the dice must be rolled again: the 2 and the 12, when no
// hex carries them (T-11.4). The bigger island has both (T-12.7).
func ( state *State ) rerolls( dice [ 2 ]int ) ( result bool ) {
	sum := dice[ 0 ] + dice[ 1 ]
	if !state.commerce() || ( sum != 2 && sum != 12 ) { return }
	for _ , hex := range state.Board.Hexes {
		if hex.rolls( sum ) { return }
	}
	result = true
	return
}

// ---- barbarians --------------------------------------------------------------

// raiderAt is the index in Raiders of the barbarian on edge, -1 for none.
func ( state *State ) raiderAt( edge int ) ( index int ) {
	index = -1
	for i , at := range state.Commerce.Raiders {
		if at == edge { index = i }
	}
	return
}

// raiderSpots is the sides a barbarian may be moved to: a land side, not a
// closed one, or a bridge site (X-10), or on a sea map any other side (X-12),
// with no barbarian.
func ( state *State ) raiderSpots() ( edges []int ) {
	edges = []int{}
	for i := range state.Board.Edges {
		if ( state.Board.roadSide( i ) || state.Board.bridgeSite( i ) || ( state.mode() != nil && state.Board.seaSide( i ) ) ) && state.raiderAt( i ) < 0 { edges = append( edges , i ) }
	}
	return
}

// raidStart has seat move a barbarian: after a 7 or a Knight card it robs
// the owner of a road it lands on (T-11.4, T-11.8).
func ( state *State ) raidStart( seat int ) {
	state.Commerce.Raid = &Raid{ Seat: seat , From: -1 , Steal: true }
	state.ask( Choice{ Kind: ChoiceRaidFrom , Seat: seat , Spots: append( []int{} , state.Commerce.Raiders... ) } )
}

// chaseRaider has seat's ready knight on vertex drive off the barbarian on
// edge beside it, as it would the bandit (X-17): the knight is spent, and the
// barbarian moves as after a 7, robbing the owner of a road it lands on.
func ( state *State ) chaseRaider( seat int , vertex int , edge int ) ( err error ) {
	if err = state.citiesPhase(); err != nil { return }
	found := false
	for _ , chase := range state.raiderChases( seat ) {
		if chase.From == vertex && has( chase.Edges , edge ) { found = true }
	}
	if !found {
		err = refuse( "only a ready knight beside a raider can drive it off" )
		return
	}
	piece := state.Board.Vertices[ vertex ].Knight
	piece.Active , piece.Ready = false , false
	state.log( seat , "chase_raider" , map[ string ]any{ "vertex": vertex , "edge": edge } )
	state.Commerce.Raid = &Raid{ Seat: seat , From: state.raiderAt( edge ) , Steal: true }
	state.ask( Choice{ Kind: ChoiceRaidTo , Seat: seat , Other: edge , Spots: state.raiderSpots() } )
	return
}

// RaiderChase is a ready knight, on From, and the sides beside it with a
// barbarian it may drive off.
type RaiderChase struct {
	From  int   `json:"from"`
	Edges []int `json:"edges"`
}

// raiderChases is every knight of seat's that may drive off a barbarian now.
func ( state *State ) raiderChases( seat int ) ( chases []RaiderChase ) {
	chases = []RaiderChase{}
	if !state.commerce() { return }
	for _ , vertex := range state.knightSpots( seat , func( piece KnightPiece ) bool { return piece.Ready && piece.Active } ) {
		edges := []int{}
		for _ , edge := range state.Board.Vertices[ vertex ].Edges {
			if state.raiderAt( edge ) >= 0 { edges = append( edges , edge ) }
		}
		if len( edges ) > 0 { chases = append( chases , RaiderChase{ From: vertex , Edges: edges } ) }
	}
	return
}

// moveRaider puts the barbarian being moved on edge and robs the road's
// owner when the raid allows it.
func ( state *State ) moveRaider( rng *rand.Rand , edge int ) {
	commerce := state.Commerce
	raid := commerce.Raid
	commerce.Raid = nil
	from := commerce.Raiders[ raid.From ]
	commerce.Raiders[ raid.From ] = edge
	state.log( raid.Seat , "raider" , map[ string ]any{ "from": from , "to": edge } )
	if !raid.Steal { return }
	owner := state.Board.Edges[ edge ].Owner
	if owner < 0 || owner == raid.Seat || state.Players[ owner ].Hand.Total() == 0 { return }
	state.takeRandom( rng , raid.Seat , owner )
}

// chooseCommerce answers a barbarian choice; handled is false for other
// kinds.
func ( state *State ) chooseCommerce( rng *rand.Rand , choice Choice , action Action ) ( handled bool , err error ) {
	switch choice.Kind {
	case ChoiceRaidFrom , ChoiceRaidTo , ChoiceDrive:
	default:
		return
	}
	handled = true
	if !has( choice.Spots , action.Edge ) {
		err = refuse( "choose one of the sides shown" )
		return
	}
	if choice.Kind == ChoiceRaidFrom {
		state.Commerce.Raid.From = state.raiderAt( action.Edge )
		kind := ChoiceRaidTo
		if !state.Commerce.Raid.Steal { kind = ChoiceDrive }
		spots := state.raiderSpots()
		if state.Commerce.Raid.Open { spots = state.openRaiderSpots() }
		state.ask( Choice{ Kind: kind , Seat: choice.Seat , Other: action.Edge , Spots: spots } )
		return
	}
	state.moveRaider( rng , action.Edge )
	return
}

// anyCommerce is an answer always allowed: the first spot.
func ( state *State ) anyCommerce( choice Choice , action *Action ) ( handled bool ) {
	switch choice.Kind {
	case ChoiceRaidFrom , ChoiceRaidTo , ChoiceDrive:
		action.Edge = first( choice.Spots )
		handled = true
	}
	return
}

// ---- the wagon ---------------------------------------------------------------

// cartTime is whether seat may work its wagon now: its own turn, after the
// roll, and not in a special building phase.
func ( state *State ) cartTime( seat int ) ( result bool ) {
	result = state.commerce() && seat == state.Actor && state.Phase == PhaseMain && !state.Building
	return
}

// startCart ends the action phase: from here on the turn is the wagon's.
func ( state *State ) startCart() {
	state.Commerce.Moving = true
	state.Trade = nil
}

// sideCost is what taking edge costs seat's wagon: movement points, and the
// gold owed to payee (-1 for nobody) for another player's road, bridge or ship
// (X-12). A damaged road counts as none (T-4.3.1). All five scenarios have their own
// prices for the river, and the bandit and the caravans count (X-11).
func ( state *State ) sideCost( seat int , edge int ) ( mp int , gold int , payee int ) {
	side := state.Board.Edges[ edge ]
	mp , payee = OpenMP , -1
	toll := TollGold
	if state.Board.bridgeSite( edge ) { mp , toll = RiverMP , BridgeToll }
	if side.Owner >= 0 && !side.Damaged {
		mp = RoadMP
		if side.Owner != seat { gold , payee = toll , side.Owner }
	}
	// A neutral's road takes a coin too, half of them for the other player
	// (T-11.9).
	if side.Neutral {
		mp , gold = RoadMP , TollGold
		if state.Duel != nil && state.Commerce.Tolls % 2 == 1 { payee = state.rival( seat ) }
	}
	if state.raiderAt( edge ) >= 0 { mp += RaiderMP }
	if !state.ultimate() { return }
	if state.Board.bridgeSite( edge ) {
		if side.Owner >= 0 && !side.Damaged { mp += UltimateBridgeMP - RoadMP } else { mp += UltimateRiverMP - RiverMP }
		if gold > 0 { gold = TollGold }
	}
	if has( side.Hexes , state.Board.Robber ) { mp += BanditMP }
	if state.wagons()[ edge ] { mp -= CaravanMP }
	return
}

// cartMP is a full move's points for seat's wagon.
func ( state *State ) cartMP( seat int ) ( mp int ) {
	mp = cartMoves[ state.Commerce.Carts[ seat ].Level - 1 ]
	return
}

// wagonSteps is every side seat's wagon may take now.
func ( state *State ) wagonSteps( seat int ) ( steps []WagonStep ) {
	steps = []WagonStep{}
	if !state.cartTime( seat ) || state.wagonHeld( seat ) != nil { return }
	commerce := state.Commerce
	at := commerce.Carts[ seat ].Vertex
	if at < 0 { return }
	for _ , edge := range state.Board.Vertices[ at ].Edges {
		if state.Board.closedSide( edge ) { continue }
		mp , gold , _ := state.sideCost( seat , edge )
		if state.Players[ seat ].Gold < gold { continue }
		step := WagonStep{ To: state.Board.Edges[ edge ].other( at ) , Edge: edge , MP: mp , Gold: gold }
		switch {
		case commerce.Leg && commerce.MP >= mp:
		case commerce.Legs > 0 && state.cartMP( seat ) >= mp:
			step.Fresh = commerce.Begun > 0
		default:
			continue
		}
		steps = append( steps , step )
	}
	return
}

// beginLeg starts the next move of the turn with a full set of points.
func ( state *State ) beginLeg( seat int ) {
	commerce := state.Commerce
	commerce.Legs--
	commerce.Begun++
	commerce.Leg , commerce.Boosted = true , false
	commerce.Tolls = 0
	commerce.MP = state.cartMP( seat )
}

// moveWagon takes seat's wagon one side, to the corner to (T-11.6). A move
// that cannot pay starts the next one, if Swift Journey gave one; entering a
// plaza ends the move there.
func ( state *State ) moveWagon( seat int , to int ) ( err error ) {
	if !state.cartTime( seat ) {
		err = refuse( "you cannot move your wagon now" )
		return
	}
	if err = state.wagonHeld( seat ); err != nil { return }
	var step *WagonStep
	for _ , option := range state.wagonSteps( seat ) {
		if option.To == to { step = &option }
	}
	if step == nil {
		err = refuse( "your wagon cannot go there now" )
		return
	}
	commerce := state.Commerce
	cart := &commerce.Carts[ seat ]
	if !commerce.Moving { state.startCart() }
	if !commerce.Leg || commerce.MP < step.MP { state.beginLeg( seat ) }
	_ , gold , payee := state.sideCost( seat , step.Edge )
	commerce.MP -= step.MP
	state.Players[ seat ].Gold -= gold
	if payee >= 0 { state.Players[ payee ].Gold += gold }
	if state.Board.Edges[ step.Edge ].Neutral { commerce.Tolls++ }
	from := cart.Vertex
	cart.Vertex = to
	args := map[ string ]any{ "from": from , "to": to , "mp": step.MP }
	if gold > 0 { args[ "gold" ] = gold }
	if payee >= 0 { args[ "payee" ] = payee }
	state.log( seat , "wagon_move" , args )
	if plaza := state.Board.plazaAt( to ); plaza >= 0 {
		commerce.Leg , commerce.MP = false , 0
		state.arrive( seat , plaza )
	}
	return
}

// arrive is a wagon ending its move in a plaza (T-11.7): it delivers what
// the hex takes, for a point and gold by its level, then picks up the top of
// the hex's stack if it carries nothing.
func ( state *State ) arrive( seat int , plaza int ) {
	commerce := state.Commerce
	cart := &commerce.Carts[ seat ]
	kind := state.Board.Plazas[ plaza ].Kind
	hex := state.Board.Plazas[ plaza ].Hex
	if cart.Load != "" && takes( kind , cart.Load ) {
		gold := cart.Level
		state.log( seat , "deliver" , map[ string ]any{ "good": cart.Load , "hex": hex , "gold": gold } )
		cart.Delivered++
		state.Players[ seat ].Gold += gold
		cart.Load = ""
	}
	stack := &commerce.Stacks[ state.Board.stackOf( plaza ) ]
	if cart.Load != "" || len( *stack ) == 0 { return }
	cart.Load = ( *stack )[ 0 ]
	*stack = ( *stack )[ 1: ]
	state.log( seat , "pick_up" , map[ string ]any{ "good": cart.Load , "hex": hex } )
}

// boostable is whether seat's wagon may have BoostMP now: once a move, in the
// one under way or one still to begin. All five scenarios have no boost
// (X-11).
func ( state *State ) boostable( seat int ) ( result bool ) {
	commerce := state.Commerce
	result = state.cartTime( seat ) && !state.ultimate() && ( ( commerce.Leg && !commerce.Boosted ) || ( !commerce.Leg && commerce.Legs > 0 ) )
	return
}

// canBoost is whether seat may spend a grain on it.
func ( state *State ) canBoost( seat int ) ( result bool ) {
	result = state.boostable( seat ) && state.Players[ seat ].Hand.Has( BoostCost )
	return
}

// boostWagon spends a grain for BoostMP more this move, starting it if none
// is under way.
func ( state *State ) boostWagon( seat int ) ( err error ) {
	if !state.canBoost( seat ) {
		err = refuse( "you cannot spend a grain on your wagon now" )
		return
	}
	if err = state.pay( seat , BoostCost ); err != nil { return }
	state.boost( seat )
	return
}

// boost gives seat's wagon BoostMP, paid for.
func ( state *State ) boost( seat int ) {
	commerce := state.Commerce
	if !commerce.Moving { state.startCart() }
	if !commerce.Leg { state.beginLeg( seat ) }
	commerce.MP += BoostMP
	commerce.Boosted = true
	state.log( seat , "wagon_boost" , map[ string ]any{ "mp": BoostMP } )
}

// wagonDone is whether the wagon has moved for this turn, in a plaza or out of
// points, with no further move to come.
func ( state *State ) wagonDone() ( result bool ) {
	commerce := state.Commerce
	result = commerce.Legs == 0 && ( !commerce.Leg || commerce.MP == 0 )
	return
}

// drives is the barbarians beside seat's wagon it may try to drive off before
// its move has ended: on a side of its corner, not tried this turn, with the
// wagon past level 1.
func ( state *State ) drives( seat int ) ( edges []int ) {
	edges = []int{}
	if !state.cartTime( seat ) || state.wagonDone() || state.wagonHeld( seat ) != nil { return }
	commerce := state.Commerce
	cart := commerce.Carts[ seat ]
	if cart.Vertex < 0 || cartDrive[ cart.Level - 1 ] == 0 { return }
	for i , edge := range commerce.Raiders {
		if edge < 0 { continue }
		side := state.Board.Edges[ edge ]
		if ( side.A == cart.Vertex || side.B == cart.Vertex ) && !has( commerce.Tried , i ) { edges = append( edges , edge ) }
	}
	return
}

// driveOff rolls a die against the barbarian on edge (T-11.6): a face in
// the wagon level's range lets seat move it to any free side, without
// robbing anyone. Each barbarian is tried once a turn.
func ( state *State ) driveOff( rng *rand.Rand , seat int , edge int ) ( err error ) {
	if edge == BanditEdge && state.ultimate() {
		err = state.driveBandit( rng , seat )
		return
	}
	if !has( state.drives( seat ) , edge ) {
		err = refuse( "your wagon cannot drive off a barbarian there" )
		return
	}
	commerce := state.Commerce
	if !commerce.Moving { state.startCart() }
	index := state.raiderAt( edge )
	commerce.Tried = append( commerce.Tried , index )
	face := rng.IntN( 6 ) + 1
	won := face >= cartDrive[ commerce.Carts[ seat ].Level - 1 ]
	state.log( seat , "drive_off" , map[ string ]any{ "edge": edge , "face": face , "driven": won } )
	if !won { return }
	if state.ultimate() {
		state.shoveRaider( seat , edge )
		return
	}
	if state.posted() {
		state.pushRaider( seat , edge )
		return
	}
	commerce.Raid = &Raid{ Seat: seat , From: index }
	state.ask( Choice{ Kind: ChoiceDrive , Seat: seat , Other: edge , Spots: state.raiderSpots() } )
	return
}

// upgradeCost is what the next level of seat's wagon costs, ok false at the
// top.
func ( state *State ) upgradeCost( seat int ) ( cost Res , ok bool ) {
	level := state.Commerce.Carts[ seat ].Level
	if level >= CartTop { return }
	cost , ok = CartCosts[ level - 1 ] , true
	return
}

// upgradeWagon raises seat's wagon a level, in the action phase (T-11.5).
func ( state *State ) upgradeWagon( seat int ) ( err error ) {
	if !state.commerce() {
		err = refuse( "this game has no wagons" )
		return
	}
	if err = state.mainPhase(); err != nil { return }
	cost , ok := state.upgradeCost( seat )
	if !ok {
		err = refuse( "your wagon is at its top level" )
		return
	}
	if err = state.pay( seat , cost ); err != nil { return }
	cart := &state.Commerce.Carts[ seat ]
	cart.Level++
	state.log( seat , "wagon_upgrade" , map[ string ]any{ "level": cart.Level } )
	return
}

// journey is the Swift Journey card: one more move this turn.
func ( state *State ) journey( seat int ) {
	state.Commerce.Legs++
	state.log( seat , "journey" , nil )
}

// ---- what everyone sees ------------------------------------------------------

// commerceView is the scenario as everyone sees it: the stacks counted, not
// shown; nil without it.
func ( state *State ) commerceView() ( view *Commerce ) {
	if !state.commerce() { return }
	copied := *state.Commerce
	view = &copied
	view.Stacks = nil
	view.Piles = []int{}
	for i := range state.Board.Plazas { view.Piles = append( view.Piles , len( state.Commerce.Stacks[ state.Board.stackOf( i ) ] ) ) }
	return
}

// commerceLegal is the wagon moves open to seat, nil outside the scenario.
func ( state *State ) commerceLegal( seat int ) ( legal *CommerceLegal ) {
	if !state.commerce() { return }
	legal = &CommerceLegal{ Steps: state.wagonSteps( seat ) , CanBoost: state.canBoost( seat ) , Drives: state.drives( seat ) , DriveBandit: state.banditBeside( seat ) }
	if cost , ok := state.upgradeCost( seat ); ok {
		legal.UpgradeCost = &cost
		legal.CanUpgrade = state.cartTime( seat ) && !state.Commerce.Moving && state.Players[ seat ].Hand.Has( cost )
	}
	return
}
