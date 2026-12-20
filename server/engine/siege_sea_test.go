package engine

import (
	fmt "fmt"
	rand "math/rand/v2"
	slices "slices"
	testing "testing"
)

// Tests of Barbarian Attack on a sea map (docs/spec/06-combinations.md, X-16).

func siegeSeaOptions( seats int , sea string ) ( options Options ) {
	options = SeaOptions( seats , sea )
	options.WinPoints = 0
	options.Scenarios = []string{ ScenarioBarbarians }
	return
}

// siegeSea is seat 0 in its main phase on an empty board.
func siegeSea( sea string , seats int , seed uint64 ) ( state *State , rng *rand.Rand ) {
	state = New( rand.New( rand.NewPCG( seed , 77 ) ) , seatList( seats ) , siegeSeaOptions( seats , sea ) )
	rng = rand.New( rand.NewPCG( seed , 5 ) )
	state.First , state.Turn , state.Actor , state.TurnNo = 0 , 0 , 0 , 3
	state.Phase , state.Rolled = PhaseMain , true
	state.SetupIndex , state.SetupVertex = len( state.SetupOrder ) , -1
	return
}

// The sheet's table: the six maps that work and the points each is played to,
// with no third expansion.
func TestSiegeSeaOptions( t *testing.T ) {
	points := map[ string ]int{ "islets": 14 , "mist": 12 , "divide": 14 , "castaways": 13 , "corsairs": 12 , "works": 12 }
	for _ , sea := range SeaMaps {
		for seats := 2; seats <= 6; seats++ {
			options := Options{ Board: BoardStandard , Sea: sea , Scenarios: []string{ ScenarioBarbarians } }
			reason , got := Clash( options , seats ) , options.Normalize( seats )
			want , plays := points[ sea ]
			if !plays { want = seaModes[ sea ].win }
			if plays != ( reason == "" ) || plays != got.Plays( ScenarioBarbarians ) || got.WinPoints != want { t.Errorf( "%s, %d seats: %q, %+v" , sea , seats , reason , got ) }
		}
	}
	for _ , options := range []Options{
		{ Sea: "islets" , Cities: true , Scenarios: []string{ ScenarioBarbarians } } ,
		{ Sea: "islets" , Scenarios: []string{ ScenarioBarbarians , ScenarioFishing } } ,
	} {
		if Clash( options , 4 ) == "" { t.Errorf( "%+v is allowed" , options ) }
	}
}

func TestSiegeSeaMaps( t *testing.T ) {
	for _ , sea := range SeaScenarios[ ScenarioBarbarians ] {
		for seats := 2; seats <= 6; seats++ {
			t.Run( fmt.Sprintf( "%s/%d" , sea , seats ) , func( t *testing.T ) {
				t.Parallel()
				for seed := uint64( 1 ); seed <= seaSeeds; seed++ {
					state , _ := siegeSea( sea , seats , seed )
					checkSiegeSea( t , sea , seats , state )
					if t.Failed() { t.Fatalf( "seed %d" , seed ) }
				}
			} )
		}
	}
}

func checkSiegeSea( t *testing.T , sea string , seats int , state *State ) {
	board , siege := &state.Board , state.Siege
	near := board.neighbors()
	castles , counts , deserts , joint := 0 , map[ int ]int{} , 0 , 0
	for i , hex := range board.Hexes {
		home := has( board.Start , hex.Region )
		if hex.Terrain == CastleHex {
			castles++
			if hex.Number != 0 { t.Error( "a castle with a number" ) }
		}
		if hex.Terrain == Desert { deserts++ }
		coastal := false
		for side := 0; side < 6; side++ {
			if next := board.across( i , side ); next < 0 || !board.Hexes[ next ].land() { coastal = true }
		}
		if want := home && coastal && hex.Number > 0; want != has( siege.Coast , i ) { t.Errorf( "hex %d (%+v): coast %v" , i , hex , !want ) }
		if home && hex.numbered() && hex.Number == 0 { t.Errorf( "%s hex %d has no number" , hex.Terrain , i ) }
		if has( siege.Coast , i ) {
			counts[ hex.Number ]++
			if hex.Second != 0 { counts[ hex.Second ]++ }
		}
		if hex.Number == 2 && hex.Second == 12 { joint++ }
		if red( hex.Number ) {
			if hex.Terrain == GoldField { t.Errorf( "a %d on gold" , hex.Number ) }
			for _ , next := range near[ i ] {
				if red( board.Hexes[ next ].Number ) { t.Errorf( "red numbers touch at hexes %d and %d" , i , next ) }
			}
		}
	}
	want := 1
	if seats > 4 || sea == "mist" { want = 2 }
	if castles != want { t.Errorf( "%d castles, want %d" , castles , want ) }
	// The first barbarians, and how the 2 and the 12 lie.
	camps := 0
	for _ , count := range siege.Camps { camps += count }
	if camps + siege.Supply != siegeFor( seats ).barbarians { t.Errorf( "%d and %d barbarians" , camps , siege.Supply ) }
	switch sea {
	case "islets":
		if camps != 2 || counts[ 2 ] != 1 || counts[ 12 ] != 1 { t.Errorf( "%d camps, coast %v" , camps , counts ) }
	case "divide":
		if camps != counts[ 2 ] + counts[ 12 ] || counts[ 2 ] > 1 || counts[ 12 ] > 1 || joint != 0 { t.Errorf( "%d camps, coast %v" , camps , counts ) }
	case "castaways":
		if camps != 4 || counts[ 2 ] != 2 || counts[ 12 ] != 2 || deserts != 4 { t.Errorf( "%d camps, coast %v, %d deserts" , camps , counts , deserts ) }
	default:
		if camps != 0 || joint < 1 || counts[ 12 ] != counts[ 2 ] { t.Errorf( "%d camps, %d joint, coast %v" , camps , joint , counts ) }
	}
	if sea != "divide" && len( counts ) != 10 { t.Errorf( "the coast has %v" , counts ) }
	if board.Robber != -1 || state.piratePlays() || len( state.robberSpots() ) == 0 && sea == "islets" { t.Errorf( "bandit on %d, pirate %v" , board.Robber , state.piratePlays() ) }
	if len( state.freeSides( true ) ) < 6 * castles - 1 { t.Errorf( "%d castle sides" , len( state.freeSides( true ) ) ) }
	for _ , edge := range state.freeSides( true ) {
		if near , _ := state.marchSpots( edge ); len( near ) == 0 { t.Errorf( "a knight cannot leave the castle by %d" , edge ) }
	}
	for _ , edge := range state.freeSides( false ) {
		if !state.homeSide( edge ) { t.Errorf( "a knight may stand at sea on %d" , edge ) }
	}
	if sea == "castaways" && len( state.Deck ) + len( state.GiftCards ) != 26 { t.Errorf( "%d cards" , len( state.Deck ) + len( state.GiftCards ) ) }
}

// seaSiegeCorner is a corner of one coastal hex and nothing else but sea, with
// two sea sides in a row running on from it.
func seaSiegeCorner( t *testing.T , state *State ) ( vertex int , hex int , ships []int ) {
	t.Helper()
	board := &state.Board
	for v := range board.Vertices {
		land := []int{}
		for _ , index := range board.Vertices[ v ].Hexes {
			if board.Hexes[ index ].land() { land = append( land , index ) }
		}
		if len( land ) != 1 || !has( state.Siege.Coast , land[ 0 ] ) { continue }
		for _ , first := range board.Vertices[ v ].Edges {
			if !board.seaSide( first ) { continue }
			for _ , second := range board.Vertices[ board.Edges[ first ].other( v ) ].Edges {
				if second == first || !board.seaSide( second ) { continue }
				for _ , third := range board.Vertices[ board.Edges[ second ].other( board.Edges[ first ].other( v ) ) ].Edges {
					if third != second && board.seaSide( third ) {
						vertex , hex , ships = v , land[ 0 ] , []int{ first , second , third }
						return
					}
				}
			}
		}
	}
	t.Fatal( "no such corner" )
	return
}

// A building beside one conquered hex and the sea is conquered: its ships
// neither go on nor move, and the route is cut there, until it is freed. A ship
// may be built along a conquered hex all the same.
func TestSiegeSeaConqueredPort( t *testing.T ) {
	state , rng := siegeSea( "islets" , 4 , 3 )
	board := &state.Board
	vertex , hex , ships := seaSiegeCorner( t , state )
	settle( state , 0 , vertex , false )
	board.Edges[ ships[ 0 ] ].lay( 0 , KindShip )
	for _ , edge := range board.Vertices[ vertex ].Edges {
		if edge != ships[ 0 ] && board.roadSide( edge ) && board.Edges[ edge ].Owner < 0 {
			board.Edges[ edge ].lay( 0 , KindRoad )
			break
		}
	}
	state.Players[ 0 ].Hand = Res{ 9 , 9 , 9 , 9 , 9 }
	if !state.shipSpot( 0 , ships[ 1 ] , -1 ) || !state.movable( 0 , ships[ 0 ] ) { t.Fatal( "the ships are stuck before the attack" ) }
	if got := state.roadLength( 0 ); got != 2 { t.Fatalf( "a route of %d" , got ) }
	state.Siege.Camps[ hex ] = SiegeFull
	if !state.fallen( vertex ) { t.Fatal( "the port stands" ) }
	if state.roadLength( 0 ) != 1 { t.Error( "the route runs through a conquered port" ) }
	if len( state.shipMoves( 0 ) ) != 0 { t.Error( "a cut off ship may move" ) }
	refused( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: ships[ 1 ] } )
	// Another settlement at the far end holds the line.
	far := board.Edges[ ships[ 0 ] ].other( vertex )
	end := board.Edges[ ships[ 1 ] ].other( far )
	board.Edges[ ships[ 1 ] ].lay( 0 , KindShip )
	board.Vertices[ end ].Owner = 0
	for _ , index := range board.Vertices[ end ].Hexes { state.Siege.Camps[ index ] = 0 }
	state.Siege.Camps[ hex ] = SiegeFull
	if !state.fallen( end ) && !state.shipSpot( 0 , ships[ 2 ] , -1 ) { t.Error( "a line from a free port cannot grow" ) }
	board.Vertices[ end ].Owner = -1
	board.Edges[ ships[ 1 ] ].lift()
	state.clearCamp( hex )
	if state.Players[ 0 ].RoadLength != 2 { t.Errorf( "freed, the route is %d" , state.Players[ 0 ].RoadLength ) }
	apply( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: ships[ 1 ] } )
}

// Ships may be built on the sides of a conquered hex, roads may not.
func TestSiegeSeaShipsPassCamps( t *testing.T ) {
	state , _ := siegeSea( "islets" , 4 , 3 )
	board := &state.Board
	for _ , hex := range state.Siege.Coast {
		for i , edge := range board.Edges {
			if !has( edge.Hexes , hex ) || !board.seaSide( i ) { continue }
			for _ , end := range []int{ edge.A , edge.B } {
				safe := false
				for _ , other := range board.Vertices[ end ].Hexes { safe = safe || ( other != hex && board.Hexes[ other ].land() ) }
				if !safe { continue }
				settle( state , 0 , end , false )
				state.Siege.Camps[ hex ] = SiegeFull
				if !state.shipSpot( 0 , i , -1 ) || state.roadSpot( 0 , i , -1 ) { t.Error( "a ship is refused, or a road allowed" ) }
				return
			}
		}
	}
	t.Fatal( "no such side" )
}

// X-16.2: three barbarians land on three different hexes of the home coast, the
// roller choosing between equals, also for a building on another island.
func TestSiegeSeaLandings( t *testing.T ) {
	for _ , sea := range []string{ "mist" , "corsairs" , "works" } {
		asked := 0
		for seed := uint64( 1 ); seed <= 60; seed++ {
			state , rng := siegeSea( sea , 4 , seed )
			state.besiege()
			state.proceed( rng )
			for state.Phase == PhaseChoice {
				choice := *state.choiceOf( 0 )
				if choice.Kind != ChoiceLanding || len( choice.Spots ) < 2 { t.Fatalf( "%+v" , choice ) }
				for _ , hex := range choice.Spots {
					if !state.Board.Hexes[ hex ].rolls( choice.Count ) || state.Siege.Camps[ hex ] != state.Siege.Camps[ choice.Spots[ 0 ] ] { t.Errorf( "%+v" , choice ) }
				}
				asked++
				refused( t , state , rng , 0 , Action{ Type: ActChoose , Hex: -1 } )
				apply( t , state , rng , 0 , Action{ Type: ActChoose , Hex: choice.Spots[ 1 ] } )
			}
			hit := 0
			for hex , camp := range state.Siege.Camps {
				if camp > 1 || ( camp > 0 && !has( state.Siege.Coast , hex ) ) { t.Errorf( "%s: %d on hex %d" , sea , camp , hex ) }
				hit += camp
			}
			if hit != 3 || state.Siege.Assault != nil || state.Phase != PhaseMain { t.Fatalf( "%s: %d landed, %s" , sea , hit , state.Phase ) }
		}
		if asked == 0 { t.Errorf( "%s: the roller never chose" , sea ) }
	}
	// With a coast all but full the attack ends when no hex is left.
	state , rng := siegeSea( "works" , 4 , 2 )
	for _ , hex := range state.Siege.Coast { state.Siege.Camps[ hex ] = SiegeFull }
	last := state.Siege.Coast[ 0 ]
	state.Siege.Camps[ last ] = 0
	state.besiege()
	state.proceed( rng )
	if state.Siege.Camps[ last ] != 1 || state.Phase != PhaseMain { t.Errorf( "%d landed, %s" , state.Siege.Camps[ last ] , state.Phase ) }
}

// X-16.4: a 2 or a 12 lands one on both its hexes.
func TestSiegeSeaCastawayLandings( t *testing.T ) {
	state , _ := siegeSea( "castaways" , 4 , 2 )
	shore , found := state.shore()
	state.Siege.Assault = &Assault{}
	if !found || len( state.landingSpots( shore , 2 ) ) != 2 || len( state.landingSpots( shore , 12 ) ) != 2 { t.Fatal( "the 2 and the 12" ) }
	state.Siege.Camps[ state.coastal( 2 )[ 0 ] ] = SiegeFull
	if got := state.landingSpots( shore , 2 ); len( got ) != 1 || got[ 0 ] != state.coastal( 2 )[ 1 ] { t.Errorf( "beside a full hex: %v" , got ) }
}

// X-16.4: a card found on a shore is played at once, a Capture with nobody to
// take put aside for another.
func TestSiegeSeaFoundCard( t *testing.T ) {
	for _ , card := range []string{ CardCapture , CardMuster , CardRider , CardBribe } {
		for _ , empty := range []bool{ false , true } {
			state , rng := siegeSea( "castaways" , 4 , 2 )
			if empty {
				for hex := range state.Siege.Camps { state.Siege.Camps[ hex ] = 0 }
				state.Deck[ 0 ] = CardRider
			}
			state.GiftCards[ 0 ] = card
			gift := state.Board.Gifts[ slices.IndexFunc( state.Board.Gifts , func( gift Gift ) bool { return gift.Kind == GiftCard } ) ]
			settle( state , 0 , state.Board.Edges[ gift.Edge ].A , false )
			state.Players[ 0 ].Hand = Res{ 9 , 9 , 9 , 9 , 9 }
			apply( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: gift.Edge } )
			want := map[ string ]string{ CardCapture: ChoiceCapture , CardMuster: ChoiceMuster , CardRider: ChoiceRider , CardBribe: ChoiceBribeFrom }[ card ]
			if empty && card == CardCapture { want = ChoiceRider }
			if empty && card == CardBribe { want = ChoiceBribeTo }
			choice := state.choiceOf( 0 )
			if choice == nil || choice.Kind != want { t.Fatalf( "%s (%v): %+v in %s" , card , empty , choice , state.Phase ) }
			if len( state.Players[ 0 ].Dev ) != 0 || len( state.GiftCards ) != 3 || !slices.Contains( state.Siege.Used , card ) { t.Errorf( "%s was not played" , card ) }
			for state.Phase == PhaseChoice { apply( t , state , rng , 0 , state.anyChoice( *state.choiceOf( 0 ) ) ) }
			if state.Phase != PhaseMain { t.Errorf( "%s left play in %s" , card , state.Phase ) }
		}
	}
}

// X-16.5: no city at the start, a Knighthood arms a ship too, and a conquered
// home builds and arms none.
func TestSiegeSeaCorsairs( t *testing.T ) {
	state , rng := siegeSea( "corsairs" , 4 , 2 )
	home := state.Players[ 0 ].LineFrom
	state.playSiege( 0 , CardMuster )
	if state.warships( 0 ) != 1 { t.Error( "no ship was armed" ) }
	state.Choices = nil
	state.Players[ 0 ].Hand = Res{ 9 , 9 , 9 , 9 , 9 }
	next := state.lineNext( 0 )[ 0 ]
	if !state.shipSpot( 0 , next , -1 ) { t.Fatal( "the line cannot grow" ) }
	for _ , hex := range state.Board.Vertices[ home ].Hexes {
		if has( state.Siege.Coast , hex ) { state.Siege.Camps[ hex ] = SiegeFull }
	}
	if !state.fallen( home ) { t.Skip( "the home is beside the castle" ) }
	refused( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: next } )
	state.Board.Edges[ state.Players[ 0 ].Line[ 0 ] ].War = false
	state.playSiege( 0 , CardMuster )
	if state.warships( 0 ) != 0 { t.Error( "a conquered home armed a ship" ) }

	state = New( rand.New( rand.NewPCG( 3 , 77 ) ) , seatList( 4 ) , siegeSeaOptions( 4 , "corsairs" ) )
	bots := slices.Repeat( []bool{ true } , 4 )
	for state.TurnNo == 0 {
		seat , action , _ := BotNext( state , bots )
		apply( t , state , rng , seat , action )
	}
	for seat := range state.Players {
		if state.cities( seat ) != 0 { t.Errorf( "seat %d starts with a city" , seat ) }
	}
}

// X-16.6: deserts shelter nothing, and a work whose corner is conquered waits.
func TestSiegeSeaWorks( t *testing.T ) {
	state , rng := siegeSea( "works" , 4 , 2 )
	for v , vertex := range state.Board.Vertices {
		if vertex.Mark != MarkStrait { continue }
		settle( state , 0 , v , false )
		break
	}
	state.Players[ 0 ].Hand = Res{ 9 , 9 , 9 , 9 , 9 }
	apply( t , state , rng , 0 , Action{ Type: ActClaimWork , Work: "strait" } )
	apply( t , state , rng , 0 , Action{ Type: ActBuildWork } )
	for hex := range state.Siege.Camps {
		if state.Board.Hexes[ hex ].Number > 0 { state.Siege.Camps[ hex ] = SiegeFull }
	}
	refusedFor( t , state , rng , Action{ Type: ActBuildWork } , "the barbarians hold what your work needs: free it first" )
	for hex := range state.Siege.Camps { state.Siege.Camps[ hex ] = 0 }
	apply( t , state , rng , 0 , Action{ Type: ActBuildWork } )
	desert := landOf2( state , Desert )
	if state.shelters( desert ) { t.Error( "a desert shelters a building" ) }
	divide , _ := siegeSea( "divide" , 4 , 2 )
	if !divide.shelters( landOf2( divide , Desert ) ) { t.Error( "a desert shelters nothing" ) }
}

// No ship is built once knights march.
func TestSiegeSeaNoShipsOnTheMarch( t *testing.T ) {
	state , rng := siegeSea( "islets" , 4 , 3 )
	vertex , _ , ships := seaSiegeCorner( t , state )
	settle( state , 0 , vertex , false )
	state.Players[ 0 ].Hand = Res{ 9 , 9 , 9 , 9 , 9 }
	state.Siege.Marching = true
	refused( t , state , rng , 0 , Action{ Type: ActBuildShip , Edge: ships[ 0 ] } )
}

// Bots finish every map at every size, free hexes on the way, and have no move
// refused; no barbarian or knight ever leaves the home islands.
func TestSiegeSeaBotGames( t *testing.T ) {
	for _ , sea := range SeaScenarios[ ScenarioBarbarians ] {
		for seats := 2; seats <= 6; seats++ {
			t.Run( fmt.Sprintf( "%s/%d" , sea , seats ) , func( t *testing.T ) {
				t.Parallel()
				turns , ships , prisoners , fallen := 0 , 0 , 0 , 0
				for seed := uint64( 1 ); seed <= uint64( *seaGames ); seed++ {
					state := tradeSeaPlay( t , seats , seed , siegeSeaOptions( seats , sea ) , func( state *State ) {
						if err := seaSound( state ); err != nil { t.Fatalf( "seed %d turn %d: %v" , seed , state.TurnNo , err ) }
						if got := barbariansCounted( state ); got != siegeFor( seats ).barbarians { t.Fatalf( "seed %d: %d barbarians" , seed , got ) }
						for hex , camp := range state.Siege.Camps {
							if camp < 0 || camp > SiegeFull || ( camp > 0 && !has( state.Siege.Coast , hex ) ) { t.Fatalf( "seed %d: %d on hex %d" , seed , camp , hex ) }
						}
						for _ , lance := range state.Siege.Knights {
							if !state.homeSide( lance.Edge ) { t.Fatalf( "seed %d: a knight at sea" , seed ) }
						}
					} )
					if state.Phase != PhaseFinished { t.Fatalf( "seed %d: no winner after %d turns" , seed , state.TurnNo ) }
					turns += state.TurnNo
					for _ , edge := range state.Board.Edges {
						if edge.ship() { ships++ }
					}
					for v := range state.Board.Vertices {
						if state.fallen( v ) { fallen++ }
					}
					for _ , player := range state.Players { prisoners += player.Prisoners }
				}
				games := float64( *seaGames )
				if prisoners == 0 { t.Error( "nobody was taken prisoner" ) }
				t.Logf( "%.0f turns, %.1f ships, %.1f prisoners, %.1f conquered buildings" , float64( turns ) / games , float64( ships ) / games , float64( prisoners ) / games , float64( fallen ) / games )
			} )
		}
	}
}
