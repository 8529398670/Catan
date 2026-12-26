package narrator

import (
	json "encoding/json"
	fmt "fmt"
	rand "math/rand/v2"
	os "os"
	regexp "regexp"
	strings "strings"
	testing "testing"

	engine "settlers/server/engine"
	language "settlers/server/language"
)

func words( t *testing.T ) ( lang *language.Language ) {
	t.Helper()
	raw , err := os.ReadFile( "../../config/language.yaml" )
	if err != nil { t.Fatal( err ) }
	if lang , err = language.Parse( raw ); err != nil { t.Fatal( err ) }
	return
}

func tables() ( list []engine.Options ) {
	setup := engine.SetupRulesNow()
	for _ , cities := range []bool{ false , true } {
		list = append( list , engine.Options{ Cities: cities } , engine.Options{ Cities: cities , Duel: true } , engine.Options{ Cities: cities , Events: true , Ports: true } )
		for _ , sea := range setup.Sea { list = append( list , engine.Options{ Cities: cities , Sea: sea.ID } ) }
		for _ , scenario := range setup.Scenarios { list = append( list , engine.Options{ Cities: cities , Scenarios: []string{ scenario.ID } } ) }
	}
	list = append( list , engine.Options{ Scenarios: []string{ engine.ScenarioFishing , engine.ScenarioRivers , engine.ScenarioTrains , engine.ScenarioBarbarians , engine.ScenarioCommerce } } )
	return
}

var hole = regexp.MustCompile( `\{[a-z_0-9]*\}` )

// Whole games on every kind of table: every move offered in words comes back
// as itself, no two places share a name, and no text has a hole in it.
func TestWordsRoundTrip( t *testing.T ) {
	lang := words( t )
	for index , options := range tables() {
		seats := 4
		if options.Duel { seats = 2 }
		if engine.Clash( options , seats ) != "" { continue }
		options.Board = engine.BoardStandard
		options.WinPoints , options.DiscardLimit , options.Paired = engine.UsualPoints( options ) , engine.HandLimit , true
		t.Run( fmt.Sprintf( "%d-%s-%s-%v" , index , options.Sea , strings.Join( options.Scenarios , "+" ) , options.Cities ) , func( t *testing.T ) {
			t.Parallel()
			play( t , lang , options , seats , uint64( index ) + 11 )
		} )
	}
}

func play( t *testing.T , lang *language.Language , options engine.Options , seats int , seed uint64 ) {
	infos := []engine.SeatInfo{}
	for seat := range seats { infos = append( infos , engine.SeatInfo{ UserID: uint64( seat ) + 1 , Name: fmt.Sprintf( "Bot %d" , seat + 1 ) , Color: seat , Bot: true } ) }
	rng := rand.New( rand.NewPCG( seed , 7 ) )
	state := engine.New( rng , infos , options )
	bots := make( []bool , seats )
	for seat := range bots { bots[ seat ] = true }
	check := func( text string , what string ) {
		if text == "" || hole.MatchString( text ) { t.Errorf( "%s: %q" , what , text ) }
	}
	for step := 0; step < 260 && state.Phase != engine.PhaseFinished && !t.Failed(); step++ {
		for seat := range seats {
			view := state.ViewFor( seat )
			narrator := New( &view , lang.Get )
			check( narrator.Status() , "status in " + view.Phase )
			if step % 40 == 0 {
				unique( t , narrator.hexes )
				unique( t , narrator.corners )
				unique( t , narrator.sides )
				for one := range seats { check( narrator.Player( one ) , "player" ) }
				for _ , note := range narrator.Table() { check( note , "table" ) }
			}
			for _ , group := range narrator.Moves() {
				check( group.Say , "saying " + group.Type )
				for _ , option := range group.Options {
					if hole.MatchString( option.Note ) { t.Errorf( "note of %s: %q" , group.Type , option.Note ) }
				}
			}
			for _ , one := range narrator.Advice( adviceAt( state , seat , step ) ) {
				check( one.Say , "advice" )
				for _ , text := range append( one.Why , one.Goal ) {
					if hole.MatchString( text ) { t.Errorf( "advice %+v: %q" , one , text ) }
				}
				if one.Type == "" { continue }
				if _ , refusal := narrator.Resolve( one.Type , one.Words ); refusal != "" { t.Errorf( "advice %s %+v cannot be sent: %s" , one.Type , one.Words , refusal ) }
			}
			moves := view.Moves()
			for tries := 0; tries < 12 && len( moves ) > 0; tries++ {
				move := moves[ rng.IntN( len( moves ) ) ]
				if len( move.Needs ) > 0 { continue }
				kind , said := move.Args[ "type" ].( string ) , narrator.words( move )
				args , refusal := narrator.Resolve( kind , said )
				want , _ := json.Marshal( plain( move.Args ) )
				got , _ := json.Marshal( args )
				if refusal != "" || string( want ) != string( got ) { t.Errorf( "%s %+v: got %s (%s), want %s" , kind , said , got , refusal , want ) }
			}
		}
		seat , action , ok := engine.BotNext( state , bots )
		if !ok { t.Fatalf( "nobody can move in %s" , state.Phase ) }
		if err := engine.Apply( state , rng , seat , action ); err != nil {
			if err = engine.Apply( state , rng , seat , engine.BotFallback( state , seat ) ); err != nil { t.Fatal( err ) }
		}
	}
	view := state.ViewFor( 0 )
	narrator := New( &view , lang.Get )
	for _ , one := range view.Log {
		for _ , line := range narrator.lines( []engine.LogEntry{ one } , 1 ) {
			if hole.MatchString( line ) || strings.Contains( line , "  " ) { t.Errorf( "log %s %v: %q" , one.Kind , one.Args , line ) }
		}
		if len( narrator.lines( []engine.LogEntry{ one } , 1 ) ) == 0 { t.Errorf( "log %s %v says nothing" , one.Kind , one.Args ) }
	}
}

// adviceAt is the advice of every third step: it is the slow part of the test.
func adviceAt( state *engine.State , seat int , step int ) ( advice []engine.Advice ) {
	if step % 3 == 0 { advice = state.Advice( seat , 5 ) }
	return
}

func TestEveryReasonHasWords( t *testing.T ) {
	lang := words( t )
	for _ , kind := range engine.ReasonKinds {
		if lang.Get( "talk.advice.why." + kind ) == "" || lang.Get( "talk.advice.why." + kind ) == "talk.advice.why." + kind { t.Errorf( "no words for the reason %s" , kind ) }
	}
}

func unique( t *testing.T , names []string ) {
	seen := map[ string ]bool{}
	for _ , name := range names {
		if name == "" || seen[ name ] || hole.MatchString( name ) { t.Errorf( "place name %q is empty or used twice" , name ) }
		seen[ name ] = true
	}
}

// What a person would say, against the beginner board's opening and a turn
// with cards in hand.
func TestSaidLikeAPerson( t *testing.T ) {
	lang := words( t )
	rng := rand.New( rand.NewPCG( 3 , 7 ) )
	infos := []engine.SeatInfo{}
	for seat := range 3 { infos = append( infos , engine.SeatInfo{ UserID: uint64( seat ) + 1 , Name: fmt.Sprintf( "Bot %d" , seat + 1 ) , Color: seat , Bot: true } ) }
	options := engine.Options{ Board: engine.BoardStandard , WinPoints: 10 , DiscardLimit: 7 , Paired: true }
	state := engine.New( rng , infos , options )
	view := state.ViewFor( state.Actor )
	narrator := New( &view , lang.Get )
	land := map[ string ]string{ "forest": "wood" , "hills": "brick" , "pasture": "sheep" , "fields": "wheat" , "mountains": "ore" }
	for index , vertex := range view.Board.Vertices {
		if len( vertex.Hexes ) != 3 { continue }
		said := []string{}
		for _ , hex := range vertex.Hexes {
			tile := view.Board.Hexes[ hex ]
			name := land[ tile.Terrain ]
			if name == "" { name = tile.Terrain } else { name += fmt.Sprintf( " %d" , tile.Number ) }
			said = append( said , name )
		}
		text := "the corner of " + said[ 2 ] + ", " + said[ 0 ] + " and " + said[ 1 ]
		args , refusal := narrator.Resolve( engine.ActBuildSettlement , Words{ At: text } )
		if refusal != "" { t.Logf( "%q: %s" , text , refusal ); continue }
		if number( args[ "vertex" ] ) != index { t.Errorf( "%q went to corner %v (%s), not %d (%s)" , text , args[ "vertex" ] , narrator.Corner( number( args[ "vertex" ] ) ) , index , narrator.Corner( index ) ) }
	}
	for _ , wrong := range []string{ "" , "hils 5 + ore 3" , "mountains 7" , "somewhere nice" , "corner 999" } {
		if args , refusal := narrator.Resolve( engine.ActBuildSettlement , Words{ At: wrong } ); refusal == "" { t.Errorf( "%q was taken for %v" , wrong , args ) }
	}
	for said , want := range map[ string ]engine.Res{ "2 brick, 3 wool and an ore": { 0 , 2 , 3 , 0 , 1 } , "one sheep": { 0 , 0 , 1 } , "wheat": { 0 , 0 , 0 , 1 } , "nothing": {} } {
		if cards , _ , wrong := narrator.ParseCards( said ); cards != want || wrong != "" { t.Errorf( "%q read as %v (%s)" , said , cards , wrong ) }
	}
	if _ , _ , wrong := narrator.ParseCards( "2 bananas" ); wrong != "bananas" { t.Errorf( "bananas passed for a card" ) }
}
