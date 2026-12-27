package routes

import (
	json "encoding/json"
	fmt "fmt"
	io "io"
	net "net"
	http "net/http"
	strings "strings"
	testing "testing"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	db "settlers/server/db"
	engine "settlers/server/engine"
	models "settlers/server/models"
)

// keyTable is a started table of a person and three bots, played with an API
// key as an agent does.
func keyTable( t *testing.T ) ( fixture *authFixture , alice *browser , key string , base string ) {
	t.Helper()
	fixture , alice , base = botTable( t )
	_ , minted := mintFor( t , fixture.signIn( t , fixture.owner.ID ) , fixture.alice.ID , "user" )
	key , _ = minted[ "credential" ].( string )
	if key == "" { t.Fatal( "no key" ) }
	return
}

func botTable( t *testing.T ) ( fixture *authFixture , alice *browser , base string ) {
	t.Helper()
	fixture = newAuthFixture( t )
	fixture.words( t )
	alice = fixture.signIn( t , fixture.alice.ID )
	if status , reply := send( t , alice , "/api/account/pace" , fiber.Map{ "pace_ms": 0 } ); status != 200 { t.Fatalf( "pace: %d %v" , status , reply ) }
	_ , reply := send( t , alice , "/api/games" , fiber.Map{ "name": "Bots" , "max_players": 4 } )
	base = "/api/games/" + gameIDOf( reply )
	for bot := 0; bot < 3; bot++ {
		if status , reply := send( t , alice , base + "/bots/add" , fiber.Map{} ); status != 200 { t.Fatalf( "bot: %d %v" , status , reply ) }
	}
	if status , reply := send( t , alice , base + "/start" , fiber.Map{} ); status != 200 { t.Fatalf( "start: %d %v" , status , reply ) }
	return
}

// wire is the fixture served on a real port, and one connection to it that is
// kept open, as a proxy in front of the server does.
type wire struct {
	base   string
	client *http.Client
}

func ( fixture *authFixture ) listen( t *testing.T ) ( server *wire ) {
	t.Helper()
	listener , err := net.Listen( "tcp" , "127.0.0.1:0" )
	if err != nil { t.Fatal( err ) }
	go fixture.app.Listener( listener , fiber.ListenConfig{ DisableStartupMessage: true } )
	t.Cleanup( func() { fixture.app.ShutdownWithTimeout( time.Second ) } )
	server = &wire{ base: "http://" + listener.Addr().String() , client: &http.Client{ Transport: &http.Transport{ MaxConnsPerHost: 1 } } }
	return
}

func ( server *wire ) do( t *testing.T , method string , path string , headers map[ string ]string , body fiber.Map ) ( status int , reply map[ string ]any ) {
	t.Helper()
	raw , _ := json.Marshal( body )
	request , _ := http.NewRequest( method , server.base + path , strings.NewReader( string( raw ) ) )
	request.Header.Set( "Content-Type" , "application/json" )
	for name , value := range headers { request.Header.Set( name , value ) }
	response , err := server.client.Do( request )
	if err != nil { t.Fatal( err ) }
	defer response.Body.Close()
	text , _ := io.ReadAll( response.Body )
	status = response.StatusCode
	json.Unmarshal( text , &reply )
	return
}

// The bots must go on whichever request set them going. The scope a runner is
// known by once pointed into the request's Authorization header, which the
// server writes over with the next request on the connection: the runner then
// lost its way, and with its name garbled could not be started again.
func TestBotsGoOnAfterTheRequestThatStartedThem( t *testing.T ) {
	fixture , alice , key , base := keyTable( t )
	server := fixture.listen( t )
	bearer := map[ string ]string{ "Authorization": "Bearer " + key }
	for step := 0; step < 5; step++ {
		var brief map[ string ]any
		for until := time.Now().Add( 6 * time.Second ); ; time.Sleep( 50 * time.Millisecond ) {
			// Looked at the way the page does, which starts bots that stopped.
			if _ , brief = alice.get( t , base + "/brief" ); brief[ "your_move" ] == true { break }
			if time.Now().After( until ) { t.Fatalf( "step %d: the bots stopped: %v" , step , brief[ "say" ] ) }
		}
		move := firstMove( brief )
		if status , reply := server.do( t , http.MethodPost , base + "/moves" , bearer , fiber.Map{ "moves": []any{ move } } ); status != 200 { t.Fatalf( "%v: %d %v" , move , status , reply ) }
		// The next request on the same connection, its header no longer than the
		// last one so that it is written over the same memory.
		server.do( t , http.MethodPost , "/api/me" , map[ string ]string{ "Authorization": strings.Repeat( "x" , len( bearer[ "Authorization" ] ) ) } , nil )
		time.Sleep( 400 * time.Millisecond )
		// And the key once more, which puts the same bytes back there.
		server.do( t , http.MethodPost , "/api/me" , bearer , nil )
	}
}

// firstMove is a move that gets the game along: the end of the turn when that
// is open, else the first one listed.
func firstMove( brief map[ string ]any ) ( move map[ string ]any ) {
	group := groupOf( brief , "end_turn" )
	if group == nil { group = groupOf( brief , "respond_trade" ) }
	if group == nil { group = brief[ "moves" ].( []any )[ 0 ].( map[ string ]any ) }
	move = map[ string ]any{ "type": group[ "type" ] }
	switch group[ "type" ] {
	case "respond_trade": move[ "answer" ] = "decline"
	case "discard":
		count := 0
		fmt.Sscanf( strings.TrimLeft( fmt.Sprint( group[ "needs" ] ) , "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ :" ) , "%d" , &count )
		move[ "give" ] = handOf( brief , count )
	default:
		if options , _ := group[ "options" ].( []any ); len( options ) > 0 {
			for name , value := range options[ 0 ].( map[ string ]any ) { if name != "note" { move[ name ] = value } }
		}
	}
	return
}

// handOf is count cards of the hand in words.
func handOf( brief map[ string ]any , count int ) ( cards string ) {
	parts := []string{}
	for _ , part := range strings.Split( strings.Trim( fmt.Sprint( brief[ "hand" ] ) , "." ) , ", " ) {
		held , name := 0 , ""
		fmt.Sscanf( part , "%d %s" , &held , &name )
		if take := min( held , count ); take > 0 { parts , count = append( parts , fmt.Sprintf( "%d %s" , take , name ) ) , count - take }
	}
	cards = strings.Join( parts , ", " )
	return
}

// scope is the one instance's.
func ( fixture *authFixture ) scope( t *testing.T ) ( scope string ) {
	t.Helper()
	scope , ok := fixture.handlers.Instances.Only()
	if !ok { t.Fatal( "want one instance" ) }
	return
}

// setState changes a game's state behind everyone's back.
func setState( t *testing.T , store *db.Store , game_id string , change func( state *engine.State ) ) {
	t.Helper()
	_ , err := models.UpdateGame( store , game_id , func( found *models.Game ) ( edit_err error ) {
		state , edit_err := found.Engine()
		if edit_err != nil { return }
		change( state )
		state.Version++
		found.State , edit_err = json.Marshal( state )
		return
	} )
	if err != nil { t.Fatal( err ) }
}

// myTurn plays the setup at a table of alice and three bots, at pace_ms, and
// stops in her first turn, rolled, with one wood to give.
func myTurn( t *testing.T , pace_ms int ) ( fixture *authFixture , alice *browser , base string ) {
	t.Helper()
	fixture , alice , base = botTable( t )
	for {
		_ , brief := alice.get( t , base + "/brief?wait_seconds=5" )
		if brief[ "your_move" ] != true { t.Fatalf( "the bots stopped: %v" , brief[ "say" ] ) }
		if groupOf( brief , "roll" ) != nil { break }
		if status , reply := send( t , alice , base + "/moves" , fiber.Map{ "moves": []any{ firstMove( brief ) } } ); status != 200 { t.Fatalf( "%d %v" , status , reply ) }
	}
	send( t , alice , "/api/account/pace" , fiber.Map{ "pace_ms": pace_ms } )
	setState( t , fixture.store , strings.TrimPrefix( base , "/api/games/" ) , func( state *engine.State ) {
		state.Phase , state.Rolled = engine.PhaseMain , true
		state.Players[ state.Actor ].Hand = engine.Res{ 1 , 0 , 0 , 0 , 0 }
	} )
	return
}

// Ending the turn waits for the next thing to do by itself, and the bots do
// not take their usual pauses while nobody is watching the page.
func TestEndingTheTurnWaitsForTheNext( t *testing.T ) {
	_ , alice , base := myTurn( t , 1500 )
	began := time.Now()
	status , reply := send( t , alice , base + "/moves" , fiber.Map{ "moves": []fiber.Map{ { "type": "end_turn" } } } )
	if status != 200 || reply[ "your_move" ] != true { t.Fatalf( "%d %v" , status , reply ) }
	if took := time.Since( began ); took > 9 * time.Second { t.Errorf( "a round of bots took %v" , took ) }
	if status , reply = send( t , alice , base + "/seat" , fiber.Map{ "pace_ms": 1500 } ); status != 200 || len( reply ) > 6 || reply[ "pace_ms" ] != 1500.0 || reply[ "autoplay" ] != false { t.Errorf( "seat options: %d %v" , status , reply ) }
}

func TestAnOfferRepliesWithTheBotsAnswers( t *testing.T ) {
	_ , alice , base := myTurn( t , 300 )
	status , reply := send( t , alice , base + "/moves" , fiber.Map{ "moves": []fiber.Map{ { "type": "offer_trade" , "give": "1 wood" , "want": "1 ore" } } } )
	answers , _ := reply[ "answers" ].( []any )
	if status != 200 || len( answers ) != 3 { t.Fatalf( "%d %v" , status , reply ) }
}

// A runner that died without leaving is replaced: at once by resume, and by
// the next look at the table when it has shown no life for a while.
func TestAStalledRunnerIsReplaced( t *testing.T ) {
	runners := &botRunners{}
	first := runners.claim( "scope" , "game" )
	if first == nil || runners.claim( "scope" , "game" ) != nil { t.Fatal( "want one runner to a game" ) }
	first.beat = time.Now().Add( -botStall )
	second := runners.claim( "scope" , "game" )
	if second == nil || runners.alive( "scope" , "game" , first ) || !runners.alive( "scope" , "game" , second ) { t.Fatal( "the stalled runner was not replaced" ) }
	runners.release( "scope" , "game" , first )
	if !runners.alive( "scope" , "game" , second ) { t.Error( "the old runner let go of the new one's game" ) }

	fixture , alice , base := myTurn( t , 0 )
	game_id := strings.TrimPrefix( base , "/api/games/" )
	scope := fixture.scope( t )
	for until := time.Now().Add( 3 * time.Second ); ; time.Sleep( 10 * time.Millisecond ) {
		if fixture.handlers.bots.claim( scope , game_id ) != nil { break }
		if time.Now().After( until ) { t.Fatal( "the bots' runner did not finish" ) }
	}
	// The runner claimed above never moves.
	send( t , alice , base + "/moves" , fiber.Map{ "moves": []fiber.Map{ { "type": "end_turn" } } , "wait_seconds": 1 } )
	if _ , brief := alice.get( t , base + "/brief" ); brief[ "your_move" ] == true { t.Fatal( "the bots moved without a runner" ) }
	if status , reply := send( t , alice , base + "/resume" , fiber.Map{} ); status != 200 { t.Fatalf( "resume: %d %v" , status , reply ) }
	if _ , brief := alice.get( t , base + "/brief?wait_seconds=10" ); brief[ "your_move" ] != true { t.Errorf( "resume did not start the bots: %v" , brief[ "say" ] ) }
}

// Being open to trades, over the API: short replies, shown to all, and an
// offer that is still open comes back into view.
func TestOpenToTradesSetting( t *testing.T ) {
	fixture , alice , base := myTurn( t , 0 )
	game_id := strings.TrimPrefix( base , "/api/games/" )
	set := func( open bool ) ( reply map[ string ]any ) {
		status , reply := send( t , alice , "/api/account/open-to-trades" , fiber.Map{ "open": open } )
		if status != 200 || reply[ "open" ] != open || len( reply ) != 3 { t.Fatalf( "open %v: %d %v" , open , status , reply ) }
		return
	}
	offer := func() {
		setState( t , fixture.store , game_id , func( state *engine.State ) {
			from := ( state.SeatOf( fixture.alice.ID ) + 1 ) % 4
			state.Turn , state.Actor = from , from
			state.Players[ state.SeatOf( fixture.alice.ID ) ].Hand = engine.Res{ 1 , 0 , 0 , 0 , 0 }
			state.Trade = &engine.Trade{ From: from , Give: engine.Res{ 0 , 1 , 0 , 0 , 0 } , Want: engine.Res{ 1 , 0 , 0 , 0 , 0 } , Responses: make( []*engine.TradeResponse , 4 ) }
			state.Trade.Until = time.Now().Add( time.Minute ).UnixMilli()
			for seat := range state.Players {
				if seat != from && seat != state.SeatOf( fixture.alice.ID ) { state.Trade.Responses[ seat ] = &engine.TradeResponse{ Answer: "decline" } }
			}
		} )
	}
	offer()
	if _ , brief := alice.get( t , base + "/brief" ); brief[ "open_to_trades" ] != true || brief[ "your_move" ] != true || brief[ "your_answer" ] != nil { t.Fatalf( "before: %v" , brief ) }
	// Held, so that the bot does not take the offer back while this looks.
	run := &botRun{ beat: time.Now() }
	fixture.handlers.bots.mu.Lock()
	fixture.handlers.bots.running[ botRunnerKey{ scope: fixture.scope( t ) , game_id: game_id } ] = run
	fixture.handlers.bots.mu.Unlock()
	set( false )
	_ , brief := alice.get( t , base + "/brief" )
	if brief[ "open_to_trades" ] != false || brief[ "your_move" ] != false { t.Errorf( "closed: %v" , brief ) }
	if !strings.Contains( fmt.Sprint( brief[ "players" ] ) , "not open to trades" ) { t.Errorf( "players: %v" , brief[ "players" ] ) }
	if group := groupOf( brief , "respond_trade" ); group == nil || !strings.Contains( fmt.Sprint( group[ "say" ] ) , "Change your answer" ) { t.Errorf( "respond_trade: %v" , group ) }
	if _ , me := alice.get( t , "/api/me" ); me[ "open_to_trades" ] != false { t.Errorf( "me: %v" , me ) }
	if offers := set( true )[ "offers" ].( []any ); len( offers ) != 1 || offers[ 0 ].( map[ string ]any )[ "game_id" ] != game_id { t.Errorf( "offers open again: %v" , offers ) }
	if status , reply := send( t , alice , base + "/moves" , fiber.Map{ "moves": []fiber.Map{ { "type": "respond_trade" , "answer": "accept" } } } ); status != 200 || reply[ "your_answer" ] != "accepted" { t.Errorf( "accepting after all: %d %v" , status , reply ) }
	// Gone: nothing to show.
	set( false )
	setState( t , fixture.store , game_id , func( state *engine.State ) { state.Trade = nil } )
	if offers := set( true )[ "offers" ].( []any ); len( offers ) != 0 { t.Errorf( "an offer that is gone: %v" , offers ) }
}

// A new game starts with the setting its people have.
func TestClosedToTradesFromTheStart( t *testing.T ) {
	fixture := newAuthFixture( t )
	fixture.words( t )
	alice := fixture.signIn( t , fixture.alice.ID )
	send( t , alice , "/api/account/open-to-trades" , fiber.Map{ "open": false } )
	_ , reply := send( t , alice , "/api/games" , fiber.Map{ "name": "Quiet" , "max_players": 2 } )
	base := "/api/games/" + gameIDOf( reply )
	send( t , alice , base + "/bots/add" , fiber.Map{} )
	send( t , alice , base + "/start" , fiber.Map{} )
	if _ , brief := alice.get( t , base + "/brief" ); brief[ "open_to_trades" ] != false { t.Errorf( "%v" , brief ) }
}

// Without since, the first turn after the setup tells what happened since the
// player's own last piece, not the whole game.
func TestNewsOfTheFirstTurn( t *testing.T ) {
	fixture , alice , base := botTable( t )
	for step := 0; ; step++ {
		_ , brief := alice.get( t , base + "/brief?wait_seconds=5" )
		if brief[ "your_move" ] != true { t.Fatalf( "the bots stopped: %v" , brief[ "say" ] ) }
		if step > 0 && strings.Contains( fmt.Sprint( brief[ "news" ] ) , fixture.alice.DisplayName + " built" ) { t.Errorf( "step %d: old news: %v" , step , brief[ "news" ] ) }
		if groupOf( brief , "roll" ) != nil { break }
		send( t , alice , base + "/moves" , fiber.Map{ "moves": []any{ firstMove( brief ) } } )
	}
}
