package engine

import (
	rand "math/rand/v2"
	slices "slices"
	sync "sync"
	testing "testing"
)

// Tests of Cities & Knights on a sea map (docs/spec/03-cities-and-knights.md,
// C-15). Whole games are in cities_games_test.go.

// citiesSea is seaMain with Cities & Knights on.
func citiesSea( sea string , seats int , seed uint64 ) ( state *State , rng *rand.Rand ) {
	state = New( rand.New( rand.NewPCG( seed , 77 ) ) , seatList( seats ) , CitiesSeaOptions( seats , sea ) )
	rng = rand.New( rand.NewPCG( seed , 5 ) )
	state.First , state.Turn , state.Actor , state.TurnNo = 0 , 0 , 0 , 3
	state.Phase , state.Rolled = PhaseMain , true
	state.SetupIndex , state.SetupVertex = len( state.SetupOrder ) , -1
	return
}

func shipsAlong( state *State , seat int , path []int ) {
	for i := 0; i + 1 < len( path ); i++ { ship( state , seat , edgeBetween( state , path[ i ] , path[ i + 1 ] ) ) }
}

func TestCitiesSeaOptions( t *testing.T ) {
	for _ , sea := range SeaMaps {
		state := New( newRng() , seatList( 4 ) , Options{ Cities: true , Sea: sea } )
		if state.Cities == nil { t.Errorf( "%s: Cities & Knights is off" , sea ) }
	}
	for _ , sea := range SeaMaps {
		for seats := 2; seats <= 6; seats++ {
			plain := seaGame( sea , seats , 9 )
			state := New( rand.New( rand.NewPCG( 9 , 77 ) ) , seatList( seats ) , CitiesSeaOptions( seats , sea ) )
			if got , want := state.Rules().WinPoints , plain.Rules().WinPoints + CitiesSeaPoints; got != want { t.Errorf( "%s plays to %d, want %d" , sea , got , want ) }
			if state.Board.Robber != -1 || state.Board.Pirate != -1 { t.Errorf( "%s: bandit on %d, pirate on %d" , sea , state.Board.Robber , state.Board.Pirate ) }
			if state.Cities.RobberStart != plain.Board.Robber || state.Cities.PirateStart != plain.Board.Pirate { t.Errorf( "%s: starts %d and %d, the map has %d and %d" , sea , state.Cities.RobberStart , state.Cities.PirateStart , plain.Board.Robber , plain.Board.Pirate ) }
			ships := PiecesShips
			if sea == "corsairs" { ships-- }
			if len( state.Deck ) + len( state.GiftCards ) != 0 || state.Players[ 0 ].Ships != ships { t.Errorf( "%s: %d development cards, %d ships" , sea , len( state.Deck ) , state.Players[ 0 ].Ships ) }
		}
	}
}

func TestFirstAttackBringsThePirate( t *testing.T ) {
	deserts := map[ int ]int{}
	for _ , sea := range []string{ "islets" , "divide" } {
		for seats := 3; seats <= 5; seats++ {
			state , rng := citiesSea( sea , seats , 4 )
			list := []int{}
			for i , hex := range state.Board.Hexes {
				if hex.Terrain == Desert { list = append( list , i ) }
			}
			deserts[ min( len( list ) , 2 ) ]++
			edge := 0
			if AdminEdit( state , Edit{ Pirate: &edge } ) == nil { t.Errorf( "%s: the pirate was moved before the first attack" , sea ) }
			if len( state.pirateSpots() ) != 0 { t.Errorf( "%s: pirate spots before the first attack" , sea ) }
			landing( t , state )
			if state.Board.Pirate != state.Cities.PirateStart { t.Errorf( "%s, %d seats: pirate on %d, want %d" , sea , seats , state.Board.Pirate , state.Cities.PirateStart ) }
			if len( list ) > 1 {
				if state.Board.Robber != -1 { t.Errorf( "%s: the bandit did not wait for a choice of %d deserts" , sea , len( list ) ) }
				choose( t , state , rng , 0 , ChoiceDesert , Action{ Hex: list[ 1 ] } )
				if state.Board.Robber != list[ 1 ] { t.Errorf( "%s: bandit on %d" , sea , state.Board.Robber ) }
				continue
			}
			want := state.Cities.RobberStart
			if len( list ) == 1 { want = list[ 0 ] }
			if state.Board.Robber != want || state.Phase == PhaseChoice { t.Errorf( "%s, %d seats: bandit on %d, want %d, phase %s" , sea , seats , state.Board.Robber , want , state.Phase ) }
		}
	}
	if deserts[ 0 ] == 0 || deserts[ 2 ] == 0 { t.Errorf( "boards by deserts: %v" , deserts ) }
}

func TestKnightsSail( t *testing.T ) {
	state , rng := citiesSea( "islets" , 3 , 4 )
	path := findPath( state , 4 , nil , func( path []int ) bool {
		for i := 0; i < 4; i++ {
			if !state.Board.seaSide( edgeBetween( state , path[ i ] , path[ i + 1 ] ) ) { return false }
		}
		return state.Board.dry( path[ 0 ] ) && !state.Board.dry( path[ 4 ] )
	} )
	if path == nil { t.Fatal( "no path out to open sea" ) }
	end := path[ 4 ]
	settle( state , 0 , path[ 0 ] , false )
	shipsAlong( state , 0 , path )
	for _ , vertex := range state.recruitSpots( 0 ) {
		if !state.Board.dry( vertex ) { t.Errorf( "a knight can be recruited at sea, on %d" , vertex ) }
	}
	deal( state , 0 , Res{ Wool: 1 , Ore: 1 } )
	refused( t , state , rng , 0 , Action{ Type: ActRecruitKnight , Vertex: end } )
	// From one end of the ships to the other, out on the water.
	start := -1
	for _ , index := range state.Board.Vertices[ path[ 0 ] ].Edges {
		next := state.Board.Edges[ index ].other( path[ 0 ] )
		if has( state.roadSpots( 0 , path[ 0 ] ) , index ) && state.Board.Edges[ index ].Owner < 0 && start < 0 {
			road( state , 0 , index )
			start = next
		}
	}
	if start < 0 { t.Fatal( "no land beside the settlement" ) }
	knight( state , 0 , start , 1 , true )
	if open , _ := state.reach( 0 , start ); !has( open , end ) { t.Fatalf( "a knight reaches %v over road, settlement and ships, not %d" , open , end ) }
	// Without the settlement between them road and ships are not one route.
	state.Board.Vertices[ path[ 0 ] ].Owner = -1
	if open , _ := state.reach( 0 , start ); has( open , end ) { t.Error( "a knight changed from road to ship with no building there" ) }
	state.Board.Vertices[ path[ 0 ] ].Owner = 0
	apply( t , state , rng , 0 , Action{ Type: ActMoveKnight , From: start , Vertex: end } )

	// It holds the last ship, and lets the one go that nothing hangs on.
	last := edgeBetween( state , path[ 3 ] , end )
	if state.movable( 0 , last ) { t.Error( "the ship under a knight may leave" ) }
	state.Board.Vertices[ end ].Knight = nil
	if !state.movable( 0 , last ) { t.Error( "the last ship may not leave an empty corner" ) }
	// A rival's knight holds it too.
	knight( state , 1 , end , 1 , false )
	if state.movable( 0 , last ) { t.Error( "a ship beside a rival's knight may leave" ) }
}

func TestChasePirate( t *testing.T ) {
	state , rng := citiesSea( "islets" , 3 , 4 )
	state.Cities.Attacks = 1
	state.Board.Pirate , state.Board.Robber = state.Cities.PirateStart , state.Cities.RobberStart
	vertex := state.Board.Hexes[ state.Board.Pirate ].Vertices[ 0 ]
	knight( state , 0 , vertex , 1 , true )
	knight( state , 1 , state.Board.Hexes[ state.Board.Pirate ].Vertices[ 2 ] , 1 , true )
	if legal := state.citiesLegal( 0 ); !slices.Equal( legal.ChasePirate , []int{ vertex } ) { t.Fatalf( "chase pirate %v, want %d" , legal.ChasePirate , vertex ) }
	refused( t , state , rng , 0 , Action{ Type: ActChasePirate , Vertex: vertex + 1 } )
	apply( t , state , rng , 0 , Action{ Type: ActChasePirate , Vertex: vertex } )
	if view := state.ViewFor( 0 ); view.Phase != PhaseRobber || len( view.Legal.Robber ) != 0 || len( view.Legal.Pirate ) == 0 || view.Cities.Chasing != StealPirate { t.Errorf( "phase %s: bandit spots %v, pirate spots %v" , view.Phase , view.Legal.Robber , view.Legal.Pirate ) }
	refused( t , state , rng , 0 , Action{ Type: ActMoveRobber , Hex: hexOf( t , state , Fields ) } )
	to := state.pirateSpots()[ 0 ]
	apply( t , state , rng , 0 , Action{ Type: ActMovePirate , Hex: to } )
	if state.Phase != PhaseMain || state.Board.Pirate != to || state.Cities.Chasing != "" || state.Board.Vertices[ vertex ].Knight.Active { t.Errorf( "phase %s, pirate on %d, chasing %q" , state.Phase , state.Board.Pirate , state.Cities.Chasing ) }

	// Chasing the bandit moves the bandit alone.
	shore := state.Board.Hexes[ state.Board.Robber ].Vertices[ 0 ]
	knight( state , 0 , shore , 1 , true )
	apply( t , state , rng , 0 , Action{ Type: ActChaseRobber , Vertex: shore } )
	if len( state.pirateSpots() ) != 0 || len( state.robberSpots() ) == 0 { t.Error( "a knight that chased the bandit may move the pirate" ) }
	refused( t , state , rng , 0 , Action{ Type: ActMovePirate , Hex: anotherSea( t , state , state.Board.Pirate ) } )
	apply( t , state , rng , 0 , Action{ Type: ActMoveRobber , Hex: state.robberSpots()[ 0 ] } )
	if state.Cities.Chasing != "" || len( state.pirateSpots() ) == 0 { t.Errorf( "still chasing %q" , state.Cities.Chasing ) }
}

// Gold pays resources, and who it pays did get something from the roll.
func TestCitiesGold( t *testing.T ) {
	state , _ := citiesSea( "islets" , 3 , 4 )
	gold := pickHex( t , state , "of gold" , func( hex int ) bool { return state.Board.Hexes[ hex ].Terrain == GoldField } )
	vertex := state.Board.Hexes[ gold ].Vertices[ 0 ]
	settle( state , 0 , vertex , true )
	for _ , hex := range state.Board.Vertices[ vertex ].Hexes {
		if hex != gold { state.Board.Hexes[ hex ].Number = 0 }
	}
	if has( state.merchantSpots( 0 ) , gold ) { t.Error( "the merchant may stand on gold" ) }
	state.Players[ 0 ].Levels[ Science ] = ImproveSkill
	number := state.Board.Hexes[ gold ].Number
	rollUntil( t , state , func( dice [ 2 ]int , event string ) bool { return event == EventShip && dice[ 0 ] + dice[ 1 ] == number } )
	kinds := []string{}
	for _ , choice := range state.Choices {
		if choice.Seat != 0 { continue }
		kinds = append( kinds , choice.Kind )
		if choice.Kind == ChoiceGold && choice.Count != 2 { t.Errorf( "a city on gold is owed %d" , choice.Count ) }
	}
	if !slices.Equal( kinds , []string{ ChoiceGold } ) { t.Errorf( "choices %v, want gold alone" , kinds ) }
}

func TestRoadBuildingAtSea( t *testing.T ) {
	state , rng := citiesSea( "islets" , 3 , 4 )
	path := seaPath( t , state , 3 )
	settle( state , 0 , path[ 0 ] , false )
	state.Players[ 0 ].Roads = 0
	holds( t , state , 0 , RoadBuilding )
	apply( t , state , rng , 0 , play( RoadBuilding ) )
	if state.FreeRoads != 2 { t.Fatalf( "%d free pieces with ships only" , state.FreeRoads ) }
	for i := 0; i < 2; i++ { apply( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: edgeBetween( state , path[ i ] , path[ i + 1 ] ) } ) }
	if state.Phase != PhaseMain || state.Players[ 0 ].Ships != PiecesShips - 2 { t.Errorf( "phase %s, %d ships left" , state.Phase , state.Players[ 0 ].Ships ) }
}

func TestDiplomacyAtSea( t *testing.T ) {
	state , rng := citiesSea( "islets" , 3 , 4 )
	path := seaPath( t , state , 3 )
	settle( state , 0 , path[ 0 ] , false )
	shipsAlong( state , 0 , path )
	last := edgeBetween( state , path[ 2 ] , path[ 3 ] )
	holds( t , state , 0 , Diplomacy , Diplomacy )
	remove := play( Diplomacy )
	remove.Edge = last
	apply( t , state , rng , 0 , remove )
	if state.Phase != PhaseRoadBuilding || state.Players[ 0 ].Ships != PiecesShips - 2 || state.Players[ 0 ].Roads != PiecesRoads { t.Fatalf( "phase %s, %d ships and %d roads left" , state.Phase , state.Players[ 0 ].Ships , state.Players[ 0 ].Roads ) }
	if lastLog( state , "remove_ship" ) == nil { t.Error( "the log does not say a ship went" ) }
	legal := state.ViewFor( 0 ).Legal
	if len( legal.Roads ) != 0 || len( legal.Ships ) == 0 { t.Errorf( "roads %v, ships %v after removing a ship" , legal.Roads , legal.Ships ) }
	if spots := state.roadSpots( 0 , -1 ); len( spots ) > 0 { refused( t , state , rng , 0 , Action{ Type: ActBuildRoad , Edge: spots[ 0 ] } ) }
	apply( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: last } )
	if state.Phase != PhaseMain || state.Cities.Rebuild != "" { t.Errorf( "phase %s, rebuilding %q" , state.Phase , state.Cities.Rebuild ) }

	// A rival's ship goes back to the rival, and nothing is built for it.
	path = seaPath( t , state , 2 )
	settle( state , 1 , path[ 0 ] , false )
	shipsAlong( state , 1 , path )
	remove.Edge = edgeBetween( state , path[ 1 ] , path[ 2 ] )
	apply( t , state , rng , 0 , remove )
	if state.Players[ 1 ].Ships != PiecesShips - 1 || state.Phase != PhaseMain || state.Cities.Rebuild != "" { t.Errorf( "phase %s, the rival has %d ships left" , state.Phase , state.Players[ 1 ].Ships ) }
}

// What a view offers at sea is what Apply takes.
func TestCitiesSeaViewsAgreeWithApply( t *testing.T ) {
	all := map[ string ]int{}
	var lock sync.Mutex
	t.Run( "maps" , func( t *testing.T ) {
		for _ , sea := range SeaMaps {
			t.Run( sea , func( t *testing.T ) {
				t.Parallel()
				tried := map[ string ]int{}
				for seed := uint64( 50 ); seed < 52; seed++ {
					moves , chases := 0 , 0
					citiesPlay( t , 4 , seed , Options{ Sea: sea } , func( state *State ) {
						moves++
						chase := state.Phase == PhaseMain && len( state.pirateChasers( state.Actor ) ) > 0
						if chase { chases++ }
						if moves % 89 != 0 && !( chase && chases % 25 == 1 ) { return }
						for seat := range state.Players { citiesAgrees( t , state , seat , sea , tried ) }
					} )
				}
				lock.Lock()
				defer lock.Unlock()
				for what , times := range tried { all[ what ] += times }
			} )
		}
	} )
	for _ , what := range []string{ "move" , "not move" , "recruit" , "not recruit" , "chase pirate" , "not chase pirate" } {
		if all[ what ] == 0 { t.Errorf( "no state of any game tried %s" , what ) }
	}
}

// On a base board there is no pirate to bring in, whatever a saved game says.
func TestNoPirateOnABaseBoard( t *testing.T ) {
	state , _ := citiesGame( 3 )
	state.Cities.PirateStart , state.Cities.RobberStart = 0 , 0
	pirate := state.Board.Pirate
	landing( t , state )
	if state.Cities.Attacks != 1 || state.Board.Pirate != pirate || lastLog( state , "pirate_arrives" ) != nil { t.Errorf( "%d attacks, pirate on %d" , state.Cities.Attacks , state.Board.Pirate ) }
}

// Where the bandit and the pirate land follows the map (C-15).
func TestFirstAttackByMap( t *testing.T ) {
	for _ , sea := range SeaMaps {
		for _ , seats := range []int{ 4 , 6 } {
			state , _ := citiesSea( sea , seats , 4 )
			start := state.Cities.RobberStart
			landing( t , state )
			if state.Board.Pirate != state.Cities.PirateStart { t.Errorf( "%s, %d seats: pirate on %d, want %d" , sea , seats , state.Board.Pirate , state.Cities.PirateStart ) }
			switch {
			case start < 0:
				if state.Board.Robber >= 0 || state.Phase == PhaseChoice { t.Errorf( "%s, %d seats: bandit on %d in %s, it has no start" , sea , seats , state.Board.Robber , state.Phase ) }
			case state.Board.Hexes[ start ].Terrain != Desert:
				if state.Board.Robber != start { t.Errorf( "%s, %d seats: bandit on %d, want %d" , sea , seats , state.Board.Robber , start ) }
			default:
				if state.Board.Robber < 0 && state.Phase != PhaseChoice { t.Errorf( "%s, %d seats: the bandit is nowhere" , sea , seats ) }
			}
		}
	}
}

// A card found on Castaway Shores is a progress card of the finder's track.
func TestProgressCardFound( t *testing.T ) {
	state , rng := citiesSea( "castaways" , 4 , 4 )
	if len( state.GiftCards ) != 0 { t.Fatalf( "%d development cards on the shores" , len( state.GiftCards ) ) }
	edge := -1
	for _ , gift := range state.Board.Gifts {
		if gift.Kind == GiftCard { edge = gift.Edge }
	}
	from := state.Board.Edges[ edge ].A
	for _ , index := range state.Board.Vertices[ from ].Edges {
		if index != edge && state.Board.seaSide( index ) { ship( state , 0 , index ) }
	}
	deal( state , 0 , CostShip )
	deck := len( state.Cities.Decks[ Politics ] )
	apply( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: edge } )
	choose( t , state , rng , 0 , ChoiceDraw , Action{ Track: TrackNames[ Politics ] } )
	if state.Phase != PhaseMain || len( state.Cities.Decks[ Politics ] ) != deck - 1 || len( state.Players[ 0 ].Dev ) != 0 { t.Errorf( "phase %s, %d politics cards left of %d, hand %v" , state.Phase , len( state.Cities.Decks[ Politics ] ) , deck , state.Players[ 0 ].Dev ) }
}

// Nobody chases the pirate of Weaver Isles before trading with a village.
func TestPirateWaitsForAVillage( t *testing.T ) {
	state , rng := citiesSea( "weavers" , 4 , 4 )
	state.Cities.Attacks = 1
	state.Board.Pirate = state.Cities.PirateStart
	vertex := state.Board.Hexes[ state.Board.Pirate ].Vertices[ 0 ]
	knight( state , 0 , vertex , 1 , true )
	if spots := state.citiesLegal( 0 ).ChasePirate; len( spots ) != 0 { t.Errorf( "chase pirate %v without a village" , spots ) }
	refused( t , state , rng , 0 , Action{ Type: ActChasePirate , Vertex: vertex } )
	state.Players[ 0 ].Villages = []int{ 0 }
	apply( t , state , rng , 0 , Action{ Type: ActChasePirate , Vertex: vertex } )
	if state.Phase != PhaseRobber { t.Errorf( "phase %s" , state.Phase ) }
}

// Active knights crew the line on Corsair Coast, a ship for each level.
func TestKnightsCrewTheLine( t *testing.T ) {
	state , rng := citiesSea( "corsairs" , 4 , 4 )
	sail( state , 0 , 3 )
	spots := []int{}
	for i := range state.Board.Vertices {
		if state.empty( i ) && state.Board.dry( i ) { spots = append( spots , i ) }
	}
	knight( state , 0 , spots[ 0 ] , 2 , false )
	if state.warships( 0 ) != 0 { t.Errorf( "%d warships with the knight asleep" , state.warships( 0 ) ) }
	deal( state , 0 , CostActivate )
	apply( t , state , rng , 0 , Action{ Type: ActActivateKnight , Vertex: spots[ 0 ] } )
	marked := 0
	for _ , edge := range state.Players[ 0 ].Line {
		if state.Board.Edges[ edge ].War { marked++ }
	}
	if state.warships( 0 ) != 2 || marked != 2 { t.Errorf( "%d warships, %d marked, want 2" , state.warships( 0 ) , marked ) }
	// Never more than the line has ships.
	knight( state , 0 , spots[ 1 ] , 3 , true )
	if want := len( state.Players[ 0 ].Line ); state.warships( 0 ) != want { t.Errorf( "%d warships, want %d" , state.warships( 0 ) , want ) }
	// The line is not a Diplomacy card's to take up, and a stronghold no corner
	// for a knight.
	for _ , edge := range state.removable( 1 ) {
		if has( state.Players[ 0 ].Line , edge ) { t.Errorf( "Diplomacy may take up side %d of the line" , edge ) }
	}
	if state.empty( state.stronghold( 0 ).Vertex ) { t.Error( "a knight may stand on a stronghold" ) }
}

func TestFleetWaitsForTheBarbarians( t *testing.T ) {
	state , rng := citiesSea( "corsairs" , 4 , 4 )
	state.Dice = [ 2 ]int{ 2 , 3 }
	corsairsRolled( state , rng )
	if state.Board.Pirate != -1 || state.Board.LoopAt != 0 { t.Errorf( "the fleet sailed before the first attack: %d at %d" , state.Board.Pirate , state.Board.LoopAt ) }
	deal( state , 1 , Res{ Wood: 2 } )
	state.startRobbing( rng )
	if state.Phase == PhaseSteal || state.Players[ 1 ].Hand.Total() != 2 { t.Errorf( "a 7 robs before the first attack: phase %s, hand %v" , state.Phase , state.Players[ 1 ].Hand ) }
	holds( t , state , 0 , Taxation )
	if state.cardPlay( 0 , Taxation ) != nil { t.Error( "Taxation is open before the first attack" ) }

	landing( t , state )
	if state.Board.Pirate != state.Board.Loop[ 0 ] || state.Board.Robber != -1 { t.Errorf( "fleet on %d, bandit on %d" , state.Board.Pirate , state.Board.Robber ) }
	state.Dice = [ 2 ]int{ 2 , 3 }
	corsairsRolled( state , rng )
	if state.Board.LoopAt != 2 { t.Errorf( "the fleet is at %d, want 2" , state.Board.LoopAt ) }

	// With every stronghold free it never comes.
	state , _ = citiesSea( "corsairs" , 4 , 4 )
	for i := range state.Board.Strongholds { state.Board.Strongholds[ i ].Lairs = 0 }
	landing( t , state )
	if state.Board.Pirate != -1 { t.Errorf( "the fleet came to %d with nothing to guard" , state.Board.Pirate ) }
}

// Taxation on Corsair Coast draws cards and moves nothing.
func TestTaxationWithoutABandit( t *testing.T ) {
	state , rng := citiesSea( "corsairs" , 4 , 4 )
	state.Cities.Attacks = 1
	deal( state , 1 , Res{ Wood: 1 } )
	holds( t , state , 0 , Taxation )
	home := state.stronghold( 1 ).Home
	hex := state.Board.Vertices[ home ].Hexes[ 0 ]
	action := play( Taxation )
	action.Hex = hex
	apply( t , state , rng , 0 , action )
	if state.Board.Robber != -1 || state.Players[ 0 ].Hand.Total() != 1 || state.Players[ 1 ].Hand.Total() != 0 { t.Errorf( "bandit on %d, hands %v and %v" , state.Board.Robber , state.Players[ 0 ].Hand , state.Players[ 1 ].Hand ) }
}

// A knight goes back to the supply with the last ship under it.
func TestKnightSinksWithItsShip( t *testing.T ) {
	state , rng := citiesSea( "corsairs" , 4 , 4 )
	sail( state , 0 , PiecesShips )
	if !state.reached( 0 ) { t.Fatal( "the line does not reach" ) }
	line := state.Players[ 0 ].Line
	last := state.Board.Edges[ line[ len( line ) - 1 ] ]
	at := last.other( state.stronghold( 0 ).Vertex )
	knight( state , 0 , at , 1 , false )
	ships := state.Players[ 0 ].Ships
	corsairsEnding( state , rng , 0 )
	if state.Players[ 0 ].Ships != ships + 2 { t.Errorf( "%d ships in stock, had %d" , state.Players[ 0 ].Ships , ships ) }
	if state.Board.Vertices[ at ].Knight != nil || lastLog( state , "knight_lost" ) == nil { t.Errorf( "a knight is left at sea on corner %d" , at ) }
}
