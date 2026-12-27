package routes

import (
	fmt "fmt"
	json "encoding/json"
	http "net/http"
	strings "strings"
	testing "testing"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	engine "settlers/server/engine"
)

type agentCall func( tool string , args fiber.Map ) ( reply map[ string ]any , took time.Duration )

// agentTurn is myTurn with an agent for alice, at a table whose bots keep to
// pace_ms while she waits.
func agentTurn( t *testing.T , pace_ms int ) ( fixture *authFixture , alice *browser , base string , call agentCall ) {
	t.Helper()
	fixture , alice , base = myTurn( t , pace_ms )
	fixture.cfg.MCPEnabled = true
	if status , reply := send( t , alice , base + "/seat" , fiber.Map{ "pace_ms": pace_ms } ); status != 200 { t.Fatalf( "pace: %d %v" , status , reply ) }
	call = fixture.agent( t , base )
	return
}

// agent is a new key of alice's, playing the game at base over MCP.
func ( fixture *authFixture ) agent( t *testing.T , base string ) ( call agentCall ) {
	t.Helper()
	_ , minted := mintFor( t , fixture.signIn( t , fixture.owner.ID ) , fixture.alice.ID , "user" )
	key , _ := minted[ "credential" ].( string )
	call = func( tool string , args fiber.Map ) ( reply map[ string ]any , took time.Duration ) {
		t.Helper()
		args[ "game_id" ] = strings.TrimPrefix( base , "/api/games/" )
		began := time.Now()
		status , answer := fixture.withKey( t , key , http.MethodPost , "/mcp" , fiber.Map{ "jsonrpc": "2.0" , "id": 1 , "method": "tools/call" , "params": fiber.Map{ "name": tool , "arguments": args } } )
		took = time.Since( began )
		result , _ := answer[ "result" ].( map[ string ]any )
		if status != 200 || result == nil || result[ "isError" ] == true { t.Fatalf( "%s: %d %v" , tool , status , answer ) }
		if err := json.Unmarshal( []byte( result[ "content" ].( []any )[ 0 ].( map[ string ]any )[ "text" ].( string ) ) , &reply ); err != nil { t.Fatal( err ) }
		return
	}
	return
}

func newsOf( reply map[ string ]any ) ( news []string ) {
	for _ , line := range reply[ "news" ].( []any ) { news = append( news , line.( string ) ) }
	return
}

func showingOf( reply map[ string ]any ) ( lines []string , last_ms float64 ) {
	showing , _ := reply[ "showing" ].( []any )
	for _ , one := range showing {
		lines = append( lines , one.( map[ string ]any )[ "text" ].( string ) )
		last_ms = one.( map[ string ]any )[ "in_ms" ].( float64 )
	}
	return
}

var endTurn = fiber.Map{ "type": "end_turn" }

// The bots' moves come while they play, each told once.
func TestAnAgentHearsTheBotsAsTheyMove( t *testing.T ) {
	_ , alice , base , call := agentTurn( t , 300 )
	// Offers are declined for her, so that nothing asks her before her turn.
	send( t , alice , "/api/account/open-to-trades" , fiber.Map{ "open": false } )
	_ , before := alice.get( t , base + "/brief" )
	reply , took := call( "game_move" , fiber.Map{ "moves": []fiber.Map{ endTurn } } )
	heard , waits := newsOf( reply ) , 0
	for ; reply[ "your_move" ] != true; waits++ {
		if took > 4 * time.Second { t.Errorf( "silent for %v" , took ) }
		if waits > 0 && len( newsOf( reply ) ) == 0 { t.Errorf( "answered with nothing new: %v" , reply ) }
		if lines , _ := showingOf( reply ); len( lines ) > 0 { t.Errorf( "no page is open, yet something waits for one: %v" , lines ) }
		if waits > 60 { t.Fatal( "never got the turn back" ) }
		reply , took = call( "game_brief" , fiber.Map{ "wait_seconds": 9 } )
		heard = append( heard , newsOf( reply )... )
	}
	if waits < 3 { t.Errorf( "a round of bots in %d answers" , waits ) }
	_ , all := alice.get( t , fmt.Sprintf( "%s/brief?since=%v" , base , before[ "version" ] ) )
	// The bots may have gone on since, as when they answer an offer she was asked about.
	if want := newsOf( all ); len( want ) < len( heard ) || fmt.Sprint( want[ :len( heard ) ] ) != fmt.Sprint( heard ) { t.Errorf( "heard\n%s\nwant\n%s" , strings.Join( heard , "\n" ) , strings.Join( want , "\n" ) ) }
}

// Nothing new and nothing to do: the wait goes on to its end.
func TestAnAgentIsNotAnsweredWithOldNews( t *testing.T ) {
	fixture , _ , base , call := agentTurn( t , 300 )
	fixture.handlers.bots.mu.Lock()
	if fixture.handlers.bots.running == nil { fixture.handlers.bots.running = map[ botRunnerKey ]*botRun{} }
	fixture.handlers.bots.running[ botRunnerKey{ scope: fixture.scope( t ) , game_id: strings.TrimPrefix( base , "/api/games/" ) } ] = &botRun{ beat: time.Now() }
	fixture.handlers.bots.mu.Unlock()
	call( "game_move" , fiber.Map{ "moves": []fiber.Map{ endTurn } , "wait_seconds": 1 } )
	reply , took := call( "game_brief" , fiber.Map{ "wait_seconds": 2 } )
	if took < 1900 * time.Millisecond || len( newsOf( reply ) ) != 0 || reply[ "your_move" ] != false { t.Errorf( "after %v: %v" , took , reply ) }
	if reply , _ = call( "game_brief" , fiber.Map{} ); reply[ "hand" ] == nil { t.Errorf( "a look: %v" , reply ) }
}

// Alone with bots nothing changes: they hurry, and one answer has the round.
func TestAnAgentAloneStillHearsAWholeRound( t *testing.T ) {
	fixture , _ , base := myTurn( t , 1500 )
	fixture.cfg.MCPEnabled = true
	reply , _ := fixture.agent( t , base )( "game_move" , fiber.Map{ "moves": []fiber.Map{ endTurn } } )
	if reply[ "your_move" ] != true || len( newsOf( reply ) ) < 3 { t.Errorf( "%v" , reply ) }
}

// A script with a key, over plain HTTP, waits for the move as it always did.
func TestAScriptStillWaitsForTheMove( t *testing.T ) {
	fixture , _ , base , _ := agentTurn( t , 300 )
	_ , minted := mintFor( t , fixture.signIn( t , fixture.owner.ID ) , fixture.alice.ID , "user" )
	key , _ := minted[ "credential" ].( string )
	began := time.Now()
	status , reply := fixture.withKey( t , key , http.MethodPost , base + "/moves" , fiber.Map{ "moves": []fiber.Map{ endTurn } , "wait_seconds": 3 } )
	if took := time.Since( began ); status != 200 || ( reply[ "your_move" ] != true && took < 3 * time.Second ) || reply[ "showing" ] != nil { t.Errorf( "after %v: %d %v" , took , status , reply ) }
}

func TestAnAgentHearsEachAnswerToAnOffer( t *testing.T ) {
	_ , _ , _ , call := agentTurn( t , 800 )
	reply , took := call( "game_move" , fiber.Map{ "moves": []fiber.Map{ { "type": "offer_trade" , "give": "1 wood" , "want": "1 ore" } } } )
	if took > time.Second || reply[ "your_move" ] != false || reply[ "offer" ] == nil { t.Errorf( "the offer, after %v: %v" , took , reply ) }
	calls := 0
	for ; reply[ "your_move" ] != true; calls++ {
		if calls > 6 { t.Fatalf( "the answers never came: %v" , reply ) }
		if reply , took = call( "game_brief" , fiber.Map{ "wait_seconds": 9 } ); took > 2 * time.Second { t.Errorf( "silent for %v" , took ) }
	}
	if calls < 2 || len( reply[ "answers" ].( []any ) ) != 3 { t.Errorf( "%d calls: %v" , calls , reply ) }
}

// With the page open, what it shows later says when, and the next decision
// comes only once the page is there.
func TestTheNextDecisionWaitsForThePage( t *testing.T ) {
	fixture , alice , base , call := agentTurn( t , 300 )
	call( "game_brief" , fiber.Map{} )
	for round , is_open := range []bool{ true , false } {
		alice.get( t , base + "/state" )
		loaded := time.Now()
		setState( t , fixture.store , strings.TrimPrefix( base , "/api/games/" ) , func( state *engine.State ) { state.Players[ state.Actor ].Hand = engine.Res{ 2 + round , 0 , 0 , 0 , 0 } } )
		done := make( chan struct{} )
		go func() {
			defer close( done )
			if is_open { time.Sleep( pageLoadGap ); alice.get( t , base + "/state" ) }
		}()
		reply , _ := call( "game_brief" , fiber.Map{ "wait_seconds": 9 } )
		took := time.Since( loaded )
		if most := pageLoadGap + pageLate + time.Second; reply[ "your_move" ] != true || took < pageLoadGap || took > most { t.Errorf( "page open %v, asked %v after its last load: %v" , is_open , took , reply ) }
		<-done
	}
	alice.get( t , base + "/state" )
	reply , _ := call( "game_move" , fiber.Map{ "moves": []fiber.Map{ endTurn } } )
	lines , last := showingOf( reply )
	if len( lines ) == 0 || last < 700 || last > 2500 || reply[ "hand" ] != nil || reply[ "your_move" ] != false { t.Errorf( "a move the page has not loaded: %v" , reply ) }
}

// The page's own rules for catching up.
func TestWhenThePageShowsAMove( t *testing.T ) {
	start := time.Now()
	after := func( ms int ) ( at time.Time ) { return start.Add( time.Duration( ms ) * time.Millisecond ) }
	bots := func( version int ) ( view *engine.View ) { return &engine.View{ Version: version , You: 0 , Actor: 1 , TurnNo: 5 , Legal: &engine.Legal{} } }
	page := openPage{ pace: 1200 * time.Millisecond }.take( bots( 10 ) , after( 0 ) )
	page = page.take( bots( 13 ) , after( 1500 ) )
	for version , want := range map[ int ]int{ 10: 0 , 11: 1500 , 12: 1900 , 13: 2500 } {
		if got := page.shows( version ); !got.Equal( after( want ) ) { t.Errorf( "version %d shows at %v, want %d ms" , version , got.Sub( start ) , want ) }
	}
	if got := page.take( bots( 19 ) , after( 3000 ) ).shows( 14 ); !got.Equal( after( 3000 ) ) { t.Errorf( "far behind: %v" , got.Sub( start ) ) }
	mine := bots( 16 )
	mine.Actor , mine.TurnNo = 0 , 6
	if got := page.take( mine , after( 3000 ) ).shows( 16 ); !got.Equal( after( 3000 ) ) { t.Errorf( "the player's own turn: %v" , got.Sub( start ) ) }
	page.pace = 0
	if got := page.take( bots( 16 ) , after( 3000 ) ).shows( 16 ); !got.Equal( after( 3000 ) ) { t.Errorf( "at no pace: %v" , got.Sub( start ) ) }
}
