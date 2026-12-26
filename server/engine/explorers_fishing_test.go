package engine

import (
	fmt "fmt"
	rand "math/rand/v2"
	slices "slices"
	atomic "sync/atomic"
	testing "testing"
)

// Explorers & Pirates with Fishing on Catan, and with the event deck
// (docs/spec/06-combinations.md, X-25).

// voyageFishing is seat 0 in its action phase, every starting piece placed, with
// nobody holding a card or a fish.
func voyageFishing( t *testing.T , scenario string , n int ) ( state *State , rng *rand.Rand ) {
	t.Helper()
	rng = newRng()
	state = New( rng , seatList( n ) , Options{ Scenarios: []string{ scenario , ScenarioFishing } } )
	for state.pirateSetup() { apply( t , state , rng , state.Actor , state.anyPirateSetup( state.Actor ) ) }
	state.Turn , state.Actor , state.TurnNo = 0 , 0 , 3
	state.Phase , state.Rolled = PhaseMain , true
	for i := range state.Players {
		player := &state.Players[ i ]
		state.Bank = state.Bank.Plus( player.Hand )
		state.Fishing.Spent = append( state.Fishing.Spent , player.Fish... )
		player.Hand , player.Fish = Res{} , nil
	}
	return
}

// The six grounds each touch three corners of the west coast, clear of the
// sea the ships start on, and the lake takes the mountains 12's place.
func TestVoyageFishingBoard( t *testing.T ) {
	for _ , scenario := range voyages {
		for seats := 2; seats <= ScenarioSeats; seats++ {
			options := Options{ Scenarios: []string{ ScenarioFishing , scenario } }
			if reason := Clash( options , seats ); reason != "" { t.Fatalf( "%s: %s" , scenario , reason ) }
			if UsualPoints( options ) != ScenarioWinPoints( scenario ) { t.Errorf( "%s to %d" , scenario , UsualPoints( options ) ) }
			state := New( newRng() , seatList( seats ) , options )
			plain := New( newRng() , seatList( seats ) , Options{ Scenarios: []string{ scenario } } )
			if !state.fishing() || !state.explorers() || state.Rules().WinPoints != ScenarioWinPoints( scenario ) { t.Fatalf( "%s: %+v" , scenario , state.Rules() ) }
			numbers , corners := []int{} , map[ int ]bool{}
			for _ , ground := range state.Board.Grounds {
				numbers = append( numbers , ground.Number )
				if len( ground.Vertices ) != 3 { t.Errorf( "%s: ground %+v" , scenario , ground ) }
				for _ , vertex := range ground.Vertices {
					corners[ vertex ] = true
					if !state.Board.dry( vertex ) { t.Errorf( "%s: corner %d is no coast" , scenario , vertex ) }
				}
				for i := 0; i + 1 < len( ground.Vertices ); i++ {
					if len( state.Board.Edges[ state.Board.edgeBetween( ground.Vertices[ i ] , ground.Vertices[ i + 1 ] ) ].Hexes ) != 1 { t.Errorf( "%s: a side of ground %+v is not the frame's" , scenario , ground ) }
				}
				for _ , hex := range state.Board.Hexes {
					if hex.X == ground.X && hex.Y == ground.Y { t.Errorf( "%s: a hex under ground %+v" , scenario , ground ) }
				}
			}
			slices.Sort( numbers )
			if !slices.Equal( numbers , []int{ 4 , 5 , 6 , 8 , 9 , 10 } ) || len( corners ) != 18 { t.Errorf( "%s: grounds %v on %d corners" , scenario , numbers , len( corners ) ) }
			count := func( board Board ) ( lakes int , mountains int , twelves int ) {
				for _ , hex := range board.Hexes {
					if hex.Terrain == Lake { lakes++ }
					if hex.Terrain == Mountains { mountains++ }
					if hex.Number == 12 { twelves++ }
				}
				return
			}
			lakes , mountains , twelves := count( state.Board )
			_ , before , _ := count( plain.Board )
			if lakes != 1 || mountains != before - 1 || twelves != 0 { t.Errorf( "%s: %d lakes, %d mountains of %d, %d discs 12" , scenario , lakes , mountains , before , twelves ) }
		}
	}
}

func TestVoyageFishingClashes( t *testing.T ) {
	for _ , c := range []struct {
		seats   int
		options Options
		fine    bool
	}{
		{ 4 , Options{ Scenarios: []string{ ScenarioVoyage , ScenarioFishing } } , true } ,
		{ 5 , Options{ Scenarios: []string{ ScenarioVoyage , ScenarioFishing } } , false } ,
		{ 4 , Options{ Cities: true , Scenarios: []string{ ScenarioVoyage , ScenarioFishing } } , false } ,
		{ 2 , Options{ Duel: true , Scenarios: []string{ ScenarioVoyage , ScenarioFishing } } , false } ,
		{ 4 , Options{ Scenarios: []string{ ScenarioVoyage , ScenarioRivers } } , false } ,
		{ 4 , Options{ Scenarios: []string{ ScenarioVoyage , ScenarioTrains } } , false } ,
		{ 4 , Options{ Scenarios: []string{ ScenarioVoyage , ScenarioBarbarians } } , false } ,
		{ 4 , Options{ Scenarios: []string{ ScenarioVoyage , ScenarioCommerce } } , false } ,
		{ 4 , Options{ Scenarios: []string{ ScenarioLandHo , ScenarioVoyage } } , false } ,
	} {
		if ( Clash( c.options , c.seats ) == "" ) != c.fine { t.Errorf( "%+v with %d: %q" , c.options , c.seats , Clash( c.options , c.seats ) ) }
	}
}

// What fish buy: no bandit, ship or development card.
func TestVoyageFishingPrices( t *testing.T ) {
	for scenario , want := range map[ string ][]string{
		ScenarioLandHo:      { FishSteal , FishResource , FishRoad , FishSail } ,
		ScenarioPirateLairs: { FishPass , FishSteal , FishResource , FishRoad , FishSail } ,
	} {
		state , rng := voyageFishing( t , scenario , 3 )
		if kinds := state.fishKinds(); !slices.Equal( kinds , want ) { t.Errorf( "%s: %v" , scenario , kinds ) }
		state.Players[ 0 ].Fish = []int{ 3 , 3 , 3 }
		for _ , kind := range []string{ FishRobber , FishPirate , FishShip , FishCard } { refused( t , state , rng , 0 , Action{ Type: ActSpendFish , Fish: kind } ) }
		spot := state.roadSpots( 0 , -1 )[ 0 ]
		apply( t , state , rng , 0 , Action{ Type: ActSpendFish , Fish: FishRoad , Edge: spot } )
		if state.Board.Edges[ spot ].Owner != 0 { t.Error( "no road" ) }
	}
}

// Two fish: every ship passes the pirate free, for the turn.
func TestVoyageFishingPass( t *testing.T ) {
	state , rng := voyageFishing( t , ScenarioPirateLairs , 3 )
	openSea( state , -1 )
	state.Players[ 0 ].Fish = []int{ 2 }
	refused( t , state , rng , 0 , Action{ Type: ActSpendFish , Fish: FishPass } )
	tolls := func() ( count int ) {
		for _ , reach := range state.reaches( fleetOf( state , 0 )[ 0 ] ) {
			if reach.Tribute { count++ }
		}
		return
	}
	state.Explorers.Captain = 1
	for _ , hex := range state.pirateHexes( -1 ) {
		if state.Explorers.Pirate = hex; tolls() > 0 { break }
	}
	if tolls() == 0 { t.Fatal( "the pirate asks nothing" ) }
	apply( t , state , rng , 0 , Action{ Type: ActSpendFish , Fish: FishPass } )
	if tolls() != 0 { t.Errorf( "%d sides still cost gold" , tolls() ) }
	state.Players[ 0 ].Fish = []int{ 2 }
	refused( t , state , rng , 0 , Action{ Type: ActSpendFish , Fish: FishPass } )
	state.clearExplorers()
	if tolls() == 0 { t.Error( "the pass outlives the turn" ) }
}

// Seven fish: a second voyage for a ship that has moved, once a turn.
func TestVoyageFishingSail( t *testing.T ) {
	state , rng := voyageFishing( t , ScenarioLandHo , 2 )
	openSea( state , -1 )
	state.Players[ 0 ].Fish = []int{ 3 , 3 , 1 }
	ship := fleetOf( state , 0 )[ 0 ]
	refused( t , state , rng , 0 , Action{ Type: ActSpendFish , Fish: FishSail , Ship: ship.ID } )
	far := Reach{}
	for _ , reach := range state.reaches( ship ) {
		if reach.MP > far.MP { far = reach }
	}
	apply( t , state , rng , 0 , Action{ Type: ActSail , Ship: ship.ID , Edge: far.Edge } )
	if left := fleetOf( state , 0 )[ 0 ].left(); left != 0 { t.Fatalf( "%d movement points left" , left ) }
	if sails := state.legal( 0 ).FishSails; !slices.Equal( sails , []int{ ship.ID } ) { t.Errorf( "%v can go again" , sails ) }
	apply( t , state , rng , 0 , Action{ Type: ActSpendFish , Fish: FishSail , Ship: ship.ID } )
	if left := fleetOf( state , 0 )[ 0 ].left(); left != VesselMP { t.Errorf( "%d movement points" , left ) }
	apply( t , state , rng , 0 , Action{ Type: ActSail , Ship: ship.ID , Edge: ship.Edge } )
	state.Players[ 0 ].Fish = []int{ 3 , 3 , 1 }
	refused( t , state , rng , 0 , Action{ Type: ActSpendFish , Fish: FishSail , Ship: ship.ID } )
	refused( t , state , rng , 0 , Action{ Type: ActSpendFish , Fish: FishRoad , Edge: first( state.roadSpots( 0 , -1 ) ) } )
	state.clearExplorers()
	if len( state.again( 0 ) ) != 0 || fleetOf( state , 0 )[ 0 ].Again { t.Error( "the second voyage outlives the turn" ) }
}

// Fish are no resources: a roll that brings the roller fish alone still pays
// the gold.
func TestVoyageFishingGold( t *testing.T ) {
	state , _ := voyageFishing( t , ScenarioLandHo , 2 )
	// Nothing of the seat's lies beside a 10, so its settlement by this ground
	// brings fish alone.
	for i := range state.Board.Grounds { state.Board.Grounds[ i ].Number = 0 }
	ground := &state.Board.Grounds[ 0 ]
	ground.Number = 10
	corner := ground.Vertices[ 1 ]
	settle( state , 0 , corner , false )
	gold := state.Players[ 0 ].Gold
	rollUntil( t , state , func( dice [ 2 ]int , event string ) bool {
		sum := dice[ 0 ] + dice[ 1 ]
		if sum != ground.Number || sum == 7 { return false }
		for _ , hex := range state.beside( 0 ) {
			if state.Board.Hexes[ hex ].rolls( sum ) { return false }
		}
		return true
	} )
	player := state.Players[ 0 ]
	if len( player.Fish ) + boolCount( state.Fishing.Boot == 0 ) != 1 || player.Gold != gold + 1 || player.Hand.Total() != 0 { t.Errorf( "fish %v, %d gold from %d, hand %v" , player.Fish , player.Gold , gold , player.Hand ) }
}

func boolCount( is bool ) ( count int ) {
	if is { count = 1 }
	return
}

// Item b: the event deck gives its numbers and nothing else.
func TestVoyageEvents( t *testing.T ) {
	rng := newRng()
	state := New( rng , seatList( 4 ) , Options{ Scenarios: []string{ ScenarioVoyage } , Events: true } )
	if state.Events == nil || !state.Rules().Events { t.Fatal( "no event deck" ) }
	sums := map[ int ]int{}
	for i := 0; i < 31; i++ {
		card := state.drawEvent( rng )
		if ( card.Kind == EventRaid ) != ( card.Number == 7 ) || ( card.Kind != EventRaid && card.Kind != EventFair ) { t.Errorf( "card %+v" , card ) }
		sums[ card.Number ]++
	}
	if len( sums ) < 8 { t.Errorf( "numbers %v" , sums ) }
}

func TestVoyageFishingBotGames( t *testing.T ) {
	sails := atomic.Int64{}
	t.Cleanup( func() {
		if sails.Load() == 0 { t.Error( "no second voyage" ) }
	} )
	for _ , scenario := range voyages {
		for seats := 2; seats <= ScenarioSeats; seats++ {
			t.Run( fmt.Sprintf( "%s%d" , scenario , seats ) , func( t *testing.T ) {
				t.Parallel()
				counts := map[ string ]int{}
				for seed := uint64( 1 ); seed <= 12; seed++ {
					rng := rand.New( rand.NewPCG( seed , 925 ) )
					state := New( rng , seatList( seats ) , Options{ Scenarios: []string{ ScenarioFishing , scenario } , Events: seed % 3 == 0 } )
					tokens := len( fishTokensHeld( state ) )
					bots := make( []bool , seats )
					for i := range bots { bots[ i ] = true }
					for moves := 0; state.Phase != PhaseFinished; moves++ {
						if moves > arenaMoveLimit { t.Fatalf( "seed %d: no winner after %d turns" , seed , state.TurnNo ) }
						seat , action , ok := BotNext( state , bots )
						if !ok { t.Fatalf( "seed %d: nobody has a move in %s" , seed , state.Phase ) }
						if err := Apply( state , rng , seat , action ); err != nil { t.Fatalf( "seed %d turn %d: seat %d refused %+v: %v" , seed , state.TurnNo , seat , action , err ) }
						if action.Type == ActSpendFish { counts[ action.Fish ]++ }
						if held := len( fishTokensHeld( state ) ); held != tokens { t.Fatalf( "seed %d: %d tokens of %d" , seed , held , tokens ) }
						if err := explorersSound( state ); err != nil { t.Fatalf( "seed %d: %v" , seed , err ) }
					}
					if !state.wins( state.Winner ) { t.Errorf( "seed %d: winner %d has %d points" , seed , state.Winner , state.Points( state.Winner , true ) ) }
					counts[ "turns" ] += state.TurnNo
				}
				sails.Add( int64( counts[ FishSail ] ) )
				t.Logf( "12 games: %v" , counts )
			} )
		}
	}
}
