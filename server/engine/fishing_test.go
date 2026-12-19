package engine

import (
	rand "math/rand/v2"
	sort "sort"
	testing "testing"
)

// fishingGame is a new Fishing on Catan game in its setup.
func fishingGame( n int ) ( state *State , rng *rand.Rand ) {
	rng = newRng()
	state = New( rng , seatList( n ) , Options{ Board: BoardStandard , Scenarios: []string{ ScenarioFishing } } )
	return
}

// fishingMain is fishingGame past setup with an empty board, seat 0 in its
// main phase.
func fishingMain( n int ) ( state *State , rng *rand.Rand ) {
	state , rng = fishingGame( n )
	state.First , state.Turn , state.Actor , state.TurnNo = 0 , 0 , 0 , 3
	state.Phase , state.Rolled = PhaseMain , true
	state.SetupIndex , state.SetupVertex = len( state.SetupOrder ) , -1
	return
}

// lakeIndex is the lake hex.
func lakeIndex( state *State ) ( index int ) {
	index = -1
	for i , hex := range state.Board.Hexes {
		if hex.Terrain == Lake { index = i }
	}
	return
}

// fishTokensHeld is every token anywhere: pile, spent and hands, the boot as 0.
func fishTokensHeld( state *State ) ( all []int ) {
	all = append( append( []int{} , state.Fishing.Pile... ) , state.Fishing.Spent... )
	for _ , player := range state.Players { all = append( all , player.Fish... ) }
	if state.Fishing.Boot >= 0 { all = append( all , bootToken ) }
	sort.Ints( all )
	return
}

// T-7.1: the lake inside the island, no desert, numbers on the 18 land
// hexes, six grounds of three coastal corners each with 4-10 but 7, no
// harbor on a ground's sides, and the bandit off the island.
func TestFishingBoard( t *testing.T ) {
	for seed := uint64( 1 ); seed <= 20; seed++ {
		board := NewFishingBoard( rand.New( rand.NewPCG( seed , 9 ) ) , 4 )
		near := board.neighbors()
		terrains := map[ string ]int{}
		for i , hex := range board.Hexes {
			terrains[ hex.Terrain ]++
			if hex.Terrain == Lake {
				if len( near[ i ] ) != 6 { t.Errorf( "seed %d: the lake is on the coast" , seed ) }
				if hex.Number != 0 { t.Errorf( "seed %d: the lake has number %d" , seed , hex.Number ) }
			} else if hex.Number == 0 {
				t.Errorf( "seed %d: hex %d (%s) has no number" , seed , i , hex.Terrain )
			}
		}
		want := map[ string ]int{ Forest: 4 , Pasture: 4 , Fields: 4 , Hills: 3 , Mountains: 3 , Lake: 1 }
		for name , count := range want {
			if terrains[ name ] != count { t.Errorf( "seed %d: %d %s, want %d" , seed , terrains[ name ] , name , count ) }
		}
		if board.Robber != -1 { t.Errorf( "seed %d: bandit on %d" , seed , board.Robber ) }
		if len( board.Grounds ) != 6 { t.Fatalf( "seed %d: %d grounds" , seed , len( board.Grounds ) ) }
		numbers := []int{}
		used := map[ int ]bool{}
		for _ , ground := range board.Grounds {
			numbers = append( numbers , ground.Number )
			if len( ground.Vertices ) != 3 { t.Fatalf( "seed %d: ground at %d,%d touches %v" , seed , ground.X , ground.Y , ground.Vertices ) }
			for i , vertex := range ground.Vertices {
				if used[ vertex ] { t.Errorf( "seed %d: corner %d on two grounds" , seed , vertex ) }
				used[ vertex ] = true
				if len( board.Vertices[ vertex ].Hexes ) == 3 { t.Errorf( "seed %d: ground corner %d is inland" , seed , vertex ) }
				if i == 0 { continue }
				edge := board.edgeBetween( ground.Vertices[ i - 1 ] , vertex )
				if edge < 0 || len( board.Edges[ edge ].Hexes ) != 1 { t.Errorf( "seed %d: ground corners %v are not a run of coast" , seed , ground.Vertices ) }
				for _ , harbor := range board.Harbors {
					if harbor.Edge == edge { t.Errorf( "seed %d: a harbor on a ground's side" , seed ) }
				}
			}
		}
		sort.Ints( numbers )
		if !sameInts( numbers , fishingSmall.numbers ) { t.Errorf( "seed %d: ground numbers %v" , seed , numbers ) }
		if len( board.Harbors ) != 9 { t.Errorf( "seed %d: %d harbors" , seed , len( board.Harbors ) ) }
	}
}

func sameInts( a []int , b []int ) ( result bool ) {
	if len( a ) != len( b ) { return }
	for i := range a {
		if a[ i ] != b[ i ] { return }
	}
	result = true
	return
}

// The pile is the 29 tokens and the boot; the board follows the seats.
func TestFishingStart( t *testing.T ) {
	state , _ := fishingGame( 4 )
	if state.Fishing == nil || len( state.Fishing.Pile ) != 30 || state.Fishing.Boot != -1 { t.Fatalf( "fishing %+v" , state.Fishing ) }
	count := map[ int ]int{}
	for _ , token := range state.Fishing.Pile { count[ token ]++ }
	if count[ 0 ] != 1 || count[ 1 ] != 11 || count[ 2 ] != 10 || count[ 3 ] != 8 { t.Errorf( "pile %v" , count ) }
	if got := ( Options{ Board: BoardStandard , Scenarios: []string{ ScenarioFishing } } ).Normalize( 5 ); !got.Plays( ScenarioFishing ) || got.Board != BoardLarge { t.Errorf( "5 seats: %+v" , got ) }
	if got := ( Options{ Board: BoardLarge , Scenarios: []string{ ScenarioFishing } } ).Normalize( 3 ); !got.Plays( ScenarioFishing ) || got.Board != BoardStandard || got.WinPoints != 10 { t.Errorf( "3 seats: %+v" , got ) }
	plain , _ := newGame( 3 )
	if plain.Fishing != nil || len( plain.Board.Grounds ) != 0 { t.Error( "fish in a base game" ) }
	view := state.ViewFor( 0 )
	if view.Board.Robber != -1 || len( view.Board.Grounds ) != 6 { t.Errorf( "view robber %d grounds %d" , view.Board.Robber , len( view.Board.Grounds ) ) }
}

// T-7.2: a second settlement on a ground or the lake draws one token.
func TestFishingSetupBonus( t *testing.T ) {
	state , rng := fishingGame( 3 )
	playSetupWith( t , state , rng , func( legal []int ) int {
		for _ , vertex := range legal {
			if state.fishCorner( vertex ) { return vertex }
		}
		return legal[ 0 ]
	} )
	for seat , player := range state.Players {
		held := len( player.Fish )
		if state.Fishing.Boot == seat { held++ }
		if held != 1 { t.Errorf( "seat %d drew %d tokens" , seat , held ) }
	}
	if len( fishTokensHeld( state ) ) != 30 { t.Errorf( "tokens %v" , fishTokensHeld( state ) ) }
}

// playSetupWith plays the setup, settling where pick says and putting the
// first legal road.
func playSetupWith( t *testing.T , state *State , rng *rand.Rand , pick func( []int ) int ) {
	t.Helper()
	for step := 0; step < 1000 && state.Phase != PhaseRoll; step++ {
		actor := state.Actor
		legal := state.ViewFor( actor ).Legal
		if state.Phase == PhaseSetupSettlement {
			apply( t , state , rng , actor , Action{ Type: ActBuildSettlement , Vertex: pick( legal.Settlements ) } )
		} else {
			apply( t , state , rng , actor , Action{ Type: ActBuildRoad , Edge: legal.Roads[ 0 ] } )
		}
	}
}

// T-7.3: a ground pays a token per settlement and two per city on its
// number; the lake pays on 2, 3, 11, 12 unless the bandit is on it.
func TestFishProduction( t *testing.T ) {
	state , _ := fishingMain( 3 )
	ground := state.Board.Grounds[ 0 ]
	settle( state , 1 , ground.Vertices[ 0 ] , false )
	settle( state , 2 , ground.Vertices[ 2 ] , true )
	state.produceFish( newRng() , ground.Number )
	if len( state.Players[ 1 ].Fish ) + boots( state , 1 ) != 1 || len( state.Players[ 2 ].Fish ) + boots( state , 2 ) != 2 {
		t.Errorf( "drew %v and %v" , state.Players[ 1 ].Fish , state.Players[ 2 ].Fish )
	}
	// The lake.
	lake := lakeIndex( state )
	corner := state.Board.Hexes[ lake ].Vertices[ 0 ]
	settle( state , 0 , corner , false )
	before := len( state.Players[ 0 ].Fish ) + boots( state , 0 )
	state.produceFish( newRng() , 11 )
	if got := len( state.Players[ 0 ].Fish ) + boots( state , 0 ); got != before + 1 { t.Errorf( "lake paid %d" , got - before ) }
	state.Board.Robber = lake
	state.produceFish( newRng() , 11 )
	if got := len( state.Players[ 0 ].Fish ) + boots( state , 0 ); got != before + 1 { t.Errorf( "the bandit on the lake let %d through" , got - before - 1 ) }
	if state.produceFish( newRng() , 7 ); len( state.Players[ 1 ].Fish ) + boots( state , 1 ) != 1 { t.Error( "a 7 paid fish" ) }
	if len( fishTokensHeld( state ) ) != 30 { t.Errorf( "tokens %v" , fishTokensHeld( state ) ) }
}

func boots( state *State , seat int ) ( count int ) {
	if state.Fishing.Boot == seat { count = 1 }
	return
}

// A roll of the dice pays fish through the whole move, with the log entry
// private to the drawer.
func TestFishRoll( t *testing.T ) {
	state , _ := fishingMain( 3 )
	ground := state.Board.Grounds[ 0 ]
	settle( state , 1 , ground.Vertices[ 1 ] , true )
	state.Phase , state.Rolled = PhaseRoll , false
	rng := rngRolling( t , ground.Number )
	state.Fishing.Pile = append( []int{ 2 , 3 } , state.Fishing.Pile... )
	apply( t , state , rng , 0 , Action{ Type: ActRoll } )
	if !sameInts( state.Players[ 1 ].Fish , []int{ 2 , 3 } ) { t.Fatalf( "seat 1 holds %v" , state.Players[ 1 ].Fish ) }
	other , mine := state.ViewFor( 0 ) , state.ViewFor( 1 )
	if other.Players[ 1 ].FishCount != 2 || other.Players[ 1 ].Fish != nil { t.Errorf( "a rival sees %+v" , other.Players[ 1 ] ) }
	if !sameInts( mine.Players[ 1 ].Fish , []int{ 2 , 3 } ) { t.Errorf( "the holder sees %v" , mine.Players[ 1 ].Fish ) }
	for _ , entry := range other.Log {
		if entry.Kind == "fish" && entry.Private != nil { t.Error( "a rival sees the fish drawn" ) }
	}
}

// At the limit a player swaps their smallest token once a turn, then stops.
func TestFishLimit( t *testing.T ) {
	state , _ := fishingMain( 3 )
	state.Players[ 0 ].Fish = []int{ 1 , 1 , 2 , 2 , 2 , 3 , 3 }
	state.Fishing.Pile = []int{ 3 , 3 , 3 }
	got , _ := state.giveFish( nil , 0 , 3 )
	if !sameInts( got , []int{ 3 } ) || !sameInts( state.Players[ 0 ].Fish , []int{ 1 , 2 , 2 , 2 , 3 , 3 , 3 } ) { t.Errorf( "got %v, hold %v" , got , state.Players[ 0 ].Fish ) }
	if !sameInts( state.Fishing.Spent , []int{ 1 } ) || len( state.Fishing.Pile ) != 2 { t.Errorf( "spent %v pile %v" , state.Fishing.Spent , state.Fishing.Pile ) }
	if got , _ = state.giveFish( nil , 0 , 1 ); len( got ) != 0 { t.Errorf( "swapped twice in a turn: %v" , got ) }
	state.TurnNo++
	if got , _ = state.giveFish( nil , 0 , 1 ); len( got ) != 1 { t.Error( "no swap on the next turn" ) }
	// The boot does not count toward the limit.
	state.TurnNo++
	state.Fishing.Pile = []int{ bootToken }
	state.giveFish( nil , 0 , 1 )
	if state.Fishing.Boot != 0 || len( state.Players[ 0 ].Fish ) != 7 { t.Errorf( "boot %d fish %v" , state.Fishing.Boot , state.Players[ 0 ].Fish ) }
}

// An empty pile takes the spent tokens back.
func TestFishPileRefills( t *testing.T ) {
	state , _ := fishingMain( 3 )
	state.Fishing.Pile , state.Fishing.Spent = nil , []int{ 2 , 3 }
	got , _ := state.giveFish( newRng() , 1 , 3 )
	if len( got ) != 2 || len( state.Fishing.Spent ) != 0 { t.Errorf( "got %v spent %v" , got , state.Fishing.Spent ) }
}

// Fish pay with the least waste, then the fewest tokens.
func TestPayFish( t *testing.T ) {
	cases := []struct {
		tokens []int
		price  int
		want   []int
		ok     bool
	}{
		{ []int{ 1 , 1 , 3 } , 2 , []int{ 0 , 1 } , true } ,
		{ []int{ 1 , 2 , 3 } , 2 , []int{ 1 } , true } ,
		{ []int{ 3 , 3 } , 4 , []int{ 0 , 1 } , true } ,
		{ []int{ 1 , 2 , 2 , 3 } , 7 , []int{ 1 , 2 , 3 } , true } ,
		{ []int{ 1 , 2 } , 4 , nil , false } ,
	}
	for _ , c := range cases {
		got , ok := payFish( c.tokens , c.price )
		if ok != c.ok || ( ok && !sameInts( got , c.want ) ) { t.Errorf( "pay %d from %v: %v %v" , c.price , c.tokens , got , ok ) }
	}
}

// T-7.5: each purchase does what it says and costs the tokens it uses.
func TestSpendFish( t *testing.T ) {
	state , rng := fishingMain( 3 )
	player := &state.Players[ 0 ]
	// The bandit off the island, and not twice.
	state.Board.Robber = 3
	player.Fish = []int{ 1 , 1 , 3 }
	apply( t , state , rng , 0 , Action{ Type: ActSpendFish , Fish: FishRobber } )
	if state.Board.Robber != -1 || !sameInts( player.Fish , []int{ 3 } ) { t.Errorf( "robber %d fish %v" , state.Board.Robber , player.Fish ) }
	refused( t , state , rng , 0 , Action{ Type: ActSpendFish , Fish: FishRobber } )
	// A card from a rival.
	state.Players[ 1 ].Hand = Res{ 0 , 0 , 1 }
	apply( t , state , rng , 0 , Action{ Type: ActSpendFish , Fish: FishSteal , Target: 1 } )
	if player.Hand[ Wool ] != 1 || state.Players[ 1 ].Hand.Total() != 0 || len( player.Fish ) != 0 { t.Errorf( "steal: hand %v fish %v" , player.Hand , player.Fish ) }
	refused( t , state , rng , 0 , Action{ Type: ActSpendFish , Fish: FishSteal , Target: 1 } )
	// A resource from the bank.
	player.Fish = []int{ 2 , 2 }
	refused( t , state , rng , 0 , Action{ Type: ActSpendFish , Fish: FishResource , Resource: "gold" } )
	apply( t , state , rng , 0 , Action{ Type: ActSpendFish , Fish: FishResource , Resource: "ore" } )
	if player.Hand[ Ore ] != 1 || state.Bank[ Ore ] != 18 { t.Errorf( "resource: hand %v bank %v" , player.Hand , state.Bank ) }
	// A free road beside a settlement.
	vertex := state.Board.Hexes[ 9 ].Vertices[ 0 ]
	settle( state , 0 , vertex , false )
	edge := state.Board.Vertices[ vertex ].Edges[ 0 ]
	player.Fish = []int{ 3 , 3 }
	refused( t , state , rng , 0 , Action{ Type: ActSpendFish , Fish: FishRoad , Edge: state.Board.Hexes[ 0 ].Vertices[ 0 ] } )
	apply( t , state , rng , 0 , Action{ Type: ActSpendFish , Fish: FishRoad , Edge: edge } )
	if state.Board.Edges[ edge ].Owner != 0 || player.Roads != PiecesRoads - 1 || player.Hand.Total() != 2 { t.Errorf( "road: owner %d roads %d hand %v" , state.Board.Edges[ edge ].Owner , player.Roads , player.Hand ) }
	// A development card, kept from the others in the log.
	player.Fish = []int{ 3 , 3 , 1 }
	deck := len( state.Deck )
	apply( t , state , rng , 0 , Action{ Type: ActSpendFish , Fish: FishCard } )
	if len( player.Dev ) != 1 || len( state.Deck ) != deck - 1 || len( player.Fish ) != 0 { t.Errorf( "card: dev %v fish %v" , player.Dev , player.Fish ) }
	if entry := state.ViewFor( 1 ).Log; entry[ len( entry ) - 1 ].Private != nil { t.Error( "rivals see the card" ) }
	// Too few fish, not on your turn, nor in a base game.
	player.Fish = []int{ 1 }
	refused( t , state , rng , 0 , Action{ Type: ActSpendFish , Fish: FishRobber } )
	state.Players[ 1 ].Fish = []int{ 3 , 3 , 3 }
	refused( t , state , rng , 1 , Action{ Type: ActSpendFish , Fish: FishCard } )
	base , rng2 := mainGame( 3 )
	refused( t , base , rng2 , 0 , Action{ Type: ActSpendFish , Fish: FishRobber } )
}

// Fish may be spent before the roll, but not while the bandit is moving.
func TestFishTiming( t *testing.T ) {
	state , rng := fishingMain( 3 )
	state.Phase , state.Rolled = PhaseRoll , false
	state.Board.Robber = 2
	state.Players[ 0 ].Fish = []int{ 2 }
	if legal := state.ViewFor( 0 ).Legal; !sameStrings( legal.FishBuys , []string{ FishRobber } ) { t.Errorf( "before the roll: %v" , legal.FishBuys ) }
	apply( t , state , rng , 0 , Action{ Type: ActSpendFish , Fish: FishRobber } )
	state.Phase = PhaseRobber
	state.Players[ 0 ].Fish = []int{ 3 }
	refused( t , state , rng , 0 , Action{ Type: ActSpendFish , Fish: FishSteal , Target: 1 } )
	if legal := state.ViewFor( 0 ).Legal; len( legal.FishBuys ) != 0 { t.Errorf( "while robbing: %v" , legal.FishBuys ) }
}

func sameStrings( a []string , b []string ) ( result bool ) {
	if len( a ) != len( b ) { return }
	for i := range a {
		if a[ i ] != b[ i ] { return }
	}
	result = true
	return
}

// T-7.4: the boot raises its holder's target, and goes only to a player
// with at least as many public points.
func TestOldBoot( t *testing.T ) {
	state , rng := fishingMain( 3 )
	state.Fishing.Boot = 0
	for _ , hex := range []int{ 0 , 4 , 8 , 12 , 16 } { settle( state , 0 , state.Board.Hexes[ hex ].Vertices[ 0 ] , false ) }
	state.LongestRoad , state.LargestArmy = 0 , 0
	// 5 settlements and 2 awards make 9; a hidden point makes 10.
	addDev( state , 0 , 1 , VictoryPoint )
	if state.Points( 0 , true ) != 10 { t.Fatalf( "%d points" , state.Points( 0 , true ) ) }
	if state.wins( 0 ) { t.Error( "won at 10 with the boot" ) }
	addDev( state , 0 , 1 , VictoryPoint )
	if !state.wins( 0 ) { t.Error( "did not win at 11 with the boot" ) }
	// Seat 0 leads alone: it cannot pass the boot.
	if targets := state.bootTargets( 0 ); len( targets ) != 0 { t.Errorf( "passes to %v" , targets ) }
	refused( t , state , rng , 0 , Action{ Type: ActPassBoot , Target: 1 } )
	// Level with seat 1 (hidden cards aside), it can.
	state.Players[ 0 ].Dev = nil
	state.LongestRoad , state.LargestArmy = -1 , -1
	settle( state , 1 , state.Board.Hexes[ 18 ].Vertices[ 3 ] , true )
	for _ , hex := range []int{ 13 , 1 , 2 } { settle( state , 1 , state.Board.Hexes[ hex ].Vertices[ 3 ] , false ) }
	if state.Points( 1 , false ) != state.Points( 0 , false ) { t.Fatalf( "points %d and %d" , state.Points( 0 , false ) , state.Points( 1 , false ) ) }
	if targets := state.bootTargets( 0 ); !sameInts( targets , []int{ 1 } ) { t.Errorf( "targets %v" , targets ) }
	apply( t , state , rng , 0 , Action{ Type: ActPassBoot , Target: 1 } )
	if state.Fishing.Boot != 1 || !state.ViewFor( 2 ).Players[ 1 ].Boot { t.Error( "the boot did not move" ) }
	refused( t , state , rng , 0 , Action{ Type: ActPassBoot , Target: 2 } )
}

// Bot games of Fishing on Catan finish, never losing or making a token, and
// the bots spend fish now and then.
func TestFishingBotGames( t *testing.T ) {
	spent , passed := 0 , 0
	for seed := uint64( 1 ); seed <= 10; seed++ {
		rng := rand.New( rand.NewPCG( seed , 77 ) )
		seats := 3 + int( seed % 2 )
		state := New( rng , seatList( seats ) , Options{ Board: BoardStandard , Scenarios: []string{ ScenarioFishing } , Events: seed % 3 == 0 , FriendlyRobber: seed % 4 == 0 , Ports: seed % 5 == 0 } )
		bots := make( []bool , seats )
		for i := range bots { bots[ i ] = true }
		for moves := 0; state.Phase != PhaseFinished; moves++ {
			if moves > arenaMoveLimit { t.Fatalf( "seed %d: no winner after %d turns" , seed , state.TurnNo ) }
			seat , action , ok := BotNext( state , bots )
			if !ok { t.Fatalf( "seed %d: nobody has a move in %s" , seed , state.Phase ) }
			if err := Apply( state , rng , seat , action ); err != nil {
				t.Fatalf( "seed %d turn %d: seat %d refused %+v: %v" , seed , state.TurnNo , seat , action , err )
			}
			if action.Type == ActSpendFish { spent++ }
			if action.Type == ActPassBoot { passed++ }
			if held := fishTokensHeld( state ); len( held ) != 30 { t.Fatalf( "seed %d: %d tokens" , seed , len( held ) ) }
			for i , player := range state.Players {
				if len( player.Fish ) > FishLimit { t.Fatalf( "seed %d: seat %d holds %d tokens" , seed , i , len( player.Fish ) ) }
			}
			if err := tradersSound( state ); err != nil { t.Fatalf( "seed %d: %v" , seed , err ) }
		}
		if !state.wins( state.Winner ) { t.Errorf( "seed %d: winner %d has %d points" , seed , state.Winner , state.Points( state.Winner , true ) ) }
	}
	if spent == 0 { t.Error( "no bot ever spent fish" ) }
	t.Logf( "%d purchases and %d boot passes in 10 games" , spent , passed )
}
