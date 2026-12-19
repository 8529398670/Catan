package engine

import (
	rand "math/rand/v2"
	testing "testing"
)

// pirateLairs is a Pirate Lairs game for n seats with the setup played by
// the bots, then seat 0 on turn in its main phase.
func pirateLairs( t *testing.T , n int ) ( state *State , rng *rand.Rand ) {
	t.Helper()
	rng = newRng()
	state = New( rng , seatList( n ) , Options{ Board: BoardStandard , Scenarios: []string{ ScenarioPirateLairs } } )
	bots := make( []bool , n )
	for i := range bots { bots[ i ] = true }
	for state.Phase != PhaseRoll {
		seat , action , ok := BotNext( state , bots )
		if !ok { t.Fatalf( "nobody moves in %s" , state.Phase ) }
		if err := Apply( state , rng , seat , action ); err != nil { t.Fatalf( "setup: seat %d refused %+v: %v" , seat , action , err ) }
	}
	state.Turn , state.Actor = 0 , 0
	state.Phase , state.Rolled = PhaseMain , true
	return
}

// reveal turns hex face up as terrain for seat, as a ship would.
func reveal( state *State , seat int , hex int , terrain string ) {
	state.Explorers.Hidden[ hex ] = terrain
	state.explore( seat , hex )
}

// hiddenOf is the face-down hexes of a region, in board order.
func hiddenOf( state *State , region int ) ( hexes []int ) {
	for i , hex := range state.Board.Hexes {
		if hex.Terrain == Fog && hex.Region == region { hexes = append( hexes , i ) }
	}
	return
}

// openSea turns every face-down hex but keep into plain sea, unpaid.
func openSea( state *State , keep int ) {
	for i , hex := range state.Board.Hexes {
		if hex.Terrain == Fog && i != keep { state.Board.Hexes[ i ].Terrain , state.Explorers.Hidden[ i ] = Sea , "" }
	}
}

// sideOf is a sea side of hex, one no ship is on, -1 for none.
func sideOf( state *State , hex int ) ( edge int ) {
	edge = -1
	for i , side := range state.Board.Edges {
		if has( side.Hexes , hex ) && state.Board.voyageSide( i ) && state.shipsOn( i ) == 0 && len( state.Board.hiddenAt( i ) ) == 0 && edge < 0 { edge = i }
	}
	return
}

// E-18: the map, the face-down hexes with their gold fields, the marked
// corners and the three rounds of the setup.
func TestPirateLairsBoard( t *testing.T ) {
	rng := newRng()
	state := New( rng , seatList( 4 ) , Options{ Board: BoardStandard , Scenarios: []string{ ScenarioPirateLairs } } )
	terrains := map[ string ]int{}
	for _ , hex := range state.Board.Hexes { terrains[ hex.Terrain ]++ }
	if len( state.Board.Hexes ) != 57 || terrains[ Sea ] != 20 || terrains[ Fog ] != 22 {
		t.Fatalf( "%d hexes: %v" , len( state.Board.Hexes ) , terrains )
	}
	for name , count := range map[ string ]int{ Hills: 2 , Forest: 4 , Pasture: 4 , Fields: 2 , Mountains: 3 } {
		if terrains[ name ] != count { t.Errorf( "%d %s, want %d" , terrains[ name ] , name , count ) }
	}
	hidden := map[ int ]map[ string ]int{ DeckNorth: {} , DeckSouth: {} }
	for i , hex := range state.Board.Hexes {
		if hex.Terrain == Fog { hidden[ hex.Region ][ state.Explorers.Hidden[ i ] ]++ }
	}
	for name , count := range lairsNorth {
		if hidden[ DeckNorth ][ name ] != count { t.Errorf( "north: %v" , hidden[ DeckNorth ] ) }
	}
	for name , count := range lairsSouth {
		if hidden[ DeckSouth ][ name ] != count { t.Errorf( "south: %v" , hidden[ DeckSouth ] ) }
	}
	starts := map[ int ]bool{}
	for _ , vertex := range state.Explorers.Starts {
		starts[ vertex ] = true
		if !state.Board.coastal( vertex ) || !state.Board.dry( vertex ) { t.Errorf( "start corner %d is not on the coast" , vertex ) }
	}
	if len( starts ) != 14 { t.Errorf( "%d marked corners" , len( starts ) ) }
	if len( state.Explorers.Tokens ) != len( lairTokens ) { t.Errorf( "%d lair tokens" , len( state.Explorers.Tokens ) ) }
	if state.Phase != PhaseSetupSettlement || len( state.SetupOrder ) != 12 || state.Actor != state.First {
		t.Fatalf( "phase %s, setup %v, actor %d" , state.Phase , state.SetupOrder , state.Actor )
	}
	for i , round := range state.Explorers.Rounds {
		if round != 1 + i / 4 { t.Errorf( "setup turn %d is round %d" , i , round ) }
	}
	// The first round only takes marked corners.
	for i := range state.Board.Vertices {
		if starts[ i ] { continue }
		if state.settlementSpot( state.Actor , i , true ) {
			if err := Apply( state , rng , state.Actor , Action{ Type: ActBuildSettlement , Vertex: i } ); err == nil { t.Fatalf( "a harbor settlement went on unmarked corner %d" , i ) }
			break
		}
	}
	if view := state.ViewFor( state.Actor ); view.Explorers.Round != 1 || len( view.Legal.Settlements ) != 14 || view.Explorers.Tokens != nil {
		t.Errorf( "round %d, %d spots, tokens %v" , view.Explorers.Round , len( view.Legal.Settlements ) , view.Explorers.Tokens )
	}
}

// E-16.3, E-16.5: each player ends the setup with a harbor settlement on a
// marked corner, a settlement, a road and a ship carrying a settler, and 3
// points; two players also leave two neutral pieces each.
func TestPirateLairsSetup( t *testing.T ) {
	for _ , n := range []int{ 2 , 3 , 4 } {
		state , _ := pirateLairs( t , n )
		for seat := range state.Players {
			if state.Points( seat , true ) != 3 { t.Errorf( "%d seats: seat %d has %d points" , n , seat , state.Points( seat , true ) ) }
			ships := fleetOf( state , seat )
			if len( ships ) != 1 || !ships[ 0 ].settler() || !state.Board.nearPort( ships[ 0 ].Edge , seat ) { t.Errorf( "%d seats: seat %d ships %+v" , n , seat , ships ) }
			ports := 0
			for i , vertex := range state.Board.Vertices {
				if vertex.Owner == seat && vertex.Port {
					ports++
					if !has( state.Explorers.Starts , i ) { t.Errorf( "%d seats: seat %d's harbor settlement is off the marks" , n , seat ) }
				}
			}
			if ports != 1 || state.Players[ seat ].Crews != CrewPieces || state.Players[ seat ].Gold != ExplorerGold { t.Errorf( "%d seats: seat %d" , n , seat ) }
		}
		neutral , harbors := 0 , 0
		for _ , vertex := range state.Board.Vertices {
			if vertex.Neutral { neutral++ }
			if vertex.Neutral && vertex.Port { harbors++ }
		}
		if want := map[ int ]int{ 2: 4 }[ n ]; neutral != want || harbors * 2 != want { t.Errorf( "%d seats: %d neutral pieces, %d harbors" , n , neutral , harbors ) }
		if err := explorersSound( state ); err != nil { t.Errorf( "%d seats: %v" , n , err ) }
	}
}

// E-10.2, E-5.3: a 7 puts the roller's pirate ship on a sea hex away from
// the starting island, and it robs a rival with a ship beside it: a card,
// or a gold from one with none.
func TestPirateLairsSeven( t *testing.T ) {
	state , rng := pirateLairs( t , 3 )
	rival := fleetOf( state , 1 )[ 0 ]
	// Find open sea away from the island and sail the rival's ship beside it.
	target := -1
	for _ , hex := range state.pirateHexes( -1 ) {
		if edge := sideOf( state , hex ); edge >= 0 && target < 0 {
			target = hex
			state.Explorers.Ships[ state.shipAt( rival.ID ) ].Edge = edge
		}
	}
	if target < 0 { t.Fatal( "no open sea for the pirate" ) }
	handOut( state , 1 , Res{} )
	state.Players[ 1 ].Gold = 3
	state.Phase , state.Rolled = PhaseSteps , true
	state.Dice = [ 2 ]int{ 3 , 4 }
	state.Steps = []string{ StepResolve , PhaseMain }
	state.proceed( rng )
	choice := state.choiceOf( 0 )
	if state.Phase != PhaseChoice || choice == nil || choice.Kind != ChoicePirateShip { t.Fatalf( "phase %s, choice %+v" , state.Phase , choice ) }
	for _ , hex := range choice.Spots {
		if state.Board.homeIsland( hex ) || state.Board.Hexes[ hex ].Terrain != Sea { t.Errorf( "the pirate may go to hex %d" , hex ) }
	}
	gold := state.Players[ 0 ].Gold
	if err := Apply( state , rng , 0 , Action{ Type: ActChoose , Choice: choice.ID , Hex: target } ); err != nil { t.Fatal( err ) }
	if state.Explorers.Pirate != target || state.Explorers.Captain != 0 { t.Fatalf( "pirate %d of %d" , state.Explorers.Pirate , state.Explorers.Captain ) }
	if state.Players[ 0 ].Gold != gold + 1 || state.Players[ 1 ].Gold != 2 || state.Phase != PhaseMain { t.Fatalf( "gold %d and %d, phase %s" , state.Players[ 0 ].Gold , state.Players[ 1 ].Gold , state.Phase ) }
	// The next 7, by another seat, sends this pirate home and not to the same hex.
	state.Actor , state.Turn = 1 , 1
	state.Phase , state.Dice , state.Steps = PhaseSteps , [ 2 ]int{ 1 , 6 } , []string{ StepResolve , PhaseMain }
	state.proceed( rng )
	choice = state.choiceOf( 1 )
	if choice == nil || has( choice.Spots , target ) { t.Fatalf( "choice %+v" , choice ) }
	if err := Apply( state , rng , 1 , Action{ Type: ActChoose , Choice: choice.ID , Hex: choice.Spots[ 0 ] } ); err != nil { t.Fatal( err ) }
	if state.Explorers.Captain != 1 { t.Fatalf( "the pirate is seat %d's" , state.Explorers.Captain ) }
	if err := explorersSound( state ); err != nil { t.Fatal( err ) }
}

// E-10.3: sailing along an opposing pirate's hex costs a gold, once a ship
// a turn; a seat with no gold cannot.
func TestPirateLairsTribute( t *testing.T ) {
	state , rng := pirateLairs( t , 3 )
	ship := fleetOf( state , 0 )[ 0 ]
	// Put seat 1's pirate on a sea hex the ship touches.
	pirate := -1
	for _ , hex := range state.Board.Edges[ ship.Edge ].Hexes {
		if state.Board.Hexes[ hex ].Terrain == Sea { pirate = hex }
	}
	state.Explorers.Pirate , state.Explorers.Captain = pirate , 1
	state.Players[ 0 ].Gold = 1
	tolls := 0
	for _ , reach := range state.reaches( ship ) {
		if reach.Tribute { tolls++ }
	}
	if tolls == 0 { t.Fatal( "leaving the pirate's side costs nothing" ) }
	state.Players[ 0 ].Gold = 0
	if len( state.reaches( ship ) ) != 0 { t.Fatalf( "a ship with no gold may leave: %v" , state.reaches( ship ) ) }
	state.Players[ 0 ].Gold = 2
	reach := state.reaches( ship )[ 0 ]
	if err := Apply( state , rng , 0 , Action{ Type: ActSail , Ship: ship.ID , Edge: reach.Edge } ); err != nil { t.Fatal( err ) }
	moved , _ := state.ownShip( 0 , ship.ID )
	if state.Players[ 0 ].Gold != 1 || !moved.Paid { t.Fatalf( "gold %d, paid %v" , state.Players[ 0 ].Gold , moved.Paid ) }
	for _ , more := range state.reaches( *moved ) {
		if more.Tribute { t.Fatal( "a ship pays twice in a turn" ) }
	}
	// The pirate's own seat pays nothing.
	state.Explorers.Captain = 0
	for _ , more := range state.reaches( fleetOf( state , 0 )[ 0 ] ) {
		if more.Tribute { t.Fatal( "a seat pays its own pirate" ) }
	}
}

// E-10.4: an unmoved ship beside an opposing pirate rolls once; a 6 sends
// it home and puts the chaser's own to sea elsewhere.
func TestPirateLairsChase( t *testing.T ) {
	won , lost := false , false
	for seed := uint64( 1 ); seed <= 40 && !( won && lost ); seed++ {
		state , _ := pirateLairs( t , 3 )
		rng := rand.New( rand.NewPCG( seed , 7 ) )
		ship := fleetOf( state , 0 )[ 0 ]
		pirate := -1
		for _ , hex := range state.Board.Edges[ ship.Edge ].Hexes {
			if state.Board.Hexes[ hex ].Terrain == Sea { pirate = hex }
		}
		state.Explorers.Pirate , state.Explorers.Captain = pirate , 2
		if !state.canChase( ship ) { t.Fatal( "the ship cannot chase" ) }
		if err := Apply( state , rng , 0 , Action{ Type: ActChasePirate , Ship: ship.ID } ); err != nil { t.Fatal( err ) }
		fought , _ := state.ownShip( 0 , ship.ID )
		if state.canChase( *fought ) { t.Fatal( "a ship chases twice" ) }
		if !state.Explorers.Moving { t.Fatal( "a chase leaves the action phase open" ) }
		if state.Phase == PhaseChoice {
			won = true
			choice := state.choiceOf( 0 )
			if choice == nil || choice.Kind != ChoicePirateShip || has( choice.Spots , pirate ) || state.Explorers.Captain != -1 { t.Fatalf( "choice %+v, captain %d" , choice , state.Explorers.Captain ) }
			if err := Apply( state , rng , 0 , Action{ Type: ActChoose , Choice: choice.ID , Hex: choice.Spots[ 0 ] } ); err != nil { t.Fatal( err ) }
			if state.Explorers.Captain != 0 || state.Phase != PhaseMain { t.Fatalf( "captain %d, phase %s" , state.Explorers.Captain , state.Phase ) }
		} else {
			lost = true
			if state.Explorers.Pirate != pirate || state.Explorers.Captain != 2 { t.Fatal( "a failed chase moved the pirate" ) }
		}
	}
	if !won || !lost { t.Fatalf( "won %v, lost %v in 40 tries" , won , lost ) }
}

// E-12: a gold field found is locked by a lair; three crews take it, and at
// the end of the turn each player there takes 2 gold and moves along the
// track, the hero once more, and the field pays 2 gold a building.
func TestPirateLairsCapture( t *testing.T ) {
	state , rng := pirateLairs( t , 3 )
	field := hiddenOf( state , DeckNorth )[ 0 ]
	openSea( state , field )
	gold := state.Players[ 0 ].Gold
	reveal( state , 0 , field , GoldField )
	if state.Players[ 0 ].Gold != gold + ExploreGold || len( state.Explorers.Lairs ) != 1 || !state.locked( field ) { t.Fatalf( "gold %d, lairs %+v" , state.Players[ 0 ].Gold , state.Explorers.Lairs ) }
	if view := state.ViewFor( 1 ); view.Explorers.Lairs[ 0 ].Number != 0 { t.Fatal( "the lair's number shows" ) }
	for _ , vertex := range state.Board.Hexes[ field ].Vertices {
		if state.settlementSpot( 0 , vertex , true ) { t.Fatalf( "a settlement may go on corner %d of a lair" , vertex ) }
	}
	// Two crews of seat 0's and one of seat 1's arrive by ship.
	side := sideOf( state , field )
	ship := fleetOf( state , 0 )[ 0 ]
	at := state.shipAt( ship.ID )
	state.Explorers.Ships[ at ].Edge , state.Explorers.Ships[ at ].Cargo = side , []string{ CargoCrew , CargoCrew }
	state.Players[ 0 ].Settlers++
	state.Players[ 0 ].Crews -= 2
	rival := state.shipAt( fleetOf( state , 1 )[ 0 ].ID )
	state.Explorers.Ships[ rival ].Edge , state.Explorers.Ships[ rival ].Cargo = side , []string{ CargoCrew }
	state.Players[ 1 ].Settlers++
	state.Players[ 1 ].Crews--
	if err := explorersSound( state ); err != nil { t.Fatal( err ) }
	for i := 0; i < 2; i++ {
		if err := Apply( state , rng , 0 , Action{ Type: ActLandCrew , Ship: ship.ID , Hex: field } ); err != nil { t.Fatal( err ) }
	}
	state.Explorers.Lairs[ 0 ].Crews = append( state.Explorers.Lairs[ 0 ].Crews , 1 )
	state.Explorers.Ships[ rival ].Cargo = nil
	state.Explorers.Lairs[ 0 ].Taken = true
	if state.Explorers.Lairs[ 0 ].Captured { t.Fatal( "captured before the turn ends" ) }
	number := state.Explorers.Lairs[ 0 ].Number
	before := []int{ state.Players[ 0 ].Gold , state.Players[ 1 ].Gold }
	if err := Apply( state , rng , 0 , Action{ Type: ActEndTurn } ); err != nil { t.Fatal( err ) }
	lair := state.Explorers.Lairs[ 0 ]
	if !lair.Captured || state.Board.Hexes[ field ].Number != number || len( lair.Crews ) != 2 { t.Fatalf( "lair %+v" , lair ) }
	if state.Players[ 0 ].Gold != before[ 0 ] + LairGold || state.Players[ 1 ].Gold != before[ 1 ] + LairGold { t.Fatalf( "gold %d, %d" , state.Players[ 0 ].Gold , state.Players[ 1 ].Gold ) }
	track := state.Explorers.Track
	if track[ 0 ] + track[ 1 ] != 3 || track[ 2 ] != 0 { t.Fatalf( "track %v" , track ) }
	hero := 0
	if track[ 1 ] == 2 { hero = 1 }
	if state.scourge() != hero || state.missionPoints( hero ) != trackPoints[ 2 ] + BonusPoints || state.missionPoints( 1 - hero ) != trackPoints[ 1 ] {
		t.Fatalf( "scourge %d, points %d and %d" , state.scourge() , state.missionPoints( 0 ) , state.missionPoints( 1 ) )
	}
	if err := explorersSound( state ); err != nil { t.Fatal( err ) }
	// Building is open beside it now, and a roll of its number pays gold.
	corner := -1
	for _ , vertex := range state.Board.Hexes[ field ].Vertices {
		if state.settlementSpot( 2 , vertex , true ) && corner < 0 { corner = vertex }
	}
	if corner < 0 { t.Fatal( "the captured field takes no settlement" ) }
	state.Board.Vertices[ corner ].Owner = 2
	state.Players[ 2 ].Settlements--
	paid := state.Players[ 2 ].Gold
	state.fieldGold( number )
	if state.Players[ 2 ].Gold != paid + FieldGold { t.Fatalf( "the field paid %d" , state.Players[ 2 ].Gold - paid ) }
	// The hero's crews may be picked up again.
	state.Actor , state.Turn , state.Phase = 0 , 0 , PhaseMain
	state.clearExplorers()
	if mine := removeOthers( state.Explorers.Lairs[ 0 ].Crews , 0 ); len( mine ) > 0 {
		if len( state.boards( *state.explorersShip( ship.ID ) ) ) != 1 { t.Fatal( "the crew cannot be taken back" ) }
		if err := Apply( state , rng , 0 , Action{ Type: ActBoardCrew , Ship: ship.ID , Hex: field } ); err != nil { t.Fatal( err ) }
	}
	if err := explorersSound( state ); err != nil { t.Fatal( err ) }
}

// explorersShip is the ship with this id.
func ( state *State ) explorersShip( id int ) ( ship *Vessel ) {
	ship = &state.Explorers.Ships[ state.shipAt( id ) ]
	return
}

// E-7.5, E-8.1: a crew takes one carrying space and a settler two.
func TestPirateLairsCrews( t *testing.T ) {
	state , rng := pirateLairs( t , 3 )
	handOut( state , 0 , Res{ 5 , 5 , 5 , 5 , 5 } )
	ship := fleetOf( state , 0 )[ 0 ]
	ports , ships := state.crewSpots( 0 )
	if len( ships ) != 0 || len( ports ) != 1 { t.Fatalf( "a crew may go to %v and ships %v" , ports , ships ) }
	port := ports[ 0 ]
	for i := 0; i < 2; i++ {
		if err := Apply( state , rng , 0 , Action{ Type: ActBuildCrew , Vertex: port } ); err != nil { t.Fatal( err ) }
	}
	if err := Apply( state , rng , 0 , Action{ Type: ActBuildCrew , Vertex: port } ); err == nil { t.Fatal( "a third crew fit on a harbor settlement" ) }
	if state.Players[ 0 ].Crews != CrewPieces - 2 || state.Players[ 0 ].Hand != ( Res{ 5 , 5 , 3 , 5 , 3 } ) { t.Fatalf( "crews %d, hand %v" , state.Players[ 0 ].Crews , state.Players[ 0 ].Hand ) }
	loads , _ := state.stows( ship )
	if len( loads ) != 0 { t.Fatalf( "a crew boards a ship carrying a settler: %v" , loads ) }
	if err := Apply( state , rng , 0 , Action{ Type: ActLandSettler , Ship: ship.ID , Vertex: -1 } ); err == nil { t.Fatal( "landed a settler nowhere" ) }
	if err := explorersSound( state ); err != nil { t.Fatal( err ) }
}

// Bots play Pirate Lairs to the end: lairs are found and taken, pirates put
// to sea and chased, and somebody reaches 12.
func TestPirateLairsBotGames( t *testing.T ) {
	counts := map[ string ]int{}
	for seed := uint64( 1 ); seed <= 12; seed++ {
		rng := rand.New( rand.NewPCG( seed , 333 ) )
		seats := 2 + int( seed % 3 )
		state := New( rng , seatList( seats ) , Options{ Board: BoardStandard , Scenarios: []string{ ScenarioPirateLairs } } )
		bots := make( []bool , seats )
		for i := range bots { bots[ i ] = true }
		for moves := 0; state.Phase != PhaseFinished; moves++ {
			if moves > arenaMoveLimit { t.Fatalf( "seed %d: no winner after %d turns" , seed , state.TurnNo ) }
			seat , action , ok := BotNext( state , bots )
			if !ok { t.Fatalf( "seed %d: nobody has a move in %s" , seed , state.Phase ) }
			mark := state.LogSeq
			if err := Apply( state , rng , seat , action ); err != nil {
				t.Fatalf( "seed %d turn %d: seat %d refused %+v: %v" , seed , state.TurnNo , seat , action , err )
			}
			counts[ action.Type ]++
			for _ , entry := range state.Log {
				if entry.N <= mark { continue }
				switch entry.Kind {
				case "explore" , "pirate_ship" , "hero" , "steal" , "steal_gold" , "field_gold" , "chase":
					counts[ entry.Kind ]++
				case "sail":
					if entry.Args[ "tribute" ] != nil { counts[ "tribute" ]++ }
				}
			}
			if err := explorersSound( state ); err != nil { t.Fatalf( "seed %d: %v" , seed , err ) }
		}
		if !state.wins( state.Winner ) { t.Errorf( "seed %d: winner %d has %d points" , seed , state.Winner , state.Points( state.Winner , true ) ) }
		counts[ "turns" ] += state.TurnNo
	}
	for _ , kind := range []string{ ActSail , "explore" , ActLandSettler , ActBuildCrew , ActLandCrew , "hero" , "pirate_ship" , "field_gold" , ActBuildPort } {
		if counts[ kind ] == 0 { t.Errorf( "no %s in 12 games" , kind ) }
	}
	t.Logf( "in 12 games: %v" , counts )
}
