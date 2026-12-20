package engine

import (
	json "encoding/json"
	flag "flag"
	fmt "fmt"
	testing "testing"
	rand "math/rand/v2"
)

var seaGames = flag.Int( "sea.games" , 6 , "bot games per sea map and table size" )

// botsPlay plays a game out between bots and says how it went. Every refused
// move is an error.
func botsPlay( t *testing.T , sea string , seats int , seed uint64 , watch func( state *State ) ) ( state *State ) {
	t.Helper()
	rng := rand.New( rand.NewPCG( seed , 99 ) )
	state = seaGame( sea , seats , seed )
	bots := make( []bool , seats )
	for i := range bots { bots[ i ] = true }
	for moves := 0; state.Phase != PhaseFinished; moves++ {
		if moves > arenaMoveLimit {
			t.Errorf( "%s with %d seats, seed %d: no winner after %d turns" , sea , seats , seed , state.TurnNo )
			return
		}
		seat , action , ok := BotNext( state , bots )
		if !ok { t.Fatalf( "%s seed %d: nobody has a move in phase %s" , sea , seed , state.Phase ) }
		if err := Apply( state , rng , seat , action ); err != nil { t.Fatalf( "%s seed %d turn %d: seat %d was refused %+v in %s: %v" , sea , seed , state.TurnNo , seat , action , state.Phase , err ) }
		if watch != nil { watch( state ) }
	}
	return
}

// seaSound is what must hold after any move of a sea game.
func seaSound( state *State ) ( err error ) {
	bank := 19
	if len( state.Players ) >= 5 { bank = 24 }
	total := state.Bank
	for i , player := range state.Players {
		total = total.Plus( player.Hand )
		if !player.Hand.valid() { return fmt.Errorf( "seat %d holds %v" , i , player.Hand ) }
		ships , roads , bridges := player.Ships , player.Roads , player.Bridges
		for _ , edge := range state.Board.Edges {
			if edge.Owner == i && edge.ship() { ships++ }
			if edge.Owner == i && edge.Kind == KindBridge { bridges++ }
			if edge.Owner == i && !edge.ship() && edge.Kind != KindBridge { roads++ }
		}
		if ships != PiecesShips || roads != PiecesRoads { return fmt.Errorf( "seat %d has %d ships and %d roads in all" , i , ships , roads ) }
		if state.rivers() && bridges != PiecesBridges { return fmt.Errorf( "seat %d has %d bridges in all" , i , bridges ) }
		if state.choiceOf( i ) != nil && state.Phase != PhaseChoice { return fmt.Errorf( "seat %d has a choice open in phase %s" , i , state.Phase ) }
	}
	for _ , count := range total[ :NumResources ] {
		if count != bank { return fmt.Errorf( "there are %v cards in all" , total ) }
	}
	if state.Phase == PhaseChoice && len( state.Choices ) == 0 { return fmt.Errorf( "waiting for a choice nobody has" ) }
	if state.Phase == PhaseSteps { return fmt.Errorf( "left between steps" ) }
	for i , edge := range state.Board.Edges {
		if edge.Owner < 0 && ( edge.ship() || edge.War ) { return fmt.Errorf( "edge %d is an empty ship" , i ) }
		if edge.ship() && !state.Board.seaSide( i ) { return fmt.Errorf( "a ship on dry edge %d" , i ) }
		if ( edge.Owner >= 0 && edge.Kind == KindBridge ) && !state.Board.bridgeSite( i ) { return fmt.Errorf( "a bridge on edge %d" , i ) }
		if edge.Owner >= 0 && !edge.ship() && edge.Kind != KindBridge && !state.Board.roadSide( i ) { return fmt.Errorf( "a road at sea on edge %d" , i ) }
	}
	return
}

// Bots finish every sea map at every size, with no move refused.
func TestBotsFinishSeaMaps( t *testing.T ) {
	for _ , sea := range SeaMaps {
		for seats := 2; seats <= 6; seats++ {
			t.Run( fmt.Sprintf( "%s/%d" , sea , seats ) , func( t *testing.T ) {
				t.Parallel()
				turns , ships , points := 0 , 0 , 0
				for seed := uint64( 1 ); seed <= uint64( *seaGames ); seed++ {
					state := botsPlay( t , sea , seats , seed , func( state *State ) {
						if err := seaSound( state ); err != nil { t.Fatalf( "seed %d turn %d: %v" , seed , state.TurnNo , err ) }
					} )
					turns += state.TurnNo
					for _ , edge := range state.Board.Edges {
						if edge.ship() { ships++ }
					}
					if state.Winner >= 0 { points += state.Points( state.Winner , true ) }
				}
				t.Logf( "%.0f turns, %.1f ships, winner on %.1f points" , float64( turns ) / float64( *seaGames ) , float64( ships ) / float64( *seaGames ) , float64( points ) / float64( *seaGames ) )
			} )
		}
	}
}

// Nothing a view carries gives away what nobody may know yet.
func TestSeaSecrets( t *testing.T ) {
	for _ , sea := range []string{ "mist" , "castaways" } {
		state := seaGame( sea , 4 , 5 )
		for seat := -1; seat < 4; seat++ {
			body , err := json.Marshal( state.ViewFor( seat ) )
			if err != nil { t.Fatal( err ) }
			shown := map[ string ]any{}
			json.Unmarshal( body , &shown )
			for _ , key := range []string{ "fog_hexes" , "fog_numbers" , "gift_cards" , "deck" } {
				if _ , found := shown[ key ]; found { t.Errorf( "%s: the view carries %s" , sea , key ) }
			}
		}
		for _ , hex := range state.Board.Hexes {
			if hex.Terrain == Fog && ( hex.Number != 0 || hex.Region != 0 ) { t.Errorf( "a hidden hex says %+v" , hex ) }
		}
		for _ , gift := range state.Board.Gifts {
			if gift.Kind == GiftCard && gift.Resource != -1 { t.Errorf( "a hidden card says %+v" , gift ) }
		}
	}
}

// A ship placed in setup is not new on the first turn, so it may move then
// (S-6.3).
func TestSetupShipsMoveOnTheFirstTurn( t *testing.T ) {
	state := seaGame( "islets" , 2 , 4 )
	rng := rand.New( rand.NewPCG( 4 , 4 ) )
	for step := 0; state.Phase == PhaseSetupSettlement || state.Phase == PhaseSetupRoad; step++ {
		if step > 20 { t.Fatal( "setup does not end" ) }
		seat := state.Actor
		if state.Phase == PhaseSetupSettlement {
			spot := -1
			for _ , v := range state.settlementSpots( seat , true ) {
				if len( state.shipSpots( seat , v ) ) > 0 { spot = v }
			}
			apply( t , state , rng , seat , Action{ Type: ActBuildSettlement , Vertex: spot } )
			continue
		}
		apply( t , state , rng , seat , Action{ Type: ActBuildShip , Edge: state.shipSpots( seat , state.SetupVertex )[ 0 ] } )
	}
	state.Phase = PhaseMain
	if moves := state.shipMoves( state.Turn ); len( moves ) != 2 { t.Errorf( "%d of the two starting ships may move" , len( moves ) ) }
}
