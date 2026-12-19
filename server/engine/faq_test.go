package engine

import (
	"math/rand/v2"
	"slices"
	"testing"
)

// Tests of the rulings the official FAQs add to the rulebooks, marked (FAQ) in
// docs/spec.

// hexLoop is the six sides around a hex, in order, and its corners.
func hexLoop( state *State , hex int ) ( sides []int , corners []int ) {
	corners = state.Board.Hexes[ hex ].Vertices[ : ]
	for i := range corners { sides = append( sides , edgeBetween( state , corners[ i ] , corners[ ( i + 1 ) % 6 ] ) ) }
	return
}

// innerHex is a hex with land on all sides.
func innerHex( t *testing.T , state *State ) ( hex int ) {
	t.Helper()
	for i := range state.Board.Hexes {
		inner := true
		for _ , vertex := range state.Board.Hexes[ i ].Vertices { inner = inner && len( state.Board.Vertices[ vertex ].Hexes ) == 3 }
		if inner { return i }
	}
	t.Fatal( "no inner hex" )
	return
}

func sorted( list ...int ) ( result []int ) {
	result = append( []int{} , list... )
	slices.Sort( result )
	return
}

// S-6.3, C-11.3.1: which pieces of a route that comes back on itself are open.
func TestOpenLoops( t *testing.T ) {
	state , _ := citiesGame( 3 )
	sides , corners := hexLoop( state , innerHex( t , state ) )
	for _ , side := range sides { road( state , 0 , side ) }
	if open := state.openRoads(); !slices.Equal( open , sorted( sides... ) ) { t.Errorf( "a circle: open %v of %v" , open , sides ) }
	// A rival's building on it changes nothing.
	settle( state , 1 , corners[ 3 ] , false )
	if open := state.openRoads(); len( open ) != 6 { t.Errorf( "with a rival's settlement: open %v" , open ) }
	state.Board.Vertices[ corners[ 3 ] ].Owner = -1
	// One settlement on the circle: the two roads beside it.
	settle( state , 0 , corners[ 0 ] , false )
	if open := state.openRoads(); !slices.Equal( open , sorted( sides[ 0 ] , sides[ 5 ] ) ) { t.Errorf( "back to one settlement: open %v" , open ) }
	// A second one closes it.
	settle( state , 0 , corners[ 3 ] , false )
	if open := state.openRoads(); len( open ) != 0 { t.Errorf( "between two settlements: open %v" , open ) }
	// So does a knight.
	state.Board.Vertices[ corners[ 3 ] ].Owner = -1
	knight( state , 0 , corners[ 3 ] , 1 , false )
	if open := state.openRoads(); len( open ) != 0 { t.Errorf( "with a knight: open %v" , open ) }

	// A circle tied to a settlement by a tail: the circle, not the tail.
	state , _ = citiesGame( 3 )
	sides , corners = hexLoop( state , innerHex( t , state ) )
	for _ , side := range sides { road( state , 0 , side ) }
	tail := -1
	for _ , edge := range state.Board.Vertices[ corners[ 0 ] ].Edges {
		if !has( sides , edge ) { tail = edge }
	}
	road( state , 0 , tail )
	settle( state , 0 , state.Board.Edges[ tail ].other( corners[ 0 ] ) , false )
	if open := state.openRoads(); !slices.Equal( open , sorted( sides... ) ) { t.Errorf( "a circle on a tail: open %v, tail %d" , open , tail ) }
	// Without one of them only its two neighbors are.
	state.Board.Edges[ sides[ 2 ] ].lift()
	if open := state.openRoads(); !slices.Equal( open , sorted( sides[ 1 ] , sides[ 3 ] ) ) { t.Errorf( "the broken circle: open %v" , open ) }
}

// S-6.3: the same for the ships that may move.
func TestShipLoops( t *testing.T ) {
	state , rng := seaMain( "archipelago" , 3 , 1 )
	state.Board.Pirate = -1
	hex := -1
	for i := range state.Board.Hexes {
		sides , _ := hexLoop( state , i )
		sea := state.Board.Hexes[ i ].Terrain == Sea
		for _ , side := range sides { sea = sea && state.Board.seaSide( side ) }
		if sea { hex = i; break }
	}
	if hex < 0 { t.Fatal( "no hex to sail around" ) }
	sides , corners := hexLoop( state , hex )
	for _ , side := range sides { ship( state , 0 , side ) }
	settle( state , 0 , corners[ 0 ] , false )
	state.ShipsBuilt = []int{}
	for i , side := range sides {
		if want := i == 0 || i == 5; state.movable( 0 , side ) != want { t.Errorf( "ship %d of the circle movable: %v" , i , !want ) }
	}
	moves := state.shipMoves( 0 )
	if len( moves ) == 0 { t.Fatal( "no ship moves" ) }
	apply( t , state , rng , 0 , Action{ Type: ActMoveShip , From: moves[ 0 ].From , Edge: moves[ 0 ].To[ 0 ] } )
}

// C-11.3.1: Diplomacy leaves a road a knight stands on, and the longest route is
// only settled once the player's own road is down again.
func TestDiplomacyRulings( t *testing.T ) {
	state , rng := citiesGame( 3 )
	path := findPath( state , 1 , nil , nil )
	roadAlong( state , 1 , path )
	knight( state , 1 , path[ 0 ] , 1 , false )
	only := edgeBetween( state , path[ 0 ] , path[ 1 ] )
	if !has( state.openRoads() , only ) || has( state.removable( 0 ) , only ) { t.Error( "the only road of a knight can be removed" ) }

	state , rng = citiesGame( 3 )
	mine := findPath( state , 5 , nil , nil )
	roadAlong( state , 0 , mine )
	settle( state , 0 , mine[ 0 ] , false )
	taken := map[ int ]bool{}
	for _ , vertex := range mine { taken[ vertex ] = true }
	theirs := findPath( state , 5 , taken , nil )
	state.updateLongestRoad()
	roadAlong( state , 1 , theirs )
	state.updateLongestRoad()
	if state.LongestRoad != 0 { t.Fatalf( "the longest road is seat %d's" , state.LongestRoad ) }
	holds( t , state , 0 , Diplomacy )
	remove := play( Diplomacy )
	remove.Edge = edgeBetween( state , mine[ 4 ] , mine[ 5 ] )
	apply( t , state , rng , 0 , remove )
	if state.LongestRoad != 0 || state.Phase != PhaseRoadBuilding { t.Fatalf( "seat %d has it in %s" , state.LongestRoad , state.Phase ) }
	shorter := copyState( t , state )
	apply( t , state , rng , 0 , Action{ Type: ActBuildRoad , Edge: remove.Edge } )
	if state.LongestRoad != 0 { t.Error( "lost with a road as long as before" ) }
	for _ , spot := range shorter.roadSpots( 0 , -1 ) {
		if shorter.Board.Edges[ spot ].A != mine[ 0 ] && shorter.Board.Edges[ spot ].B != mine[ 0 ] && shorter.Board.Edges[ spot ].A != mine[ 4 ] && shorter.Board.Edges[ spot ].B != mine[ 4 ] {
			apply( t , shorter , rng , 0 , Action{ Type: ActBuildRoad , Edge: spot } )
			if shorter.Players[ 0 ].RoadLength < 5 && shorter.LongestRoad != 1 { t.Error( "kept with a shorter road" ) }
			break
		}
	}
}

// C-9.3: a defender earns the point with no piece left to take.
func TestDefenderPastSupply( t *testing.T ) {
	state , _ := citiesGame( 3 )
	state.Cities.Tokens = 0
	state.reward( []int{ 0 , 2 , 1 } )
	if state.Players[ 1 ].Tokens != 1 || state.Cities.Tokens != 0 { t.Errorf( "%d points, %d left" , state.Players[ 1 ].Tokens , state.Cities.Tokens ) }
}

// X-18: a knight driven off goes to the nearest free side.
func TestCoastNearestSide( t *testing.T ) {
	state , _ := coastGame( 3 )
	from := outerSides( state , state.Siege.Coast[ 4 ] )[ 0 ]
	steps := state.marchDistances( from )
	for _ , spot := range state.nearestSides( from ) {
		if steps[ spot ] != 1 { t.Errorf( "side %d is %d away" , spot , steps[ spot ] ) }
	}
	for edge , away := range steps {
		if away == 1 && !state.castleSide( edge ) { lance( state , 1 , edge , 1 , true ) }
	}
	next := state.nearestSides( from )
	if len( next ) == 0 { t.Fatal( "nowhere to go" ) }
	for _ , spot := range next {
		if steps[ spot ] != 2 { t.Errorf( "side %d is %d away, want 2" , spot , steps[ spot ] ) }
	}
}

// E-5.2: gold from a field does not take the place of the gold for no card.
func TestCompensationBesideFieldGold( t *testing.T ) {
	state , _ := landHo( 3 )
	seat := state.Actor
	had , gold := state.Players[ seat ].Hand , state.Players[ seat ].Gold
	state.Players[ seat ].Gold += 2
	state.compensate( had )
	if state.Players[ seat ].Gold != gold + 3 { t.Errorf( "%d gold, want %d" , state.Players[ seat ].Gold , gold + 3 ) }
	state.Players[ seat ].Hand[ Wood ]++
	state.compensate( had )
	if state.Players[ seat ].Gold != gold + 3 { t.Error( "paid beside a card" ) }
}

// T-4.3.1: a sound road beside a damaged one lets its owner settle there, and a
// Road Building card may mend a road.
func TestQuakeRulings( t *testing.T ) {
	state , rng := eventsGame( 3 )
	state.Phase , state.Rolled = PhaseMain , true
	path := findPath( state , 4 , nil , func( p []int ) bool { return len( state.Board.Vertices[ p[ 3 ] ].Edges ) == 3 } )
	settle( state , 0 , path[ 0 ] , false )
	roadAlong( state , 0 , path )
	side := func( i int ) int { return edgeBetween( state , path[ i ] , path[ i + 1 ] ) }
	state.Board.Edges[ side( 2 ) ].Damaged = true
	if !state.settlementSpot( 0 , path[ 3 ] , false ) { t.Error( "no settlement beside a sound road" ) }
	state.Board.Edges[ side( 3 ) ].Damaged = true
	if state.settlementSpot( 0 , path[ 3 ] , false ) { t.Error( "a settlement beside damaged roads only" ) }

	// Two damaged roads, two repairs.
	addDev( state , 0 , 1 , RoadBuilding , RoadBuilding )
	both := copyState( t , state )
	apply( t , both , rng , 0 , Action{ Type: ActPlayCard , Card: RoadBuilding } )
	apply( t , both , rng , 0 , Action{ Type: ActRepairRoad , Edge: side( 2 ) } )
	apply( t , both , rng , 0 , Action{ Type: ActRepairRoad , Edge: side( 3 ) } )
	if both.Phase != PhaseMain || both.cracked( 0 ) || both.Players[ 0 ].Roads != state.Players[ 0 ].Roads { t.Errorf( "after two repairs: %s, %+v" , both.Phase , both.Players[ 0 ] ) }
	// One damaged road: a repair, then a road.
	state.Board.Edges[ side( 3 ) ].Damaged = false
	apply( t , state , rng , 0 , Action{ Type: ActPlayCard , Card: RoadBuilding } )
	legal := state.ViewFor( 0 ).Legal
	if !slices.Equal( legal.Repairs , []int{ side( 2 ) } ) || !legal.CanRepair || len( legal.Roads ) != 0 { t.Fatalf( "repairs %v %v, roads %v" , legal.Repairs , legal.CanRepair , legal.Roads ) }
	if action := BotFallback( state , 0 ); action.Type != ActRepairRoad { t.Errorf( "the fallback is %+v" , action ) }
	apply( t , state , rng , 0 , Action{ Type: ActRepairRoad , Edge: side( 2 ) } )
	if state.Phase != PhaseRoadBuilding || state.FreeRoads != 1 { t.Fatalf( "%s with %d free roads" , state.Phase , state.FreeRoads ) }
	apply( t , state , rng , 0 , Action{ Type: ActBuildRoad , Edge: state.roadSpots( 0 , -1 )[ 0 ] } )
	if state.Phase != PhaseMain { t.Errorf( "phase %s" , state.Phase ) }
	// And a card with no road left in stock.
	state.DevPlayed , state.Players[ 0 ].Roads = false , 0
	state.Board.Edges[ side( 2 ) ].Damaged = true
	apply( t , state , rng , 0 , Action{ Type: ActPlayCard , Card: RoadBuilding } )
	apply( t , state , rng , 0 , Action{ Type: ActRepairRoad , Edge: side( 2 ) } )
	if state.Phase != PhaseMain || state.cracked( 0 ) { t.Errorf( "without a road in stock: %s" , state.Phase ) }
}

// X-17: Diplomacy takes up a rival's damaged road, not the player's own.
func TestDiplomacyDamagedRoad( t *testing.T ) {
	state , _ := citiesGame( 3 )
	path := findPath( state , 2 , nil , nil )
	settle( state , 0 , path[ 0 ] , false )
	roadAlong( state , 0 , path )
	end := edgeBetween( state , path[ 1 ] , path[ 2 ] )
	state.Board.Edges[ end ].Damaged = true
	if has( state.removable( 0 ) , end ) || !has( state.removable( 1 ) , end ) { t.Error( "the wrong player may remove a damaged road" ) }
}

// riverBank is a bridge site of a game of Rivers of Catan with a road of seat's
// own leading to it and no building there.
func riverBank( t *testing.T , state *State , seat int ) ( site int , way int ) {
	t.Helper()
	for _ , site = range state.Board.Bridges {
		edge := state.Board.Edges[ site ]
		for _ , end := range []int{ edge.A , edge.B } {
			for _ , side := range state.Board.Vertices[ end ].Edges {
				if side == site || !state.Board.roadSide( side ) { continue }
				road( state , seat , side )
				return site , side
			}
		}
	}
	t.Fatal( "no road leads to a bridge site" )
	return
}

// T-8.3: a bridge needs a building or a sound road to start from.
func TestBridgeFromDamagedRoad( t *testing.T ) {
	state := New( newRng() , seatList( 3 ) , Options{ Scenarios: []string{ ScenarioRivers } , Events: true } )
	site , way := riverBank( t , state , 0 )
	if !state.bridgeSpot( 0 , site ) { t.Fatal( "no bridge from a sound road" ) }
	state.Board.Edges[ way ].Damaged = true
	if state.bridgeSpot( 0 , site ) { t.Error( "a bridge from a damaged road" ) }
	settle( state , 0 , state.Board.Edges[ site ].A , false )
	if !state.bridgeSpot( 0 , site ) { t.Error( "no bridge from a settlement" ) }
}

// T-4.4: a bridge calls for a neutral bridge, or a neutral road when none fits.
func TestDuelBridges( t *testing.T ) {
	state , rng := duelMain( ScenarioRivers )
	site , way := riverBank( t , state , 0 )
	state.Board.Edges[ way ].Owner = -1
	state.Players[ 0 ].Roads++
	settle( state , 0 , state.Board.Edges[ site ].A , false )
	apart := copyState( t , state )
	// A neutral road at another site: the bridge goes there at once.
	other , lead := -1 , -1
	for _ , spot := range state.Board.Bridges {
		if spot == site || lead >= 0 { continue }
		for _ , end := range []int{ state.Board.Edges[ spot ].A , state.Board.Edges[ spot ].B } {
			for _ , side := range state.Board.Vertices[ end ].Edges {
				if side != spot && state.Board.roadSide( side ) && state.Board.Edges[ side ].Owner < 0 && !has( state.Board.Vertices[ state.Board.Edges[ site ].A ].Edges , side ) && !has( state.Board.Vertices[ state.Board.Edges[ site ].B ].Edges , side ) { other , lead = spot , side }
			}
		}
	}
	if lead < 0 { t.Fatal( "no second site" ) }
	neutralAt( state , 0 , lead )
	sides , _ := state.neutralSpots( ChoiceNeutralBridge )
	if !has( sides[ 0 ] , other ) { t.Fatalf( "neutral bridges at %v, want %d" , sides , other ) }
	deal( state , 0 , CostBridge )
	apply( t , state , rng , 0 , Action{ Type: ActBuildBridge , Edge: site } )
	if choice := state.choiceOf( 0 ); choice != nil {
		if choice.Kind != ChoiceNeutralBridge { t.Fatalf( "choice %+v" , choice ) }
		for side , spots := range choice.Sides {
			if len( spots ) > 0 { apply( t , state , rng , 0 , Action{ Type: ActChoose , Choice: choice.ID , Target: side , Edge: spots[ 0 ] } ); break }
		}
	}
	if err := duelSound( state ); err != nil { t.Error( err ) }
	built := 0
	for _ , spot := range state.Board.Bridges {
		if edge := state.Board.Edges[ spot ]; edge.Neutral && edge.Kind == KindBridge { built++ }
		if edge := state.Board.Edges[ spot ]; edge.Neutral && state.bridgeSpot( 0 , spot ) { t.Error( "a bridge on a neutral's" ) }
	}
	if built != 1 { t.Errorf( "%d neutral bridges" , built ) }

	// No neutral bridge left: a road.
	for side := range apart.Duel.Neutrals { apart.Duel.Neutrals[ side ].Bridges = 0 }
	deal( apart , 0 , CostBridge )
	apply( t , apart , rng , 0 , Action{ Type: ActBuildBridge , Edge: site } )
	if choice := apart.choiceOf( 0 ); choice == nil || choice.Kind != ChoiceNeutralRoad { t.Errorf( "choice %+v" , choice ) }
}

// T-4.4: a knight between the rolls moves the bandit, and the second roll is
// still to come.
func TestDuelCardBetweenRolls( t *testing.T ) {
	state , _ := duelMain( "" )
	rng := rand.New( rand.NewPCG( 3 , 9 ) )
	addDev( state , 0 , 1 , Knight )
	state.Phase , state.Rolled , state.Duel.Rolls , state.Duel.First = PhaseRoll , false , 1 , 6
	apply( t , state , rng , 0 , Action{ Type: ActPlayCard , Card: Knight } )
	if state.Phase != PhaseRobber { t.Fatalf( "phase %s" , state.Phase ) }
	apply( t , state , rng , 0 , Action{ Type: ActMoveRobber , Hex: state.robberSpots()[ 0 ] } )
	if state.Phase != PhaseRoll || !state.betweenRolls() { t.Errorf( "phase %s after the knight" , state.Phase ) }
}

// T-11.6: no barbarian is driven off once the wagon's move has ended, and a
// second move of the turn may have a grain of its own.
func TestWagonRulings( t *testing.T ) {
	state , rng := commerceMain( 3 , 0 )
	edge := state.Commerce.Raiders[ 0 ]
	state.Commerce.Carts[ 0 ].Vertex , state.Commerce.Carts[ 0 ].Level = state.Board.Edges[ edge ].A , 5
	if !has( state.drives( 0 ) , edge ) { t.Fatal( "cannot drive off before moving" ) }
	state.Commerce.Moving , state.Commerce.Legs , state.Commerce.Begun = true , 0 , 1
	if len( state.drives( 0 ) ) != 0 { t.Error( "drives off after a plaza" ) }
	state.Commerce.Leg = true
	if len( state.drives( 0 ) ) != 0 { t.Error( "drives off with no points left" ) }
	state.Commerce.MP = 1
	if !has( state.drives( 0 ) , edge ) { t.Error( "cannot drive off on the way" ) }
	state.Commerce.Leg , state.Commerce.MP , state.Commerce.Legs = false , 0 , 1
	if !has( state.drives( 0 ) , edge ) { t.Error( "cannot drive off before a second move" ) }
	// Swift Journey may come after the first move has ended (T-11.8).
	state.Commerce.Legs = 0
	addDev( state , 0 , 1 , CardJourney )
	apply( t , state , rng , 0 , Action{ Type: ActPlayCard , Card: CardJourney } )
	if len( state.wagonSteps( 0 ) ) == 0 { t.Error( "no second move after the card" ) }

	state , rng = commerceMain( 3 , 0 )
	state.Commerce.Legs = 2
	deal( state , 0 , Res{ 0 , 0 , 0 , 3 , 0 } )
	apply( t , state , rng , 0 , Action{ Type: ActBoostWagon } )
	refused( t , state , rng , 0 , Action{ Type: ActBoostWagon } )
	// As in a plaza: the move is over, and the next one is paid for again.
	state.Commerce.Leg , state.Commerce.MP = false , 0
	apply( t , state , rng , 0 , Action{ Type: ActBoostWagon } )
	if state.Commerce.MP != cartMoves[ 0 ] + BoostMP || state.Commerce.Legs != 0 { t.Errorf( "second move %+v" , state.Commerce ) }
	refused( t , state , rng , 0 , Action{ Type: ActBoostWagon } )
}
