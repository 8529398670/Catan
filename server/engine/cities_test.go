package engine

import (
	rand "math/rand/v2"
	slices "slices"
	testing "testing"
)

// ---------------------------------------------------------------- helpers

// citiesGame is mainGame with Cities & Knights: seat 0 to act on an empty
// board, the barbarians at their start.
func citiesGame( n int ) ( state *State , rng *rand.Rand ) {
	rng = newRng()
	state = New( rng , seatList( n ) , CitiesOptions( n ) )
	state.First , state.Turn , state.Actor , state.TurnNo = 0 , 0 , 0 , 3
	state.Phase , state.Rolled = PhaseMain , true
	state.SetupIndex , state.SetupVertex = len( state.SetupOrder ) , -1
	return
}

// posts is count corners with nothing near one another.
func posts( t *testing.T , state *State , count int ) ( spots []int ) {
	t.Helper()
	for i := range state.Board.Vertices {
		if !state.Board.clearSpot( i ) || state.Board.Vertices[ i ].Owner >= 0 { continue }
		near := false
		for _ , spot := range spots {
			if edgeBetween( state , i , spot ) >= 0 { near = true }
			for _ , edge := range state.Board.Vertices[ i ].Edges {
				if edgeBetween( state , state.Board.Edges[ edge ].other( i ) , spot ) >= 0 { near = true }
			}
		}
		if !near { spots = append( spots , i ) }
		if len( spots ) == count { return }
	}
	t.Fatalf( "no %d corners apart" , count )
	return
}

func knight( state *State , seat int , vertex int , level int , active bool ) {
	state.Board.Vertices[ vertex ].Knight = &KnightPiece{ Seat: seat , Level: level , Active: active , Ready: active }
}

// holds gives seat a progress card from its deck.
func holds( t *testing.T , state *State , seat int , kinds ...string ) {
	t.Helper()
	for _ , kind := range kinds {
		deck := &state.Cities.Decks[ progressTrack( kind ) ]
		index := slices.Index( *deck , kind )
		if index < 0 { t.Fatalf( "no %s left" , kind ) }
		*deck = slices.Delete( *deck , index , index + 1 )
		state.Players[ seat ].Progress = append( state.Players[ seat ].Progress , kind )
	}
}

// deal gives seat cards from the bank.
func deal( state *State , seat int , cards Res ) {
	state.Players[ seat ].Hand = state.Players[ seat ].Hand.Plus( cards )
	state.Bank = state.Bank.Minus( cards )
}

// rollUntil rolls for the actor with the first seed whose roll is as wanted.
func rollUntil( t *testing.T , state *State , wanted func( dice [ 2 ]int , event string ) bool ) {
	t.Helper()
	state.Phase , state.Rolled = PhaseRoll , false
	for seed := uint64( 0 ); seed < 100000; seed++ {
		probe := rand.New( rand.NewPCG( seed , 5 ) )
		dice := [ 2 ]int{ probe.IntN( 6 ) + 1 , probe.IntN( 6 ) + 1 }
		if !wanted( dice , rollEvent( probe ) ) { continue }
		apply( t , state , rand.New( rand.NewPCG( seed , 5 ) ) , state.Actor , Action{ Type: ActRoll } )
		return
	}
	t.Fatal( "no seed rolls that" )
}

// landing rolls the last ship before an attack, and no 7.
func landing( t *testing.T , state *State ) {
	t.Helper()
	state.Cities.Ship = ShipTrack - 1
	rollUntil( t , state , func( dice [ 2 ]int , event string ) bool { return event == EventShip && dice[ 0 ] + dice[ 1 ] != 7 } )
}

func choose( t *testing.T , state *State , rng *rand.Rand , seat int , kind string , action Action ) {
	t.Helper()
	choice := state.choiceOf( seat )
	if choice == nil || choice.Kind != kind { t.Fatalf( "seat %d has choice %+v, want %s" , seat , choice , kind ) }
	action.Type , action.Choice = ActChoose , choice.ID
	apply( t , state , rng , seat , action )
}

func play( card string ) ( action Action ) { action = Action{ Type: ActPlayCard , Card: card }; return }

func hexOf( t *testing.T , state *State , terrain string ) ( hex int ) {
	t.Helper()
	hex = -1
	for i , h := range state.Board.Hexes {
		if h.Terrain == terrain && hex < 0 { hex = i }
	}
	if hex < 0 { t.Fatalf( "no %s on this board" , terrain ) }
	return
}

// ---------------------------------------------------------------- setup and production

func TestCitiesSetup( t *testing.T ) {
	rng := newRng()
	state := New( rng , seatList( 4 ) , Options{ Cities: true } )
	if state.Rules().WinPoints != CitiesWinPoints { t.Errorf( "plays to %d" , state.Rules().WinPoints ) }
	if state.Bank != ( Res{ 19 , 19 , 19 , 19 , 19 , 12 , 12 , 12 } ) { t.Errorf( "bank %v" , state.Bank ) }
	if len( state.Deck ) != 0 || state.Board.Robber != -1 { t.Errorf( "development deck %d, bandit on %d" , len( state.Deck ) , state.Board.Robber ) }
	for track , deck := range state.Cities.Decks {
		if len( deck ) != 18 { t.Errorf( "track %d has %d cards" , track , len( deck ) ) }
	}
	playSetup( t , state , rng )
	for i , player := range state.Players {
		if player.Cities != PiecesCities - 1 || player.Settlements != PiecesSettlements - 1 { t.Errorf( "seat %d has %d cities and %d settlements left" , i , player.Cities , player.Settlements ) }
		if state.Points( i , true ) != 3 { t.Errorf( "seat %d starts on %d points" , i , state.Points( i , true ) ) }
		if player.Hand.Total() > 3 || player.Hand[ Paper ] + player.Hand[ Cloth ] + player.Hand[ Coin ] > 0 { t.Errorf( "seat %d starts with %v" , i , player.Hand ) }
	}
	refused( t , state , rng , state.Actor , Action{ Type: ActBuyCard } )
	if large := New( newRng() , seatList( 6 ) , Options{ Cities: true } ); large.Bank[ Coin ] != 18 || large.Cities.Tokens != 8 { t.Errorf( "large: bank %v tokens %d" , large.Bank , large.Cities.Tokens ) }
	if sea := New( newRng() , seatList( 4 ) , Options{ Cities: true , Sea: SeaMaps[ 0 ] } ); sea.Cities != nil { t.Error( "a sea map took Cities & Knights" ) }
}

func TestCityYields( t *testing.T ) {
	state , _ := citiesGame( 3 )
	for terrain , want := range map[ string ]Res{
		Hills: { Brick: 2 } , Forest: { Wood: 1 , Paper: 1 } , Pasture: { Wool: 1 , Cloth: 1 } , Fields: { Grain: 2 } , Mountains: { Ore: 1 , Coin: 1 } , Desert: {} ,
	} {
		if got := state.hexYield( terrain , true ); got != want { t.Errorf( "a city on %s makes %v want %v" , terrain , got , want ) }
		if got := state.hexYield( terrain , false ); got.Total() != min( 1 , want.Total() ) || got[ Paper ] + got[ Cloth ] + got[ Coin ] > 0 { t.Errorf( "a settlement on %s makes %v" , terrain , got ) }
	}
	base , _ := mainGame( 3 )
	if got := base.hexYield( Forest , true ); got != ( Res{ Wood: 2 } ) { t.Errorf( "base game city makes %v" , got ) }
}

func TestScienceAbility( t *testing.T ) {
	state , rng := citiesGame( 3 )
	state.Players[ 0 ].Levels[ Science ] = 3
	state.Players[ 1 ].Levels[ Science ] = 2
	state.Players[ 2 ].Levels[ Science ] = 3
	// Seat 2 is paid by every number, seat 0 by none.
	for _ , spot := range posts( t , state , 10 ) { state.Board.Vertices[ spot ].Owner = 2 }
	paid := func( sum int ) ( yes bool ) {
		for _ , hex := range state.Board.Hexes {
			if hex.Number != sum { continue }
			for _ , vertex := range hex.Vertices { if state.Board.Vertices[ vertex ].Owner == 2 { yes = true } }
		}
		return
	}
	rollUntil( t , state , func( dice [ 2 ]int , event string ) bool { return event == EventShip && paid( dice[ 0 ] + dice[ 1 ] ) } )
	if state.choiceOf( 1 ) != nil || state.choiceOf( 2 ) != nil { t.Fatal( "the wrong seat was offered a resource" ) }
	id := state.choiceOf( 0 ).ID
	refused( t , state , rng , 0 , Action{ Type: ActChoose , Choice: id , Want: Res{ Paper: 1 } } )
	choose( t , state , rng , 0 , ChoiceScience , Action{ Want: Res{ Ore: 1 } } )
	if state.Players[ 0 ].Hand != ( Res{ Ore: 1 } ) || state.Phase != PhaseMain { t.Errorf( "hand %v phase %s" , state.Players[ 0 ].Hand , state.Phase ) }
	rollUntil( t , state , func( dice [ 2 ]int , event string ) bool { return event == EventShip && dice[ 0 ] + dice[ 1 ] == 7 } )
	if state.choiceOf( 0 ) != nil { t.Error( "a 7 paid the science ability" ) }
}

// ---------------------------------------------------------------- the 7, walls and trade

func TestWallsAndSeven( t *testing.T ) {
	state , rng := citiesGame( 3 )
	spots := posts( t , state , 5 )
	for _ , spot := range spots[ :4 ] { settle( state , 0 , spot , true ) }
	settle( state , 0 , spots[ 4 ] , false )
	deal( state , 0 , Res{ Brick: 8 } )
	refused( t , state , rng , 0 , Action{ Type: ActBuildWall , Vertex: spots[ 4 ] } )
	apply( t , state , rng , 0 , Action{ Type: ActBuildWall , Vertex: spots[ 0 ] } )
	refused( t , state , rng , 0 , Action{ Type: ActBuildWall , Vertex: spots[ 0 ] } )
	apply( t , state , rng , 0 , Action{ Type: ActBuildWall , Vertex: spots[ 1 ] } )
	apply( t , state , rng , 0 , Action{ Type: ActBuildWall , Vertex: spots[ 2 ] } )
	refused( t , state , rng , 0 , Action{ Type: ActBuildWall , Vertex: spots[ 3 ] } )
	if state.handLimit( 0 ) != 13 || state.Players[ 0 ].Hand[ Brick ] != 2 { t.Fatalf( "limit %d hand %v" , state.handLimit( 0 ) , state.Players[ 0 ].Hand ) }
	// 13 cards are safe behind three walls, 8 are not behind none; commodities
	// count, and before the first attack nobody moves the bandit.
	seven := func( dice [ 2 ]int , event string ) bool { return event == "trade" && dice[ 0 ] + dice[ 1 ] == 7 }
	deal( state , 0 , Res{ Wood: 5 , Paper: 6 } )
	deal( state , 1 , Res{ Wool: 4 , Coin: 4 } )
	rollUntil( t , state , seven )
	if state.Phase != PhaseDiscard || state.Players[ 0 ].Discard != 0 || state.Players[ 1 ].Discard != 4 { t.Fatalf( "phase %s discards %d %d" , state.Phase , state.Players[ 0 ].Discard , state.Players[ 1 ].Discard ) }
	apply( t , state , rng , 1 , Action{ Type: ActDiscard , Give: Res{ Coin: 4 } } )
	if state.Phase != PhaseMain || state.Board.Robber != -1 { t.Errorf( "phase %s, bandit on %d" , state.Phase , state.Board.Robber ) }
	state.Cities.Attacks = 1
	state.Board.Robber = hexOf( t , state , Desert )
	rollUntil( t , state , seven )
	if state.Phase != PhaseRobber { t.Errorf( "phase %s after the first attack" , state.Phase ) }
}

func TestCitiesRates( t *testing.T ) {
	state , rng := citiesGame( 3 )
	if got := state.Rates( 0 ); got != ( Res{ 4 , 4 , 4 , 4 , 4 , 4 , 4 , 4 } ) { t.Errorf( "rates %v" , got ) }
	state.Players[ 0 ].Levels[ Trading ] = 3
	state.Cities.Trader , state.Cities.Merchant = 0 , hexOf( t , state , Pasture )
	state.Cities.Fleet = []int{ Ore }
	if got := state.Rates( 0 ); got != ( Res{ 4 , 4 , 2 , 4 , 2 , 2 , 2 , 2 } ) { t.Errorf( "rates %v" , got ) }
	if got := state.Rates( 1 ); got != ( Res{ 4 , 4 , 4 , 4 , 4 , 4 , 4 , 4 } ) { t.Errorf( "a rival's rates %v" , got ) }
	deal( state , 0 , Res{ Coin: 2 } )
	apply( t , state , rng , 0 , Action{ Type: ActBankTrade , Give: Res{ Coin: 2 } , Want: Res{ Cloth: 1 } } )
	if state.Players[ 0 ].Hand != ( Res{ Cloth: 1 } ) { t.Errorf( "hand %v" , state.Players[ 0 ].Hand ) }
}

// ---------------------------------------------------------------- improvements

func TestImprovements( t *testing.T ) {
	state , rng := citiesGame( 3 )
	deal( state , 0 , Res{ Paper: 10 , Cloth: 3 } )
	refused( t , state , rng , 0 , Action{ Type: ActImprove , Track: "science" } )
	spots := posts( t , state , 4 )
	settle( state , 0 , spots[ 0 ] , true )
	refused( t , state , rng , 0 , Action{ Type: ActImprove , Track: "music" } )
	refused( t , state , rng , 0 , Action{ Type: ActImprove , Track: "politics" } )
	for level := 1; level <= 4; level++ { apply( t , state , rng , 0 , Action{ Type: ActImprove , Track: "science" } ) }
	if state.Players[ 0 ].Hand != ( Res{ Cloth: 3 } ) || state.metropolis( Science ) != spots[ 0 ] { t.Fatalf( "hand %v metropolis %d" , state.Players[ 0 ].Hand , state.metropolis( Science ) ) }
	if state.Points( 0 , true ) != 4 { t.Errorf( "%d points with a metropolis" , state.Points( 0 , true ) ) }

	// Past level 3 takes a city without a metropolis.
	state.Players[ 0 ].Levels[ Trading ] = 3
	deal( state , 0 , Res{ Cloth: 5 } )
	refused( t , state , rng , 0 , Action{ Type: ActImprove , Track: "trade" } )

	// A second player at level 4 gains nothing, at level 5 takes it for good,
	// and chooses the city for it.
	settle( state , 1 , spots[ 1 ] , true )
	settle( state , 1 , spots[ 2 ] , true )
	state.Players[ 1 ].Levels[ Science ] = 3
	state.Turn , state.Actor = 1 , 1
	deal( state , 1 , Res{ Paper: 9 } )
	apply( t , state , rng , 1 , Action{ Type: ActImprove , Track: "science" } )
	if state.holder( Science ) != 0 { t.Fatal( "level 4 took a metropolis" ) }
	apply( t , state , rng , 1 , Action{ Type: ActImprove , Track: "science" } )
	choose( t , state , rng , 1 , ChoiceMetropolis , Action{ Vertex: spots[ 2 ] } )
	if state.metropolis( Science ) != spots[ 2 ] || state.Points( 0 , true ) != 2 { t.Errorf( "metropolis %d, %d points left" , state.metropolis( Science ) , state.Points( 0 , true ) ) }
	refused( t , state , rng , 1 , Action{ Type: ActImprove , Track: "science" } )
	state.Turn , state.Actor = 0 , 0
	deal( state , 0 , Res{ Paper: 3 } )
	state.Players[ 0 ].Hand[ Paper ] = 5
	apply( t , state , rng , 0 , Action{ Type: ActImprove , Track: "science" } )
	if state.holder( Science ) != 1 { t.Error( "a finished track lost its metropolis" ) }
}

// ---------------------------------------------------------------- knights

func TestKnights( t *testing.T ) {
	state , rng := citiesGame( 3 )
	path := findPath( state , 4 , nil , nil )
	roadAlong( state , 0 , path )
	deal( state , 0 , Res{ Wool: 7 , Ore: 7 , Grain: 4 } )
	for i := range state.Board.Vertices {
		if !has( path , i ) {
			refused( t , state , rng , 0 , Action{ Type: ActRecruitKnight , Vertex: i } )
			break
		}
	}
	apply( t , state , rng , 0 , Action{ Type: ActRecruitKnight , Vertex: path[ 0 ] } )
	refused( t , state , rng , 0 , Action{ Type: ActRecruitKnight , Vertex: path[ 0 ] } )
	apply( t , state , rng , 0 , Action{ Type: ActActivateKnight , Vertex: path[ 0 ] } )
	refused( t , state , rng , 0 , Action{ Type: ActActivateKnight , Vertex: path[ 0 ] } )
	refused( t , state , rng , 0 , Action{ Type: ActMoveKnight , From: path[ 0 ] , Vertex: path[ 2 ] } )
	apply( t , state , rng , 0 , Action{ Type: ActRecruitKnight , Vertex: path[ 1 ] } )
	refused( t , state , rng , 0 , Action{ Type: ActRecruitKnight , Vertex: path[ 2 ] } )
	apply( t , state , rng , 0 , Action{ Type: ActPromoteKnight , Vertex: path[ 0 ] } )
	refused( t , state , rng , 0 , Action{ Type: ActPromoteKnight , Vertex: path[ 0 ] } )
	if piece := state.Board.Vertices[ path[ 0 ] ].Knight; piece.Level != 2 || !piece.Active { t.Errorf( "promoted into %+v" , piece ) }

	// Next turn it may act, past its owner's own knight, and then not again.
	state.beginActions()
	refused( t , state , rng , 0 , Action{ Type: ActPromoteKnight , Vertex: path[ 0 ] } )
	state.Players[ 0 ].Levels[ Politics ] = 3
	apply( t , state , rng , 0 , Action{ Type: ActPromoteKnight , Vertex: path[ 0 ] } )
	apply( t , state , rng , 0 , Action{ Type: ActMoveKnight , From: path[ 0 ] , Vertex: path[ 4 ] } )
	if piece := state.Board.Vertices[ path[ 4 ] ].Knight; piece == nil || piece.Active || piece.Level != 3 || state.Board.Vertices[ path[ 0 ] ].Knight != nil { t.Fatalf( "moved into %+v" , piece ) }
	apply( t , state , rng , 0 , Action{ Type: ActActivateKnight , Vertex: path[ 4 ] } )
	refused( t , state , rng , 0 , Action{ Type: ActMoveKnight , From: path[ 4 ] , Vertex: path[ 3 ] } )
	deal( state , 0 , Res{ Wood: 1 , Brick: 1 } )
	if has( state.settlementSpots( 0 , false ) , path[ 4 ] ) { t.Error( "a settlement may go on a knight" ) }
}

func TestDisplacedKnights( t *testing.T ) {
	state , rng := citiesGame( 3 )
	path := findPath( state , 4 , nil , func( path []int ) bool { return len( state.Board.Vertices[ path[ 2 ] ].Edges ) == 3 } )
	roadAlong( state , 0 , path[ :3 ] )
	roadAlong( state , 1 , path[ 2: ] )
	knight( state , 0 , path[ 0 ] , 1 , true )
	knight( state , 1 , path[ 2 ] , 1 , true )
	refused( t , state , rng , 0 , Action{ Type: ActMoveKnight , From: path[ 0 ] , Vertex: path[ 2 ] } )
	knight( state , 0 , path[ 0 ] , 2 , true )
	// Its route leaves two corners to run to: the owner picks, and it stays awake.
	apply( t , state , rng , 0 , Action{ Type: ActMoveKnight , From: path[ 0 ] , Vertex: path[ 2 ] } )
	refused( t , state , rng , 0 , Action{ Type: ActEndTurn } )
	choose( t , state , rng , 1 , ChoiceRetreat , Action{ Vertex: path[ 4 ] } )
	if piece := state.Board.Vertices[ path[ 4 ] ].Knight; piece == nil || piece.Seat != 1 || !piece.Active { t.Fatalf( "ran to %+v" , piece ) }
	if state.Board.Vertices[ path[ 2 ] ].Knight.Seat != 0 || state.Phase != PhaseMain { t.Errorf( "phase %s" , state.Phase ) }
	// With nowhere to go it is lost.
	knight( state , 2 , path[ 1 ] , 1 , false )
	holds( t , state , 0 , Intrigue )
	intrigue := play( Intrigue )
	intrigue.Vertex = path[ 1 ]
	apply( t , state , rng , 0 , intrigue )
	if state.Board.Vertices[ path[ 1 ] ].Knight != nil || state.knightsLeft( 2 , 1 ) != PiecesKnights { t.Error( "a knight with no road stayed" ) }
}

func TestKnightsCutRoutes( t *testing.T ) {
	state , _ := citiesGame( 3 )
	path := findPath( state , 6 , nil , nil )
	roadAlong( state , 0 , path )
	state.updateLongestRoad()
	if state.LongestRoad != 0 { t.Fatal( "six roads do not hold the longest" ) }
	state.placeKnight( path[ 1 ] , KnightPiece{ Seat: 0 , Level: 1 } )
	if state.LongestRoad != 0 { t.Error( "a player's own knight cut the route" ) }
	state.placeKnight( path[ 3 ] , KnightPiece{ Seat: 1 , Level: 1 } )
	if state.LongestRoad == 0 { t.Error( "a rival's knight did not cut the route" ) }
	for _ , edge := range state.Board.Vertices[ path[ 3 ] ].Edges {
		next := state.Board.Edges[ edge ].other( path[ 3 ] )
		if has( path , next ) { continue }
		if has( state.roadSpots( 0 , -1 ) , edge ) && len( state.Board.Vertices[ next ].Edges ) > 0 && !state.onRoute( 0 , next ) { t.Error( "a road may pass a rival's knight" ) }
	}
}

func TestChaseRobber( t *testing.T ) {
	state , rng := citiesGame( 3 )
	hex := hexOf( t , state , Fields )
	vertex := state.Board.Hexes[ hex ].Vertices[ 0 ]
	knight( state , 0 , vertex , 1 , true )
	refused( t , state , rng , 0 , Action{ Type: ActChaseRobber , Vertex: vertex } )
	state.Cities.Attacks , state.Board.Robber = 1 , hex
	apply( t , state , rng , 0 , Action{ Type: ActChaseRobber , Vertex: vertex } )
	refused( t , state , rng , 0 , Action{ Type: ActMoveRobber , Hex: hex } )
	apply( t , state , rng , 0 , Action{ Type: ActMoveRobber , Hex: calmHex( state ) } )
	if state.Phase != PhaseMain || state.Board.Vertices[ vertex ].Knight.Active { t.Errorf( "phase %s knight %+v" , state.Phase , state.Board.Vertices[ vertex ].Knight ) }
}

// ---------------------------------------------------------------- the barbarians

func TestBarbariansPillage( t *testing.T ) {
	state , rng := citiesGame( 4 )
	spots := posts( t , state , 8 )
	// Seat 0 defends, seat 1 has only a metropolis, seats 2 and 3 gave nothing.
	settle( state , 0 , spots[ 0 ] , true )
	settle( state , 1 , spots[ 1 ] , true )
	state.Board.Vertices[ spots[ 1 ] ].Metropolis = "trade"
	settle( state , 2 , spots[ 2 ] , true )
	state.Board.Vertices[ spots[ 2 ] ].Wall = true
	settle( state , 3 , spots[ 3 ] , true )
	settle( state , 3 , spots[ 4 ] , true )
	knight( state , 0 , spots[ 5 ] , 3 , true )
	knight( state , 2 , spots[ 6 ] , 2 , false )
	landing( t , state )
	choose( t , state , rng , 3 , ChoicePillage , Action{ Vertex: spots[ 4 ] } )
	board := state.Board.Vertices
	if !board[ spots[ 0 ] ].City || !board[ spots[ 1 ] ].City || board[ spots[ 2 ] ].City || board[ spots[ 2 ] ].Wall || !board[ spots[ 3 ] ].City || board[ spots[ 4 ] ].City { t.Error( "the wrong cities fell" ) }
	if state.Cities.Ship != 0 || state.Cities.Attacks != 1 || board[ spots[ 5 ] ].Knight.Active { t.Errorf( "ship %d attacks %d knight %+v" , state.Cities.Ship , state.Cities.Attacks , board[ spots[ 5 ] ].Knight ) }
	if state.Board.Robber < 0 || state.Board.Hexes[ state.Board.Robber ].Terrain != Desert { t.Errorf( "the bandit landed on %d" , state.Board.Robber ) }
	if state.Phase != PhaseMain { t.Errorf( "phase %s" , state.Phase ) }
}

func TestBarbariansBeaten( t *testing.T ) {
	state , rng := citiesGame( 4 )
	spots := posts( t , state , 4 )
	settle( state , 0 , spots[ 0 ] , true )
	settle( state , 1 , spots[ 1 ] , true )
	knight( state , 2 , spots[ 2 ] , 2 , true )
	landing( t , state )
	if state.Players[ 2 ].Tokens != 1 || state.Points( 2 , true ) != 1 || state.Cities.Tokens != 5 { t.Fatalf( "defender tokens %d, points %d" , state.Players[ 2 ].Tokens , state.Points( 2 , true ) ) }
	// Strongest together: a card each of their own choosing.
	knight( state , 2 , spots[ 2 ] , 1 , true )
	knight( state , 3 , spots[ 3 ] , 1 , true )
	state.Cities.Decks[ Politics ] = append( []string{ Constitution } , slices.DeleteFunc( state.Cities.Decks[ Politics ] , func( kind string ) bool { return kind == Constitution } )... )
	landing( t , state )
	choose( t , state , rng , 3 , ChoiceDraw , Action{ Track: "politics" } )
	choose( t , state , rng , 2 , ChoiceDraw , Action{ Track: "science" } )
	if len( state.Players[ 3 ].Honors ) != 1 || state.Points( 3 , true ) != 1 || len( state.Players[ 2 ].Progress ) + len( state.Players[ 2 ].Honors ) != 1 { t.Errorf( "honors %v, progress %v" , state.Players[ 3 ].Honors , state.Players[ 2 ].Progress ) }
	if state.Cities.Tokens != 5 { t.Error( "a tie paid a token" ) }
}

func TestPillageWithoutSettlements( t *testing.T ) {
	state , rng := citiesGame( 3 )
	spots := posts( t , state , 7 )
	settle( state , 0 , spots[ 0 ] , true )
	for _ , spot := range spots[ 1:6 ] { settle( state , 0 , spot , false ) }
	landing( t , state )
	corner := state.Board.Vertices[ spots[ 0 ] ]
	if corner.City || !corner.Ruined || state.Players[ 0 ].Cities != PiecesCities - 1 || state.Players[ 0 ].Settlements != 0 { t.Fatalf( "corner %+v, stock %d and %d" , corner , state.Players[ 0 ].Cities , state.Players[ 0 ].Settlements ) }
	// It comes back before any other settlement goes up.
	deal( state , 0 , Res{ Grain: 4 , Ore: 6 } )
	refused( t , state , rng , 0 , Action{ Type: ActBuildCity , Vertex: spots[ 1 ] } )
	apply( t , state , rng , 0 , Action{ Type: ActBuildCity , Vertex: spots[ 0 ] } )
	if state.Players[ 0 ].Cities != PiecesCities - 1 { t.Errorf( "%d cities left" , state.Players[ 0 ].Cities ) }
	apply( t , state , rng , 0 , Action{ Type: ActBuildCity , Vertex: spots[ 1 ] } )
}

func TestTwoDeserts( t *testing.T ) {
	state , rng := citiesGame( 5 )
	landing( t , state )
	if state.Board.Robber != -1 { t.Fatal( "the bandit landed before anyone chose" ) }
	desert := state.choiceOf( 0 ).Spots[ 1 ]
	choose( t , state , rng , 0 , ChoiceDesert , Action{ Hex: desert } )
	if state.Board.Robber != desert { t.Errorf( "bandit on %d" , state.Board.Robber ) }
}

// ---------------------------------------------------------------- progress cards

func TestDrawingProgress( t *testing.T ) {
	state , rng := citiesGame( 4 )
	state.Players[ 0 ].Levels[ Science ] = 1
	state.Players[ 1 ].Levels[ Science ] = 2
	state.Players[ 2 ].Levels[ Trading ] = 5
	holds( t , state , 1 , Mining , Mining , Wedding , Treason )
	holds( t , state , 0 , Crane )
	state.Cities.Decks[ Science ] = append( []string{ Irrigation } , slices.DeleteFunc( state.Cities.Decks[ Science ] , func( kind string ) bool { return kind == Printing } )... )
	// A red 3 is in range at level 2, not at level 1.
	rollUntil( t , state , func( dice [ 2 ]int , event string ) bool { return event == "science" && dice[ 0 ] == 3 && dice[ 1 ] != 4 } )
	if len( state.Players[ 0 ].Progress ) != 1 || len( state.Players[ 1 ].Progress ) != 5 || len( state.Players[ 2 ].Progress ) != 0 { t.Fatalf( "hands %v %v %v" , state.Players[ 0 ].Progress , state.Players[ 1 ].Progress , state.Players[ 2 ].Progress ) }
	if state.ViewFor( 0 ).Players[ 1 ].Progress != nil || state.ViewFor( 0 ).Players[ 1 ].ProgressCount != 5 { t.Error( "a rival sees the cards" ) }
	choose( t , state , rng , 1 , ChoiceProgress , Action{ Card: Treason } )
	if len( state.Players[ 1 ].Progress ) != 4 || state.Phase != PhaseMain { t.Errorf( "hand %v phase %s" , state.Players[ 1 ].Progress , state.Phase ) }
	if deck := state.Cities.Decks[ Politics ]; deck[ len( deck ) - 1 ] != Treason { t.Error( "the card did not go under its deck" ) }

	// The player whose turn it is has until the end of it.
	holds( t , state , 0 , Wedding , Smithing , Smithing , Medicine )
	apply( t , state , rng , 0 , Action{ Type: ActEndTurn } )
	choose( t , state , rng , 0 , ChoiceProgress , Action{ Card: Crane } )
	if state.Turn != 1 || state.Phase != PhaseRoll || len( state.Players[ 0 ].Progress ) != 4 { t.Errorf( "turn %d phase %s hand %v" , state.Turn , state.Phase , state.Players[ 0 ].Progress ) }
}

func TestAlchemy( t *testing.T ) {
	state , rng := citiesGame( 3 )
	holds( t , state , 0 , Alchemy )
	action := play( Alchemy )
	action.Dice = [ 2 ]int{ 2 , 6 }
	refused( t , state , rng , 0 , action )
	state.Phase , state.Rolled = PhaseRoll , false
	bad := action
	bad.Dice[ 1 ] = 7
	refused( t , state , rng , 0 , bad )
	apply( t , state , rng , 0 , action )
	apply( t , state , rng , 0 , Action{ Type: ActRoll } )
	if state.Dice != action.Dice { t.Errorf( "rolled %v" , state.Dice ) }
}

func TestScienceCards( t *testing.T ) {
	state , rng := citiesGame( 3 )
	hills , mountains := hexOf( t , state , Fields ) , hexOf( t , state , Mountains )
	a , b := state.Board.Hexes[ hills ].Vertices[ 0 ] , state.Board.Hexes[ mountains ].Vertices[ 0 ]
	settle( state , 0 , a , true )
	if b != a { settle( state , 0 , b , false ) }
	holds( t , state , 0 , Crane , Engineering , Irrigation , Mining , Medicine , Smithing , RoadBuilding , Invention )
	apply( t , state , rng , 0 , play( Crane ) )
	apply( t , state , rng , 0 , Action{ Type: ActImprove , Track: "politics" } )
	if state.level( 0 , Politics ) != 1 || state.Cities.Cranes != 0 { t.Error( "a crane did not pay for level 1" ) }
	refused( t , state , rng , 0 , Action{ Type: ActImprove , Track: "politics" } )
	wall := play( Engineering )
	wall.Vertex = a
	apply( t , state , rng , 0 , wall )
	if !state.Board.Vertices[ a ].Wall { t.Error( "no wall" ) }
	fields , peaks := 0 , 0
	for _ , hex := range state.beside( 0 ) {
		if state.Board.Hexes[ hex ].Terrain == Fields { fields++ }
		if state.Board.Hexes[ hex ].Terrain == Mountains { peaks++ }
	}
	apply( t , state , rng , 0 , play( Irrigation ) )
	apply( t , state , rng , 0 , play( Mining ) )
	if hand := state.Players[ 0 ].Hand; hand != ( Res{ Grain: 2 * fields , Ore: 2 * peaks } ) { t.Errorf( "harvest %v from %d fields and %d mountains" , hand , fields , peaks ) }
	if b != a {
		doctor := play( Medicine )
		doctor.Vertex = b
		before := state.Players[ 0 ].Hand
		apply( t , state , rng , 0 , doctor )
		if !state.Board.Vertices[ b ].City || state.Players[ 0 ].Hand != before.Minus( CostMedicine ) { t.Error( "medicine built no city at its price" ) }
	}
	refused( t , state , rng , 0 , play( Smithing ) )
	posts := posts( t , state , 3 )
	for _ , spot := range posts { knight( state , 0 , spot , 1 , false ) }
	state.Board.Vertices[ posts[ 2 ] ].Knight = nil
	apply( t , state , rng , 0 , play( Smithing ) )
	apply( t , state , rng , 0 , Action{ Type: ActPromoteKnight , Vertex: posts[ 0 ] } )
	refused( t , state , rng , 0 , Action{ Type: ActPromoteKnight , Vertex: posts[ 0 ] } )
	apply( t , state , rng , 0 , Action{ Type: ActPromoteKnight , Vertex: posts[ 1 ] } )
	if state.Cities.Promotions != 0 { t.Errorf( "%d promotions left" , state.Cities.Promotions ) }
	apply( t , state , rng , 0 , play( RoadBuilding ) )
	for i := 0; i < 2; i++ { apply( t , state , rng , 0 , Action{ Type: ActBuildRoad , Edge: state.roadSpots( 0 , -1 )[ 0 ] } ) }
	if state.Phase != PhaseMain || state.Players[ 0 ].Roads != PiecesRoads - 2 { t.Errorf( "phase %s roads %d" , state.Phase , state.Players[ 0 ].Roads ) }
	spots := state.swappable()
	swap := play( Invention )
	swap.Hex , swap.Hex2 = spots[ 0 ] , spots[ 0 ]
	refused( t , state , rng , 0 , swap )
	swap.Hex2 = spots[ len( spots ) - 1 ]
	one , two := state.Board.Hexes[ swap.Hex ].Number , state.Board.Hexes[ swap.Hex2 ].Number
	apply( t , state , rng , 0 , swap )
	if state.Board.Hexes[ swap.Hex ].Number != two || state.Board.Hexes[ swap.Hex2 ].Number != one { t.Error( "the numbers stayed" ) }
	for i , hex := range state.Board.Hexes {
		if has( []int{ 0 , 2 , 6 , 8 , 12 } , hex.Number ) && has( spots , i ) && i != swap.Hex && i != swap.Hex2 { t.Errorf( "a %d may be swapped" , hex.Number ) }
	}
}

func TestTradeCards( t *testing.T ) {
	state , rng := citiesGame( 3 )
	spots := posts( t , state , 2 )
	settle( state , 0 , spots[ 0 ] , false )
	settle( state , 1 , spots[ 1 ] , true )
	holds( t , state , 0 , CommercialHarbor , GuildDues , Merchant , MerchantFleet , ResourceMonopoly , TradeMonopoly )
	deal( state , 0 , Res{ Wood: 2 } )
	deal( state , 1 , Res{ Ore: 3 , Coin: 1 , Cloth: 2 } )
	deal( state , 2 , Res{ Ore: 1 , Grain: 1 } )

	monopoly := play( ResourceMonopoly )
	monopoly.Resource = "cloth"
	refused( t , state , rng , 0 , monopoly )
	monopoly.Resource = "ore"
	apply( t , state , rng , 0 , monopoly )
	if state.Players[ 0 ].Hand[ Ore ] != 3 || state.Players[ 1 ].Hand[ Ore ] != 1 || state.Players[ 2 ].Hand[ Ore ] != 0 { t.Errorf( "ore %d %d %d" , state.Players[ 0 ].Hand[ Ore ] , state.Players[ 1 ].Hand[ Ore ] , state.Players[ 2 ].Hand[ Ore ] ) }
	trade := play( TradeMonopoly )
	trade.Resource = "cloth"
	apply( t , state , rng , 0 , trade )
	if state.Players[ 0 ].Hand[ Cloth ] != 1 || state.Players[ 1 ].Hand[ Cloth ] != 1 { t.Errorf( "cloth %d and %d" , state.Players[ 0 ].Hand[ Cloth ] , state.Players[ 1 ].Hand[ Cloth ] ) }

	// One offer each: seat 1 chooses its commodity, seat 2 has none to give.
	offer := func( target int ) Action { return Action{ Type: ActOfferHarbor , Target: target , Resource: "wood" } }
	refused( t , state , rng , 0 , offer( 1 ) )
	apply( t , state , rng , 0 , play( CommercialHarbor ) )
	apply( t , state , rng , 0 , offer( 1 ) )
	choose( t , state , rng , 1 , ChoiceHarbor , Action{ Resource: "coin" } )
	refused( t , state , rng , 0 , offer( 1 ) )
	apply( t , state , rng , 0 , offer( 2 ) )
	if state.Players[ 0 ].Hand != ( Res{ Wood: 1 , Ore: 3 , Cloth: 1 , Coin: 1 } ) || state.Players[ 1 ].Hand[ Wood ] != 1 { t.Errorf( "after the harbor %v" , state.Players[ 0 ].Hand ) }

	fleet := play( MerchantFleet )
	fleet.Resource = "ore"
	apply( t , state , rng , 0 , fleet )
	apply( t , state , rng , 0 , Action{ Type: ActBankTrade , Give: Res{ Ore: 2 } , Want: Res{ Paper: 1 } } )

	// Dues come from somebody ahead, whose hand is shown.
	dues := play( GuildDues )
	dues.Target = 2
	refused( t , state , rng , 0 , dues )
	dues.Target = 1
	apply( t , state , rng , 0 , dues )
	if seen := state.ViewFor( 0 ).Legal.Knights.SeenHand; seen == nil || *seen != state.Players[ 1 ].Hand { t.Errorf( "seen %v" , seen ) }
	choose( t , state , rng , 0 , ChoiceDues , Action{ Want: Res{ Ore: 1 , Wood: 1 } } )
	if state.Players[ 1 ].Hand != ( Res{ Cloth: 1 } ) { t.Errorf( "left with %v" , state.Players[ 1 ].Hand ) }

	merchant := play( Merchant )
	merchant.Hex = state.Board.Vertices[ spots[ 0 ] ].Hexes[ 0 ]
	apply( t , state , rng , 0 , merchant )
	if state.Cities.Trader != 0 || state.Points( 0 , true ) != 2 { t.Errorf( "trader %d, %d points" , state.Cities.Trader , state.Points( 0 , true ) ) }
	apply( t , state , rng , 0 , Action{ Type: ActEndTurn } )
	if len( state.Cities.Fleet ) != 0 || state.Cities.Offers != nil || state.Cities.Trader != 0 { t.Error( "the wrong things ended with the turn" ) }
}

func TestPoliticsCards( t *testing.T ) {
	state , rng := citiesGame( 3 )
	spots := posts( t , state , 4 )
	settle( state , 0 , spots[ 0 ] , false )
	settle( state , 1 , spots[ 1 ] , true )
	settle( state , 2 , spots[ 2 ] , false )
	deal( state , 1 , Res{ Wood: 3 , Coin: 2 } )
	deal( state , 2 , Res{ Wool: 3 } )
	holds( t , state , 0 , Wedding , Sabotage , Espionage , Taxation , Encouragement , Treason , Diplomacy )
	holds( t , state , 1 , Mining , Merchant )

	// Only those ahead bring gifts.
	apply( t , state , rng , 0 , play( Wedding ) )
	if state.choiceOf( 2 ) != nil { t.Error( "a player level on points brings a gift" ) }
	choose( t , state , rng , 1 , ChoiceGift , Action{ Give: Res{ Coin: 2 } } )
	if state.Players[ 0 ].Hand != ( Res{ Coin: 2 } ) { t.Errorf( "gifts %v" , state.Players[ 0 ].Hand ) }

	// Those level are sabotaged too, half rounded down.
	apply( t , state , rng , 0 , play( Sabotage ) )
	if state.Players[ 1 ].Discard != 1 || state.Players[ 2 ].Discard != 1 || state.Players[ 0 ].Discard != 0 { t.Errorf( "discards %d %d %d" , state.Players[ 0 ].Discard , state.Players[ 1 ].Discard , state.Players[ 2 ].Discard ) }
	apply( t , state , rng , 1 , Action{ Type: ActDiscard , Give: Res{ Wood: 1 } } )
	apply( t , state , rng , 2 , Action{ Type: ActDiscard , Give: Res{ Wool: 1 } } )
	if state.Phase != PhaseMain { t.Fatalf( "phase %s" , state.Phase ) }

	spy := play( Espionage )
	spy.Target = 2
	refused( t , state , rng , 0 , spy )
	spy.Target = 1
	apply( t , state , rng , 0 , spy )
	if seen := state.ViewFor( 0 ).Legal.Knights.SeenCards; len( seen ) != 2 { t.Errorf( "seen %v" , seen ) }
	choose( t , state , rng , 0 , ChoiceSpy , Action{ Card: Mining } )
	if !contains( state.Players[ 0 ].Progress , Mining ) || len( state.Players[ 1 ].Progress ) != 1 { t.Error( "the card did not change hands" ) }

	tax := play( Taxation )
	tax.Hex = state.Board.Vertices[ spots[ 1 ] ].Hexes[ 0 ]
	refused( t , state , rng , 0 , tax )
	state.Cities.Attacks , state.Board.Robber = 1 , hexOf( t , state , Desert )
	if tax.Hex == state.Board.Robber { state.Board.Robber = calmHex( state ) }
	before := state.Players[ 1 ].Hand.Total()
	apply( t , state , rng , 0 , tax )
	if state.Board.Robber != tax.Hex || state.Players[ 1 ].Hand.Total() != before - 1 { t.Error( "no tax was paid" ) }

	// Treason: the target picks, the traitor is no stronger and as awake.
	path := findPath( state , 2 , map[ int ]bool{ spots[ 0 ]: true , spots[ 1 ]: true , spots[ 2 ]: true } , nil )
	roadAlong( state , 0 , path )
	far := posts( t , state , 2 )
	knight( state , 1 , far[ 0 ] , 3 , true )
	knight( state , 1 , far[ 1 ] , 1 , false )
	treason := play( Treason )
	treason.Target = 1
	apply( t , state , rng , 0 , treason )
	choose( t , state , rng , 1 , ChoiceDesertion , Action{ Vertex: far[ 0 ] } )
	spot := state.choiceOf( 0 ).Spots[ 0 ]
	choose( t , state , rng , 0 , ChoiceTurncoat , Action{ Vertex: spot } )
	if piece := state.Board.Vertices[ spot ].Knight; piece == nil || piece.Seat != 0 || piece.Level != 3 || !piece.Active || piece.Ready { t.Errorf( "the turncoat is %+v" , piece ) }

	state.Board.Vertices[ spot ].Knight.Active = false
	apply( t , state , rng , 0 , play( Encouragement ) )
	if piece := state.Board.Vertices[ spot ].Knight; !piece.Active || piece.Ready { t.Errorf( "encouraged into %+v" , piece ) }
}

func TestDiplomacy( t *testing.T ) {
	state , rng := citiesGame( 3 )
	path := findPath( state , 4 , nil , nil )
	roadAlong( state , 1 , path )
	settle( state , 1 , path[ 0 ] , false )
	edge := func( i int ) int { return edgeBetween( state , path[ i ] , path[ i + 1 ] ) }
	if open := state.openRoads(); !slices.Equal( open , []int{ edge( 3 ) } ) { t.Fatalf( "open roads %v, want %d" , open , edge( 3 ) ) }
	knight( state , 1 , path[ 4 ] , 1 , false )
	if open := state.openRoads(); len( open ) != 0 { t.Errorf( "a knight does not close its road: %v" , open ) }
	state.Board.Vertices[ path[ 4 ] ].Knight = nil
	holds( t , state , 0 , Diplomacy )
	remove := play( Diplomacy )
	remove.Edge = edge( 1 )
	refused( t , state , rng , 0 , remove )
	remove.Edge = edge( 3 )
	apply( t , state , rng , 0 , remove )
	if state.Board.Edges[ edge( 3 ) ].Owner != -1 || state.Players[ 1 ].Roads != PiecesRoads - 3 || state.Phase != PhaseMain { t.Error( "the road stayed" ) }
	// One's own comes back as a free road.
	state.Turn , state.Actor = 1 , 1
	holds( t , state , 1 , Diplomacy )
	remove.Edge = edge( 2 )
	apply( t , state , rng , 1 , remove )
	if state.Phase != PhaseRoadBuilding || state.FreeRoads != 1 { t.Fatalf( "phase %s, %d free roads" , state.Phase , state.FreeRoads ) }
	apply( t , state , rng , 1 , Action{ Type: ActBuildRoad , Edge: state.roadSpots( 1 , -1 )[ 0 ] } )
	if state.Phase != PhaseMain { t.Errorf( "phase %s" , state.Phase ) }
}

// ---------------------------------------------------------------- winning and the admin

func TestCitiesWin( t *testing.T ) {
	state , rng := citiesGame( 3 )
	spots := posts( t , state , 3 )
	settle( state , 0 , spots[ 0 ] , false )
	knight( state , 1 , spots[ 1 ] , 1 , true )
	state.Players[ 1 ].Tokens = 12
	state.Cities.Tokens = 5
	landing( t , state )
	if state.Phase == PhaseFinished || state.Points( 1 , true ) != 13 { t.Fatalf( "phase %s with %d points off turn" , state.Phase , state.Points( 1 , true ) ) }
	apply( t , state , rng , 0 , Action{ Type: ActEndTurn } )
	if state.Phase != PhaseFinished || state.Winner != 1 { t.Errorf( "phase %s winner %d" , state.Phase , state.Winner ) }
}

func TestAdminEditsProgress( t *testing.T ) {
	state , _ := citiesGame( 3 )
	seat , kinds := 1 , []string{ Mining , Wedding }
	if err := AdminEdit( state , Edit{ Seat: seat , Dev: &kinds } ); err != nil { t.Fatal( err ) }
	if !slices.Equal( state.Players[ 1 ].Progress , kinds ) || len( state.Cities.Decks[ Science ] ) != 17 { t.Errorf( "progress %v" , state.Players[ 1 ].Progress ) }
	for _ , bad := range [][]string{ { Printing } , { Engineering , Engineering } , { "knight" } } {
		if AdminEdit( state , Edit{ Seat: seat , Dev: &bad } ) == nil { t.Errorf( "%v was given" , bad ) }
	}
	hex := 0
	if AdminEdit( state , Edit{ Seat: seat , Robber: &hex } ) == nil { t.Error( "the bandit moved before the first attack" ) }
}
