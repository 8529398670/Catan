package engine

import (
	fmt "fmt"
	rand "math/rand/v2"
	slices "slices"
	testing "testing"
)

// Explorers & Pirates with Cities & Knights (docs/spec/06-combinations.md, X-24).

var voyages = []string{ ScenarioLandHo , ScenarioPirateLairs , ScenarioFish , ScenarioSpices , ScenarioVoyage }

// voyageCities is seat 0 in its action phase, every starting piece placed.
func voyageCities( t *testing.T , scenario string , n int ) ( state *State , rng *rand.Rand ) {
	t.Helper()
	rng = newRng()
	state = New( rng , seatList( n ) , Options{ Cities: true , Scenarios: []string{ scenario } } )
	for state.pirateSetup() { apply( t , state , rng , state.Actor , state.anyPirateSetup( state.Actor ) ) }
	state.Turn , state.Actor , state.TurnNo = 0 , 0 , 3
	state.Phase , state.Rolled = PhaseMain , true
	for i := range state.Players {
		state.Bank = state.Bank.Plus( state.Players[ i ].Hand )
		state.Players[ i ].Hand = Res{}
	}
	return
}

// Parts B, C and J: a forest is fields, everybody starts with a city and a
// harbor settlement, and the points are the scenario's and five.
func TestVoyageCitiesSetup( t *testing.T ) {
	for scenario , points := range map[ string ]int{ ScenarioLandHo: 13 , ScenarioPirateLairs: 17 , ScenarioFish: 20 , ScenarioSpices: 20 , ScenarioVoyage: 22 } {
		for seats := 2; seats <= ScenarioMaxSeats( scenario ); seats++ {
			state , _ := voyageCities( t , scenario , seats )
			if state.Cities == nil || !state.explorers() || state.Rules().WinPoints != points || UsualPoints( state.Options ) != points { t.Fatalf( "%s: played to %d" , scenario , state.Rules().WinPoints ) }
			plain := New( newRng() , seatList( seats ) , Options{ Scenarios: []string{ scenario } } )
			forests , fields := 0 , 0
			count := func( board Board , sign int ) {
				for _ , hex := range board.Hexes {
					if hex.Terrain == Forest { forests += sign }
					if hex.Terrain == Fields { fields += sign }
				}
			}
			count( state.Board , 1 )
			count( plain.Board , -1 )
			if forests != -1 || fields != 1 { t.Errorf( "%s: %d forests and %d fields more" , scenario , forests , fields ) }
			for seat , player := range state.Players {
				cities , ports := 0 , 0
				for _ , vertex := range state.Board.Vertices {
					if vertex.Owner != seat { continue }
					if vertex.City { cities++ }
					if vertex.Port { ports++ }
				}
				if cities != 1 || ports != 1 || player.Settlements != PiecesSettlements || player.Cities != PiecesCities - 1 || state.Points( seat , true ) != 4 { t.Errorf( "%s seat %d: %d cities %d harbors, %+v" , scenario , seat , cities , ports , player ) }
			}
		}
	}
}

// Part A: a coastal settlement goes up to either, and neither turns into the
// other.
func TestVoyageCityOrHarbor( t *testing.T ) {
	state , rng := voyageCities( t , ScenarioLandHo , 2 )
	spots := []int{}
	for i := range state.Board.Vertices {
		if len( spots ) < 2 && state.Board.dry( i ) && !state.Board.touches( i , Fog ) && state.Board.coastal( i ) && state.Board.clearSpot( i ) {
			settle( state , 0 , i , false )
			spots = append( spots , i )
		}
	}
	deal( state , 0 , Res{ 0 , 0 , 0 , 8 , 8 } )
	apply( t , state , rng , 0 , Action{ Type: ActBuildCity , Vertex: spots[ 0 ] } )
	apply( t , state , rng , 0 , Action{ Type: ActBuildPort , Vertex: spots[ 1 ] } )
	refused( t , state , rng , 0 , Action{ Type: ActBuildPort , Vertex: spots[ 0 ] } )
	refused( t , state , rng , 0 , Action{ Type: ActBuildCity , Vertex: spots[ 1 ] } )
	// Part E: the harbor settlements do not draw the barbarians.
	if strength , _ := state.defense(); strength != 3 { t.Errorf( "strength %d" , strength ) }
}

// Part D: no knight beside a face-down hex, built or moved.
func TestVoyageKnights( t *testing.T ) {
	state , rng := voyageCities( t , ScenarioLandHo , 2 )
	hidden := hiddenOf( state , DeckNorth )[ 0 ]
	reveal( state , 0 , hidden , Forest )
	path := []int{}
	for _ , i := range state.Board.Hexes[ hidden ].Vertices {
		for _ , edge := range state.Board.Vertices[ i ].Edges {
			next := state.Board.Edges[ edge ].other( i )
			if len( path ) == 0 && !state.Board.touches( i , Fog ) && state.Board.touches( next , Fog ) && has( state.Board.Hexes[ hidden ].Vertices[ : ] , next ) { path = []int{ i , next } }
		}
	}
	if len( path ) == 0 { t.Fatal( "no corner at the edge of the unknown" ) }
	roadAlong( state , 0 , path )
	deal( state , 0 , Res{ Wool: 4 , Ore: 4 , Grain: 2 } )
	refused( t , state , rng , 0 , Action{ Type: ActRecruitKnight , Vertex: path[ 1 ] } )
	apply( t , state , rng , 0 , Action{ Type: ActRecruitKnight , Vertex: path[ 0 ] } )
	knight( state , 0 , path[ 0 ] , 1 , true )
	refused( t , state , rng , 0 , Action{ Type: ActMoveKnight , From: path[ 0 ] , Vertex: path[ 1 ] } )
	for i := range state.Board.Hexes {
		if state.Board.Hexes[ i ].Terrain == Fog { reveal( state , 0 , i , Sea ) }
	}
	apply( t , state , rng , 0 , Action{ Type: ActMoveKnight , From: path[ 0 ] , Vertex: path[ 1 ] } )
}

// Part G: no commodities for gold, but a farm's sale takes one.
func TestVoyageCommodityForGold( t *testing.T ) {
	state , rng := voyageCities( t , ScenarioSpices , 3 )
	state.Players[ 0 ].Gold = 6
	refused( t , state , rng , 0 , Action{ Type: ActBuyResource , Resource: "cloth" } )
	apply( t , state , rng , 0 , Action{ Type: ActBuyResource , Resource: "wool" } )
	deal( state , 0 , Res{ Cloth: 1 } )
	refused( t , state , rng , 0 , Action{ Type: ActSellCard , Resource: "cloth" } )
	hex := hiddenOf( state , DeckNorth )[ 0 ]
	farmWith( state , 0 , hex , PerkGold )
	state.Explorers.Farms[ state.farmOn( hex ) ].Crews = []int{ 0 }
	gold := state.Players[ 0 ].Gold
	apply( t , state , rng , 0 , Action{ Type: ActSellCard , Resource: "cloth" } )
	if state.Players[ 0 ].Gold != gold + 1 || state.Players[ 0 ].Hand[ Cloth ] != 0 { t.Errorf( "%d gold, %v" , state.Players[ 0 ].Gold , state.Players[ 0 ].Hand ) }
}

// Part H: the cards that work another way.
func TestVoyageCards( t *testing.T ) {
	state , rng := voyageCities( t , ScenarioPirateLairs , 3 )
	coast := -1
	for i := range state.Board.Vertices {
		if coast < 0 && state.Board.dry( i ) && !state.Board.touches( i , Fog ) && state.Board.coastal( i ) && state.Board.clearSpot( i ) { coast = i }
	}
	settle( state , 0 , coast , false )
	holds( t , state , 0 , Medicine , Medicine , RoadBuilding , Taxation , Invention , Mining )
	deal( state , 0 , Res{ Grain: 1 , Ore: 1 } )
	card := play( Medicine )
	card.Vertex = coast
	refused( t , state , rng , 0 , card )
	card.Answer = AnswerPort
	ports := state.Players[ 0 ].Ports
	apply( t , state , rng , 0 , card )
	if !state.Board.Vertices[ coast ].Port || state.Players[ 0 ].Ports != ports - 1 || state.Players[ 0 ].Hand.Total() != 0 { t.Errorf( "%+v" , state.Board.Vertices[ coast ] ) }

	// Taxation: one's own pirate ship, and a card from everybody beside it.
	sea := state.pirateHexes( -1 )[ 0 ]
	for seat := 1; seat < 3; seat++ {
		deal( state , seat , Res{ Wood: 2 } )
		for i , ship := range state.Explorers.Ships {
			if ship.Seat == seat { state.Explorers.Ships[ i ].Edge = sideOf( state , sea ) }
		}
	}
	state.Explorers.Pirate , state.Explorers.Captain = state.pirateHexes( sea )[ 0 ] , 1
	card = play( Taxation )
	card.Hex = state.Explorers.Pirate
	refused( t , state , rng , 0 , card )
	card.Hex = sea
	apply( t , state , rng , 0 , card )
	if state.Explorers.Pirate != sea || state.Explorers.Captain != 0 || state.Players[ 0 ].Hand[ Wood ] != 2 || state.Phase != PhaseMain || state.Board.Robber != -1 { t.Errorf( "pirate %d of %d, hand %v" , state.Explorers.Pirate , state.Explorers.Captain , state.Players[ 0 ].Hand ) }

	// Invention: a captured lair's number may be swapped, one still hidden not.
	gold := hiddenOf( state , DeckNorth )[ 0 ]
	reveal( state , 0 , gold , GoldField )
	state.Explorers.Lairs = []Lair{ { Hex: gold , Crews: []int{} , Number: 9 } }
	if has( state.swappable() , gold ) { t.Error( "a hidden number can be swapped" ) }
	state.Explorers.Lairs[ 0 ].Captured , state.Board.Hexes[ gold ].Number = true , 9
	other := -1
	for _ , hex := range state.swappable() {
		if state.Board.Hexes[ hex ].Number != 9 { other = hex }
	}
	number := state.Board.Hexes[ other ].Number
	card = play( Invention )
	card.Hex , card.Hex2 = gold , other
	apply( t , state , rng , 0 , card )
	if state.Board.Hexes[ gold ].Number != number || state.Explorers.Lairs[ 0 ].Number != number || state.Board.Hexes[ other ].Number != 9 { t.Errorf( "%d and %d" , state.Board.Hexes[ gold ].Number , state.Board.Hexes[ other ].Number ) }

	// Road Building: roads, and no ship.
	state.Players[ 0 ].Ships = 2
	apply( t , state , rng , 0 , play( RoadBuilding ) )
	refused( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: first( state.shipSpotsExplorers( 0 ) ) } )
	for state.Phase == PhaseRoadBuilding { apply( t , state , rng , 0 , state.anyRoute( 0 , -1 ) ) }

	// Mining counts a harbor settlement by the mountains.
	before := state.harvest( 0 , Mining )[ Ore ]
	for i , hex := range state.Board.Hexes {
		if hex.Terrain != Mountains || has( state.beside( 0 ) , i ) { continue }
		for _ , vertex := range hex.Vertices {
			if state.Board.clearSpot( vertex ) && state.harvest( 0 , Mining )[ Ore ] == before { state.Board.Vertices[ vertex ].Owner , state.Board.Vertices[ vertex ].Port = 0 , true }
		}
	}
	if state.harvest( 0 , Mining )[ Ore ] <= before { t.Error( "a harbor settlement does not count" ) }
}

// Part I: with the science ability a roll that pays nothing gives a resource
// and a coin.
func TestVoyageAqueduct( t *testing.T ) {
	state , rng := voyageCities( t , ScenarioLandHo , 2 )
	state.Players[ 0 ].Levels[ Science ] = ImproveSkill
	gold := state.Players[ 0 ].Gold
	rollUntil( t , state , func( dice [ 2 ]int , event string ) bool {
		if dice[ 0 ] + dice[ 1 ] == 7 || event != "trade" { return false }
		for _ , hex := range state.beside( 0 ) {
			if state.Board.Hexes[ hex ].rolls( dice[ 0 ] + dice[ 1 ] ) { return false }
		}
		return true
	} )
	choose( t , state , rng , 0 , ChoiceScience , Action{ Want: Res{ Ore: 1 } } )
	if state.Players[ 0 ].Gold != gold + 1 || state.Players[ 0 ].Hand != ( Res{ Ore: 1 } ) { t.Errorf( "%d gold, %v" , state.Players[ 0 ].Gold , state.Players[ 0 ].Hand ) }
}

// The first landing brings no bandit, and a 7 puts a pirate ship to sea before
// it as after.
func TestVoyageLanding( t *testing.T ) {
	state , _ := voyageCities( t , ScenarioPirateLairs , 3 )
	landing( t , state )
	if state.Cities.Attacks != 1 || state.Board.Robber != -1 { t.Errorf( "%d attacks, bandit on %d" , state.Cities.Attacks , state.Board.Robber ) }
	state , _ = voyageCities( t , ScenarioPirateLairs , 3 )
	rollUntil( t , state , func( dice [ 2 ]int , event string ) bool { return dice[ 0 ] + dice[ 1 ] == 7 } )
	if choice := state.choiceOf( 0 ); choice == nil || choice.Kind != ChoicePirateShip { t.Errorf( "%+v" , choice ) }
}

func TestVoyageCitiesBotGames( t *testing.T ) {
	for _ , scenario := range voyages {
		for seats := 2; seats <= ScenarioMaxSeats( scenario ); seats++ {
			t.Run( fmt.Sprintf( "%s%d" , scenario , seats ) , func( t *testing.T ) {
				t.Parallel()
				kinds , turns := map[ string ]int{} , []int{}
				for seed := uint64( 1 ); seed <= uint64( *citiesGames ); seed++ {
					last := 0
					state := citiesPlay( t , seats , seed , Options{ Scenarios: []string{ scenario } , Paired: true } , func( state *State ) {
						if err := explorersSound( state ); err != nil { t.Fatalf( "seed %d turn %d: %v" , seed , state.TurnNo , err ) }
						for _ , entry := range state.Log {
							if entry.N <= last { continue }
							last = entry.N
							kinds[ entry.Kind ]++
							if entry.Kind == "play_card" { kinds[ "card " + entry.Args[ "card" ].( string ) ]++ }
						}
					} )
					if state.Winner >= 0 { turns = append( turns , state.TurnNo ) }
				}
				slices.Sort( turns )
				if len( turns ) == 0 { return }
				t.Logf( "turns min %d median %d max %d" , turns[ 0 ] , turns[ len( turns ) / 2 ] , turns[ len( turns ) - 1 ] )
				t.Logf( "%v" , kinds )
			} )
		}
	}
}
