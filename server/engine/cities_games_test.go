package engine

import (
	flag "flag"
	fmt "fmt"
	rand "math/rand/v2"
	sort "sort"
	testing "testing"
)

var citiesGames = flag.Int( "cities.games" , 25 , "bot games of Cities & Knights per table size" )

// citiesSound is what must hold after any move of a Cities & Knights game.
func citiesSound( state *State ) ( err error ) {
	bank , commodities , tokens := 19 , 12 , 6
	if len( state.Players ) >= 5 || ( state.mode() == nil && !state.explorers() && len( state.Board.Hexes ) > 19 ) { bank , commodities , tokens = 24 , 18 , 8 }
	total , cards , roads , ships := state.Bank , 0 , make( []int , len( state.Players ) ) , make( []int , len( state.Players ) )
	settlements , cities , ruins , metros := make( []int , len( state.Players ) ) , make( []int , len( state.Players ) ) , make( []int , len( state.Players ) ) , map[ string ]int{}
	for i , edge := range state.Board.Edges {
		if edge.Owner < 0 { continue }
		if state.Board.bridgeSite( i ) { continue }
		if edge.ship() { ships[ edge.Owner ]++ } else { roads[ edge.Owner ]++ }
	}
	for i , vertex := range state.Board.Vertices {
		if vertex.Owner >= 0 && vertex.Knight != nil { return fmt.Errorf( "a knight and a building on corner %d" , i ) }
		if vertex.Knight != nil && !state.onRoute( vertex.Knight.Seat , i ) && state.mode() != nil { return fmt.Errorf( "a knight off its routes on corner %d" , i ) }
		if vertex.Wall && !vertex.City { return fmt.Errorf( "a wall without a city on corner %d" , i ) }
		if vertex.Metropolis != "" {
			metros[ vertex.Metropolis ]++
			if !vertex.City { return fmt.Errorf( "a metropolis without a city on corner %d" , i ) }
		}
		if vertex.Knight != nil && state.explorers() && state.Board.touches( i , Fog ) { return fmt.Errorf( "a knight beside a face-down hex on corner %d" , i ) }
		if vertex.Port && ( vertex.City || vertex.Ruined ) { return fmt.Errorf( "a city and a harbor settlement on corner %d" , i ) }
		if vertex.Owner < 0 || vertex.Port { continue }
		if vertex.City { cities[ vertex.Owner ]++ } else if vertex.Ruined { ruins[ vertex.Owner ]++ } else { settlements[ vertex.Owner ]++ }
	}
	// On Corsair Coast one settlement waits in each stronghold still to be won.
	for _ , hold := range state.Board.Strongholds {
		if hold.Lairs == 0 { continue }
		settlements[ hold.Seat ]++
		if corner := state.Board.Vertices[ hold.Vertex ]; corner.Owner >= 0 || corner.Knight != nil { return fmt.Errorf( "seat %d's stronghold is taken: %+v" , hold.Seat , corner ) }
		armed := 0
		for _ , edge := range state.Players[ hold.Seat ].Line {
			if !state.Board.Edges[ edge ].ship() || state.Board.Edges[ edge ].Owner != hold.Seat { return fmt.Errorf( "seat %d's line has a gap at %d" , hold.Seat , edge ) }
			if state.Board.Edges[ edge ].War { armed++ }
		}
		if want := min( len( state.Players[ hold.Seat ].Line ) , state.contribution( hold.Seat ) ); armed != want && state.Version > 0 && state.Phase != PhaseFinished { return fmt.Errorf( "seat %d has %d warships, want %d" , hold.Seat , armed , want ) }
	}
	for name , count := range metros {
		if count > 1 { return fmt.Errorf( "%d metropolises of %s" , count , name ) }
	}
	for _ , deck := range state.Cities.Decks { cards += len( deck ) }
	for i , player := range state.Players {
		total = total.Plus( player.Hand )
		cards += len( player.Progress ) + len( player.Honors )
		tokens -= player.Tokens
		if !player.Hand.valid() { return fmt.Errorf( "seat %d holds %v" , i , player.Hand ) }
		if player.Roads + roads[ i ] != PiecesRoads { return fmt.Errorf( "seat %d has %d roads in all" , i , player.Roads + roads[ i ] ) }
		if state.mode() != nil && player.Ships + ships[ i ] != PiecesShips { return fmt.Errorf( "seat %d has %d ships in all" , i , player.Ships + ships[ i ] ) }
		if player.Settlements + settlements[ i ] != PiecesSettlements { return fmt.Errorf( "seat %d has %d settlements in all" , i , player.Settlements + settlements[ i ] ) }
		if player.Cities + cities[ i ] + ruins[ i ] != PiecesCities || player.Cities < 0 { return fmt.Errorf( "seat %d has %d cities in all" , i , player.Cities + cities[ i ] + ruins[ i ] ) }
		if ruins[ i ] > 1 { return fmt.Errorf( "seat %d has %d ruins" , i , ruins[ i ] ) }
		if state.walls( i ) > PiecesWalls { return fmt.Errorf( "seat %d has %d walls" , i , state.walls( i ) ) }
		for level := 1; level <= KnightMax; level++ {
			if state.knightsLeft( i , level ) < 0 { return fmt.Errorf( "seat %d has too many knights of level %d" , i , level ) }
		}
		// A win ends the game at once, with the choices still open in it.
		if i != state.Actor && state.choiceOf( i ) == nil && len( player.Progress ) > ProgressLimit && state.Phase != PhaseChoice && state.Phase != PhaseFinished { return fmt.Errorf( "seat %d keeps %d progress cards in %s" , i , len( player.Progress ) , state.Phase ) }
	}
	for card , count := range total {
		want := bank
		if card >= NumResources { want = commodities }
		if count != want { return fmt.Errorf( "there are %v cards in all" , total ) }
	}
	if cards != 54 { return fmt.Errorf( "%d progress cards in all" , cards ) }
	// Barbarian Attack has no defender points, and its barbarians go back to
	// the supply when they are taken (X-18).
	if state.siege() {
		tokens = 0
		here , sides := state.Siege.Supply , map[ int ]bool{}
		for hex , camp := range state.Siege.Camps {
			here += camp
			if camp < 0 || camp > SiegeFull { return fmt.Errorf( "%d barbarians on hex %d" , camp , hex ) }
		}
		if want := siegeFor( len( state.Players ) ).barbarians; here != want { return fmt.Errorf( "%d barbarians in all" , here ) }
		for _ , lance := range state.Siege.Knights {
			if sides[ lance.Edge ] || lance.Level < 1 || lance.Level > KnightMax { return fmt.Errorf( "knights %+v" , state.Siege.Knights ) }
			sides[ lance.Edge ] = true
		}
		for i , vertex := range state.Board.Vertices {
			if vertex.Knight != nil { return fmt.Errorf( "a knight on corner %d" , i ) }
		}
		if hex := state.Cities.Merchant; hex >= 0 && state.conquered( hex ) { return fmt.Errorf( "the merchant is on conquered hex %d" , hex ) }
		if state.Cities.Ship != 0 || state.Cities.Attacks != 0 { return fmt.Errorf( "a fleet at %d after %d attacks" , state.Cities.Ship , state.Cities.Attacks ) }
	}
	// Points are awarded past the supply (C-9.3).
	tokens = max( 0 , tokens )
	if state.Cities.Tokens != tokens { return fmt.Errorf( "%d defender tokens left, want %d" , state.Cities.Tokens , tokens ) }
	// Fishing on Catan and Merchant Trains have no desert for the bandit to land
	// on, and fish send it off again (X-19, X-20).
	landed := len( state.Options.Scenarios ) == 0 || state.rivers()
	// A sea map without a place for them has none land either (C-15).
	pirate := state.Cities.PirateStart >= 0 && !state.Board.liberated()
	if state.mode() != nil && state.Cities.RobberStart < 0 { landed = false }
	if state.mode() != nil && state.mode().no_bandit && state.Board.Robber >= 0 { return fmt.Errorf( "a bandit on %d" , state.Board.Robber ) }
	if ( state.Board.Robber >= 0 && state.Cities.Attacks == 0 ) || ( landed && state.Board.Robber < 0 && state.Cities.Attacks > 0 && state.Phase != PhaseChoice ) { return fmt.Errorf( "bandit on %d after %d attacks" , state.Board.Robber , state.Cities.Attacks ) }
	if state.mode() != nil && ( ( state.Board.Pirate >= 0 && state.Cities.Attacks == 0 ) || ( pirate && state.Board.Pirate < 0 && state.Cities.Attacks > 0 ) ) { return fmt.Errorf( "pirate on %d after %d attacks" , state.Board.Pirate , state.Cities.Attacks ) }
	if state.Cities.Chasing != "" && state.Phase != PhaseRobber { return fmt.Errorf( "still chasing the %s in %s" , state.Cities.Chasing , state.Phase ) }
	if state.Cities.Rebuild != "" && state.Phase != PhaseRoadBuilding { return fmt.Errorf( "still rebuilding a %s in %s" , state.Cities.Rebuild , state.Phase ) }
	if len( state.Deck ) > 0 { return fmt.Errorf( "%d development cards" , len( state.Deck ) ) }
	for i , player := range state.Players {
		if player.Gold < 0 { return fmt.Errorf( "seat %d has %d gold" , i , player.Gold ) }
		if !state.rivers() { continue }
		built := 0
		for _ , edge := range state.Board.Bridges {
			if state.Board.Edges[ edge ].Owner == i { built++ }
		}
		if built + player.Bridges != PiecesBridges { return fmt.Errorf( "seat %d has %d bridges in all" , i , built + player.Bridges ) }
	}
	if state.trains() {
		laid := 0
		for _ , train := range state.Trains.Trains { laid += len( train.Edges ) }
		want := TrainsWagons
		if len( state.Players ) > ScenarioSeats { want = TrainsWagonsLarge }
		if laid + state.Trains.Supply != want { return fmt.Errorf( "%d wagons in all" , laid + state.Trains.Supply ) }
	}
	if state.commerce() {
		goods , raiders := 0 , map[ int ]bool{}
		for _ , stack := range state.Commerce.Stacks { goods += len( stack ) }
		for _ , cart := range state.Commerce.Carts {
			goods += cart.Delivered
			if cart.Load != "" { goods++ }
		}
		for _ , edge := range state.Commerce.Raiders { raiders[ edge ] = true }
		want := 36
		if len( state.Players ) > ScenarioSeats { want = 54 }
		if goods != want || len( raiders ) != 3 { return fmt.Errorf( "%d commodities in all, barbarians on %v" , goods , state.Commerce.Raiders ) }
		for _ , plaza := range state.Board.Plazas {
			if state.Board.Vertices[ plaza.Vertex ].Knight != nil { return fmt.Errorf( "a knight in the plaza on corner %d" , plaza.Vertex ) }
		}
	}
	if state.fishing() {
		pile := 30
		if len( state.Players ) > ScenarioSeats { pile = 44 }
		if held := len( fishTokensHeld( state ) ); held != pile { return fmt.Errorf( "%d fish tokens in all" , held ) }
	}
	if state.Phase == PhaseChoice && len( state.Choices ) == 0 { return fmt.Errorf( "waiting for a choice nobody has" ) }
	if state.Phase == PhaseSteps { return fmt.Errorf( "left between steps" ) }
	return
}

func citiesPlay( t *testing.T , seats int , seed uint64 , options Options , watch func( state *State ) ) ( state *State ) {
	t.Helper()
	rng := rand.New( rand.NewPCG( seed , 99 ) )
	options.Cities = true
	state = New( rng , seatList( seats ) , options )
	bots := make( []bool , seats )
	for i := range bots { bots[ i ] = true }
	for moves := 0; state.Phase != PhaseFinished; moves++ {
		if moves > arenaMoveLimit {
			points := []int{}
			for i := range state.Players { points = append( points , state.Points( i , true ) ) }
			t.Errorf( "%d seats, seed %d: no winner after %d turns, points %v" , seats , seed , state.TurnNo , points )
			return
		}
		seat , action , ok := BotNext( state , bots )
		if !ok { t.Fatalf( "seed %d: nobody has a move in phase %s" , seed , state.Phase ) }
		if err := Apply( state , rng , seat , action ); err != nil { t.Fatalf( "%d seats seed %d turn %d: seat %d was refused %+v in %s: %v" , seats , seed , state.TurnNo , seat , action , state.Phase , err ) }
		if err := citiesSound( state ); err != nil { t.Fatalf( "%d seats seed %d turn %d after %+v: %v" , seats , seed , state.TurnNo , action , err ) }
		if watch != nil { watch( state ) }
	}
	return
}

func TestCitiesBotGames( t *testing.T ) {
	for _ , c := range []struct {
		seats   int
		options Options
	}{
		{ 2 , Options{} } , { 3 , Options{} } , { 4 , Options{} } , { 5 , Options{} } , { 6 , Options{ Paired: true } } , { 4 , Options{ Board: BoardHuge , FriendlyRobber: true } } ,
		{ 2 , Options{ Sea: "islets" } } , { 3 , Options{ Sea: "islets" } } , { 4 , Options{ Sea: "islets" } } , { 6 , Options{ Sea: "islets" } } ,
		{ 3 , Options{ Sea: "divide" } } , { 4 , Options{ Sea: "divide" } } , { 5 , Options{ Sea: "divide" } } ,
		{ 3 , Options{ Sea: "archipelago" } } , { 4 , Options{ Sea: "archipelago" } } , { 6 , Options{ Sea: "archipelago" } } ,
		{ 3 , Options{ Sea: "mist" } } , { 4 , Options{ Sea: "mist" } } , { 6 , Options{ Sea: "mist" } } ,
		{ 3 , Options{ Sea: "castaways" } } , { 4 , Options{ Sea: "castaways" } } , { 6 , Options{ Sea: "castaways" } } ,
		{ 3 , Options{ Sea: "weavers" } } , { 4 , Options{ Sea: "weavers" } } , { 6 , Options{ Sea: "weavers" } } ,
		{ 2 , Options{ Sea: "corsairs" } } , { 3 , Options{ Sea: "corsairs" } } , { 4 , Options{ Sea: "corsairs" } } , { 6 , Options{ Sea: "corsairs" } } ,
		{ 3 , Options{ Sea: "works" } } , { 4 , Options{ Sea: "works" } } , { 6 , Options{ Sea: "works" } } ,
		{ 3 , Options{ Sea: "open" } } , { 4 , Options{ Sea: "open" } } , { 6 , Options{ Sea: "open" } } ,
	} {
		t.Run( fmt.Sprintf( "%d%s%s" , c.seats , c.options.Board , c.options.Sea ) , func( t *testing.T ) {
			t.Parallel()
			turns , wins , kinds , won , attacks := []int{} , make( []int , c.seats ) , map[ string ]int{} , 0 , 0
			for seed := uint64( 1 ); seed <= uint64( *citiesGames ); seed++ {
				state := citiesPlay( t , c.seats , seed , c.options , nil )
				if state.Winner < 0 { continue }
				turns = append( turns , state.TurnNo )
				wins[ state.Winner ]++
				for _ , entry := range state.Log {
					kinds[ entry.Kind ]++
					if entry.Kind == "play_card" { kinds[ "card " + entry.Args[ "card" ].( string ) ]++ }
					if entry.Kind == "attack" {
						attacks++
						if entry.Args[ "won" ].( bool ) { won++ }
					}
				}
			}
			sort.Ints( turns )
			if len( turns ) == 0 { return }
			t.Logf( "turns min %d median %d max %d, wins by seat %v, barbarians beaten %d of %d" , turns[ 0 ] , turns[ len( turns ) / 2 ] , turns[ len( turns ) - 1 ] , wins , won , attacks )
			t.Logf( "%v" , kinds )
		} )
	}
}

// citiesAgrees checks that what the view offers seat is accepted by Apply on a
// copy, given the cards for it, and that a corner it leaves out is not.
func citiesAgrees( t *testing.T , state *State , seat int , label string , tried map[ string ]int ) {
	t.Helper()
	legal := state.ViewFor( seat ).Legal
	if legal == nil || legal.Knights == nil || state.Phase == PhaseChoice { return }
	try := func( what string , rich bool , wanted bool , action Action ) {
		t.Helper()
		if wanted { tried[ what ]++ } else { tried[ "not " + what ]++ }
		copied := copyState( t , state )
		if rich { copied.Players[ seat ].Hand = copied.Players[ seat ].Hand.Plus( Res{ 3 , 3 , 3 , 3 , 3 , 5 , 5 , 5 } ) }
		err := Apply( copied , rand.New( rand.NewPCG( 3 , 4 ) ) , seat , action )
		if ( err == nil ) != wanted { t.Errorf( "%s: %s %+v offered %v but: %v" , label , what , action , wanted , err ) }
	}
	corners := func( what string , spots []int , act string ) {
		t.Helper()
		// Every corner offered, and some of the others.
		for vertex := range state.Board.Vertices {
			if has( spots , vertex ) || vertex % 9 == state.Version % 9 { try( what , true , has( spots , vertex ) , Action{ Type: act , Vertex: vertex } ) }
		}
	}
	// The knights of Barbarian Attack stand on sides (X-18).
	posts := func( what string , spots []int , act string ) {
		t.Helper()
		if !state.lances() {
			corners( what , spots , act )
			return
		}
		for edge := range state.Board.Edges {
			if has( spots , edge ) || edge % 9 == state.Version % 9 { try( what , true , has( spots , edge ) , Action{ Type: act , Edge: edge } ) }
		}
	}
	knights := legal.Knights
	for _ , play := range knights.Cards {
		action := Action{ Type: ActPlayCard , Card: play.Card , Resource: "wood" , Dice: [ 2 ]int{ 3 , 4 } }
		if play.Needs == NeedCommodity { action.Resource = "cloth" }
		if play.Needs == NeedHexes { action.Hex2 = play.Spots[ len( play.Spots ) - 1 ] }
		if len( play.Spots ) == 0 { play.Spots = []int{ 0 } }
		for _ , spot := range play.Spots {
			if play.Needs == NeedHexes && spot == action.Hex2 { continue }
			action.Vertex , action.Edge , action.Hex , action.Target = spot , spot , spot , spot
			try( "card " + play.Card , false , true , action )
		}
	}
	if seat != state.Actor || state.Phase != PhaseMain { return }
	corners( "wall" , knights.Walls , ActBuildWall )
	posts( "recruit" , knights.Recruit , ActRecruitKnight )
	posts( "promote" , knights.Promote , ActPromoteKnight )
	posts( "activate" , knights.Activate , ActActivateKnight )
	corners( "chase" , knights.Chase , ActChaseRobber )
	corners( "chase pirate" , knights.ChasePirate , ActChasePirate )
	corners( "settlement" , legal.Settlements , ActBuildSettlement )
	if state.commerce() {
		for vertex := range state.Board.Vertices {
			for _ , edge := range state.Commerce.Raiders {
				offered := false
				for _ , chase := range knights.ChaseRaiders {
					if chase.From == vertex && has( chase.Edges , edge ) { offered = true }
				}
				if offered || vertex % 9 == state.Version % 9 { try( "chase raider" , false , offered , Action{ Type: ActChaseRaider , Vertex: vertex , Edge: edge } ) }
			}
		}
	}
	if state.lances() {
		for _ , move := range legal.Siege.Marches {
			for edge := range state.Board.Edges {
				offered := has( move.Near , edge ) || has( move.Far , edge ) || has( move.Foes , edge )
				if offered || edge % 9 == state.Version % 9 { try( "march" , false , offered , Action{ Type: ActMoveKnight , From: move.From , Edge: edge } ) }
				if has( move.Foes , edge ) { tried[ "drive off" ]++ }
			}
		}
	}
	for _ , move := range knights.Moves {
		for vertex := range state.Board.Vertices {
			if !has( move.To , vertex ) && !has( move.Foes , vertex ) && vertex % 9 != state.Version % 9 { continue }
			try( "move" , false , has( move.To , vertex ) || has( move.Foes , vertex ) , Action{ Type: ActMoveKnight , From: move.From , Vertex: vertex } )
		}
	}
	for _ , track := range TrackNames { try( "improve " + track , false , contains( knights.Improve , track ) , Action{ Type: ActImprove , Track: track } ) }
}

func TestCitiesViewsAgreeWithApply( t *testing.T ) {
	tried := map[ string ]int{}
	for seats := 3; seats <= 5; seats++ {
		for seed := uint64( 50 ); seed < 52; seed++ {
			moves := 0
			citiesPlay( t , seats , seed , Options{} , func( state *State ) {
				moves++
				// Every 53rd move, and turns where a knight could chase the bandit or a
				// trade improvement could be paid for, which sampling alone rarely meets.
				main := state.Phase == PhaseMain
				chase := main && state.Board.Robber >= 0 && len( state.chasers( state.Actor , state.Board.Robber ) ) > 0
				cloth := main && state.Players[ state.Actor ].Hand[ 6 ] >= state.level( state.Actor , 1 ) + 1
				if moves % 53 != 0 && !chase && !cloth { return }
				for seat := range state.Players { citiesAgrees( t , state , seat , fmt.Sprintf( "seed %d move %d phase %s" , seed , moves , state.Phase ) , tried ) }
			} )
		}
	}
	for _ , what := range []string{ "wall" , "recruit" , "promote" , "activate" , "chase" , "move" , "improve science" , "improve trade" , "improve politics" , "not move" , "not chase" } {
		if tried[ what ] == 0 { t.Errorf( "no state of any game tried %s" , what ) }
	}
	t.Logf( "%v" , tried )
}

// A game saved and loaded after every move ends as the one played straight on.
func TestCitiesSurvivesSaving( t *testing.T ) {
	for seed := uint64( 70 ); seed < 73; seed++ {
		straight := citiesPlay( t , 4 , seed , Options{} , nil )
		saved := citiesPlay( t , 4 , seed , Options{} , func( state *State ) { *state = *copyState( t , state ) } )
		if straight.TurnNo != saved.TurnNo || straight.Winner != saved.Winner || straight.Version != saved.Version { t.Errorf( "seed %d: turn %d winner %d, saved turn %d winner %d" , seed , straight.TurnNo , straight.Winner , saved.TurnNo , saved.Winner ) }
	}
}
