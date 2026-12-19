package engine

import (
	rand "math/rand/v2"
	testing "testing"
)

// spiceGame is a Spices for Catan game for n seats with the setup played by
// the bots, then seat 0 on turn in its main phase.
func spiceGame( t *testing.T , n int ) ( state *State , rng *rand.Rand ) {
	t.Helper()
	rng = newRng()
	state = New( rng , seatList( n ) , Options{ Board: BoardStandard , Scenarios: []string{ ScenarioSpices } } )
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

// farmWith turns a face-down hex into a farm with this advantage, found by
// seat.
func farmWith( state *State , seat int , hex int , perk string ) {
	deck := state.Board.Hexes[ hex ].Region - 1
	rest := []string{}
	for _ , one := range state.Explorers.Perks[ deck ] {
		if one != perk { rest = append( rest , one ) }
	}
	state.Explorers.Perks[ deck ] = append( []string{ perk } , rest... )
	reveal( state , seat , hex , SpiceFarm )
}

// crewBeside puts seat's first ship beside hex with a crew aboard and
// nothing else, its turn fresh.
func crewBeside( state *State , seat int , hex int ) ( ship *Vessel ) {
	ship = state.explorersShip( fleetOf( state , seat )[ 0 ].ID )
	state.Players[ seat ].Settlers += cargoCount( ship.Cargo , CargoSettler )
	state.Players[ seat ].Crews += cargoCount( ship.Cargo , CargoCrew )
	state.Explorers.SackSupply += cargoCount( ship.Cargo , CargoSack )
	ship.Edge , ship.Cargo = sideOf( state , hex ) , []string{ CargoCrew }
	ship.MP , ship.Done , ship.Boost , ship.Fought = 0 , false , false , false
	state.Players[ seat ].Crews--
	return
}

// E-20: the map, the face-down hexes, the faces and farms in play, the two
// tracks and 15 points to win.
func TestSpiceBoard( t *testing.T ) {
	state := New( newRng() , seatList( 4 ) , Options{ Board: BoardStandard , Scenarios: []string{ ScenarioSpices } } )
	terrains := map[ string ]int{}
	for _ , hex := range state.Board.Hexes { terrains[ hex.Terrain ]++ }
	// 22 sea hexes and the council, 15 land, 26 face down.
	if len( state.Board.Hexes ) != 64 || terrains[ Sea ] != 23 || terrains[ Fog ] != 26 { t.Fatalf( "%d hexes: %v" , len( state.Board.Hexes ) , terrains ) }
	for name , count := range map[ string ]int{ Hills: 2 , Forest: 4 , Pasture: 4 , Fields: 2 , Mountains: 3 } {
		if terrains[ name ] != count { t.Errorf( "%d %s, want %d" , terrains[ name ] , name , count ) }
	}
	council := councilOf( state )
	if council < 0 || !state.Board.homeIsland( council ) || len( state.docks() ) != 2 { t.Fatalf( "council hex %d" , council ) }
	hidden := map[ int ]map[ string ]int{ DeckNorth: {} , DeckSouth: {} }
	for i , hex := range state.Board.Hexes {
		if hex.Terrain == Fog { hidden[ hex.Region ][ state.Explorers.Hidden[ i ] ]++ }
	}
	for region , want := range map[ int ]map[ string ]int{ DeckNorth: spiceNorth , DeckSouth: spiceSouth } {
		total := 0
		for name , count := range want {
			total += count
			if hidden[ region ][ name ] != count { t.Errorf( "region %d: %v" , region , hidden[ region ] ) }
		}
		if total != 13 { t.Errorf( "region %d has %d hexes" , region , total ) }
	}
	explorers := state.Explorers
	if len( explorers.Faces[ 0 ] ) != 3 || len( explorers.Faces[ 1 ] ) != 3 { t.Errorf( "faces %v" , explorers.Faces ) }
	for _ , perks := range explorers.Perks {
		seen := map[ string ]bool{}
		for _ , perk := range perks { seen[ perk ] = true }
		if len( perks ) != 3 || len( seen ) != 3 { t.Errorf( "farms %v" , perks ) }
	}
	if len( explorers.Track ) != 0 || len( explorers.Tokens ) != 0 || len( explorers.Fish ) != 4 || len( explorers.Spice ) != 4 { t.Errorf( "tracks %v %v %v" , explorers.Track , explorers.Fish , explorers.Spice ) }
	if len( explorers.Starts ) != 14 { t.Errorf( "%d starting corners" , len( explorers.Starts ) ) }
	for _ , vertex := range explorers.Starts {
		if !state.Board.dry( vertex ) || !state.Board.touches( vertex , Sea ) { t.Errorf( "starting corner %d is not on the coast" , vertex ) }
	}
	if state.Rules().WinPoints != 15 { t.Errorf( "played to %d" , state.Rules().WinPoints ) }
	if view := state.ViewFor( 0 ).Explorers; view.Perks != nil || view.Faces != nil || view.Hidden != nil { t.Error( "the view shows what is face down" ) }
	if frame := len( spiceRows[ 0 ] ) + len( spiceRows[ 1 ] ) + len( spiceRows[ 2 ] ); state.Board.Hexes[ frame ].Terrain != Pasture || state.Board.Hexes[ frame ].Number != 6 { t.Error( "the frame pasture moved" ) }
}

// E-14.1, E-14.2: a farm pays 2 gold and holds a sack a player; one crew a
// player goes on it, for good, for a sack aboard the same ship, and only
// then may its owner build there.
func TestSpiceBefriend( t *testing.T ) {
	state , rng := spiceGame( t , 3 )
	hex := hiddenOf( state , DeckNorth )[ 0 ]
	gold := state.Players[ 0 ].Gold
	farmWith( state , 0 , hex , PerkGold )
	if state.Players[ 0 ].Gold != gold + ExploreGold { t.Errorf( "gold %d, had %d" , state.Players[ 0 ].Gold , gold ) }
	farm := &state.Explorers.Farms[ 0 ]
	if farm.Hex != hex || farm.Sacks != 3 || farm.Perk != PerkGold || state.Explorers.SackSupply != SpiceSacks - 3 || state.Board.Hexes[ hex ].Number != 0 { t.Fatalf( "farm %+v" , *farm ) }
	openSea( state , -1 )
	corner := state.Board.Hexes[ hex ].Vertices[ 0 ]
	side := state.Board.sideBetween( corner , state.Board.Hexes[ hex ].Vertices[ 1 ] )
	if !state.lockedCorner( 0 , corner ) || !state.lockedSide( 0 , side ) { t.Error( "a farm without a crew takes buildings" ) }
	ship := crewBeside( state , 0 , hex )
	apply( t , state , rng , 0 , Action{ Type: ActLandCrew , Ship: ship.ID , Hex: hex } )
	if farm.Sacks != 2 || len( farm.Crews ) != 1 || cargoCount( ship.Cargo , CargoSack ) != 1 || cargoCount( ship.Cargo , CargoCrew ) != 0 { t.Fatalf( "farm %+v, cargo %v" , *farm , ship.Cargo ) }
	if state.lockedCorner( 0 , corner ) || state.lockedSide( 0 , side ) { t.Error( "the farm is closed to its friend" ) }
	if !state.lockedCorner( 1 , corner ) || !state.lockedSide( 1 , side ) { t.Error( "the farm is open to a rival" ) }
	if !state.settlementSpot( 0 , corner , true ) || state.settlementSpot( 1 , corner , true ) { t.Error( "settlement spots at the farm are wrong" ) }
	// A second crew of the same player is refused, and none comes back.
	ship = crewBeside( state , 0 , hex )
	refused( t , state , rng , 0 , Action{ Type: ActLandCrew , Ship: ship.ID , Hex: hex } )
	refused( t , state , rng , 0 , Action{ Type: ActBoardCrew , Ship: ship.ID , Hex: hex } )
	if err := explorersSound( state ); err != nil { t.Error( err ) }
}

// E-14.3, E-11: a ship at a dock hands in all its sacks, a space each; the
// leader holds the bonus tile.
func TestSpiceDeliver( t *testing.T ) {
	state , rng := spiceGame( t , 2 )
	ship := state.explorersShip( fleetOf( state , 0 )[ 0 ].ID )
	state.Players[ 0 ].Settlers++
	ship.Cargo = []string{ CargoSack , CargoSack }
	state.Explorers.SackSupply -= 2
	refused( t , state , rng , 0 , Action{ Type: ActDeliverSpice , Ship: ship.ID } )
	ship.Edge = state.Board.Vertices[ state.docks()[ 1 ] ].Edges[ 0 ]
	points := state.Points( 0 , true )
	apply( t , state , rng , 0 , Action{ Type: ActDeliverSpice , Ship: ship.ID } )
	if state.Explorers.Spice[ 0 ] != 2 || state.merchant() != 0 || ship.carries() || state.Explorers.SackSupply != SpiceSacks { t.Fatalf( "track %v, supply %d" , state.Explorers.Spice , state.Explorers.SackSupply ) }
	if got := state.Points( 0 , true ); got != points + trackPoints[ 2 ] + BonusPoints { t.Errorf( "%d points, had %d" , got , points ) }
	if state.scourge() != -1 || state.fisher() != -1 { t.Error( "a tile of another track is held" ) }
}

// E-14.4: swift farms move every ship of their friend further, at once, and
// ships built later too.
func TestSpiceSwift( t *testing.T ) {
	state , rng := spiceGame( t , 2 )
	farms := []int{ hiddenOf( state , DeckNorth )[ 0 ] , hiddenOf( state , DeckSouth )[ 0 ] }
	for _ , hex := range farms { farmWith( state , 0 , hex , PerkSwift ) }
	openSea( state , -1 )
	for i , hex := range farms {
		ship := crewBeside( state , 0 , hex )
		ship.MP = 4
		apply( t , state , rng , 0 , Action{ Type: ActLandCrew , Ship: ship.ID , Hex: hex } )
		if ship.left() != i + 1 { t.Errorf( "%d left with %d swift farms" , ship.left() , i + 1 ) }
	}
	state.launch( 0 , sideOf( state , councilOf( state ) ) , nil )
	fleet := fleetOf( state , 0 )
	built := fleet[ len( fleet ) - 1 ]
	built.Boost = true
	if built.left() != 8 { t.Errorf( "%d movement points, want 8 at most" , built.left() ) }
	for _ , ship := range fleetOf( state , 1 ) {
		if ship.left() != VesselMP { t.Errorf( "a rival's ship has %d" , ship.left() ) }
	}
}

// E-10.4, E-14.4: a pirate farm's face chases the pirate away as a 6 does.
func TestSpicePirateFarm( t *testing.T ) {
	state , _ := spiceGame( t , 2 )
	wins := func() ( faces []int ) {
		for face := 1; face <= 6; face++ {
			if state.chases( 0 , face ) { faces = append( faces , face ) }
		}
		return
	}
	if got := wins(); len( got ) != 1 || got[ 0 ] != 6 { t.Errorf( "no farm: %v" , got ) }
	for i , region := range []int{ DeckNorth , DeckSouth } {
		farmWith( state , 0 , hiddenOf( state , region )[ 0 ] , PerkPirate )
		state.Explorers.Farms[ i ].Crews = []int{ 0 }
		if got := wins(); len( got ) != i + 2 || got[ 0 ] != 5 - i { t.Errorf( "%d farms: %v" , i + 1 , got ) }
	}
	if state.chases( 1 , 5 ) { t.Error( "a rival uses the farm" ) }
}

// E-6.3: each fast gold farm sells a card for a gold once a turn, in the
// action phase.
func TestSpiceSell( t *testing.T ) {
	state , rng := spiceGame( t , 2 )
	handOut( state , 0 , Res{ 3 , 0 , 0 , 0 , 0 } )
	refused( t , state , rng , 0 , Action{ Type: ActSellCard , Resource: "wood" } )
	farmWith( state , 1 , hiddenOf( state , DeckNorth )[ 0 ] , PerkGold )
	state.Explorers.Farms[ 0 ].Crews , state.Explorers.Farms[ 0 ].Sacks = []int{ 0 } , 1
	state.Explorers.SackSupply++
	state.Players[ 0 ].Crews--
	gold := state.Players[ 0 ].Gold
	if legal := state.ViewFor( 0 ).Legal.Explorers; !legal.CanSell || legal.Sales != 1 { t.Errorf( "legal %+v" , legal ) }
	refused( t , state , rng , 0 , Action{ Type: ActSellCard , Resource: "ore" } )
	refused( t , state , rng , 0 , Action{ Type: ActSellCard , Resource: "paper" } )
	apply( t , state , rng , 0 , Action{ Type: ActSellCard , Resource: "wood" } )
	if state.Players[ 0 ].Gold != gold + 1 || state.Players[ 0 ].Hand[ Wood ] != 2 { t.Errorf( "gold %d, hand %v" , state.Players[ 0 ].Gold , state.Players[ 0 ].Hand ) }
	refused( t , state , rng , 0 , Action{ Type: ActSellCard , Resource: "wood" } )
	state.clearExplorers()
	state.Explorers.Moving = true
	refused( t , state , rng , 0 , Action{ Type: ActSellCard , Resource: "wood" } )
	if err := explorersSound( state ); err != nil { t.Error( err ) }
}

func TestSpiceBotGames( t *testing.T ) {
	counts := map[ string ]int{}
	for seed := uint64( 1 ); seed <= 24; seed++ {
		rng := rand.New( rand.NewPCG( seed , 616 ) )
		seats := 2 + int( seed % 3 )
		state := New( rng , seatList( seats ) , Options{ Board: BoardStandard , Scenarios: []string{ ScenarioSpices } } )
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
		counts[ "turns" ] += state.TurnNo
	}
	for _ , kind := range []string{ ActSail , ActCastNet , ActCatchFish , ActDeliverFish , ActLandCrew , ActDeliverSpice , ActSellCard , ActChasePirate } {
		if counts[ kind ] == 0 { t.Errorf( "no %s in 24 games" , kind ) }
	}
	if counts[ ActBoardCrew ] != 0 { t.Errorf( "%d crews taken back" , counts[ ActBoardCrew ] ) }
	t.Logf( "in 24 games: %v" , counts )
}
