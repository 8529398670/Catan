package engine

import (
	rand "math/rand/v2"
	reflect "reflect"
	slices "slices"
	testing "testing"
)

func TestBotWait( t *testing.T ) {
	rates := Res{ 4 , 4 , 4 , 4 , 4 }
	none := [ NumCards ]float64{}
	if got := botWait( CostCity , CostCity , none , rates ); got != 0 { t.Errorf( "a city in hand waits %v" , got ) }
	if got := botWait( Res{ 4 , 0 , 0 , 2 , 2 } , CostCity , none , rates ); got != 0 { t.Errorf( "four wood for the last ore waits %v" , got ) }
	if got := botWait( Res{} , CostCity , none , rates ); got != planHorizon { t.Errorf( "no income waits %v" , got ) }
	slow , fast := [ NumCards ]float64{ Grain: 0.5 , Ore: 0.5 } , [ NumCards ]float64{ Grain: 1 , Ore: 1 }
	if a , b := botWait( Res{} , CostCity , slow , rates ) , botWait( Res{} , CostCity , fast , rates ); a <= b { t.Errorf( "half the income waits %v, all of it %v" , a , b ) }
}

func TestBotSpendTradesTheSpare( t *testing.T ) {
	rates := Res{ 4 , 4 , 4 , 4 , 4 }
	if got := botSpend( Res{ 5 , 0 , 0 , 2 , 2 } , CostCity , rates ); got != ( Res{ 1 } ) { t.Errorf( "left %v" , got ) }
}

// A saving bot leaves out only builds it could pay for now, never its best one,
// and does save at some point in a game.
func TestBotSaves( t *testing.T ) {
	spender := DefaultBot
	spender.PlanHold = 0
	state , rng := newGame( 4 )
	profiles := []*BotProfile{ &DefaultBot , &DefaultBot , &DefaultBot , &DefaultBot }
	saved := 0
	for moves := 0; state.Phase != PhaseFinished && moves < 20000; moves++ {
		seat , action , ok := BotNextWith( state , profiles )
		if !ok { break }
		if state.Phase == PhaseMain {
			all , kept := state.botPlans( &spender , seat ) , state.botPlans( &DefaultBot , seat )
			if len( all ) > 0 && ( len( kept ) == 0 || kept[ 0 ] != all[ 0 ] ) { t.Fatalf( "the best build %+v is not first in %+v" , all[ 0 ] , kept ) }
			for _ , goal := range all {
				if slices.Contains( kept , goal ) { continue }
				saved++
				if botWait( state.Players[ seat ].Hand , goal.cost , state.botIncome( seat ) , state.Rates( seat ) ) != 0 { t.Fatalf( "it leaves out %+v, which it cannot pay for" , goal ) }
			}
		}
		if err := Apply( state , rng , seat , action ); err != nil { t.Fatalf( "%+v refused: %v" , action , err ) }
	}
	if saved == 0 { t.Error( "no bot ever saved for its best build" ) }
}

// Weighing the longest road lays pieces on the board to measure them, and must
// take every one up again.
func TestBotLongestLeavesTheBoard( t *testing.T ) {
	profiles := []*BotProfile{ &DefaultBot , &DefaultBot , &DefaultBot , &DefaultBot }
	reached := false
	for seed := uint64( 1 ); seed <= 5; seed++ {
		rng := rand.New( rand.NewPCG( seed , 11 ) )
		state := New( rng , seatList( 4 ) , Options{} )
		for moves := 0; state.Phase != PhaseFinished && moves < 20000; moves++ {
			seat , action , ok := BotNextWith( state , profiles )
			if !ok { break }
			if state.Phase == PhaseMain && moves % 20 == 0 {
				before := append( []Edge{} , state.Board.Edges... )
				way , more := state.botLongest( &DefaultBot , seat )
				if !reflect.DeepEqual( before , state.Board.Edges ) { t.Fatalf( "seed %d move %d: the board changed" , seed , moves ) }
				if way.edge >= 0 {
					reached = true
					if more < 1 || more > DefaultBot.PlanReach || !state.fits( seat , way , -1 ) { t.Fatalf( "way %+v takes %d" , way , more ) }
				}
			}
			if err := Apply( state , rng , seat , action ); err != nil { t.Fatalf( "%+v refused: %v" , action , err ) }
		}
	}
	if !reached { t.Error( "no bot ever had the longest road in reach" ) }
}

func TestBotDiscardKeepsTheCity( t *testing.T ) {
	state , _ := mainGame( 3 )
	settle( state , 0 , state.Board.Hexes[ 0 ].Vertices[ 0 ] , false )
	state.Players[ 0 ].Hand = Res{ 2 , 0 , 3 , 2 , 3 }
	if give := state.leastLoss( &DefaultBot , 0 , 5 ); give != ( Res{ 2 , 0 , 3 } ) { t.Errorf( "discards %v" , give ) }
}
