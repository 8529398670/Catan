package engine

import (
	rand "math/rand/v2"
	testing "testing"
)

// largeScenarios is the scenarios with a map for five and six players, and
// what the booklet's tables count on each: the face-up sea with the council
// hex left out, and the hexes of one region.
var largeScenarios = []struct {
	id     string
	sea    int
	region int
	council int
}{
	{ ScenarioPirateLairs , 28 , 14 , 0 },
	{ ScenarioFish , 32 , 16 , 1 },
	{ ScenarioSpices , 32 , 16 , 1 },
	{ ScenarioVoyage , 33 , 20 , 1 },
}

// E-22.1, E-22.2: the maps, the island's land and discs, the face-down hexes
// and discs, the starting corners and the supplies, against the tables.
func TestLargeExplorersBoards( t *testing.T ) {
	for _ , plan := range largeScenarios {
		for seats := 5; seats <= 6; seats++ {
			state := New( newRng() , seatList( seats ) , Options{ Scenario: plan.id , Board: BoardLarge } )
			explorers := state.Explorers
			if state.Options.Scenario != plan.id || state.Options.Board != BoardLarge { t.Fatalf( "%s, %d seats: options %+v" , plan.id , seats , state.Options ) }
			land , discs := map[ string ]int{} , map[ int ]int{}
			sea , council := 0 , 0
			hidden := map[ int ]map[ string ]int{ DeckNorth: {} , DeckSouth: {} }
			for i , hex := range state.Board.Hexes {
				switch {
				case hex.Council:
					council++
				case hex.Terrain == Sea:
					sea++
				case hex.Terrain == Fog:
					hidden[ hex.Region ][ explorers.Hidden[ i ] ]++
				default:
					land[ hex.Terrain ]++
					discs[ hex.Number ]++
				}
			}
			if sea != plan.sea || council != plan.council { t.Errorf( "%s: %d sea hexes, %d council" , plan.id , sea , council ) }
			for name , count := range map[ string ]int{ Hills: 3 , Forest: 5 , Pasture: 6 , Fields: 3 , Mountains: 5 } {
				if land[ name ] != count { t.Errorf( "%s: %d %s, want %d" , plan.id , land[ name ] , name , count ) }
			}
			for number , count := range map[ int ]int{ 2: 1 , 3: 2 , 4: 3 , 5: 2 , 6: 3 , 8: 3 , 9: 2 , 10: 3 , 11: 2 , 12: 1 } {
				if discs[ number ] != count { t.Errorf( "%s: %d discs of %d, want %d" , plan.id , discs[ number ] , number , count ) }
			}
			frame := state.Board.Hexes[ 9 ]
			for _ , hex := range state.Board.Hexes {
				if hex.X < frame.X { frame = hex }
			}
			if frame.Terrain != Pasture || frame.Number != 6 { t.Errorf( "%s: the frame hex is %s %d" , plan.id , frame.Terrain , frame.Number ) }
			for region , lands := range map[ int ]map[ string ]int{
				DeckNorth: { Hills: 1 , Forest: 2 , Pasture: 1 , Fields: 2 , Mountains: 3 },
				DeckSouth: { Hills: 2 , Forest: 1 , Pasture: 2 , Fields: 2 , Mountains: 2 },
			} {
				total , produces := 0 , 0
				for name , count := range hidden[ region ] {
					total += count
					if _ , ok := terrainResource[ name ]; ok { produces += count }
				}
				for name , count := range lands {
					if hidden[ region ][ name ] != count { t.Errorf( "%s region %d hides %v" , plan.id , region , hidden[ region ] ) }
				}
				for name , count := range largeExtras[ plan.id ] {
					if hidden[ region ][ name ] != count { t.Errorf( "%s region %d hides %v" , plan.id , region , hidden[ region ] ) }
				}
				if total != plan.region || len( explorers.Discs[ region - 1 ] ) != produces { t.Errorf( "%s region %d: %d hexes, %d discs for %d" , plan.id , region , total , len( explorers.Discs[ region - 1 ] ) , produces ) }
			}
			if len( explorers.Starts ) != 18 { t.Errorf( "%s: %d starting corners" , plan.id , len( explorers.Starts ) ) }
			for i , vertex := range explorers.Starts {
				if has( explorers.Starts[ :i ] , vertex ) || state.Board.Vertices[ vertex ].Owner >= 0 || !state.Board.touches( vertex , Sea ) { t.Errorf( "%s: starting corner %d" , plan.id , vertex ) }
			}
			if state.lairMission() != ( len( explorers.Tokens ) == 8 ) { t.Errorf( "%s: %d lair tokens" , plan.id , len( explorers.Tokens ) ) }
			if state.fishMission() && ( explorers.HaulSupply != 8 || len( explorers.Faces[ 0 ] ) != 3 || len( explorers.Faces[ 1 ] ) != 3 || len( state.docks() ) != 2 ) { t.Errorf( "%s: %d hauls, faces %v" , plan.id , explorers.HaulSupply , explorers.Faces ) }
			if state.spiceMission() && explorers.SackSupply != 36 { t.Errorf( "%s: %d sacks" , plan.id , explorers.SackSupply ) }
			if state.Bank != ( Res{ 24 , 24 , 24 , 24 , 24 } ) { t.Errorf( "%s: bank %v" , plan.id , state.Bank ) }
			if state.Rules().WinPoints == 0 || !state.Large() != !state.Rules().Paired { t.Errorf( "%s: rules %+v" , plan.id , state.Rules() ) }
			if state.Phase != PhaseSetupSettlement || len( state.SetupOrder ) != 3 * seats { t.Errorf( "%s: %s, order %v" , plan.id , state.Phase , state.SetupOrder ) }
		}
	}
}

// E-22.2: the land is dealt out anew in every scenario, its discs and the
// frame's pasture staying put.
func TestLargeIslandShuffled( t *testing.T ) {
	for _ , plan := range largeScenarios {
		fixed := NewLargeExplorersBoard( plan.id )
		moved := false
		for i := 0; i < 5; i++ {
			state := New( newRng() , seatList( 5 ) , Options{ Scenario: plan.id , Board: BoardLarge } )
			for h , hex := range state.Board.Hexes {
				if hex.Number != fixed.Hexes[ h ].Number { t.Fatalf( "%s: hex %d's number moved" , plan.id , h ) }
				if hex.land() && hex.Terrain != fixed.Hexes[ h ].Terrain { moved = true }
			}
		}
		if !moved { t.Errorf( "%s: the island is not shuffled" , plan.id ) }
	}
}

// E-22: which tables get a scenario, and that turns are paired.
func TestLargeExplorersOptions( t *testing.T ) {
	for _ , plan := range largeScenarios {
		got := ( Options{ Scenario: plan.id , Board: BoardStandard , Building: true } ).Normalize( 6 )
		if got.Scenario != plan.id || got.Board != BoardLarge || got.Building || !got.Paired { t.Errorf( "%s: %+v" , plan.id , got ) }
		if got.WinPoints != ScenarioWinPoints( plan.id ) { t.Errorf( "%s played to %d" , plan.id , got.WinPoints ) }
		// A table for six that starts with four gets the smaller map.
		four := New( newRng() , seatList( 4 ) , got )
		if four.Options.Board != BoardStandard || len( four.Explorers.Starts ) != 14 { t.Errorf( "%s: 4 seats on %s with %d starts" , plan.id , four.Options.Board , len( four.Explorers.Starts ) ) }
	}
	for _ , id := range []string{ ScenarioLandHo , ScenarioRivers , ScenarioCommerce } {
		if got := ( Options{ Scenario: id , Board: BoardStandard } ).Normalize( 5 ); got.Scenario != "" { t.Errorf( "5 seats kept %s" , id ) }
	}
}

// largeVoyageGame is a six-seat Explorers & Pirates game after its setup, seat
// 0 on turn in its main phase.
func largeVoyageGame( t *testing.T ) ( state *State , rng *rand.Rand ) {
	t.Helper()
	state , rng = voyageGame( t , 6 )
	state.First , state.Options.Paired = 0 , true
	return
}

// E-22.3: after a turn the third player to the left has an action and a
// movement phase of their own, with fresh ships, cast and gold purchases and
// no trade with players; then the next turn starts.
func TestLargePairedTurn( t *testing.T ) {
	state , rng := largeVoyageGame( t )
	explorers := state.Explorers
	explorers.Moving , explorers.Netted , explorers.Sold , state.GoldBought = true , true , 1 , 2
	for i := range explorers.Ships { explorers.Ships[ i ].MP , explorers.Ships[ i ].Done = 4 , true }
	turn := state.TurnNo
	apply( t , state , rng , 0 , Action{ Type: ActEndTurn } )
	if !state.Paired || state.Actor != 3 || state.Turn != 0 || state.Phase != PhaseMain || state.TurnNo != turn { t.Fatalf( "paired %v, actor %d, turn %d, %s" , state.Paired , state.Actor , state.Turn , state.Phase ) }
	if explorers.Moving || explorers.Netted || explorers.Sold != 0 || state.GoldBought != 0 { t.Errorf( "left over: %+v, %d bought" , explorers , state.GoldBought ) }
	for _ , ship := range explorers.Ships {
		if ship.MP != 0 || ship.Done { t.Errorf( "ship %+v has moved" , ship ) }
	}
	handOut( state , 3 , Res{ 1 , 1 , 1 , 1 , 1 } )
	if err := Apply( state , rng , 3 , Action{ Type: ActOfferTrade , Give: Res{ 1 } , Want: Res{ 0 , 1 } } ); err == nil { t.Error( "a paired player traded with players" ) }
	legal := state.ViewFor( 3 ).Legal.Explorers
	if legal == nil || len( legal.Fleet ) == 0 || !legal.CanNet || !legal.CanSettler && !legal.CanCrew { t.Fatalf( "a paired player's moves: %+v" , legal ) }
	if state.ViewFor( 0 ).Legal != nil && state.ViewFor( 0 ).Legal.Explorers != nil { t.Error( "the turn's player can still move" ) }
	apply( t , state , rng , 3 , Action{ Type: ActCastNet } )
	var reach []Reach
	ship := fleetOf( state , 3 )[ 0 ]
	reach = state.reaches( ship )
	apply( t , state , rng , 3 , Action{ Type: ActSail , Ship: ship.ID , Edge: reach[ 0 ].Edge } )
	if err := explorersSound( state ); err != nil { t.Error( err ) }
	apply( t , state , rng , 3 , Action{ Type: ActEndTurn } )
	if state.Paired || state.Turn != 1 || state.Actor != 1 || state.Phase != PhaseRoll || state.TurnNo != turn + 1 { t.Errorf( "paired %v, turn %d, actor %d, %s" , state.Paired , state.Turn , state.Actor , state.Phase ) }
}

// E-22.3, E-12.3: a lair the paired player takes falls as their part ends, and
// can win them the game there; a win by the turn's player leaves the paired
// player no part.
func TestLargePairedCapture( t *testing.T ) {
	state , rng := largeVoyageGame( t )
	field := hiddenOf( state , DeckNorth )[ 0 ]
	reveal( state , 3 , field , GoldField )
	openSea( state , -1 )
	apply( t , state , rng , 0 , Action{ Type: ActEndTurn } )
	for i := 0; i < LairCrews; i++ {
		ship := crewBeside( state , 3 , field )
		apply( t , state , rng , 3 , Action{ Type: ActLandCrew , Ship: ship.ID , Hex: field } )
	}
	// Two spaces up the track are a point, and leading it another.
	state.Options.WinPoints = max( WinMin , state.Points( 3 , true ) + 2 )
	for state.Points( 3 , true ) + 2 < state.Options.WinPoints { state.progress( 3 , MissionFish ) }
	apply( t , state , rng , 3 , Action{ Type: ActEndTurn } )
	if !state.Explorers.Lairs[ 0 ].Captured || state.Phase != PhaseFinished || state.Winner != 3 { t.Errorf( "lair %+v, %s, winner %d with %d of %d" , state.Explorers.Lairs[ 0 ] , state.Phase , state.Winner , state.Points( 3 , true ) , state.Options.WinPoints ) }

	state , rng = largeVoyageGame( t )
	for _ , mission := range []string{ MissionLairs , MissionFish , MissionSpices } {
		for i := 0; i < TrackSpaces; i++ { state.progress( 0 , mission ) }
	}
	state.Options.WinPoints = state.Points( 0 , true )
	apply( t , state , rng , 0 , Action{ Type: ActEndTurn } )
	if state.Phase != PhaseFinished || state.Winner != 0 || state.Paired { t.Errorf( "%s, winner %d, paired %v" , state.Phase , state.Winner , state.Paired ) }
}

// Whole games by the bots, every rule checked after every move.
func TestLargeExplorersBotGames( t *testing.T ) {
	for _ , plan := range largeScenarios {
		counts := map[ string ]int{}
		for seed := uint64( 1 ); seed <= 8; seed++ {
			rng := rand.New( rand.NewPCG( seed , 922 ) )
			seats := 5 + int( seed % 2 )
			state := New( rng , seatList( seats ) , Options{ Scenario: plan.id , Board: BoardLarge , Paired: seed != 8 } )
			bots := make( []bool , seats )
			for i := range bots { bots[ i ] = true }
			for moves := 0; state.Phase != PhaseFinished; moves++ {
				if moves > arenaMoveLimit { t.Fatalf( "%s seed %d: no winner after %d turns" , plan.id , seed , state.TurnNo ) }
				seat , action , ok := BotNext( state , bots )
				if !ok { t.Fatalf( "%s seed %d: nobody has a move in %s" , plan.id , seed , state.Phase ) }
				if state.Paired { counts[ "paired " + action.Type ]++ }
				if err := Apply( state , rng , seat , action ); err != nil { t.Fatalf( "%s seed %d turn %d: seat %d refused %+v: %v" , plan.id , seed , state.TurnNo , seat , action , err ) }
				counts[ action.Type ]++
				if err := explorersSound( state ); err != nil { t.Fatalf( "%s seed %d: %v" , plan.id , seed , err ) }
			}
			if !state.wins( state.Winner ) { t.Errorf( "%s seed %d: winner %d has %d points" , plan.id , seed , state.Winner , state.Points( state.Winner , true ) ) }
			counts[ "turns" ] += state.TurnNo
		}
		for _ , kind := range []string{ ActSail , ActLandSettler , ActLandCrew , "paired " + ActSail , "paired " + ActLandCrew } {
			if counts[ kind ] == 0 { t.Errorf( "%s: no %s in 8 games" , plan.id , kind ) }
		}
		t.Logf( "%s, 8 games: %v" , plan.id , counts )
	}
}
