package engine

import (
	math "math"
	rand "math/rand/v2"
	slices "slices"
	sort "sort"
	strings "strings"
)

// All five Traders & Barbarians scenarios in one game (docs/spec/06, X-11), on
// islands of its own: 27 hexes, or 37 for five and six seats. Each scenario's
// file still carries its rules; what the five together change is said where
// the rule is, behind State.ultimate. This file has the boards, the bandit,
// who here may also stand on a fishing ground and be driven off by a wagon,
// and the order of the end of a turn: the caravan vote, then the knights, then
// the wagon.

// ultimateScenarios is the five, in the order of Scenarios.
var ultimateScenarios = []string{ ScenarioFishing , ScenarioRivers , ScenarioTrains , ScenarioBarbarians , ScenarioCommerce }

const (
	// UltimateWinPoints is what the five are played to, the harbor masters
	// award among the points.
	UltimateWinPoints = 15
	// What the river costs a wagon here, with no bridge and with one, and the
	// toll for a rival's bridge. A caravan wagon on a path takes CaravanMP off.
	UltimateRiverMP  = 4
	UltimateBridgeMP = 1
	CaravanMP        = 1
	// BanditMP is what the bandit adds on the sides and paths of its hex.
	BanditMP = 2
	// BanditEdge is the edge drive_off names for the bandit.
	BanditEdge = -1
)

// ChoiceDriveBandit is where the bandit a wagon drove off goes: hex, one of
// its spots.
const ChoiceDriveBandit = "drive_bandit"

// ultimate is whether these options are all five scenarios together.
func ( options Options ) ultimate() ( result bool ) {
	result = slices.Equal( options.Scenarios , ultimateScenarios )
	return
}

func ( state *State ) ultimate() ( result bool ) {
	result = state.Options.ultimate()
	return
}

// ---- the boards ----------------------------------------------------------------

// ultimatePlan is the island for a number of seats: its rows, the sheet's
// boards, the river strips laid on them by the first letters of their hexes,
// what the empty places are dealt, the numbers in the order they are laid, the
// lakes' numbers, the fishing grounds and their numbers, and the harbors.
//
// A board has a letter for each hex, row by row: C the castle, K the palace, Q
// the quarry or the glassworks, L a lake, O the oasis, D the desert, m h p s a
// river's mountains, hills, pasture and swamp, and a dot for an empty place.
type ultimatePlan struct {
	rows    []int
	boards  []string
	strips  []string
	land    map[ string ]int
	numbers []int
	lakes   [][]int
	spots   [][ 2 ]int
	fish    []int
	harbors []int
}

var ultimateSmall = ultimatePlan{
	rows:    []int{ 3 , 4 , 5 , 6 , 5 , 4 },
	boards:  ultimateBoardsSmall,
	strips:  []string{ "mhs" , "mhps" },
	land:    map[ string ]int{ Hills: 1 , Forest: 4 , Pasture: 3 , Fields: 4 , Mountains: 1 },
	numbers: []int{ 5 , 2 , 6 , 3 , 8 , 10 , 9 , 12 , 11 , 4 , 8 , 10 , 9 , 4 , 5 , 6 , 3 , 11 },
	lakes:   [][]int{ LakeNumbers },
	spots:   [][ 2 ]int{ { 1 , -12 } , { 5 , -6 } , { 5 , 6 } , { 0 , 9 } , { -6 , 3 } , { -5 , -6 } },
	fish:    fishingSmall.numbers,
	harbors: standardLayout.harbors,
}

// ultimateLarge has the numbers of the 5-6 player game in the order of their
// letters, A to Zc, but for R and K, which have changed places.
var ultimateLarge = ultimatePlan{
	rows:    hugeLayout.rows,
	boards:  ultimateBoardsLarge,
	strips:  []string{ "mhs" , "mhps" , "mpp" },
	land:    map[ string ]int{ Hills: 3 , Forest: 6 , Pasture: 3 , Fields: 6 , Mountains: 2 },
	numbers: []int{ 2 , 5 , 4 , 6 , 3 , 9 , 8 , 11 , 11 , 10 , 12 , 3 , 8 , 4 , 8 , 10 , 11 , 6 , 10 , 5 , 4 , 9 , 5 , 9 , 12 , 3 , 2 , 6 },
	lakes:   [][]int{ LakeNumbers , SecondLakeNumbers },
	spots:   [][ 2 ]int{ { -6 , -6 } , { -4 , -12 } , { 0 , -12 } , { 6 , -6 } , { 8 , 0 } , { 6 , 6 } , { 0 , 12 } , { -6 , 6 } },
	fish:    fishingLarge.numbers,
	harbors: largeLayout.harbors,
}

// The sheet's boards, three to a line for the green, purple and orange die,
// and a line for each face of the other.
var ultimateBoardsSmall = []string{
	"K.. sC.. h..Ds mL.OpQ ...h. Q.m." , "Kmm DChh ..Ops ....sQ ...L. Q..." , "K.m .CDh m.O.s .h...Q .p.L. Qs.." ,
	"K.. .CD. m.mhs .hO..Q .p.L. Qs.." , "K.. C.D. .shms .L.OpQ ...h. Q.m." , "K.. sC.. .hODs ..m.pQ ..Lh. Q.m." ,
	"K.. sCD. mhO.. .hm..Q .p.L. Qs.." , "K.. .C.. ..ODs .L.mpQ ..hh. Qsm." , "K.m C.h. mDs.. .hOL.Q .p... Qs.." ,
	"K.. CD.. ..O.. mhps.Q ...L. Qshm" , "K.m CsLh .p..s .h.O.Q m..D. Q..." , "K.. C... ..OD. .L...Q .sphm Qshm" ,
	"K.. CD.. ..mhs .L.O.Q .sphm Q..." , "Km. .Ch. ...pD ..OmsQ ..hL. Qs.." , "K.. .C.m m..hD .hOs.Q .p.L. Qs.." ,
	"K.. C... mhps. ..O.LQ .mhs. QD.." , "K.. .C.. m.LsD .hO.hQ .p..m Qs.." , "K.. Cm.. .hO.s .s..pQ .LDh. Q.m." ,
}

var ultimateBoardsLarge = []string{
	"...Q ..... ..ppm. Q.LO.L. shm... .mhps ..CK" , "m..Q p.... p..... QL.O... s..L.. hmhps m.CK" , "..pQ .Lp.. ..m... Q..O.L. shm... .mhps ..CK" ,
	"m.sQ p.h.. p.m... QL.O.L. ...... .mhps ..CK" , "mhsQ .L... ..ppm. Q.LO... ...... .mhps ..CK" , "mppQ ..... ...... Q..O... sL..L. hmhps m.CK" ,
	"..sQ .mh.. .hm... QpmO... s.p... .LpL. ..CK" , "mhsQ .m... .h..L. Qp.O.p. s...p. .L.m. ..CK" , "mppQ .m... .h.... Qp.OmL. s...h. .L..s ..CK" ,
	"...Q .mLp. .h..p. Qp.Omm. s...h. .L..s ..CK" , "...Q .mmpp .hL... Qp.O..m s....h .L..s ..CK" , "..pQ .mp.. .hm.L. Qp.O..m s....h .L..s ..CK" ,
	"..sQ .L.p. ....h. Q.LOmm. ..p.h. .p..s m.CK" , "..sQ ...p. .L..h. Q..O.mm ....Lh .mpps ..CK" , "..sQ ...p. ...Lh. Q..Omm. shm.p. ...Lp ..CK" ,
	"..sQ ...p. ....h. Q..OLm. shmppm ..L.. ..CK" , "..sQ .L.p. ....h. Q..O.m. s...L. hmpp. m.CK" , "..sQ .L.p. ....h. Q..O.mm s...Lp h...p m.CK" ,
}

// ultimateFor is the plan for this many seats.
func ultimateFor( seats int ) ( plan ultimatePlan ) {
	plan = ultimateSmall
	if seats > ScenarioSeats { plan = ultimateLarge }
	return
}

// riverLand is the terrain of each letter of a river.
var riverLand = map[ byte ]string{ 'm': Mountains , 'h': Hills , 'p': Pasture , 's': Swamp }

// sideOffsets is where the hex across each side lies: side n runs from corner
// n to the next, so 0 is the upper right one and they go clockwise.
var sideOffsets = [ 6 ][ 2 ]int{ { 1 , -3 } , { 2 , 0 } , { 1 , 3 } , { -1 , 3 } , { -2 , 0 } , { -1 , -3 } }

// NewUltimateBoard lays out one of the sheet's boards for this many seats,
// picked at random, and fills the rest of it. The bandit starts on the desert,
// or off the island when there is none.
func NewUltimateBoard( rng *rand.Rand , seats int ) ( board Board ) {
	plan := ultimateFor( seats )
	board = plan.layout( rng , rng.IntN( len( plan.boards ) ) )
	return
}

// layout is board number which of the plan.
func ( plan ultimatePlan ) layout( rng *rand.Rand , which int ) ( board Board ) {
	board = buildGrid( plan.rows )
	board.Robber , board.Pirate = -1 , -1
	letters := strings.ReplaceAll( plan.boards[ which ] , " " , "" )
	board.layRivers( board.traceRivers( rng , letters , plan.strips ) )
	trade := []string{ Quarry , Glassworks }
	rng.Shuffle( len( trade ) , func( i int , j int ) { trade[ i ] , trade[ j ] = trade[ j ] , trade[ i ] } )
	lakes := append( [][]int{} , plan.lakes... )
	rng.Shuffle( len( lakes ) , func( i int , j int ) { lakes[ i ] , lakes[ j ] = lakes[ j ] , lakes[ i ] } )
	land := dealTerrain( rng , plan.land )
	places := []commercePlace{}
	for i := range board.Hexes {
		hex := &board.Hexes[ i ]
		switch letters[ i ] {
		case 'C':
			hex.Terrain = CastleHex
		case 'K':
			hex.Terrain = Palace
			places = append( places , commercePlace{ hex: i , kind: Palace } )
		case 'Q':
			hex.Terrain , trade = trade[ 0 ] , trade[ 1: ]
			places = append( places , commercePlace{ hex: i , kind: hex.Terrain } )
		case 'L':
			hex.Terrain , hex.Lake , lakes = Lake , append( []int{} , lakes[ 0 ]... ) , lakes[ 1: ]
		case 'O':
			hex.Terrain = WateringHole
		case 'D':
			hex.Terrain , board.Robber = Desert , i
		case '.':
			hex.Terrain , land = land[ 0 ] , land[ 1: ]
		}
	}
	board.layNumbers( rng , plan.numbers )
	skip := board.addGrounds( rng , plan.spots , plan.fish )
	for i , edge := range board.Edges {
		for _ , place := range places {
			if len( edge.Hexes ) == 1 && edge.Hexes[ 0 ] == place.hex { skip[ i ] = true }
		}
	}
	board.scatterHarbors( rng , plan.harbors , skip )
	for _ , place := range places { board.addPlaza( place.hex , place.kind , false ) }
	return
}

// across is the hex on the other side of side of hex, -1 for the sea.
func ( board *Board ) across( hex int , side int ) ( other int ) {
	other = slices.IndexFunc( board.Hexes , func( next Hex ) bool {
		return next.X == board.Hexes[ hex ].X + sideOffsets[ side ][ 0 ] && next.Y == board.Hexes[ hex ].Y + sideOffsets[ side ][ 1 ]
	} )
	return
}

// traceRivers finds the strips among a board's letters, each hex beside the
// one before, every river letter used once. Where the letters can be read in
// more than one way, one is picked. The river leaves a hex by the side of the
// next one, and the last by the coast most nearly straight on, if it has any.
func ( board *Board ) traceRivers( rng *rand.Rand , letters string , strips []string ) ( rivers [][]riverHex ) {
	// found is every reading: the hexes of the strips, one after the other.
	found := [][]int{}
	whole := strings.Join( strips , "" )
	starts := map[ int ]bool{}
	at := 0
	for _ , strip := range strips {
		starts[ at ] = true
		at += len( strip )
	}
	var walk func( path []int )
	walk = func( path []int ) {
		if len( path ) == len( whole ) {
			found = append( found , append( []int{} , path... ) )
			return
		}
		next := []int{}
		if starts[ len( path ) ] {
			for i := range board.Hexes { next = append( next , i ) }
		} else {
			for side := range sideOffsets {
				if other := board.across( path[ len( path ) - 1 ] , side ); other >= 0 { next = append( next , other ) }
			}
		}
		for _ , hex := range next {
			if letters[ hex ] == whole[ len( path ) ] && !has( path , hex ) { walk( append( path , hex ) ) }
		}
	}
	walk( []int{} )
	path := found[ rng.IntN( len( found ) ) ]
	for _ , strip := range strips {
		river := []riverHex{}
		ahead := 0
		for i := range strip {
			hex := path[ i ]
			place := riverHex{ x: board.Hexes[ hex ].X , y: board.Hexes[ hex ].Y , terrain: riverLand[ strip[ i ] ] , out: -1 }
			if i + 1 < len( strip ) {
				for side := range sideOffsets {
					if board.across( hex , side ) == path[ i + 1 ] { place.out , ahead = side , side }
				}
			} else {
				for _ , turn := range []int{ 0 , 1 , 5 , 2 , 4 } {
					if side := ( ahead + turn ) % 6; board.across( hex , side ) < 0 {
						place.out = side
						break
					}
				}
			}
			river = append( river , place )
		}
		path = path[ len( strip ): ]
		rivers = append( rivers , river )
	}
	return
}

// layNumbers lays the numbers in their order from a corner of the island round
// it and in, ring by ring, on the hexes that produce. The corner and the
// direction are picked from those that put the fewest 6s and 8s side by side.
func ( board *Board ) layNumbers( rng *rand.Rand , numbers []int ) {
	near := board.neighbors()
	ring := board.rings( near )
	corners := []int{}
	for i := range board.Hexes {
		if len( near[ i ] ) == 3 { corners = append( corners , i ) }
	}
	best , ways := -1 , [][]int{}
	for _ , corner := range corners {
		for _ , turn := range []float64{ 1 , -1 } {
			order := []int{}
			for i , hex := range board.Hexes {
				if _ , produces := terrainResource[ hex.Terrain ]; produces { order = append( order , i ) }
			}
			from := board.bearing( corner )
			along := func( hex int ) ( angle float64 ) {
				angle = math.Mod( turn * ( board.bearing( hex ) - from ) + 4 * math.Pi + 1e-6 , 2 * math.Pi )
				return
			}
			sort.SliceStable( order , func( i int , j int ) bool {
				if ring[ order[ i ] ] != ring[ order[ j ] ] { return ring[ order[ i ] ] < ring[ order[ j ] ] }
				return along( order[ i ] ) < along( order[ j ] )
			} )
			red := map[ int ]bool{}
			for i , hex := range order { red[ hex ] = numbers[ i ] == 6 || numbers[ i ] == 8 }
			count := 0
			for hex := range red {
				for _ , other := range near[ hex ] {
					if red[ hex ] && red[ other ] { count++ }
				}
			}
			if best < 0 || count < best { best , ways = count , nil }
			if count == best { ways = append( ways , order ) }
		}
	}
	for i , hex := range ways[ rng.IntN( len( ways ) ) ] { board.Hexes[ hex ].Number = numbers[ i ] }
}

// rings is how far in from the coast each hex lies, 0 on it.
func ( board *Board ) rings( near [][]int ) ( ring []int ) {
	ring = make( []int , len( board.Hexes ) )
	for i := range ring { ring[ i ] = -1 }
	for depth , left := 0 , len( ring ); left > 0; depth++ {
		outer := []int{}
		for i := range ring {
			if ring[ i ] >= 0 { continue }
			inside := 0
			for _ , other := range near[ i ] {
				if ring[ other ] < 0 { inside++ }
			}
			if inside < 6 { outer = append( outer , i ) }
		}
		for _ , i := range outer { ring[ i ] = depth }
		left -= len( outer )
	}
	return
}

// bearing is the angle hex lies at from the middle of the island, growing
// clockwise.
func ( board *Board ) bearing( hex int ) ( angle float64 ) {
	x , y := 0.0 , 0.0
	for _ , other := range board.Hexes { x , y = x + float64( other.X ) , y + float64( other.Y ) }
	count := float64( len( board.Hexes ) )
	angle = math.Atan2( ( float64( board.Hexes[ hex ].Y ) - y / count ) / 2 , ( float64( board.Hexes[ hex ].X ) - x / count ) * math.Sqrt( 3 ) / 2 )
	return
}

// scatterHarbors puts the harbors at random on the coast but for the skip
// edges, no two on a corner.
func ( board *Board ) scatterHarbors( rng *rand.Rand , kinds []int , skip map[ int ]bool ) {
	coast := []int{}
	for i , edge := range board.Edges {
		if len( edge.Hexes ) == 1 && !skip[ i ] { coast = append( coast , i ) }
	}
	for {
		rng.Shuffle( len( coast ) , func( i int , j int ) { coast[ i ] , coast[ j ] = coast[ j ] , coast[ i ] } )
		taken , sites := map[ int ]bool{} , []int{}
		for _ , side := range coast {
			edge := board.Edges[ side ]
			if len( sites ) == len( kinds ) || taken[ edge.A ] || taken[ edge.B ] { continue }
			taken[ edge.A ] , taken[ edge.B ] = true , true
			sites = append( sites , side )
		}
		if len( sites ) < len( kinds ) { continue }
		for i , side := range sites { board.addCoastHarbor( side , kinds[ i ] ) }
		return
	}
}

// siegeCoast is the coastal hexes with a number, clockwise from the castle, in
// the order they are checked at the end of a turn.
func ( board *Board ) siegeCoast() ( coast []int ) {
	coast = []int{}
	from := 0.0
	for i , hex := range board.Hexes {
		if hex.Terrain == CastleHex { from = board.bearing( i ) }
	}
	for i , near := range board.neighbors() {
		if len( near ) < 6 && board.Hexes[ i ].Number > 0 { coast = append( coast , i ) }
	}
	along := func( hex int ) float64 { return math.Mod( board.bearing( hex ) - from + 2 * math.Pi , 2 * math.Pi ) }
	sort.SliceStable( coast , func( i int , j int ) bool { return along( coast[ i ] ) < along( coast[ j ] ) } )
	return
}

// ---- the bandit ----------------------------------------------------------------

// bandit is whether the game has one to move: the scenarios with barbarians of
// their own have none, but the five together do.
func ( state *State ) bandit() ( result bool ) {
	result = state.ultimate() || ( !state.siege() && !state.commerce() && !state.explorers() )
	return
}

// standBandit puts the bandit on hex, or off the island with -1.
func ( state *State ) standBandit( hex int ) {
	state.Board.Robber , state.Board.Berth = hex , 0
}

// onBoard is whether the bandit stands on a hex or on a fishing ground.
func ( state *State ) onBoard() ( result bool ) {
	result = state.Board.Robber >= 0 || state.Board.Berth > 0
	return
}

// berths is the fishing grounds the actor may move the bandit to, counted from
// 1: any but its own, and with a friendly bandit none beside a spared player.
func ( state *State ) berths() ( grounds []int ) {
	grounds = []int{}
	if !state.ultimate() { return }
	for i , ground := range state.Board.Grounds {
		spared := false
		for _ , vertex := range ground.Vertices {
			if owner := state.Board.Vertices[ vertex ].Owner; owner >= 0 && state.Spared( owner ) { spared = true }
		}
		if !spared && state.Board.Berth != i + 1 { grounds = append( grounds , i + 1 ) }
	}
	return
}

// berthBandit moves the bandit to a fishing ground, after a 7.
func ( state *State ) berthBandit( rng *rand.Rand , seat int , ground int ) ( err error ) {
	if state.Phase != PhaseRobber {
		err = refuse( "you cannot move the robber now" )
		return
	}
	if !has( state.berths() , ground ) {
		err = refuse( "the robber cannot go to that fishing ground" )
		return
	}
	state.Board.Robber , state.Board.Berth = -1 , ground
	state.log( seat , "berth_robber" , map[ string ]any{ "ground": ground } )
	state.startSteal( rng , seat , StealBandit )
	return
}

// banditCorners is the corners round the bandit.
func ( state *State ) banditCorners() ( corners []int ) {
	if state.Board.Berth > 0 {
		corners = state.Board.Grounds[ state.Board.Berth - 1 ].Vertices
	} else if state.Board.Robber >= 0 {
		corners = state.Board.Hexes[ state.Board.Robber ].Vertices[ : ]
	}
	return
}

// banditBeside is whether seat's wagon may try to drive the bandit off: it
// stands at the bandit's hex, past level 1, and has not tried this turn.
func ( state *State ) banditBeside( seat int ) ( result bool ) {
	if !state.ultimate() || state.Board.Robber < 0 || !state.cartTime( seat ) || state.wagonDone() || state.wagonHeld( seat ) != nil { return }
	cart := state.Commerce.Carts[ seat ]
	if cart.Vertex < 0 || cartDrive[ cart.Level - 1 ] == 0 || has( state.Commerce.Tried , BanditEdge ) { return }
	result = has( state.Board.Vertices[ cart.Vertex ].Hexes , state.Board.Robber ) && len( state.exileSpots() ) > 0
	return
}

// exileSpots is the hexes a wagon may drive the bandit to: those that make
// nothing, neither cards nor fish.
func ( state *State ) exileSpots() ( hexes []int ) {
	hexes = []int{}
	for i , hex := range state.Board.Hexes {
		if i != state.Board.Robber && hex.pips() == 0 && state.banditHex( i ) { hexes = append( hexes , i ) }
	}
	return
}

// driveBandit is driveOff against the bandit.
func ( state *State ) driveBandit( rng *rand.Rand , seat int ) ( err error ) {
	if err = state.wagonHeld( seat ); err != nil { return }
	if !state.banditBeside( seat ) {
		err = refuse( "your wagon cannot drive the robber off now" )
		return
	}
	commerce := state.Commerce
	if !commerce.Moving { state.startCart() }
	commerce.Tried = append( commerce.Tried , BanditEdge )
	face := rng.IntN( 6 ) + 1
	won := face >= cartDrive[ commerce.Carts[ seat ].Level - 1 ]
	state.log( seat , "drive_bandit" , map[ string ]any{ "hex": state.Board.Robber , "face": face , "driven": won } )
	if won { state.ask( Choice{ Kind: ChoiceDriveBandit , Seat: seat , Spots: state.exileSpots() } ) }
	return
}

// chooseUltimate answers ChoiceDriveBandit; handled is false for other kinds.
func ( state *State ) chooseUltimate( choice Choice , action Action ) ( handled bool , err error ) {
	if choice.Kind != ChoiceDriveBandit { return }
	handled = true
	if !has( choice.Spots , action.Hex ) {
		err = refuse( "choose one of the hexes shown" )
		return
	}
	state.standBandit( action.Hex )
	state.log( choice.Seat , "move_robber" , map[ string ]any{ "hex": action.Hex } )
	return
}

// anyUltimate is an answer always allowed: the first spot.
func ( state *State ) anyUltimate( choice Choice , action *Action ) ( handled bool ) {
	if handled = choice.Kind == ChoiceDriveBandit; handled { action.Hex = first( choice.Spots ) }
	return
}

// botUltimateChoice sends the bandit clear of the bot's own wagon.
func ( state *State ) botUltimateChoice( choice Choice , action *Action ) ( handled bool ) {
	if handled = state.anyUltimate( choice , action ); !handled { return }
	beside := state.Board.Vertices[ state.Commerce.Carts[ choice.Seat ].Vertex ].Hexes
	for _ , hex := range choice.Spots {
		if !has( beside , hex ) { action.Hex = hex }
	}
	return
}

// botDrivesBandit is whether seat wants the bandit gone: it stands on one of
// seat's own hexes.
func ( state *State ) botDrivesBandit( seat int ) ( result bool ) {
	result = state.banditBeside( seat ) && state.Board.Hexes[ state.Board.Robber ].pips() > 0 && state.siegeStake( seat , state.Board.Robber ) > 0
	return
}

// ---- barbarians ----------------------------------------------------------------

// shoveRaider moves the barbarian seat's wagon drove off to another side of
// its hex, or to the middle when none is free.
func ( state *State ) shoveRaider( seat int , edge int ) {
	commerce := state.Commerce
	index := state.raiderAt( edge )
	hex := commerce.Homes[ index ]
	spots := state.postSpots( hex )
	if len( spots ) == 0 {
		commerce.Raiders[ index ] = -1
		state.log( seat , "raider_inland" , map[ string ]any{ "hex": hex } )
		return
	}
	commerce.Raid = &Raid{ Seat: seat , From: index }
	state.ask( Choice{ Kind: ChoiceDrive , Seat: seat , Other: edge , Spots: spots } )
}

// ---- the end of a turn ---------------------------------------------------------

// voteDue is whether the caravan vote has to come before the knights and the
// wagon: one was earned this turn and has somewhere to go.
func ( state *State ) voteDue() ( result bool ) {
	result = state.ultimate() && state.Trains.Earned && len( state.wagonSpots() ) > 0
	return
}

// knightsHeld refuses a march out of turn: before the caravan vote, or once the
// wagon has set out.
func ( state *State ) knightsHeld() ( err error ) {
	if !state.ultimate() { return }
	if state.voteDue() { err = refuse( "the caravan vote comes first: end your action phase" ) }
	if state.Commerce.Moving { err = refuse( "your knights move before your wagon, which is on its way" ) }
	return
}

// wagonHeld refuses a wagon move out of turn: before the caravan vote, or while
// a knight waits on the castle.
func ( state *State ) wagonHeld( seat int ) ( err error ) {
	if !state.ultimate() { return }
	if len( state.bound( seat ) ) > 0 { err = refuse( "a knight on the castle must ride out before your wagon moves" ) }
	if state.voteDue() { err = refuse( "the caravan vote comes first: end your action phase" ) }
	return
}

// closeActions is the first end_turn of a turn with a caravan vote to hold: the
// action phase is over, and after the vote the knights and the wagon move.
func ( state *State ) closeActions() {
	state.Trade = nil
	state.Siege.Marching = true
	state.startVote()
}
