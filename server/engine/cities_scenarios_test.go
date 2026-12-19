package engine

import (
	fmt "fmt"
	rand "math/rand/v2"
	slices "slices"
	sort "sort"
	testing "testing"
)

// Cities & Knights with the Traders & Barbarians scenarios
// (docs/spec/06-combinations.md, X-17 to X-21).

// pairedGame is citiesGame on a scenario's board.
func pairedGame( scenario string , n int ) ( state *State , rng *rand.Rand ) {
	rng = newRng()
	state = New( rng , seatList( n ) , Options{ Board: BoardStandard , Cities: true , Scenario: scenario } )
	state.First , state.Turn , state.Actor , state.TurnNo = 0 , 0 , 0 , 3
	state.Phase , state.Rolled = PhaseMain , true
	state.SetupIndex , state.SetupVertex = len( state.SetupOrder ) , -1
	return
}

// Every set of options either has a reason it cannot be played or comes
// through Normalize whole; what Normalize returns never clashes.
func TestClashes( t *testing.T ) {
	for _ , c := range []struct {
		seats   int
		options Options
		fine    bool
	}{
		{ 4 , Options{} , true } ,
		{ 4 , Options{ Cities: true , Scenario: ScenarioFishing } , true } ,
		{ 6 , Options{ Cities: true , Scenario: ScenarioRivers } , true } ,
		{ 5 , Options{ Cities: true , Scenario: ScenarioTrains , Ports: true } , true } ,
		{ 6 , Options{ Cities: true , Scenario: ScenarioCommerce } , true } ,
		{ 4 , Options{ Cities: true , Scenario: ScenarioLandHo } , false } ,
		{ 4 , Options{ Cities: true , Scenario: ScenarioVoyage } , false } ,
		{ 4 , Options{ Cities: true , Sea: "islets" } , true } ,
		{ 4 , Options{ Cities: true , Sea: "mist" } , false } ,
		{ 4 , Options{ Cities: true , Events: true } , false } ,
		{ 4 , Options{ Cities: true , Fixed: true } , false } ,
		{ 6 , Options{ Cities: true , Building: true } , false } ,
		{ 2 , Options{ Cities: true , Duel: true } , false } ,
		{ 4 , Options{ Scenario: ScenarioFishing , Sea: "islets" } , false } ,
		{ 4 , Options{ Scenario: ScenarioFishing , Events: true } , true } ,
		{ 5 , Options{ Scenario: ScenarioLandHo } , false } ,
		{ 5 , Options{ Scenario: ScenarioRivers , Building: true } , false } ,
		{ 4 , Options{ Sea: "islets" , Events: true } , false } ,
		{ 4 , Options{ Sea: "islets" , Fixed: true } , false } ,
	} {
		c.options.Board = BoardStandard
		reason := Clash( c.options , c.seats )
		if ( reason == "" ) != c.fine { t.Errorf( "%d seats %+v: %q" , c.seats , c.options , reason ) }
		got := c.options.Normalize( c.seats )
		if again := Clash( got , c.seats ); again != "" { t.Errorf( "%+v normalized to %+v: %s" , c.options , got , again ) }
		kept := got.Cities == c.options.Cities && got.Scenario == c.options.Scenario && got.Sea == c.options.Sea && got.Events == c.options.Events && got.Fixed == c.options.Fixed && got.Building == c.options.Building && got.Duel == c.options.Duel
		if kept != c.fine { t.Errorf( "%d seats %+v normalized to %+v" , c.seats , c.options , got ) }
	}
}

// X-17 to X-21: what each is played to, with no development deck.
func TestPairedSetup( t *testing.T ) {
	for scenario , points := range map[ string ]int{ ScenarioFishing: 13 , ScenarioRivers: 13 , ScenarioTrains: 15 , ScenarioCommerce: 15 } {
		for seats := 3; seats <= 6; seats++ {
			state := New( newRng() , seatList( seats ) , Options{ Board: BoardStandard , Cities: true , Scenario: scenario } )
			if state.Cities == nil || state.Options.Scenario != scenario || state.Rules().WinPoints != points { t.Fatalf( "%s: %+v" , scenario , state.Options ) }
			if len( state.Deck ) != 0 || state.Board.Robber != -1 { t.Errorf( "%s: %d development cards, bandit on %d" , scenario , len( state.Deck ) , state.Board.Robber ) }
		}
	}
}

// Where the bandit lands with the first attack: the swamp by the rivers, and
// nowhere on an island without a desert until it is moved.
func TestPairedLanding( t *testing.T ) {
	for _ , scenario := range []string{ ScenarioFishing , ScenarioRivers , ScenarioTrains } {
		state , rng := pairedGame( scenario , 3 )
		landing( t , state )
		robber := state.Board.Robber
		if scenario == ScenarioRivers && ( robber < 0 || state.Board.Hexes[ robber ].Terrain != Swamp ) { t.Errorf( "rivers: bandit on %d" , robber ) }
		if scenario != ScenarioRivers && robber != -1 { t.Errorf( "%s: bandit on %d" , scenario , robber ) }
		apply( t , state , rng , 0 , Action{ Type: ActEndTurn } )
		rollUntil( t , state , func( dice [ 2 ]int , event string ) bool { return dice[ 0 ] + dice[ 1 ] == 7 && event != EventShip } )
		if state.Phase != PhaseRobber { t.Errorf( "%s: a 7 after the attack leaves the phase %s" , scenario , state.Phase ) }
	}
}

// X-20: 7 fish buy the progress card named, from any deck; one worth a point
// is laid open; the 4-fish pick is a resource only.
func TestFishBuyProgress( t *testing.T ) {
	state , rng := pairedGame( ScenarioFishing , 3 )
	state.Players[ 0 ].Fish = []int{ 1 , 3 , 3 , 3 , 3 , 3 }
	buy := Action{ Type: ActSpendFish , Fish: FishCard }
	refused( t , state , rng , 0 , buy )
	buy.Card = Knight
	refused( t , state , rng , 0 , buy )
	refused( t , state , rng , 0 , Action{ Type: ActSpendFish , Fish: FishResource , Resource: "cloth" } )
	legal := state.ViewFor( 0 ).Legal
	if len( legal.FishCards ) != 25 || !contains( legal.FishCards , Wedding ) || !contains( legal.FishBuys , FishCard ) { t.Fatalf( "offered %v, %v" , legal.FishBuys , legal.FishCards ) }
	buy.Card = Wedding
	apply( t , state , rng , 0 , buy )
	buy.Card = Constitution
	apply( t , state , rng , 0 , buy )
	player := state.Players[ 0 ]
	if !slices.Equal( player.Progress , []string{ Wedding } ) || !slices.Equal( player.Honors , []string{ Constitution } ) || len( player.Dev ) != 0 { t.Errorf( "holds %+v" , player ) }
	if len( state.Cities.Decks[ Politics ] ) != 16 || contains( state.fishCards() , Constitution ) || !contains( state.fishCards() , Wedding ) { t.Errorf( "politics deck %v" , state.Cities.Decks[ Politics ] ) }
	for _ , entry := range LogFor( state.Log , 1 ) {
		if entry.Private != nil { t.Errorf( "seat 1 sees %+v" , entry ) }
	}
	if rival := state.ViewFor( 1 ).Legal; rival.FishCards != nil { t.Errorf( "seat 1 sees the decks: %v" , rival.FishCards ) }
}

// X-21: 5 gold keeps a city the barbarians would take, even the only one;
// with less there is nothing to ask.
func TestRansomACity( t *testing.T ) {
	for _ , gold := range []int{ 4 , 5 } {
		for _ , pay := range []bool{ true , false } {
			state , rng := pairedGame( ScenarioRivers , 3 )
			spots := posts( t , state , 2 )
			settle( state , 0 , spots[ 0 ] , true )
			state.Players[ 0 ].Gold = gold
			landing( t , state )
			if gold < CityRansom {
				if state.Board.Vertices[ spots[ 0 ] ].City || state.Phase != PhaseMain { t.Errorf( "with %d gold: phase %s" , gold , state.Phase ) }
				continue
			}
			action , left := Action{ Vertex: spots[ 0 ] } , gold
			if pay { action , left = Action{ Answer: AnswerPay } , 0 }
			choose( t , state , rng , 0 , ChoicePillage , action )
			if state.Board.Vertices[ spots[ 0 ] ].City != pay || state.Players[ 0 ].Gold != left { t.Errorf( "paid %v: city %v, %d gold" , pay , state.Board.Vertices[ spots[ 0 ] ].City , state.Players[ 0 ].Gold ) }
		}
	}
	// Elsewhere there is nothing to pay.
	state , rng := citiesGame( 3 )
	spots := posts( t , state , 2 )
	for _ , spot := range spots { settle( state , 0 , spot , true ) }
	state.Players[ 0 ].Gold = 9
	landing( t , state )
	refused( t , state , rng , 0 , Action{ Type: ActChoose , Answer: AnswerPay } )
}

// X-21: a Diplomacy card takes up no bridge, and pays a gold for a road at the
// river, which building it again there earns back.
func TestDiplomacyAtTheRiver( t *testing.T ) {
	state , rng := pairedGame( ScenarioRivers , 3 )
	board := &state.Board
	river , plain , bridge := -1 , -1 , board.Bridges[ 0 ]
	for i := range board.Edges {
		if !board.roadSide( i ) { continue }
		if board.onRiver( board.Edges[ i ].Hexes ) { river = i } else { plain = i }
	}
	road( state , 1 , river )
	road( state , 2 , plain )
	board.Edges[ bridge ].lay( 1 , KindBridge )
	state.Players[ 1 ].Bridges--
	holds( t , state , 0 , Diplomacy )
	remove := play( Diplomacy )
	for _ , edge := range []int{ river , bridge } {
		remove.Edge = edge
		refused( t , state , rng , 0 , remove )
	}
	state.Players[ 0 ].Gold = 3
	remove.Edge = bridge
	refused( t , state , rng , 0 , remove )
	remove.Edge = river
	apply( t , state , rng , 0 , remove )
	if state.Players[ 0 ].Gold != 2 || board.Edges[ river ].Owner != -1 { t.Errorf( "%d gold left" , state.Players[ 0 ].Gold ) }
	holds( t , state , 0 , Diplomacy )
	remove.Edge = plain
	apply( t , state , rng , 0 , remove )
	if state.Players[ 0 ].Gold != 2 { t.Errorf( "a road off the river cost gold" ) }

	// One's own, moved along the river, is free.
	settle( state , 0 , board.Edges[ river ].A , false )
	road( state , 0 , river )
	holds( t , state , 0 , Diplomacy )
	remove.Edge = river
	apply( t , state , rng , 0 , remove )
	if state.Players[ 0 ].Gold != 1 || state.Phase != PhaseRoadBuilding { t.Fatalf( "%d gold, phase %s" , state.Players[ 0 ].Gold , state.Phase ) }
	apply( t , state , rng , 0 , Action{ Type: ActBuildRoad , Edge: river } )
	if state.Players[ 0 ].Gold != 2 || state.Phase != PhaseMain { t.Errorf( "%d gold, phase %s" , state.Players[ 0 ].Gold , state.Phase ) }
}

// X-19: votes are brick and wood, and the view says so.
func TestTrainsBallot( t *testing.T ) {
	state , rng := pairedGame( ScenarioTrains , 3 )
	if cards := state.ViewFor( 1 ).Trains.Cards; !slices.Equal( cards , []string{ "brick" , "wood" } ) { t.Errorf( "votes %v" , cards ) }
	plain , _ := trainsMain( 3 )
	if cards := plain.ViewFor( 1 ).Trains.Cards; !slices.Equal( cards , []string{ "wool" , "grain" } ) { t.Errorf( "votes %v" , cards ) }
	deal( state , 0 , Res{ Wool: 2 , Grain: 2 } )
	deal( state , 1 , Res{ Brick: 2 , Wool: 1 } )
	endWithVote( t , state , rng )
	if state.choiceOf( 0 ) != nil { t.Error( "wool and grain are votes" ) }
	spot := state.choiceOf( 1 ).Spots[ 1 ]
	refused( t , state , rng , 1 , Action{ Type: ActChoose , Give: Res{ Wool: 1 } , Edge: spot } )
	answer( t , state , rng , 1 , Action{ Give: Res{ Brick: 2 } , Edge: spot } )
	choose( t , state , rng , 1 , ChoiceWagon , Action{ Edge: spot } )
	if state.Turn != 1 || state.Trains.Supply != TrainsWagons - 1 { t.Errorf( "turn %d, %d wagons left" , state.Turn , state.Trains.Supply ) }
}

// A wagon earned on a turn that ends over the progress card limit still gets
// its vote, after the cards have gone.
func TestTrimBeforeTheVote( t *testing.T ) {
	state , rng := pairedGame( ScenarioTrains , 3 )
	deal( state , 1 , Res{ Wood: 1 } )
	holds( t , state , 0 , Mining , Mining , Irrigation , Irrigation , Crane )
	state.Trains.Earned = true
	apply( t , state , rng , 0 , Action{ Type: ActEndTurn } )
	choose( t , state , rng , 0 , ChoiceProgress , Action{ Card: Crane } )
	if state.Turn != 0 { t.Fatal( "the turn passed without the vote" ) }
	choose( t , state , rng , 1 , ChoiceBid , Action{} )
	choose( t , state , rng , 0 , ChoiceWagon , Action{ Edge: state.wagonSpots()[ 0 ] } )
	if state.Turn != 1 || state.Phase != PhaseRoll { t.Errorf( "turn %d phase %s" , state.Turn , state.Phase ) }
}

// A city from a Medicine card earns a wagon as a bought one does (T-9.2).
func TestMedicineEarnsAWagon( t *testing.T ) {
	state , rng := pairedGame( ScenarioTrains , 3 )
	spot := posts( t , state , 1 )[ 0 ]
	settle( state , 0 , spot , false )
	deal( state , 0 , CostMedicine )
	holds( t , state , 0 , Medicine )
	heal := play( Medicine )
	heal.Vertex = spot
	apply( t , state , rng , 0 , heal )
	if !state.Trains.Earned { t.Error( "no wagon" ) }
}

// X-17: the island keeps a field and gives up a forest, and everyone has a
// wagon and their gold.
func TestCommerceIsland( t *testing.T ) {
	for _ , cities := range []bool{ false , true } {
		state := New( newRng() , seatList( 4 ) , Options{ Board: BoardStandard , Cities: cities , Scenario: ScenarioCommerce } )
		count := map[ string ]int{}
		for _ , hex := range state.Board.Hexes { count[ hex.Terrain ]++ }
		forests , fields := 4 , 3
		if cities { forests , fields = 3 , 4 }
		if count[ Forest ] != forests || count[ Fields ] != fields || count[ Pasture ] != 3 || count[ Desert ] != 0 { t.Errorf( "cities %v: %v" , cities , count ) }
		if state.Players[ 0 ].Gold != CommerceGold || len( state.Commerce.Carts ) != 4 { t.Errorf( "cities %v: %d gold" , cities , state.Players[ 0 ].Gold ) }
	}
}

// raided is a Trade Wagons game with seat 0's ready knight on a corner of the
// first barbarian's side, and that side.
func raided( t *testing.T ) ( state *State , rng *rand.Rand , corner int , edge int ) {
	t.Helper()
	state , rng = pairedGame( ScenarioCommerce , 3 )
	edge = state.Commerce.Raiders[ 0 ]
	corner = state.Board.Edges[ edge ].A
	state.placeKnight( corner , KnightPiece{ Seat: 0 , Level: 1 , Active: true , Ready: true } )
	return
}

// X-17 rule 4: a ready knight drives off a barbarian beside it, which robs the
// owner of the road it lands on.
func TestKnightDrivesOffARaider( t *testing.T ) {
	state , rng , corner , edge := raided( t )
	chase := Action{ Type: ActChaseRaider , Vertex: corner , Edge: edge }
	if chases := state.ViewFor( 0 ).Legal.Knights.ChaseRaiders; len( chases ) != 1 || chases[ 0 ].From != corner || !slices.Equal( chases[ 0 ].Edges , []int{ edge } ) { t.Fatalf( "offered %+v" , chases ) }
	far := chase
	far.Edge = state.Commerce.Raiders[ 1 ]
	refused( t , state , rng , 0 , far )
	asleep := copyState( t , state )
	asleep.Board.Vertices[ corner ].Knight.Ready = false
	refused( t , asleep , rng , 0 , chase )
	moving := copyState( t , state )
	moving.Commerce.Moving = true
	refused( t , moving , rng , 0 , chase )

	target := state.raiderSpots()[ 0 ]
	state.Board.Edges[ target ].lay( 1 , KindRoad )
	deal( state , 1 , Res{ Cloth: 1 } )
	apply( t , state , rng , 0 , chase )
	if piece := state.Board.Vertices[ corner ].Knight; piece.Active || piece.Ready { t.Error( "the knight is still awake" ) }
	choose( t , state , rng , 0 , ChoiceRaidTo , Action{ Edge: target } )
	if state.raiderAt( target ) != 0 || state.Players[ 0 ].Hand[ Cloth ] != 1 || state.Phase != PhaseMain { t.Errorf( "raiders %v, hand %v, phase %s" , state.Commerce.Raiders , state.Players[ 0 ].Hand , state.Phase ) }
}

// X-17: no bandit comes with the fleet, and a 7 and Taxation move a barbarian,
// before its first attack too.
func TestNoBanditAmongWagons( t *testing.T ) {
	for _ , seats := range []int{ 3 , 6 } {
		state , rng := pairedGame( ScenarioCommerce , seats )
		holds( t , state , 0 , Taxation )
		apply( t , state , rng , 0 , play( Taxation ) )
		from := state.Commerce.Raiders[ 0 ]
		choose( t , state , rng , 0 , ChoiceRaidFrom , Action{ Edge: from } )
		choose( t , state , rng , 0 , ChoiceRaidTo , Action{ Edge: state.raiderSpots()[ 0 ] } )
		landing( t , state )
		if state.Board.Robber != -1 || state.Phase != PhaseMain { t.Errorf( "%d seats: bandit on %d, phase %s" , seats , state.Board.Robber , state.Phase ) }
		apply( t , state , rng , 0 , Action{ Type: ActEndTurn } )
		rollUntil( t , state , func( dice [ 2 ]int , event string ) bool { return dice[ 0 ] + dice[ 1 ] == 7 && event != EventShip } )
		if choice := state.choiceOf( 1 ); choice == nil || choice.Kind != ChoiceRaidFrom { t.Errorf( "%d seats: a 7 leaves the phase %s" , seats , state.Phase ) }
	}
}

// X-17 rule 5: Alchemy sets the production roll, though not one the smaller
// island rolls again, and no knight or card moves once the wagon is off.
func TestWagonTurnWithCities( t *testing.T ) {
	for _ , seats := range []int{ 4 , 6 } {
		state , rng := pairedGame( ScenarioCommerce , seats )
		holds( t , state , 0 , Alchemy )
		state.Phase , state.Rolled = PhaseRoll , false
		set := play( Alchemy )
		set.Dice = [ 2 ]int{ 1 , 1 }
		if seats == 4 { refused( t , state , rng , 0 , set ) }
		set.Dice = [ 2 ]int{ 2 , 2 }
		apply( t , state , rng , 0 , set )
		apply( t , state , rng , 0 , Action{ Type: ActRoll } )
		if state.Dice != set.Dice { t.Errorf( "%d seats: rolled %v" , seats , state.Dice ) }
	}
	state , rng , corner , edge := raided( t )
	holds( t , state , 0 , Wedding , Encouragement )
	state.Commerce.Carts[ 0 ].Vertex = state.Board.Edges[ edge ].B
	step := state.wagonSteps( 0 )[ 0 ]
	apply( t , state , rng , 0 , Action{ Type: ActMoveWagon , Vertex: step.To } )
	legal := state.ViewFor( 0 ).Legal.Knights
	if len( legal.Cards ) + len( legal.Moves ) + len( legal.ChaseRaiders ) + len( legal.Recruit ) > 0 { t.Errorf( "offered on the way: %+v" , legal ) }
	refused( t , state , rng , 0 , Action{ Type: ActChaseRaider , Vertex: corner , Edge: edge } )
}

// A knight walks through a plaza but does not stop in it.
func TestKnightsPassAPlaza( t *testing.T ) {
	state , rng := pairedGame( ScenarioCommerce , 3 )
	plaza := state.Board.Plazas[ 0 ]
	road( state , 0 , plaza.Paths[ 0 ] )
	road( state , 0 , plaza.Paths[ 1 ] )
	from , to := state.Board.Edges[ plaza.Paths[ 0 ] ].other( plaza.Vertex ) , state.Board.Edges[ plaza.Paths[ 1 ] ].other( plaza.Vertex )
	if has( state.recruitSpots( 0 ) , plaza.Vertex ) { t.Error( "a knight may start in the plaza" ) }
	state.placeKnight( from , KnightPiece{ Seat: 0 , Level: 1 , Active: true , Ready: true } )
	refused( t , state , rng , 0 , Action{ Type: ActMoveKnight , From: from , Vertex: plaza.Vertex } )
	apply( t , state , rng , 0 , Action{ Type: ActMoveKnight , From: from , Vertex: to } )
}

// pairedScenarios is the scenarios Cities & Knights goes with, in order.
func pairedScenarios() ( list []string ) {
	for id := range CitiesScenarios { list = append( list , id ) }
	sort.Strings( list )
	return
}

func TestPairedBotGames( t *testing.T ) {
	for _ , scenario := range pairedScenarios() {
		for seats := 3; seats <= 6; seats++ {
			t.Run( fmt.Sprintf( "%s%d" , scenario , seats ) , func( t *testing.T ) {
				t.Parallel()
				turns , wins , kinds := []int{} , make( []int , seats ) , map[ string ]int{}
				for seed := uint64( 1 ); seed <= uint64( *citiesGames ); seed++ {
					seen := 0
					state := citiesPlay( t , seats , seed , Options{ Board: BoardStandard , Scenario: scenario , Paired: seats != 5 } , func( state *State ) {
						for _ , entry := range state.Log {
							if entry.N <= seen { continue }
							seen = entry.N
							kinds[ entry.Kind ]++
							if entry.Kind == "play_card" { kinds[ "card " + entry.Args[ "card" ].( string ) ]++ }
							if entry.Kind == "spend_fish" { kinds[ "fish " + entry.Args[ "buy" ].( string ) ]++ }
						}
					} )
					if state.Winner < 0 { continue }
					turns = append( turns , state.TurnNo )
					wins[ state.Winner ]++
				}
				sort.Ints( turns )
				if len( turns ) == 0 { return }
				t.Logf( "turns min %d median %d max %d, wins by seat %v" , turns[ 0 ] , turns[ len( turns ) / 2 ] , turns[ len( turns ) - 1 ] , wins )
				t.Logf( "%v" , kinds )
			} )
		}
	}
}

func TestPairedViewsAgreeWithApply( t *testing.T ) {
	for _ , scenario := range pairedScenarios() {
		tried := map[ string ]int{}
		for seed := uint64( 50 ); seed < 52; seed++ {
			moves := 0
			citiesPlay( t , 4 , seed , Options{ Board: BoardStandard , Scenario: scenario } , func( state *State ) {
				moves++
				if moves % 41 != 0 { return }
				for seat := range state.Players { citiesAgrees( t , state , seat , fmt.Sprintf( "%s seed %d move %d phase %s" , scenario , seed , moves , state.Phase ) , tried ) }
			} )
		}
		t.Logf( "%s: %v" , scenario , tried )
	}
}

func TestPairedSurvivesSaving( t *testing.T ) {
	for _ , scenario := range pairedScenarios() {
		options := Options{ Board: BoardStandard , Scenario: scenario }
		straight := citiesPlay( t , 4 , 70 , options , nil )
		saved := citiesPlay( t , 4 , 70 , options , func( state *State ) { *state = *copyState( t , state ) } )
		if straight.TurnNo != saved.TurnNo || straight.Winner != saved.Winner || straight.Version != saved.Version { t.Errorf( "%s: turn %d winner %d, saved turn %d winner %d" , scenario , straight.TurnNo , straight.Winner , saved.TurnNo , saved.Winner ) }
	}
}
