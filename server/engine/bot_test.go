package engine

import (
	rand "math/rand/v2"
	testing "testing"
)

// selfPlay runs one game of bots only to the end and reports the winner, the
// turns it took, and how many of the bots' first choices were refused.
func selfPlay( t *testing.T , seed uint64 , seats int , options Options ) ( winner int , turns int , refusals int ) {
	t.Helper()
	rng := rand.New( rand.NewPCG( seed , seed * 7 + 1 ) )
	state := New( rng , seatList( seats ) , options )
	bots := make( []bool , seats )
	for i := range bots { bots[ i ] = true }
	for moves := 0; state.Phase != PhaseFinished; moves++ {
		if moves > 20000 { t.Fatalf( "seed %d: no winner after %d moves (turn %d, phase %s)" , seed , moves , state.TurnNo , state.Phase ) }
		seat , action , ok := BotNext( state , bots )
		if !ok { t.Fatalf( "seed %d: no bot has a move in phase %s" , seed , state.Phase ) }
		if err := Apply( state , rng , seat , action ); err != nil {
			refusals++
			if refusals <= 5 { t.Logf( "seed %d turn %d: seat %d %+v refused: %v" , seed , state.TurnNo , seat , action , err ) }
			if err = Apply( state , rng , seat , BotFallback( state , seat ) ); err != nil {
				t.Fatalf( "seed %d: fallback for seat %d in %s refused: %v" , seed , seat , state.Phase , err )
			}
		}
	}
	winner , turns = state.Winner , state.TurnNo
	return
}

func TestBotsFinishGames( t *testing.T ) {
	cases := []struct {
		seats   int
		options Options
	}{
		{ 2 , Options{} },
		{ 3 , Options{} },
		{ 4 , Options{} },
		{ 4 , Options{ Board: BoardHuge , WinPoints: 12 , DiscardLimit: 9 , FriendlyRobber: true } },
		{ 5 , Options{} },
		{ 6 , Options{ Board: BoardHuge , Paired: true } },
		{ 5 , Options{ Board: BoardLarge , Building: true } },
		{ 4 , Options{ Board: BoardStandard , Fixed: true } },
		{ 5 , Options{ Board: BoardLarge , Fixed: true , Building: true } },
	}
	games := 40
	if testing.Short() { games = 8 }
	for _ , c := range cases {
		wins := make( []int , c.seats )
		total , refusals := 0 , 0
		for seed := uint64( 1 ); seed <= uint64( games ); seed++ {
			winner , turns , refused := selfPlay( t , seed , c.seats , c.options )
			if winner < 0 { t.Fatalf( "seed %d: game finished with no winner" , seed ) }
			wins[ winner ]++
			total += turns
			refusals += refused
		}
		if refusals > 0 { t.Errorf( "%d seats: %d bot moves were refused" , c.seats , refusals ) }
		t.Logf( "%d seats, board %q: %d games, average %d turns, wins by seat %v" , c.seats , c.options.Board , games , total / games , wins )
	}
}

func TestBotSetupPicksStrongSpot( t *testing.T ) {
	state , _ := newGame( 4 )
	seat := state.Actor
	vertex := state.botSetupSettlement( &DefaultBot , seat )
	if !state.settlementSpot( seat , vertex , true ) { t.Fatalf( "bot picked an illegal spot %d" , vertex ) }
	got := state.vertexYield( vertex ).Total()
	best := 0
	for _ , spot := range state.settlementSpots( seat , true ) { best = max( best , state.vertexYield( spot ).Total() ) }
	if got < best - 3 { t.Fatalf( "bot spot makes %d pips, best on the board makes %d" , got , best ) }
}

func TestBotNeverRobsItself( t *testing.T ) {
	state , _ := mainGame( 3 )
	state.Phase = PhaseRobber
	state.Steps = []string{ PhaseMain }
	hex := 0
	for i , h := range state.Board.Hexes {
		if pips( h.Number ) == 5 && i != state.Board.Robber { hex = i }
	}
	settle( state , 0 , state.Board.Hexes[ hex ].Vertices[ 0 ] , true )
	if choice , _ := state.botRobberHex( &DefaultBot , 0 ); choice == hex { t.Fatalf( "bot put the bandit on its own city's hex" ) }
}

func TestBotDiscardsExactly( t *testing.T ) {
	state , _ := mainGame( 3 )
	state.Players[ 0 ].Hand = Res{ 4 , 0 , 3 , 1 , 2 }
	state.Players[ 0 ].Discard = 5
	give := state.botDiscard( &DefaultBot , 0 )
	if give.Total() != 5 || !state.Players[ 0 ].Hand.Has( give ) { t.Fatalf( "discard %v from %v" , give , state.Players[ 0 ].Hand ) }
}

func TestBotRespondsToOffers( t *testing.T ) {
	state , rng := mainGame( 3 )
	state.Players[ 0 ].Hand = Res{ 0 , 0 , 0 , 0 , 3 }
	state.Players[ 1 ].Hand = Res{ 2 , 2 , 0 , 0 , 0 }
	apply( t , state , rng , 0 , Action{ Type: ActOfferTrade , Give: Res{ 0 , 0 , 0 , 0 , 1 } , Want: Res{ 1 , 0 , 0 , 0 , 0 } } )
	seat , action , ok := BotNext( state , []bool{ false , true , true } )
	if !ok || action.Type != ActRespondTrade { t.Fatalf( "want a bot to answer the offer, got %v %+v" , ok , action ) }
	apply( t , state , rng , seat , action )
	seat , action , ok = BotNext( state , []bool{ false , true , true } )
	if !ok || action.Type != ActRespondTrade { t.Fatalf( "want the second bot to answer, got %v %+v" , ok , action ) }
	apply( t , state , rng , seat , action )
	if _ , _ , ok = BotNext( state , []bool{ false , true , true } ); ok { t.Fatalf( "no bot should act while a person has the turn" ) }
}

// A road never leads on through a rival's building, even along our own road:
// the bot must not aim at (or play road building for) an edge beyond it.
func TestBotRouteStopsAtRivals( t *testing.T ) {
	state , _ := mainGame( 3 )
	board := &state.Board
	for a := range board.Vertices {
		for _ , ab := range board.Vertices[ a ].Edges {
			b := board.Edges[ ab ].other( a )
			settle( state , 0 , a , false )
			road( state , 0 , ab )
			settle( state , 1 , b , false )
			// Close every other way out of a, so the only roads left lie past b.
			for _ , e := range board.Vertices[ a ].Edges {
				if e != ab { board.Edges[ e ].Owner = 2 }
			}
			way := state.botRoute( &DefaultBot , 0 , -1 )
			if way.edge >= 0 && !state.roadSpot( 0 , way.edge , -1 ) {
				t.Fatalf( "vertex %d: road target %d lies past a rival's settlement" , a , way.edge )
			}
			return
		}
	}
}
