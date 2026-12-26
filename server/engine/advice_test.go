package engine

import (
	json "encoding/json"
	fmt "fmt"
	rand "math/rand/v2"
	reflect "reflect"
	slices "slices"
	strings "strings"
	sync "sync"
	testing "testing"
	time "time"
)

// reshuffled is state with everything seat cannot see dealt anew: what the
// rivals hold, and what lies in the decks. Hand sizes stay as they are.
func reshuffled( t *testing.T , state *State , seat int , rng *rand.Rand ) ( result *State ) {
	t.Helper()
	result = copyOf( t , state )
	result.Log = state.Log
	cards , devs , progress , fish := []int{} , []string{} , []string{} , []int{}
	for other := range result.Players {
		if other == seat { continue }
		player := &result.Players[ other ]
		for r , count := range player.Hand {
			for ; count > 0; count-- { cards = append( cards , r ) }
		}
		for _ , card := range player.Dev { devs = append( devs , card.Kind ) }
		progress , fish = append( progress , player.Progress... ) , append( fish , player.Fish... )
	}
	devs = append( devs , result.Deck... )
	rng.Shuffle( len( cards ) , func( i int , j int ) { cards[ i ] , cards[ j ] = cards[ j ] , cards[ i ] } )
	rng.Shuffle( len( devs ) , func( i int , j int ) { devs[ i ] , devs[ j ] = devs[ j ] , devs[ i ] } )
	rng.Shuffle( len( progress ) , func( i int , j int ) { progress[ i ] , progress[ j ] = progress[ j ] , progress[ i ] } )
	rng.Shuffle( len( fish ) , func( i int , j int ) { fish[ i ] , fish[ j ] = fish[ j ] , fish[ i ] } )
	rng.Shuffle( len( result.FogHexes ) , func( i int , j int ) { result.FogHexes[ i ] , result.FogHexes[ j ] = result.FogHexes[ j ] , result.FogHexes[ i ] } )
	for other := range result.Players {
		if other == seat { continue }
		player := &result.Players[ other ]
		total := player.Hand.Total()
		player.Hand = Res{}
		for _ , r := range cards[ :total ] { player.Hand[ r ]++ }
		cards = cards[ total: ]
		for i := range player.Dev { player.Dev[ i ].Kind , devs = devs[ 0 ] , devs[ 1: ] }
		for i := range player.Progress { player.Progress[ i ] , progress = progress[ 0 ] , progress[ 1: ] }
		for i := range player.Fish { player.Fish[ i ] , fish = fish[ 0 ] , fish[ 1: ] }
	}
	result.Deck = devs
	return
}

// Whole games on every kind of table, with advice asked for at each step: there
// is always some, each move in it is allowed, it leaves the game alone, and it
// does not change with what the seat cannot see.
func TestAdvice( t *testing.T ) {
	var lock sync.Mutex
	seen , longest , asked , spent := map[ string ]int{} , time.Duration( 0 ) , 0 , time.Duration( 0 )
	t.Run( "tables" , func( t *testing.T ) {
		for index , table := range moveTables() {
			t.Run( fmt.Sprintf( "%d-%s" , index , strings.Join( table.options.Scenarios , "+" ) ) , func( t *testing.T ) {
				t.Parallel()
				rng := rand.New( rand.NewPCG( uint64( index ) + 1 , 78 ) )
				state := New( rng , seatList( table.seats ) , table.options )
				bots := make( []bool , table.seats )
				for i := range bots { bots[ i ] = true }
				for n := 0; n < *movesLength && state.Phase != PhaseFinished && !t.Failed(); n++ {
					seat , action , _ := BotNext( state , bots )
					before , _ := json.Marshal( state )
					start := time.Now()
					advice := state.Advice( seat , 3 )
					took := time.Since( start )
					after , _ := json.Marshal( state )
					where := fmt.Sprintf( "%+v, move %d in %s (%s)" , table.options , n , state.Phase , action.Type )
					if string( before ) != string( after ) { t.Fatalf( "%s: advice changed the game" , where ) }
					if len( advice ) == 0 || len( advice ) > 3 { t.Fatalf( "%s: %d pieces of advice" , where , len( advice ) ) }
					for _ , one := range advice {
						for _ , why := range one.Reasons {
							if !slices.Contains( ReasonKinds , why.Kind ) { t.Errorf( "%s: reason %q" , where , why.Kind ) }
						}
						if one.Move.Args == nil {
							if len( one.Reasons ) == 0 { t.Errorf( "%s: waiting without a reason" , where ) }
							continue
						}
						if len( one.Move.Needs ) > 0 { t.Errorf( "%s: %+v is open-ended" , where , one ) }
						if err := Apply( copyOf( t , state ) , rand.New( rand.NewPCG( 1 , uint64( n ) ) ) , seat , actionOf( t , one.Move.Args ) ); err != nil { t.Errorf( "%s: advised %v, refused: %v" , where , one.Move.Args , err ) }
					}
					// Where a card shows the seat a rival's hand, or a rival has
					// agreed to a trade, it does know something of what they hold.
					if choice := state.choiceOf( seat ); state.Trade == nil && ( choice == nil || ( choice.Kind != ChoiceDues && choice.Kind != ChoiceSpy ) ) {
						if other := reshuffled( t , state , seat , rng ).Advice( seat , 3 ); !reflect.DeepEqual( advice , other ) { t.Errorf( "%s: advice\n%+v\nturns on hidden cards:\n%+v" , where , advice , other ) }
					}
					lock.Lock()
					for _ , one := range advice {
						for _ , why := range one.Reasons { seen[ why.Kind ]++ }
						if len( one.Reasons ) == 0 { seen[ "none for " + fmt.Sprint( one.Move.Args[ "type" ] ) ]++ }
					}
					longest , asked , spent = max( longest , took ) , asked + 1 , spent + took
					lock.Unlock()
					if err := Apply( state , rng , seat , action ); err != nil {
						if err = Apply( state , rng , seat , BotFallback( state , seat ) ); err != nil { t.Fatalf( "%s: %v" , where , err ) }
					}
				}
			} )
		}
	} )
	t.Logf( "asked %d times, longest %v, average %v, reasons %v" , asked , longest , spent / time.Duration( max( asked , 1 ) ) , seen )
}

// A hand one ore short of a city: save for it, and say what is missing.
func TestAdviceSavesForACity( t *testing.T ) {
	state , _ := mainGame( 3 )
	seat := state.Actor
	settle( state , seat , state.botSetupSettlement( &DefaultBot , seat ) , false )
	state.Players[ seat ].Hand = CostCity.Minus( one( Ore , 1 ) )
	for _ , one := range state.Advice( seat , 10 ) {
		if one.Goal != ActBuildCity || one.Move.Args != nil && one.Move.Args[ "type" ] == ActBuildCity { continue }
		for _ , why := range one.Reasons {
			if why.Kind == ReasonShort && why.Cards[ Ore ] == 1 && why.Cards.Total() == 1 { return }
		}
	}
	t.Fatalf( "%+v" , state.Advice( seat , 10 ) )
}

func TestAdviceIsForTheSeatToMove( t *testing.T ) {
	state , _ := mainGame( 3 )
	if got := state.Advice( ( state.Actor + 1 ) % 3 , 3 ); len( got ) > 0 { t.Errorf( "a waiting player got %+v" , got ) }
	if got := state.Advice( -1 , 3 ); len( got ) > 0 { t.Errorf( "a spectator got %+v" , got ) }
	if got := state.Advice( state.Actor , 1 ); len( got ) != 1 { t.Errorf( "%d pieces of advice, asked for 1" , len( got ) ) }
}
