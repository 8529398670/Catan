package engine

import (
	bytes "bytes"
	json "encoding/json"
	fmt "fmt"
	sync "sync"
	testing "testing"
	rand "math/rand/v2"
)

// Tests of the Seafarers rules (docs/spec/02-seafarers.md, S-3 to S-10). Each test
// names the rule it checks. Boards come from seaGame and are then set up by
// hand: owners, hands and terrains are written straight onto the state, and
// spots are found by what they are, never by index.

// ---------------------------------------------------------------- helpers

// seaMain is a sea game already past setup: seat 0 to act in the main phase on
// turn 3, with whatever the map puts on the board and nothing more.
func seaMain( sea string , seats int , seed uint64 ) ( state *State , rng *rand.Rand ) {
	state = seaGame( sea , seats , seed )
	rng = rand.New( rand.NewPCG( seed , 5 ) )
	state.First , state.Turn , state.Actor = 0 , 0 , 0
	state.TurnNo = 3
	state.Phase = PhaseMain
	state.Rolled = true
	state.SetupIndex = len( state.SetupOrder )
	state.SetupVertex = -1
	return
}

// give puts cards in a hand, taking them from the bank.
func give( state *State , seat int , cards Res ) {
	state.Players[ seat ].Hand = state.Players[ seat ].Hand.Plus( cards )
	state.Bank = state.Bank.Minus( cards )
}

// ship puts a ship straight on the board.
func ship( state *State , seat int , edge int ) {
	state.Board.Edges[ edge ].Owner = seat
	state.Board.Edges[ edge ].Kind = KindShip
	state.Players[ seat ].Ships--
}

// edgeAt is the first edge at vertex that ok accepts, or -1.
func edgeAt( state *State , vertex int , ok func( edge int ) bool ) ( found int ) {
	found = -1
	for _ , edge := range state.Board.Vertices[ vertex ].Edges {
		if ok( edge ) { return edge }
	}
	return
}

func pickVertex( t *testing.T , state *State , what string , ok func( vertex int ) bool ) ( found int ) {
	t.Helper()
	for i := range state.Board.Vertices {
		if ok( i ) { return i }
	}
	t.Fatalf( "no corner %s" , what )
	return -1
}

func pickEdge( t *testing.T , state *State , what string , ok func( edge int ) bool ) ( found int ) {
	t.Helper()
	for i := range state.Board.Edges {
		if ok( i ) { return i }
	}
	t.Fatalf( "no edge %s" , what )
	return -1
}

func pickHex( t *testing.T , state *State , what string , ok func( hex int ) bool ) ( found int ) {
	t.Helper()
	for i := range state.Board.Hexes {
		if ok( i ) { return i }
	}
	t.Fatalf( "no hex %s" , what )
	return -1
}

// seaWalk is a path of length edges on from the corners of trail, over empty
// sea edges to corners with no building, or nil.
func seaWalk( state *State , trail []int , length int ) ( path []int ) {
	board := &state.Board
	if len( trail ) == length + 1 { return trail }
	last := trail[ len( trail ) - 1 ]
	for _ , index := range board.Vertices[ last ].Edges {
		next := board.Edges[ index ].other( last )
		if board.Edges[ index ].Owner >= 0 || !board.seaSide( index ) || board.Vertices[ next ].Owner >= 0 || has( trail , next ) { continue }
		if path = seaWalk( state , append( append( []int{} , trail... ) , next ) , length ); path != nil { return }
	}
	return
}

// seaPath is corners, length edges long, joined by empty sea edges, from a
// corner on land and with no building on any of them.
func seaPath( t *testing.T , state *State , length int ) ( path []int ) {
	t.Helper()
	for v := range state.Board.Vertices {
		if !state.Board.dry( v ) || state.Board.Vertices[ v ].Owner >= 0 { continue }
		if path = seaWalk( state , []int{ v } , length ); path != nil { return }
	}
	t.Fatalf( "no sea path of %d edges" , length )
	return
}

// rngDice is a fresh rng whose next two dice satisfy ok.
func rngDice( t *testing.T , ok func( a int , b int ) bool ) ( rng *rand.Rand ) {
	t.Helper()
	for seed := uint64( 0 ); seed < 1000000; seed++ {
		probe := rand.New( rand.NewPCG( seed , 2 ) )
		if ok( probe.IntN( 6 ) + 1 , probe.IntN( 6 ) + 1 ) {
			rng = rand.New( rand.NewPCG( seed , 2 ) )
			return
		}
	}
	t.Fatal( "no seed gives those dice" )
	return
}

// rngDie is a fresh rng whose next die is value.
func rngDie( t *testing.T , value int ) ( rng *rand.Rand ) {
	t.Helper()
	for seed := uint64( 0 ); seed < 1000; seed++ {
		if rand.New( rand.NewPCG( seed , 2 ) ).IntN( 6 ) + 1 == value {
			rng = rand.New( rand.NewPCG( seed , 2 ) )
			return
		}
	}
	t.Fatalf( "no seed gives a %d" , value )
	return
}

// copyState is a deep copy, made through JSON as a saved game is.
func copyState( t *testing.T , state *State ) ( copied *State ) {
	t.Helper()
	body , err := json.Marshal( state )
	if err != nil { t.Fatal( err ) }
	copied = &State{}
	if err = json.Unmarshal( body , copied ); err != nil { t.Fatal( err ) }
	return
}

func logKinds( state *State ) ( kinds []string ) {
	for _ , entry := range state.Log { kinds = append( kinds , entry.Kind ) }
	return
}

func lastLog( state *State , kind string ) ( entry *LogEntry ) {
	for i := len( state.Log ) - 1; i >= 0; i-- {
		if state.Log[ i ].Kind == kind { return &state.Log[ i ] }
	}
	return
}

// seaHexes is the sea hexes of an edge.
func seaHexes( state *State , edge int ) ( list []int ) {
	for _ , hex := range state.Board.Edges[ edge ].Hexes {
		if state.Board.Hexes[ hex ].Terrain == Sea { list = append( list , hex ) }
	}
	return
}

// anotherSea is a sea hex other than skip, on no edge in avoid.
func anotherSea( t *testing.T , state *State , avoid ...int ) ( hex int ) {
	t.Helper()
	return pickHex( t , state , "of open sea" , func( i int ) bool {
		if state.Board.Hexes[ i ].Terrain != Sea { return false }
		for _ , edge := range avoid {
			if has( state.Board.Edges[ edge ].Hexes , i ) { return false }
		}
		return true
	} )
}

// ---------------------------------------------------------------- ships

// A ship needs a sea side and one wood and one wool (S-6.1, S-2.3), and never
// shares an edge with a road.
func TestShipNeedsSeaSideAndCost( t *testing.T ) {
	state , rng := seaMain( "archipelago" , 3 , 1 )
	board := &state.Board
	board.Pirate = -1
	vertex := pickVertex( t , state , "on land with an inland edge and a sea edge" , func( v int ) bool {
		return board.dry( v ) && edgeAt( state , v , func( e int ) bool { return !board.seaSide( e ) && board.roadSide( e ) } ) >= 0 && edgeAt( state , v , board.seaSide ) >= 0
	} )
	settle( state , 0 , vertex , false )
	inland := edgeAt( state , vertex , func( e int ) bool { return !board.seaSide( e ) && board.roadSide( e ) } )
	coast := edgeAt( state , vertex , board.seaSide )
	refused( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: coast } )
	give( state , 0 , one( Wood , 1 ) )
	refused( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: coast } )
	give( state , 0 , one( Wool , 1 ) )
	refused( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: inland } )
	apply( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: coast } )
	if !board.Edges[ coast ].ship() || board.Edges[ coast ].Owner != 0 { t.Errorf( "edge %d is %+v" , coast , board.Edges[ coast ] ) }
	if state.Players[ 0 ].Hand.Total() != 0 || state.Bank != ( Res{ 19 , 19 , 19 , 19 , 19 } ) { t.Errorf( "paid %v, bank %v" , state.Players[ 0 ].Hand , state.Bank ) }
	if state.Players[ 0 ].Ships != PiecesShips - 1 || !has( state.ShipsBuilt , coast ) { t.Errorf( "ships left %d, built %v" , state.Players[ 0 ].Ships , state.ShipsBuilt ) }
	// A ship and a road never share an edge, whichever came first.
	other := pickEdge( t , state , "on the coast beside nothing of ours" , func( e int ) bool {
		return board.Edges[ e ].Owner < 0 && board.seaSide( e ) && board.roadSide( e ) && e != coast
	} )
	give( state , 0 , Res{ 2 , 2 , 1 , 0 , 0 } )
	for _ , vertex := range []int{ board.Edges[ other ].A , board.Edges[ other ].B } { settle( state , 0 , vertex , false ) }
	road( state , 0 , other )
	refused( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: other } )
	board.Edges[ other ].Owner = -1
	ship( state , 0 , other )
	refused( t , state , rng , 0 , Action{ Type: ActBuildRoad , Edge: other } )
}

// A ship joins only the player's own buildings or ships, not a road with no
// building between, and not through a rival's building (S-6.1, S-6.2).
func TestShipJoinsOnlyOwnBuildingsAndShips( t *testing.T ) {
	state , rng := seaMain( "archipelago" , 3 , 1 )
	board := &state.Board
	board.Pirate = -1
	var v , r , w , e2 , x , e3 int
	found := false
	for v = range board.Vertices {
		if found || !board.dry( v ) { continue }
		for _ , r = range board.Vertices[ v ].Edges {
			if !board.roadSide( r ) { continue }
			w = board.Edges[ r ].other( v )
			for _ , e2 = range board.Vertices[ w ].Edges {
				x = board.Edges[ e2 ].other( w )
				if e2 == r || !board.seaSide( e2 ) || x == v { continue }
				for _ , e3 = range board.Vertices[ x ].Edges {
					if e3 != e2 && board.seaSide( e3 ) && board.Edges[ e3 ].other( x ) != w { found = true }
					if found { break }
				}
				if found { break }
			}
			if found { break }
		}
		if found { break }
	}
	if !found { t.Fatal( "no corner to build the fixture from" ) }
	give( state , 0 , Res{ 4 , 0 , 4 , 0 , 0 } )
	settle( state , 0 , v , false )
	road( state , 0 , r )
	// The road reaches w, but nothing of ours stands there.
	refused( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: e2 } )
	settle( state , 0 , w , false )
	apply( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: e2 } )
	// A rival's building at the far end cuts the way on.
	board.Vertices[ x ].Owner = 1
	refused( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: e3 } )
	board.Vertices[ x ].Owner = -1
	apply( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: e3 } )
	// A building of a rival alone is nothing to join.
	far := pickEdge( t , state , "away from all our pieces" , func( e int ) bool {
		edge := board.Edges[ e ]
		return edge.Owner < 0 && board.seaSide( e ) && board.Vertices[ edge.A ].Owner < 0 && board.Vertices[ edge.B ].Owner < 0 &&
			edgeAt( state , edge.A , func( n int ) bool { return board.Edges[ n ].Owner == 0 } ) < 0 && edgeAt( state , edge.B , func( n int ) bool { return board.Edges[ n ].Owner == 0 } ) < 0
	} )
	refused( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: far } )
	board.Vertices[ board.Edges[ far ].A ].Owner = 1
	refused( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: far } )
}

// The pirate's hex blocks building a ship on its edges, moving one onto them
// and moving one away from them (S-5.3, S-6.1, S-6.3).
func TestPirateBlocksShips( t *testing.T ) {
	state , rng := seaMain( "archipelago" , 3 , 1 )
	board := &state.Board
	path := seaPath( t , state , 2 )
	settle( state , 0 , path[ 0 ] , false )
	first := edgeBetween( state , path[ 0 ] , path[ 1 ] )
	second := edgeBetween( state , path[ 1 ] , path[ 2 ] )
	give( state , 0 , Res{ 3 , 0 , 3 , 0 , 0 } )
	board.Pirate = seaHexes( state , first )[ 0 ]
	refused( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: first } )
	board.Pirate = anotherSea( t , state , first )
	apply( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: first } )
	// Ships already there stay put and count, but may not move away.
	state.ShipsBuilt = nil
	board.Pirate = seaHexes( state , first )[ 0 ]
	if len( state.shipMoves( 0 ) ) != 0 { t.Errorf( "a ship moves away from the pirate: %v" , state.shipMoves( 0 ) ) }
	refused( t , state , rng , 0 , Action{ Type: ActMoveShip , From: first , Edge: second } )
	// And nothing moves onto the pirate's hex: a second building, away from the
	// ship, gives it somewhere to go.
	board.Pirate = anotherSea( t , state , first )
	far := pickVertex( t , state , "on land, far from the ship" , func( v int ) bool {
		if !board.dry( v ) || !board.clearSpot( v ) { return false }
		spot := edgeAt( state , v , func( e int ) bool { return board.seaSide( e ) && board.Edges[ e ].Owner < 0 } )
		if spot < 0 { return false }
		for _ , hex := range seaHexes( state , spot ) {
			if has( board.Edges[ first ].Hexes , hex ) { return false }
		}
		return v != path[ 1 ] && v != path[ 2 ] && edgeAt( state , v , func( e int ) bool { return board.Edges[ e ].Owner >= 0 } ) < 0
	} )
	settle( state , 0 , far , false )
	target := edgeAt( state , far , func( e int ) bool { return board.seaSide( e ) && board.Edges[ e ].Owner < 0 } )
	board.Pirate = seaHexes( state , target )[ 0 ]
	refused( t , state , rng , 0 , Action{ Type: ActMoveShip , From: first , Edge: target } )
	board.Pirate = anotherSea( t , state , first , target )
	apply( t , state , rng , 0 , Action{ Type: ActMoveShip , From: first , Edge: target } )
}

// One ship moves a turn, and it need not be the one just built, but not a
// ship built this turn (S-6.3).
func TestShipMovesOnceAndNotWhenNew( t *testing.T ) {
	state , rng := seaMain( "archipelago" , 3 , 1 )
	board := &state.Board
	board.Pirate = -1
	path := seaPath( t , state , 1 )
	settle( state , 0 , path[ 0 ] , false )
	a := edgeBetween( state , path[ 0 ] , path[ 1 ] )
	c := edgeAt( state , path[ 0 ] , func( e int ) bool { return e != a && board.Edges[ e ].Owner < 0 && board.seaSide( e ) } )
	if c < 0 { t.Fatal( "no second sea edge at the building" ) }
	ship( state , 0 , a )
	ship( state , 0 , c )
	var moveA , moveC ShipMove
	for _ , move := range state.shipMoves( 0 ) {
		if move.From == a { moveA = move }
		if move.From == c { moveC = move }
	}
	if len( moveA.To ) == 0 || len( moveC.To ) == 0 { t.Fatalf( "moves %v" , state.shipMoves( 0 ) ) }
	apply( t , state , rng , 0 , Action{ Type: ActMoveShip , From: a , Edge: moveA.To[ 0 ] } )
	if !state.ShipMoved || len( state.shipMoves( 0 ) ) != 0 || len( state.ViewFor( 0 ).Legal.ShipMoves ) != 0 { t.Error( "a second move is on offer" ) }
	refused( t , state , rng , 0 , Action{ Type: ActMoveShip , From: c , Edge: moveC.To[ 0 ] } )
	// A moved ship was not built, so it is free next turn, as is the other.
	state.ShipMoved = false
	if moves := state.shipMoves( 0 ); len( moves ) == 0 { t.Fatal( "no ship can move on the next turn" ) } else { apply( t , state , rng , 0 , Action{ Type: ActMoveShip , From: moves[ 0 ].From , Edge: moves[ 0 ].To[ 0 ] } ) }

	// A ship built this turn stays where it is.
	state.ShipMoved = false
	give( state , 0 , CostShip )
	fresh := pickEdge( t , state , "to sail on" , func( e int ) bool { return state.shipSpot( 0 , e , -1 ) } )
	apply( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: fresh } )
	if state.movable( 0 , fresh ) { t.Error( "a new ship can move" ) }
	for _ , to := range []int{ 0 , 1 , 2 } { refused( t , state , rng , 0 , Action{ Type: ActMoveShip , From: fresh , Edge: to } ) }
	state.ShipsBuilt = nil
	if !state.movable( 0 , fresh ) { t.Error( "an older ship cannot move" ) }
}

// A move needs an open end: a corner holding none of the player's other ships
// or buildings, and a ship inside a chain has none (S-6.3).
func TestShipNeedsOpenEnd( t *testing.T ) {
	state , rng := seaMain( "archipelago" , 3 , 1 )
	state.Board.Pirate = -1
	path := seaPath( t , state , 3 )
	settle( state , 0 , path[ 0 ] , false )
	edges := []int{ edgeBetween( state , path[ 0 ] , path[ 1 ] ) , edgeBetween( state , path[ 1 ] , path[ 2 ] ) , edgeBetween( state , path[ 2 ] , path[ 3 ] ) }
	for _ , edge := range edges { ship( state , 0 , edge ) }
	want := []bool{ false , false , true }
	for i , edge := range edges {
		if state.movable( 0 , edge ) != want[ i ] { t.Errorf( "ship %d of the chain: movable %v" , i , !want[ i ] ) }
	}
	for _ , move := range state.shipMoves( 0 ) {
		if move.From != edges[ 2 ] { t.Errorf( "the ship on edge %d may move" , move.From ) }
	}
	refused( t , state , rng , 0 , Action{ Type: ActMoveShip , From: edges[ 1 ] , Edge: edges[ 0 ] } )
}

// A chain of ships joining two of the player's buildings has no ship that can
// move, even with a rival building cutting it (S-6.3).
func TestShipChainBetweenBuildingsStays( t *testing.T ) {
	state , _ := seaMain( "archipelago" , 3 , 1 )
	state.Board.Pirate = -1
	path := seaPath( t , state , 2 )
	settle( state , 0 , path[ 0 ] , false )
	settle( state , 0 , path[ 2 ] , false )
	edges := []int{ edgeBetween( state , path[ 0 ] , path[ 1 ] ) , edgeBetween( state , path[ 1 ] , path[ 2 ] ) }
	for _ , edge := range edges { ship( state , 0 , edge ) }
	if moves := state.shipMoves( 0 ); len( moves ) != 0 { t.Errorf( "a ship of the chain moves: %v" , moves ) }
	// A rival's building on the chain does not free its ships.
	state.Board.Vertices[ path[ 1 ] ].Owner = 1
	for _ , edge := range edges {
		if state.movable( 0 , edge ) { t.Errorf( "the ship on edge %d moves with a rival on the chain" , edge ) }
	}
}

// A road needs a side on land, where a ship does not (S-6.1).
func TestRoadNeedsLandSide( t *testing.T ) {
	state , rng := seaMain( "archipelago" , 3 , 1 )
	board := &state.Board
	board.Pirate = -1
	vertex := pickVertex( t , state , "on land with an edge of open sea" , func( v int ) bool {
		return board.dry( v ) && edgeAt( state , v , func( e int ) bool { return !board.roadSide( e ) && board.seaSide( e ) } ) >= 0
	} )
	water := edgeAt( state , vertex , func( e int ) bool { return !board.roadSide( e ) && board.seaSide( e ) } )
	settle( state , 0 , vertex , false )
	give( state , 0 , Res{ 2 , 1 , 1 , 0 , 0 } )
	refused( t , state , rng , 0 , Action{ Type: ActBuildRoad , Edge: water } )
	apply( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: water } )
}

// A road or a ship that reaches a corner lets you settle there (B-5.1, S-6.1).
func TestRoadOrShipReachingCoastLetsYouSettle( t *testing.T ) {
	for _ , byShip := range []bool{ false , true } {
		state , rng := seaMain( "archipelago" , 3 , 1 )
		board := &state.Board
		board.Pirate = -1
		// A path along the land for roads, along the sea for ships, from a
		// corner on land to another.
		path := findPath( state , 2 , nil , func( p []int ) bool {
			a , b := edgeBetween( state , p[ 0 ] , p[ 1 ] ) , edgeBetween( state , p[ 1 ] , p[ 2 ] )
			if !board.dry( p[ 0 ] ) || !board.dry( p[ 2 ] ) { return false }
			if byShip { return board.seaSide( a ) && board.seaSide( b ) }
			return board.roadSide( a ) && board.roadSide( b )
		} )
		if path == nil { t.Fatalf( "by ship %v: no path" , byShip ) }
		settle( state , 0 , path[ 0 ] , false )
		give( state , 0 , Res{ 4 , 4 , 4 , 4 , 0 } )
		refused( t , state , rng , 0 , Action{ Type: ActBuildSettlement , Vertex: path[ 2 ] } )
		for i := 0; i < 2; i++ {
			edge := edgeBetween( state , path[ i ] , path[ i + 1 ] )
			if byShip { apply( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: edge } ) } else { apply( t , state , rng , 0 , Action{ Type: ActBuildRoad , Edge: edge } ) }
		}
		apply( t , state , rng , 0 , Action{ Type: ActBuildSettlement , Vertex: path[ 2 ] } )
		if board.Vertices[ path[ 2 ] ].Owner != 0 { t.Errorf( "by ship %v: the settlement is not there" , byShip ) }
	}
}

// ---------------------------------------------------------------- setup and the road building card

// Setup takes a ship in place of the road (S-3.2).
func TestSetupTakesShips( t *testing.T ) {
	state := seaGame( "archipelago" , 3 , 1 )
	rng := rand.New( rand.NewPCG( 1 , 5 ) )
	seat := state.Actor
	vertex := pickVertex( t , state , "on the coast to start on" , func( v int ) bool {
		return state.settlementSpot( seat , v , true ) && len( state.shipSpots( seat , v ) ) > 0
	} )
	apply( t , state , rng , seat , Action{ Type: ActBuildSettlement , Vertex: vertex } )
	legal := state.ViewFor( seat ).Legal
	if len( legal.Ships ) == 0 { t.Fatal( "no ship on offer in the setup road phase" ) }
	elsewhere := pickEdge( t , state , "off the new settlement" , func( e int ) bool {
		return state.Board.seaSide( e ) && state.Board.Edges[ e ].A != vertex && state.Board.Edges[ e ].B != vertex
	} )
	refused( t , state , rng , seat , Action{ Type: ActBuildShip , Edge: elsewhere } )
	apply( t , state , rng , seat , Action{ Type: ActBuildShip , Edge: legal.Ships[ 0 ] } )
	if !state.Board.Edges[ legal.Ships[ 0 ] ].ship() || state.Phase != PhaseSetupSettlement || state.SetupIndex != 1 { t.Errorf( "phase %s index %d" , state.Phase , state.SetupIndex ) }
	if state.Players[ seat ].Hand.Total() != 0 || state.Players[ seat ].Ships != PiecesShips - 1 { t.Errorf( "the setup ship cost %v" , state.Players[ seat ].Hand ) }
}

// The Road Building card places two free pieces, each a road or a ship, and
// still works when only ships are left to place (S-6.4).
func TestRoadBuildingCardTakesShips( t *testing.T ) {
	state , rng := seaMain( "archipelago" , 3 , 1 )
	board := &state.Board
	board.Pirate = -1
	vertex := pickVertex( t , state , "with a road edge and another edge on the sea" , func( v int ) bool {
		if !board.dry( v ) { return false }
		road := edgeAt( state , v , board.roadSide )
		return road >= 0 && edgeAt( state , v , func( e int ) bool { return e != road && board.seaSide( e ) } ) >= 0
	} )
	settle( state , 0 , vertex , false )
	land := edgeAt( state , vertex , board.roadSide )
	water := edgeAt( state , vertex , func( e int ) bool { return e != land && board.seaSide( e ) } )
	addDev( state , 0 , 1 , RoadBuilding , RoadBuilding )
	apply( t , state , rng , 0 , Action{ Type: ActPlayCard , Card: RoadBuilding } )
	if state.Phase != PhaseRoadBuilding || state.FreeRoads != 2 { t.Fatalf( "phase %s, %d free" , state.Phase , state.FreeRoads ) }
	legal := state.ViewFor( 0 ).Legal
	if !has( legal.Roads , land ) || !has( legal.Ships , water ) { t.Errorf( "legal roads %v ships %v" , legal.Roads , legal.Ships )}
	apply( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: water } )
	apply( t , state , rng , 0 , Action{ Type: ActBuildRoad , Edge: land } )
	if state.Phase != PhaseMain || state.FreeRoads != 0 || state.Players[ 0 ].Hand.Total() != 0 { t.Errorf( "phase %s, %d free, hand %v" , state.Phase , state.FreeRoads , state.Players[ 0 ].Hand ) }
	if !board.Edges[ water ].ship() || board.Edges[ land ].ship() || board.Edges[ land ].Owner != 0 { t.Error( "one ship and one road were not placed" ) }

	// With no roads left the card still gives two ships.
	state.DevPlayed = false
	state.Players[ 0 ].Roads = 0
	apply( t , state , rng , 0 , Action{ Type: ActPlayCard , Card: RoadBuilding } )
	if state.FreeRoads != 2 { t.Fatalf( "%d free pieces with ships only" , state.FreeRoads ) }
	if legal = state.ViewFor( 0 ).Legal; len( legal.Roads ) != 0 || len( legal.Ships ) == 0 { t.Fatalf( "legal roads %v ships %v" , legal.Roads , legal.Ships ) }
	apply( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: legal.Ships[ 0 ] } )
	refused( t , state , rng , 0 , Action{ Type: ActBuildRoad , Edge: land } )
	apply( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: state.ViewFor( 0 ).Legal.Ships[ 0 ] } )
	if state.Phase != PhaseMain { t.Errorf( "phase %s after two ships" , state.Phase ) }
}

// The last settlement of setup pays one card for each land hex around it, and
// a gold hex pays a pick that is made before the setup goes on (S-3.2, S-4.1).
func TestSecondSettlementPaysResourcesAndGold( t *testing.T ) {
	state := seaGame( "archipelago" , 3 , 1 )
	rng := rand.New( rand.NewPCG( 1 , 5 ) )
	vertex := pickVertex( t , state , "with three hexes" , func( v int ) bool { return len( state.Board.Vertices[ v ].Hexes ) == 3 } )
	for i , terrain := range []string{ GoldField , Forest , Hills } {
		state.Board.Hexes[ state.Board.Vertices[ vertex ].Hexes[ i ] ].Terrain = terrain
	}
	// The first round pays nothing.
	early := copyState( t , state )
	apply( t , early , rng , early.Actor , Action{ Type: ActBuildSettlement , Vertex: vertex } )
	if early.Players[ early.SetupOrder[ 0 ] ].Hand.Total() != 0 || early.Phase != PhaseSetupRoad { t.Errorf( "the first round paid: phase %s" , early.Phase ) }
	// The last round pays.
	state.SetupIndex = len( state.SetupOrder ) - len( state.Players )
	state.Actor = state.SetupOrder[ state.SetupIndex ]
	seat := state.Actor
	apply( t , state , rng , seat , Action{ Type: ActBuildSettlement , Vertex: vertex } )
	player := state.Players[ seat ]
	if player.Hand != ( Res{ 1 , 1 , 0 , 0 , 0 } ) || owedGold( state , seat ) != 1 { t.Errorf( "hand %v, gold %d" , player.Hand , owedGold( state , seat ) ) }
	if state.Bank != ( Res{ 18 , 18 , 19 , 19 , 19 } ) { t.Errorf( "bank %v" , state.Bank ) }
	if state.Phase != PhaseChoice || next( state ) != PhaseSetupRoad { t.Fatalf( "phase %s, back to %q" , state.Phase , next( state ) ) }
	apply( t , state , rng , seat , Action{ Type: ActChoose , Want: one( Ore , 1 ) } )
	if state.Phase != PhaseSetupRoad || state.SetupVertex != vertex || state.Players[ seat ].Hand[ Ore ] != 1 { t.Errorf( "phase %s, vertex %d" , state.Phase , state.SetupVertex ) }
}

// ---------------------------------------------------------------- the pirate

// A seven or a knight lets the player move the bandit or the pirate (S-5.1).
func TestSevenOrKnightMovesEither( t *testing.T ) {
	state , _ := seaMain( "archipelago" , 3 , 1 )
	state.Phase , state.Rolled = PhaseRoll , false
	rng := rngRolling( t , 7 )
	apply( t , state , rng , 0 , Action{ Type: ActRoll } )
	cases := map[ string ]*State{ "seven": state }
	knight , _ := seaMain( "archipelago" , 3 , 1 )
	addDev( knight , 0 , 1 , Knight )
	apply( t , knight , rng , 0 , Action{ Type: ActPlayCard , Card: Knight } )
	cases[ "knight" ] = knight
	for name , state := range cases {
		if state.Phase != PhaseRobber { t.Fatalf( "%s: phase %s" , name , state.Phase ) }
		legal := state.ViewFor( 0 ).Legal
		if len( legal.Robber ) == 0 || len( legal.Pirate ) == 0 { t.Fatalf( "%s: bandit spots %v, pirate spots %v" , name , legal.Robber , legal.Pirate ) }
		bandit := copyState( t , state )
		apply( t , bandit , rng , 0 , Action{ Type: ActMoveRobber , Hex: legal.Robber[ 0 ] } )
		if bandit.Board.Robber != legal.Robber[ 0 ] || bandit.Board.Pirate != state.Board.Pirate || bandit.Phase != PhaseMain { t.Errorf( "%s: the bandit move changed %d and %d, phase %s" , name , bandit.Board.Robber , bandit.Board.Pirate , bandit.Phase ) }
		pirate := copyState( t , state )
		apply( t , pirate , rng , 0 , Action{ Type: ActMovePirate , Hex: legal.Pirate[ 0 ] } )
		if pirate.Board.Pirate != legal.Pirate[ 0 ] || pirate.Board.Robber != state.Board.Robber || pirate.Phase != PhaseMain { t.Errorf( "%s: the pirate move changed %d and %d, phase %s" , name , pirate.Board.Robber , pirate.Board.Pirate , pirate.Phase ) }
	}
}

// pirateTable is a robber phase with the pirate off on its own and sea hex
// hex touching a corner on land, where seat 2 has a building and seats 1 and
// 3 have a ship each on edges of the hex.
func pirateTable( t *testing.T ) ( state *State , rng *rand.Rand , hex int , ships [ 2 ]int ) {
	t.Helper()
	state , rng = seaMain( "archipelago" , 4 , 1 )
	board := &state.Board
	hex = pickHex( t , state , "of sea beside land and with two sea edges" , func( i int ) bool {
		if board.Hexes[ i ].Terrain != Sea { return false }
		for _ , vertex := range board.Hexes[ i ].Vertices {
			if board.dry( vertex ) && board.Vertices[ vertex ].Owner < 0 { return true }
		}
		return false
	} )
	for _ , vertex := range board.Hexes[ hex ].Vertices {
		if board.dry( vertex ) {
			settle( state , 2 , vertex , false )
			break
		}
	}
	found := 0
	for i , edge := range board.Edges {
		if found < 2 && has( edge.Hexes , hex ) && edge.Owner < 0 {
			ships[ found ] = i
			ship( state , []int{ 1 , 3 }[ found ] , i )
			found++
		}
	}
	for seat := 1; seat <= 3; seat++ { give( state , seat , Res{ 1 , 1 , 1 , 1 , 1 } ) }
	board.Pirate = anotherSea( t , state , ships[ 0 ] , ships[ 1 ] )
	state.Phase , state.Steps = PhaseRobber , []string{ PhaseMain }
	return
}

// The pirate robs only a player with a ship on an edge of its hex, never one
// with just a building there (S-5.2).
func TestPirateStealsOnlyFromShipOwners( t *testing.T ) {
	state , rng , hex , _ := pirateTable( t )
	apply( t , state , rng , 0 , Action{ Type: ActMovePirate , Hex: hex } )
	if state.Phase != PhaseSteal || state.StealBy != StealPirate { t.Fatalf( "phase %s, by %s" , state.Phase , state.StealBy ) }
	if len( state.StealFrom ) != 2 || !has( state.StealFrom , 1 ) || !has( state.StealFrom , 3 ) { t.Fatalf( "may rob %v" , state.StealFrom ) }
	refused( t , state , rng , 0 , Action{ Type: ActSteal , Target: 2 } )
	refused( t , state , rng , 0 , Action{ Type: ActSteal , Target: 0 } )
	apply( t , state , rng , 0 , Action{ Type: ActSteal , Target: 1 } )
	if state.Players[ 0 ].Hand.Total() != 1 || state.Players[ 1 ].Hand.Total() != 4 || state.Players[ 2 ].Hand.Total() != 5 || state.Players[ 3 ].Hand.Total() != 5 { t.Errorf( "hands %v" , state.Players ) }
	if state.Phase != PhaseMain { t.Errorf( "phase %s" , state.Phase ) }

	// One owner is robbed at once, and a hex with no ship robs nobody.
	state , rng , hex , _ = pirateTable( t )
	state.Players[ 3 ].Hand = Res{}
	apply( t , state , rng , 0 , Action{ Type: ActMovePirate , Hex: hex } )
	if state.Phase != PhaseMain || state.Players[ 0 ].Hand.Total() != 1 || state.Players[ 1 ].Hand.Total() != 4 { t.Errorf( "phase %s, hands %v" , state.Phase , state.Players )}
	state , rng , hex , ships := pirateTable( t )
	empty := pickHex( t , state , "of sea with no ship at it" , func( i int ) bool {
		return state.Board.Hexes[ i ].Terrain == Sea && i != state.Board.Pirate && !has( state.Board.Edges[ ships[ 0 ] ].Hexes , i ) && !has( state.Board.Edges[ ships[ 1 ] ].Hexes , i )
	} )
	apply( t , state , rng , 0 , Action{ Type: ActMovePirate , Hex: empty } )
	if state.Phase != PhaseMain || state.Players[ 0 ].Hand.Total() != 0 { t.Errorf( "phase %s, hand %v" , state.Phase , state.Players[ 0 ].Hand ) }
}

// The pirate goes only to a sea hex that is not the one it is on (S-5.2).
func TestPirateOnlyOnSea( t *testing.T ) {
	state , rng , _ , _ := pirateTable( t )
	land := pickHex( t , state , "of land" , func( i int ) bool { return state.Board.Hexes[ i ].land() } )
	refused( t , state , rng , 0 , Action{ Type: ActMovePirate , Hex: land } )
	refused( t , state , rng , 0 , Action{ Type: ActMovePirate , Hex: state.Board.Pirate } )
	refused( t , state , rng , 0 , Action{ Type: ActMovePirate , Hex: -1 } )
	refused( t , state , rng , 0 , Action{ Type: ActMovePirate , Hex: len( state.Board.Hexes ) } )
	for _ , hex := range state.ViewFor( 0 ).Legal.Pirate {
		if state.Board.Hexes[ hex ].Terrain != Sea || hex == state.Board.Pirate { t.Errorf( "the view offers hex %d (%s)" , hex , state.Board.Hexes[ hex ].Terrain ) }
	}
	state.Phase = PhaseMain
	refused( t , state , rng , 0 , Action{ Type: ActMovePirate , Hex: anotherSea( t , state ) } )
}

// With the friendly option the pirate stays off the hexes of ships of players
// with 2 points or fewer (S-5.2 with B-4.2's friendly bandit).
func TestFriendlyBanditSparesShips( t *testing.T ) {
	state , rng , hex , ships := pirateTable( t )
	state.Options.FriendlyRobber = true
	board := &state.Board
	// Seat 1 has one settlement; seat 3 gets enough to be fair game.
	settle( state , 1 , pickVertex( t , state , "for a settlement" , func( v int ) bool { return board.dry( v ) && board.clearSpot( v ) && !has( board.Vertices[ v ].Hexes , hex ) } ) , false )
	if state.Points( 1 , false ) > FriendlyPoints { t.Fatal( "seat 1 has too many points" ) }
	for n := 0; n < 3; n++ {
		settle( state , 3 , pickVertex( t , state , "for a settlement of seat 3" , func( v int ) bool { return board.dry( v ) && board.clearSpot( v ) && !has( board.Vertices[ v ].Hexes , hex ) } ) , n == 0 )
	}
	if state.Points( 3 , false ) <= FriendlyPoints { t.Fatal( "seat 3 has too few points" ) }
	spots := state.pirateSpots()
	for _ , hexOfShip := range seaHexes( state , ships[ 0 ] ) {
		if has( spots , hexOfShip ) { t.Errorf( "the pirate may go to hex %d beside a spared ship" , hexOfShip ) }
		refused( t , state , rng , 0 , Action{ Type: ActMovePirate , Hex: hexOfShip } )
	}
	for _ , hexOfShip := range seaHexes( state , ships[ 1 ] ) {
		if !has( spots , hexOfShip ) && !has( seaHexes( state , ships[ 0 ] ) , hexOfShip ) { t.Errorf( "the pirate may not go to hex %d beside a ship of a player with points" , hexOfShip ) }
	}
	if victims := state.pirateVictims( seaHexes( state , ships[ 0 ] )[ 0 ] ); has( victims , 1 ) { t.Errorf( "a spared player is robbed: %v" , victims ) }
	// The pirate may still go where a ship of a player with points is.
	for _ , hexOfShip := range seaHexes( state , ships[ 1 ] ) {
		if has( seaHexes( state , ships[ 0 ] ) , hexOfShip ) || hexOfShip == board.Pirate { continue }
		apply( t , state , rng , 0 , Action{ Type: ActMovePirate , Hex: hexOfShip } )
		return
	}
	t.Fatal( "no hex beside only the second ship" )
}

// The bandit never goes to sea, on any map; on the base board it goes anywhere
// (S-5.2, S-1).
func TestBanditCannotGoToSea( t *testing.T ) {
	for _ , sea := range SeaMaps {
		state , rng := seaMain( sea , 3 , 1 )
		state.Phase , state.Steps = PhaseRobber , []string{ PhaseMain }
		for _ , hex := range state.robberSpots() {
			if !state.Board.Hexes[ hex ].land() { t.Errorf( "%s: the bandit may go to %s hex %d" , sea , state.Board.Hexes[ hex ].Terrain , hex ) }
		}
		water := pickHex( t , state , "of sea" , func( i int ) bool { return state.Board.Hexes[ i ].Terrain == Sea } )
		refused( t , state , rng , 0 , Action{ Type: ActMoveRobber , Hex: water } )
	}
	state , rng := mainGame( 3 )
	state.Phase , state.Steps = PhaseRobber , []string{ PhaseMain }
	apply( t , state , rng , 0 , Action{ Type: ActMoveRobber , Hex: calmHex( state ) } )
}

// ---------------------------------------------------------------- gold

// goldGame is a roll away from paying: hex gold, the only one with a number
// (5), is gold, with seat 0 on one corner, a city of seat 1 on another and
// seat 2 on a third.
func goldGame( t *testing.T , seats int ) ( state *State , rng *rand.Rand , gold int ) {
	t.Helper()
	state , rng = seaMain( "archipelago" , seats , 2 )
	board := &state.Board
	board.Pirate = -1
	for i := range board.Hexes { board.Hexes[ i ].Number = 0 }
	gold = pickHex( t , state , "of land" , func( i int ) bool { return board.Hexes[ i ].land() } )
	board.Hexes[ gold ].Terrain , board.Hexes[ gold ].Number = GoldField , 5
	board.Robber = pickHex( t , state , "that is not the gold" , func( i int ) bool { return i != gold } )
	vertices := board.Hexes[ gold ].Vertices
	settle( state , 0 , vertices[ 0 ] , false )
	settle( state , 1 , vertices[ 2 ] , true )
	settle( state , 2 , vertices[ 4 ] , false )
	state.Phase , state.Rolled = PhaseRoll , false
	rng = rngDice( t , func( a int , b int ) bool { return a + b == 5 } )
	return
}

// A gold hex owes one pick a settlement and two a city; everybody owed picks at
// once and play goes on where it was (S-4.1).
func TestGoldOwesPicksToEveryone( t *testing.T ) {
	state , rng , _ := goldGame( t , 3 )
	apply( t , state , rng , 0 , Action{ Type: ActRoll } )
	if state.Phase != PhaseChoice || next( state ) != PhaseMain { t.Fatalf( "phase %s, back to %q" , state.Phase , next( state ) ) }
	if owed := []int{ owedGold( state , 0 ) , owedGold( state , 1 ) , owedGold( state , 2 ) }; owed[ 0 ] != 1 || owed[ 1 ] != 2 || owed[ 2 ] != 1 { t.Fatalf( "owed %v" , owed ) }
	for seat := 0; seat < 3; seat++ {
		if legal := state.ViewFor( seat ).Legal; legal.Choice == nil || legal.Choice.Count != owedGold( state , seat ) { t.Errorf( "seat %d is shown %+v owed" , seat , legal.Choice ) }
	}
	// The wrong number of cards, a bad count and a seat owed nothing.
	refused( t , state , rng , 1 , Action{ Type: ActChoose , Want: one( Wood , 1 ) } )
	refused( t , state , rng , 1 , Action{ Type: ActChoose , Want: one( Wood , 3 ) } )
	refused( t , state , rng , 1 , Action{ Type: ActChoose , Want: Res{ -1 , 3 , 0 , 0 , 0 } } )
	refused( t , state , rng , 1 , Action{ Type: ActChoose } )
	refused( t , state , rng , 0 , Action{ Type: ActChoose , Want: Res{ 1 , 1 , 0 , 0 , 0 } } )
	// A seat that is not the one whose turn it is picks first, and a city's two
	// cards may differ.
	apply( t , state , rng , 2 , Action{ Type: ActChoose , Want: one( Ore , 1 ) } )
	refused( t , state , rng , 2 , Action{ Type: ActChoose , Want: one( Ore , 1 ) } )
	if state.Phase != PhaseChoice { t.Fatalf( "phase %s with picks still owed" , state.Phase ) }
	apply( t , state , rng , 1 , Action{ Type: ActChoose , Want: Res{ 1 , 0 , 0 , 1 , 0 } } )
	if state.Phase != PhaseChoice { t.Fatalf( "phase %s with a pick still owed" , state.Phase ) }
	apply( t , state , rng , 0 , Action{ Type: ActChoose , Want: one( Wool , 1 ) } )
	if state.Phase != PhaseMain || len( state.Choices ) > 0 { t.Errorf( "phase %s" , state.Phase ) }
	if state.Players[ 0 ].Hand != one( Wool , 1 ) || state.Players[ 1 ].Hand != ( Res{ 1 , 0 , 0 , 1 , 0 } ) || state.Players[ 2 ].Hand != one( Ore , 1 ) { t.Errorf( "hands %v" , state.Players ) }
	if state.Bank != ( Res{ 18 , 19 , 18 , 18 , 18 } ) { t.Errorf( "bank %v" , state.Bank ) }
}

// The bank cannot be asked for what it does not hold, and a bank that is short
// owes nobody more than it has, the player whose turn it is counted first
// (S-4.1, rules choice).
func TestGoldIsCappedByTheBank( t *testing.T ) {
	state , rng , _ := goldGame( t , 3 )
	state.Bank = Res{ 1 , 1 , 0 , 0 , 0 }
	apply( t , state , rng , 0 , Action{ Type: ActRoll } )
	if owed := []int{ owedGold( state , 0 ) , owedGold( state , 1 ) , owedGold( state , 2 ) }; owed[ 0 ] != 1 || owed[ 1 ] != 1 || owed[ 2 ] != 0 { t.Fatalf( "owed %v from a bank of two" , owed ) }
	refused( t , state , rng , 0 , Action{ Type: ActChoose , Want: one( Ore , 1 ) } )
	apply( t , state , rng , 0 , Action{ Type: ActChoose , Want: one( Wood , 1 ) } )
	refused( t , state , rng , 1 , Action{ Type: ActChoose , Want: one( Wood , 1 ) } )
	apply( t , state , rng , 1 , Action{ Type: ActChoose , Want: one( Brick , 1 ) } )
	if state.Phase != PhaseMain || state.Bank.Total() != 0 { t.Errorf( "phase %s, bank %v" , state.Phase , state.Bank ) }

	// A bank with nothing owes nothing, and the roll goes on.
	state , rng , _ = goldGame( t , 3 )
	state.Bank = Res{}
	apply( t , state , rng , 0 , Action{ Type: ActRoll } )
	if state.Phase != PhaseMain || len( state.Choices ) > 0 { t.Errorf( "phase %s with an empty bank" , state.Phase ) }

	// The player on turn is served first even when a rival sits ahead of them.
	state , rng , _ = goldGame( t , 3 )
	state.Bank = one( Wood , 1 )
	state.Turn , state.Actor = 1 , 1
	apply( t , state , rng , 1 , Action{ Type: ActRoll } )
	if owed := []int{ owedGold( state , 0 ) , owedGold( state , 1 ) , owedGold( state , 2 ) }; owed[ 1 ] != 1 || owed[ 0 ] != 0 || owed[ 2 ] != 0 { t.Errorf( "owed %v with seat 1 on turn" , owed ) }
}

// ---------------------------------------------------------------- the longest route

// routeGame is five edges in a row, the first two roads and the other three
// ships, for seat 0; the corners are path[ 0 ] to path[ 5 ].
func routeGame( t *testing.T ) ( state *State , path []int ) {
	t.Helper()
	state , _ = seaMain( "archipelago" , 3 , 1 )
	state.Board.Pirate = -1
	path = findPath( state , 5 , nil , nil )
	if path == nil { t.Fatal( "no path of five edges" ) }
	for i := 0; i < 5; i++ {
		edge := edgeBetween( state , path[ i ] , path[ i + 1 ] )
		if i < 2 { road( state , 0 , edge ) } else { ship( state , 0 , edge ) }
	}
	return
}

// A road and a ship join only at the player's own building, and a rival's
// building breaks a route of either (S-6.2, S-7).
func TestLongestRouteJoinsAtOwnBuildingOnly( t *testing.T ) {
	state , path := routeGame( t )
	state.updateLongestRoad()
	if length := state.roadLength( 0 ); length != 3 || state.LongestRoad != -1 { t.Errorf( "no building between: length %d, award to %d" , length , state.LongestRoad ) }
	// A rival's building at the join is no better.
	state.Board.Vertices[ path[ 2 ] ].Owner = 1
	state.updateLongestRoad()
	if length := state.roadLength( 0 ); length != 3 || state.LongestRoad != -1 { t.Errorf( "rival at the join: length %d, award to %d" , length , state.LongestRoad ) }
	// An own building joins the two.
	settle( state , 0 , path[ 2 ] , false )
	state.updateLongestRoad()
	if length := state.roadLength( 0 ); length != 5 || state.LongestRoad != 0 || state.Players[ 0 ].RoadLength != 5 { t.Errorf( "own building: length %d, award to %d" , length , state.LongestRoad ) }
	if points := state.Points( 0 , false ); points != 1 + 2 { t.Errorf( "points %d" , points ) }
	// A rival's building inside the ships breaks the route and the award.
	state.Board.Vertices[ path[ 3 ] ].Owner = 1
	state.updateLongestRoad()
	if length := state.roadLength( 0 ); length != 3 || state.LongestRoad != -1 { t.Errorf( "rival on the route: length %d, award to %d" , length , state.LongestRoad ) }
	// The same holds for the roads.
	state.Board.Vertices[ path[ 3 ] ].Owner = -1
	state.updateLongestRoad()
	state.Board.Vertices[ path[ 1 ] ].Owner = 1
	state.updateLongestRoad()
	if length := state.roadLength( 0 ); length != 4 || state.LongestRoad != -1 { t.Errorf( "rival among the roads: length %d, award to %d" , length , state.LongestRoad ) }
}

// ---------------------------------------------------------------- new islands

// regionOnly is whether a corner touches land of the region and of no other.
func regionOnly( state *State , vertex int , region int ) ( result bool ) {
	regions := state.Board.regions( vertex )
	result = len( regions ) == 1 && regions[ 0 ] == region && state.Board.dry( vertex )
	return
}

// clearInRegion is the corners of a region a settlement may go on, none
// neighbors of another in the list.
func clearInRegion( state *State , region int , count int ) ( list []int ) {
	for v := range state.Board.Vertices {
		if !regionOnly( state , v , region ) || !state.Board.clearSpot( v ) { continue }
		close := false
		for _ , other := range list {
			if edgeBetween( state , v , other ) >= 0 { close = true }
			for _ , next := range state.Board.Vertices[ other ].Edges {
				if edgeBetween( state , v , state.Board.Edges[ next ].other( other ) ) >= 0 { close = true }
			}
		}
		if !close { list = append( list , v ) }
		if len( list ) == count { return }
	}
	return
}

// The first settlement on a new island pays its bonus, once per player per
// island, but not the islands a player starts on, and it counts in the points
// (S-3.3).
func TestIslandBonusPaidOncePerPlayer( t *testing.T ) {
	state , rng := seaMain( "archipelago" , 3 , 1 )
	state.Board.Pirate = -1
	regions := []int{}
	for _ , hex := range state.Board.Hexes {
		if hex.Region > 0 && !has( regions , hex.Region ) { regions = append( regions , hex.Region ) }
	}
	home , away := regions[ 0 ] , regions[ 1 ]
	var homes , aways []int
	if homes = clearInRegion( state , home , 1 ); len( homes ) == 0 { t.Fatal( "no corner on the home island" ) }
	if aways = clearInRegion( state , away , 3 ); len( aways ) < 2 { t.Fatalf( "corners on the other island: %v" , aways ) }
	// A starting settlement pays nothing, and records the island.
	settle( state , 0 , homes[ 0 ] , false )
	state.settleRegion( 0 , homes[ 0 ] , true )
	if state.Board.Vertices[ homes[ 0 ] ].Bonus != 0 || !has( state.Players[ 0 ].Settled , home ) { t.Errorf( "home bonus %d, settled %v" , state.Board.Vertices[ homes[ 0 ] ].Bonus , state.Players[ 0 ].Settled ) }
	before := state.Points( 0 , false )
	build := func( seat int , vertex int ) {
		t.Helper()
		state.Actor = seat
		road( state , seat , edgeAt( state , vertex , func( e int ) bool { return state.Board.Edges[ e ].Owner < 0 } ) )
		give( state , seat , CostSettlement )
		apply( t , state , rng , seat , Action{ Type: ActBuildSettlement , Vertex: vertex } )
	}
	build( 0 , aways[ 0 ] )
	if state.Board.Vertices[ aways[ 0 ] ].Bonus != 2 || lastLog( state , "island_bonus" ) == nil { t.Errorf( "new island bonus %d" , state.Board.Vertices[ aways[ 0 ] ].Bonus ) }
	if after := state.Points( 0 , false ); after != before + 1 + 2 { t.Errorf( "points %d, were %d" , after , before ) }
	if view := state.ViewFor( 0 ).Players[ 0 ].Points; view != state.Points( 0 , true ) { t.Errorf( "the view shows %d" , view ) }
	// The same island again pays nothing; a rival's first there pays them.
	build( 0 , aways[ 1 ] )
	if state.Board.Vertices[ aways[ 1 ] ].Bonus != 0 { t.Errorf( "second settlement on the island paid %d" , state.Board.Vertices[ aways[ 1 ] ].Bonus ) }
	build( 1 , aways[ 2 ] )
	if state.Board.Vertices[ aways[ 2 ] ].Bonus != 2 { t.Errorf( "a rival's first settlement there paid %d" , state.Board.Vertices[ aways[ 2 ] ].Bonus ) }
	// A city keeps the bonus.
	state.Actor = 0
	give( state , 0 , CostCity )
	apply( t , state , rng , 0 , Action{ Type: ActBuildCity , Vertex: aways[ 0 ] } )
	if state.Board.Vertices[ aways[ 0 ] ].Bonus != 2 { t.Errorf( "the city lost its bonus" ) }
}

// Where a map names the starting islands, the first settlement on those pays
// nothing even when built after setup (S-3.3).
func TestStartingIslandsNeverPay( t *testing.T ) {
	state , rng := seaMain( "islets" , 3 , 1 )
	state.Board.Pirate = -1
	if len( state.Board.Start ) == 0 { t.Fatal( "the map has no starting island" ) }
	start := state.Board.Start[ 0 ]
	list := clearInRegion( state , start , 1 )
	if len( list ) == 0 { t.Fatal( "no corner on the starting island" ) }
	road( state , 0 , edgeAt( state , list[ 0 ] , func( e int ) bool { return state.Board.Edges[ e ].Owner < 0 } ) )
	give( state , 0 , CostSettlement )
	apply( t , state , rng , 0 , Action{ Type: ActBuildSettlement , Vertex: list[ 0 ] } )
	if state.Board.Vertices[ list[ 0 ] ].Bonus != 0 || !has( state.Players[ 0 ].Settled , start ) { t.Errorf( "bonus %d, settled %v" , state.Board.Vertices[ list[ 0 ] ].Bonus , state.Players[ 0 ].Settled ) }
	if state.newIsland( 0 , list[ 0 ] ) != 0 { t.Error( "the view of the bonus counts a starting island" ) }
}

// ---------------------------------------------------------------- mist

// mistEdge is an empty sea edge with no fog on it whose near corner touches no
// fog and whose far corner touches exactly one hidden hex.
func mistEdge( state *State , setup bool , seat int ) ( near int , edge int , fog int , found bool ) {
	board := &state.Board
	for e := range board.Edges {
		if !board.seaSide( e ) || board.Edges[ e ].Owner >= 0 { continue }
		for _ , ends := range [][ 2 ]int{ { board.Edges[ e ].A , board.Edges[ e ].B } , { board.Edges[ e ].B , board.Edges[ e ].A } } {
			hidden := []int{}
			for _ , hex := range board.Vertices[ ends[ 1 ] ].Hexes {
				if board.Hexes[ hex ].Terrain == Fog { hidden = append( hidden , hex ) }
			}
			if board.touches( ends[ 0 ] , Fog ) || len( hidden ) != 1 || board.Vertices[ ends[ 1 ] ].Owner >= 0 { continue }
			if setup && !state.settlementSpot( seat , ends[ 0 ] , true ) { continue }
			if !setup && !board.dry( ends[ 0 ] ) { continue }
			return ends[ 0 ] , e , hidden[ 0 ] , true
		}
	}
	return
}

// A ship or road reaching a corner of a hidden hex turns it over and pays the
// finder one card of what is there; gold gives a pick, sea and desert
// nothing, and no red number goes on gold (S-9.2).
func TestMistTurnsOverOnPlacing( t *testing.T ) {
	cases := []struct {
		name    string
		terrain string
		numbers []int
		number  int
		hand    Res
		gold    int
	}{
		{ "land" , Forest , []int{ 9 , 6 , 5 } , 9 , one( Wood , 1 ) , 0 },
		{ "red land" , Hills , []int{ 8 , 6 , 5 } , 8 , one( Brick , 1 ) , 0 },
		{ "gold" , GoldField , []int{ 6 , 8 , 5 , 4 } , 5 , Res{} , 1 },
		{ "sea" , Sea , []int{ 9 , 6 , 5 } , 0 , Res{} , 0 },
		{ "desert" , Desert , []int{ 9 , 6 , 5 } , 0 , Res{} , 0 },
	}
	for _ , c := range cases {
		state , rng := seaMain( "mist" , 3 , 1 )
		state.Board.Pirate = -1
		near , edge , fog , found := mistEdge( state , false , 0 )
		if !found { t.Fatal( "no edge by the fog" ) }
		settle( state , 0 , near , false )
		give( state , 0 , CostShip )
		state.FogHexes = []string{ c.terrain , Forest , Sea }
		state.FogNumbers = append( []int{} , c.numbers... )
		hidden := len( state.FogHexes )
		apply( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: edge } )
		hex := state.Board.Hexes[ fog ]
		if hex.Terrain != c.terrain || hex.Number != c.number { t.Errorf( "%s: the hex is %s %d" , c.name , hex.Terrain , hex.Number ) }
		if len( state.FogHexes ) != hidden - 1 { t.Errorf( "%s: %d hexes left under the fog" , c.name , len( state.FogHexes ) ) }
		if c.number > 0 && len( state.FogNumbers ) != len( c.numbers ) - 1 { t.Errorf( "%s: %d discs left" , c.name , len( state.FogNumbers ) ) }
		if c.number == 0 && len( state.FogNumbers ) != len( c.numbers ) { t.Errorf( "%s: a disc was used on a hex with none" , c.name ) }
		if c.terrain == GoldField && red( hex.Number ) { t.Errorf( "%s: a red number on gold" , c.name ) }
		if c.terrain == GoldField && ( len( state.FogNumbers ) != 3 || state.FogNumbers[ 0 ] != 6 || state.FogNumbers[ 1 ] != 8 ) { t.Errorf( "%s: discs left %v" , c.name , state.FogNumbers ) }
		if state.Players[ 0 ].Hand != c.hand { t.Errorf( "%s: hand %v want %v" , c.name , state.Players[ 0 ].Hand , c.hand ) }
		if c.gold == 0 && state.Phase != PhaseMain { t.Errorf( "%s: phase %s" , c.name , state.Phase ) }
		if c.gold > 0 {
			if state.Phase != PhaseChoice || owedGold( state , 0 ) != 1 || next( state ) != PhaseMain { t.Fatalf( "%s: phase %s, gold %d" , c.name , state.Phase , owedGold( state , 0 ) ) }
			apply( t , state , rng , 0 , Action{ Type: ActChoose , Want: one( Grain , 1 ) } )
			if state.Phase != PhaseMain { t.Errorf( "%s: phase %s after the pick" , c.name , state.Phase ) }
		}
		if entry := lastLog( state , "discover" ); entry == nil || entry.Args[ "terrain" ] != c.terrain { t.Errorf( "%s: log %+v" , c.name , entry ) }
	}
}

// Setup places a ship or road by the fog the same way (S-9.2, S-3.2).
func TestMistTurnsOverDuringSetup( t *testing.T ) {
	for _ , terrain := range []string{ Forest , GoldField } {
		var state *State
		var near , edge , fog int
		found := false
		for seed := uint64( 1 ); seed <= 40 && !found; seed++ {
			state = seaGame( "mist" , 3 , seed )
			near , edge , fog , found = mistEdge( state , true , state.Actor )
		}
		if !found { t.Fatal( "no setup corner beside the fog on any of 40 boards" ) }
		rng := rand.New( rand.NewPCG( 1 , 5 ) )
		seat := state.Actor
		state.FogHexes = []string{ terrain , Sea }
		state.FogNumbers = []int{ 6 , 5 }
		apply( t , state , rng , seat , Action{ Type: ActBuildSettlement , Vertex: near } )
		if state.Board.Hexes[ fog ].Terrain != Fog { t.Fatal( "the settlement alone turned a hex" ) }
		apply( t , state , rng , seat , Action{ Type: ActBuildShip , Edge: edge } )
		hex := state.Board.Hexes[ fog ]
		if hex.Terrain != terrain || hex.Number == 0 || ( terrain == GoldField && hex.Number != 5 ) { t.Errorf( "%s: the hex is %s %d" , terrain , hex.Terrain , hex.Number ) }
		if terrain == Forest && state.Players[ seat ].Hand != one( Wood , 1 ) { t.Errorf( "forest: hand %v" , state.Players[ seat ].Hand ) }
		if terrain == GoldField {
			if state.Phase != PhaseChoice || next( state ) != PhaseSetupSettlement || owedGold( state , seat ) != 1 { t.Fatalf( "gold: phase %s back to %q" , state.Phase , next( state ) ) }
			apply( t , state , rng , seat , Action{ Type: ActChoose , Want: one( Ore , 1 ) } )
		}
		if state.Phase != PhaseSetupSettlement || state.SetupIndex != 1 { t.Errorf( "%s: phase %s, index %d" , terrain , state.Phase , state.SetupIndex ) }
	}
}

// A ship moved to the fog turns it over as a new one does, and a gold find
// during the Road Building card is picked before the card goes on (S-6.3,
// S-9.2).
func TestMistMovedShipsAndRoadBuildingGold( t *testing.T ) {
	state , rng := seaMain( "mist" , 3 , 1 )
	board := &state.Board
	board.Pirate = -1
	near , edge , fog , found := mistEdge( state , false , 0 )
	if !found { t.Fatal( "no edge by the fog" ) }
	settle( state , 0 , near , false )
	back := edgeAt( state , near , func( e int ) bool { return e != edge && board.Edges[ e ].Owner < 0 && board.seaSide( e ) } )
	if back < 0 { t.Fatal( "no second sea edge at the corner" ) }
	ship( state , 0 , back )
	state.FogHexes , state.FogNumbers = []string{ Hills , Sea } , []int{ 10 , 3 }
	apply( t , state , rng , 0 , Action{ Type: ActMoveShip , From: back , Edge: edge } )
	if board.Hexes[ fog ].Terrain != Hills || board.Hexes[ fog ].Number != 10 || state.Players[ 0 ].Hand != one( Brick , 1 ) { t.Errorf( "the hex is %s %d, hand %v" , board.Hexes[ fog ].Terrain , board.Hexes[ fog ].Number , state.Players[ 0 ].Hand ) }

	// Gold under the card: the pick comes first, then the second piece.
	state , rng = seaMain( "mist" , 3 , 1 )
	board = &state.Board
	board.Pirate = -1
	near , edge , fog , _ = mistEdge( state , false , 0 )
	settle( state , 0 , near , false )
	state.FogHexes , state.FogNumbers = []string{ GoldField , Sea } , []int{ 5 , 3 }
	addDev( state , 0 , 1 , RoadBuilding )
	apply( t , state , rng , 0 , Action{ Type: ActPlayCard , Card: RoadBuilding } )
	apply( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: edge } )
	if state.Phase != PhaseChoice || next( state ) != PhaseRoadBuilding || state.FreeRoads != 1 { t.Fatalf( "phase %s back to %q, %d free" , state.Phase , next( state ) , state.FreeRoads ) }
	refused( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: edgeAt( state , near , func( e int ) bool { return state.shipSpot( 0 , e , -1 ) } ) } )
	apply( t , state , rng , 0 , Action{ Type: ActChoose , Want: one( Wood , 1 ) } )
	if state.Phase != PhaseRoadBuilding { t.Fatalf( "phase %s after the pick" , state.Phase ) }
	apply( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: state.ViewFor( 0 ).Legal.Ships[ 0 ] } )
	if state.Phase != PhaseMain || board.Hexes[ fog ].Number != 5 { t.Errorf( "phase %s, number %d" , state.Phase , board.Hexes[ fog ].Number ) }
}

// ---------------------------------------------------------------- castaways

// giftOf is the first gift of a kind on a castaways board.
func giftOf( t *testing.T , state *State , kind string ) ( gift Gift ) {
	t.Helper()
	for _ , gift = range state.Board.Gifts {
		if gift.Kind == kind { return }
	}
	t.Fatalf( "no %s on the shores" , kind )
	return
}

// castaway is a castaways game with seat 0 settled beside a gift of kind and
// money for the ship that reaches it.
func castaway( t *testing.T , kind string ) ( state *State , rng *rand.Rand , gift Gift ) {
	t.Helper()
	state , rng = seaMain( "castaways" , 3 , 1 )
	state.Board.Pirate = -1
	gift = giftOf( t , state , kind )
	settle( state , 0 , state.Board.Edges[ gift.Edge ].A , false )
	give( state , 0 , CostShip )
	return
}

// The first ship to reach a shore edge takes what is on it: a point, a
// development card or a harbor to place (S-9.1).
func TestCastawaysFindsPointsCardsAndHarbors( t *testing.T ) {
	// A point counts at once.
	state , rng , gift := castaway( t , GiftPoint )
	before := state.Points( 0 , false )
	apply( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: gift.Edge } )
	if state.Players[ 0 ].Finds != 1 || state.Points( 0 , false ) != before + 1 || ghostAt( state , gift.Edge ) { t.Errorf( "finds %d, points %d, gifts %d" , state.Players[ 0 ].Finds , state.Points( 0 , false ) , len( state.Board.Gifts ) ) }
	if entry := lastLog( state , "find" ); entry == nil || entry.Args[ "find" ] != GiftPoint { t.Errorf( "log %+v" , entry ) }

	// A card is kept, secret, and plays from the next turn.
	state , rng , gift = castaway( t , GiftCard )
	state.GiftCards[ 0 ] = Knight
	decks := len( state.Deck )
	apply( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: gift.Edge } )
	player := state.Players[ 0 ]
	if len( player.Dev ) != 1 || player.Dev[ 0 ].Kind != Knight || player.Dev[ 0 ].Turn != state.TurnNo || len( state.Deck ) != decks { t.Fatalf( "dev %v, deck %d" , player.Dev , len( state.Deck ) ) }
	if len( state.playable( 0 ) ) != 0 { t.Errorf( "the card plays on the turn it was found: %v" , state.playable( 0 ) ) }
	entry := lastLog( state , "find" )
	if entry == nil || entry.Args[ "find" ] != GiftCard || entry.Args[ "card" ] != nil || entry.Private[ "card" ] != Knight || len( entry.Only ) != 1 || entry.Only[ 0 ] != 0 { t.Fatalf( "log %+v" , entry ) }
	for seat := -1; seat < 3; seat++ {
		shown := LogFor( state.Log , seat )
		last := shown[ len( shown ) - 1 ]
		for i := len( shown ) - 1; i >= 0; i-- { if shown[ i ].Kind == "find" { last = shown[ i ]; break } }
		if ( last.Private != nil ) != ( seat == 0 ) { t.Errorf( "seat %d sees the card kind: %v" , seat , last.Private ) }
	}
	state.TurnNo++
	if kinds := state.playable( 0 ); len( kinds ) != 1 || kinds[ 0 ] != Knight { t.Errorf( "playable next turn %v" , kinds ) }

	// A harbor is held until placed.
	state , rng , gift = castaway( t , GiftHarbor )
	apply( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: gift.Edge } )
	if len( state.Players[ 0 ].Harbors ) != 1 || state.Players[ 0 ].Harbors[ 0 ] != gift.Resource { t.Errorf( "harbors %v, found %d" , state.Players[ 0 ].Harbors , gift.Resource ) }
	if entry := lastLog( state , "find" ); entry == nil || entry.Args[ "harbor" ] != harborName( gift.Resource ) { t.Errorf( "log %+v" , entry ) }
	if view := state.ViewFor( 1 ).Players[ 0 ]; len( view.Harbors ) != 1 || view.Harbors[ 0 ] != harborName( gift.Resource ) { t.Errorf( "the view shows %v" , view.Harbors ) }
	if len( state.ViewFor( 0 ).Legal.Harbors ) == 0 { t.Error( "the view offers no place for the harbor" ) }
	viewAgrees( t , state , 0 , "castaways harbor" , map[ string ]int{} )
}

// ghostAt is whether a gift still lies on the edge.
func ghostAt( state *State , edge int ) ( result bool ) {
	for _ , gift := range state.Board.Gifts {
		if gift.Edge == edge { result = true }
	}
	return
}

// A ship moved onto a shore edge takes what is there too (S-6.3, S-9.1).
func TestCastawaysMovedShipFindsGift( t *testing.T ) {
	state , rng := seaMain( "castaways" , 3 , 1 )
	board := &state.Board
	board.Pirate = -1
	var gift Gift
	var corner , back int
	found := false
	for _ , gift = range board.Gifts {
		if gift.Kind != GiftPoint { continue }
		for _ , corner = range []int{ board.Edges[ gift.Edge ].A , board.Edges[ gift.Edge ].B } {
			back = edgeAt( state , corner , func( e int ) bool { return e != gift.Edge && board.Edges[ e ].Owner < 0 && board.seaSide( e ) && !ghostAt( state , e ) } )
			if back >= 0 { found = true ; break }
		}
		if found { break }
	}
	if !found { t.Fatal( "no gift with a second sea edge at a corner" ) }
	settle( state , 0 , corner , false )
	ship( state , 0 , back )
	apply( t , state , rng , 0 , Action{ Type: ActMoveShip , From: back , Edge: gift.Edge } )
	if state.Players[ 0 ].Finds != 1 || ghostAt( state , gift.Edge ) { t.Errorf( "finds %d" , state.Players[ 0 ].Finds ) }
}

// A harbor goes on the shore beside the holder's own building, away from other
// harbors, and then sets the holder's rates (S-9.1).
func TestCastawaysPlaceHarbor( t *testing.T ) {
	state , rng := seaMain( "castaways" , 3 , 1 )
	board := &state.Board
	board.Pirate = -1
	spot := pickEdge( t , state , "of shore with a second shore edge at a corner" , func( e int ) bool {
		return board.harborFits( e ) && edgeAt( state , board.Edges[ e ].A , func( n int ) bool { return n != e && board.harborFits( n ) } ) >= 0
	} )
	near := edgeAt( state , board.Edges[ spot ].A , func( n int ) bool { return n != spot && board.harborFits( n ) } )
	state.Players[ 0 ].Harbors = []int{ Wood , -1 }
	// Not beside a building of ours.
	refused( t , state , rng , 0 , Action{ Type: ActPlaceHarbor , Edge: spot , Resource: "wood" } )
	settle( state , 0 , board.Edges[ spot ].A , false )
	// Not held, not shore.
	refused( t , state , rng , 0 , Action{ Type: ActPlaceHarbor , Edge: spot , Resource: "ore" } )
	inland := edgeAt( state , board.Edges[ spot ].A , func( e int ) bool { return !board.seaSide( e ) } )
	if inland >= 0 { refused( t , state , rng , 0 , Action{ Type: ActPlaceHarbor , Edge: inland , Resource: "wood" } ) }
	// Another player's building does not count.
	other := pickEdge( t , state , "of shore for a rival" , func( e int ) bool { return board.harborFits( e ) && e != spot && e != near && edgeAt( state , board.Edges[ e ].A , func( n int ) bool { return n == spot || n == near } ) < 0 } )
	settle( state , 1 , board.Edges[ other ].A , false )
	refused( t , state , rng , 0 , Action{ Type: ActPlaceHarbor , Edge: other , Resource: "wood" } )

	if rates := state.Rates( 0 ); rates != ( Res{ 4 , 4 , 4 , 4 , 4 } ) { t.Fatalf( "rates before %v" , rates ) }
	apply( t , state , rng , 0 , Action{ Type: ActPlaceHarbor , Edge: spot , Resource: "wood" } )
	if rates := state.Rates( 0 ); rates != ( Res{ 2 , 4 , 4 , 4 , 4 } ) { t.Errorf( "rates after the wood harbor %v" , rates ) }
	if rates := state.Rates( 1 ); rates != ( Res{ 4 , 4 , 4 , 4 , 4 } ) { t.Errorf( "a rival's rates %v" , rates ) }
	if len( state.Players[ 0 ].Harbors ) != 1 || len( board.Harbors ) == 0 || board.Harbors[ len( board.Harbors ) - 1 ].Edge != spot { t.Errorf( "harbors held %v" , state.Players[ 0 ].Harbors ) }
	if entry := lastLog( state , "place_harbor" ); entry == nil || entry.Args[ "harbor" ] != "wood" { t.Errorf( "log %+v" , entry ) }
	// No two harbors on one corner.
	refused( t , state , rng , 0 , Action{ Type: ActPlaceHarbor , Edge: near , Resource: "any" } )
	// A 3:1 elsewhere beside the second building.
	settle( state , 0 , board.Edges[ other ].B , false )
	apply( t , state , rng , 0 , Action{ Type: ActPlaceHarbor , Edge: other , Resource: "any" } )
	if rates := state.Rates( 0 ); rates != ( Res{ 2 , 3 , 3 , 3 , 3 } ) { t.Errorf( "rates with both %v" , rates ) }
	refused( t , state , rng , 0 , Action{ Type: ActPlaceHarbor , Edge: near , Resource: "any" } )
	if len( state.Players[ 0 ].Harbors ) != 0 { t.Errorf( "harbors held %v" , state.Players[ 0 ].Harbors ) }
}

// Only where every land hex has a number may a settlement or the bandit go
// (S-9.1).
func TestCastawaysNumberedHexesOnly( t *testing.T ) {
	for seed := uint64( 1 ); seed <= 4; seed++ {
		state , rng := seaMain( "castaways" , 3 , seed )
		board := &state.Board
		board.Pirate = -1
		open , bare := 0 , -1
		for v := range board.Vertices {
			numbered := true
			for _ , index := range board.Vertices[ v ].Hexes {
				if board.Hexes[ index ].land() && board.Hexes[ index ].Number == 0 { numbered = false }
			}
			if !numbered {
				if state.settleable( 0 , v , false ) || state.settleable( 0 , v , true ) { t.Fatalf( "seed %d: corner %d beside a bare shore may be settled" , seed , v ) }
				bare = v
			} else if board.dry( v ) && state.settleable( 0 , v , true ) {
				open++
			}
		}
		if open == 0 || bare < 0 { t.Fatalf( "seed %d: %d open corners, bare corner %d" , seed , open , bare )}
		for i , hex := range board.Hexes {
			if state.banditHex( i ) != ( hex.land() && hex.Number > 0 ) { t.Fatalf( "seed %d: bandit on hex %d (%s %d): %v" , seed , i , hex.Terrain , hex.Number , state.banditHex( i ) ) }
		}
		road( state , 0 , edgeAt( state , bare , func( e int ) bool { return board.Edges[ e ].Owner < 0 } ) )
		give( state , 0 , CostSettlement )
		refused( t , state , rng , 0 , Action{ Type: ActBuildSettlement , Vertex: bare } )
		shore := pickHex( t , state , "of bare land" , func( i int ) bool { return board.Hexes[ i ].land() && board.Hexes[ i ].Number == 0 } )
		state.Phase , state.Steps = PhaseRobber , []string{ PhaseMain }
		refused( t , state , rng , 0 , Action{ Type: ActMoveRobber , Hex: shore } )
	}
}

// ---------------------------------------------------------------- weavers

// A game of weavers with the pirate off the board, seat 0 on turn.
func weaversGame( t *testing.T , seats int ) ( state *State , rng *rand.Rand ) {
	t.Helper()
	state , rng = seaMain( "weavers" , seats , 1 )
	state.Board.Pirate = -1
	return
}

// Setup has three rounds, and only the last one pays (S-9.3).
func TestWeaversSetupHasThreeRounds( t *testing.T ) {
	state := seaGame( "weavers" , 3 , 1 )
	order := state.SetupOrder
	if len( order ) != 9 { t.Fatalf( "setup order %v" , order ) }
	for i := 0; i < 3; i++ {
		if order[ i ] != order[ 6 + i ] || order[ 3 + i ] != order[ 2 - i ] { t.Errorf( "setup order %v" , order ) }
	}
	pays := func( index int ) ( cards int ) {
		after := copyState( t , state )
		after.SetupIndex = index
		after.Actor = after.SetupOrder[ index ]
		vertex := pickVertex( t , after , "to settle beside two resources" , func( v int ) bool {
			count := 0
			for _ , hex := range after.Board.Vertices[ v ].Hexes {
				if _ , produces := terrainResource[ after.Board.Hexes[ hex ].Terrain ]; produces { count++ }
			}
			return count >= 2 && after.settlementSpot( after.Actor , v , true )
		} )
		apply( t , after , rand.New( rand.NewPCG( 1 , 5 ) ) , after.Actor , Action{ Type: ActBuildSettlement , Vertex: vertex } )
		return after.Players[ after.SetupOrder[ index ] ].Hand.Total()
	}
	for index := 0; index < 9; index++ {
		if got := pays( index ); ( index >= 6 ) != ( got > 0 ) { t.Errorf( "settlement %d paid %d cards" , index , got ) }
	}
	// The whole setup plays through to the first turn.
	rng := rand.New( rand.NewPCG( 1 , 5 ) )
	playSetup( t , state , rng )
	for seat , player := range state.Players {
		count := 0
		for _ , vertex := range state.Board.Vertices {
			if vertex.Owner == seat { count++ }
		}
		if count != 3 || player.Settlements != PiecesSettlements - 3 { t.Errorf( "seat %d has %d settlements on the board" , seat , count ) }
	}
}

// Neither a settlement nor the bandit goes to a village island (S-9.3).
func TestWeaversVillageIslandsAreBare( t *testing.T ) {
	state , _ := weaversGame( t , 3 )
	board := &state.Board
	for i , village := range board.Villages {
		if state.settleable( 0 , village.Vertex , false ) || state.settleable( 0 , village.Vertex , true ) { t.Errorf( "village %d may be settled" , i ) }
		for _ , hex := range board.Vertices[ village.Vertex ].Hexes {
			if board.Hexes[ hex ].land() && state.banditHex( hex ) { t.Errorf( "the bandit may go to the village island, hex %d" , hex ) }
		}
	}
	for _ , hex := range state.robberSpots() {
		if board.Hexes[ hex ].Region == 0 { t.Errorf( "the bandit may go to hex %d (%s) off the large islands" , hex , board.Hexes[ hex ].Terrain ) }
	}
}

// villageTable is a weavers game with seat 0 settled, a ship away from a
// village, and the ship that links it still to build.
func villageTable( t *testing.T ) ( state *State , rng *rand.Rand , village int , path []int ) {
	t.Helper()
	state , rng = weaversGame( t , 3 )
	village = 0
	path = seaWalk( state , []int{ state.Board.Villages[ village ].Vertex } , 2 )
	if path == nil { t.Fatal( "no way to sail to the village" ) }
	settle( state , 0 , path[ 2 ] , false )
	ship( state , 0 , edgeBetween( state , path[ 2 ] , path[ 1 ] ) )
	give( state , 0 , CostShip )
	return
}

// A ship that links a building to a village earns one cloth, once (S-9.3).
func TestWeaversLinkPaysOneCloth( t *testing.T ) {
	state , rng , village , path := villageTable( t )
	if state.Players[ 0 ].Cloth != 0 { t.Fatal( "cloth before the link" ) }
	apply( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: edgeBetween( state , path[ 1 ] , path[ 0 ] ) } )
	player := state.Players[ 0 ]
	if player.Cloth != 1 || len( player.Villages ) != 1 || player.Villages[ 0 ] != village || state.Board.Villages[ village ].Cloth != VillageCloth - 1 { t.Errorf( "cloth %d, villages %v, left %d" , player.Cloth , player.Villages , state.Board.Villages[ village ].Cloth ) }
	if lastLog( state , "village" ) == nil { t.Error( "no log of the link" ) }
	// More ships at the same village earn nothing more.
	give( state , 0 , CostShip )
	more := edgeAt( state , path[ 0 ] , func( e int ) bool { return state.shipSpot( 0 , e , -1 ) } )
	if more >= 0 { apply( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: more } ) }
	if state.Players[ 0 ].Cloth != 1 { t.Errorf( "cloth %d after another ship" , state.Players[ 0 ].Cloth ) }
	// Cloth is two to the point.
	for cloth , points := range []int{ 0 , 0 , 1 , 1 , 2 } {
		state.Players[ 0 ].Cloth = cloth
		if got := state.Points( 0 , false ) - 1 ; got != points { t.Errorf( "%d cloth makes %d points" , cloth , got ) }
	}
}

// A village's number pays everyone linked to it, from its own cloth first and
// then from the stock beside the board; an empty village pays nothing (S-9.3).
func TestWeaversVillageNumberPays( t *testing.T ) {
	roll := func( state *State , number int ) {
		t.Helper()
		state.Phase , state.Rolled = PhaseRoll , false
		apply( t , state , rngDice( t , func( a int , b int ) bool { return a + b == number } ) , 0 , Action{ Type: ActRoll } )
	}
	setup := func( linked []int , cloth int , stock int ) ( state *State , number int ) {
		state , _ = weaversGame( t , 3 )
		state.Board.Villages[ 0 ].Cloth = cloth
		state.ClothStock = stock
		for _ , seat := range linked { state.Players[ seat ].Villages = []int{ 0 } }
		for i := range state.Board.Hexes { state.Board.Hexes[ i ].Number = 0 }
		number = state.Board.Villages[ 0 ].Number
		for i := 1; i < len( state.Board.Villages ); i++ {
			if state.Board.Villages[ i ].Number == number { state.Board.Villages[ i ].Cloth = 0 }
		}
		return
	}
	state , number := setup( []int{ 0 , 1 , 2 } , 1 , 10 )
	roll( state , number )
	if state.Players[ 0 ].Cloth != 1 || state.Players[ 1 ].Cloth != 1 || state.Players[ 2 ].Cloth != 1 { t.Errorf( "cloth %d %d %d" , state.Players[ 0 ].Cloth , state.Players[ 1 ].Cloth , state.Players[ 2 ].Cloth ) }
	if state.Board.Villages[ 0 ].Cloth != 0 || state.ClothStock != 8 { t.Errorf( "village %d, stock %d" , state.Board.Villages[ 0 ].Cloth , state.ClothStock ) }
	if lastLog( state , "cloth" ) == nil { t.Error( "no log of the cloth" ) }

	// Plenty in the village: it pays alone, and only those linked.
	state , number = setup( []int{ 1 } , 5 , 10 )
	roll( state , number )
	if state.Players[ 0 ].Cloth != 0 || state.Players[ 1 ].Cloth != 1 || state.Board.Villages[ 0 ].Cloth != 4 || state.ClothStock != 10 { t.Errorf( "cloth %d %d, village %d, stock %d" , state.Players[ 0 ].Cloth , state.Players[ 1 ].Cloth , state.Board.Villages[ 0 ].Cloth , state.ClothStock ) }

	// An empty village pays nothing, whatever the stock.
	state , number = setup( []int{ 0 , 1 } , 0 , 10 )
	roll( state , number )
	if state.Players[ 0 ].Cloth != 0 || state.Players[ 1 ].Cloth != 0 || state.ClothStock != 10 || lastLog( state , "cloth" ) != nil { t.Errorf( "cloth %d %d, stock %d" , state.Players[ 0 ].Cloth , state.Players[ 1 ].Cloth , state.ClothStock ) }

	// A stock that runs out stops paying.
	state , number = setup( []int{ 0 , 1 } , 1 , 0 )
	roll( state , number )
	if state.Players[ 0 ].Cloth != 1 || state.Players[ 1 ].Cloth != 0 || state.ClothStock != 0 { t.Errorf( "cloth %d %d, stock %d" , state.Players[ 0 ].Cloth , state.Players[ 1 ].Cloth , state.ClothStock ) }
}

// A ship that links a village cannot move, and the pirate moves only for a
// player with a link (S-9.3).
func TestWeaversLinkedShipsAndPirate( t *testing.T ) {
	state , rng , _ , path := villageTable( t )
	linking := edgeBetween( state , path[ 1 ] , path[ 0 ] )
	apply( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: linking } )
	state.ShipsBuilt = nil
	if state.movable( 0 , linking ) { t.Error( "the ship to the village can move" ) }
	for _ , move := range state.shipMoves( 0 ) {
		if move.From == linking { t.Errorf( "the view offers the linking ship: %v" , move ) }
	}
	refused( t , state , rng , 0 , Action{ Type: ActMoveShip , From: linking , Edge: anotherSailEdge( t , state , linking ) } )
	// Without the link the same ship is free.
	free := copyState( t , state )
	free.Players[ 0 ].Villages = nil
	if !free.movable( 0 , linking ) { t.Error( "the ship cannot move even with no link to keep" ) }

	// The pirate waits for a link.
	state.Board.Pirate = anotherSea( t , state , linking )
	state.Phase , state.Steps = PhaseRobber , []string{ PhaseMain }
	if len( state.pirateSpots() ) == 0 { t.Error( "no pirate spots for a player with a link" ) }
	unlinked := copyState( t , state )
	unlinked.Players[ 0 ].Villages = nil
	if spots := unlinked.pirateSpots(); len( spots ) != 0 { t.Errorf( "pirate spots %v for a player with no link" , spots ) }
	if legal := unlinked.ViewFor( 0 ).Legal; len( legal.Pirate ) != 0 || len( legal.Robber ) == 0 { t.Errorf( "legal pirate %v, bandit %v" , legal.Pirate , legal.Robber ) }
	refused( t , unlinked , rng , 0 , Action{ Type: ActMovePirate , Hex: anotherSea( t , unlinked , linking , unlinked.Board.Pirate ) } )
}

// anotherSailEdge is a free edge a ship could be moved to, if the ship did not
// have to stay.
func anotherSailEdge( t *testing.T , state *State , from int ) ( edge int ) {
	t.Helper()
	free := copyState( t , state )
	free.Players[ 0 ].Villages = nil
	for _ , move := range free.shipMoves( 0 ) {
		if move.From == from { return move.To[ 0 ] }
	}
	t.Fatal( "the ship could not move even without its link" )
	return
}

// weaverRobbery is a weavers game in the robber phase, seat 0 linked to a
// village, with a ship of seat 1 on an edge of the returned sea hex; seat 1 has
// two cards if cards, and that much cloth.
func weaverRobbery( t *testing.T , cards bool , cloth int ) ( state *State , rng *rand.Rand , hex int ) {
	t.Helper()
	state , rng = weaversGame( t , 3 )
	hex = pickHex( t , state , "of sea with an edge to sail" , func( i int ) bool { return state.Board.Hexes[ i ].Terrain == Sea && i != state.Board.Pirate } )
	edge := pickEdge( t , state , "on the hex" , func( e int ) bool { return has( state.Board.Edges[ e ].Hexes , hex ) } )
	ship( state , 1 , edge )
	state.Board.Pirate = anotherSea( t , state , edge )
	state.Players[ 0 ].Villages = []int{ 0 }
	state.Players[ 1 ].Cloth = cloth
	if cards { give( state , 1 , Res{ 1 , 1 , 0 , 0 , 0 } ) }
	state.Phase , state.Steps = PhaseRobber , []string{ PhaseMain }
	return
}

// The pirate takes a card or, from a player who has cloth, cloth instead; the
// bandit takes no cloth (S-9.3).
func TestWeaversPirateStealsCloth( t *testing.T ) {
	build := func( cards bool , cloth int ) ( *State , *rand.Rand , int ) { return weaverRobbery( t , cards , cloth ) }
	// Only cloth: taken at once.
	state , rng , hex := build( false , 2 )
	apply( t , state , rng , 0 , Action{ Type: ActMovePirate , Hex: hex } )
	if state.Players[ 0 ].Cloth != 1 || state.Players[ 1 ].Cloth != 1 || state.Phase != PhaseMain { t.Errorf( "cloth %d and %d, phase %s" , state.Players[ 0 ].Cloth , state.Players[ 1 ].Cloth , state.Phase ) }
	if lastLog( state , "steal_cloth" ) == nil { t.Error( "no log of the cloth" ) }
	// Cards and cloth: the robber chooses.
	for _ , take := range []string{ "" , TakeCloth } {
		state , rng , hex = build( true , 2 )
		apply( t , state , rng , 0 , Action{ Type: ActMovePirate , Hex: hex } )
		if state.Phase != PhaseSteal { t.Fatalf( "phase %s" , state.Phase ) }
		legal := state.ViewFor( 0 ).Legal
		if len( legal.Steal ) != 1 || len( legal.StealCloth ) != 1 { t.Fatalf( "legal steal %v, cloth %v" , legal.Steal , legal.StealCloth ) }
		viewAgrees( t , state , 0 , "weavers robbery" , map[ string ]int{} )
		apply( t , state , rng , 0 , Action{ Type: ActSteal , Target: 1 , Take: take } )
		if take == TakeCloth && ( state.Players[ 0 ].Cloth != 1 || state.Players[ 0 ].Hand.Total() != 0 ) { t.Errorf( "cloth taken: %d cloth, %v" , state.Players[ 0 ].Cloth , state.Players[ 0 ].Hand ) }
		if take == "" && ( state.Players[ 0 ].Cloth != 0 || state.Players[ 0 ].Hand.Total() != 1 ) { t.Errorf( "card taken: %d cloth, %v" , state.Players[ 0 ].Cloth , state.Players[ 0 ].Hand ) }
	}
	// No cloth to take from a player without any, or with the bandit.
	state , rng , hex = build( true , 0 )
	apply( t , state , rng , 0 , Action{ Type: ActMovePirate , Hex: hex } )
	if state.Phase != PhaseMain || state.Players[ 0 ].Hand.Total() != 1 { t.Errorf( "phase %s, hand %v" , state.Phase , state.Players[ 0 ].Hand ) }
	state , rng , _ = build( true , 2 )
	house := pickVertex( t , state , "beside the bandit" , func( v int ) bool { return has( state.Board.Vertices[ v ].Hexes , state.Board.Robber ) && state.Board.Vertices[ v ].Owner < 0 } )
	settle( state , 1 , house , false )
	state.Phase , state.StealBy , state.StealFrom = PhaseSteal , StealBandit , []int{ 1 }
	refused( t , state , rng , 0 , Action{ Type: ActSteal , Target: 1 , Take: TakeCloth } )
}

// The game ends when five of the eight villages are empty: most points wins,
// then most cloth, and a tie in both is shared (S-9.3).
func TestWeaversEndsWithEmptyVillages( t *testing.T ) {
	build := func( empty int , cloth [ 3 ]int ) ( state *State , rng *rand.Rand ) {
		state , rng = weaversGame( t , 3 )
		if len( state.Board.Villages ) != 8 { t.Fatalf( "%d villages" , len( state.Board.Villages ) ) }
		for i := range state.Board.Villages {
			if i < empty { state.Board.Villages[ i ].Cloth = 0 }
		}
		for seat := range cloth { state.Players[ seat ].Cloth = cloth[ seat ] }
		return
	}
	// Four empty villages end nothing.
	state , rng := build( 4 , [ 3 ]int{ 4 , 5 , 0 } )
	apply( t , state , rng , 0 , Action{ Type: ActEndTurn } )
	if state.Phase != PhaseRoll || state.Turn != 1 { t.Errorf( "phase %s, turn %d with four villages empty" , state.Phase , state.Turn ) }
	// Five do: equal points, so cloth decides.
	state , rng = build( 5 , [ 3 ]int{ 4 , 5 , 0 } )
	apply( t , state , rng , 0 , Action{ Type: ActEndTurn } )
	if state.Phase != PhaseFinished || state.Winner != 1 || len( state.Winners ) != 0 { t.Errorf( "phase %s, winner %d, shared %v" , state.Phase , state.Winner , state.Winners ) }
	// Points count before cloth.
	state , rng = build( 5 , [ 3 ]int{ 4 , 5 , 0 } )
	for i := 0; i < 3; i++ { settle( state , 2 , pickVertex( t , state , "to settle" , func( v int ) bool { return state.Board.clearSpot( v ) && state.Board.dry( v ) } ) , false ) }
	apply( t , state , rng , 0 , Action{ Type: ActEndTurn } )
	if state.Phase != PhaseFinished || state.Winner != 2 { t.Errorf( "phase %s, winner %d" , state.Phase , state.Winner ) }
	// A tie in both is shared.
	state , rng = build( 5 , [ 3 ]int{ 4 , 4 , 0 } )
	apply( t , state , rng , 0 , Action{ Type: ActEndTurn } )
	if state.Phase != PhaseFinished || len( state.Winners ) != 2 || state.Winners[ 0 ] != 0 || state.Winners[ 1 ] != 1 || state.Winner != 0 { t.Errorf( "phase %s, winner %d, shared %v" , state.Phase , state.Winner , state.Winners ) }
	wins := 0
	for _ , entry := range state.Log { if entry.Kind == "win" { wins++ } }
	if wins != 2 { t.Errorf( "%d wins logged" , wins ) }
}

// ---------------------------------------------------------------- works

func markedVertex( t *testing.T , state *State , mark string ) ( vertex int ) {
	t.Helper()
	return pickVertex( t , state , "marked "+mark , func( v int ) bool { return state.Board.Vertices[ v ].Mark == mark && state.Board.Vertices[ v ].Owner < 0 } )
}

// citiesFor puts count cities of seat on corners that are free.
func citiesFor( t *testing.T , state *State , seat int , count int ) ( vertices []int ) {
	t.Helper()
	for i := 0; i < count; i++ {
		vertex := pickVertex( t , state , "for a city" , func( v int ) bool { return state.Board.Vertices[ v ].Owner < 0 && state.Board.Vertices[ v ].Mark == "" && state.Board.clearSpot( v ) } )
		settle( state , seat , vertex , true )
		vertices = append( vertices , vertex )
	}
	return
}

// Each work asks something of the player before it may be claimed (S-9.5).
func TestWorksClaimRequirements( t *testing.T ) {
	type need struct {
		id     string
		seats  int
		short  func( t *testing.T , state *State )
		enough func( t *testing.T , state *State )
	}
	harbored := func( state *State ) int {
		return pickVertex( t , state , "on a harbor" , func( v int ) bool { return state.Board.Vertices[ v ].Harbor >= 0 && state.Board.Vertices[ v ].Owner < 0 && state.Board.dry( v ) } )
	}
	cases := []need{
		{ "rampart" , 4 , func( t *testing.T , state *State ) { settle( state , 0 , markedVertex( t , state , MarkBarred ) , false ) } , func( t *testing.T , state *State ) { settle( state , 0 , markedVertex( t , state , MarkRampart ) , false ) } },
		{ "strait" , 4 , func( t *testing.T , state *State ) { settle( state , 0 , markedVertex( t , state , MarkRampart ) , false ) } , func( t *testing.T , state *State ) { settle( state , 0 , markedVertex( t , state , MarkStrait ) , false ) } },
		{ "column" , 4 , func( t *testing.T , state *State ) {
			settle( state , 0 , harbored( state ) , true )
			state.Players[ 0 ].RoadLength = LongestMin - 1
		} , func( t *testing.T , state *State ) { state.Players[ 0 ].RoadLength = LongestMin } },
		{ "stage" , 4 , func( t *testing.T , state *State ) { citiesFor( t , state , 0 , 1 ) } , func( t *testing.T , state *State ) { citiesFor( t , state , 0 , 1 ) } },
		{ "keep" , 4 , func( t *testing.T , state *State ) {
			citiesFor( t , state , 0 , 1 )
			addDev( state , 0 , 1 , VictoryPoint , VictoryPoint , VictoryPoint )
		} , func( t *testing.T , state *State ) { addDev( state , 0 , 1 , VictoryPoint ) } },
		{ "beacon" , 5 , func( t *testing.T , state *State ) { settle( state , 0 , markedVertex( t , state , MarkStrait ) , false ) } , func( t *testing.T , state *State ) { settle( state , 0 , markedVertex( t , state , MarkBeacon ) , false ) } },
		{ "archive" , 5 , func( t *testing.T , state *State ) { citiesFor( t , state , 0 , 1 ) } , func( t *testing.T , state *State ) { citiesFor( t , state , 0 , 1 ) } },
	}
	for _ , c := range cases {
		state , rng := seaMain( "works" , c.seats , 1 )
		work , found := state.work( c.id )
		if !found { t.Fatalf( "%s: not among the works of %d seats" , c.id , c.seats ) }
		if work.Cost.Total() != 5 || !work.Cost.valid() { t.Errorf( "%s: costs %v" , c.id , work.Cost ) }
		refused( t , state , rng , 0 , Action{ Type: ActClaimWork , Work: c.id } )
		c.short( t , state )
		if state.claimable( 0 , work ) { t.Errorf( "%s: claimable one short" , c.id ) }
		refused( t , state , rng , 0 , Action{ Type: ActClaimWork , Work: c.id } )
		c.enough( t , state )
		viewAgrees( t , state , 0 , c.id , map[ string ]int{} )
		legal := state.ViewFor( 0 ).Legal
		listed := false
		for _ , id := range legal.Works { if id == c.id { listed = true } }
		if !listed { t.Errorf( "%s: not offered when claimable: %v" , c.id , legal.Works ) }
		apply( t , state , rng , 0 , Action{ Type: ActClaimWork , Work: c.id } )
		if state.Players[ 0 ].Work != c.id || state.Players[ 0 ].WorkLevel != 0 { t.Errorf( "%s: work %q level %d" , c.id , state.Players[ 0 ].Work , state.Players[ 0 ].WorkLevel ) }
	}
	// The big table's works are not on a small one.
	state , rng := seaMain( "works" , 4 , 1 )
	for _ , id := range []string{ "beacon" , "archive" } {
		if _ , found := state.work( id ); found { t.Errorf( "%s is a work of four seats" , id ) }
		refused( t , state , rng , 0 , Action{ Type: ActClaimWork , Work: id } )
	}
	if _ , found := state.work( "" ); found { t.Error( "a work with no name" ) }
}

// A player takes on one work, and nobody takes one that is taken (S-9.5).
func TestWorksOneEachAndNotTaken( t *testing.T ) {
	state , rng := seaMain( "works" , 4 , 1 )
	// Seat 0 meets two requirements, seat 1 the same two.
	for seat := 0; seat < 2; seat++ {
		settle( state , seat , markedVertex( t , state , MarkRampart ) , false )
		citiesFor( t , state , seat , 2 )
	}
	apply( t , state , rng , 0 , Action{ Type: ActClaimWork , Work: "stage" } )
	// Already has one: no second.
	refused( t , state , rng , 0 , Action{ Type: ActClaimWork , Work: "rampart" } )
	if legal := state.ViewFor( 0 ).Legal; len( legal.Works ) != 0 { t.Errorf( "offered %v to a seat with a work" , legal.Works ) }
	// Taken by seat 0: not seat 1's.
	state.Actor = 1
	refused( t , state , rng , 1 , Action{ Type: ActClaimWork , Work: "stage" } )
	for _ , id := range state.ViewFor( 1 ).Legal.Works {
		if id == "stage" { t.Error( "a taken work is offered" ) }
	}
	apply( t , state , rng , 1 , Action{ Type: ActClaimWork , Work: "rampart" } )
	if state.Players[ 1 ].Work != "rampart" { t.Errorf( "seat 1 has %q" , state.Players[ 1 ].Work ) }
	for _ , view := range state.ViewFor( 2 ).Works {
		want := map[ string ]int{ "stage": 0 , "rampart": 1 }
		if owner , taken := want[ view.ID ]; ( view.Owner == owner ) != taken && view.Owner >= 0 { t.Errorf( "%s is shown as seat %d's" , view.ID , view.Owner ) }
	}
}

// Every level costs the work's price, and four of them finish it and win
// (S-9.5, S-2.3).
func TestWorksLevelsCostAndFinish( t *testing.T ) {
	state , rng := seaMain( "works" , 4 , 1 )
	refused( t , state , rng , 0 , Action{ Type: ActBuildWork } )
	work , _ := state.work( "column" )
	state.Players[ 0 ].Work = work.ID
	for level := 1; level <= WorkLevels; level++ {
		short := work.Cost
		short[ Ore ]--
		give( state , 0 , short )
		refused( t , state , rng , 0 , Action{ Type: ActBuildWork } )
		give( state , 0 , one( Ore , 1 ) )
		if level == WorkLevels { if legal := state.ViewFor( 0 ).Legal; !legal.CanWork { t.Error( "the view will not let a seat with the cards build" ) } }
		apply( t , state , rng , 0 , Action{ Type: ActBuildWork } )
		if state.Players[ 0 ].WorkLevel != level || state.Players[ 0 ].Hand.Total() != 0 || state.Bank != ( Res{ 19 , 19 , 19 , 19 , 19 } ) { t.Fatalf( "level %d: hand %v, bank %v" , state.Players[ 0 ].WorkLevel , state.Players[ 0 ].Hand , state.Bank ) }
		if ( state.Phase == PhaseFinished ) != ( level == WorkLevels ) { t.Fatalf( "level %d: phase %s" , level , state.Phase ) }
	}
	if state.Winner != 0 || state.Points( 0 , true ) >= state.Rules().WinPoints { t.Errorf( "winner %d with %d points" , state.Winner , state.Points( 0 , true ) ) }
}

// Ten points win only with a work level strictly above every rival's
// (S-9.5).
func TestWorksPointsNeedAHigherLevel( t *testing.T ) {
	state , rng := seaMain( "works" , 4 , 1 )
	for i := 0; i < 10; i++ { addDev( state , 0 , 1 , VictoryPoint ) }
	if state.Points( 0 , true ) < state.Rules().WinPoints { t.Fatal( "too few points" ) }
	trade := func() {
		t.Helper()
		give( state , 0 , one( Wood , 4 ) )
		apply( t , state , rng , 0 , Action{ Type: ActBankTrade , Give: one( Wood , 4 ) , Want: one( Brick , 1 ) } )
	}
	// No work at all.
	trade()
	if state.Phase == PhaseFinished { t.Fatal( "ten points won with no work" ) }
	// A rival at level 1; level 1 is not above it.
	state.Players[ 1 ].Work , state.Players[ 1 ].WorkLevel = "stage" , 1
	state.Players[ 0 ].Work = "rampart"
	work , _ := state.work( "rampart" )
	give( state , 0 , work.Cost )
	apply( t , state , rng , 0 , Action{ Type: ActBuildWork } )
	if state.Phase == PhaseFinished { t.Fatal( "ten points won with a level equal to a rival's" ) }
	give( state , 0 , work.Cost )
	apply( t , state , rng , 0 , Action{ Type: ActBuildWork } )
	if state.Phase != PhaseFinished || state.Winner != 0 { t.Errorf( "phase %s, winner %d at level %d" , state.Phase , state.Winner , state.Players[ 0 ].WorkLevel ) }

	// Level 1 above rivals with none wins on points.
	state , rng = seaMain( "works" , 4 , 1 )
	for i := 0; i < 10; i++ { addDev( state , 0 , 1 , VictoryPoint ) }
	state.Players[ 0 ].Work = "rampart"
	give( state , 0 , work.Cost )
	apply( t , state , rng , 0 , Action{ Type: ActBuildWork } )
	if state.Phase != PhaseFinished || state.Winner != 0 { t.Errorf( "phase %s, winner %d at level 1 with ten points" , state.Phase , state.Winner ) }
	// Fewer points do not win at any level below the top.
	state , rng = seaMain( "works" , 4 , 1 )
	state.Players[ 0 ].Work = "rampart"
	give( state , 0 , work.Cost )
	apply( t , state , rng , 0 , Action{ Type: ActBuildWork } )
	if state.Phase == PhaseFinished { t.Error( "a work level alone won" ) }
}

// Corners the map marks cannot be a starting settlement, but may be settled
// later (S-9.5).
func TestWorksMarkedCornersBarredInSetupOnly( t *testing.T ) {
	state := seaGame( "works" , 4 , 1 )
	rng := rand.New( rand.NewPCG( 1 , 5 ) )
	marked := []int{}
	for v , vertex := range state.Board.Vertices {
		if vertex.Mark != "" { marked = append( marked , v ) }
	}
	if len( marked ) == 0 { t.Fatal( "no marked corners" ) }
	spots := state.settlementSpots( state.Actor , true )
	for _ , v := range marked {
		if !state.Board.dry( v ) { t.Fatalf( "marked corner %d is not on land" , v ) }
		if state.settleable( 0 , v , true ) || has( spots , v ) { t.Errorf( "a %s corner is open in setup" , state.Board.Vertices[ v ].Mark ) }
		if !state.settleable( 0 , v , false ) { t.Errorf( "a %s corner is shut after setup" , state.Board.Vertices[ v ].Mark ) }
	}
	refused( t , state , rng , state.Actor , Action{ Type: ActBuildSettlement , Vertex: marked[ 0 ] } )
	// After setup the same corner takes a settlement beside a road.
	game , rng := seaMain( "works" , 4 , 1 )
	road( game , 0 , edgeAt( game , marked[ 0 ] , func( e int ) bool { return game.Board.Edges[ e ].Owner < 0 } ) )
	give( game , 0 , CostSettlement )
	apply( t , game , rng , 0 , Action{ Type: ActBuildSettlement , Vertex: marked[ 0 ] } )
}

// ---------------------------------------------------------------- corsairs

// sail carries seat's line on by count ships, or to the stronghold when count
// is negative, with the ships put straight on the board.
func sail( state *State , seat int , count int ) {
	player := &state.Players[ seat ]
	for count != 0 {
		next := state.lineNext( seat )
		if len( next ) == 0 { return }
		state.Board.Edges[ next[ 0 ] ].Owner , state.Board.Edges[ next[ 0 ] ].Kind = seat , KindShip
		player.Line = append( player.Line , next[ 0 ] )
		player.Ships--
		count--
	}
}

// arm makes the first count ships of seat's line warships.
func arm( state *State , seat int , count int ) {
	for _ , edge := range state.Players[ seat ].Line {
		if count == 0 { return }
		state.Board.Edges[ edge ].War = true
		count--
	}
}

// raidTable is a corsairs game with seat 0 on turn about to roll a pair of m,
// which sails the fleet on to its m-th hex, where seat 1 has a building (a
// city and cities - 1 more, or a settlement for none) and six cards in hand.
func raidTable( t *testing.T , m int , cities int ) ( state *State , rng *rand.Rand ) {
	t.Helper()
	state , rng = seaMain( "corsairs" , 3 , 1 )
	board := &state.Board
	state.Phase , state.Rolled = PhaseRoll , false
	hex := board.Loop[ ( board.LoopAt + m ) % len( board.Loop ) ]
	vertex := pickVertex( t , state , "on the hex the fleet stops at" , func( v int ) bool { return has( board.Vertices[ v ].Hexes , hex ) && board.Vertices[ v ].Owner < 0 } )
	settle( state , 1 , vertex , cities > 0 )
	for i := 1; i < cities; i++ { citiesFor( t , state , 1 , 1 ) }
	// Nothing pays on the roll, and other homes beside the hex have no cards to lose.
	for i := range board.Hexes { board.Hexes[ i ].Number = 0 }
	give( state , 1 , Res{ 2 , 2 , 2 , 0 , 0 } )
	rng = rngDice( t , func( a int , b int ) bool { return a == m && b == m } )
	return
}

// The fleet sails on by the smaller die as soon as the dice are rolled, before
// anything is paid, round the course and past its end (S-9.4).
func TestCorsairFleetSailsBySmallerDie( t *testing.T ) {
	for _ , c := range []struct{ at , a , b , want int }{ { 0 , 2 , 4 , 2 } , { 0 , 6 , 5 , 5 } , { 12 , 3 , 5 , 1 } , { 13 , 1 , 1 , 0 } } {
		state , _ := seaMain( "corsairs" , 3 , 1 )
		board := &state.Board
		state.Phase , state.Rolled = PhaseRoll , false
		board.LoopAt = c.at
		board.Pirate = board.Loop[ c.at ]
		rng := rngDice( t , func( a int , b int ) bool { return a == c.a && b == c.b } )
		apply( t , state , rng , 0 , Action{ Type: ActRoll } )
		if board.LoopAt != c.want || board.Pirate != board.Loop[ c.want ] { t.Errorf( "from %d with %d and %d: stopped at %d, hex %d" , c.at , c.a , c.b , board.LoopAt , board.Pirate ) }
		if entry := lastLog( state , "fleet" ); entry == nil || entry.Args[ "strength" ] != min( c.a , c.b ) { t.Errorf( "log %+v" , entry ) }
	}
	// The raid comes before the payout, so cards just paid are safe.
	state , rng := raidTable( t , 2 , 0 )
	board := &state.Board
	hex := board.Loop[ 2 ]
	var land int
	vertex := pickVertex( t , state , "beside the hex and a hex that pays" , func( v int ) bool {
		if !has( board.Vertices[ v ].Hexes , hex ) || board.Vertices[ v ].Owner >= 0 { return false }
		for _ , index := range board.Vertices[ v ].Hexes {
			if _ , pays := terrainResource[ board.Hexes[ index ].Terrain ]; pays { land = index }
		}
		return land > 0 && board.Hexes[ land ].Region > 0
	} )
	for i := range board.Hexes { board.Hexes[ i ].Number = 0 }
	board.Hexes[ land ].Number = 4
	settle( state , 2 , vertex , false )
	state.Players[ 2 ].Hand = Res{}
	apply( t , state , rng , 0 , Action{ Type: ActRoll } )
	kinds := logKinds( state )
	index := func( kind string ) int {
		for i := len( kinds ) - 1; i >= 0; i-- { if kinds[ i ] == kind { return i } }
		return -1
	}
	if index( "fleet" ) < 0 || index( "raid" ) < 0 || index( "produce" ) < 0 || !( index( "roll" ) < index( "fleet" ) && index( "fleet" ) < index( "raid" ) && index( "raid" ) < index( "produce" ) ) { t.Errorf( "log %v" , kinds ) }
	if state.Players[ 2 ].Hand.Total() == 0 { t.Error( "the raid took what was paid after it" ) }

	// Where there is a haven (five or six seats) the fleet does no raiding.
	state , _ = seaMain( "corsairs" , 5 , 1 )
	board = &state.Board
	if board.Haven < 0 { t.Fatal( "no haven with five seats" ) }
	state.Phase , state.Rolled = PhaseRoll , false
	board.LoopAt = 0
	for i , hex := range board.Loop {
		if hex == board.Haven { board.LoopAt = ( i + len( board.Loop ) - 3 ) % len( board.Loop ) }
	}
	board.Pirate = board.Loop[ board.LoopAt ]
	for _ , vertex := range board.Hexes[ board.Haven ].Vertices { if board.Vertices[ vertex ].Owner < 0 { settle( state , 1 , vertex , false ) ; break } }
	apply( t , state , rngDice( t , func( a int , b int ) bool { return a == 3 && b == 3 } ) , 0 , Action{ Type: ActRoll } )
	if board.Pirate != board.Haven || lastLog( state , "raid" ) != nil { t.Errorf( "pirate on %d, raid %v" , board.Pirate , lastLog( state , "raid" ) ) }
}

// A raid compares the owner's warships with the smaller die: fewer, and they
// lose a card and one more for each city; more, and they win a gold pick; the
// same, and nothing happens (S-9.4).
func TestCorsairRaids( t *testing.T ) {
	for _ , cities := range []int{ 0 , 2 } {
		state , rng := raidTable( t , 3 , cities )
		before := state.Players[ 1 ].Hand.Total()
		bank := state.Bank.Total()
		apply( t , state , rng , 0 , Action{ Type: ActRoll } )
		wantLost := 1 + cities
		if lost := before - state.Players[ 1 ].Hand.Total(); lost != wantLost || state.Bank.Total() != bank + wantLost { t.Errorf( "%d cities: lost %d cards, bank %v" , cities , lost , state.Bank ) }
		entry := lastLog( state , "raid" )
		if entry == nil || entry.Args[ "result" ] != "lost" || entry.Seat != 1 || len( entry.Only ) != 1 || entry.Only[ 0 ] != 1 { t.Fatalf( "log %+v" , entry ) }
		if LogFor( state.Log , 0 )[ len( state.Log ) - 1 ].Private != nil && lastLog( state , "raid" ).Seat == 1 { t.Error( "a rival sees what was lost" ) }
		if state.Phase != PhaseMain { t.Errorf( "phase %s" , state.Phase ) }
	}
	// Nothing in hand, nothing to lose.
	state , rng := raidTable( t , 3 , 1 )
	state.Players[ 1 ].Hand = Res{}
	apply( t , state , rng , 0 , Action{ Type: ActRoll } )
	if state.Players[ 1 ].Hand.Total() != 0 || state.Phase != PhaseMain { t.Errorf( "hand %v, phase %s" , state.Players[ 1 ].Hand , state.Phase ) }

	// More warships than the die: a gold pick, taken before the roll goes on.
	state , rng = raidTable( t , 2 , 0 )
	sail( state , 1 , 3 )
	arm( state , 1 , 3 )
	before := state.Players[ 1 ].Hand.Total()
	apply( t , state , rng , 0 , Action{ Type: ActRoll } )
	if state.Phase != PhaseChoice || next( state ) != StepResolve || owedGold( state , 1 ) != 1 || state.Players[ 1 ].Hand.Total() != before { t.Fatalf( "phase %s back to %q, gold %d" , state.Phase , next( state ) , owedGold( state , 1 ) ) }
	apply( t , state , rng , 1 , Action{ Type: ActChoose , Want: one( Ore , 1 ) } )
	if state.Phase != PhaseMain || state.Players[ 1 ].Hand[ Ore ] != 1 { t.Errorf( "phase %s, hand %v" , state.Phase , state.Players[ 1 ].Hand ) }
	if entry := lastLog( state , "raid" ); entry == nil || entry.Args[ "result" ] != "won" { t.Errorf( "log %+v" , entry ) }

	// As many as the die: nothing.
	state , rng = raidTable( t , 2 , 0 )
	sail( state , 1 , 3 )
	arm( state , 1 , 2 )
	before = state.Players[ 1 ].Hand.Total()
	apply( t , state , rng , 0 , Action{ Type: ActRoll } )
	if state.Phase != PhaseMain || owedGold( state , 1 ) != 0 || state.Players[ 1 ].Hand.Total() != before { t.Errorf( "phase %s, gold %d, hand %v" , state.Phase , owedGold( state , 1 ) , state.Players[ 1 ].Hand ) }
	if entry := lastLog( state , "raid" ); entry == nil || entry.Args[ "result" ] != "even" { t.Errorf( "log %+v" , entry ) }
}

// A seven robs any player, since the bandit is not in play (S-9.4).
func TestCorsairSevenRobsAnyPlayer( t *testing.T ) {
	state , _ := seaMain( "corsairs" , 3 , 1 )
	state.Phase , state.Rolled = PhaseRoll , false
	for seat := 1; seat <= 2; seat++ { give( state , seat , Res{ 2 , 2 , 2 , 0 , 0 } ) }
	rng := rngDice( t , func( a int , b int ) bool { return a + b == 7 } )
	apply( t , state , rng , 0 , Action{ Type: ActRoll } )
	if state.Phase != PhaseSteal || state.StealBy != StealAny || len( state.StealFrom ) != 2 { t.Fatalf( "phase %s by %s, may rob %v" , state.Phase , state.StealBy , state.StealFrom ) }
	if legal := state.ViewFor( 0 ).Legal; len( legal.Robber ) != 0 || len( legal.Steal ) != 2 { t.Errorf( "legal bandit %v, steal %v" , legal.Robber , legal.Steal ) }
	refused( t , state , rng , 0 , Action{ Type: ActSteal , Target: 0 } )
	hand := state.Players[ 2 ].Hand.Total()
	apply( t , state , rng , 0 , Action{ Type: ActSteal , Target: 2 } )
	if state.Players[ 0 ].Hand.Total() != 1 || state.Players[ 2 ].Hand.Total() != hand - 1 || state.Phase != PhaseMain { t.Errorf( "hands %v, phase %s" , state.Players , state.Phase ) }
}

// A knight arms the line's first unarmed ship in place of its usual use, and
// cannot be played with none to arm (S-9.4).
func TestCorsairKnightsArmTheLine( t *testing.T ) {
	state , rng := seaMain( "corsairs" , 3 , 1 )
	sail( state , 0 , 2 )
	line := state.Players[ 0 ].Line
	if len( line ) != 3 { t.Fatalf( "line %v" , line ) }
	addDev( state , 0 , 1 , Knight , Knight , Knight , Knight )
	// The second ship is armed already: the knight takes the first.
	state.Board.Edges[ line[ 1 ] ].War = true
	for step , want := range []int{ line[ 0 ] , line[ 2 ] } {
		state.DevPlayed = false
		if kinds := state.ViewFor( 0 ).Legal.Playable; len( kinds ) != 1 || kinds[ 0 ] != Knight { t.Fatalf( "step %d: playable %v" , step , kinds ) }
		apply( t , state , rng , 0 , Action{ Type: ActPlayCard , Card: Knight } )
		if !state.Board.Edges[ want ].War || state.Phase != PhaseMain || state.Players[ 0 ].Knights != 0 || state.LargestArmy != -1 { t.Errorf( "step %d: edge %d armed %v, phase %s, knights %d" , step , want , state.Board.Edges[ want ].War , state.Phase , state.Players[ 0 ].Knights ) }
		if entry := lastLog( state , "warship" ); entry == nil || entry.Args[ "edge" ] != want { t.Errorf( "step %d: log %+v" , step , entry ) }
	}
	if state.warships( 0 ) != 3 { t.Errorf( "%d warships" , state.warships( 0 ) ) }
	// All armed: no knight can be played.
	state.DevPlayed = false
	if kinds := state.ViewFor( 0 ).Legal.Playable; len( kinds ) != 0 { t.Errorf( "playable %v with every ship armed" , kinds ) }
	refused( t , state , rng , 0 , Action{ Type: ActPlayCard , Card: Knight } )
	if len( state.Players[ 0 ].Dev ) != 2 { t.Errorf( "%d cards left" , len( state.Players[ 0 ].Dev ) ) }
	// A card that is not a knight is not affected.
	addDev( state , 0 , 1 , Monopoly )
	if kinds := state.ViewFor( 0 ).Legal.Playable; len( kinds ) != 1 || kinds[ 0 ] != Monopoly { t.Errorf( "playable %v" , kinds ) }
}

// The line is sailed only along a shortest way to the player's own stronghold,
// past its landing, and its ships do not move (S-9.4).
func TestCorsairLineFollowsTheWay( t *testing.T ) {
	state , rng := seaMain( "corsairs" , 3 , 1 )
	board := &state.Board
	give( state , 0 , Res{ 10 , 0 , 10 , 0 , 0 } )
	// An edge at the tip off every shortest way, at sea, away from the main island.
	off := func() ( edge int ) {
		tip , _ := state.lineTip( 0 )
		return edgeAt( state , tip , func( e int ) bool {
			if board.Edges[ e ].Owner >= 0 || !board.seaSide( e ) || has( state.lineNext( 0 ) , e ) { return false }
			for _ , hex := range board.Edges[ e ].Hexes { if board.Hexes[ hex ].Region == 1 { return false } }
			return true
		} )
	}
	tried := false
	for step := 0; step < 14 && len( state.lineNext( 0 ) ) > 0; step++ {
		if edge := off(); edge >= 0 {
			refused( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: edge } )
			tried = true
		}
		next := state.lineNext( 0 )
		length := len( state.Players[ 0 ].Line )
		apply( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: next[ len( next ) - 1 ] } )
		if len( state.Players[ 0 ].Line ) != length + 1 { t.Fatalf( "step %d: the ship did not join the line" , step ) }
		state.ShipsBuilt = nil
		// The line's ships stay where they are, the last one too.
		for _ , edge := range state.Players[ 0 ].Line {
			if state.movable( 0 , edge ) { t.Fatalf( "step %d: line ship %d can move" , step , edge ) }
		}
	}
	if !tried { t.Error( "no edge off the shortest way was ever beside the tip" ) }
	if !state.reached( 0 ) || len( state.lineNext( 0 ) ) != 0 { t.Fatalf( "the line did not reach the stronghold" ) }
	// Past the stronghold nothing at sea goes on.
	if edge := off(); edge >= 0 { refused( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: edge } ) }
	tip , _ := state.lineTip( 0 )
	if tip != state.stronghold( 0 ).Vertex { t.Errorf( "the line ends at %d, the stronghold is %d" , tip , state.stronghold( 0 ).Vertex ) }
	// Along the main island a ship is free to go, and is not part of the line.
	state.ShipsBuilt = nil
	house := pickVertex( t , state , "on the main island coast" , func( v int ) bool {
		return board.Vertices[ v ].Owner < 0 && has( board.regions( v ) , 1 ) && edgeAt( state , v , func( e int ) bool { return state.shipSpot( 0 , e , v ) && board.seaSide( e ) } ) >= 0 && board.clearSpot( v )
	} )
	settle( state , 0 , house , false )
	coast := edgeAt( state , house , func( e int ) bool { return state.shipSpot( 0 , e , -1 ) } )
	if coast < 0 { t.Fatal( "no coast to sail along" ) }
	length := len( state.Players[ 0 ].Line )
	apply( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: coast } )
	if len( state.Players[ 0 ].Line ) != length { t.Error( "a ship along the coast joined the line" ) }
	// The way to another seat's stronghold is not ours.
	other := state.stronghold( 1 )
	if len( state.lineNext( 0 ) ) != 0 || other.Seat != 1 { t.Errorf( "the line goes on to %v" , state.lineNext( 0 ) ) }
}

// The landing may be settled only once the line has sailed past it, and only
// by its own seat (S-9.4).
func TestCorsairLandingSettledOnceReached( t *testing.T ) {
	state , rng := seaMain( "corsairs" , 3 , 1 )
	board := &state.Board
	landing := state.stronghold( 0 ).Landing
	give( state , 0 , CostSettlement )
	// Joined by a piece of ours, but not reached by the line.
	edge := edgeAt( state , landing , func( e int ) bool { return board.Edges[ e ].Owner < 0 && !has( state.lineNext( 0 ) , e ) } )
	if edge < 0 { edge = edgeAt( state , landing , func( e int ) bool { return board.Edges[ e ].Owner < 0 } ) }
	board.Edges[ edge ].lay( 0 , KindShip )
	if _ , landed := state.lineTip( 0 ); landed { t.Fatal( "landed before sailing" ) }
	if state.settlementSpot( 0 , landing , false ) { t.Error( "the landing may be settled before the line gets there" ) }
	refused( t , state , rng , 0 , Action{ Type: ActBuildSettlement , Vertex: landing } )
	board.Edges[ edge ].lift()
	// Sailing on until the line has called there.
	for landed := false; !landed && len( state.lineNext( 0 ) ) > 0; _ , landed = state.lineTip( 0 ) { sail( state , 0 , 1 ) }
	if _ , landed := state.lineTip( 0 ); !landed { t.Fatal( "the line never reached the landing" ) }
	if state.settleable( 1 , landing , false ) { t.Error( "a rival may settle another seat's landing" ) }
	if state.settleable( 0 , landing , true ) { t.Error( "the landing may be settled in setup" ) }
	// Nowhere else on the isles: not even the stronghold before it is won.
	if state.settleable( 0 , state.stronghold( 0 ).Vertex , false ) { t.Error( "the stronghold may be settled before it is won" ) }
	apply( t , state , rng , 0 , Action{ Type: ActBuildSettlement , Vertex: landing } )
	if board.Vertices[ landing ].Owner != 0 { t.Error( "the settlement is not at the landing" ) }
}

// assaultTable is a game where seat 0's line has reached its stronghold with
// warships of its first three ships.
func assaultTable( t *testing.T ) ( state *State , rng *rand.Rand ) {
	t.Helper()
	state , rng = seaMain( "corsairs" , 3 , 1 )
	sail( state , 0 , -1 )
	if !state.reached( 0 ) { t.Fatal( "the line has not reached" ) }
	arm( state , 0 , 3 )
	return
}

// The attack at the end of the turn: more warships than the die removes a
// lair, the same sinks one ship, fewer sinks two; sunk ships go back to the
// player (S-9.4).
func TestCorsairAssaults( t *testing.T ) {
	for _ , c := range []struct{ die int ; result string ; lairs int ; sunk int }{
		{ 1 , "won" , 2 , 0 } , { 2 , "won" , 2 , 0 } , { 3 , "even" , 3 , 1 } , { 4 , "lost" , 3 , 2 } , { 6 , "lost" , 3 , 2 } ,
	} {
		state , _ := assaultTable( t )
		line := append( []int{} , state.Players[ 0 ].Line... )
		ships := state.Players[ 0 ].Ships
		apply( t , state , rngDie( t , c.die ) , 0 , Action{ Type: ActEndTurn } )
		if entry := lastLog( state , "assault" ); entry == nil || entry.Args[ "result" ] != c.result || entry.Args[ "strength" ] != c.die || entry.Args[ "warships" ] != 3 { t.Fatalf( "die %d: log %+v" , c.die , entry ) }
		if state.stronghold( 0 ).Lairs != c.lairs { t.Errorf( "die %d: %d lairs" , c.die , state.stronghold( 0 ).Lairs ) }
		if len( state.Players[ 0 ].Line ) != len( line ) - c.sunk || state.Players[ 0 ].Ships != ships + c.sunk { t.Errorf( "die %d: line %d, ships %d" , c.die , len( state.Players[ 0 ].Line ) , state.Players[ 0 ].Ships ) }
		for i , edge := range line {
			sunk := i >= len( line ) - c.sunk
			if ( state.Board.Edges[ edge ].Owner < 0 ) != sunk || ( sunk && ( state.Board.Edges[ edge ].ship() || state.Board.Edges[ edge ].War ) ) { t.Errorf( "die %d: ship %d of the line is %+v" , c.die , i , state.Board.Edges[ edge ] ) }
		}
		if state.Phase != PhaseRoll || state.Turn != 1 { t.Errorf( "die %d: phase %s, turn %d" , c.die , state.Phase , state.Turn ) }
		if c.sunk > 0 && state.reached( 0 ) { t.Errorf( "die %d: the line still touches the stronghold" , c.die ) }
	}
	// It is compulsory with no warships, and only once the line reaches.
	state , _ := assaultTable( t )
	for _ , edge := range state.Players[ 0 ].Line { state.Board.Edges[ edge ].War = false }
	apply( t , state , rngDie( t , 1 ) , 0 , Action{ Type: ActEndTurn } )
	if entry := lastLog( state , "assault" ); entry == nil || entry.Args[ "result" ] != "lost" { t.Errorf( "log %+v with no warships" , entry ) }
	state , _ = seaMain( "corsairs" , 3 , 1 )
	apply( t , state , rngDie( t , 1 ) , 0 , Action{ Type: ActEndTurn } )
	if lastLog( state , "assault" ) != nil { t.Error( "an assault with the line short of the stronghold" ) }
}

// The last lair taken makes the stronghold the seat's own building, and the
// last stronghold taken removes the pirate fleet (S-9.4).
func TestCorsairCapture( t *testing.T ) {
	state , _ := assaultTable( t )
	hold := state.stronghold( 0 )
	hold.Lairs = 1
	before := state.Points( 0 , false )
	apply( t , state , rngDie( t , 1 ) , 0 , Action{ Type: ActEndTurn } )
	if hold.Lairs != 0 || state.Board.Vertices[ hold.Vertex ].Owner != 0 || state.Points( 0 , false ) != before + 1 { t.Errorf( "lairs %d, owner %d, points %d (were %d)" , hold.Lairs , state.Board.Vertices[ hold.Vertex ].Owner , state.Points( 0 , false ) , before ) }
	if state.Board.Pirate < 0 || lastLog( state , "fleet_gone" ) != nil { t.Error( "the fleet left with strongholds still held" ) }
	if lastLog( state , "stronghold" ) == nil { t.Error( "no log of the capture" ) }

	state , _ = assaultTable( t )
	for i := range state.Board.Strongholds { state.Board.Strongholds[ i ].Lairs = 0 }
	state.stronghold( 0 ).Lairs = 1
	apply( t , state , rngDie( t , 1 ) , 0 , Action{ Type: ActEndTurn } )
	if state.Board.Pirate != -1 || lastLog( state , "fleet_gone" ) == nil { t.Errorf( "the pirate is on hex %d" , state.Board.Pirate ) }
	// With the fleet gone the dice move nothing.
	state.Dice = [ 2 ]int{ 3 , 4 }
	at := state.Board.LoopAt
	corsairsRolled( state , rand.New( rand.NewPCG( 1 , 5 ) ) )
	if state.Board.LoopAt != at || state.Board.Pirate != -1 { t.Errorf( "the fleet moved to %d" , state.Board.LoopAt ) }
	// A seat that holds its stronghold attacks no more.
	state.Phase , state.Actor , state.Turn = PhaseMain , 0 , 0
	apply( t , state , rngDie( t , 6 ) , 0 , Action{ Type: ActEndTurn } )
	assaults := 0
	for _ , entry := range state.Log { if entry.Kind == "assault" { assaults++ } }
	if assaults != 1 { t.Errorf( "%d assaults logged" , assaults ) }
}

// Ten points win only with the player's own stronghold won back (S-9.4).
func TestCorsairTenPointsNeedTheStronghold( t *testing.T ) {
	state , rng := seaMain( "corsairs" , 3 , 1 )
	for i := 0; i < 10; i++ { addDev( state , 0 , 1 , VictoryPoint ) }
	apply( t , state , rng , 0 , Action{ Type: ActEndTurn } )
	if state.Phase == PhaseFinished || state.Points( 0 , true ) < 10 { t.Errorf( "phase %s with %d points and the stronghold lost" , state.Phase , state.Points( 0 , true ) ) }
	state , rng = seaMain( "corsairs" , 3 , 1 )
	for i := 0; i < 10; i++ { addDev( state , 0 , 1 , VictoryPoint ) }
	state.stronghold( 0 ).Lairs = 0
	apply( t , state , rng , 0 , Action{ Type: ActEndTurn } )
	if state.Phase != PhaseFinished || state.Winner != 0 { t.Errorf( "phase %s, winner %d with the stronghold won" , state.Phase , state.Winner ) }
	// The stronghold alone is not enough.
	state , rng = seaMain( "corsairs" , 3 , 1 )
	state.stronghold( 0 ).Lairs = 0
	apply( t , state , rng , 0 , Action{ Type: ActEndTurn } )
	if state.Phase == PhaseFinished { t.Error( "the stronghold won with too few points" ) }
}

// Every seat starts with a settlement at its home on the main island's west
// shore and the first ship of its line there, and one settlement waits for the
// stronghold (S-9.4, rules choice).
func TestCorsairHomesAndFirstShips( t *testing.T ) {
	for seats := 2; seats <= 6; seats++ {
		state := seaGame( "corsairs" , seats , 1 )
		for seat , player := range state.Players {
			hold := state.stronghold( seat )
			first := state.Board.Edges[ player.Line[ 0 ] ]
			if hold.Seat != seat || state.Board.Vertices[ hold.Home ].Owner != seat || !has( state.Board.regions( hold.Home ) , 1 ) { t.Errorf( "%d seats: seat %d home %+v" , seats , seat , hold ) }
			if len( player.Line ) != 1 || player.LineFrom != hold.Home || ( first.A != hold.Home && first.B != hold.Home ) || first.Owner != seat || !first.ship() { t.Errorf( "%d seats: seat %d line %v from %d" , seats , seat , player.Line , player.LineFrom ) }
			if player.Settlements != PiecesSettlements - 2 || player.Ships != PiecesShips - 1 || hold.Lairs != LairsEach { t.Errorf( "%d seats: seat %d has %d settlements, %d ships, %d lairs" , seats , seat , player.Settlements , player.Ships , hold.Lairs ) }
		}
	}
}

// The fleet is not the pirate: it keeps no ship off the hexes it passes
// (S-9.4, S-5.3).
func TestCorsairFleetBlocksNoShips( t *testing.T ) {
	state , _ := seaMain( "corsairs" , 3 , 1 )
	next := state.lineNext( 0 )
	edge := next[ 0 ]
	state.Board.Pirate = seaHexes( state , edge )[ 0 ]
	if state.pirateBlocks( edge ) || !state.shipSpot( 0 , edge , -1 ) { t.Error( "the fleet blocks the line's next ship" ) }
	if len( state.pirateSpots() ) != 0 { t.Errorf( "pirate spots %v" , state.pirateSpots() ) }
}

// On Open Sea the bandit and the pirate start off the board, and the harbors
// are laid by the map (S-9.6, rules choice).
func TestOpenSeaBlockersStartOffTheBoard( t *testing.T ) {
	state , rng := seaMain( "open" , 3 , 1 )
	board := &state.Board
	if board.Robber != -1 || board.Pirate != -1 { t.Errorf( "bandit %d, pirate %d" , board.Robber , board.Pirate ) }
	if len( board.Harbors ) != len( seaHarborKinds( 3 ) ) { t.Errorf( "%d harbors" , len( board.Harbors ) ) }
	for seat := 0; seat < 3; seat++ { give( state , seat , Res{ 1 , 1 , 1 , 0 , 0 } ) }
	// Neither blocks anything while off the board.
	for edge := range board.Edges {
		if board.seaSide( edge ) && state.pirateBlocks( edge ) { t.Fatalf( "edge %d blocked with no pirate" , edge ) }
	}
	state.Phase , state.Steps = PhaseRobber , []string{ PhaseMain }
	legal := state.ViewFor( 0 ).Legal
	if len( legal.Pirate ) == 0 || len( legal.Robber ) == 0 { t.Fatalf( "pirate spots %v, bandit spots %v" , legal.Pirate , legal.Robber ) }
	other := copyState( t , state )
	apply( t , other , rng , 0 , Action{ Type: ActMoveRobber , Hex: legal.Robber[ 0 ] } )
	if other.Board.Robber != legal.Robber[ 0 ] || other.Phase == PhaseRobber { t.Errorf( "bandit on %d, phase %s" , other.Board.Robber , other.Phase ) }
	apply( t , state , rng , 0 , Action{ Type: ActMovePirate , Hex: legal.Pirate[ 0 ] } )
	if state.Board.Pirate != legal.Pirate[ 0 ] || state.Phase == PhaseRobber { t.Errorf( "pirate on %d, phase %s" , state.Board.Pirate , state.Phase ) }
	// Once it is on the board it blocks.
	for edge := range board.Edges {
		if has( board.Edges[ edge ].Hexes , board.Pirate ) && !state.pirateBlocks( edge ) { t.Fatalf( "edge %d is not blocked by the pirate" , edge ) }
	}
}

// ---------------------------------------------------------------- the admin's hand

// ended is whether a forced turn is over and the next seat is to roll.
func ended( t *testing.T , state *State , label string ) {
	t.Helper()
	if state.Phase != PhaseRoll || state.Turn != 1 || state.Actor != 1 { t.Errorf( "%s: phase %s, turn %d, actor %d" , label , state.Phase , state.Turn , state.Actor ) }
	for seat , player := range state.Players {
		if owedGold( state , seat ) != 0 || player.Discard != 0 { t.Errorf( "%s: seat %d still owes gold %d, discard %d" , label , seat , owedGold( state , seat ) , player.Discard ) }
	}
}

// The admin's end of turn settles whatever sea phase is waiting (S-4.1, S-5,
// S-9.3).
func TestForceEndTurnFromSeaPhases( t *testing.T ) {
	for _ , sea := range SeaMaps {
		by := "Root"
		// Gold owed to two seats.
		state , rng := seaMain( sea , 3 , 1 )
		state.owe( 0 , ChoiceGold , 1 )
		state.owe( 1 , ChoiceGold , 2 )
		state.openChoices()
		if err := ForceEndTurn( state , rng , by ); err != nil { t.Errorf( "%s: gold: %v" , sea , err ) } else { ended( t , state , sea + " gold" ) }

		// The bandit or the pirate to move, or on a map with no bandit a robbery.
		state , rng = seaMain( sea , 3 , 1 )
		for seat := 1; seat < 3; seat++ { give( state , seat , Res{ 1 , 1 , 1 , 0 , 0 } ) }
		state.Phase , state.Steps = PhaseRobber , []string{ PhaseMain }
		if seaModes[ sea ].no_bandit {
			state.Phase = PhaseSteal
			state.StealBy , state.StealFrom = StealAny , []int{ 1 , 2 }
		}
		if err := ForceEndTurn( state , rng , by ); err != nil { t.Errorf( "%s: robber: %v" , sea , err ) } else { ended( t , state , sea + " robber" ) }

		// A setup placement owed: the settlement and its road, then the same
		// with a seat that has roads no more.
		for _ , spent := range []bool{ false , true } {
			state = seaGame( sea , 3 , 1 )
			rng = rand.New( rand.NewPCG( 1 , 5 ) )
			seat , index := state.Actor , state.SetupIndex
			if spent {
				apply( t , state , rng , seat , Action{ Type: ActBuildSettlement , Vertex: first( state.settlementSpots( seat , true ) ) } )
				state.Players[ seat ].Roads = 0
			}
			if err := ForceEndTurn( state , rng , by ); err != nil { t.Errorf( "%s: setup (no roads %v): %v" , sea , spent , err ) ; continue }
			if state.SetupIndex != index + 1 || state.Phase != PhaseSetupSettlement { t.Errorf( "%s: setup (no roads %v): index %d, phase %s" , sea , spent , state.SetupIndex , state.Phase ) }
			mine := 0
			for _ , edge := range state.Board.Edges {
				if edge.Owner == seat && ( !spent || edge.ship() ) { mine++ }
			}
			if mine == 0 && sea != "corsairs" { t.Errorf( "%s: setup (no roads %v): no road or ship placed" , sea , spent ) }
		}

		// The Road Building card with only ships to place.
		state , rng = seaMain( sea , 3 , 1 )
		board := &state.Board
		if sea == "corsairs" { continue }
		vertex := pickVertex( t , state , "with a sea edge" , func( v int ) bool { return board.dry( v ) && board.clearSpot( v ) && state.settleable( 0 , v , false ) && edgeAt( state , v , func( e int ) bool { return state.shipSpot( 0 , e , v ) } ) >= 0 } )
		settle( state , 0 , vertex , false )
		state.Players[ 0 ].Roads = 0
		state.Phase , state.Steps , state.FreeRoads = PhaseRoadBuilding , []string{ PhaseMain } , 2
		if len( state.shipSpots( 0 , -1 ) ) == 0 { t.Fatalf( "%s: no ship to place" , sea ) }
		if err := ForceEndTurn( state , rng , by ); err != nil { t.Errorf( "%s: road building: %v" , sea , err ) } else { ended( t , state , sea + " road building" ) }
		if state.Players[ 0 ].Ships > PiecesShips - 1 { t.Errorf( "%s: road building placed no ship" , sea ) }
	}

	// A robbery for cloth.
	state , rng , hex := weaverRobbery( t , true , 2 )
	apply( t , state , rng , 0 , Action{ Type: ActMovePirate , Hex: hex } )
	if state.Phase != PhaseSteal { t.Fatalf( "phase %s" , state.Phase ) }
	if err := ForceEndTurn( state , rng , "Root" ); err != nil { t.Fatalf( "steal: %v" , err ) }
	ended( t , state , "weavers steal" )
	if state.Players[ 0 ].Cloth != 1 || state.Players[ 1 ].Cloth != 1 { t.Errorf( "cloth %d and %d" , state.Players[ 0 ].Cloth , state.Players[ 1 ].Cloth ) }
}

// The admin may move the pirate onto a sea hex, nowhere else, and not on a map
// that has none; the bandit never goes to sea (S-5, S-9.4, S-9.5).
func TestAdminMovesPirate( t *testing.T ) {
	state , _ := seaMain( "archipelago" , 3 , 1 )
	sea := anotherSea( t , state )
	if sea == state.Board.Pirate { sea = pickHex( t , state , "of another sea" , func( i int ) bool { return state.Board.Hexes[ i ].Terrain == Sea && i != state.Board.Pirate } ) }
	version := state.Version
	if err := AdminEdit( state , Edit{ Seat: 0 , Pirate: &sea , By: "Root" } ); err != nil { t.Fatal( err ) }
	if state.Board.Pirate != sea || state.Version != version + 1 { t.Errorf( "pirate %d, version %d" , state.Board.Pirate , state.Version ) }
	if entry := lastLog( state , "admin_edit" ); entry == nil || entry.Args[ "pirate" ] != sea || entry.V != state.Version { t.Errorf( "log %+v" , entry ) }
	version = state.Version
	for name , hex := range map[ string ]int{
		"land": pickHex( t , state , "of land" , func( i int ) bool { return state.Board.Hexes[ i ].land() } ) ,
		"same": state.Board.Pirate , "negative": -1 , "past the end": len( state.Board.Hexes ) ,
	} {
		hex := hex
		if err := AdminEdit( state , Edit{ Seat: 0 , Pirate: &hex } ); err == nil || !IsRule( err ) { t.Errorf( "%s: %v" , name , err ) }
	}
	if state.Board.Pirate != sea || state.Version != version || len( state.Log ) == 0 || state.Log[ len( state.Log ) - 1 ].Kind != "admin_edit" { t.Errorf( "a refusal changed the game: pirate %d, version %d" , state.Board.Pirate , state.Version ) }
	// Nothing changes with a refused pirate and an allowed hand together.
	hand := Res{ 1 , 0 , 0 , 0 , 0 }
	land := pickHex( t , state , "of land" , func( i int ) bool { return state.Board.Hexes[ i ].land() } )
	if err := AdminEdit( state , Edit{ Seat: 0 , Pirate: &land , Hand: &hand } ); err == nil || state.Players[ 0 ].Hand.Total() != 0 { t.Errorf( "a refused edit still gave cards: %v" , err ) }

	// Fog is not sea.
	game , _ := seaMain( "mist" , 3 , 1 )
	fog := pickHex( t , game , "of fog" , func( i int ) bool { return game.Board.Hexes[ i ].Terrain == Fog } )
	if err := AdminEdit( game , Edit{ Seat: 0 , Pirate: &fog } ); err == nil { t.Error( "the pirate moved into the fog" ) }

	// No pirate on the base game, nor on a map that has none.
	base , _ := mainGame( 3 )
	water := 3
	if err := AdminEdit( base , Edit{ Seat: 0 , Pirate: &water } ); err == nil || !IsRule( err ) || base.Board.Pirate != -1 { t.Errorf( "base game: %v, pirate %d" , err , base.Board.Pirate ) }
	for _ , sea := range []string{ "works" , "corsairs" } {
		game , _ = seaMain( sea , 3 , 1 )
		at := game.Board.Pirate
		hex := pickHex( t , game , "of sea" , func( i int ) bool { return game.Board.Hexes[ i ].Terrain == Sea && i != game.Board.Pirate } )
		if err := AdminEdit( game , Edit{ Seat: 0 , Pirate: &hex } ); err == nil || !IsRule( err ) || game.Board.Pirate != at { t.Errorf( "%s: %v, pirate %d" , sea , err , game.Board.Pirate ) }
	}

	// The bandit is refused at sea and on a bare shore, and allowed on land.
	for _ , sea := range []string{ "archipelago" , "castaways" , "corsairs" } {
		game , _ = seaMain( sea , 3 , 1 )
		water := pickHex( t , game , "of sea" , func( i int ) bool { return game.Board.Hexes[ i ].Terrain == Sea } )
		if err := AdminEdit( game , Edit{ Seat: 0 , Robber: &water } ); err == nil || !IsRule( err ) { t.Errorf( "%s: the bandit moved to sea: %v" , sea , err ) }
	}
	game , _ = seaMain( "archipelago" , 3 , 1 )
	land = pickHex( t , game , "of land" , func( i int ) bool { return game.Board.Hexes[ i ].land() && i != game.Board.Robber } )
	if err := AdminEdit( game , Edit{ Seat: 0 , Robber: &land } ); err != nil || game.Board.Robber != land { t.Errorf( "the bandit on land: %v" , err ) }
	game , _ = seaMain( "castaways" , 3 , 1 )
	bare := pickHex( t , game , "of bare land" , func( i int ) bool { return game.Board.Hexes[ i ].land() && game.Board.Hexes[ i ].Number == 0 } )
	if err := AdminEdit( game , Edit{ Seat: 0 , Robber: &bare } ); err == nil { t.Error( "the bandit moved to a bare shore" ) }
	base , _ = mainGame( 3 )
	hex := calmHex( base )
	if err := AdminEdit( base , Edit{ Seat: 0 , Robber: &hex } ); err != nil { t.Errorf( "the bandit on the base game: %v" , err ) }
}

// ---------------------------------------------------------------- saved games

// botsMove plays moves for bots, up to limit of them or to the end, and says
// whether the game is over.
func botsMove( t *testing.T , state *State , rng *rand.Rand , limit int ) ( done bool ) {
	t.Helper()
	bots := make( []bool , len( state.Players ) )
	for i := range bots { bots[ i ] = true }
	for moves := 0; moves < limit; moves++ {
		if state.Phase == PhaseFinished { return true }
		seat , action , ok := BotNext( state , bots )
		if !ok { t.Fatalf( "nobody has a move in phase %s" , state.Phase ) }
		if err := Apply( state , rng , seat , action ); err != nil { t.Fatalf( "turn %d: seat %d was refused %+v in %s: %v" , state.TurnNo , seat , action , state.Phase , err ) }
	}
	done = state.Phase == PhaseFinished
	return
}

func marshaled( t *testing.T , state *State ) ( body []byte ) {
	t.Helper()
	body , err := json.Marshal( state )
	if err != nil { t.Fatal( err ) }
	return
}

// stripSea is a state as a game saved before sea maps would have it: every
// field that only the sea maps use is gone from the JSON.
func stripSea( t *testing.T , state *State ) ( stripped *State ) {
	t.Helper()
	var tree map[ string ]any
	if err := json.Unmarshal( marshaled( t , state ) , &tree ); err != nil { t.Fatal( err ) }
	drop := func( node any , keys ...string ) {
		object := node.( map[ string ]any )
		for _ , key := range keys { delete( object , key ) }
	}
	drop( tree , "steal_by" , "after_gold" , "ships_built" , "ship_moved" , "fog_hexes" , "fog_numbers" , "gift_cards" , "cloth_stock" )
	drop( tree[ "options" ] , "sea" )
	board := tree[ "board" ].( map[ string ]any )
	drop( board , "pirate" , "start" , "gifts" , "villages" , "strongholds" , "loop" , "loop_at" , "haven" )
	for _ , node := range board[ "hexes" ].( []any ) { drop( node , "region" ) }
	for _ , node := range board[ "vertices" ].( []any ) { drop( node , "bonus" , "mark" ) }
	for _ , node := range board[ "edges" ].( []any ) { drop( node , "ship" , "war" ) }
	for _ , node := range tree[ "players" ].( []any ) {
		drop( node , "ships" , "gold" , "settled" , "finds" , "harbors" , "cloth" , "villages" , "work" , "work_level" , "line" , "line_from" )
	}
	body , err := json.Marshal( tree )
	if err != nil { t.Fatal( err ) }
	stripped = &State{}
	if err = json.Unmarshal( body , stripped ); err != nil { t.Fatal( err ) }
	return
}

// A base game saved with none of the sea fields plays on to a finish, and its
// view shows no pirate (the saved games from before sea maps).
func TestBaseGameWithoutSeaFieldsStillPlays( t *testing.T ) {
	for _ , seats := range []int{ 3 , 5 } {
		rng := rand.New( rand.NewPCG( 7 , 3 ) )
		state := New( rng , seatList( seats ) , Options{} )
		botsMove( t , state , rng , 120 )
		if state.Phase == PhaseFinished { t.Fatal( "the game ended before it could be saved" ) }
		old := stripSea( t , state )
		if old.Board.Pirate != 0 || old.mode() != nil { t.Fatalf( "pirate %d, mode %v" , old.Board.Pirate , old.mode() ) }
		// The old copy lacks only the pirate's -1 and what the last robbery
		// was by, which an old game did not note.
		old.Board.Pirate = -1
		same := copyState( t , state )
		same.StealBy = ""
		if !bytes.Equal( marshaled( t , old ) , marshaled( t , same ) ) { t.Error( "stripping the sea fields lost something else" ) }
		old = stripSea( t , state )
		for seat := -1; seat < seats; seat++ {
			view := old.ViewFor( seat )
			if view.Board.Pirate != -1 || view.Map != nil || view.Options.Sea != "" { t.Errorf( "seat %d: pirate %d, map %v" , seat , view.Board.Pirate , view.Map ) }
			if view.Legal != nil && ( len( view.Legal.Ships ) != 0 || len( view.Legal.ShipMoves ) != 0 || len( view.Legal.Pirate ) != 0 || view.Legal.Choice != nil ) { t.Errorf( "seat %d is offered sea moves %+v" , seat , view.Legal ) }
		}
		if !botsMove( t , old , rng , arenaMoveLimit ) { t.Errorf( "%d seats: the old game never finished" , seats ) }
		if old.Board.Pirate > 0 || old.Winner < 0 { t.Errorf( "%d seats: pirate %d, winner %d" , seats , old.Board.Pirate , old.Winner ) }
	}
}

// A sea game saved and loaded in the middle plays out the same as one that was
// never saved (the JSON round trip loses nothing).
func TestSeaGameSurvivesJSONRoundTrip( t *testing.T ) {
	for index , sea := range SeaMaps {
		t.Run( sea , func( t *testing.T ) {
			t.Parallel()
			seed := uint64( index + 1 )
			var finals [ 2 ][]byte
			for run := 0; run < 2; run++ {
				state := seaGame( sea , 3 , seed )
				rng := rand.New( rand.NewPCG( seed , 99 ) )
				if botsMove( t , state , rng , 100 ) { t.Skip( "the game ended inside 100 moves" ) }
				if run == 1 {
					saved := marshaled( t , state )
					state = copyState( t , state )
					if !bytes.Equal( marshaled( t , state ) , saved ) { t.Fatal( "the game differs after a round trip" ) }
					if err := seaSound( state ); err != nil { t.Fatal( err ) }
				}
				if !botsMove( t , state , rng , arenaMoveLimit ) { t.Fatalf( "run %d never finished" , run ) }
				finals[ run ] = marshaled( t , state )
			}
			if !bytes.Equal( finals[ 0 ] , finals[ 1 ] ) { t.Error( "the saved game ended differently from the one played straight through" ) }
		} )
	}
}

// ---------------------------------------------------------------- the views

// viewAgrees checks every spot the view offers seat is accepted by Apply on a
// copy, with the cards for it, and that some that are not offered are not.
func viewAgrees( t *testing.T , state *State , seat int , label string , tried map[ string ]int ) {
	t.Helper()
	legal := state.ViewFor( seat ).Legal
	if legal == nil { return }
	player := state.Players[ seat ]
	rich := Res{ 3 , 3 , 3 , 3 , 3 }
	try := func( what string , setup func( copied *State ) , action Action , actor int ) {
		t.Helper()
		tried[ what ]++
		copied := copyState( t , state )
		copied.Players[ seat ].Hand = copied.Players[ seat ].Hand.Plus( rich )
		if setup != nil { setup( copied ) }
		rng := rand.New( rand.NewPCG( 3 , 4 ) )
		if err := Apply( copied , rng , actor , action ); err != nil { t.Errorf( "%s: the view offers %s %+v but: %v" , label , what , action , err ) }
	}
	refuse := func( what string , action Action ) {
		t.Helper()
		tried[ "not " + what ]++
		copied := copyState( t , state )
		copied.Players[ seat ].Hand = copied.Players[ seat ].Hand.Plus( rich )
		if err := Apply( copied , rand.New( rand.NewPCG( 3 , 4 ) ) , seat , action ); err == nil { t.Errorf( "%s: %s %+v is accepted but not offered" , label , what , action ) }
	}
	ends := func( list []int ) ( picked []int ) {
		if len( list ) > 0 { picked = append( picked , list[ 0 ] ) }
		if len( list ) > 1 { picked = append( picked , list[ len( list ) - 1 ] ) }
		return
	}
	// A seat owed gold picks whoever's turn it is.
	if state.Phase == PhaseChoice && owedGold( state , seat ) > 0 {
		owed := owedGold( state , seat )
		if legal.Choice == nil || legal.Choice.Kind != ChoiceGold || legal.Choice.Count != owed { t.Errorf( "%s: the view shows %+v, %d are owed" , label , legal.Choice , owed ) }
		want , left := Res{} , owed
		for r := 0; r < NumResources && left > 0; r++ {
			take := min( state.Bank[ r ] , left )
			want[ r ] , left = take , left - take
		}
		try( "gold" , nil , Action{ Type: ActChoose , Want: want } , seat )
		return
	}
	if seat != state.Actor { return }
	building := state.Phase == PhaseMain || state.Phase == PhaseRoadBuilding || state.Phase == PhaseSetupRoad
	for _ , edge := range ends( legal.Ships ) { try( "a ship" , nil , Action{ Type: ActBuildShip , Edge: edge } , seat ) }
	for _ , edge := range ends( legal.Roads ) { try( "a road" , nil , Action{ Type: ActBuildRoad , Edge: edge } , seat ) }
	for _ , vertex := range ends( legal.Settlements ) {
		try( "a settlement" , nil , Action{ Type: ActBuildSettlement , Vertex: vertex } , seat )
	}
	for _ , vertex := range ends( legal.Cities ) { try( "a city" , nil , Action{ Type: ActBuildCity , Vertex: vertex } , seat ) }
	if building && state.Phase == PhaseMain {
		for _ , move := range ends2( legal.ShipMoves ) {
			for _ , to := range ends( move.To ) { try( "a ship move" , nil , Action{ Type: ActMoveShip , From: move.From , Edge: to } , seat ) }
		}
		taken := 0
		for edge := range state.Board.Edges {
			if taken < 2 && !has( legal.Ships , edge ) && state.Board.Edges[ edge ].Owner < 0 {
				refuse( "a ship" , Action{ Type: ActBuildShip , Edge: edge } )
				taken++
			}
		}
		for _ , harbor := range ends( legal.Harbors ) {
			try( "a harbor" , nil , Action{ Type: ActPlaceHarbor , Edge: harbor , Resource: harborName( player.Harbors[ 0 ] ) } , seat )
		}
		for _ , id := range legal.Works { try( "a work" , nil , Action{ Type: ActClaimWork , Work: id } , seat ) }
		if legal.CanWork { try( "a work level" , nil , Action{ Type: ActBuildWork } , seat ) }
	}
	if state.Phase == PhaseRobber {
		for _ , hex := range ends( legal.Pirate ) { try( "the pirate" , nil , Action{ Type: ActMovePirate , Hex: hex } , seat ) }
		for _ , hex := range ends( legal.Robber ) { try( "the bandit" , nil , Action{ Type: ActMoveRobber , Hex: hex } , seat ) }
		taken := 0
		for hex := range state.Board.Hexes {
			if taken < 2 && state.Board.Hexes[ hex ].Terrain == Sea && !has( legal.Pirate , hex ) && hex != state.Board.Pirate {
				refuse( "the pirate" , Action{ Type: ActMovePirate , Hex: hex } )
				taken++
			}
		}
	}
	if state.Phase == PhaseSteal {
		for _ , target := range legal.Steal { try( "a robbery" , nil , Action{ Type: ActSteal , Target: target } , seat ) }
		for _ , target := range legal.StealCloth { try( "a robbery of cloth" , nil , Action{ Type: ActSteal , Target: target , Take: TakeCloth } , seat ) }
	}
}

func ends2( moves []ShipMove ) ( picked []ShipMove ) {
	if len( moves ) > 0 { picked = append( picked , moves[ 0 ] ) }
	if len( moves ) > 1 { picked = append( picked , moves[ len( moves ) - 1 ] ) }
	return
}

// The spots a view lists are the spots Apply takes, in bot games on every map
// (S-6, S-5, S-4.1, S-9).
func TestViewsAgreeWithApply( t *testing.T ) {
	var lock sync.Mutex
	total := map[ string ]int{}
	t.Run( "maps" , func( t *testing.T ) {
		for index , sea := range SeaMaps {
			t.Run( sea , func( t *testing.T ) {
				t.Parallel()
				moves , checked := 0 , 0
				tried := map[ string ]int{}
				botsPlay( t , sea , 3 + index % 2 , uint64( index + 3 ) , func( state *State ) {
					moves++
					rare := state.Phase != PhaseMain && state.Phase != PhaseRoll && state.Phase != PhaseSetupSettlement && state.Phase != PhaseDiscard && state.Phase != PhaseFinished
					if !rare && moves % 16 != 0 { return }
					checked++
					for seat := range state.Players { viewAgrees( t , state , seat , fmt.Sprintf( "%s move %d phase %s" , sea , moves , state.Phase ) , tried ) }
				} )
				t.Logf( "%d states checked, tried %v" , checked , tried )
				lock.Lock()
				defer lock.Unlock()
				for what , count := range tried { total[ what ] += count }
			} )
		}
	} )
	for _ , what := range []string{ "a ship" , "a road" , "a settlement" , "a city" , "a ship move" , "the pirate" , "the bandit" , "gold" , "a robbery" , "not a ship" , "not the pirate" } {
		if total[ what ] == 0 { t.Errorf( "no state of any game tried %s" , what ) }
	}
	t.Logf( "everything tried: %v" , total )
}
