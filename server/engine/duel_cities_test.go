package engine

import (
	fmt "fmt"
	rand "math/rand/v2"
	testing "testing"
)

// Catan for Two with Cities & Knights (docs/spec/06-combinations.md, X-22).

// duelCities is seat 0 in its action phase on a board with nothing but the
// neutral settlements.
func duelCities() ( state *State , rng *rand.Rand ) {
	rng = newRng()
	state = New( rng , seatList( 2 ) , Options{ Duel: true , Cities: true } )
	state.First , state.Turn , state.Actor , state.TurnNo = 0 , 0 , 0 , 3
	state.Phase , state.Rolled = PhaseMain , true
	state.Duel.Rolls = DuelRolls
	state.SetupIndex , state.SetupVertex = len( state.SetupOrder ) , -1
	return
}

// neutralHome is the corner a neutral starts on.
func neutralHome( state *State , side int ) ( vertex int ) {
	vertex = -1
	for i , corner := range state.Board.Vertices {
		if corner.Side == side + 1 { vertex = i }
	}
	return
}

// neutralWay lays count roads for a neutral from its settlement, straight on,
// and returns the corners along it.
func neutralWay( t *testing.T , state *State , side int , count int ) ( path []int ) {
	t.Helper()
	at := neutralHome( state , side )
	path = []int{ at }
	for len( path ) <= count {
		laid := false
		for _ , edge := range state.Board.Vertices[ at ].Edges {
			next := state.Board.Edges[ edge ].other( at )
			if has( path , next ) || state.Board.Edges[ edge ].Neutral || len( state.Board.Vertices[ next ].Edges ) < 3 { continue }
			neutralAt( state , side , edge )
			path , at , laid = append( path , next ) , next , true
			break
		}
		if !laid { t.Fatal( "no way on" ) }
	}
	return
}

func neutralKnight( state *State , side int , vertex int , level int ) { knight( state , state.neutralOwner( side ) , vertex , level , false ) }

func duelCitiesSound( state *State ) ( err error ) {
	if err = duelSound( state ); err != nil { return }
	for side := range state.Duel.Neutrals {
		for level := 1; level <= KnightMax; level++ {
			left := state.knightsLeft( state.neutralOwner( side ) , level )
			if left < 0 || ( level > NeutralKnightMax && left != PiecesKnights ) { return fmt.Errorf( "neutral %d has %d knights of level %d left" , side , left , level ) }
		}
	}
	shadow := state.neutralBoard()
	for i , vertex := range state.Board.Vertices {
		if vertex.Knight == nil { continue }
		if vertex.Neutral { return fmt.Errorf( "a knight and a neutral settlement on corner %d" , i ) }
		if side := state.neutralSide( vertex.Knight.Seat ); side >= 0 {
			if vertex.Knight.Active || !shadow.onRoute( vertex.Knight.Seat , i ) { return fmt.Errorf( "neutral knight on corner %d: %+v" , i , vertex.Knight ) }
		}
	}
	return
}

func TestDuelCitiesBotGames( t *testing.T ) {
	kinds , wins , turns := map[ string ]int{} , [ 2 ]int{} , 0
	for seed := uint64( 1 ); seed <= uint64( 2 * *citiesGames ); seed++ {
		last := 0
		state := citiesPlay( t , 2 , seed , Options{ Duel: true } , func( state *State ) {
			if state.Duel == nil { t.Fatal( "no variant" ) }
			if err := duelCitiesSound( state ); err != nil { t.Fatalf( "seed %d turn %d: %v" , seed , state.TurnNo , err ) }
			for _ , entry := range state.Log {
				if entry.N <= last { continue }
				last = entry.N
				kinds[ entry.Kind ]++
			}
		} )
		if state.Winner < 0 { continue }
		if state.Rules().WinPoints != CitiesWinPoints { t.Fatalf( "played to %d" , state.Rules().WinPoints ) }
		wins[ state.Winner ]++
		turns += state.TurnNo
	}
	for _ , kind := range []string{ "neutral_post" , "neutral_promotion" , "neutral_road" , "neutral_settlement" , "displace_neutral" , "forced_trade" , "attack" } {
		if kinds[ kind ] == 0 { t.Errorf( "no game had a %s" , kind ) }
	}
	t.Logf( "%d turns on average, wins %v, %v" , turns / ( 2 * *citiesGames ) , wins , kinds )
}

func TestDuelCitiesViewsAgreeWithApply( t *testing.T ) {
	tried := map[ string ]int{}
	for seed := uint64( 50 ); seed < 54; seed++ {
		moves := 0
		citiesPlay( t , 2 , seed , Options{ Duel: true } , func( state *State ) {
			moves++
			if moves % 29 != 0 { return }
			for seat := range state.Players { citiesAgrees( t , state , seat , fmt.Sprintf( "seed %d move %d phase %s" , seed , moves , state.Phase ) , tried ) }
			legal := state.ViewFor( state.Actor ).Legal
			if legal == nil || legal.Duel == nil || state.Phase == PhaseChoice { return }
			try := func( what string , wanted bool , action Action ) {
				t.Helper()
				tried[ fmt.Sprintf( "%s %v" , what , wanted ) ]++
				err := Apply( copyState( t , state ) , newRng() , state.Actor , action )
				if ( err == nil ) != wanted { t.Errorf( "seed %d move %d: %s offered %v but: %v" , seed , moves , what , wanted , err ) }
			}
			try( "forced trade" , legal.Duel.CanTrade , Action{ Type: ActForcedTrade } )
			try( "forced trade, all" , legal.Duel.CanTradeAll , Action{ Type: ActForcedTrade , Take: TakeAll } )
			try( "send" , legal.Duel.CanSend , Action{ Type: ActSendRobber } )
			for vertex := range state.Board.Vertices {
				if wanted := has( legal.Duel.Cash , vertex ); wanted || vertex % 9 == 0 { try( "cash" , wanted , Action{ Type: ActCashKnight , Vertex: vertex } ) }
			}
		} )
	}
	for _ , what := range []string{ "forced trade true" , "forced trade, all true" , "forced trade, all false" , "send true" , "send false" , "cash true" , "cash false" } {
		if tried[ what ] == 0 { t.Errorf( "no state tried %s" , what ) }
	}
	t.Logf( "%v" , tried )
}

func TestDuelCitiesSurvivesSaving( t *testing.T ) {
	straight := citiesPlay( t , 2 , 70 , Options{ Duel: true } , nil )
	saved := citiesPlay( t , 2 , 70 , Options{ Duel: true } , func( state *State ) { *state = *copyState( t , state ) } )
	if straight.TurnNo != saved.TurnNo || straight.Winner != saved.Winner || straight.Version != saved.Version { t.Errorf( "turn %d, saved turn %d" , straight.TurnNo , saved.TurnNo ) }
}

// An admin can push any turn along.
func TestDuelCitiesForceEnd( t *testing.T ) {
	for seed := uint64( 1 ); seed <= 3; seed++ {
		moves := 0
		citiesPlay( t , 2 , seed , Options{ Duel: true } , func( state *State ) {
			moves++
			if moves % 11 != 0 || state.Phase == PhaseFinished { return }
			if err := ForceEndTurn( copyState( t , state ) , newRng() , "admin" ); err != nil { t.Fatalf( "seed %d %s: %v" , seed , state.Phase , err ) }
		} )
	}
}

// Points 1 and 2: a knight brings a basic one for a neutral, or a road when
// none can be placed.
func TestNeutralKnightsPlaced( t *testing.T ) {
	state , rng := duelCities()
	path := findPath( state , 2 , map[ int ]bool{ neutralHome( state , 0 ): true , neutralHome( state , 1 ): true } , nil )
	roadAlong( state , 0 , path )
	way := neutralWay( t , state , 0 , 2 )
	deal( state , 0 , Res{ Wool: 3 , Ore: 3 } )
	apply( t , state , rng , 0 , Action{ Type: ActRecruitKnight , Vertex: path[ 0 ] } )
	choice := state.choiceOf( 0 )
	if choice == nil || choice.Kind != ChoiceNeutralPost || len( choice.Sides[ 0 ] ) != 2 || len( choice.Sides[ 1 ] ) != 0 { t.Fatalf( "%+v" , choice ) }
	refused( t , state , rng , 0 , Action{ Type: ActChoose , Vertex: way[ 1 ] , Target: 1 } )
	refused( t , state , rng , 0 , Action{ Type: ActChoose , Vertex: neutralHome( state , 0 ) } )
	choose( t , state , rng , 0 , ChoiceNeutralPost , Action{ Vertex: way[ 1 ] } )
	piece := state.Board.Vertices[ way[ 1 ] ].Knight
	if piece == nil || piece.Level != 1 || piece.Active || state.neutralSide( piece.Seat ) != 0 { t.Fatalf( "%+v" , piece ) }
	// Its own road goes on past it; nobody else's may.
	if strength , defense := state.defense(); strength != 0 || defense != 0 { t.Errorf( "strength %d defense %d" , strength , defense ) }
	// Both basic knights stand: the next one brings a road.
	neutralKnight( state , 0 , way[ 2 ] , 1 )
	left := state.Duel.Neutrals[ 0 ].Roads + state.Duel.Neutrals[ 1 ].Roads
	apply( t , state , rng , 0 , Action{ Type: ActRecruitKnight , Vertex: path[ 1 ] } )
	choice = state.choiceOf( 0 )
	if choice == nil || choice.Kind != ChoiceNeutralRoad { t.Fatalf( "%+v" , choice ) }
	apply( t , state , rng , 0 , state.anyChoice( *choice ) )
	if state.Duel.Neutrals[ 0 ].Roads + state.Duel.Neutrals[ 1 ].Roads != left - 1 || state.Phase != PhaseMain { t.Errorf( "no road, phase %s" , state.Phase ) }
	// A city, a wall and waking a knight bring nothing.
	settle( state , 0 , posts( t , state , 1 )[ 0 ] , false )
	deal( state , 0 , Res{ Grain: 3 , Ore: 3 , Brick: 2 } )
	corner := state.citySpots( 0 )[ 0 ]
	apply( t , state , rng , 0 , Action{ Type: ActBuildCity , Vertex: corner } )
	apply( t , state , rng , 0 , Action{ Type: ActBuildWall , Vertex: corner } )
	apply( t , state , rng , 0 , Action{ Type: ActActivateKnight , Vertex: path[ 0 ] } )
	if state.Phase != PhaseMain || len( state.Choices ) != 0 { t.Errorf( "phase %s" , state.Phase ) }
}

// Point 4 and the Smithing card: a promotion raises a neutral knight too, never
// past strong.
func TestNeutralKnightsPromoted( t *testing.T ) {
	state , rng := duelCities()
	path := findPath( state , 2 , map[ int ]bool{ neutralHome( state , 0 ): true , neutralHome( state , 1 ): true } , nil )
	roadAlong( state , 0 , path )
	way := neutralWay( t , state , 0 , 2 )
	knight( state , 0 , path[ 0 ] , 1 , false )
	knight( state , 0 , path[ 1 ] , 1 , false )
	neutralKnight( state , 0 , way[ 1 ] , 1 )
	holds( t , state , 0 , Smithing )
	apply( t , state , rng , 0 , play( Smithing ) )
	apply( t , state , rng , 0 , Action{ Type: ActPromoteKnight , Vertex: path[ 0 ] } )
	if state.Board.Vertices[ way[ 1 ] ].Knight.Level != 2 || state.Phase != PhaseMain { t.Fatalf( "%+v in %s" , state.Board.Vertices[ way[ 1 ] ].Knight , state.Phase ) }
	apply( t , state , rng , 0 , Action{ Type: ActPromoteKnight , Vertex: path[ 1 ] } )
	if state.Board.Vertices[ way[ 1 ] ].Knight.Level != 2 || state.Phase != PhaseMain { t.Error( "past strong" ) }
	if state.Cities.Promotions != 0 { t.Errorf( "%d promotions left" , state.Cities.Promotions ) }
}

// Point 5 and the Intrigue card: a neutral knight can be driven off, goes to
// another corner of its own roads, and leaves the board without one.
func TestNeutralKnightsDrivenOff( t *testing.T ) {
	state , rng := duelCities()
	way := neutralWay( t , state , 0 , 2 )
	target := way[ 2 ]
	side := -1
	for _ , edge := range state.Board.Vertices[ target ].Edges {
		if !state.Board.Edges[ edge ].Neutral { side = edge }
	}
	from := state.Board.Edges[ side ].other( target )
	roadAlong( state , 0 , []int{ from , target } )
	neutralKnight( state , 0 , target , 2 )
	knight( state , 0 , from , 2 , true )
	move := Action{ Type: ActMoveKnight , From: from , Vertex: target }
	refused( t , state , rng , 0 , move )
	knight( state , 0 , from , 3 , true )
	apply( t , state , rng , 0 , move )
	if piece := state.Board.Vertices[ way[ 1 ] ].Knight; piece == nil || piece.Level != 2 || state.neutralSide( piece.Seat ) != 0 { t.Fatalf( "retreated to %+v" , piece ) }
	// The way back is blocked now, so the next push loses it.
	state.Board.Vertices[ target ].Knight = nil
	neutralKnight( state , 0 , target , 1 )
	holds( t , state , 0 , Intrigue )
	intrigue := play( Intrigue )
	intrigue.Vertex = target
	apply( t , state , rng , 0 , intrigue )
	if state.Board.Vertices[ target ].Knight != nil || state.knightsLeft( state.neutralOwner( 0 ) , 1 ) != PiecesKnights || state.Phase != PhaseMain { t.Errorf( "still there, phase %s" , state.Phase ) }
	if state.Players[ 0 ].TradeTokens != DuelStart { t.Error( "tokens for a neutral knight" ) }
}

// Replenishing: a knight of one's own taken off the board pays its level.
func TestKnightsForTokens( t *testing.T ) {
	state , rng := duelCities()
	spots := posts( t , state , 3 )
	for i , spot := range spots {
		knight( state , 0 , spot , i + 1 , i == 1 )
		before := state.Players[ 0 ].TradeTokens
		refused( t , state , rng , 0 , Action{ Type: ActCashKnight , Vertex: neutralHome( state , 0 ) } )
		apply( t , state , rng , 0 , Action{ Type: ActCashKnight , Vertex: spot } )
		if state.Players[ 0 ].TradeTokens != before + i + 1 || state.Board.Vertices[ spot ].Knight != nil { t.Errorf( "level %d paid %d" , i + 1 , state.Players[ 0 ].TradeTokens - before ) }
		state.Duel.Cashed = false
	}
}

// Forced trades: over resources alone, or over everything at twice the cost.
func TestForcedTradeWithCommodities( t *testing.T ) {
	state , rng := duelCities()
	deal( state , 1 , Res{ Coin: 3 } )
	deal( state , 0 , Res{ Wood: 2 , Cloth: 1 } )
	refused( t , state , rng , 0 , Action{ Type: ActForcedTrade } )
	deal( state , 1 , Res{ Wool: 1 } )
	apply( t , state , rng , 0 , Action{ Type: ActForcedTrade } )
	if state.Players[ 0 ].Hand != ( Res{ Wood: 2 , Wool: 1 , Cloth: 1 } ) || state.Players[ 1 ].Hand != ( Res{ Coin: 3 } ) || state.Players[ 0 ].TradeTokens != DuelStart - 1 { t.Fatalf( "%v %v" , state.Players[ 0 ].Hand , state.Players[ 1 ].Hand ) }
	refused( t , state , rng , 0 , Action{ Type: ActChoose , Give: Res{ Wood: 1 , Cloth: 1 } } )
	choose( t , state , rng , 0 , ChoiceHandOver , Action{ Give: Res{ Wood: 2 } } )
	refused( t , state , rng , 0 , Action{ Type: ActForcedTrade , Take: TakeAll } )
	state.Duel.Spent = false
	state.Players[ 1 ].Hand = Res{ Coin: 3 }
	apply( t , state , rng , 0 , Action{ Type: ActForcedTrade , Take: TakeAll } )
	if state.Players[ 0 ].Hand[ Coin ] != 2 || state.Players[ 0 ].TradeTokens != DuelStart - 3 { t.Fatalf( "%v tokens %d" , state.Players[ 0 ].Hand , state.Players[ 0 ].TradeTokens ) }
	choose( t , state , rng , 0 , ChoiceHandOver , Action{ Give: Res{ Cloth: 1 , Coin: 1 } } )
	state.Duel.Spent , state.Players[ 0 ].TradeTokens , state.Duel.Supply = false , 1 , DuelTokens - 1 - DuelStart
	refused( t , state , rng , 0 , Action{ Type: ActForcedTrade , Take: TakeAll } )
	// The bandit cannot be sent home before it has landed.
	refused( t , state , rng , 0 , Action{ Type: ActSendRobber , Hex: hexOf( t , state , Desert ) } )
}

// Rolling: the event die goes with both rolls, the knights wake for the action
// phase, and an Alchemy card is for the first roll alone.
func TestDuelCitiesRolls( t *testing.T ) {
	state , rng := duelCities()
	spot := posts( t , state , 1 )[ 0 ]
	knight( state , 0 , spot , 1 , true )
	state.Board.Vertices[ spot ].Knight.Ready = false
	holds( t , state , 0 , Alchemy , Alchemy )
	state.Phase , state.Rolled = PhaseRoll , false
	state.Duel.Rolls , state.Duel.First = 0 , 0
	set := play( Alchemy )
	set.Dice = [ 2 ]int{ 5 , 6 }
	apply( t , state , rng , 0 , set )
	apply( t , state , rng , 0 , Action{ Type: ActRoll } )
	if state.Dice != set.Dice || state.Phase != PhaseRoll || state.Board.Vertices[ spot ].Knight.Ready || state.Cities.Event == "" { t.Fatalf( "dice %v phase %s" , state.Dice , state.Phase ) }
	refused( t , state , rng , 0 , set )
	for seed := uint64( 0 ); seed < 300; seed++ {
		copied := copyState( t , state )
		apply( t , copied , rand.New( rand.NewPCG( seed , 1 ) ) , 0 , Action{ Type: ActRoll } )
		if copied.Dice[ 0 ] + copied.Dice[ 1 ] == 11 { t.Fatal( "the first roll came again" ) }
		if copied.Phase == PhaseMain && !copied.Board.Vertices[ spot ].Knight.Ready { t.Fatal( "the knight cannot act" ) }
	}
}

// Treason against a neutral takes its weakest knight, the player choosing among
// equals; the knight that joins brings no neutral one.
func TestNeutralTreason( t *testing.T ) {
	state , rng := duelCities()
	path := findPath( state , 2 , map[ int ]bool{ neutralHome( state , 0 ): true , neutralHome( state , 1 ): true } , nil )
	roadAlong( state , 0 , path )
	way := neutralWay( t , state , 1 , 3 )
	neutralKnight( state , 1 , way[ 1 ] , 2 )
	neutralKnight( state , 1 , way[ 2 ] , 1 )
	neutralKnight( state , 1 , way[ 3 ] , 1 )
	holds( t , state , 0 , Treason )
	card := play( Treason )
	card.Target = state.neutralOwner( 0 )
	refused( t , state , rng , 0 , card )
	card.Target = state.neutralOwner( 1 )
	apply( t , state , rng , 0 , card )
	refused( t , state , rng , 0 , Action{ Type: ActChoose , Vertex: way[ 1 ] } )
	choose( t , state , rng , 0 , ChoiceNeutralDesertion , Action{ Vertex: way[ 2 ] } )
	choose( t , state , rng , 0 , ChoiceTurncoat , Action{ Vertex: path[ 0 ] } )
	if state.Board.Vertices[ path[ 0 ] ].Knight == nil || state.Board.Vertices[ way[ 2 ] ].Knight != nil || len( state.Choices ) != 0 || state.Phase != PhaseMain { t.Errorf( "phase %s choices %+v" , state.Phase , state.Choices ) }
}

// Diplomacy: a road of one's own put back brings no neutral road, and a
// neutral's open road can go.
func TestDuelDiplomacy( t *testing.T ) {
	state , rng := duelCities()
	path := findPath( state , 2 , map[ int ]bool{ neutralHome( state , 0 ): true , neutralHome( state , 1 ): true } , nil )
	roadAlong( state , 0 , path )
	settle( state , 0 , path[ 0 ] , false )
	way := neutralWay( t , state , 0 , 2 )
	holds( t , state , 0 , Diplomacy , Diplomacy )
	card := play( Diplomacy )
	card.Edge = edgeBetween( state , path[ 1 ] , path[ 2 ] )
	apply( t , state , rng , 0 , card )
	apply( t , state , rng , 0 , Action{ Type: ActBuildRoad , Edge: card.Edge } )
	if state.Phase != PhaseMain || state.Duel.Neutrals[ 0 ].Roads != PiecesRoads - 2 || state.Duel.Neutrals[ 1 ].Roads != PiecesRoads { t.Errorf( "phase %s, %+v" , state.Phase , state.Duel.Neutrals ) }
	card.Edge = edgeBetween( state , way[ 0 ] , way[ 1 ] )
	refused( t , state , rng , 0 , card )
	card.Edge = edgeBetween( state , way[ 1 ] , way[ 2 ] )
	apply( t , state , rng , 0 , card )
	if state.Board.Edges[ card.Edge ].Neutral || state.Duel.Neutrals[ 0 ].Roads != PiecesRoads - 1 || state.Phase != PhaseMain { t.Errorf( "phase %s, %+v" , state.Phase , state.Duel.Neutrals ) }
}
