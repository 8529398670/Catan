package engine

import (
	fmt "fmt"
	rand "math/rand/v2"
	slices "slices"
	testing "testing"
)

// Tests of Traders & Barbarians on a sea map (docs/spec/06-combinations.md,
// X-12).

// commerceSeaOptions is the scenario on sea map sea.
func commerceSeaOptions( seats int , sea string ) ( options Options ) {
	options = SeaOptions( seats , sea )
	options.Scenarios = []string{ ScenarioCommerce }
	options.WinPoints = 0
	return
}

// commerceSea is a game of the scenario on sea past setup, seat 0 in its main
// phase.
func commerceSea( sea string , seats int , seed uint64 ) ( state *State , rng *rand.Rand ) {
	state = New( rand.New( rand.NewPCG( seed , 77 ) ) , seatList( seats ) , commerceSeaOptions( seats , sea ) )
	rng = rand.New( rand.NewPCG( seed , 5 ) )
	state.First , state.Turn , state.Actor , state.TurnNo = 0 , 0 , 0 , 3
	state.Phase , state.Rolled = PhaseMain , true
	state.SetupIndex , state.SetupVertex = len( state.SetupOrder ) , -1
	return
}

// X-12: the scenario goes on three maps only, alone, and not with Cities &
// Knights; it adds 3 to the map's points.
func TestCommerceSeaOptions( t *testing.T ) {
	fits := SeaScenarios[ 0 ].Maps
	for _ , sea := range SeaMaps {
		options := commerceSeaOptions( 4 , sea )
		reason := Clash( options , 4 )
		got := options.Normalize( 4 )
		if !slices.Contains( fits , sea ) {
			if reason == "" || got.Scenarios != nil || got.Sea != sea { t.Errorf( "%s: reason %q, scenarios %v" , sea , reason , got.Scenarios ) }
			continue
		}
		if reason != "" || !got.Plays( ScenarioCommerce ) { t.Errorf( "%s: reason %q, scenarios %v" , sea , reason , got.Scenarios ) }
		if want := seaModes[ sea ].win + 3; got.WinPoints != want || UsualPoints( got ) != want { t.Errorf( "%s: %d points, want %d" , sea , got.WinPoints , want ) }
		with := options
		with.Cities = true
		if Clash( with , 4 ) == "" || with.Normalize( 4 ).Scenarios != nil { t.Errorf( "%s: goes with cities" , sea ) }
		with = options
		with.Scenarios = []string{ ScenarioCommerce , ScenarioFishing }
		if Clash( with , 4 ) == "" { t.Errorf( "%s: goes with two scenarios" , sea ) }
		with.Scenarios = []string{ ScenarioFishing }
		if Clash( with , 4 ) == "" { t.Errorf( "%s: goes with fishing" , sea ) }
	}
	rules := SetupRulesNow()
	if len( rules.SeaScenarios ) != 1 || rules.SeaScenarios[ 0 ].Points != 3 { t.Errorf( "setup %+v" , rules.SeaScenarios ) }
}

// X-12: three open commodity hexes with no number, on the starting island and
// on its coast, far apart; three barbarians on its land; no bandit or pirate;
// wagons, gold and the scenario's deck.
func TestCommerceSeaBoard( t *testing.T ) {
	for _ , sea := range SeaScenarios[ 0 ].Maps {
		for seats := 3; seats <= 6; seats++ {
			for seed := uint64( 1 ); seed <= 6; seed++ {
				state , _ := commerceSea( sea , seats , seed )
				board := &state.Board
				name := fmt.Sprintf( "%s, %d seats, seed %d" , sea , seats , seed )
				if board.Robber != -1 || board.Pirate != -1 { t.Errorf( "%s: bandit %d, pirate %d" , name , board.Robber , board.Pirate ) }
				if len( board.Plazas ) != 3 { t.Fatalf( "%s: %d plazas" , name , len( board.Plazas ) ) }
				kinds := []string{}
				near := board.neighbors()
				for _ , plaza := range board.Plazas {
					hex := board.Hexes[ plaza.Hex ]
					kinds = append( kinds , plaza.Kind )
					if hex.Terrain != plaza.Kind || hex.Number != 0 || len( plaza.Paths ) != 6 { t.Errorf( "%s: plaza %+v on %+v" , name , plaza , hex ) }
					if len( board.Start ) > 0 && !has( board.Start , hex.Region ) { t.Errorf( "%s: %s off the starting island" , name , plaza.Kind ) }
					coast := false
					for _ , next := range near[ plaza.Hex ] {
						if board.Hexes[ next ].Terrain == Sea { coast = true }
					}
					if !coast { t.Errorf( "%s: %s inland" , name , plaza.Kind ) }
					for _ , other := range board.Plazas {
						if other.Hex != plaza.Hex && has( near[ plaza.Hex ] , other.Hex ) { t.Errorf( "%s: commodity hexes side by side" , name ) }
					}
				}
				slices.Sort( kinds )
				if !slices.Equal( kinds , []string{ Glassworks , Palace , Quarry } ) { t.Errorf( "%s: kinds %v" , name , kinds ) }
				for i := range board.Edges {
					if board.closedSide( i ) { t.Errorf( "%s: closed side %d" , name , i ) }
				}
				reds := 0
				for i , hex := range board.Hexes {
					if !red( hex.Number ) { continue }
					reds++
					for _ , next := range near[ i ] {
						if red( board.Hexes[ next ].Number ) { t.Errorf( "%s: 6 or 8 side by side" , name ) }
					}
				}
				if reds == 0 { t.Errorf( "%s: no 6 or 8" , name ) }
				commerce := state.Commerce
				if len( commerce.Raiders ) != 3 { t.Errorf( "%s: raiders %v" , name , commerce.Raiders ) }
				for _ , edge := range commerce.Raiders {
					if !board.roadSide( edge ) || len( board.Edges[ edge ].Hexes ) != 2 { t.Errorf( "%s: raider on %d" , name , edge ) }
				}
				if state.Players[ 0 ].Gold != CommerceGold || !state.GoldOn || slices.Contains( state.Deck , Monopoly ) || !slices.Contains( state.Deck , CardJourney ) {
					t.Errorf( "%s: gold %d, deck %v" , name , state.Players[ 0 ].Gold , state.Deck )
				}
				if state.Players[ 0 ].Ships != PiecesShips { t.Errorf( "%s: %d ships" , name , state.Players[ 0 ].Ships ) }
				view := state.ViewFor( 0 )
				if view.Map == nil || view.Map.Bandit || view.Map.Pirate || view.Map.Route || view.Commerce == nil { t.Errorf( "%s: view %+v" , name , view.Map ) }
			}
		}
	}
}

// X-12 rule 1: a side at sea costs a wagon 2 points, or 1 along a ship, and a
// gold to the ship's owner when it is not the wagon's.
func TestCommerceSeaCrossing( t *testing.T ) {
	state , _ := commerceSea( "islets" , 3 , 2 )
	board := &state.Board
	sea := []int{}
	for i , edge := range board.Edges {
		if board.seaSide( i ) && !board.roadSide( i ) && len( edge.Hexes ) == 2 { sea = append( sea , i ) }
	}
	if len( sea ) < 3 { t.Fatalf( "%d sea sides" , len( sea ) ) }
	if mp , gold , payee := state.sideCost( 0 , sea[ 0 ] ); mp != OpenMP || gold != 0 || payee != -1 { t.Errorf( "open sea: %d mp, %d gold to %d" , mp , gold , payee ) }
	ship( state , 0 , sea[ 1 ] )
	if mp , gold , _ := state.sideCost( 0 , sea[ 1 ] ); mp != RoadMP || gold != 0 { t.Errorf( "own ship: %d mp, %d gold" , mp , gold ) }
	ship( state , 1 , sea[ 2 ] )
	if mp , gold , payee := state.sideCost( 0 , sea[ 2 ] ); mp != RoadMP || gold != TollGold || payee != 1 { t.Errorf( "rival's ship: %d mp, %d gold to %d" , mp , gold , payee ) }
	// The wagon sails: from a corner of the ship's side, over it, paying the
	// owner.
	edge := board.Edges[ sea[ 2 ] ]
	state.Commerce.Carts[ 0 ].Vertex = edge.A
	gold := state.Players[ 0 ].Gold
	if err := state.moveWagon( 0 , edge.B ); err != nil { t.Fatal( err ) }
	if state.Players[ 0 ].Gold != gold - TollGold || state.Players[ 1 ].Gold != CommerceGold + TollGold || state.Commerce.MP != cartMoves[ 0 ] - RoadMP {
		t.Errorf( "gold %d and %d, %d mp left" , state.Players[ 0 ].Gold , state.Players[ 1 ].Gold , state.Commerce.MP )
	}
}

// X-12 rule 3: a barbarian may be put at sea, and robs a ship's owner as it
// would a road's.
func TestCommerceSeaRaid( t *testing.T ) {
	state , _ := commerceSea( "divide" , 3 , 3 )
	state.Phase , state.Rolled = PhaseRoll , false
	rng := rngRolling( t , 7 )
	spots := state.raiderSpots()
	at := -1
	for _ , edge := range spots {
		if !state.Board.roadSide( edge ) { at = edge }
	}
	if at < 0 { t.Fatal( "no sea side for a barbarian" ) }
	ship( state , 1 , at )
	state.Players[ 1 ].Hand = Res{ 0 , 0 , 0 , 0 , 1 }
	apply( t , state , rng , 0 , Action{ Type: ActRoll } )
	choose( t , state , rng , 0 , ChoiceRaidFrom , Action{ Edge: state.Commerce.Raiders[ 0 ] } )
	choose( t , state , rng , 0 , ChoiceRaidTo , Action{ Edge: at } )
	if state.Commerce.Raiders[ 0 ] != at || state.Players[ 1 ].Hand.Total() != 0 || state.Players[ 0 ].Hand[ Ore ] != 1 { t.Errorf( "raiders %v, hands %v %v" , state.Commerce.Raiders , state.Players[ 0 ].Hand , state.Players[ 1 ].Hand ) }
}

// Bot games of the scenario on each of its maps finish, with commodities
// delivered and every card and commodity accounted for.
func TestCommerceSeaBotGames( t *testing.T ) {
	for _ , sea := range SeaScenarios[ 0 ].Maps {
		t.Run( sea , func( t *testing.T ) {
			t.Parallel()
			counts := map[ string ]int{}
			for seed := uint64( 1 ); seed <= 8; seed++ {
				rng := rand.New( rand.NewPCG( seed , 313 ) )
				seats := 3 + int( seed % 4 )
				options := commerceSeaOptions( seats , sea )
				options.Ports = seed % 3 == 0
				state := New( rng , seatList( seats ) , options )
				bots := make( []bool , seats )
				for i := range bots { bots[ i ] = true }
				bank := state.Bank
				goods := 0
				for _ , stack := range state.Commerce.Stacks { goods += len( stack ) }
				for moves := 0; state.Phase != PhaseFinished; moves++ {
					if moves > arenaMoveLimit { t.Fatalf( "seed %d: no winner after %d turns" , seed , state.TurnNo ) }
					seat , action , ok := BotNext( state , bots )
					if !ok { t.Fatalf( "seed %d: nobody has a move in %s" , seed , state.Phase ) }
					if err := Apply( state , rng , seat , action ); err != nil { t.Fatalf( "seed %d turn %d: seat %d refused %+v: %v" , seed , state.TurnNo , seat , action , err ) }
					counts[ action.Type ]++
					left := 0
					for _ , stack := range state.Commerce.Stacks { left += len( stack ) }
					for _ , cart := range state.Commerce.Carts {
						left += cart.Delivered
						if cart.Load != "" { left++ }
					}
					if left != goods { t.Fatalf( "seed %d: %d commodities of %d" , seed , left , goods ) }
					if state.Board.Robber != -1 || state.Board.Pirate != -1 || state.LongestRoad >= 0 { t.Fatalf( "seed %d: bandit %d, pirate %d, route %d" , seed , state.Board.Robber , state.Board.Pirate , state.LongestRoad ) }
					if err := commerceSeaSound( state , bank ); err != nil { t.Fatalf( "seed %d: %v" , seed , err ) }
				}
				if !state.wins( state.Winner ) { t.Errorf( "seed %d: winner %d has %d points" , seed , state.Winner , state.Points( state.Winner , true ) ) }
				for _ , cart := range state.Commerce.Carts { counts[ "delivered" ] += cart.Delivered }
				counts[ "turns" ] += state.TurnNo
			}
			if counts[ "delivered" ] == 0 || counts[ ActMoveWagon ] == 0 { t.Errorf( "8 games: %v" , counts ) }
			t.Logf( "8 games: %v" , counts )
		} )
	}
}

// commerceSeaSound is what must hold after every move: every card is in the
// bank or a hand, and nothing waits on a choice nobody has.
func commerceSeaSound( state *State , bank Res ) ( err error ) {
	total := state.Bank
	for _ , player := range state.Players {
		if !player.Hand.valid() { return fmt.Errorf( "a hand of %v" , player.Hand ) }
		total = total.Plus( player.Hand )
	}
	if total != bank { return fmt.Errorf( "%v cards in all, want %v" , total , bank ) }
	if state.Phase == PhaseChoice && len( state.Choices ) == 0 { return fmt.Errorf( "waiting for a choice nobody has" ) }
	if state.Phase == PhaseSteps { return fmt.Errorf( "left between steps" ) }
	return
}
