package engine

import (
	flag "flag"
	fmt "fmt"
	reflect "reflect"
	sort "sort"
	strconv "strconv"
	strings "strings"
	sync "sync"
	testing "testing"
	time "time"
)

// The arena's command line. scripts/arena.sh passes its arguments here; a
// plain `go test` runs only a small smoke game set.
var (
	arenaA     = flag.String( "arena.a" , "" , "first profile (default: default)" )
	arenaB     = flag.String( "arena.b" , "" , "second profile (default: simple)" )
	arenaAll   = flag.Bool( "arena.all" , false , "play every profile against -arena.a (or default)" )
	arenaGames = flag.Int( "arena.games" , 0 , "games each way round (0: a quick smoke test)" )
	arenaSeats = flag.Int( "arena.seats" , 4 , "seats, 2-6" )
	arenaBoard = flag.String( "arena.board" , "" , "standard, large or huge (default: for the seats)" )
	arenaSea   = flag.String( "arena.sea" , "" , "a sea map (sea_modes.go); empty is the base game" )
	arenaScene = flag.String( "arena.scenario" , "" , "a scenario, such as fishing, rivers or trains, or two with a comma between (combinations.go)" )
	arenaCities = flag.Bool( "arena.cities" , false , "play Cities & Knights" )
	arenaWin   = flag.Int( "arena.points" , 0 , "points to win (default 10, 13 with -arena.cities)" )
	arenaSeed  = flag.Uint64( "arena.seed" , 1 , "first game's seed" )
	arenaList  = flag.Bool( "arena.list" , false , "list the profiles and stop" )
)

func arenaProfile( t *testing.T , name string , fallback string ) ( profile BotProfile ) {
	t.Helper()
	if name == "" { name = fallback }
	// A name may change fields of its own, for tuning: default:PlanPoint=60,PlanCard=20
	name , changes , _ := strings.Cut( name , ":" )
	profile , found := BotProfiles[ name ]
	if found && changes != "" {
		for _ , change := range strings.Split( changes , "," ) {
			field , value , _ := strings.Cut( change , "=" )
			target := reflect.ValueOf( &profile ).Elem().FieldByName( field )
			if !target.IsValid() { t.Fatalf( "a profile has no field %q" , field ) }
			switch target.Kind() {
			case reflect.Bool:
				target.SetBool( value == "true" )
			case reflect.Int:
				number , err := strconv.Atoi( value )
				if err != nil { t.Fatalf( "%s: %v" , field , err ) }
				target.SetInt( int64( number ) )
			default:
				t.Fatalf( "%s is not a number or a switch" , field )
			}
		}
		profile.Name = changes
	}
	if !found { t.Fatalf( "no profile %q; profiles: %s" , name , strings.Join( BotProfileNames() , ", " ) ) }
	return
}

func TestArena( t *testing.T ) {
	if *arenaList {
		for _ , name := range BotProfileNames() { fmt.Printf( "  %-14s %s\n" , name , BotProfiles[ name ].About ) }
		return
	}
	smoke := *arenaGames == 0
	var heard sync.Mutex
	told := 0
	arenaRefused = func( seed uint64 , state *State , seat int , action Action , err error ) {
		heard.Lock()
		defer heard.Unlock()
		if told++; told <= 5 { t.Logf( "seed %d turn %d: seat %d refused %+v: %v" , seed , state.TurnNo , seat , action , err ) }
	}
	defer func() { arenaRefused = nil }()
	games := *arenaGames
	if smoke { games = 6 }
	options := Options{}
	if *arenaBoard != "" || *arenaWin != 0 || *arenaSea != "" || *arenaCities || *arenaScene != "" {
		if *arenaSea != "" && !ValidSea( *arenaSea ) { t.Fatalf( "no sea map %q; maps: %s" , *arenaSea , strings.Join( SeaMaps , ", " ) ) }
		options = SeaOptions( *arenaSeats , *arenaSea )
		if *arenaCities && *arenaSea != "" {
			options = CitiesSeaOptions( *arenaSeats , *arenaSea )
		} else if *arenaCities {
			options = CitiesOptions( *arenaSeats )
		}
		if *arenaScene != "" {
			options.Scenarios = strings.Split( *arenaScene , "," )
			for _ , id := range options.Scenarios {
				if !ValidScenario( id ) { t.Fatalf( "no scenario %q" , id ) }
			}
			if reason := Clash( options , *arenaSeats ); reason != "" { t.Fatal( reason ) }
			options.WinPoints = UsualPoints( options )
		}
		if *arenaBoard != "" { options.Board = *arenaBoard }
		if *arenaWin != 0 { options.WinPoints = *arenaWin }
	}
	base := arenaProfile( t , *arenaA , DefaultBot.Name )
	rivals := []BotProfile{ arenaProfile( t , *arenaB , "simple" ) }
	if *arenaAll {
		rivals = nil
		for _ , name := range BotProfileNames() {
			if name != base.Name { rivals = append( rivals , BotProfiles[ name ] ) }
		}
	}
	type row struct {
		result ArenaResult
		edge   float64
	}
	rows := []row{}
	for _ , rival := range rivals {
		start := time.Now()
		result := Arena( ArenaConfig{ A: base , B: rival , Games: games , Seats: *arenaSeats , Options: options , Seed: *arenaSeed } )
		if result.Refusals > 0 || result.Stalled > 0 { t.Errorf( "%s vs %s: %d refused moves, %d stalled games" , base.Name , rival.Name , result.Refusals , result.Stalled ) }
		if !smoke { fmt.Print( result.Report() + fmt.Sprintf( "  (%s; %s)\n\n" , time.Since( start ).Round( time.Second ) , rival.About ) ) }
		rows = append( rows , row{ result , result.BAlone.Rate - result.AAlone.Rate } )
	}
	if smoke || len( rows ) < 2 { return }
	// A summary, the rivals that did best against the base first.
	sort.SliceStable( rows , func( i int , j int ) bool { return rows[ i ].edge > rows[ j ].edge } )
	fmt.Printf( "Summary vs %s (%d games each way, %d seats). edge = rival alone - %s alone, in points of win rate:\n" , base.Name , games , *arenaSeats , base.Name )
	for _ , r := range rows {
		fmt.Printf( "  %-14s edge %+6.1f   %-24s  rival alone %5.1f%%, %s alone %5.1f%%\n" ,
			r.result.BAlone.Profile , r.edge * 100 , r.result.Verdict() , r.result.BAlone.Rate * 100 , base.Name , r.result.AAlone.Rate * 100 )
	}
}

func TestWilson( t *testing.T ) {
	low , high := wilson( 50 , 100 )
	if low < 0.40 || low > 0.41 || high < 0.59 || high > 0.60 { t.Fatalf( "wilson(50,100) = %.3f..%.3f" , low , high ) }
}

func TestArenaSidesUseTheirProfiles( t *testing.T ) {
	// A bot that never trades and holds knights against itself: a profile
	// against itself must come out even, within luck, and every game finish.
	result := Arena( ArenaConfig{ A: DefaultBot , B: DefaultBot , Games: 12 , Seats: 3 , Seed: 7 } )
	if result.AAlone.Games != 12 || result.BAlone.Games != 12 { t.Fatalf( "games %d/%d" , result.AAlone.Games , result.BAlone.Games ) }
	// Same profile, same seeds, same seat: both ways round are the same games.
	if result.AAlone.Wins != result.BAlone.Wins { t.Fatalf( "mirror games differ: %d vs %d wins" , result.AAlone.Wins , result.BAlone.Wins ) }
	if result.Stalled > 0 || result.Refusals > 0 { t.Fatalf( "stalled %d refused %d" , result.Stalled , result.Refusals ) }
}
