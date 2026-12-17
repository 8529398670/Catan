package engine

import (
	json "encoding/json"
	testing "testing"
)

// next is the step that follows when what is going on is over.
func next( state *State ) ( step string ) {
	if len( state.Steps ) > 0 { step = state.Steps[ 0 ] }
	return
}

// owedGold is the cards seat may still pick for gold.
func owedGold( state *State , seat int ) ( count int ) {
	for _ , choice := range state.Choices {
		if choice.Seat == seat && choice.Kind == ChoiceGold { count += choice.Count }
	}
	return
}

func TestInterruptionsNest( t *testing.T ) {
	state , rng := mainGame( 3 )
	state.interrupt( PhaseRoadBuilding )
	state.interrupt( PhaseRobber )
	state.owe( 1 , ChoiceGold , 1 )
	state.proceed( rng )
	if state.Phase != PhaseChoice { t.Fatalf( "phase %s with a choice open" , state.Phase ) }
	if err := state.choose( nil , 1 , Action{ Want: one( Ore , 1 ) } ); err != nil { t.Fatal( err ) }
	for _ , want := range []string{ PhaseRobber , PhaseRoadBuilding , PhaseMain } {
		state.proceed( rng )
		if state.Phase != want { t.Fatalf( "phase %s, want %s" , state.Phase , want ) }
		state.resume()
	}
	if len( state.Steps ) != 0 { t.Errorf( "steps left: %v" , state.Steps ) }
}

func TestChoicesAreAnsweredByID( t *testing.T ) {
	state , rng := mainGame( 3 )
	refused( t , state , rng , 1 , Action{ Type: ActChoose , Want: one( Ore , 1 ) } )
	state.owe( 1 , ChoiceGold , 1 )
	state.owe( 1 , ChoiceGold , 1 )
	state.owe( 2 , ChoiceGold , 1 )
	state.proceed( rng )
	if len( state.Choices ) != 2 || state.Choices[ 0 ].Count != 2 { t.Fatalf( "choices %+v" , state.Choices ) }
	id := state.choiceOf( 1 ).ID
	refused( t , state , rng , 1 , Action{ Type: ActChoose , Choice: state.choiceOf( 2 ).ID , Want: one( Ore , 2 ) } )
	refused( t , state , rng , 0 , Action{ Type: ActChoose , Choice: id , Want: one( Ore , 2 ) } )
	refused( t , state , rng , 1 , Action{ Type: ActChoose , Choice: id , Want: Res{ Paper: 2 } } )
	apply( t , state , rng , 1 , Action{ Type: ActChoose , Choice: id , Want: one( Ore , 2 ) } )
	refused( t , state , rng , 1 , Action{ Type: ActChoose , Choice: id , Want: one( Ore , 2 ) } )
	apply( t , state , rng , 2 , BotFallback( state , 2 ) )
	if state.Phase != PhaseMain { t.Errorf( "phase %s" , state.Phase ) }
}

// A game saved during an interruption before steps existed plays on.
func TestOldStateWithoutSteps( t *testing.T ) {
	for _ , rolled := range []bool{ true , false } {
		state , rng := mainGame( 3 )
		state.Phase , state.Steps , state.Rolled = PhaseRobber , nil , rolled
		apply( t , state , rng , 0 , Action{ Type: ActMoveRobber , Hex: calmHex( state , state.Board.Robber ) } )
		want := PhaseMain
		if !rolled { want = PhaseRoll }
		if state.Phase != want { t.Errorf( "phase %s, want %s" , state.Phase , want ) }
	}
}

func TestResJSON( t *testing.T ) {
	for _ , c := range []struct{ cards Res; text string }{
		{ Res{ 1 , 2 , 3 , 4 , 5 } , "[1,2,3,4,5]" } ,
		{ Res{} , "[0,0,0,0,0]" } ,
		{ Res{ Cloth: 2 } , "[0,0,0,0,0,0,2,0]" } ,
	} {
		data , err := json.Marshal( c.cards )
		if err != nil || string( data ) != c.text { t.Errorf( "%s %v, want %s" , data , err , c.text ) }
		var back Res
		if err := json.Unmarshal( data , &back ); err != nil || back != c.cards { t.Errorf( "%v %v from %s" , back , err , data ) }
	}
}

func TestBaseGameHasNoCommodities( t *testing.T ) {
	state , rng := mainGame( 3 )
	state.Players[ 0 ].Hand = Res{ 4 , 1 , 0 , 0 , 0 }
	refused( t , state , rng , 0 , Action{ Type: ActBankTrade , Give: one( Wood , 4 ) , Want: one( Coin , 1 ) } )
	refused( t , state , rng , 0 , Action{ Type: ActBankTrade , Give: one( Coin , 4 ) , Want: one( Wood , 1 ) } )
	refused( t , state , rng , 0 , Action{ Type: ActOfferTrade , Give: one( Wood , 1 ) , Want: one( Paper , 1 ) } )
	apply( t , state , rng , 0 , Action{ Type: ActOfferTrade , Give: one( Wood , 1 ) , Want: one( Ore , 1 ) } )
	refused( t , state , rng , 1 , Action{ Type: ActRespondTrade , Answer: "counter" , Give: one( Wood , 1 ) , Want: one( Cloth , 1 ) } )
	if err := AdminEdit( state , Edit{ Seat: 0 , Hand: &Res{ Paper: 1 } } ); err == nil { t.Error( "an admin gave paper in a base game" ) }
	view := state.ViewFor( 0 )
	if len( view.Resources ) != NumResources || state.Bank[ Paper ] != 0 || view.Legal.Rates[ Paper ] != 0 { t.Errorf( "resources %v, bank %v" , view.Resources , state.Bank ) }
}
