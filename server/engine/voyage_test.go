package engine

import (
	rand "math/rand/v2"
	testing "testing"
)

// voyageGame is an Explorers & Pirates (E-21) game for n seats with the setup
// played by the bots, then seat 0 on turn in its main phase.
func voyageGame( t *testing.T , n int ) ( state *State , rng *rand.Rand ) {
	t.Helper()
	rng = newRng()
	state = New( rng , seatList( n ) , Options{ Board: BoardStandard , Scenarios: []string{ ScenarioVoyage } } )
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

// E-21: the map, the face-down hexes, all three missions' pieces and tracks,
// and 17 points to win.
func TestVoyageBoard( t *testing.T ) {
	state := New( newRng() , seatList( 4 ) , Options{ Board: BoardStandard , Scenarios: []string{ ScenarioVoyage } } )
	terrains := map[ string ]int{}
	for _ , hex := range state.Board.Hexes { terrains[ hex.Terrain ]++ }
	// 23 sea hexes (E-2.2) and the council, 15 land, 32 face down.
	if len( state.Board.Hexes ) != 71 || terrains[ Sea ] != 24 || terrains[ Fog ] != 32 { t.Fatalf( "%d hexes: %v" , len( state.Board.Hexes ) , terrains ) }
	for name , count := range map[ string ]int{ Hills: 2 , Forest: 4 , Pasture: 4 , Fields: 2 , Mountains: 3 } {
		if terrains[ name ] != count { t.Errorf( "%d %s, want %d" , terrains[ name ] , name , count ) }
	}
	council := councilOf( state )
	if council < 0 || !state.Board.homeIsland( council ) || len( state.docks() ) != 2 { t.Fatalf( "council hex %d" , council ) }
	hidden := map[ int ]map[ string ]int{ DeckNorth: {} , DeckSouth: {} }
	for i , hex := range state.Board.Hexes {
		if hex.Terrain == Fog { hidden[ hex.Region ][ state.Explorers.Hidden[ i ] ]++ }
	}
	for region , want := range map[ int ]map[ string ]int{ DeckNorth: voyageNorth , DeckSouth: voyageSouth } {
		total := 0
		for name , count := range want {
			total += count
			if hidden[ region ][ name ] != count { t.Errorf( "region %d: %v" , region , hidden[ region ] ) }
		}
		if total != 16 { t.Errorf( "region %d has %d hexes" , region , total ) }
	}
	explorers := state.Explorers
	if len( explorers.Tokens ) != 6 || explorers.HaulSupply != FishHauls || explorers.SackSupply != SpiceSacks { t.Errorf( "%d tokens, %d hauls, %d sacks" , len( explorers.Tokens ) , explorers.HaulSupply , explorers.SackSupply ) }
	if len( explorers.Faces[ 0 ] ) != 3 || len( explorers.Faces[ 1 ] ) != 3 || len( explorers.Perks[ 0 ] ) != 3 || len( explorers.Perks[ 1 ] ) != 3 { t.Errorf( "faces %v, farms %v" , explorers.Faces , explorers.Perks ) }
	if len( explorers.Track ) != 4 || len( explorers.Fish ) != 4 || len( explorers.Spice ) != 4 { t.Errorf( "tracks %v %v %v" , explorers.Track , explorers.Fish , explorers.Spice ) }
	if len( explorers.Starts ) != 14 { t.Errorf( "%d starting corners" , len( explorers.Starts ) ) }
	for _ , vertex := range explorers.Starts {
		if !state.Board.dry( vertex ) || !state.Board.touches( vertex , Sea ) { t.Errorf( "starting corner %d is not on the coast" , vertex ) }
	}
	if ScenarioWinPoints( ScenarioVoyage ) != 17 || state.Rules().WinPoints != 17 { t.Errorf( "played to %d" , state.Rules().WinPoints ) }
	if view := state.ViewFor( 0 ).Explorers; view.Perks != nil || view.Faces != nil || view.Hidden != nil || view.Tokens != nil || view.TokensLeft != 6 { t.Error( "the view shows what is face down" ) }
	if frame := len( voyageRows[ 0 ] ) + len( voyageRows[ 1 ] ) + len( voyageRows[ 2 ] ); state.Board.Hexes[ frame ].Terrain != Pasture || state.Board.Hexes[ frame ].Number != 6 { t.Error( "the frame pasture moved" ) }
}

// E-12, E-14: one ship may put its crews on a farm and on a lair; the lair
// falls at the end of the turn and the farm's crew stays.
func TestVoyageLairAndFarm( t *testing.T ) {
	state , rng := voyageGame( t , 3 )
	hexes := hiddenOf( state , DeckNorth )
	farm , field := hexes[ 0 ] , hexes[ 1 ]
	farmWith( state , 0 , farm , PerkSwift )
	reveal( state , 0 , field , GoldField )
	openSea( state , -1 )
	if len( state.Explorers.Lairs ) != 1 || len( state.Explorers.Farms ) != 1 { t.Fatalf( "lairs %v, farms %v" , state.Explorers.Lairs , state.Explorers.Farms ) }
	ship := crewBeside( state , 0 , farm )
	apply( t , state , rng , 0 , Action{ Type: ActLandCrew , Ship: ship.ID , Hex: farm } )
	if cargoCount( ship.Cargo , CargoSack ) != 1 || len( state.Explorers.Lairs[ 0 ].Crews ) != 0 { t.Fatalf( "cargo %v" , ship.Cargo ) }
	for i := 0; i < LairCrews; i++ {
		ship = crewBeside( state , 0 , field )
		apply( t , state , rng , 0 , Action{ Type: ActLandCrew , Ship: ship.ID , Hex: field } )
	}
	apply( t , state , rng , 0 , Action{ Type: ActEndTurn } )
	lair := state.Explorers.Lairs[ 0 ]
	if !lair.Captured || len( lair.Crews ) != LairCrews - 1 || state.Board.Hexes[ field ].Number == 0 { t.Errorf( "lair %+v" , lair ) }
	if state.Explorers.Track[ 0 ] != 2 || state.scourge() != 0 { t.Errorf( "track %v" , state.Explorers.Track ) }
	if !has( state.Explorers.Farms[ 0 ].Crews , 0 ) { t.Error( "the farm's crew left" ) }
	if err := explorersSound( state ); err != nil { t.Error( err ) }
}

// E-11, E-15: the three tracks and their tiles add up.
func TestVoyagePoints( t *testing.T ) {
	state , _ := voyageGame( t , 2 )
	points := state.Points( 0 , true )
	for _ , mission := range []string{ MissionLairs , MissionFish , MissionSpices } {
		for i := 0; i < TrackSpaces; i++ { state.progress( 0 , mission ) }
	}
	if got := state.Points( 0 , true ); got != points + 3 * ( trackPoints[ TrackSpaces ] + BonusPoints ) { t.Errorf( "%d points, had %d" , got , points ) }
	if state.scourge() != 0 || state.fisher() != 0 || state.merchant() != 0 { t.Error( "a tile is not held" ) }
}

func TestVoyageBotGames( t *testing.T ) {
	counts := map[ string ]int{}
	for seed := uint64( 1 ); seed <= 24; seed++ {
		rng := rand.New( rand.NewPCG( seed , 717 ) )
		seats := 2 + int( seed % 3 )
		state := New( rng , seatList( seats ) , Options{ Board: BoardStandard , Scenarios: []string{ ScenarioVoyage } } )
		bots := make( []bool , seats )
		for i := range bots { bots[ i ] = true }
		for moves := 0; state.Phase != PhaseFinished; moves++ {
			if moves > arenaMoveLimit { t.Fatalf( "seed %d: no winner after %d turns" , seed , state.TurnNo ) }
			seat , action , ok := BotNext( state , bots )
			if !ok { t.Fatalf( "seed %d: nobody has a move in %s" , seed , state.Phase ) }
			if err := Apply( state , rng , seat , action ); err != nil {
				t.Fatalf( "seed %d turn %d: seat %d refused %+v: %v" , seed , state.TurnNo , seat , action , err )
			}
			counts[ action.Type ]++
			if err := explorersSound( state ); err != nil { t.Fatalf( "seed %d: %v" , seed , err ) }
		}
		if !state.wins( state.Winner ) { t.Errorf( "seed %d: winner %d has %d points" , seed , state.Winner , state.Points( state.Winner , true ) ) }
		for _ , lair := range state.Explorers.Lairs {
			if lair.Captured { counts[ "captured" ]++ }
		}
		counts[ "turns" ] += state.TurnNo
	}
	for _ , kind := range []string{ ActSail , ActCastNet , ActCatchFish , ActDeliverFish , ActLandCrew , ActDeliverSpice , ActSellCard , ActChasePirate , "captured" } {
		if counts[ kind ] == 0 { t.Errorf( "no %s in 24 games" , kind ) }
	}
	t.Logf( "in 24 games: %v" , counts )
}
