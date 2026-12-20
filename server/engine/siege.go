package engine

import (
	sort "sort"
	strconv "strconv"
	rand "math/rand/v2"
)

// Barbarian Attack (docs/spec/04, T-10), a scenario on a fixed island with a
// castle hex in place of one forest, or for five and six seats a bigger one
// with two (T-12.6). Every building put up in the
// action phase sets off a barbarian attack: up to three rolls, each landing a
// barbarian on each coastal hex with that number. Three on a hex conquer it:
// it stops producing, nothing is built on its sides or corners, and a
// building that touches only conquered hexes is worth nothing until the hex
// is freed. There is no robber: a 7 lets the roller rob anybody.
//
// Development cards are this scenario's own, played the moment they are
// bought: they capture barbarians, put knights on the board and move
// barbarians about. Knights stand on edges. At the end of a turn the player
// may march them, and then every coastal hex with more knights round it than
// barbarians on it is freed: the barbarians become prisoners, two worth a
// point, and a die decides which of the knights fall.
//
// Everything here is public and lives in State.Siege; the scenario deck is
// State.Deck.
//
// With Cities & Knights (X-18, State.lances) the knights are that expansion's:
// bought, promoted and woken by its rules (knights.go), they fight with their
// levels while awake. There is no scenario deck, barbarians also land with
// the ship on the event die and with every improvement, and prisoners are
// kept as a count, the barbarians themselves going back to the supply.

// ScenarioBarbarians is the Options.Scenarios id for Barbarian Attack.
const ScenarioBarbarians = "barbarians"

const (
	// CastleHex is the castle's terrain: no number, no production, and it
	// can never be conquered.
	CastleHex = "castle"
	// SiegeWinPoints is the scenario's points to win, without the harbor
	// masters award.
	SiegeWinPoints = 12
	// SiegeBarbarians is the barbarians at the start (SiegeBarbariansLarge
	// with five or six seats), SiegeFull how many conquer a hex, and
	// SiegeLandings the rolls of one attack.
	SiegeBarbarians      = 36
	SiegeBarbariansLarge = 48
	SiegeFull            = 3
	SiegeLandings        = 3
	// SiegeKnights is each player's knights.
	SiegeKnights = 6
	// MarchNear is how far a knight marches for free, and MarchFar how far
	// for MarchCost.
	MarchNear = 3
	MarchFar  = 5
	// SiegeGold is what a knight lost, or a prisoner missed, pays; BribeGold
	// what the Treason card pays.
	SiegeGold = 3
	BribeGold = 2
	// PrisonersPoint is how many prisoners make a point, and
	// CitiesPrisonersPoint how many with Cities & Knights (X-18).
	PrisonersPoint       = 2
	CitiesPrisonersPoint = 3
)

// MarchCost is what a knight marching further than MarchNear takes.
var MarchCost = Res{ 0 , 0 , 0 , 1 , 0 }

// The scenario's development cards (T-10.4), by our own ids: Capture,
// Knighthood, Swift Knight and Treason.
const (
	CardCapture = "capture"
	CardMuster  = "muster"
	CardRider   = "rider"
	CardBribe   = "bribe"
)

// siegeCards is how many of each the deck holds.
var siegeCards = []struct {
	kind  string
	count int
}{ { CardCapture , 4 } , { CardMuster , 14 } , { CardRider , 4 } , { CardBribe , 4 } }

// Kinds of choice the cards put to the buyer. Each is answered with hex
// (capture, bribe_from, bribe_to, landing) or edge (muster, rider), one of its spots.
const (
	ChoiceCapture   = "capture"    // hex: the coastal hex a barbarian is taken from
	ChoiceMuster    = "muster"     // edge: the castle side a knight goes on
	ChoiceRider     = "rider"      // edge: any free side for a knight
	ChoiceBribeFrom = "bribe_from" // hex: a coastal hex a barbarian is moved from
	ChoiceBribeTo   = "bribe_to"   // hex: a coastal hex a barbarian is moved to
)

// StepLanding is a barbarian attack, after a building goes up (T-10.3), and
// StepIncursion the one roll that follows a city improvement (X-18).
const (
	StepLanding   = "landing"
	StepIncursion = "incursion"
)

// siegePlan is the fixed island for a number of seats, as hex indexes in
// buildGrid order (row by row, left to right): each hex's number, the coastal
// hexes in the order they are checked at the end of a turn, clockwise from
// the one beside a castle, where the castles and deserts are, the terrains
// dealt to the coastal hexes and to the inner ones, and the barbarians.
type siegePlan struct {
	size       layout
	numbers    []int
	coast      []int
	castles    []int
	deserts    []int
	outer      map[ string ]int
	inner      map[ string ]int
	barbarians int
}

// siegeSmall is T-10.1, checked from the 4 beside the castle.
var siegeSmall = siegePlan{
	size:       standardLayout,
	numbers:    []int{ 3 , 8 , 0 , 9 , 4 , 5 , 10 , 12 , 6 , 10 , 8 , 11 , 4 , 9 , 3 , 5 , 0 , 6 , 2 },
	coast:      []int{ 12 , 7 , 3 , 0 , 1 , 6 , 11 , 15 , 18 , 17 },
	castles:    []int{ 16 },
	deserts:    []int{ 2 },
	outer:      map[ string ]int{ Hills: 2 , Forest: 2 , Pasture: 3 , Fields: 2 , Mountains: 1 },
	inner:      map[ string ]int{ Hills: 1 , Forest: 1 , Pasture: 1 , Fields: 2 , Mountains: 2 },
	barbarians: SiegeBarbarians,
}

// siegeLarge is T-12.6, checked from the 5 beside the left castle. Two
// coastal hexes carry the 5 and two the 9.
var siegeLarge = siegePlan{
	size: largeLayout,
	numbers: []int{
		12 , 9 , 3 ,
		4 , 5 , 10 , 8 ,
		5 , 11 , 6 , 3 , 0 ,
		0 , 8 , 10 , 4 , 6 , 0 ,
		0 , 3 , 8 , 11 , 9 ,
		6 , 4 , 9 , 10 ,
		2 , 5 , 11 ,
	},
	coast:      []int{ 7 , 3 , 0 , 1 , 2 , 6 , 22 , 26 , 29 , 28 , 27 , 23 },
	castles:    []int{ 12 , 17 },
	deserts:    []int{ 11 , 18 },
	outer:      map[ string ]int{ Hills: 3 , Forest: 3 , Pasture: 2 , Fields: 2 , Mountains: 2 },
	inner:      map[ string ]int{ Hills: 2 , Forest: 2 , Pasture: 3 , Fields: 4 , Mountains: 3 },
	barbarians: SiegeBarbariansLarge,
}

// siegeCamps is the numbers whose coastal hexes start with a barbarian.
var siegeCamps = []int{ 2 , 12 }

// siegeFor is the plan for this many seats.
func siegeFor( seats int ) ( plan siegePlan ) {
	plan = siegeSmall
	if seats > ScenarioSeats { plan = siegeLarge }
	return
}

// Lance is a knight on the board and the edge it stands on. The scenario's own
// knights have an owner only, level 0 and always inactive: level and state are
// Cities & Knights' (X-18).
type Lance struct {
	KnightPiece
	Edge int `json:"edge"`
}

// strength is what a knight counts for against barbarians.
func ( lance Lance ) strength() ( count int ) {
	count = max( 1 , lance.Level )
	return
}

// Bribe is a Treason card being played: the barbarians still to take off
// the board, those taken and not yet put back, and the hexes used so far.
type Bribe struct {
	Seat  int   `json:"seat"`
	Left  int   `json:"left"`
	Carry int   `json:"carry"`
	From  []int `json:"from"`
	To    []int `json:"to"`
}

// Siege is the table's side of the scenario. Camps is the barbarians on each
// hex, by hex index; Supply those not on the board. Moved is the edges of
// the knights that have marched this turn, and Marching whether the action
// phase is over because one has. Used is the development cards played, to be
// shuffled when the deck runs out. Taken (conquered hexes) and Fallen
// (conquered buildings) are filled in for a view only.
type Siege struct {
	Coast    []int    `json:"coast"`
	Camps    []int    `json:"camps"`
	Supply   int      `json:"supply"`
	Knights  []Lance  `json:"knights"`
	Moved    []int    `json:"moved,omitempty"`
	Marching bool     `json:"marching,omitempty"`
	// Spurred is whether a grain has been paid this turn that lets every
	// knight of the actor's go further (X-11).
	Spurred  bool     `json:"spurred,omitempty"`
	Used     []string `json:"used"`
	Bribe    *Bribe   `json:"bribe,omitempty"`
	// Assault is an attack on a sea map that waits for a choice (siege_sea.go).
	Assault  *Assault `json:"assault,omitempty"`
	Taken    []int    `json:"taken,omitempty"`
	Fallen   []int    `json:"fallen,omitempty"`
}

// LanceMove is where one of the seat's knights may march: Near for free,
// Far for MarchCost. With Cities & Knights Far costs nothing but is for ready
// knights, which it puts to sleep, as does driving a weaker rival off one of
// Foes (X-18).
type LanceMove struct {
	From int   `json:"from"`
	Near []int `json:"near"`
	Far  []int `json:"far"`
	Foes []int `json:"foes,omitempty"`
}

// SiegeLegal is the knight moves open to the seat, and the knights on castle
// sides that must march before the turn can end.
type SiegeLegal struct {
	Marches []LanceMove `json:"marches"`
	Bound   []int       `json:"bound"`
}

// NewSiegeBoard lays out the Barbarian Attack island for this many seats: the
// numbers, the deserts and the castles in their places, and the terrains dealt at random to
// the coast and to the middle.
func NewSiegeBoard( rng *rand.Rand , seats int ) ( board Board ) {
	plan := siegeFor( seats )
	board = buildGrid( plan.size.rows )
	board.Robber , board.Pirate = -1 , -1
	deal := func( counts map[ string ]int ) ( list []string ) {
		for _ , name := range []string{ Forest , Pasture , Fields , Hills , Mountains } {
			for i := 0; i < counts[ name ]; i++ { list = append( list , name ) }
		}
		rng.Shuffle( len( list ) , func( i int , j int ) { list[ i ] , list[ j ] = list[ j ] , list[ i ] } )
		return
	}
	outer , inner := deal( plan.outer ) , deal( plan.inner )
	for i := range board.Hexes {
		hex := &board.Hexes[ i ]
		hex.Number = plan.numbers[ i ]
		switch {
		case has( plan.deserts , i ):
			hex.Terrain = Desert
		case has( plan.castles , i ):
			hex.Terrain = CastleHex
		case has( plan.coast , i ):
			hex.Terrain , outer = outer[ 0 ] , outer[ 1: ]
		default:
			hex.Terrain , inner = inner[ 0 ] , inner[ 1: ]
		}
	}
	placeHarbors( &board , rng , plan.size.harbors )
	return
}

// siege is whether the game is Barbarian Attack.
func ( state *State ) siege() ( result bool ) {
	result = state.Options.Plays( ScenarioBarbarians ) && state.Siege != nil
	return
}

// startSiege puts the first barbarians on the 2 and the 12, deals the
// scenario's deck in place of the base one, and turns gold on. With Cities &
// Knights there is neither deck nor a defender's point to win (X-18).
func ( state *State ) startSiege( rng *rand.Rand ) {
	plan := siegeFor( len( state.Players ) )
	siege := &Siege{ Coast: []int{} , Camps: make( []int , len( state.Board.Hexes ) ) ,
		Supply: plan.barbarians , Knights: []Lance{} , Used: []string{} }
	// A hex whose number went elsewhere is safe, as the swamp is (X-8), and one
	// that has both the 2 and the 12 starts with a single barbarian.
	for _ , hex := range plan.coast {
		if state.mode() == nil && state.Board.Hexes[ hex ].Number > 0 { siege.Coast = append( siege.Coast , hex ) }
	}
	// With all five scenarios the island is another one, and no barbarian is
	// on it yet (X-11).
	if state.ultimate() { siege.Coast = state.Board.siegeCoast() }
	camps := !state.ultimate()
	if state.mode() != nil {
		siege.Coast = state.Board.homeCoast()
		camps = siegeShores[ state.Options.Sea ].camps
	}
	for _ , hex := range siege.Coast {
		if camps && has( siegeCamps , state.Board.Hexes[ hex ].Number ) {
			siege.Camps[ hex ]++
			siege.Supply--
		}
	}
	state.GoldOn = true
	state.Siege = siege
	if state.Cities != nil {
		state.Cities.Tokens = 0
		return
	}
	state.Deck = []string{}
	for _ , card := range siegeCards {
		for i := 0; i < card.count; i++ { state.Deck = append( state.Deck , card.kind ) }
	}
	rng.Shuffle( len( state.Deck ) , func( i int , j int ) { state.Deck[ i ] , state.Deck[ j ] = state.Deck[ j ] , state.Deck[ i ] } )
}

// ---- conquest ----------------------------------------------------------------

// conquered is whether hex holds a full camp of barbarians.
func ( state *State ) conquered( hex int ) ( result bool ) {
	result = state.siege() && hex >= 0 && hex < len( state.Siege.Camps ) && state.Siege.Camps[ hex ] >= SiegeFull
	return
}

// overrun is whether vertex is a corner of a conquered hex, where nothing is
// built (T-10.3).
func ( state *State ) overrun( vertex int ) ( result bool ) {
	if !state.siege() { return }
	for _ , hex := range state.Board.Vertices[ vertex ].Hexes {
		if state.conquered( hex ) { return true }
	}
	return
}

// overrunEdge is whether edge is a side of a conquered hex.
func ( state *State ) overrunEdge( edge int ) ( result bool ) {
	if !state.siege() { return }
	for _ , hex := range state.Board.Edges[ edge ].Hexes {
		if state.conquered( hex ) { return true }
	}
	return
}

// fallen is whether the building on vertex is conquered: it is worth nothing
// and its harbor is closed. A metropolis never is (X-18).
func ( state *State ) fallen( vertex int ) ( result bool ) {
	result = state.cutOff( vertex ) && state.Board.Vertices[ vertex ].Metropolis == ""
	return
}

// cutOff is whether the building on vertex touches a conquered hex and no land
// that is not (shelters).
func ( state *State ) cutOff( vertex int ) ( result bool ) {
	if !state.siege() || state.Board.Vertices[ vertex ].Owner < 0 { return }
	taken := false
	for _ , hex := range state.Board.Vertices[ vertex ].Hexes {
		if state.shelters( hex ) { return }
		if state.conquered( hex ) { taken = true }
	}
	result = taken
	return
}

// coastal is the coastal hexes with this number: one, or two for the 5 and
// the 9 of the bigger island.
func ( state *State ) coastal( number int ) ( hexes []int ) {
	for _ , index := range state.Siege.Coast {
		if state.Board.Hexes[ index ].rolls( number ) { hexes = append( hexes , index ) }
	}
	return
}

// besiege is what follows a building put up in the action phase: an attack,
// while barbarians are left (T-10.3).
func ( state *State ) besiege() {
	if !state.siege() || state.Siege.Supply == 0 { return }
	state.interrupt( PhaseSteps )
	state.queue( StepLanding )
}

// provoke is what follows a city improvement: one roll, and a barbarian on
// the coastal hex with that number (X-18).
func ( state *State ) provoke() {
	if !state.siege() || state.Siege.Supply == 0 { return }
	state.interrupt( PhaseSteps )
	state.queue( StepIncursion )
}

// incursion is StepIncursion. A 7 is no hex's number and is rolled again.
func ( state *State ) incursion( rng *rand.Rand ) {
	dice := [ 2 ]int{}
	for sum := 0; sum == 0 || sum == 7; sum = dice[ 0 ] + dice[ 1 ] { dice = [ 2 ]int{ rng.IntN( 6 ) + 1 , rng.IntN( 6 ) + 1 } }
	state.land( dice )
}

// land puts a barbarian on every coastal hex with the dice's number that is
// not full, while there are any left. A hex that falls loses the merchant
// (X-18).
func ( state *State ) land( dice [ 2 ]int ) {
	sum := dice[ 0 ] + dice[ 1 ]
	hexes := state.coastal( sum )
	// Only on the islands of X-11 may a number be missing from the coast.
	if len( hexes ) == 0 { state.log( -1 , "landing_missed" , map[ string ]any{ "dice": dice , "sum": sum } ) }
	for _ , hex := range hexes { state.disembark( dice , hex ) }
}

// disembark is one barbarian landing on hex, if it has room.
func ( state *State ) disembark( dice [ 2 ]int , hex int ) {
	siege := state.Siege
	args := map[ string ]any{ "dice": dice , "sum": dice[ 0 ] + dice[ 1 ] , "hex": hex }
	fell := false
	if siege.Camps[ hex ] < SiegeFull && siege.Supply > 0 {
		state.encamp( hex )
		siege.Supply--
		if siege.Assault != nil { siege.Assault.Hit = append( siege.Assault.Hit , hex ) }
		args[ "count" ] = siege.Camps[ hex ]
		if fell = siege.Camps[ hex ] == SiegeFull; fell { args[ "conquered" ] = true }
	}
	state.log( -1 , "landing" , args )
	if fell && state.Cities != nil && state.Cities.Merchant == hex {
		state.log( state.Cities.Trader , "merchant_lost" , map[ string ]any{ "hex": hex } )
		state.Cities.Merchant , state.Cities.Trader = -1 , -1
	}
}

// landing is StepLanding: up to three rolls, each a total that is not 7 and
// not one already rolled, each landing a barbarian on every coastal hex with
// that number that is not full, while there are any left.
func ( state *State ) landing( rng *rand.Rand ) {
	if shore , found := state.shore(); found {
		state.storm( rng , shore )
		return
	}
	siege := state.Siege
	rolled := []int{}
	for len( rolled ) < SiegeLandings && siege.Supply > 0 {
		dice , sum := [ 2 ]int{} , 0
		for sum == 0 || sum == 7 || has( rolled , sum ) {
			dice = [ 2 ]int{ rng.IntN( 6 ) + 1 , rng.IntN( 6 ) + 1 }
			sum = dice[ 0 ] + dice[ 1 ]
		}
		rolled = append( rolled , sum )
		state.land( dice )
	}
	state.nextPost()
}

// ---- knights -----------------------------------------------------------------

// lanceAt is the index in Siege.Knights of the knight on edge, -1 for none.
func ( state *State ) lanceAt( edge int ) ( index int ) {
	index = -1
	for i , lance := range state.Siege.Knights {
		if lance.Edge == edge { index = i }
	}
	return
}

// lancesLeft is the knights seat has not put on the board.
func ( state *State ) lancesLeft( seat int ) ( count int ) {
	count = SiegeKnights
	if !state.siege() { return }
	for _ , lance := range state.Siege.Knights {
		if lance.Seat == seat { count-- }
	}
	return
}

// castleSide is whether edge is one of a castle's.
func ( state *State ) castleSide( edge int ) ( result bool ) {
	for _ , hex := range state.Board.Edges[ edge ].Hexes {
		if state.Board.Hexes[ hex ].Terrain == CastleHex { result = true }
	}
	return
}

// freeSides is the edges with no knight, the castles' only when castle is
// set.
func ( state *State ) freeSides( castle bool ) ( edges []int ) {
	edges = []int{}
	for i := range state.Board.Edges {
		if state.lanceAt( i ) < 0 && state.homeSide( i ) && ( !castle || state.castleSide( i ) ) { edges = append( edges , i ) }
	}
	return
}

// guards is the knights on hex's sides, a knight on a side two hexes share
// counting for both.
func ( state *State ) guards( hex int ) ( lances []Lance ) {
	for _ , lance := range state.Siege.Knights {
		if has( state.Board.Edges[ lance.Edge ].Hexes , hex ) { lances = append( lances , lance ) }
	}
	return
}

// slant is an edge's direction class, as the castle's die faces name them
// (T-10.5): 1 for the sides like the castle's upper left and lower right, 2
// for those like its upper right and lower left, 3 for the upright ones.
func ( board *Board ) slant( edge int ) ( class int ) {
	a , b := board.Vertices[ board.Edges[ edge ].A ] , board.Vertices[ board.Edges[ edge ].B ]
	dx , dy := b.X - a.X , b.Y - a.Y
	switch {
	case dx == 0:
		class = 3
	case dx * dy > 0:
		class = 2
	default:
		class = 1
	}
	return
}

// faceSlant is the direction class a die face picks: 1 or 6, 2 or 5, 3 or 4.
func faceSlant( face int ) ( class int ) {
	class = min( face , 7 - face )
	return
}

// placeLance puts a knight of seat's on edge.
func ( state *State ) placeLance( seat int , edge int ) {
	state.Siege.Knights = append( state.Siege.Knights , Lance{ KnightPiece: KnightPiece{ Seat: seat } , Edge: edge } )
	state.log( seat , "lance" , map[ string ]any{ "edge": edge } )
}

// marchDistances is how many steps every edge is from from, edge to edge
// through a shared corner, up to MarchFar; -1 beyond.
func ( state *State ) marchDistances( from int ) ( steps []int ) {
	board := &state.Board
	steps = make( []int , len( board.Edges ) )
	for i := range steps { steps[ i ] = -1 }
	steps[ from ] = 0
	frontier := []int{ from }
	for depth := 1; depth <= MarchFar && len( frontier ) > 0; depth++ {
		next := []int{}
		for _ , edge := range frontier {
			for _ , end := range []int{ board.Edges[ edge ].A , board.Edges[ edge ].B } {
				for _ , side := range board.Vertices[ end ].Edges {
					if steps[ side ] < 0 && state.homeSide( side ) {
						steps[ side ] = depth
						next = append( next , side )
					}
				}
			}
		}
		frontier = next
	}
	return
}

// marchSpots is where the knight on from may end its march: a side with no
// knight, not the castle's, within MarchNear (near) or MarchFar (far).
func ( state *State ) marchSpots( from int ) ( near []int , far []int ) {
	near , far = []int{} , []int{}
	for edge , steps := range state.marchDistances( from ) {
		if steps <= 0 || state.lanceAt( edge ) >= 0 || state.castleSide( edge ) { continue }
		if steps <= MarchNear {
			near = append( near , edge )
		} else {
			far = append( far , edge )
		}
	}
	return
}

// nearestSides is the free sides closest to from, within MarchNear.
func ( state *State ) nearestSides( from int ) ( edges []int ) {
	near , _ := state.marchSpots( from )
	steps , least := state.marchDistances( from ) , MarchNear
	for _ , edge := range near { least = min( least , steps[ edge ] ) }
	for _ , edge := range near {
		if steps[ edge ] == least { edges = append( edges , edge ) }
	}
	return
}

// rides is where seat's knight on from may go now: near and far as marchSpots
// has them, far only for a grain, or with Cities & Knights for a ready knight,
// and the sides no further than near with a weaker rival it may drive off
// (X-18).
func ( state *State ) rides( seat int , from int ) ( near []int , far []int , foes []int ) {
	near , far = state.marchSpots( from )
	if !state.lances() {
		if !state.Siege.Spurred && !state.Players[ seat ].Hand.Has( MarchCost ) { far = []int{} }
		return
	}
	piece := state.knightOn( from )
	if !piece.Ready || !piece.Active {
		far = []int{}
		return
	}
	for edge , steps := range state.marchDistances( from ) {
		if steps <= 0 || steps > MarchNear || state.castleSide( edge ) { continue }
		if other := state.knightOn( edge ); other != nil && other.Seat != seat && other.Level < piece.Level { foes = append( foes , edge ) }
	}
	return
}

// marching is whether the actor has begun moving knights, or in Traders &
// Barbarians their wagon, which ends the action phase.
func ( state *State ) marching() ( result bool ) {
	result = ( state.siege() && state.Siege.Marching ) || ( state.commerce() && state.Commerce.Moving ) || ( state.explorers() && state.Explorers.Moving )
	return
}

// marches is the knight moves open to seat now, each with where it may go.
func ( state *State ) marches( seat int ) ( moves []LanceMove ) {
	moves = []LanceMove{}
	if !state.siege() || seat != state.Actor || state.Phase != PhaseMain || state.Building || state.knightsHeld() != nil { return }
	for _ , lance := range state.Siege.Knights {
		if !state.commands( seat , lance ) || has( state.Siege.Moved , lance.Edge ) { continue }
		near , far , foes := state.rides( seat , lance.Edge )
		if len( near ) + len( far ) + len( foes ) > 0 { moves = append( moves , LanceMove{ From: lance.Edge , Near: near , Far: far , Foes: foes } ) }
	}
	return
}

// bound is seat's knights on castle sides with somewhere to go: they must
// march before the turn ends (T-10.5).
func ( state *State ) bound( seat int ) ( edges []int ) {
	edges = []int{}
	if !state.siege() { return }
	for _ , lance := range state.Siege.Knights {
		if !state.commands( seat , lance ) || !state.castleSide( lance.Edge ) { continue }
		if near , _ := state.marchSpots( lance.Edge ); len( near ) > 0 { edges = append( edges , lance.Edge ) }
	}
	return
}

// commands is whether seat may move this knight now: its own, or in Catan for
// Two the neutral one. A seat's own knights move first, so the neutral waits
// for those on the castle, and once it has moved the rest stay (T-10.8).
func ( state *State ) commands( seat int , lance Lance ) ( result bool ) {
	if lance.Seat == seat {
		result = !state.neutralMoved()
		return
	}
	if lance.Seat != neutralSeat { return }
	for _ , other := range state.Siege.Knights {
		if other.Seat != seat || !state.castleSide( other.Edge ) { continue }
		if near , _ := state.marchSpots( other.Edge ); len( near ) > 0 { return }
	}
	result = true
	return
}

// neutralMoved is whether the neutral knight has marched this turn.
func ( state *State ) neutralMoved() ( result bool ) {
	for _ , lance := range state.Siege.Knights {
		if lance.Seat == neutralSeat && has( state.Siege.Moved , lance.Edge ) { result = true }
	}
	return
}

// march moves seat's knight from one edge to another (T-10.5), once a turn
// for each knight. The first march ends the action phase.
func ( state *State ) march( seat int , from int , to int ) ( err error ) {
	if state.Phase != PhaseMain || state.Building {
		err = refuse( "you cannot move knights now" )
		return
	}
	if err = state.knightsHeld(); err != nil { return }
	if from < 0 || from >= len( state.Board.Edges ) || to < 0 || to >= len( state.Board.Edges ) {
		err = refuse( "choose one of your knights and where it goes" )
		return
	}
	index := state.lanceAt( from )
	if index < 0 || ( state.Siege.Knights[ index ].Seat != seat && state.Siege.Knights[ index ].Seat != neutralSeat ) {
		err = refuse( "you have no knight there" )
		return
	}
	if !state.commands( seat , state.Siege.Knights[ index ] ) {
		err = refuse( "your own knights move before the neutral one" )
		return
	}
	if has( state.Siege.Moved , from ) {
		err = refuse( "that knight has already moved this turn" )
		return
	}
	near , far := state.marchSpots( from )
	paid := false
	var driven *KnightPiece
	if state.lances() {
		var foes []int
		near , far , foes = state.rides( seat , from )
		if has( foes , to ) {
			piece := state.liftKnight( to )
			driven = &piece
			index = state.lanceAt( from )
		}
	}
	switch {
	case driven != nil:
	case has( near , to ):
	case state.lances() && has( far , to ):
	case state.lances():
		err = refuse( "a knight goes up to 3 sides, or 5 if it was awake when your turn began, to a free side that is not the castle's" )
		return
	case has( far , to ) && state.Siege.Spurred:
	case has( far , to ):
		if err = state.pay( seat , MarchCost ); err != nil {
			err = refuse( "marching that far takes a grain" )
			return
		}
		paid = true
		// One grain is enough for all of a seat's knights with all five
		// scenarios (X-11).
		state.Siege.Spurred = state.ultimate()
	default:
		err = refuse( "a knight goes up to 3 sides, or 5 for a grain, to a side with no knight and not the castle's" )
		return
	}
	lance := &state.Siege.Knights[ index ]
	lance.Edge = to
	slept := state.lances() && !has( near , to )
	if slept { lance.Active , lance.Ready = false , false }
	state.Siege.Moved = append( state.Siege.Moved , to )
	state.Siege.Marching = true
	state.Trade = nil
	if driven != nil {
		state.log( seat , "displace_knight" , map[ string ]any{ "target": driven.Seat , "from": from , "edge": to } )
		state.rehome( to , *driven )
		return
	}
	args := map[ string ]any{ "from": from , "to": to }
	if paid { args[ "grain" ] = true }
	if slept { args[ "slept" ] = true }
	state.log( seat , "march" , args )
	return
}

// ---- the end of a turn -------------------------------------------------------

// siegeEnding is endTurn's part (T-10.5): it refuses while a knight of
// seat's waits on a castle side; otherwise the coastal hexes are checked in
// order and every one with more knights round it than barbarians on it is
// freed. With Cities & Knights those awake count, by their strength, and
// fighting puts them to sleep, so each fights for one hex (X-18).
func ( state *State ) siegeEnding( rng *rand.Rand , seat int ) ( err error ) {
	if !state.siege() { return }
	if len( state.bound( seat ) ) > 0 {
		err = refuse( "a knight on the castle must ride out before your turn ends" )
		return
	}
	for _ , hex := range state.field() {
		guards , strength := state.fighters( hex )
		if camp := state.Siege.Camps[ hex ]; camp > 0 && strength > camp { state.liberate( rng , hex , guards ) }
	}
	state.Siege.Moved , state.Siege.Marching , state.Siege.Spurred = nil , false , false
	return
}

// fighters is the guards of hex that fight for it, and their strength.
func ( state *State ) fighters( hex int ) ( lances []Lance , strength int ) {
	for _ , lance := range state.guards( hex ) {
		if state.lances() && !lance.Active { continue }
		lances = append( lances , lance )
		strength += lance.strength()
	}
	return
}

// demoted is the level a knight steps down to when the die picks it, the next
// one below with a piece to spare, 0 to leave the board (X-18).
func ( state *State ) demoted( piece KnightPiece ) ( level int ) {
	if !state.lances() { return }
	for level = piece.Level - 1; level > 0 && state.knightsLeft( piece.Seat , level ) <= 0; { level-- }
	return
}

// liberate frees hex: its barbarians are shared out as prisoners among the
// players with a knight there, and a die takes the knights on the sides of
// one direction off the board, each paying its owner SiegeGold. With Cities &
// Knights one with a level to lose steps down instead (X-18).
func ( state *State ) liberate( rng *rand.Rand , hex int , guards []Lance ) {
	siege := state.Siege
	camp := siege.Camps[ hex ]
	state.clearCamp( hex )
	counts := map[ int ]int{}
	involved := []int{}
	for i := range state.Players {
		seat := ( state.Actor + i ) % len( state.Players )
		for _ , lance := range guards {
			if lance.Seat == seat { counts[ seat ] += lance.strength() }
		}
		if counts[ seat ] > 0 { involved = append( involved , seat ) }
	}
	// Catan for Two's neutral knight takes its share, which nobody gets.
	for _ , lance := range guards {
		if lance.Seat == neutralSeat {
			counts[ neutralSeat ] = 1
			involved = append( involved , neutralSeat )
		}
	}
	state.log( -1 , "expel" , map[ string ]any{ "hex": hex , "barbarians": camp , "knights": len( guards ) } )
	switch {
	case len( involved ) == 1:
		state.imprison( involved[ 0 ] , camp )
	case camp >= len( involved ):
		for _ , seat := range involved { state.imprison( seat , 1 ) }
		if left := camp - len( involved ); left > 0 {
			most := 0
			for _ , seat := range involved { most = max( most , counts[ seat ] ) }
			top := []int{}
			for _ , seat := range involved {
				if counts[ seat ] == most { top = append( top , seat ) }
			}
			order := state.rollOff( rng , top )
			state.imprison( order[ 0 ] , left )
			for _ , seat := range order[ 1: ] { state.ransom( seat ) }
		}
	default:
		order := state.rollOff( rng , involved )
		for i , seat := range order {
			if i < camp {
				state.imprison( seat , 1 )
			} else {
				state.ransom( seat )
			}
		}
	}
	face := rng.IntN( 6 ) + 1
	class := faceSlant( face )
	hit := []Lance{}
	for _ , lance := range guards {
		if lance.Seat != neutralSeat && state.Board.slant( lance.Edge ) == class { hit = append( hit , lance ) }
		if piece := &siege.Knights[ state.lanceAt( lance.Edge ) ]; state.lances() { piece.Active , piece.Ready = false , false }
	}
	// The weakest first: the pieces they free are there for the others.
	sort.SliceStable( hit , func( i int , j int ) bool { return hit[ i ].Level < hit[ j ].Level } )
	lost := 0
	for _ , lance := range hit {
		index := state.lanceAt( lance.Edge )
		args := state.solace( lance.Seat )
		args[ "edge" ] = lance.Edge
		if level := state.demoted( lance.KnightPiece ); level > 0 {
			siege.Knights[ index ].Level = level
			args[ "level" ] = level
			state.log( lance.Seat , "knight_demoted" , args )
			continue
		}
		siege.Knights = append( append( []Lance{} , siege.Knights[ :index ]... ) , siege.Knights[ index + 1: ]... )
		lost++
		state.log( lance.Seat , "knight_lost" , args )
	}
	losses := map[ string ]any{ "hex": hex , "face": face , "lost": lost }
	if len( hit ) > lost { losses[ "demoted" ] = len( hit ) - lost }
	state.log( involved[ 0 ] , "knight_losses" , losses )
}

// imprison gives seat count prisoners.
func ( state *State ) imprison( seat int , count int ) {
	if seat == neutralSeat {
		state.log( -1 , "neutral_prisoners" , map[ string ]any{ "count": count } )
		return
	}
	state.Players[ seat ].Prisoners += count
	// With Cities & Knights the pieces never run out (X-18): the prisoners
	// are a count, and the barbarians go back to the supply.
	if state.Cities != nil { state.Siege.Supply += count }
	state.log( seat , "prisoners" , map[ string ]any{ "count": count } )
}

// ransom is SiegeGold for a player who took part in a victory and got no
// prisoner (or lost the roll for the last one).
func ( state *State ) ransom( seat int ) {
	if seat == neutralSeat { return }
	state.log( seat , "ransom" , state.solace( seat ) )
}

// rollOff is seats from the highest die roll to the lowest, ties rolling
// again among themselves.
func ( state *State ) rollOff( rng *rand.Rand , seats []int ) ( order []int ) {
	if len( seats ) <= 1 {
		order = append( []int{} , seats... )
		return
	}
	rolls := map[ int ]int{}
	shown := map[ string ]any{}
	for _ , seat := range seats {
		rolls[ seat ] = rng.IntN( 6 ) + 1
		if seat == neutralSeat { rolls[ seat ] = DuelNeutralFace }
		shown[ strconv.Itoa( seat ) ] = rolls[ seat ]
	}
	state.log( -1 , "roll_off" , map[ string ]any{ "rolls": shown } )
	faces := []int{}
	for _ , seat := range seats {
		if !has( faces , rolls[ seat ] ) { faces = append( faces , rolls[ seat ] ) }
	}
	sort.Sort( sort.Reverse( sort.IntSlice( faces ) ) )
	for _ , face := range faces {
		tied := []int{}
		for _ , seat := range seats {
			if rolls[ seat ] == face { tied = append( tied , seat ) }
		}
		order = append( order , state.rollOff( rng , tied )... )
	}
	return
}

// prisonerPoints is what seat's prisoners are worth.
func ( state *State ) prisonerPoints( seat int ) ( points int ) {
	if !state.siege() { return }
	each := PrisonersPoint
	if state.Cities != nil { each = CitiesPrisonersPoint }
	points = state.Players[ seat ].Prisoners / each
	return
}

// ---- development cards -------------------------------------------------------

// cardsLeft is the development cards a seat could still buy: the deck, and
// in this scenario the played ones that are shuffled into a new one.
func ( state *State ) cardsLeft() ( count int ) {
	count = len( state.Deck )
	if state.siege() { count += len( state.Siege.Used ) }
	return
}

// drawSiege is the top card, the played ones shuffled into a new deck first
// when it has run out.
func ( state *State ) drawSiege( rng *rand.Rand ) ( card string ) {
	if len( state.Deck ) == 0 {
		state.Deck , state.Siege.Used = state.Siege.Used , []string{}
		rng.Shuffle( len( state.Deck ) , func( i int , j int ) { state.Deck[ i ] , state.Deck[ j ] = state.Deck[ j ] , state.Deck[ i ] } )
		state.log( -1 , "reshuffle" , nil )
	}
	card = state.Deck[ 0 ]
	state.Deck = state.Deck[ 1: ]
	state.Siege.Used = append( state.Siege.Used , card )
	return
}

// buySiege is buy_card in this scenario (T-10.4): the card is played at
// once, and any number may be bought.
func ( state *State ) buySiege( rng *rand.Rand , seat int ) ( err error ) {
	if state.cardsLeft() == 0 {
		err = refuse( "there are no development cards left" )
		return
	}
	if err = state.pay( seat , CostCard ); err != nil { return }
	state.dealSiege( rng , seat )
	return
}

// dealSiege is seat drawing a card and playing it.
func ( state *State ) dealSiege( rng *rand.Rand , seat int ) {
	// A Capture with no barbarian on the coast is put aside for another card;
	// the count stops a deck of nothing else from going round for ever.
	for tries := state.cardsLeft(); tries > 0; tries-- {
		card := state.drawSiege( rng )
		state.log( seat , "siege_card" , map[ string ]any{ "card": card } )
		if card == CardCapture && len( state.captives() ) == 0 { continue }
		state.playSiege( seat , card )
		return
	}
	return
}

// captives is the hexes with a barbarian on them.
func ( state *State ) captives() ( hexes []int ) {
	hexes = []int{}
	for _ , hex := range state.field() {
		if state.Siege.Camps[ hex ] > 0 { hexes = append( hexes , hex ) }
	}
	return
}

// capture is seat taking a barbarian off hex as a prisoner.
func ( state *State ) capture( seat int , hex int ) {
	state.decamp( seat , hex )
	state.imprison( seat , 1 )
	state.log( seat , "capture" , map[ string ]any{ "hex": hex } )
}

// playSiege is what a card bought by seat does.
func ( state *State ) playSiege( seat int , card string ) {
	switch card {
	case CardCapture:
		state.offer( Choice{ Kind: ChoiceCapture , Seat: seat , Spots: state.captives() } )
	case CardMuster , CardRider:
		// A Knighthood arms a ship in Corsair Coast besides (X-16.5).
		if card == CardMuster && state.mode() == corsairsMode && !state.cutFromHome( seat ) { corsairsKnight( state , seat , true ) }
		spots := state.freeSides( card == CardMuster )
		if state.lancesLeft( seat ) == 0 || len( spots ) == 0 {
			state.log( seat , "no_lance" , nil )
			return
		}
		kind := ChoiceMuster
		if card == CardRider { kind = ChoiceRider }
		state.offer( Choice{ Kind: kind , Seat: seat , Spots: spots } )
	case CardBribe:
		state.Players[ seat ].Gold += BribeGold
		state.log( seat , "bribe_gold" , map[ string ]any{ "gold": BribeGold } )
		state.Siege.Bribe = &Bribe{ Seat: seat , Left: 2 , From: []int{} , To: []int{} }
		state.nextBribe()
	}
}

// offer asks a card's choice, or answers it at once when it has one spot.
func ( state *State ) offer( choice Choice ) {
	if len( choice.Spots ) == 1 {
		state.settleSiege( choice , choice.Spots[ 0 ] )
		return
	}
	if len( choice.Spots ) > 0 { state.ask( choice ) }
}

// nextBribe carries a Treason card on: the barbarians to move are taken from
// different coastal hexes (from the supply when the coast has too few), then
// put on other unconquered ones, each a different hex. Any with nowhere to go
// go back to the supply.
func ( state *State ) nextBribe() {
	siege := state.Siege
	bribe := siege.Bribe
	if bribe == nil { return }
	if bribe.Left > 0 {
		spots := []int{}
		for _ , hex := range state.captives() {
			if !has( bribe.From , hex ) { spots = append( spots , hex ) }
		}
		if len( spots ) > 0 {
			state.offer( Choice{ Kind: ChoiceBribeFrom , Seat: bribe.Seat , Count: bribe.Left , Spots: spots } )
			return
		}
		count := min( bribe.Left , siege.Supply )
		siege.Supply -= count
		bribe.Carry += count
		bribe.Left = 0
		if count > 0 { state.log( bribe.Seat , "bribe_supply" , map[ string ]any{ "count": count } ) }
	}
	if bribe.Carry > 0 {
		spots := []int{}
		for _ , hex := range state.field() {
			if !has( bribe.From , hex ) && !has( bribe.To , hex ) && siege.Camps[ hex ] < SiegeFull { spots = append( spots , hex ) }
		}
		if len( spots ) > 0 {
			state.offer( Choice{ Kind: ChoiceBribeTo , Seat: bribe.Seat , Count: bribe.Carry , Spots: spots } )
			return
		}
		siege.Supply += bribe.Carry
		bribe.Carry = 0
	}
	siege.Bribe = nil
}

// settleSiege carries out a card's choice: hex or edge is one of its spots.
func ( state *State ) settleSiege( choice Choice , spot int ) {
	siege := state.Siege
	seat := choice.Seat
	switch choice.Kind {
	case ChoiceCapture:
		state.capture( seat , spot )
	case ChoiceLanding:
		state.disembark( siege.Assault.Dice , spot )
	case ChoiceMuster , ChoiceRider:
		state.placeLance( seat , spot )
		state.neutralLance( seat )
	case ChoiceBribeFrom:
		bribe := siege.Bribe
		state.decamp( seat , spot )
		bribe.Left--
		bribe.Carry++
		bribe.From = append( bribe.From , spot )
		state.log( seat , "bribe_from" , map[ string ]any{ "hex": spot } )
		state.nextBribe()
	case ChoiceBribeTo:
		bribe := siege.Bribe
		state.encamp( spot )
		bribe.Carry--
		bribe.To = append( bribe.To , spot )
		args := map[ string ]any{ "hex": spot }
		if siege.Camps[ spot ] == SiegeFull { args[ "conquered" ] = true }
		state.log( seat , "bribe_to" , args )
		// Beside which path it stands comes first (X-1).
		if !state.nextPost() { state.nextBribe() }
	}
}

// chooseSiege answers a card's choice; handled is false for other kinds.
func ( state *State ) chooseSiege( choice Choice , action Action ) ( handled bool , err error ) {
	handled = true
	switch choice.Kind {
	case ChoiceCapture , ChoiceBribeFrom , ChoiceBribeTo , ChoiceLanding:
		if !has( choice.Spots , action.Hex ) {
			err = refuse( "choose one of the hexes shown" )
			return
		}
		state.settleSiege( choice , action.Hex )
	case ChoiceMuster , ChoiceRider:
		if !has( choice.Spots , action.Edge ) {
			err = refuse( "choose one of the sides shown" )
			return
		}
		state.settleSiege( choice , action.Edge )
	default:
		handled = false
	}
	return
}

// anySiege is an answer always allowed: the first spot.
func ( state *State ) anySiege( choice Choice , action *Action ) ( handled bool ) {
	handled = true
	switch choice.Kind {
	case ChoiceCapture , ChoiceBribeFrom , ChoiceBribeTo , ChoiceLanding:
		action.Hex = first( choice.Spots )
	case ChoiceMuster , ChoiceRider:
		action.Edge = first( choice.Spots )
	default:
		handled = false
	}
	return
}

// ---- what everyone sees ------------------------------------------------------

// siegeView is the scenario as everyone sees it, with the conquered hexes and
// buildings worked out; nil without it.
func ( state *State ) siegeView() ( view *Siege ) {
	if !state.siege() { return }
	copied := *state.Siege
	view = &copied
	view.Taken , view.Fallen = []int{} , []int{}
	for hex := range state.Board.Hexes {
		if state.conquered( hex ) { view.Taken = append( view.Taken , hex ) }
	}
	for vertex := range state.Board.Vertices {
		if state.fallen( vertex ) { view.Fallen = append( view.Fallen , vertex ) }
	}
	return
}

// siegeLegal is the knight moves open to seat, nil outside the scenario.
func ( state *State ) siegeLegal( seat int ) ( legal *SiegeLegal ) {
	if !state.siege() { return }
	legal = &SiegeLegal{ Marches: state.marches( seat ) , Bound: []int{} }
	if seat == state.Actor && !state.voteDue() { legal.Bound = state.bound( seat ) }
	return
}

// knightsOnBoard is how many knights seat has standing.
func ( state *State ) knightsOnBoard( seat int ) ( count int ) {
	count = SiegeKnights - state.lancesLeft( seat )
	return
}
