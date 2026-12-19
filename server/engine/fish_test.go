package engine

import (
	rand "math/rand/v2"
	testing "testing"
)

// fishGame is a Fish for Catan game for n seats with the setup played by
// the bots, then seat 0 on turn in its main phase.
func fishGame( t *testing.T , n int ) ( state *State , rng *rand.Rand ) {
	t.Helper()
	rng = newRng()
	state = New( rng , seatList( n ) , Options{ Board: BoardStandard , Scenarios: []string{ ScenarioFish } } )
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

// councilOf is the council hex.
func councilOf( state *State ) ( index int ) {
	index = -1
	for i , hex := range state.Board.Hexes {
		if hex.Council { index = i }
	}
	return
}

// shoalWith turns a face-down hex into a shoal with face, found by seat.
func shoalWith( state *State , seat int , hex int , face int ) {
	region := state.Board.Hexes[ hex ].Region - 1
	state.Explorers.Faces[ region ] = append( []int{ face } , state.Explorers.Faces[ region ]... )
	reveal( state , seat , hex , FishShoal )
}

// E-19: the map with the council hex, the face-down hexes with their shoals,
// the faces in play, the shuffled island and 15 points to win.
func TestFishBoard( t *testing.T ) {
	rng := newRng()
	state := New( rng , seatList( 4 ) , Options{ Board: BoardStandard , Scenarios: []string{ ScenarioFish } } )
	terrains := map[ string ]int{}
	for _ , hex := range state.Board.Hexes { terrains[ hex.Terrain ]++ }
	if len( state.Board.Hexes ) != 57 || terrains[ Sea ] != 20 || terrains[ Fog ] != 22 {
		t.Fatalf( "%d hexes: %v" , len( state.Board.Hexes ) , terrains )
	}
	for name , count := range map[ string ]int{ Hills: 2 , Forest: 4 , Pasture: 4 , Fields: 2 , Mountains: 3 } {
		if terrains[ name ] != count { t.Errorf( "%d %s, want %d" , terrains[ name ] , name , count ) }
	}
	council := councilOf( state )
	if council < 0 || state.Board.Hexes[ council ].Terrain != Sea || !state.Board.homeIsland( council ) {
		t.Fatalf( "council hex %d" , council )
	}
	if has( state.pirateHexes( -1 ) , council ) { t.Error( "a pirate may stand on the council hex" ) }
	land := 0
	for _ , edge := range state.Board.Edges {
		if !has( edge.Hexes , council ) { continue }
		for _ , hex := range edge.Hexes {
			if state.Board.Hexes[ hex ].land() { land++ }
		}
	}
	if land != 1 { t.Errorf( "the council hex meets land on %d sides" , land ) }
	docks := state.ViewFor( 0 ).Explorers.Docks
	if len( docks ) != 2 { t.Fatalf( "docks %v" , docks ) }
	for i , dock := range docks {
		corner , hex := state.Board.Vertices[ dock ] , state.Board.Hexes[ council ]
		if corner.X != hex.X || corner.Y != hex.Y - 2 + 4 * i || state.Board.dry( dock ) { t.Errorf( "dock %d is not the council's top or bottom corner" , dock ) }
	}
	hidden := map[ int ]map[ string ]int{ DeckNorth: {} , DeckSouth: {} }
	for i , hex := range state.Board.Hexes {
		if hex.Terrain == Fog { hidden[ hex.Region ][ state.Explorers.Hidden[ i ] ]++ }
	}
	for name , count := range fishNorth {
		if hidden[ DeckNorth ][ name ] != count { t.Errorf( "north: %v" , hidden[ DeckNorth ] ) }
	}
	for name , count := range fishSouth {
		if hidden[ DeckSouth ][ name ] != count { t.Errorf( "south: %v" , hidden[ DeckSouth ] ) }
	}
	if hidden[ DeckNorth ][ Sea ] + hidden[ DeckSouth ][ Sea ] != 0 { t.Error( "sea among the face-down hexes" ) }
	if faces := state.Explorers.Faces; len( faces ) != 2 || len( faces[ 0 ] ) != 2 || len( faces[ 1 ] ) != 3 || faces[ 0 ][ 0 ] > 3 || faces[ 1 ][ 0 ] < 4 {
		t.Errorf( "faces %v" , faces )
	}
	if ScenarioWinPoints( ScenarioFish ) != 15 || state.Rules().WinPoints != 15 { t.Errorf( "played to %d" , state.Rules().WinPoints ) }
	if view := state.ViewFor( 0 ); view.Explorers.Faces != nil || view.Explorers.Hidden != nil { t.Error( "the view shows hidden faces" ) }
	// The island's land is laid out at random; the frame pasture stays.
	moved := false
	for seed := uint64( 1 ); seed <= 6 && !moved; seed++ {
		other := New( rand.New( rand.NewPCG( seed , 9 ) ) , seatList( 4 ) , Options{ Board: BoardStandard , Scenarios: []string{ ScenarioFish } } )
		for i , hex := range other.Board.Hexes {
			if hex.Region == 0 && hex.land() && hex.Terrain != NewFishBoard().Hexes[ i ].Terrain { moved = true }
			if hex.Number != NewFishBoard().Hexes[ i ].Number { t.Fatalf( "hex %d's number moved" , i ) }
		}
		if frame := len( pirateLairsRows[ 0 ] ) + len( pirateLairsRows[ 1 ] ) + len( pirateLairsRows[ 2 ] ); other.Board.Hexes[ frame ].Terrain != Pasture {
			t.Fatal( "the frame pasture moved" )
		}
	}
	if !moved { t.Error( "the island is never shuffled" ) }
}

// E-13.1, E-13.2: a shoal found pays 2 gold and shows its face; a cast for
// fish puts a haul on the shoal with the face rolled, once a turn, and
// ends the movement of the ship under way.
func TestFishCast( t *testing.T ) {
	state , rng := fishGame( t , 3 )
	shoals := hiddenOf( state , DeckSouth )
	gold := state.Players[ 0 ].Gold
	for face := 4; face <= 6; face++ { shoalWith( state , 0 , shoals[ face - 4 ] , face ) }
	if state.Players[ 0 ].Gold != gold + 3 * ExploreGold { t.Errorf( "gold %d, had %d" , state.Players[ 0 ].Gold , gold ) }
	for face := 4; face <= 6; face++ {
		hex := state.Board.Hexes[ shoals[ face - 4 ] ]
		if hex.Terrain != Sea || hex.Shoal != face || hex.Number != 0 { t.Fatalf( "shoal %+v" , hex ) }
	}
	ship := fleetOf( state , 0 )[ 0 ]
	sailed := false
	for _ , reach := range state.reaches( ship ) {
		if reach.Explore || sailed { continue }
		if err := Apply( state , rng , 0 , Action{ Type: ActSail , Ship: ship.ID , Edge: reach.Edge } ); err != nil { t.Fatal( err ) }
		sailed = true
	}
	casts := 0
	for state.Explorers.HaulSupply == FishHauls && casts < 60 {
		state.Explorers.Netted = false
		if err := Apply( state , rng , 0 , Action{ Type: ActCastNet } ); err != nil { t.Fatal( err ) }
		casts++
		if sailed && !state.explorersShip( ship.ID ).Done { t.Fatal( "the ship under way kept moving" ) }
		if !state.Explorers.Moving { t.Fatal( "a cast did not start the movement phase" ) }
	}
	if len( state.Explorers.Hauls ) != 1 || state.Explorers.HaulSupply != FishHauls - 1 { t.Fatalf( "hauls %v, supply %d" , state.Explorers.Hauls , state.Explorers.HaulSupply ) }
	if err := Apply( state , rng , 0 , Action{ Type: ActCastNet } ); err == nil { t.Error( "a second cast in a turn" ) }
	// A shoal with a haul, or the pirate, takes no other.
	hex := state.Explorers.Hauls[ 0 ]
	for i := 0; i < 40; i++ {
		state.Explorers.Netted = false
		state.Explorers.Pirate , state.Explorers.Captain = -1 , -1
		if err := Apply( state , rng , 0 , Action{ Type: ActCastNet } ); err != nil { t.Fatal( err ) }
	}
	count := 0
	for _ , one := range state.Explorers.Hauls {
		if one == hex { count++ }
	}
	if count != 1 { t.Errorf( "%d hauls on hex %d" , count , hex ) }
	if err := explorersSound( state ); err != nil { t.Error( err ) }
}

// E-13.3, E-11: an empty ship takes a haul from a shoal it touches, carries
// it in both spaces, and delivers it at a dock for a space on the fish
// track; the leader holds the bonus tile.
func TestFishDeliver( t *testing.T ) {
	state , rng := fishGame( t , 3 )
	shoal := hiddenOf( state , DeckNorth )[ 0 ]
	shoalWith( state , 0 , shoal , 2 )
	state.Explorers.Hauls , state.Explorers.HaulSupply = []int{ shoal } , FishHauls - 1
	ship := fleetOf( state , 0 )[ 0 ]
	edge := sideOf( state , shoal )
	moved := state.explorersShip( ship.ID )
	// The settler it carried goes back to stock.
	moved.Edge , moved.Cargo = edge , []string{ CargoCrew }
	state.Players[ 0 ].Settlers++
	state.Players[ 0 ].Crews--
	if len( state.catches( *moved ) ) != 0 { t.Error( "a ship with a crew takes a haul" ) }
	moved.Cargo = nil
	state.Players[ 0 ].Crews++
	if got := state.catches( *moved ); len( got ) != 1 || got[ 0 ] != shoal { t.Fatalf( "catches %v" , got ) }
	if err := Apply( state , rng , 0 , Action{ Type: ActCatchFish , Ship: ship.ID , Hex: shoal } ); err != nil { t.Fatal( err ) }
	if room( moved.Cargo ) != 0 || len( state.Explorers.Hauls ) != 0 { t.Fatalf( "cargo %v, hauls %v" , moved.Cargo , state.Explorers.Hauls ) }
	if err := Apply( state , rng , 0 , Action{ Type: ActDeliverFish , Ship: ship.ID } ); err == nil { t.Error( "delivered away from the docks" ) }
	moved.Edge = state.Board.Vertices[ state.docks()[ 0 ] ].Edges[ 0 ]
	points := state.Points( 0 , true )
	if err := Apply( state , rng , 0 , Action{ Type: ActDeliverFish , Ship: ship.ID } ); err != nil { t.Fatal( err ) }
	if state.Explorers.Fish[ 0 ] != 1 || state.fisher() != 0 || state.Explorers.HaulSupply != FishHauls || moved.carries() {
		t.Fatalf( "track %v, fisher %d, supply %d" , state.Explorers.Fish , state.fisher() , state.Explorers.HaulSupply )
	}
	if got := state.Points( 0 , true ); got != points + trackPoints[ 1 ] + BonusPoints { t.Errorf( "%d points, had %d" , got , points ) }
	// The three sides meeting at a dock deliver, and no others (E-16.4).
	sides := 0
	for e := range state.Board.Edges {
		if state.atDock( e ) { sides++ }
	}
	if sides != 6 { t.Errorf( "%d sides deliver, want 3 at each dock" , sides ) }
	// The lairs and fish tracks score apart, each with its own tile.
	state.Explorers.Track[ 1 ] , state.Explorers.Arrived[ 1 ] = 2 , 99
	if state.scourge() != 1 || state.fisher() != 0 { t.Errorf( "scourge %d, fisher %d" , state.scourge() , state.fisher() ) }
	if err := explorersSound( state ); err != nil { t.Error( err ) }
}

// E-10.2 step 4: a pirate ship put on a shoal sends its haul back.
func TestFishPirateScares( t *testing.T ) {
	state , rng := fishGame( t , 3 )
	shoal := hiddenOf( state , DeckSouth )[ 0 ]
	shoalWith( state , 1 , shoal , 5 )
	state.Explorers.Hauls , state.Explorers.HaulSupply = []int{ shoal } , FishHauls - 1
	if !has( state.pirateHexes( -1 ) , shoal ) { t.Fatal( "a pirate may not stand on a shoal" ) }
	state.placePirate( rng , 0 , shoal )
	if len( state.Explorers.Hauls ) != 0 || state.Explorers.HaulSupply != FishHauls { t.Errorf( "hauls %v, supply %d" , state.Explorers.Hauls , state.Explorers.HaulSupply ) }
}

// E-16.4: no ship is built on a side of the council away from land.
func TestFishCouncilShips( t *testing.T ) {
	state , _ := fishGame( t , 2 )
	council := councilOf( state )
	for seat := range state.Players {
		for _ , edge := range state.shipSpotsExplorers( seat ) {
			if state.Board.councilSea( edge ) { t.Errorf( "seat %d may build a ship on council side %d" , seat , edge ) }
		}
	}
	for i , edge := range state.Board.Edges {
		if has( edge.Hexes , council ) && !state.Board.voyageSide( i ) { t.Errorf( "ships cannot sail side %d of the council" , i ) }
	}
}

func TestFishBotGames( t *testing.T ) {
	counts := map[ string ]int{}
	for seed := uint64( 1 ); seed <= 12; seed++ {
		rng := rand.New( rand.NewPCG( seed , 515 ) )
		seats := 2 + int( seed % 3 )
		state := New( rng , seatList( seats ) , Options{ Board: BoardStandard , Scenarios: []string{ ScenarioFish } } )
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
				case "hero" , "fish_scared":
					counts[ entry.Kind ]++
				case "cast_net":
					if hex , _ := entry.Args[ "hex" ].( int ); hex >= 0 { counts[ "haul" ]++ }
				}
			}
			if err := explorersSound( state ); err != nil { t.Fatalf( "seed %d: %v" , seed , err ) }
		}
		if !state.wins( state.Winner ) { t.Errorf( "seed %d: winner %d has %d points" , seed , state.Winner , state.Points( state.Winner , true ) ) }
		counts[ "turns" ] += state.TurnNo
	}
	for _ , kind := range []string{ ActSail , ActCastNet , "haul" , ActCatchFish , ActDeliverFish , ActLandCrew , "hero" } {
		if counts[ kind ] == 0 { t.Errorf( "no %s in 12 games" , kind ) }
	}
	t.Logf( "in 12 games: %v" , counts )
}
