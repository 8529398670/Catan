package engine

import (
	json "encoding/json"
	flag "flag"
	fmt "fmt"
	rand "math/rand/v2"
	reflect "reflect"
	strings "strings"
	sync "sync"
	testing "testing"
)

// moveTables is a table of every kind the game has: each map, scenario,
// variant and pair, with and without Cities & Knights where they combine.
func moveTables() ( tables []moveTable ) {
	add := func( seats int , options Options ) {
		if Clash( options , seats ) != "" { return }
		options.Board = BoardStandard
		if seats > 4 { options.Board = BoardLarge }
		options.WinPoints , options.DiscardLimit , options.Paired = UsualPoints( options ) , HandLimit , !options.Building
		tables = append( tables , moveTable{ seats , options } )
	}
	setup := SetupRulesNow()
	add( 6 , Options{} )
	add( 5 , Options{ Building: true } )
	add( 4 , Options{ Fixed: true , Ports: true , Events: true } )
	for _ , cities := range []bool{ false , true } {
		add( 4 , Options{ Cities: cities } )
		add( 2 , Options{ Cities: cities , Duel: true } )
		for _ , sea := range setup.Sea {
			add( 4 , Options{ Cities: cities , Sea: sea.ID } )
			for _ , scenario := range setup.Scenarios { add( 4 , Options{ Cities: cities , Sea: sea.ID , Scenarios: []string{ scenario.ID } } ) }
		}
		for _ , scenario := range setup.Scenarios {
			add( 4 , Options{ Cities: cities , Scenarios: []string{ scenario.ID } } )
			add( 2 , Options{ Cities: cities , Duel: true , Scenarios: []string{ scenario.ID } } )
			for _ , other := range setup.Scenarios {
				if other.ID > scenario.ID { add( 4 , Options{ Cities: cities , Scenarios: []string{ scenario.ID , other.ID } } ) }
			}
		}
	}
	add( 4 , Options{ Scenarios: []string{ ScenarioFishing , ScenarioRivers , ScenarioTrains , ScenarioBarbarians , ScenarioCommerce } } )
	return
}

type moveTable struct {
	seats   int
	options Options
}

func actionOf( t *testing.T , args map[ string ]any ) ( action Action ) {
	t.Helper()
	raw , err := json.Marshal( args )
	if err != nil { t.Fatal( err ) }
	if err = json.Unmarshal( raw , &action ); err != nil { t.Fatal( err ) }
	return
}

func copyOf( t *testing.T , state *State ) ( result *State ) {
	t.Helper()
	log := state.Log
	state.Log = nil
	raw , err := json.Marshal( state )
	state.Log = log
	if err != nil { t.Fatal( err ) }
	result = &State{}
	if err = json.Unmarshal( raw , result ); err != nil { t.Fatal( err ) }
	return
}

// offers is whether one of the moves is this action: spelled out, or
// open-ended with the same fixed parts.
func offers( t *testing.T , moves []Move , action Action ) ( result bool ) {
	t.Helper()
	raw , _ := json.Marshal( action )
	sent := map[ string ]any{}
	json.Unmarshal( raw , &sent )
	for _ , move := range moves {
		raw , _ = json.Marshal( move.Args )
		args := map[ string ]any{}
		json.Unmarshal( raw , &args )
		same := true
		for name , value := range args {
			if name != "choice" && !reflect.DeepEqual( sent[ name ] , value ) { same = false }
		}
		if same { return true }
	}
	return
}

// Games on every kind of table: what the list offers, the rules allow, and
// whatever a bot plays, the list offered. The second game on each table is a
// wild one, which goes where no bot would. -moves.length plays them longer.
var movesLength = flag.Int( "moves.length" , 150 , "moves played in each game of TestMovesAreWhatTheRulesAllow" )

func TestMovesAreWhatTheRulesAllow( t *testing.T ) {
	var lock sync.Mutex
	seen := map[ string ]int{}
	tables := moveTables()
	t.Run( "tables" , func( t *testing.T ) {
		for index , table := range tables {
			for game , wild := range []bool{ false , true } {
				t.Run( fmt.Sprintf( "%d-%s-%d" , index , strings.Join( table.options.Scenarios , "+" ) , game ) , func( t *testing.T ) {
					t.Parallel()
					tried := playMoves( t , table , uint64( index ) + 1 , wild )
					lock.Lock()
					defer lock.Unlock()
					for kind , count := range tried { seen[ kind ] += count }
				} )
			}
		}
	} )
	t.Logf( "%d tables, moves tried: %v" , len( tables ) , seen )
}

func playMoves( t *testing.T , table moveTable , seed uint64 , wild bool ) ( tried map[ string ]int ) {
	tried = map[ string ]int{}
	rng := rand.New( rand.NewPCG( seed , 77 ) )
	state := New( rng , seatList( table.seats ) , table.options )
	bots := make( []bool , table.seats )
	for i := range bots { bots[ i ] = true }
	for n := 0; n < *movesLength && state.Phase != PhaseFinished && !t.Failed(); n++ {
		seat , action , ok := BotNext( state , bots )
		if !ok { t.Fatalf( "%+v: nobody can move in %s" , table.options , state.Phase ) }
		view := state.ViewFor( seat )
		moves := view.Moves()
		if len( moves ) == 0 || !view.MustAct() { t.Fatalf( "%+v: seat %d has %d moves in %s, must act %v" , table.options , seat , len( moves ) , state.Phase , view.MustAct() ) }
		// The bank may be given several sets at once; the list has one.
		if action.Type != ActBankTrade && !offers( t , moves , action ) { t.Errorf( "%+v: a bot played %+v in %s, which the list lacks" , table.options , action , state.Phase ) }
		// One move of a kind picked at random, so that the many places for a
		// road do not crowd the rest out.
		kinds := map[ string ][]Move{}
		names := []string{}
		for _ , move := range moves {
			kind := move.Args[ "type" ].( string )
			if kinds[ kind ] == nil { names = append( names , kind ) }
			kinds[ kind ] = append( kinds[ kind ] , move )
		}
		kind := names[ rng.IntN( len( names ) ) ]
		move := kinds[ kind ][ rng.IntN( len( kinds[ kind ] ) ) ]
		tried[ kind ]++
		if len( move.Needs ) == 0 {
			if err := Apply( copyOf( t , state ) , rand.New( rand.NewPCG( 1 , uint64( n ) ) ) , seat , actionOf( t , move.Args ) ); err != nil {
				t.Errorf( "%+v: %v offered in %s, refused: %v" , table.options , move.Args , state.Phase , err )
			}
			if wild && kind != ActEndTurn && rng.IntN( 2 ) == 0 { action = actionOf( t , move.Args ) }
		}
		if err := Apply( state , rng , seat , action ); err != nil {
			if err = Apply( state , rng , seat , BotFallback( state , seat ) ); err != nil { t.Fatalf( "%+v: %v" , table.options , err ) }
		}
	}
	return
}

func TestSpectatorsAndIdleSeatsHaveNoMoves( t *testing.T ) {
	state , _ := mainGame( 3 )
	watching := state.ViewFor( -1 )
	idle := state.ViewFor( ( state.Actor + 1 ) % 3 )
	if len( watching.Moves() ) > 0 || watching.MustAct() { t.Fatalf( "a spectator was offered moves" ) }
	if len( idle.Moves() ) > 0 || idle.MustAct() { t.Fatalf( "a waiting player was offered moves" ) }
}
