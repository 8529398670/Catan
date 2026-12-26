package engine

import (
	json "encoding/json"
	rand "math/rand/v2"
	reflect "reflect"
	sort "sort"
	testing "testing"
)

// ---------------------------------------------------------------- helpers

func newRng() *rand.Rand { return rand.New( rand.NewPCG( 1 , 2 ) ) }

func seatList( n int ) ( list []SeatInfo ) {
	for i := 0; i < n; i++ { list = append( list , SeatInfo{ UserID: uint64( i + 1 ) , Name: string( rune( 'A' + i ) ) , Color: i } ) }
	return
}

func newGame( n int ) ( *State , *rand.Rand ) {
	rng := newRng()
	return New( rng , seatList( n ) , Options{} ) , rng
}

// mainGame is a game already past setup, seat 0 to act in the main phase on
// turn 3, with an empty board.
func mainGame( n int ) ( state *State , rng *rand.Rand ) {
	state , rng = newGame( n )
	state.First = 0
	state.Turn = 0
	state.Actor = 0
	state.TurnNo = 3
	state.Phase = PhaseMain
	state.Rolled = true
	state.SetupIndex = len( state.SetupOrder )
	state.SetupVertex = -1
	return
}

func apply( t *testing.T , state *State , rng *rand.Rand , seat int , action Action ) {
	t.Helper()
	if err := Apply( state , rng , seat , action ); err != nil { t.Fatalf( "%s by seat %d refused: %v" , action.Type , seat , err ) }
}

// refused checks the action is turned down as a rule error and changes nothing.
func refused( t *testing.T , state *State , rng *rand.Rand , seat int , action Action ) {
	t.Helper()
	version , phase := state.Version , state.Phase
	err := Apply( state , rng , seat , action )
	if err == nil { t.Fatalf( "%s by seat %d was allowed, want refusal" , action.Type , seat ) }
	if !IsRule( err ) { t.Fatalf( "%s by seat %d: error %v is not a RuleError" , action.Type , seat , err ) }
	if state.Version != version { t.Fatalf( "%s: Version changed on refusal (%d -> %d)" , action.Type , version , state.Version ) }
	if state.Phase != phase { t.Fatalf( "%s: Phase changed on refusal (%s -> %s)" , action.Type , phase , state.Phase ) }
}

func edgeBetween( state *State , a int , b int ) ( found int ) {
	found = -1
	for _ , index := range state.Board.Vertices[ a ].Edges {
		if state.Board.Edges[ index ].other( a ) == b { found = index }
	}
	return
}

// settle puts a settlement straight on the board.
func settle( state *State , seat int , vertex int , city bool ) {
	state.Board.Vertices[ vertex ].Owner = seat
	state.Board.Vertices[ vertex ].City = city
	if city { state.Players[ seat ].Cities-- } else { state.Players[ seat ].Settlements-- }
}

func road( state *State , seat int , edge int ) {
	state.Board.Edges[ edge ].Owner = seat
	state.Players[ seat ].Roads--
}

// findPath is a simple vertex path of length edges that avoids the given
// vertices and satisfies ok.
func findPath( state *State , length int , avoid map[ int ]bool , ok func( path []int ) bool ) ( result []int ) {
	var walk func( path []int ) []int
	walk = func( path []int ) []int {
		if len( path ) == length + 1 {
			if ok == nil || ok( path ) { return append( []int{} , path... ) }
			return nil
		}
		last := path[ len( path ) - 1 ]
		for _ , edge_index := range state.Board.Vertices[ last ].Edges {
			next := state.Board.Edges[ edge_index ].other( last )
			if avoid[ next ] { continue }
			seen := false
			for _ , v := range path { if v == next { seen = true } }
			if seen { continue }
			if found := walk( append( path , next ) ); found != nil { return found }
		}
		return nil
	}
	for v := range state.Board.Vertices {
		if avoid[ v ] { continue }
		if found := walk( []int{ v } ); found != nil { result = found; return }
	}
	return
}

func roadAlong( state *State , seat int , path []int ) {
	for i := 0; i + 1 < len( path ); i++ { road( state , seat , edgeBetween( state , path[ i ] , path[ i + 1 ] ) ) }
}

func addDev( state *State , seat int , turn int , kinds ...string ) {
	for _ , kind := range kinds { state.Players[ seat ].Dev = append( state.Players[ seat ].Dev , DevCard{ Kind: kind , Turn: turn } ) }
}

// rngRolling is a fresh rng whose next roll totals sum.
func rngRolling( t *testing.T , sum int ) *rand.Rand {
	t.Helper()
	for seed := uint64( 0 ); seed < 100000; seed++ {
		probe := rand.New( rand.NewPCG( seed , 2 ) )
		if probe.IntN( 6 ) + 1 + probe.IntN( 6 ) + 1 == sum { return rand.New( rand.NewPCG( seed , 2 ) ) }
	}
	t.Fatalf( "no seed rolls %d" , sum )
	return nil
}

// calmHex is a hex other than the robber's.
func calmHex( state *State , skip ...int ) ( hex int ) {
	for i := range state.Board.Hexes {
		if i == state.Board.Robber { continue }
		blocked := false
		for _ , s := range skip { if s == i { blocked = true } }
		if !blocked { return i }
	}
	return -1
}

// playSetup plays the whole setup, taking the first legal spot each step.
func playSetup( t *testing.T , state *State , rng *rand.Rand ) {
	t.Helper()
	for step := 0; step < 1000 && state.Phase != PhaseRoll; step++ {
		actor := state.Actor
		legal := state.ViewFor( actor ).Legal
		switch state.Phase {
		case PhaseSetupSettlement:
			if len( legal.Settlements ) == 0 { t.Fatal( "no legal setup settlement" ) }
			apply( t , state , rng , actor , Action{ Type: ActBuildSettlement , Vertex: legal.Settlements[ 0 ] } )
		case PhaseSetupRoad:
			if len( legal.Roads ) == 0 { t.Fatal( "no legal setup road" ) }
			apply( t , state , rng , actor , Action{ Type: ActBuildRoad , Edge: legal.Roads[ 0 ] } )
		default:
			t.Fatalf( "unexpected phase %s in setup" , state.Phase )
		}
	}
	if state.Phase != PhaseRoll { t.Fatalf( "setup did not finish, phase %s" , state.Phase ) }
}

// ------------------------------------------------------------------ board

func TestStandardBoard( t *testing.T ) {
	state , _ := newGame( 4 )
	board := state.Board
	if len( board.Hexes ) != 19 || len( board.Vertices ) != 54 || len( board.Edges ) != 72 || len( board.Harbors ) != 9 {
		t.Fatalf( "hexes %d vertices %d edges %d harbors %d" , len( board.Hexes ) , len( board.Vertices ) , len( board.Edges ) , len( board.Harbors ) )
	}
	checkDeserts( t , board , 1 )
	if state.Bank != ( Res{ 19 , 19 , 19 , 19 , 19 } ) { t.Errorf( "bank %v" , state.Bank ) }
	if len( state.Deck ) != 25 { t.Errorf( "deck %d want 25" , len( state.Deck ) ) }
}

func TestLargeBoard( t *testing.T ) {
	for _ , n := range []int{ 5 , 6 } {
		state , _ := newGame( n )
		board := state.Board
		if len( board.Hexes ) != 30 || len( board.Harbors ) != 11 { t.Fatalf( "%d players: hexes %d harbors %d" , n , len( board.Hexes ) , len( board.Harbors ) ) }
		checkDeserts( t , board , 2 )
		if state.Bank != ( Res{ 24 , 24 , 24 , 24 , 24 } ) { t.Errorf( "bank %v" , state.Bank ) }
		if len( state.Deck ) != 34 { t.Errorf( "deck %d want 34" , len( state.Deck ) ) }
	}
}

func checkDeserts( t *testing.T , board Board , want int ) {
	t.Helper()
	deserts := 0
	for i , hex := range board.Hexes {
		if hex.Terrain == Desert {
			deserts++
			if hex.Number != 0 { t.Errorf( "desert %d has number %d" , i , hex.Number ) }
		} else if hex.Number == 0 {
			t.Errorf( "land hex %d has no number" , i )
		}
	}
	if deserts != want { t.Errorf( "deserts %d want %d" , deserts , want ) }
	if board.Robber < 0 || board.Robber >= len( board.Hexes ) || board.Hexes[ board.Robber ].Terrain != Desert {
		t.Errorf( "robber %d is not on a desert" , board.Robber )
	}
}

func TestNoAdjacentRedNumbers( t *testing.T ) {
	for _ , large := range []string{ BoardStandard , BoardLarge , BoardHuge } {
		for seed := uint64( 0 ); seed < 200; seed++ {
			board := NewBoard( rand.New( rand.NewPCG( seed , 2 ) ) , large )
			near := board.neighbors()
			for i , hex := range board.Hexes {
				if hex.Number != 6 && hex.Number != 8 { continue }
				for _ , other := range near[ i ] {
					if n := board.Hexes[ other ].Number; n == 6 || n == 8 {
						t.Fatalf( "size=%v seed %d: red hexes %d and %d are adjacent" , large , seed , i , other )
					}
				}
			}
		}
	}
}

func TestHarborVertices( t *testing.T ) {
	for _ , large := range []string{ BoardStandard , BoardLarge , BoardHuge } {
		for seed := uint64( 0 ); seed < 50; seed++ {
			board := NewBoard( rand.New( rand.NewPCG( seed , 2 ) ) , large )
			for i , harbor := range board.Harbors {
				edge := board.Edges[ harbor.Edge ]
				if board.Vertices[ edge.A ].Harbor != i || board.Vertices[ edge.B ].Harbor != i {
					t.Fatalf( "size=%v seed %d: harbor %d vertices carry %d and %d" , large , seed , i , board.Vertices[ edge.A ].Harbor , board.Vertices[ edge.B ].Harbor )
				}
			}
			marked := 0
			for _ , vertex := range board.Vertices { if vertex.Harbor >= 0 { marked++ } }
			if marked != 2 * len( board.Harbors ) { t.Fatalf( "size=%v seed %d: %d harbor vertices for %d harbors" , large , seed , marked , len( board.Harbors ) ) }
		}
	}
}

// ------------------------------------------------------------------ setup

func TestSetupOrder( t *testing.T ) {
	for seed := uint64( 0 ); seed < 10; seed++ {
		state := New( rand.New( rand.NewPCG( seed , 2 ) ) , seatList( 3 ) , Options{} )
		f := state.First
		want := []int{ f , ( f + 1 ) % 3 , ( f + 2 ) % 3 , ( f + 2 ) % 3 , ( f + 1 ) % 3 , f }
		if len( state.SetupOrder ) != len( want ) { t.Fatalf( "order %v" , state.SetupOrder ) }
		for i := range want {
			if state.SetupOrder[ i ] != want[ i ] { t.Fatalf( "seed %d: order %v want %v" , seed , state.SetupOrder , want ) }
		}
		if state.Actor != f || state.Turn != f || state.Phase != PhaseSetupSettlement { t.Errorf( "start actor %d turn %d phase %s" , state.Actor , state.Turn , state.Phase ) }
	}
}

func TestSetupRules( t *testing.T ) {
	state , rng := newGame( 3 )
	first := state.Actor
	legal := state.ViewFor( first ).Legal
	if len( legal.Settlements ) != 54 { t.Fatalf( "first settlement spots %d want 54" , len( legal.Settlements ) ) }
	// Roads are not allowed before a settlement, and not by other seats.
	refused( t , state , rng , first , Action{ Type: ActBuildRoad , Edge: 0 } )
	refused( t , state , rng , ( first + 1 ) % 3 , Action{ Type: ActBuildSettlement , Vertex: 0 } )

	v := 20
	apply( t , state , rng , first , Action{ Type: ActBuildSettlement , Vertex: v } )
	if state.Phase != PhaseSetupRoad || state.SetupVertex != v { t.Fatalf( "phase %s setup vertex %d" , state.Phase , state.SetupVertex ) }
	if state.Players[ first ].Hand.Total() != 0 { t.Error( "first-round settlement paid out" ) }
	for i , edge := range state.Board.Edges {
		if edge.A != v && edge.B != v {
			refused( t , state , rng , first , Action{ Type: ActBuildRoad , Edge: i } )
			break
		}
	}
	apply( t , state , rng , first , Action{ Type: ActBuildRoad , Edge: state.Board.Vertices[ v ].Edges[ 0 ] } )
	if state.Actor != ( first + 1 ) % 3 || state.Phase != PhaseSetupSettlement { t.Fatalf( "actor %d phase %s" , state.Actor , state.Phase ) }

	// Distance rule: neighbors of the settlement, and the settlement itself, are out.
	next := state.Actor
	for _ , edge_index := range state.Board.Vertices[ v ].Edges {
		refused( t , state , rng , next , Action{ Type: ActBuildSettlement , Vertex: state.Board.Edges[ edge_index ].other( v ) } )
	}
	refused( t , state , rng , next , Action{ Type: ActBuildSettlement , Vertex: v } )
	for _ , spot := range state.ViewFor( next ).Legal.Settlements {
		for _ , edge_index := range state.Board.Vertices[ v ].Edges {
			if spot == v || spot == state.Board.Edges[ edge_index ].other( v ) { t.Fatalf( "legal list has %d near the settlement" , spot ) }
		}
	}
}

func TestSetupSecondSettlementPays( t *testing.T ) {
	state , rng := newGame( 3 )
	for state.SetupIndex < len( state.Players ) {
		legal := state.ViewFor( state.Actor ).Legal
		if state.Phase == PhaseSetupSettlement {
			apply( t , state , rng , state.Actor , Action{ Type: ActBuildSettlement , Vertex: legal.Settlements[ 0 ] } )
		} else {
			apply( t , state , rng , state.Actor , Action{ Type: ActBuildRoad , Edge: legal.Roads[ 0 ] } )
		}
	}
	for i , p := range state.Players {
		if p.Hand.Total() != 0 { t.Fatalf( "seat %d has cards after round one" , i ) }
	}
	seat := state.Actor
	bank := state.Bank
	// Pick the spot touching the most producing hexes so the check is not trivial.
	best , bestCount := -1 , -1
	for _ , spot := range state.ViewFor( seat ).Legal.Settlements {
		count := 0
		for _ , h := range state.Board.Vertices[ spot ].Hexes { if state.Board.Hexes[ h ].Terrain != Desert { count++ } }
		if count > bestCount { best , bestCount = spot , count }
	}
	var want Res
	for _ , h := range state.Board.Vertices[ best ].Hexes {
		if r , ok := terrainResource[ state.Board.Hexes[ h ].Terrain ]; ok { want[ r ]++ }
	}
	apply( t , state , rng , seat , Action{ Type: ActBuildSettlement , Vertex: best } )
	if state.Players[ seat ].Hand != want { t.Errorf( "hand %v want %v" , state.Players[ seat ].Hand , want ) }
	if state.Bank != bank.Minus( want ) { t.Errorf( "bank %v want %v" , state.Bank , bank.Minus( want ) ) }
	if want.Total() != bestCount { t.Errorf( "payout %d, want one per producing hex (%d)" , want.Total() , bestCount ) }
}

func TestFullSetup( t *testing.T ) {
	for _ , n := range []int{ 3 , 4 , 5 } {
		state , rng := newGame( n )
		playSetup( t , state , rng )
		if state.Turn != state.First || state.Actor != state.First || state.TurnNo != 1 || state.Phase != PhaseRoll {
			t.Errorf( "%d players: turn %d actor %d first %d turnNo %d phase %s" , n , state.Turn , state.Actor , state.First , state.TurnNo , state.Phase )
		}
		for i , p := range state.Players {
			if p.Settlements != PiecesSettlements - 2 || p.Roads != PiecesRoads - 2 { t.Errorf( "seat %d pieces: settlements %d roads %d" , i , p.Settlements , p.Roads ) }
			if state.Points( i , false ) != 2 { t.Errorf( "seat %d points %d" , i , state.Points( i , false ) ) }
		}
	}
}

// ----------------------------------------------------------- wrong seats

func TestWrongSeatRefused( t *testing.T ) {
	setup , setupRng := newGame( 3 )
	other := ( setup.Actor + 1 ) % 3
	refused( t , setup , setupRng , other , Action{ Type: ActBuildSettlement , Vertex: 0 } )
	refused( t , setup , setupRng , other , Action{ Type: ActEndTurn } )

	main , rng := mainGame( 3 )
	main.Players[ 1 ].Hand = Res{ 5 , 5 , 5 , 5 , 5 }
	for _ , action := range []Action{
		{ Type: ActRoll } , { Type: ActBuildRoad , Edge: 0 } , { Type: ActBuildSettlement , Vertex: 0 } ,
		{ Type: ActBuildCity , Vertex: 0 } , { Type: ActBuyCard } , { Type: ActEndTurn } ,
		{ Type: ActBankTrade , Give: Res{ 4 } , Want: Res{ 0 , 1 } } ,
		{ Type: ActOfferTrade , Give: Res{ 1 } , Want: Res{ 0 , 1 } } ,
		{ Type: ActMoveRobber , Hex: 3 } ,
	} {
		refused( t , main , rng , 1 , action )
	}
	refused( t , main , rng , 7 , Action{ Type: ActEndTurn } )
	refused( t , main , rng , -1 , Action{ Type: ActEndTurn } )
	refused( t , main , rng , 0 , Action{ Type: "dance" } )
}

// --------------------------------------------------------------- building

func TestBuildRoad( t *testing.T ) {
	state , rng := mainGame( 3 )
	path := findPath( state , 3 , nil , nil )
	settle( state , 0 , path[ 0 ] , false )
	first , second := edgeBetween( state , path[ 0 ] , path[ 1 ] ) , edgeBetween( state , path[ 1 ] , path[ 2 ] )

	refused( t , state , rng , 0 , Action{ Type: ActBuildRoad , Edge: first } ) // cannot afford
	state.Players[ 0 ].Hand = Res{ 2 , 2 , 0 , 0 , 0 }
	refused( t , state , rng , 0 , Action{ Type: ActBuildRoad , Edge: second } ) // not connected yet
	apply( t , state , rng , 0 , Action{ Type: ActBuildRoad , Edge: first } )
	if state.Players[ 0 ].Hand != ( Res{ 1 , 1 , 0 , 0 , 0 } ) { t.Errorf( "hand %v" , state.Players[ 0 ].Hand ) }
	if state.Bank != ( Res{ 20 , 20 , 19 , 19 , 19 } ) { t.Errorf( "bank %v" , state.Bank ) }
	if state.Board.Edges[ first ].Owner != 0 || state.Players[ 0 ].Roads != PiecesRoads - 1 { t.Error( "road not placed" ) }
	refused( t , state , rng , 0 , Action{ Type: ActBuildRoad , Edge: first } ) // taken
	apply( t , state , rng , 0 , Action{ Type: ActBuildRoad , Edge: second } ) // extends the road
	if state.Players[ 0 ].Hand.Total() != 0 { t.Errorf( "hand %v" , state.Players[ 0 ].Hand ) }
}

func TestBuildSettlement( t *testing.T ) {
	state , rng := mainGame( 3 )
	path := findPath( state , 4 , nil , nil )
	settle( state , 0 , path[ 0 ] , false )
	road( state , 0 , edgeBetween( state , path[ 0 ] , path[ 1 ] ) )
	road( state , 0 , edgeBetween( state , path[ 1 ] , path[ 2 ] ) )
	state.Players[ 0 ].Hand = Res{ 1 , 1 , 1 , 1 , 0 }

	refused( t , state , rng , 0 , Action{ Type: ActBuildSettlement , Vertex: path[ 1 ] } ) // distance rule
	refused( t , state , rng , 0 , Action{ Type: ActBuildSettlement , Vertex: path[ 3 ] } ) // no road to it
	refused( t , state , rng , 0 , Action{ Type: ActBuildSettlement , Vertex: path[ 0 ] } ) // occupied
	state.Players[ 0 ].Hand = Res{ 1 , 1 , 0 , 1 , 0 }
	refused( t , state , rng , 0 , Action{ Type: ActBuildSettlement , Vertex: path[ 2 ] } ) // unaffordable
	if state.Players[ 0 ].Hand != ( Res{ 1 , 1 , 0 , 1 , 0 } ) { t.Error( "hand changed by a refusal" ) }
	state.Players[ 0 ].Hand = Res{ 1 , 1 , 1 , 1 , 0 }
	apply( t , state , rng , 0 , Action{ Type: ActBuildSettlement , Vertex: path[ 2 ] } )
	if state.Board.Vertices[ path[ 2 ] ].Owner != 0 || state.Players[ 0 ].Hand.Total() != 0 || state.Players[ 0 ].Settlements != 3 { t.Error( "settlement not built right" ) }
	if state.Bank != ( Res{ 20 , 20 , 20 , 20 , 19 } ) { t.Errorf( "bank %v" , state.Bank ) }
}

func TestBuildCity( t *testing.T ) {
	state , rng := mainGame( 3 )
	settle( state , 0 , 10 , false )
	settle( state , 1 , 30 , false )
	refused( t , state , rng , 0 , Action{ Type: ActBuildCity , Vertex: 10 } ) // unaffordable
	state.Players[ 0 ].Hand = Res{ 0 , 0 , 0 , 2 , 3 }
	refused( t , state , rng , 0 , Action{ Type: ActBuildCity , Vertex: 30 } ) // rival's
	refused( t , state , rng , 0 , Action{ Type: ActBuildCity , Vertex: 11 } ) // empty
	settlements := state.Players[ 0 ].Settlements
	apply( t , state , rng , 0 , Action{ Type: ActBuildCity , Vertex: 10 } )
	player := state.Players[ 0 ]
	if !state.Board.Vertices[ 10 ].City || player.Cities != PiecesCities - 1 || player.Settlements != settlements + 1 { t.Errorf( "city %v cities %d settlements %d" , state.Board.Vertices[ 10 ].City , player.Cities , player.Settlements ) }
	if player.Hand.Total() != 0 || state.Bank != ( Res{ 19 , 19 , 19 , 21 , 22 } ) { t.Errorf( "hand %v bank %v" , player.Hand , state.Bank ) }
	if state.Points( 0 , false ) != 2 { t.Errorf( "points %d" , state.Points( 0 , false ) ) }
	state.Players[ 0 ].Hand = Res{ 0 , 0 , 0 , 2 , 3 }
	refused( t , state , rng , 0 , Action{ Type: ActBuildCity , Vertex: 10 } ) // already a city
}

func TestBuildNeedsMainPhase( t *testing.T ) {
	state , rng := mainGame( 3 )
	state.Phase = PhaseRoll
	state.Players[ 0 ].Hand = Res{ 5 , 5 , 5 , 5 , 5 }
	settle( state , 0 , 10 , false )
	refused( t , state , rng , 0 , Action{ Type: ActBuildCity , Vertex: 10 } )
	refused( t , state , rng , 0 , Action{ Type: ActBuyCard } )
	refused( t , state , rng , 0 , Action{ Type: ActEndTurn } )
}

// ------------------------------------------------------------- rolling 7

func TestRollSevenDiscardAndSteal( t *testing.T ) {
	state , _ := mainGame( 3 )
	state.Phase = PhaseRoll
	state.Rolled = false
	state.Players[ 0 ].Hand = Res{ 3 , 3 , 2 , 1 , 1 } // 10 cards
	state.Players[ 1 ].Hand = Res{ 2 , 2 , 2 , 1 , 1 } // 8 cards
	state.Players[ 2 ].Hand = Res{ 2 , 2 , 1 , 1 , 1 } // 7 cards
	hex := calmHex( state )
	settle( state , 1 , state.Board.Hexes[ hex ].Vertices[ 0 ] , false )
	settle( state , 2 , state.Board.Hexes[ hex ].Vertices[ 2 ] , false )
	rng := rngRolling( t , 7 )

	apply( t , state , rng , 0 , Action{ Type: ActRoll } )
	if state.Phase != PhaseDiscard { t.Fatalf( "phase %s" , state.Phase ) }
	if state.Players[ 0 ].Discard != 5 || state.Players[ 1 ].Discard != 4 || state.Players[ 2 ].Discard != 0 {
		t.Fatalf( "discards %d %d %d" , state.Players[ 0 ].Discard , state.Players[ 1 ].Discard , state.Players[ 2 ].Discard )
	}
	if state.ViewFor( 1 ).Legal.Discard != 4 { t.Error( "view does not show discard" ) }
	refused( t , state , rng , 0 , Action{ Type: ActMoveRobber , Hex: hex } ) // too early
	refused( t , state , rng , 0 , Action{ Type: ActDiscard , Give: Res{ 1 , 1 , 1 , 1 , 0 } } ) // 4, need 5
	refused( t , state , rng , 0 , Action{ Type: ActDiscard , Give: Res{ 0 , 0 , 0 , 5 , 0 } } ) // does not hold them
	refused( t , state , rng , 2 , Action{ Type: ActDiscard , Give: Res{ 1 } } ) // nothing owed
	bank := state.Bank
	apply( t , state , rng , 0 , Action{ Type: ActDiscard , Give: Res{ 2 , 2 , 1 , 0 , 0 } } )
	if state.Phase != PhaseDiscard || state.Players[ 0 ].Hand.Total() != 5 || state.Bank != bank.Plus( Res{ 2 , 2 , 1 , 0 , 0 } ) { t.Fatal( "first discard wrong" ) }
	refused( t , state , rng , 0 , Action{ Type: ActDiscard , Give: Res{ 1 } } ) // already done
	apply( t , state , rng , 1 , Action{ Type: ActDiscard , Give: Res{ 1 , 1 , 1 , 1 , 0 } } )
	if state.Phase != PhaseRobber { t.Fatalf( "phase %s after all discards" , state.Phase ) }

	refused( t , state , rng , 0 , Action{ Type: ActMoveRobber , Hex: state.Board.Robber } )
	apply( t , state , rng , 0 , Action{ Type: ActMoveRobber , Hex: hex } )
	if state.Phase != PhaseSteal || state.Board.Robber != hex { t.Fatalf( "phase %s robber %d" , state.Phase , state.Board.Robber ) }
	if len( state.StealFrom ) != 2 { t.Errorf( "steal from %v" , state.StealFrom ) }
	if legal := state.ViewFor( 0 ).Legal.Steal; len( legal ) != 2 { t.Errorf( "legal steal %v" , legal ) }
	refused( t , state , rng , 0 , Action{ Type: ActSteal , Target: 0 } )
	refused( t , state , rng , 0 , Action{ Type: ActSteal , Target: 99 } )
	victim := state.Players[ 2 ].Hand
	thief := state.Players[ 0 ].Hand
	apply( t , state , rng , 0 , Action{ Type: ActSteal , Target: 2 } )
	if state.Phase != PhaseMain || state.Players[ 2 ].Hand.Total() != victim.Total() - 1 || state.Players[ 0 ].Hand.Total() != thief.Total() + 1 {
		t.Fatalf( "phase %s victim %d thief %d" , state.Phase , state.Players[ 2 ].Hand.Total() , state.Players[ 0 ].Hand.Total() )
	}
	if len( state.StealFrom ) != 0 { t.Error( "StealFrom not cleared" ) }

	// The stolen card is private to thief and victim.
	resource := func( v View ) any {
		for _ , entry := range v.Log { if entry.Kind == "steal" { return entry.Private[ "resource" ] } }
		return "no steal entry"
	}
	pub := state.ViewFor( 1 ).Log
	for _ , entry := range pub { if entry.Kind == "steal" && entry.Private != nil { t.Error( "bystander sees the stolen card" ) } }
	r0 , r2 := resource( state.ViewFor( 0 ) ) , resource( state.ViewFor( 2 ) )
	if r0 == nil || r0 == "no steal entry" || r0 != r2 { t.Errorf( "thief sees %v, victim sees %v" , r0 , r2 ) }
	if r1 := resource( state.ViewFor( 1 ) ); r1 != nil { t.Errorf( "other seat sees %v" , r1 ) }
	if r := resource( state.ViewFor( -1 ) ); r != nil { t.Errorf( "spectator sees %v" , r ) }
}

func TestRobberSingleVictimAutomatic( t *testing.T ) {
	state , rng := mainGame( 3 )
	state.Phase = PhaseRobber
	state.Steps = []string{ PhaseMain }
	hex := calmHex( state )
	settle( state , 1 , state.Board.Hexes[ hex ].Vertices[ 1 ] , false )
	settle( state , 2 , state.Board.Hexes[ hex ].Vertices[ 3 ] , false ) // has no cards
	state.Players[ 1 ].Hand = Res{ 0 , 0 , 0 , 0 , 1 }
	apply( t , state , rng , 0 , Action{ Type: ActMoveRobber , Hex: hex } )
	if state.Phase != PhaseMain { t.Fatalf( "phase %s" , state.Phase ) }
	if state.Players[ 0 ].Hand != ( Res{ 0 , 0 , 0 , 0 , 1 } ) || state.Players[ 1 ].Hand.Total() != 0 { t.Errorf( "hands %v %v" , state.Players[ 0 ].Hand , state.Players[ 1 ].Hand ) }
}

func TestRobberNoVictim( t *testing.T ) {
	state , rng := mainGame( 3 )
	state.Phase = PhaseRobber
	state.Steps = []string{ PhaseMain }
	apply( t , state , rng , 0 , Action{ Type: ActMoveRobber , Hex: calmHex( state ) } )
	if state.Phase != PhaseMain { t.Errorf( "phase %s" , state.Phase ) }
}

// ------------------------------------------------------------- production

// productionBoard blanks every number, then gives one hex the number 8 and
// puts the robber elsewhere. It returns that hex and its resource.
func productionBoard( state *State ) ( hex int , resource int ) {
	for i := range state.Board.Hexes { state.Board.Hexes[ i ].Number = 0 }
	for i , h := range state.Board.Hexes {
		if h.Terrain == Desert { state.Board.Robber = i } else if hex == 0 && i > 0 { hex = i }
	}
	if state.Board.Robber == hex { hex = calmHex( state ) }
	state.Board.Hexes[ hex ].Number = 8
	resource = terrainResource[ state.Board.Hexes[ hex ].Terrain ]
	return
}

func TestProduction( t *testing.T ) {
	state , _ := mainGame( 3 )
	hex , resource := productionBoard( state )
	vs := state.Board.Hexes[ hex ].Vertices
	settle( state , 0 , vs[ 0 ] , false )
	settle( state , 1 , vs[ 2 ] , true )
	state.produce( 7 )
	state.produce( 6 )
	if state.Players[ 0 ].Hand.Total() != 0 { t.Fatal( "paid on the wrong number" ) }
	state.produce( 8 )
	if state.Players[ 0 ].Hand != one( resource , 1 ) || state.Players[ 1 ].Hand != one( resource , 2 ) || state.Players[ 2 ].Hand.Total() != 0 {
		t.Errorf( "hands %v %v %v" , state.Players[ 0 ].Hand , state.Players[ 1 ].Hand , state.Players[ 2 ].Hand )
	}
	if state.Bank[ resource ] != 19 - 3 { t.Errorf( "bank %d" , state.Bank[ resource ] ) }

	state.Board.Robber = hex
	before := state.Bank
	state.produce( 8 )
	if state.Players[ 0 ].Hand != one( resource , 1 ) || state.Bank != before { t.Error( "the robber hex produced" ) }
}

func TestProductionBankShortage( t *testing.T ) {
	state , _ := mainGame( 3 )
	hex , resource := productionBoard( state )
	vs := state.Board.Hexes[ hex ].Vertices
	settle( state , 0 , vs[ 0 ] , false )
	settle( state , 1 , vs[ 2 ] , true )

	state.Bank[ resource ] = 2 // owed 1 + 2 = 3: two takers, nobody is paid
	state.produce( 8 )
	if state.Players[ 0 ].Hand.Total() != 0 || state.Players[ 1 ].Hand.Total() != 0 || state.Bank[ resource ] != 2 { t.Errorf( "paid despite shortage: %v %v bank %d" , state.Players[ 0 ].Hand , state.Players[ 1 ].Hand , state.Bank[ resource ] ) }

	state.Board.Vertices[ vs[ 0 ] ].Owner = -1 // one taker, owed 2, bank has 1
	state.Bank[ resource ] = 1
	state.produce( 8 )
	if state.Players[ 1 ].Hand != one( resource , 1 ) || state.Bank[ resource ] != 0 { t.Errorf( "remainder: hand %v bank %d" , state.Players[ 1 ].Hand , state.Bank[ resource ] ) }
}

// ------------------------------------------------------- development cards

func TestBuyCardAndWaitATurn( t *testing.T ) {
	state , rng := mainGame( 3 )
	state.Deck = []string{ Monopoly , Knight }
	refused( t , state , rng , 0 , Action{ Type: ActBuyCard } ) // unaffordable
	state.Players[ 0 ].Hand = CostCard
	apply( t , state , rng , 0 , Action{ Type: ActBuyCard } )
	if len( state.Deck ) != 1 || len( state.Players[ 0 ].Dev ) != 1 || state.Players[ 0 ].Dev[ 0 ] != ( DevCard{ Kind: Monopoly , Turn: state.TurnNo } ) { t.Fatalf( "dev %v deck %v" , state.Players[ 0 ].Dev , state.Deck )  }
	if state.Players[ 0 ].Hand.Total() != 0 { t.Error( "card not paid for" ) }
	if p := state.ViewFor( 0 ).Legal.Playable; len( p ) != 0 { t.Errorf( "playable %v" , p ) }
	refused( t , state , rng , 0 , Action{ Type: ActPlayCard , Card: Monopoly , Resource: "wood" } )
	state.TurnNo++
	if p := state.ViewFor( 0 ).Legal.Playable; len( p ) != 1 || p[ 0 ] != Monopoly { t.Errorf( "playable next turn %v" , p ) }
	apply( t , state , rng , 0 , Action{ Type: ActPlayCard , Card: Monopoly , Resource: "wood" } )
	if len( state.Players[ 0 ].Dev ) != 0 { t.Error( "card not spent" ) }
}

func TestOneCardPerTurn( t *testing.T ) {
	state , rng := mainGame( 3 )
	addDev( state , 0 , 1 , YearOfPlenty , Monopoly )
	apply( t , state , rng , 0 , Action{ Type: ActPlayCard , Card: YearOfPlenty , Resource: "wood" , Resource2: "brick" } )
	if p := state.ViewFor( 0 ).Legal.Playable; len( p ) != 0 { t.Errorf( "playable %v" , p ) }
	refused( t , state , rng , 0 , Action{ Type: ActPlayCard , Card: Monopoly , Resource: "wood" } )
	apply( t , state , rng , 0 , Action{ Type: ActEndTurn } )
	if state.DevPlayed { t.Error( "DevPlayed not reset by end_turn" ) }
}

func TestKnight( t *testing.T ) {
	state , rng := mainGame( 3 )
	addDev( state , 0 , 1 , Knight )
	hex := calmHex( state )
	apply( t , state , rng , 0 , Action{ Type: ActPlayCard , Card: Knight } )
	if state.Phase != PhaseRobber || next( state ) != PhaseMain || state.Players[ 0 ].Knights != 1 || !state.DevPlayed || len( state.Players[ 0 ].Dev ) != 0 {
		t.Fatalf( "phase %s resume %s knights %d" , state.Phase , next( state ) , state.Players[ 0 ].Knights )
	}
	refused( t , state , rng , 0 , Action{ Type: ActBuyCard } )
	apply( t , state , rng , 0 , Action{ Type: ActMoveRobber , Hex: hex } )
	if state.Phase != PhaseMain { t.Errorf( "phase after knight %s" , state.Phase ) }
}

func TestKnightBeforeRoll( t *testing.T ) {
	state , rng := mainGame( 3 )
	state.Phase = PhaseRoll
	state.Rolled = false
	addDev( state , 0 , 1 , Knight )
	apply( t , state , rng , 0 , Action{ Type: ActPlayCard , Card: Knight } )
	apply( t , state , rng , 0 , Action{ Type: ActMoveRobber , Hex: calmHex( state ) } )
	if state.Phase != PhaseRoll { t.Errorf( "phase %s, want roll" , state.Phase ) }
}

func TestLargestArmy( t *testing.T ) {
	state , rng := mainGame( 3 )
	playKnight := func( seat int ) {
		t.Helper()
		state.Turn , state.Actor , state.Phase , state.DevPlayed = seat , seat , PhaseMain , false
		addDev( state , seat , 1 , Knight )
		apply( t , state , rng , seat , Action{ Type: ActPlayCard , Card: Knight } )
		apply( t , state , rng , seat , Action{ Type: ActMoveRobber , Hex: calmHex( state ) } )
	}
	playKnight( 0 )
	playKnight( 0 )
	if state.LargestArmy != -1 { t.Fatal( "award with two knights" ) }
	playKnight( 0 )
	if state.LargestArmy != 0 || state.Points( 0 , false ) != 2 { t.Fatalf( "army %d points %d" , state.LargestArmy , state.Points( 0 , false ) ) }
	state.Players[ 1 ].Knights = 2
	playKnight( 1 ) // ties at three: holder keeps it
	if state.LargestArmy != 0 { t.Fatalf( "tie moved the award to %d" , state.LargestArmy ) }
	playKnight( 1 )
	if state.LargestArmy != 1 || state.Points( 1 , false ) != 2 || state.Points( 0 , false ) != 0 { t.Errorf( "army %d points %d/%d" , state.LargestArmy , state.Points( 0 , false ) , state.Points( 1 , false ) ) }
}

func TestMonopoly( t *testing.T ) {
	state , rng := mainGame( 3 )
	addDev( state , 0 , 1 , Monopoly )
	state.Players[ 0 ].Hand = Res{ 1 , 0 , 0 , 0 , 0 }
	state.Players[ 1 ].Hand = Res{ 3 , 1 , 0 , 0 , 0 }
	state.Players[ 2 ].Hand = Res{ 2 , 0 , 4 , 0 , 0 }
	refused( t , state , rng , 0 , Action{ Type: ActPlayCard , Card: Monopoly , Resource: "gold" } )
	if len( state.Players[ 0 ].Dev ) != 1 || state.DevPlayed { t.Fatal( "refused play used the card" ) }
	apply( t , state , rng , 0 , Action{ Type: ActPlayCard , Card: Monopoly , Resource: "wood" } )
	if state.Players[ 0 ].Hand != ( Res{ 6 , 0 , 0 , 0 , 0 } ) || state.Players[ 1 ].Hand != ( Res{ 0 , 1 , 0 , 0 , 0 } ) || state.Players[ 2 ].Hand != ( Res{ 0 , 0 , 4 , 0 , 0 } ) {
		t.Errorf( "hands %v %v %v" , state.Players[ 0 ].Hand , state.Players[ 1 ].Hand , state.Players[ 2 ].Hand )
	}
}

func TestYearOfPlenty( t *testing.T ) {
	state , rng := mainGame( 3 )
	addDev( state , 0 , 1 , YearOfPlenty )
	refused( t , state , rng , 0 , Action{ Type: ActPlayCard , Card: YearOfPlenty , Resource: "ore" } )
	state.Bank[ Ore ] = 1
	refused( t , state , rng , 0 , Action{ Type: ActPlayCard , Card: YearOfPlenty , Resource: "ore" , Resource2: "ore" } )
	apply( t , state , rng , 0 , Action{ Type: ActPlayCard , Card: YearOfPlenty , Resource: "ore" , Resource2: "grain" } )
	if state.Players[ 0 ].Hand != ( Res{ 0 , 0 , 0 , 1 , 1 } ) || state.Bank != ( Res{ 19 , 19 , 19 , 18 , 0 } ) { t.Errorf( "hand %v bank %v" , state.Players[ 0 ].Hand , state.Bank ) }
}

func TestRoadBuilding( t *testing.T ) {
	state , rng := mainGame( 3 )
	path := findPath( state , 3 , nil , nil )
	settle( state , 0 , path[ 0 ] , false )
	addDev( state , 0 , 1 , RoadBuilding )
	e1 , e2 := edgeBetween( state , path[ 0 ] , path[ 1 ] ) , edgeBetween( state , path[ 1 ] , path[ 2 ] )
	apply( t , state , rng , 0 , Action{ Type: ActPlayCard , Card: RoadBuilding } )
	if state.Phase != PhaseRoadBuilding || state.FreeRoads != 2 || next( state ) != PhaseMain { t.Fatalf( "phase %s free %d resume %s" , state.Phase , state.FreeRoads , next( state ) ) }
	refused( t , state , rng , 0 , Action{ Type: ActBuildRoad , Edge: e2 } ) // not connected yet
	apply( t , state , rng , 0 , Action{ Type: ActBuildRoad , Edge: e1 } )
	if state.Phase != PhaseRoadBuilding || state.FreeRoads != 1 { t.Fatalf( "phase %s free %d" , state.Phase , state.FreeRoads ) }
	apply( t , state , rng , 0 , Action{ Type: ActBuildRoad , Edge: e2 } )
	if state.Phase != PhaseMain || state.FreeRoads != 0 || state.Players[ 0 ].Roads != PiecesRoads - 2 { t.Errorf( "phase %s free %d roads %d" , state.Phase , state.FreeRoads , state.Players[ 0 ].Roads ) }
	if state.Players[ 0 ].Hand.Total() != 0 || state.Bank != ( Res{ 19 , 19 , 19 , 19 , 19 } ) { t.Error( "free roads cost something" ) }
	refused( t , state , rng , 0 , Action{ Type: ActBuildRoad , Edge: edgeBetween( state , path[ 2 ] , state.Board.Edges[ state.Board.Vertices[ path[ 2 ] ].Edges[ 0 ] ].other( path[ 2 ] ) ) } )
}

func TestVictoryPointCards( t *testing.T ) {
	state , rng := mainGame( 3 )
	settle( state , 0 , 10 , false )
	addDev( state , 0 , 1 , VictoryPoint , VictoryPoint )
	if state.Points( 0 , false ) != 1 || state.Points( 0 , true ) != 3 { t.Errorf( "points %d/%d" , state.Points( 0 , false ) , state.Points( 0 , true ) ) }
	if p := state.ViewFor( 0 ).Legal.Playable; len( p ) != 0 { t.Errorf( "playable %v" , p ) }
	refused( t , state , rng , 0 , Action{ Type: ActPlayCard , Card: VictoryPoint } )
	if state.ViewFor( 0 ).Players[ 0 ].Points != 3 || state.ViewFor( 1 ).Players[ 0 ].Points != 1 { t.Error( "view points wrong" ) }
}

// ----------------------------------------------------------- longest road

// chainSetup gives seat 0 a 5-road chain whose fourth vertex has a spare
// edge, and returns the chain, that spare edge, and its far corner.
func chainSetup( t *testing.T , state *State ) ( chain []int , spare int , far int ) {
	t.Helper()
	chain = findPath( state , 5 , nil , func( path []int ) bool {
		return len( state.Board.Vertices[ path[ 3 ] ].Edges ) == 3
	} )
	if chain == nil { t.Fatal( "no chain" ) }
	spare = -1
	for _ , e := range state.Board.Vertices[ chain[ 3 ] ].Edges {
		next := state.Board.Edges[ e ].other( chain[ 3 ] )
		if next != chain[ 2 ] && next != chain[ 4 ] { spare , far = e , next }
	}
	if spare < 0 { t.Fatal( "no spare edge" ) }
	return
}

func TestLongestRoadAward( t *testing.T ) {
	state , _ := mainGame( 3 )
	path := findPath( state , 5 , nil , nil )
	roadAlong( state , 0 , path[ :5 ] ) // four roads
	state.updateLongestRoad()
	if state.LongestRoad != -1 || state.Players[ 0 ].RoadLength != 4 { t.Fatalf( "award %d length %d with 4 roads" , state.LongestRoad , state.Players[ 0 ].RoadLength ) }
	road( state , 0 , edgeBetween( state , path[ 4 ] , path[ 5 ] ) )
	state.updateLongestRoad()
	if state.LongestRoad != 0 || state.Players[ 0 ].RoadLength != 5 || state.Points( 0 , false ) != 2 { t.Errorf( "award %d length %d points %d" , state.LongestRoad , state.Players[ 0 ].RoadLength , state.Points( 0 , false ) ) }
}

func TestLongestRoadBrokenBySettlement( t *testing.T ) {
	state , rng := mainGame( 3 )
	chain , spare , _ := chainSetup( t , state )
	roadAlong( state , 0 , chain )
	state.updateLongestRoad()
	if state.LongestRoad != 0 { t.Fatalf( "award %d" , state.LongestRoad ) }

	// Seat 1 builds on the spare road and settles in the middle of the chain.
	road( state , 1 , spare )
	state.Turn , state.Actor = 1 , 1
	state.Players[ 1 ].Hand = CostSettlement
	apply( t , state , rng , 1 , Action{ Type: ActBuildSettlement , Vertex: chain[ 3 ] } )
	if state.LongestRoad != -1 || state.Players[ 0 ].RoadLength >= LongestMin { t.Errorf( "award %d length %d after the break" , state.LongestRoad , state.Players[ 0 ].RoadLength ) }
	if state.Points( 0 , false ) != 0 { t.Errorf( "points %d" , state.Points( 0 , false ) ) }
}

func TestLongestRoadTieAndHandover( t *testing.T ) {
	state , rng := mainGame( 3 )
	chain , spare , far := chainSetup( t , state )
	avoid := map[ int ]bool{ far: true }
	for _ , v := range chain { avoid[ v ] = true }
	rival := findPath( state , 5 , avoid , nil )
	if rival == nil { t.Fatal( "no rival chain" ) }

	roadAlong( state , 0 , chain )
	state.updateLongestRoad()
	roadAlong( state , 1 , rival )
	state.updateLongestRoad()
	if state.LongestRoad != 0 { t.Fatalf( "holder lost the award on a tie: %d" , state.LongestRoad ) }

	// Break the holder: the single remaining 5-road takes the award.
	road( state , 1 , spare )
	state.Turn , state.Actor = 1 , 1
	state.Players[ 1 ].Hand = CostSettlement
	apply( t , state , rng , 1 , Action{ Type: ActBuildSettlement , Vertex: chain[ 3 ] } )
	if state.LongestRoad != 1 || state.Points( 1 , false ) != 3 { t.Errorf( "award %d points %d" , state.LongestRoad , state.Points( 1 , false ) ) }
}

func TestLongestRoadTieWithNoHolder( t *testing.T ) {
	state , _ := mainGame( 3 )
	a := findPath( state , 5 , nil , nil )
	avoid := map[ int ]bool{}
	for _ , v := range a { avoid[ v ] = true }
	b := findPath( state , 5 , avoid , nil )
	roadAlong( state , 0 , a )
	roadAlong( state , 1 , b )
	state.updateLongestRoad()
	if state.LongestRoad != -1 { t.Errorf( "tied seats: award %d" , state.LongestRoad ) }
}

// ---------------------------------------------------------------- trading

func harborVertex( state *State , resource int ) int {
	for _ , harbor := range state.Board.Harbors {
		if harbor.Resource == resource { return state.Board.Edges[ harbor.Edge ].A }
	}
	return -1
}

func TestBankTrade( t *testing.T ) {
	state , rng := mainGame( 3 )
	state.Players[ 0 ].Hand = Res{ 4 , 4 , 4 , 4 , 4 }
	// 4:1
	refused( t , state , rng , 0 , Action{ Type: ActBankTrade , Give: Res{ 3 } , Want: Res{ 0 , 1 } } )
	refused( t , state , rng , 0 , Action{ Type: ActBankTrade , Give: Res{ 4 } , Want: Res{ 0 , 2 } } )
	refused( t , state , rng , 0 , Action{ Type: ActBankTrade , Give: Res{ 4 } , Want: Res{ 1 } } ) // itself
	apply( t , state , rng , 0 , Action{ Type: ActBankTrade , Give: Res{ 4 } , Want: Res{ 0 , 1 } } )
	if state.Players[ 0 ].Hand != ( Res{ 0 , 5 , 4 , 4 , 4 } ) || state.Bank != ( Res{ 23 , 18 , 19 , 19 , 19 } ) { t.Errorf( "hand %v bank %v" , state.Players[ 0 ].Hand , state.Bank ) }

	// 3:1 with a general harbor
	general := harborVertex( state , -1 )
	state.Board.Vertices[ general ].Owner = 0
	if rates := state.Rates( 0 ); rates != ( Res{ 3 , 3 , 3 , 3 , 3 } ) { t.Fatalf( "rates %v" , rates ) }
	refused( t , state , rng , 0 , Action{ Type: ActBankTrade , Give: Res{ 0 , 4 } , Want: Res{ 0 , 0 , 1 } } ) // 4 is not a whole set at 3
	apply( t , state , rng , 0 , Action{ Type: ActBankTrade , Give: Res{ 0 , 3 } , Want: Res{ 0 , 0 , 1 } } )
	if state.Players[ 0 ].Hand != ( Res{ 0 , 2 , 5 , 4 , 4 } ) { t.Errorf( "hand %v" , state.Players[ 0 ].Hand ) }

	// 2:1 with a matching harbor
	special := harborVertex( state , Grain )
	state.Board.Vertices[ special ].Owner = 0
	if rates := state.Rates( 0 ); rates != ( Res{ 3 , 3 , 3 , 2 , 3 } ) { t.Fatalf( "rates %v" , rates ) }
	refused( t , state , rng , 0 , Action{ Type: ActBankTrade , Give: Res{ 0 , 0 , 0 , 1 } , Want: Res{ 0 , 1 } } ) // 1 is not a set
	refused( t , state , rng , 0 , Action{ Type: ActBankTrade , Give: Res{ 0 , 0 , 0 , 2 } , Want: Res{ 0 , 1 , 1 } } ) // credit 1, asks 2
	apply( t , state , rng , 0 , Action{ Type: ActBankTrade , Give: Res{ 0 , 0 , 0 , 2 } , Want: Res{ 0 , 0 , 0 , 0 , 1 } } )
	if state.Players[ 0 ].Hand != ( Res{ 0 , 2 , 5 , 2 , 5 } ) { t.Errorf( "hand %v" , state.Players[ 0 ].Hand ) }

	// the grain harbor gives nothing on other resources
	refused( t , state , rng , 0 , Action{ Type: ActBankTrade , Give: Res{ 0 , 0 , 2 } , Want: Res{ 1 } } )
}

func TestBankTradeBankEmpty( t *testing.T ) {
	state , rng := mainGame( 3 )
	state.Players[ 0 ].Hand = Res{ 4 }
	state.Bank[ Ore ] = 0
	refused( t , state , rng , 0 , Action{ Type: ActBankTrade , Give: Res{ 4 } , Want: Res{ 0 , 0 , 0 , 0 , 1 } } )
}

func TestPlayerTrade( t *testing.T ) {
	state , rng := mainGame( 4 )
	state.Players[ 0 ].Hand = Res{ 2 , 0 , 0 , 0 , 0 }
	state.Players[ 1 ].Hand = Res{ 0 , 3 , 0 , 0 , 0 }
	state.Players[ 2 ].Hand = Res{ 0 , 0 , 0 , 0 , 5 }
	state.Players[ 3 ].Hand = Res{ 0 , 1 , 0 , 0 , 0 }

	refused( t , state , rng , 0 , Action{ Type: ActOfferTrade , Give: Res{ 3 } , Want: Res{ 0 , 1 } } ) // does not hold 3
	refused( t , state , rng , 0 , Action{ Type: ActOfferTrade , Give: Res{ 1 } , Want: Res{ 1 } } )
	refused( t , state , rng , 0 , Action{ Type: ActOfferTrade , Give: Res{ 1 } , Want: Res{} } )
	apply( t , state , rng , 0 , Action{ Type: ActOfferTrade , Give: Res{ 1 } , Want: Res{ 0 , 1 } } )
	if state.Trade == nil || state.Trade.From != 0 || len( state.Trade.Responses ) != 4 { t.Fatalf( "trade %+v" , state.Trade ) }
	if !state.ViewFor( 1 ).Legal.CanRespond || state.ViewFor( 0 ).Legal.CanRespond { t.Error( "CanRespond wrong" ) }

	refused( t , state , rng , 0 , Action{ Type: ActRespondTrade , Answer: "accept" } )  // own offer
	refused( t , state , rng , 2 , Action{ Type: ActRespondTrade , Answer: "accept" } )  // has no brick
	refused( t , state , rng , 1 , Action{ Type: ActRespondTrade , Answer: "maybe" } )
	apply( t , state , rng , 2 , Action{ Type: ActRespondTrade , Answer: "decline" } )
	apply( t , state , rng , 1 , Action{ Type: ActRespondTrade , Answer: "accept" } )
	refused( t , state , rng , 0 , Action{ Type: ActAcceptTrade , Target: 2 } ) // declined
	refused( t , state , rng , 0 , Action{ Type: ActAcceptTrade , Target: 3 } ) // silent
	refused( t , state , rng , 1 , Action{ Type: ActAcceptTrade , Target: 0 } ) // not the offerer
	apply( t , state , rng , 0 , Action{ Type: ActAcceptTrade , Target: 1 } )
	if state.Players[ 0 ].Hand != ( Res{ 1 , 1 } ) || state.Players[ 1 ].Hand != ( Res{ 1 , 2 } ) || state.Trade != nil { t.Errorf( "hands %v %v trade %v" , state.Players[ 0 ].Hand , state.Players[ 1 ].Hand , state.Trade ) }
}

func TestPlayerTradeCounterTerms( t *testing.T ) {
	state , rng := mainGame( 3 )
	state.Players[ 0 ].Hand = Res{ 2 }
	state.Players[ 1 ].Hand = Res{ 0 , 2 , 1 }
	apply( t , state , rng , 0 , Action{ Type: ActOfferTrade , Give: Res{ 1 } , Want: Res{ 0 , 1 } } )
	// Counter terms are from the offerer's side: offerer gives 2 wood, wants 2 brick.
	refused( t , state , rng , 1 , Action{ Type: ActRespondTrade , Answer: "counter" , Give: Res{ 2 } , Want: Res{ 0 , 3 } } ) // cannot pay 3
	refused( t , state , rng , 1 , Action{ Type: ActRespondTrade , Answer: "counter" , Give: Res{ 2 } , Want: Res{ 2 } } )
	apply( t , state , rng , 1 , Action{ Type: ActRespondTrade , Answer: "counter" , Give: Res{ 2 } , Want: Res{ 0 , 2 } } )
	apply( t , state , rng , 0 , Action{ Type: ActAcceptTrade , Target: 1 } )
	if state.Players[ 0 ].Hand != ( Res{ 0 , 2 } ) || state.Players[ 1 ].Hand != ( Res{ 2 , 0 , 1 } ) { t.Errorf( "hands %v %v" , state.Players[ 0 ].Hand , state.Players[ 1 ].Hand ) }
}

func TestCancelTrade( t *testing.T ) {
	state , rng := mainGame( 3 )
	state.Players[ 0 ].Hand = Res{ 1 }
	refused( t , state , rng , 0 , Action{ Type: ActCancelTrade } )
	apply( t , state , rng , 0 , Action{ Type: ActOfferTrade , Give: Res{ 1 } , Want: Res{ 0 , 1 } } )
	apply( t , state , rng , 0 , Action{ Type: ActCancelTrade } )
	if state.Trade != nil { t.Error( "trade still open" ) }
	refused( t , state , rng , 1 , Action{ Type: ActRespondTrade , Answer: "accept" } )
}

func TestNoOfferOnPairedTurn( t *testing.T ) {
	state , rng := mainGame( 5 )
	state.Players[ 3 ].Hand = Res{ 1 }
	state.Paired , state.Actor = true , 3
	refused( t , state , rng , 3 , Action{ Type: ActOfferTrade , Give: Res{ 1 } , Want: Res{ 0 , 1 } } )
	if state.ViewFor( 3 ).Legal.CanOffer { t.Error( "CanOffer on a paired turn" ) }
	state.Players[ 3 ].Hand = Res{ 4 }
	apply( t , state , rng , 3 , Action{ Type: ActBankTrade , Give: Res{ 4 } , Want: Res{ 0 , 1 } } ) // bank is fine
}

// -------------------------------------------------------------- turn flow

func TestEndTurn( t *testing.T ) {
	state , rng := mainGame( 4 )
	state.Turn , state.Actor = 3 , 3
	state.Dice = [ 2 ]int{ 3 , 4 }
	state.Trade = &Trade{}
	apply( t , state , rng , 3 , Action{ Type: ActEndTurn } )
	if state.Turn != 0 || state.Actor != 0 || state.TurnNo != 4 || state.Phase != PhaseRoll || state.Rolled || state.Paired || state.Trade != nil || state.Dice != ( [ 2 ]int{} ) {
		t.Errorf( "turn %d actor %d turnNo %d phase %s rolled %v" , state.Turn , state.Actor , state.TurnNo , state.Phase , state.Rolled )
	}
	if !state.ViewFor( 0 ).Legal.CanRoll { t.Error( "next player cannot roll" ) }
}

func TestPairedTurn( t *testing.T ) {
	for turn := 0; turn < 5; turn++ {
		state , rng := mainGame( 5 )
		state.Turn , state.Actor = turn , turn
		turnNo := state.TurnNo
		apply( t , state , rng , turn , Action{ Type: ActEndTurn } )
		pair := ( turn + 3 ) % 5
		if !state.Paired || state.Actor != pair || state.Phase != PhaseMain || state.Turn != turn || state.TurnNo != turnNo {
			t.Fatalf( "turn %d: paired %v actor %d phase %s turn %d" , turn , state.Paired , state.Actor , state.Phase , state.Turn )
		}
		refused( t , state , rng , turn , Action{ Type: ActEndTurn } )
		apply( t , state , rng , pair , Action{ Type: ActEndTurn } )
		next := ( turn + 1 ) % 5
		if state.Paired || state.Turn != next || state.Actor != next || state.TurnNo != turnNo + 1 || state.Phase != PhaseRoll {
			t.Fatalf( "turn %d: after pair paired %v turn %d actor %d turnNo %d phase %s" , turn , state.Paired , state.Turn , state.Actor , state.TurnNo , state.Phase )
		}
	}
}

func TestPairedPlayerCannotRoll( t *testing.T ) {
	state , rng := mainGame( 6 )
	apply( t , state , rng , 0 , Action{ Type: ActEndTurn } )
	refused( t , state , rng , 3 , Action{ Type: ActRoll } )
}

// ---------------------------------------------------------------- winning

// ownPlain gives seat n settlements on vertices with no harbor, so the bank
// rates stay at 4:1.
func ownPlain( state *State , seat int , n int ) {
	for v := 0; v < len( state.Board.Vertices ) && n > 0; v++ {
		if state.Board.Vertices[ v ].Harbor < 0 { state.Board.Vertices[ v ].Owner = seat; n-- }
	}
}

func TestWinningWithHiddenCards( t *testing.T ) {
	state , rng := mainGame( 3 )
	ownPlain( state , 0 , 9 )
	state.Players[ 0 ].Hand = Res{ 4 }
	if state.Points( 0 , false ) != 9 { t.Fatalf( "points %d" , state.Points( 0 , false ) ) }
	apply( t , state , rng , 0 , Action{ Type: ActBankTrade , Give: Res{ 4 } , Want: Res{ 0 , 1 } } )
	if state.Phase != PhaseMain { t.Fatal( "won with 9 points" ) }
	addDev( state , 0 , 1 , VictoryPoint )
	state.Players[ 0 ].Hand = Res{ 4 }
	apply( t , state , rng , 0 , Action{ Type: ActBankTrade , Give: Res{ 4 } , Want: Res{ 0 , 1 } } )
	if state.Phase != PhaseFinished || state.Winner != 0 { t.Fatalf( "phase %s winner %d" , state.Phase , state.Winner ) }
	version := state.Version
	for _ , action := range []Action{ { Type: ActEndTurn } , { Type: ActRoll } , { Type: ActBuyCard } , { Type: ActDiscard } , { Type: ActRespondTrade , Answer: "accept" } } {
		for seat := 0; seat < 3; seat++ { refused( t , state , rng , seat , action ) }
	}
	if state.Version != version { t.Error( "version moved after the end" ) }
}

func TestWinByBuying( t *testing.T ) {
	state , rng := mainGame( 3 )
	ownPlain( state , 0 , 9 )
	state.Deck = []string{ VictoryPoint }
	state.Players[ 0 ].Hand = CostCard
	apply( t , state , rng , 0 , Action{ Type: ActBuyCard } )
	if state.Phase != PhaseFinished || state.Winner != 0 { t.Errorf( "phase %s winner %d" , state.Phase , state.Winner ) }
}

func TestViewHidesOthers( t *testing.T ) {
	state , rng := mainGame( 3 )
	state.Players[ 0 ].Hand = Res{ 1 , 2 , 3 , 0 , 0 }
	state.Players[ 1 ].Hand = Res{ 0 , 0 , 0 , 4 , 5 }
	addDev( state , 0 , 1 , VictoryPoint , Knight )
	addDev( state , 1 , 1 , Monopoly )
	view := state.ViewFor( 0 )
	if view.Players[ 0 ].Hand == nil || *view.Players[ 0 ].Hand != state.Players[ 0 ].Hand || len( view.Players[ 0 ].Dev ) != 2 { t.Error( "own hand or cards hidden" ) }
	if view.Players[ 1 ].Hand != nil || view.Players[ 1 ].Dev != nil { t.Error( "other seat's hand or cards shown" ) }
	if view.Players[ 1 ].Cards != 9 || view.Players[ 1 ].DevCount != 1 { t.Errorf( "counts %d %d" , view.Players[ 1 ].Cards , view.Players[ 1 ].DevCount ) }
	if view.Legal == nil { t.Error( "no legal for a player" ) }
	spectator := state.ViewFor( -1 )
	for _ , row := range spectator.Players {
		if row.Hand != nil || row.Dev != nil { t.Error( "spectator sees a hand" ) }
	}
	if spectator.Legal != nil { t.Error( "spectator has legal moves" ) }
	if view.DeckCount != len( state.Deck ) || view.Version != state.Version { t.Error( "view header wrong" ) }
	if view.Costs.City != CostCity || spectator.Costs.Road != CostRoad { t.Error( "view costs wrong" ) }
	if view.Pieces.Roads != PiecesRoads || view.Pieces.Cities != PiecesCities { t.Error( "view piece limits wrong" ) }

	state.Phase = PhaseFinished
	state.Winner = 0
	after := state.ViewFor( 1 )
	if len( after.Players[ 0 ].Dev ) != 2 || len( after.Players[ 1 ].Dev ) != 1 { t.Error( "cards not revealed at the end" ) }
	if after.Players[ 0 ].Points != 1 { t.Errorf( "points after the end %d" , after.Players[ 0 ].Points ) }
	if after.Players[ 0 ].Hand != nil { t.Error( "hand shown after the end" ) }
	_ = rng
}

// ---------------------------------------------------------------- options

// houseRules is standard-board options with the given win points and discard
// limit, so Normalize keeps them.
func houseRules( win int , limit int ) ( options Options ) {
	options = Options{ Board: BoardStandard , WinPoints: win , DiscardLimit: limit , Paired: true }
	return
}

func TestHugeBoard( t *testing.T ) {
	for seed := uint64( 0 ); seed < 20; seed++ {
		board := NewBoard( rand.New( rand.NewPCG( seed , 2 ) ) , BoardHuge )
		if len( board.Hexes ) != 37 { t.Fatalf( "hexes %d want 37" , len( board.Hexes ) ) }
		if len( board.Harbors ) != 12 { t.Fatalf( "harbors %d want 12" , len( board.Harbors ) ) }
		counts := map[ string ]int{}
		numbers := []int{}
		for _ , hex := range board.Hexes {
			counts[ hex.Terrain ]++
			if hex.Terrain != Desert { numbers = append( numbers , hex.Number ) }
		}
		for _ , name := range []string{ Forest , Pasture , Fields , Hills , Mountains } {
			if counts[ name ] != 7 { t.Errorf( "seed %d: %s %d want 7" , seed , name , counts[ name ] ) }
		}
		if counts[ Desert ] != 2 { t.Errorf( "seed %d: deserts %d want 2" , seed , counts[ Desert ] ) }
		if len( numbers ) != 35 { t.Fatalf( "seed %d: %d numbered hexes want 35" , seed , len( numbers ) ) }
		sort.Ints( numbers )
		want := append( []int{} , hugeLayout.numbers... )
		sort.Ints( want )
		for i := range want {
			if numbers[ i ] != want[ i ] { t.Fatalf( "seed %d: numbers %v want %v" , seed , numbers , want ) }
		}
		checkDeserts( t , board , 2 )
	}
}

func TestBoardsAreWellFormed( t *testing.T ) {
	for _ , size := range []string{ BoardStandard , BoardLarge , BoardHuge } {
		board := NewBoard( newRng() , size )
		for i , vertex := range board.Vertices {
			if len( vertex.Hexes ) < 1 || len( vertex.Hexes ) > 3 { t.Errorf( "%s: vertex %d touches %d hexes" , size , i , len( vertex.Hexes ) ) }
		}
		for i , edge := range board.Edges {
			if len( edge.Hexes ) < 1 || len( edge.Hexes ) > 2 { t.Errorf( "%s: edge %d touches %d hexes" , size , i , len( edge.Hexes ) ) }
		}
		corners := map[ int ]bool{}
		points := map[ [ 2 ]int ]bool{}
		for _ , hex := range board.Hexes {
			for corner , index := range hex.Vertices {
				corners[ index ] = true
				offset := cornerOffsets[ corner ]
				points[ [ 2 ]int{ hex.X + offset[ 0 ] , hex.Y + offset[ 1 ] } ] = true
			}
		}
		if len( board.Vertices ) != len( corners ) || len( board.Vertices ) != len( points ) {
			t.Errorf( "%s: %d vertices, %d unique corner indexes, %d unique points" , size , len( board.Vertices ) , len( corners ) , len( points ) )
		}
	}
}

func TestNormalize( t *testing.T ) {
	three := Options{}.Normalize( 3 )
	if three.Board != BoardStandard || three.WinPoints != 10 || three.DiscardLimit != 7 || !three.Paired || three.FriendlyRobber {
		t.Errorf( "3 seats: %+v" , three )
	}
	five := Options{}.Normalize( 5 )
	if five.Board != BoardLarge || five.WinPoints != 10 || five.DiscardLimit != 7 || !five.Paired { t.Errorf( "5 seats: %+v" , five )  }
	if got := houseRules( 30 , 7 ).Normalize( 3 ).WinPoints; got != WinMax { t.Errorf( "win 30 -> %d want 22" , got ) }
	if got := houseRules( 3 , 7 ).Normalize( 3 ).WinPoints; got != 8 { t.Errorf( "win 3 -> %d want 8" , got ) }
	if got := houseRules( 0 , 0 ).Normalize( 3 ); got.WinPoints != 10 || got.DiscardLimit != 7 { t.Errorf( "zeros -> %+v" , got ) }
	if got := houseRules( 10 , 20 ).Normalize( 3 ).DiscardLimit; got != 12 { t.Errorf( "discard 20 -> %d want 12" , got ) }
	if got := houseRules( 10 , 2 ).Normalize( 3 ).DiscardLimit; got != 7 { t.Errorf( "discard 2 -> %d want 7" , got ) }
	if got := ( Options{ Board: "tiny" , WinPoints: 10 , DiscardLimit: 7 } ).Normalize( 6 ).Board; got != BoardStandard { t.Errorf( "invalid board -> %q" , got ) }
	if ValidBoard( "tiny" ) || !ValidBoard( BoardHuge ) { t.Error( "ValidBoard wrong" ) }
	kept := ( Options{ Board: BoardLarge , Paired: false , FriendlyRobber: true } ).Normalize( 6 )
	if kept.Paired || !kept.FriendlyRobber || kept.Board != BoardLarge { t.Errorf( "explicit options changed: %+v" , kept ) }
}

func TestNewUsesOptions( t *testing.T ) {
	huge := New( newRng() , seatList( 3 ) , Options{ Board: BoardHuge } )
	if len( huge.Board.Hexes ) != 37 { t.Errorf( "huge hexes %d" , len( huge.Board.Hexes ) ) }
	if huge.Bank != ( Res{ 24 , 24 , 24 , 24 , 24 } ) { t.Errorf( "huge bank %v" , huge.Bank ) }
	if len( huge.Deck ) != 34 { t.Errorf( "huge deck %d" , len( huge.Deck ) ) }
	if huge.Options.Board != BoardHuge || huge.Options.WinPoints != 10 { t.Errorf( "options not stored normalized: %+v" , huge.Options ) }
	standard := New( newRng() , seatList( 3 ) , Options{} )
	if len( standard.Board.Hexes ) != 19 || standard.Bank != ( Res{ 19 , 19 , 19 , 19 , 19 } ) { t.Errorf( "standard hexes %d bank %v" , len( standard.Board.Hexes ) , standard.Bank ) }
}

func TestWinPointsOption( t *testing.T ) {
	state , rng := mainGame( 3 )
	state.Options = houseRules( 12 , 7 )
	ownPlain( state , 0 , 10 )
	state.Players[ 0 ].Hand = Res{ 4 }
	apply( t , state , rng , 0 , Action{ Type: ActBankTrade , Give: Res{ 4 } , Want: Res{ 0 , 1 } } )
	if state.Phase == PhaseFinished || state.Winner != -1 { t.Fatalf( "won with 10 of 12 points: phase %s winner %d" , state.Phase , state.Winner ) }
	ownPlain( state , 0 , 12 )
	if state.Points( 0 , false ) != 12 { t.Fatalf( "points %d" , state.Points( 0 , false ) ) }
	state.Players[ 0 ].Hand = Res{ 4 }
	apply( t , state , rng , 0 , Action{ Type: ActBankTrade , Give: Res{ 4 } , Want: Res{ 0 , 1 } } )
	if state.Phase != PhaseFinished || state.Winner != 0 { t.Errorf( "phase %s winner %d at 12 points" , state.Phase , state.Winner ) }
}

func TestDiscardLimitOption( t *testing.T ) {
	rolled := func( options Options , hands ...int ) *State {
		state , _ := mainGame( 3 )
		state.Options = options
		state.Phase = PhaseRoll
		state.Rolled = false
		for seat , cards := range hands { state.Players[ seat + 1 ].Hand = Res{ cards } }
		apply( t , state , rngRolling( t , 7 ) , 0 , Action{ Type: ActRoll } )
		return state
	}
	state := rolled( houseRules( 10 , 9 ) , 8 )
	if state.Phase != PhaseRobber || state.Players[ 1 ].Discard != 0 { t.Errorf( "limit 9, 8 cards: phase %s discard %d" , state.Phase , state.Players[ 1 ].Discard ) }
	state = rolled( houseRules( 10 , 9 ) , 9 )
	if state.Phase != PhaseRobber { t.Errorf( "limit 9, 9 cards: phase %s" , state.Phase ) }
	state = rolled( houseRules( 10 , 9 ) , 10 )
	if state.Phase != PhaseDiscard || state.Players[ 1 ].Discard != 5 { t.Errorf( "limit 9, 10 cards: phase %s discard %d" , state.Phase , state.Players[ 1 ].Discard ) }
	state = rolled( Options{} , 8 )
	if state.Phase != PhaseDiscard || state.Players[ 1 ].Discard != 4 { t.Errorf( "default, 8 cards: phase %s discard %d" , state.Phase , state.Players[ 1 ].Discard ) }
}

func TestFriendlyRobber( t *testing.T ) {
	friendly := func( on bool ) ( state *State , rng *rand.Rand , hex int ) {
		state , rng = mainGame( 3 )
		state.Options = houseRules( 10 , 7 )
		state.Options.FriendlyRobber = on
		state.Phase = PhaseRobber
		state.Steps = []string{ PhaseMain }
		hex = calmHex( state )
		settle( state , 1 , state.Board.Hexes[ hex ].Vertices[ 0 ] , false )
		state.Players[ 1 ].Hand = Res{ 2 }
		return
	}
	contains := func( list []int , hex int ) ( found bool ) {
		for _ , item := range list { if item == hex { found = true } }
		return
	}

	// A rival with 2 points or fewer is left alone.
	state , rng , hex := friendly( true )
	if !state.Spared( 1 ) || state.Spared( 0 ) { t.Fatal( "Spared wrong for a 1 point rival and the actor" ) }
	if legal := state.ViewFor( 0 ).Legal.Robber; contains( legal , hex ) || len( legal ) == 0 { t.Errorf( "hex %d with a spared rival is legal: %v" , hex , legal ) }
	refused( t , state , rng , 0 , Action{ Type: ActMoveRobber , Hex: hex } )
	if state.Board.Robber == hex { t.Error( "robber moved onto a spared rival" ) }
	if v := state.victims( hex ); len( v ) != 0 { t.Errorf( "victims %v include a spared rival" , v ) }
	// A hex elsewhere is fine.
	other := -1
	for _ , spot := range state.robberSpots() { other = spot; break }
	apply( t , state , rng , 0 , Action{ Type: ActMoveRobber , Hex: other } )

	// 3 points is not spared.
	state , rng , hex = friendly( true )
	settle( state , 1 , state.Board.Hexes[ hex ].Vertices[ 2 ] , false )
	settle( state , 1 , state.Board.Hexes[ hex ].Vertices[ 4 ] , false )
	if state.Spared( 1 ) { t.Fatal( "3 points is spared" ) }
	if !contains( state.ViewFor( 0 ).Legal.Robber , hex ) { t.Error( "hex of a 3 point rival is not legal" ) }
	if v := state.victims( hex ); len( v ) != 1 || v[ 0 ] != 1 { t.Errorf( "victims %v want [1]" , v ) }
	apply( t , state , rng , 0 , Action{ Type: ActMoveRobber , Hex: hex } )
	if state.Board.Robber != hex { t.Error( "robber did not move" ) }

	// Friendly robber off: nothing is excluded.
	state , _ , hex = friendly( false )
	legal := state.ViewFor( 0 ).Legal.Robber
	if len( legal ) != len( state.Board.Hexes ) - 1 || !contains( legal , hex ) { t.Errorf( "%d legal hexes, want %d with hex %d" , len( legal ) , len( state.Board.Hexes ) - 1 , hex ) }
	if v := state.victims( hex ); len( v ) != 1 { t.Errorf( "victims %v want one" , v ) }

	// When every other hex would be excluded, all of them are allowed.
	state , rng , _ = friendly( true )
	state.Board.Hexes = state.Board.Hexes[ :3 ]
	state.Board.Robber = 0
	for i := range state.Board.Vertices { state.Board.Vertices[ i ].Owner = -1 }
	settle( state , 1 , state.Board.Hexes[ 1 ].Vertices[ 0 ] , false )
	settle( state , 2 , state.Board.Hexes[ 2 ].Vertices[ 3 ] , false )
	if spots := state.robberSpots(); len( spots ) != 2 || spots[ 0 ] != 1 || spots[ 1 ] != 2 { t.Errorf( "fallback spots %v want [1 2]" , spots ) }
	apply( t , state , rng , 0 , Action{ Type: ActMoveRobber , Hex: 1 } )
	if state.Board.Robber != 1 { t.Error( "fallback move refused" ) }
}

func TestPairedOption( t *testing.T ) {
	off := Options{ Board: BoardLarge , WinPoints: 10 , DiscardLimit: 7 , Paired: false }
	state , rng := mainGame( 6 )
	state.Options = off
	if state.Large() { t.Fatal( "Large() true with Paired off" ) }
	apply( t , state , rng , 0 , Action{ Type: ActEndTurn } )
	if state.Paired || state.Turn != 1 || state.Actor != 1 || state.Phase != PhaseRoll || state.TurnNo != 4 {
		t.Errorf( "paired off: paired %v turn %d actor %d phase %s turnNo %d" , state.Paired , state.Turn , state.Actor , state.Phase , state.TurnNo )
	}
	state , rng = mainGame( 6 )
	state.Options = off
	state.Options.Paired = true
	if !state.Large() { t.Fatal( "Large() false with Paired on" ) }
	apply( t , state , rng , 0 , Action{ Type: ActEndTurn } )
	if !state.Paired || state.Actor != 3 || state.Turn != 0 || state.Phase != PhaseMain { t.Errorf( "paired on: paired %v actor %d turn %d phase %s" , state.Paired , state.Actor , state.Turn , state.Phase ) }
}

func TestEndGame( t *testing.T ) {
	state , rng := mainGame( 3 )
	state.Trade = &Trade{}
	version , logged := state.Version , len( state.Log )
	EndGame( state )
	if state.Phase != PhaseFinished || state.Winner != -1 || state.Trade != nil { t.Errorf( "phase %s winner %d trade %v" , state.Phase , state.Winner , state.Trade )  }
	if state.Version != version + 1 { t.Errorf( "version %d want %d" , state.Version , version + 1 ) }
	if len( state.Log ) != logged + 1 || state.Log[ len( state.Log ) - 1 ].Kind != "ended" { t.Errorf( "log %v" , state.Log[ len( state.Log ) - 1: ] ) }
	EndGame( state )
	if state.Version != version + 1 || len( state.Log ) != logged + 1 { t.Errorf( "second EndGame changed state: version %d log %d" , state.Version , len( state.Log ) ) }
	refused( t , state , rng , 0 , Action{ Type: ActEndTurn } )
}

func TestOldStateWithoutOptions( t *testing.T ) {
	for _ , n := range []int{ 3 , 4 , 5 , 6 } {
		state , _ := newGame( n )
		raw , err := json.Marshal( state )
		if err != nil { t.Fatal( err ) }
		old := &State{}
		if err = json.Unmarshal( raw , old ); err != nil { t.Fatal( err ) }
		old.Options = Options{}
		if got , want := old.Rules() , DefaultOptions( n ); !reflect.DeepEqual( got , want ) { t.Errorf( "%d players: rules %+v want %+v" , n , got , want ) }
		if old.Large() != ( n >= 5 ) { t.Errorf( "%d players: Large() %v" , n , old.Large() ) }
	}
}
