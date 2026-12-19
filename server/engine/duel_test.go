package engine

import (
	fmt "fmt"
	rand "math/rand/v2"
	testing "testing"
)

// duelSound checks what must hold in every position of Catan for Two.
func duelSound( state *State ) ( err error ) {
	duel := state.Duel
	tokens := duel.Supply
	for _ , player := range state.Players { tokens += player.TradeTokens }
	if tokens != DuelTokens {
		err = fmt.Errorf( "%d trade tokens in the game" , tokens )
		return
	}
	roads , bridges , settlements := [ 3 ]int{} , [ 3 ]int{} , [ 3 ]int{}
	supply := 0
	if state.rivers() { supply = PiecesBridges }
	for i , edge := range state.Board.Edges {
		if edge.Neutral != ( edge.Side > 0 ) || ( edge.Neutral && edge.Owner >= 0 ) { err = fmt.Errorf( "edge %d: %+v" , i , edge ); return }
		if edge.Kind == KindBridge { bridges[ edge.Side ]++ } else { roads[ edge.Side ]++ }
	}
	for i , vertex := range state.Board.Vertices {
		if vertex.Neutral != ( vertex.Side > 0 ) || ( vertex.Neutral && vertex.Owner >= 0 ) { err = fmt.Errorf( "vertex %d: %+v" , i , vertex ); return }
		settlements[ vertex.Side ]++
	}
	for side , neutral := range duel.Neutrals {
		if neutral.Roads + roads[ side + 1 ] != PiecesRoads || neutral.Settlements + settlements[ side + 1 ] != PiecesSettlements || neutral.Roads < 0 || neutral.Settlements < 0 {
			err = fmt.Errorf( "neutral %d: %+v with %d roads and %d settlements on the board" , side , neutral , roads[ side + 1 ] , settlements[ side + 1 ] )
			return
		}
	}
	for side , neutral := range duel.Neutrals {
		if neutral.Bridges + bridges[ side + 1 ] != supply || neutral.Bridges < 0 { return fmt.Errorf( "neutral %d: %+v with %d bridges on the board" , side , neutral , bridges[ side + 1 ] ) }
	}
	if state.LongestRoad >= 0 && duel.Route >= 0 { err = fmt.Errorf( "two holders of the longest route" ) }
	return
}

var duelScenarios = []string{ "" , ScenarioFishing , ScenarioRivers , ScenarioTrains , ScenarioBarbarians , ScenarioCommerce }

func rngSeed( seed uint64 ) *rand.Rand { return rand.New( rand.NewPCG( seed , seed * 7 + 1 ) ) }

// Bots finish every combination without a refused move, and every rule of the
// variant comes up.
func TestDuelBotGames( t *testing.T ) {
	games := 12
	if testing.Short() { games = 3 }
	for _ , scenario := range duelScenarios {
		for _ , events := range []bool{ false , true } {
			options := Options{ Duel: true , Scenarios: []string{ scenario } , Events: events , Ports: events , FriendlyRobber: events }
			seen := map[ string ]int{}
			turns := 0
			for seed := uint64( 1 ); seed <= uint64( games ); seed++ {
				rng := rngSeed( seed )
				state := New( rng , seatList( 2 ) , options )
				if state.Duel == nil { t.Fatalf( "%q: no variant" , scenario ) }
				moves := 0
				for ; state.Phase != PhaseFinished; moves++ {
					if moves > 20000 { t.Fatalf( "%q seed %d: no winner, turn %d phase %s" , scenario , seed , state.TurnNo , state.Phase ) }
					seat , action , ok := BotNext( state , []bool{ true , true } )
					if !ok { t.Fatalf( "%q seed %d: no move in %s" , scenario , seed , state.Phase ) }
					if moves % 7 == 0 { action = BotFallback( state , seat ) }
					seen[ action.Type ]++
					if len( state.Choices ) > 0 && state.Phase == PhaseChoice { seen[ state.Choices[ 0 ].Kind ]++ }
					if err := Apply( state , rng , seat , action ); err != nil { t.Fatalf( "%q seed %d turn %d: seat %d %+v refused: %v" , scenario , seed , state.TurnNo , seat , action , err ) }
					if err := tradersSound( state ); err != nil { t.Fatalf( "%q seed %d after %+v: %v" , scenario , seed , action , err ) }
					if err := duelSound( state ); err != nil { t.Fatalf( "%q seed %d after %+v: %v" , scenario , seed , action , err ) }
				}
				turns += state.TurnNo
			}
			t.Logf( "%q events %v: %d turns on average, %v" , scenario , events , turns / games , seen )
		}
	}
}

// duelMain is Catan for Two past setup with no player's piece on the board,
// seat 0 in its main phase.
func duelMain( scenario string ) ( state *State , rng *rand.Rand ) {
	rng = newRng()
	state = New( rng , seatList( 2 ) , Options{ Duel: true , Scenarios: []string{ scenario } } )
	state.First , state.Turn , state.Actor , state.TurnNo = 0 , 0 , 0 , 3
	state.Phase , state.Rolled = PhaseMain , true
	state.Duel.Rolls = DuelRolls
	state.SetupIndex , state.SetupVertex = len( state.SetupOrder ) , -1
	return
}

// neutralAt puts a neutral's road down as a move would.
func neutralAt( state *State , side int , edge int ) {
	state.Board.Edges[ edge ].Neutral , state.Board.Edges[ edge ].Side = true , side + 1
	state.Duel.Neutrals[ side ].Roads--
}

func TestDuelOptions( t *testing.T ) {
	for _ , c := range []struct{ seats int; options Options; want bool }{
		{ 2 , Options{ Duel: true } , true },
		{ 2 , Options{ Duel: true , Board: BoardHuge , Events: true , Ports: true , FriendlyRobber: true } , true },
		{ 2 , Options{ Duel: true , Scenarios: []string{ ScenarioCommerce } } , true },
		{ 3 , Options{ Duel: true } , false },
		{ 2 , Options{ Duel: true , Cities: true } , false },
		{ 2 , Options{ Duel: true , Fixed: true , Board: BoardStandard } , false },
		{ 2 , Options{ Duel: true , Sea: "islets" } , false },
		{ 2 , Options{ Duel: true , Scenarios: []string{ ScenarioVoyage } } , false },
	} {
		got := c.options.Normalize( c.seats )
		if got.Duel != c.want { t.Errorf( "%d seats %+v: duel %v" , c.seats , c.options , got.Duel ) }
		if got.Duel && got.Board != BoardStandard { t.Errorf( "board %s" , got.Board ) }
	}
}

// Setup: five tokens each and ten over, a settlement for each neutral on its
// own corner, colors nobody plays; settlements on the coast and by the desert
// earn tokens in setup too.
func TestDuelSetup( t *testing.T ) {
	for _ , scenario := range duelScenarios {
		state := New( newRng() , []SeatInfo{ { UserID: 1 , Color: 1 } , { UserID: 2 , Color: 0 } } , Options{ Duel: true , Scenarios: []string{ scenario } } )
		standing := 0
		for v , vertex := range state.Board.Vertices {
			if !vertex.Neutral { continue }
			standing++
			if len( vertex.Hexes ) != 3 || state.settlementSpot( 0 , v , true ) { t.Errorf( "%q: neutral corner %+v" , scenario , vertex ) }
		}
		if standing != 2 || state.Duel.Neutrals[ 0 ].Color != 2 || state.Duel.Neutrals[ 1 ].Color != 3 { t.Errorf( "%q: %d settlements, %+v" , scenario , standing , state.Duel.Neutrals ) }
		if scenario == ScenarioFishing {
			if state.Players[ 0 ].TradeTokens != 0 || !sameInts( state.Players[ 0 ].Fish , duelFish ) || len( state.Fishing.Pile ) + 2 * len( duelFish ) != 30 { t.Errorf( "fish %v, pile %d" , state.Players[ 0 ].Fish , len( state.Fishing.Pile ) ) }
			continue
		}
		if state.Players[ 0 ].TradeTokens != 5 || state.Players[ 1 ].TradeTokens != 5 || state.Duel.Supply != 10 { t.Errorf( "%q: tokens" , scenario ) }
	}

	state := New( newRng() , seatList( 2 ) , Options{ Duel: true } )
	rng := newRng()
	seat , coast := state.Actor , -1
	for _ , v := range state.settlementSpots( seat , true ) {
		if state.tokenSpot( v ) == DuelCoast { coast = v }
	}
	apply( t , state , rng , seat , Action{ Type: ActBuildSettlement , Vertex: coast } )
	if state.Players[ seat ].TradeTokens != 6 || state.Duel.Supply != 9 { t.Errorf( "tokens %d" , state.Players[ seat ].TradeTokens ) }
	apply( t , state , rng , seat , Action{ Type: ActBuildRoad , Edge: state.ViewFor( seat ).Legal.Roads[ 0 ] } )
	if len( state.Choices ) != 0 { t.Errorf( "a setup road brought a neutral one: %+v" , state.Choices ) }
}

// What a settlement earns, everywhere.
func TestDuelTokenSpots( t *testing.T ) {
	for scenario , want := range map[ string ][]int{ "": { 0 , 1 , 2 , 3 } , ScenarioRivers: { 0 , 1 , 2 , 3 } , ScenarioTrains: { 0 , 1 } , ScenarioCommerce: { 0 , 1 , 2 , 3 } , ScenarioFishing: { 0 } } {
		state , _ := duelMain( scenario )
		seen := map[ int ]bool{}
		for v := range state.Board.Vertices { seen[ state.tokenSpot( v ) ] = true }
		for count := range seen {
			if !has( want , count ) { t.Errorf( "%q: a corner earns %d" , scenario , count ) }
		}
	}
	state , _ := duelMain( "" )
	state.Duel.Supply = 1
	if got := state.gainTokens( 0 , 3 ); got != 1 || state.Duel.Supply != 0 { t.Errorf( "got %d from a supply of one" , got ) }
}

// Two rolls a turn with different totals, nothing but a card between them, and
// then the action phase.
func TestDuelRolls( t *testing.T ) {
	for seed := uint64( 1 ); seed <= 60; seed++ {
		state , _ := duelMain( "" )
		rng := rngSeed( seed )
		settle( state , 0 , 0 , false )
		addDev( state , 0 , 1 , Knight )
		state.Players[ 0 ].Knights = 1
		state.Board.Robber = calmHex( state )
		state.Phase , state.Rolled , state.Duel.Rolls = PhaseRoll , false , 0
		if legal := state.ViewFor( 0 ).Legal; !legal.Duel.CanSend || !legal.Duel.CanCash { t.Fatalf( "before the first roll %+v" , legal.Duel ) }
		sums := []int{}
		for state.Phase != PhaseMain {
			if state.Phase == PhaseRoll {
				if len( sums ) == 1 {
					if legal := state.ViewFor( 0 ).Legal; legal.Duel.CanSend || legal.Duel.CanCash || !contains( legal.Playable , Knight ) { t.Fatalf( "between the rolls %+v" , legal ) }
					refused( t , state , rng , 0 , Action{ Type: ActCashKnight } )
					refused( t , state , rng , 0 , Action{ Type: ActEndTurn } )
				}
				apply( t , state , rng , 0 , Action{ Type: ActRoll } )
				sums = append( sums , state.Dice[ 0 ] + state.Dice[ 1 ] )
				continue
			}
			seat , action , ok := BotNext( state , []bool{ true , true } )
			if !ok { t.Fatalf( "stuck in %s" , state.Phase ) }
			apply( t , state , rng , seat , action )
		}
		if len( sums ) != 2 || sums[ 0 ] == sums[ 1 ] { t.Fatalf( "seed %d rolled %v" , seed , sums ) }
		apply( t , state , rng , 0 , Action{ Type: ActEndTurn } )
		if state.Phase != PhaseRoll || state.Turn != 1 || state.Duel.Rolls != 0 { t.Fatalf( "next turn %s %+v" , state.Phase , state.Duel ) }
	}
}

// A road brings a neutral road, a settlement a neutral settlement where one is
// legal and a road where none is; a city brings nothing.
func TestDuelNeutralBuilding( t *testing.T ) {
	state , rng := duelMain( "" )
	home := findPath( state , 2 , map[ int ]bool{} , func( path []int ) bool { return state.settlementSpot( 0 , path[ 0 ] , true ) && state.settlementSpot( 0 , path[ 2 ] , true ) } )
	settle( state , 0 , home[ 0 ] , false )
	state.Players[ 0 ].Hand = CostRoad.Plus( CostRoad ).Plus( CostSettlement ).Plus( CostSettlement ).Plus( CostCity )
	apply( t , state , rng , 0 , Action{ Type: ActBuildRoad , Edge: edgeBetween( state , home[ 0 ] , home[ 1 ] ) } )
	choice := state.choiceOf( 0 )
	if choice == nil || choice.Kind != ChoiceNeutralRoad || len( choice.Sides[ 0 ] ) != 3 || len( choice.Sides[ 1 ] ) != 3 || len( choice.Spots ) != 6 { t.Fatalf( "choice %+v" , choice ) }
	first , second := choice.Sides[ 0 ][ 0 ] , choice.Sides[ 1 ][ 0 ]
	refused( t , state , rng , 0 , Action{ Type: ActChoose , Edge: first , Target: 1 } )
	refused( t , state , rng , 0 , Action{ Type: ActChoose , Edge: first , Target: 2 } )
	refused( t , state , rng , 0 , Action{ Type: ActEndTurn } )
	answer( t , state , rng , 0 , Action{ Edge: first , Target: 0 } )
	edge := state.Board.Edges[ first ]
	if !edge.Neutral || edge.Side != 1 || state.Duel.Neutrals[ 0 ].Roads != PiecesRoads - 1 || state.Phase != PhaseMain { t.Errorf( "edge %+v phase %s" , edge , state.Phase ) }
	if state.roadSpot( 0 , first , -1 ) { t.Error( "a player may build over it" ) }
	apply( t , state , rng , 0 , Action{ Type: ActBuildRoad , Edge: edgeBetween( state , home[ 1 ] , home[ 2 ] ) } )
	answer( t , state , rng , 0 , Action{ Edge: second , Target: 1 } )

	// Both neutrals' first corners are a side from home, so no settlement yet:
	// the settlement brings a road.
	apply( t , state , rng , 0 , Action{ Type: ActBuildSettlement , Vertex: home[ 2 ] } )
	choice = state.choiceOf( 0 )
	if choice == nil || choice.Kind != ChoiceNeutralRoad { t.Fatalf( "choice %+v" , choice ) }
	start := state.Board.Hexes[ 1 ].Vertices[ 3 ]
	end := state.Board.Edges[ first ].other( start )
	for _ , e := range state.Board.Vertices[ end ].Edges {
		if has( choice.Sides[ 0 ] , e ) && state.settlementSpot( 0 , state.Board.Edges[ e ].other( end ) , true ) { edge.A = e }
	}
	answer( t , state , rng , 0 , Action{ Edge: edge.A , Target: 0 } )
	sides , any := state.neutralSpots( ChoiceNeutralSettlement )
	if !any || len( sides[ 0 ] ) != 1 || len( sides[ 1 ] ) != 0 { t.Fatalf( "settlements %v" , sides ) }

	// One place only: it goes up without asking. A city brings nothing.
	state.neutralSettlement( 0 )
	if len( state.Choices ) != 0 || state.Board.Vertices[ sides[ 0 ][ 0 ] ].Side != 1 || state.Duel.Neutrals[ 0 ].Settlements != 3 { t.Errorf( "%+v %+v" , state.Choices , state.Duel.Neutrals ) }
	state.Players[ 0 ].Hand = CostCity
	apply( t , state , rng , 0 , Action{ Type: ActBuildCity , Vertex: home[ 0 ] } )
	if len( state.Choices ) != 0 { t.Error( "a city brought a neutral piece" ) }
}

// A neutral with the longest route takes the award from a player, and nobody
// gets its points; a player takes it back with a longer one.
func TestDuelRoute( t *testing.T ) {
	state , _ := duelMain( "" )
	start := state.Board.Hexes[ 1 ].Vertices[ 3 ]
	long := findPath( state , 6 , map[ int ]bool{} , func( path []int ) bool { return path[ 0 ] == start } )
	avoid := map[ int ]bool{ state.Board.Hexes[ 17 ].Vertices[ 0 ]: true }
	for _ , v := range long { avoid[ v ] = true }
	mine := findPath( state , 8 , avoid , nil )
	roadAlong( state , 0 , mine[ :6 ] )
	state.updateLongestRoad()
	if state.LongestRoad != 0 || state.Duel.Route != -1 { t.Fatalf( "holder %d" , state.LongestRoad ) }
	for i := 0; i < 5; i++ { neutralAt( state , 0 , edgeBetween( state , long[ i ] , long[ i + 1 ] ) ) }
	state.updateLongestRoad()
	if state.LongestRoad != 0 { t.Error( "a tie moved it" ) }
	neutralAt( state , 0 , edgeBetween( state , long[ 5 ] , long[ 6 ] ) )
	state.updateLongestRoad()
	if state.LongestRoad != -1 || state.Duel.Route != 0 || state.Duel.Neutrals[ 0 ].RoadLength != 6 || state.Points( 0 , true ) != 0 || state.Points( 1 , true ) != 0 { t.Errorf( "holder %d, %+v" , state.LongestRoad , state.Duel ) }
	roadAlong( state , 0 , mine[ 5: ] )
	state.updateLongestRoad()
	if state.LongestRoad != 0 || state.Duel.Route != -1 || state.Points( 0 , true ) != 2 { t.Errorf( "holder %d, %+v" , state.LongestRoad , state.Duel ) }
}

// The two actions, their price, and once a turn.
func TestDuelActions( t *testing.T ) {
	state , rng := duelMain( "" )
	state.Players[ 0 ].Hand , state.Players[ 1 ].Hand = Res{ 1 } , Res{}
	refused( t , state , rng , 0 , Action{ Type: ActForcedTrade } )
	state.Players[ 1 ].Hand = Res{ 0 , 0 , 0 , 0 , 3 }
	apply( t , state , rng , 0 , Action{ Type: ActForcedTrade } )
	choice := state.choiceOf( 0 )
	if choice == nil || choice.Kind != ChoiceHandOver || choice.Count != 2 || state.Players[ 0 ].Hand != ( Res{ 1 , 0 , 0 , 0 , 2 } ) { t.Fatalf( "%+v, hand %v" , choice , state.Players[ 0 ].Hand ) }
	refused( t , state , rng , 0 , Action{ Type: ActChoose , Give: Res{ 1 } } )
	refused( t , state , rng , 0 , Action{ Type: ActChoose , Give: Res{ 2 } } )
	answer( t , state , rng , 0 , Action{ Give: Res{ 1 , 0 , 0 , 0 , 1 } } )
	if state.Players[ 1 ].Hand != ( Res{ 1 , 0 , 0 , 0 , 2 } ) || state.Players[ 0 ].TradeTokens != 4 || state.Duel.Supply != 11 || state.Phase != PhaseMain { t.Errorf( "hand %v tokens %d" , state.Players[ 1 ].Hand , state.Players[ 0 ].TradeTokens ) }
	refused( t , state , rng , 0 , Action{ Type: ActForcedTrade } )

	// The rival's only card, and two back; the leader pays 2, hidden points
	// aside.
	state , rng = duelMain( "" )
	settle( state , 0 , 0 , false )
	addDev( state , 1 , 1 , VictoryPoint , VictoryPoint )
	state.Players[ 0 ].Hand , state.Players[ 1 ].Hand = Res{ 3 } , Res{ 0 , 1 }
	apply( t , state , rng , 0 , Action{ Type: ActForcedTrade } )
	answer( t , state , rng , 0 , Action{ Give: Res{ 2 } } )
	if state.Players[ 0 ].Hand != ( Res{ 1 , 1 } ) || state.Players[ 1 ].Hand != ( Res{ 2 } ) || state.Players[ 0 ].TradeTokens != 3 { t.Errorf( "%v %v tokens %d" , state.Players[ 0 ].Hand , state.Players[ 1 ].Hand , state.Players[ 0 ].TradeTokens ) }

	// The bandit goes to the desert and robs nobody.
	state , rng = duelMain( "" )
	desert := state.Board.Robber
	refused( t , state , rng , 0 , Action{ Type: ActSendRobber , Hex: desert } )
	state.Board.Robber = calmHex( state )
	apply( t , state , rng , 0 , Action{ Type: ActSendRobber , Hex: desert } )
	if state.Board.Robber != desert || state.Phase != PhaseMain || state.Players[ 0 ].TradeTokens != 4 { t.Errorf( "bandit on %d, phase %s" , state.Board.Robber , state.Phase ) }
	refused( t , state , rng , 0 , Action{ Type: ActForcedTrade } )
	state.Duel.Spent , state.Players[ 0 ].TradeTokens , state.Duel.Supply = false , 0 , 15
	state.Players[ 1 ].Hand = Res{ 2 }
	refused( t , state , rng , 0 , Action{ Type: ActForcedTrade } )
	refused( t , state , rng , 1 , Action{ Type: ActForcedTrade } )
}

// A played knight is worth two tokens, once a turn, and can cost the army.
func TestDuelCashKnight( t *testing.T ) {
	for _ , c := range []struct{ mine int; theirs int; holder int; want int }{
		{ 4 , 2 , 0 , 0 }, { 3 , 2 , 0 , -1 }, { 4 , 3 , 0 , 0 }, { 4 , 4 , 0 , 1 }, { 3 , 3 , 0 , 1 }, { 1 , 3 , 1 , 1 },
	} {
		state , rng := duelMain( "" )
		state.Players[ 0 ].Knights , state.Players[ 1 ].Knights , state.LargestArmy = c.mine , c.theirs , c.holder
		apply( t , state , rng , 0 , Action{ Type: ActCashKnight } )
		if state.LargestArmy != c.want || state.Players[ 0 ].Knights != c.mine - 1 || state.Players[ 0 ].TradeTokens != 7 { t.Errorf( "%+v: holder %d" , c , state.LargestArmy ) }
		refused( t , state , rng , 0 , Action{ Type: ActCashKnight } )
	}
	state , rng := duelMain( "" )
	refused( t , state , rng , 0 , Action{ Type: ActCashKnight } )
}

// Fishing: a fish less for whoever is behind.
func TestDuelFishing( t *testing.T ) {
	state , rng := duelMain( ScenarioFishing )
	refused( t , state , rng , 0 , Action{ Type: ActForcedTrade } )
	if price , _ := state.fishPrice( 0 , FishSteal ); price != 3 { t.Errorf( "level: %d" , price ) }
	settle( state , 1 , 0 , false )
	mine , _ := state.fishPrice( 0 , FishSteal )
	theirs , _ := state.fishPrice( 1 , FishSteal )
	if mine != 2 || theirs != 3 || state.ViewFor( 0 ).Legal.FishPrices[ FishSteal ] != 2 { t.Errorf( "behind %d, ahead %d" , mine , theirs ) }
	if state.ViewFor( 0 ).Legal.Duel != nil { t.Error( "token moves without tokens" ) }
}

// Rivers of Catan: a swamp in place of the desert.
func TestDuelRivers( t *testing.T ) {
	state , _ := duelMain( ScenarioRivers )
	state.Board.Robber = calmHex( state )
	homes := state.robberHomes()
	if len( homes ) == 0 { t.Fatal( "nowhere to send the bandit" ) }
	for _ , hex := range homes {
		if state.Board.Hexes[ hex ].Terrain != Swamp { t.Errorf( "sent to %s" , state.Board.Hexes[ hex ].Terrain ) }
	}
}

// Merchant Trains: two wagons a vote, both by the winner on two trains, or one
// each on a tie; the bandit goes off the board.
func TestDuelTrains( t *testing.T ) {
	state , rng := duelMain( ScenarioTrains )
	refused( t , state , rng , 0 , Action{ Type: ActSendRobber , Hex: -1 } )
	state.Board.Robber = 0
	apply( t , state , rng , 0 , Action{ Type: ActSendRobber , Hex: -1 } )
	if state.Board.Robber != -1 { t.Errorf( "bandit on %d" , state.Board.Robber ) }
	state.Players[ 0 ].Hand , state.Players[ 1 ].Hand = Res{ 0 , 0 , 1 } , Res{ 0 , 0 , 2 }
	endWithVote( t , state , rng )
	answer( t , state , rng , 0 , Action{ Give: Res{ 0 , 0 , 1 } } )
	answer( t , state , rng , 1 , Action{ Give: Res{ 0 , 0 , 2 } } )
	choice := state.choiceOf( 1 )
	if choice == nil || choice.Kind != ChoiceWagon || choice.Count != 2 { t.Fatalf( "%+v" , state.Choices ) }
	answer( t , state , rng , 1 , Action{ Edge: choice.Spots[ 0 ] } )
	choice = state.choiceOf( 1 )
	if choice == nil || len( choice.Spots ) != 2 { t.Fatalf( "%+v" , state.Choices ) }
	for _ , end := range state.trainEnds( state.wagons() , state.Trains.Trains[ 0 ] ) { refused( t , state , rng , 1 , Action{ Type: ActChoose , Edge: end } ) }
	answer( t , state , rng , 1 , Action{ Edge: choice.Spots[ 0 ] } )
	if len( state.Trains.Trains ) != 2 || state.Trains.Supply != TrainsWagons - 2 || state.Turn != 1 || state.Phase != PhaseRoll { t.Errorf( "%+v turn %d" , state.Trains , state.Turn ) }

	state , rng = duelMain( ScenarioTrains )
	state.Players[ 0 ].Hand , state.Players[ 1 ].Hand = Res{} , Res{}
	endWithVote( t , state , rng )
	spot := state.choiceOf( 0 ).Spots[ 0 ]
	answer( t , state , rng , 0 , Action{ Edge: spot } )
	choice = state.choiceOf( 1 )
	if choice == nil || len( choice.Spots ) != 4 { t.Fatalf( "%+v" , state.Choices ) }
	answer( t , state , rng , 1 , Action{ Edge: state.trainEnds( state.wagons() , state.Trains.Trains[ 0 ] )[ 0 ] } )
	if len( state.Trains.Trains ) != 1 || len( state.Trains.Trains[ 0 ].Edges ) != 2 || state.Turn != 1 { t.Errorf( "%+v" , state.Trains ) }
}

// Barbarian Attack: the neutral knight, its turn after a player's own, what a
// lost knight pays, two attacks for two settlements, and the barbarian move.
func TestDuelSiege( t *testing.T ) {
	state , rng := duelMain( ScenarioBarbarians )
	buy( t , state , rng , CardMuster )
	answer( t , state , rng , 0 , Action{ Edge: state.choiceOf( 0 ).Spots[ 0 ] } )
	choice := state.choiceOf( 0 )
	if choice == nil || choice.Kind != ChoiceNeutralKnight || len( choice.Spots ) != 5 { t.Fatalf( "%+v" , choice ) }
	answer( t , state , rng , 0 , Action{ Edge: choice.Spots[ 0 ] } )
	mine , neutral := state.Siege.Knights[ 0 ].Edge , state.Siege.Knights[ 1 ].Edge
	if state.Siege.Knights[ 1 ].Seat != neutralSeat || state.lancesLeft( 0 ) != SiegeKnights - 1 { t.Fatalf( "%+v" , state.Siege.Knights ) }
	state.Players[ 0 ].Hand = Res{}
	far := func( from int ) ( edge int ) { near , _ := state.marchSpots( from ); edge = near[ 0 ]; return }
	refused( t , state , rng , 0 , Action{ Type: ActMoveKnight , From: neutral , Edge: far( neutral ) } )
	apply( t , state , rng , 0 , Action{ Type: ActMoveKnight , From: mine , Edge: far( mine ) } )
	apply( t , state , rng , 0 , Action{ Type: ActMoveKnight , From: neutral , Edge: far( neutral ) } )
	apply( t , state , rng , 0 , Action{ Type: ActEndTurn } )
	if moves := state.marches( 1 ); len( moves ) != 0 { t.Errorf( "marches before rolling %v" , moves ) }
	buyer := state.Duel.Knight
	if !buyer { t.Error( "the neutral knight may come twice" ) }

	// Lost knights: 2 gold and a token each, and the neutral one stays.
	for seed := uint64( 1 ); seed <= 12; seed++ {
		state , _ = duelMain( ScenarioBarbarians )
		rng = rngSeed( seed )
		nine := hexNumbered( t , state , 9 )
		state.Siege.Camps[ nine ] = 2
		state.Siege.Supply -= 2
		sides := sidesOf( state , nine )
		for _ , edge := range sides[ :3 ] { state.placeLance( 0 , edge ) }
		state.Siege.Knights = append( state.Siege.Knights , Lance{ KnightPiece: KnightPiece{ Seat: neutralSeat } , Edge: sides[ 3 ] } )
		gold := state.Players[ 0 ].Gold
		apply( t , state , rng , 0 , Action{ Type: ActEndTurn } )
		left := len( state.Siege.Knights )
		if left != 3 || state.Players[ 0 ].Gold != gold + DuelRansomGold || state.Players[ 0 ].TradeTokens != DuelStart + 1 { t.Errorf( "seed %d: %d knights left, gold %d tokens %d" , seed , left , state.Players[ 0 ].Gold - gold , state.Players[ 0 ].TradeTokens ) }
	}

	// A neutral settlement attacks too, after the player's.
	state , rng = duelMain( ScenarioBarbarians )
	start := state.Board.Hexes[ 1 ].Vertices[ 3 ]
	path := findPath( state , 2 , map[ int ]bool{} , func( path []int ) bool { return path[ 0 ] == start && state.settlementSpot( 0 , path[ 2 ] , true ) } )
	neutralAt( state , 0 , edgeBetween( state , path[ 0 ] , path[ 1 ] ) )
	neutralAt( state , 0 , edgeBetween( state , path[ 1 ] , path[ 2 ] ) )
	avoid := map[ int ]bool{}
	for _ , v := range path { avoid[ v ] = true }
	home := findPath( state , 1 , avoid , func( ends []int ) bool { return state.settlementSpot( 0 , ends[ 0 ] , true ) && edgeBetween( state , ends[ 0 ] , path[ 2 ] ) < 0 } )
	roadAlong( state , 0 , home )
	state.Players[ 0 ].Hand = CostSettlement
	before := len( state.Log )
	apply( t , state , rng , 0 , Action{ Type: ActBuildSettlement , Vertex: home[ 0 ] } )
	kinds := []string{}
	for _ , entry := range state.Log[ before: ] { kinds = append( kinds , entry.Kind ) }
	landings := 0
	for _ , kind := range kinds { if len( kind ) >= 7 && kind[ :7 ] == "landing" { landings++ } }
	if landings != 2 * SiegeLandings { t.Errorf( "%d landings: %v" , landings , kinds ) }

	// Tokens move one barbarian between two coastal hexes.
	state , rng = duelMain( ScenarioBarbarians )
	two := hexNumbered( t , state , 2 )
	apply( t , state , rng , 0 , Action{ Type: ActSendRobber } )
	answer( t , state , rng , 0 , Action{ Hex: two } )
	choice = state.choiceOf( 0 )
	if choice == nil || choice.Kind != ChoiceBribeTo || has( choice.Spots , two ) { t.Fatalf( "%+v" , choice ) }
	answer( t , state , rng , 0 , Action{ Hex: choice.Spots[ 0 ] } )
	if state.Phase != PhaseMain || state.Siege.Bribe != nil || state.Players[ 0 ].TradeTokens != 4 || barbariansCounted( state ) != SiegeBarbarians { t.Errorf( "phase %s tokens %d" , state.Phase , state.Players[ 0 ].TradeTokens ) }
}

// Traders & Barbarians: the barbarian goes to a side with no road, and every
// second coin for a neutral road in a move goes to the other player.
func TestDuelCommerce( t *testing.T ) {
	state , rng := duelMain( ScenarioCommerce )
	taken := state.raiderSpots()[ 0 ]
	road( state , 1 , taken )
	apply( t , state , rng , 0 , Action{ Type: ActSendRobber } )
	answer( t , state , rng , 0 , Action{ Edge: state.Commerce.Raiders[ 0 ] } )
	choice := state.choiceOf( 0 )
	if choice == nil || has( choice.Spots , taken ) || len( choice.Spots ) == 0 { t.Fatalf( "%+v" , choice ) }
	before := state.Players[ 1 ].Hand
	answer( t , state , rng , 0 , Action{ Edge: choice.Spots[ 0 ] } )
	if state.Commerce.Raiders[ 0 ] != choice.Spots[ 0 ] || state.Phase != PhaseMain || state.Players[ 1 ].Hand != before { t.Errorf( "raiders %v phase %s" , state.Commerce.Raiders , state.Phase ) }

	state , rng = duelMain( ScenarioCommerce )
	board := &state.Board
	path := findPath( state , 3 , map[ int ]bool{} , func( path []int ) bool {
		for i := 0; i + 1 < len( path ); i++ {
			edge := edgeBetween( state , path[ i ] , path[ i + 1 ] )
			if board.closedSide( edge ) || state.raiderAt( edge ) >= 0 || board.plazaAt( path[ i + 1 ] ) >= 0 || board.plazaAt( path[ i ] ) >= 0 { return false }
		}
		return true
	} )
	for i := 0; i < 3; i++ { neutralAt( state , 0 , edgeBetween( state , path[ i ] , path[ i + 1 ] ) ) }
	state.Commerce.Carts[ 0 ].Vertex = path[ 0 ]
	mine , theirs := state.Players[ 0 ].Gold , state.Players[ 1 ].Gold
	for _ , v := range path[ 1: ] { apply( t , state , rng , 0 , Action{ Type: ActMoveWagon , Vertex: v } ) }
	if state.Players[ 0 ].Gold != mine - 3 || state.Players[ 1 ].Gold != theirs + 1 { t.Errorf( "gold %d and %d" , state.Players[ 0 ].Gold - mine , state.Players[ 1 ].Gold - theirs ) }
}
