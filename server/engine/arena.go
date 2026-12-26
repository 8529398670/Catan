package engine

import (
	fmt "fmt"
	math "math"
	rand "math/rand/v2"
	runtime "runtime"
	strings "strings"
	sync "sync"
)

// The arena plays bot profiles against each other to measure which plays
// better. Each comparison of A and B is played both ways round on the same
// boards: A in one seat against B in all the others, then B in one seat
// against A. The lone seat moves round the table game by game so no profile
// gets the first move more often. With N seats a profile no better than the
// rest wins 1/N of the games it plays alone; the report shows each win rate
// with a 95% interval, so a difference that is only luck is visible as such.
//
// Run it with scripts/arena.sh (see that file for the options).

// ArenaConfig is one comparison.
type ArenaConfig struct {
	A       BotProfile
	B       BotProfile
	Games   int     // games each way round
	Seats   int     // 2-6
	Options Options // the house rules; zero is the defaults for Seats
	Seed    uint64  // game i uses Seed+i, the same board both ways round
	Workers int     // games played at once; 0 is one per CPU
}

// ArenaSide is how the profile playing alone did.
type ArenaSide struct {
	Profile string  `json:"profile"`
	Games   int     `json:"games"`
	Wins    int     `json:"wins"`
	Rate    float64 `json:"rate"`
	Low     float64 `json:"low"`  // 95% interval, Wilson
	High    float64 `json:"high"`
	Points  float64 `json:"points"` // average final points, hidden cards included
}

// ArenaResult is a finished comparison.
type ArenaResult struct {
	Seats    int       `json:"seats"`
	Fair     float64   `json:"fair"` // 1/Seats: the rate of a profile no better than the rest
	AAlone   ArenaSide `json:"a_alone"`
	BAlone   ArenaSide `json:"b_alone"`
	Turns    float64   `json:"turns"`    // average turns a game
	Stalled  int       `json:"stalled"`  // games that hit the move limit with no winner
	Refusals int       `json:"refusals"` // bot moves the rules refused (should be 0)
}

// arenaMoveLimit stops a game that has gone on far too long.
const arenaMoveLimit = 30000

// arenaRefused, when set, hears of every bot move the rules refuse.
var arenaRefused func( seed uint64 , state *State , seat int , action Action , err error )

// arenaGame is one game's outcome for the lone seat.
type arenaGame struct {
	won      bool
	points   int
	turns    int
	stalled  bool
	refusals int
}

// ArenaPlay plays one game with these profiles and reports how the seat
// alone did.
func arenaPlay( seed uint64 , profiles []*BotProfile , alone int , options Options ) ( result arenaGame ) {
	rng := rand.New( rand.NewPCG( seed , seed ^ 0x9e3779b97f4a7c15 ) )
	seats := make( []SeatInfo , len( profiles ) )
	for i := range seats { seats[ i ] = SeatInfo{ UserID: uint64( i + 1 ) , Name: profiles[ i ].Name , Color: i , Bot: true } }
	state := New( rng , seats , options )
	for moves := 0; state.Phase != PhaseFinished; moves++ {
		if moves >= arenaMoveLimit {
			result.stalled = true
			break
		}
		seat , action , ok := BotNextWith( state , profiles )
		if !ok {
			result.stalled = true
			break
		}
		if err := Apply( state , rng , seat , action ); err != nil {
			result.refusals++
			if arenaRefused != nil { arenaRefused( seed , state , seat , action , err ) }
			if err = Apply( state , rng , seat , BotFallback( state , seat ) ); err != nil {
				result.stalled = true
				break
			}
		}
	}
	result.won = state.Winner == alone
	result.points = state.Points( alone , true )
	result.turns = state.TurnNo
	return
}

// Arena runs a comparison.
func Arena( config ArenaConfig ) ( result ArenaResult ) {
	seats := config.Seats
	if seats < 2 { seats = 4 }
	workers := config.Workers
	if workers <= 0 { workers = runtime.NumCPU() }
	result.Seats = seats
	result.Fair = 1 / float64( seats )
	type job struct {
		index int
		aAlone bool
	}
	games := make( []arenaGame , config.Games * 2 )
	jobs := make( chan job )
	var wait sync.WaitGroup
	for w := 0; w < workers; w++ {
		wait.Add( 1 )
		go func() {
			defer wait.Done()
			for j := range jobs {
				alone := j.index % seats
				lone , rest := &config.B , &config.A
				if j.aAlone { lone , rest = &config.A , &config.B }
				profiles := make( []*BotProfile , seats )
				for s := range profiles { profiles[ s ] = rest }
				profiles[ alone ] = lone
				slot := j.index * 2
				if !j.aAlone { slot++ }
				games[ slot ] = arenaPlay( config.Seed + uint64( j.index ) , profiles , alone , config.Options )
			}
		}()
	}
	for i := 0; i < config.Games; i++ {
		jobs <- job{ i , true }
		jobs <- job{ i , false }
	}
	close( jobs )
	wait.Wait()
	result.AAlone.Profile , result.BAlone.Profile = config.A.Name , config.B.Name
	turns := 0
	for slot , game := range games {
		side := &result.AAlone
		if slot % 2 == 1 { side = &result.BAlone }
		side.Games++
		if game.won { side.Wins++ }
		side.Points += float64( game.points )
		turns += game.turns
		if game.stalled { result.Stalled++ }
		result.Refusals += game.refusals
	}
	for _ , side := range []*ArenaSide{ &result.AAlone , &result.BAlone } {
		if side.Games == 0 { continue }
		side.Rate = float64( side.Wins ) / float64( side.Games )
		side.Low , side.High = wilson( side.Wins , side.Games )
		side.Points /= float64( side.Games )
	}
	if len( games ) > 0 { result.Turns = float64( turns ) / float64( len( games ) ) }
	return
}

// wilson is the 95% Wilson score interval for wins out of games.
func wilson( wins int , games int ) ( low float64 , high float64 ) {
	const z = 1.96
	n := float64( games )
	p := float64( wins ) / n
	center := ( p + z * z / ( 2 * n ) ) / ( 1 + z * z / n )
	spread := z * math.Sqrt( p * ( 1 - p ) / n + z * z / ( 4 * n * n ) ) / ( 1 + z * z / n )
	low , high = center - spread , center + spread
	return
}

// Verdict says in a few words which profile the numbers favour: "A better"
// only when A alone beats the fair rate and B alone falls short of it, each
// outside its interval in at least one direction.
func ( result ArenaResult ) Verdict() ( text string ) {
	a , b := result.AAlone , result.BAlone
	switch {
	case a.Low > result.Fair && b.High < result.Fair:
		text = a.Profile + " clearly better"
	case b.Low > result.Fair && a.High < result.Fair:
		text = b.Profile + " clearly better"
	case a.Low > result.Fair || b.High < result.Fair:
		text = a.Profile + " likely better"
	case b.Low > result.Fair || a.High < result.Fair:
		text = b.Profile + " likely better"
	default:
		text = "no clear difference"
	}
	return
}

// Report is the result as a few lines to read.
func ( result ArenaResult ) Report() ( text string ) {
	var out strings.Builder
	line := func( side ArenaSide , rest string ) {
		fmt.Fprintf( &out , "  %-14s alone vs %-14s won %4d/%-4d = %5.1f%%  (95%%: %4.1f-%4.1f%%)  avg %.1f pts\n" ,
			side.Profile , rest , side.Wins , side.Games , side.Rate * 100 , side.Low * 100 , side.High * 100 , side.Points )
	}
	fmt.Fprintf( &out , "%s vs %s, %d seats (fair share %.1f%%), %.0f turns a game\n" ,
		result.AAlone.Profile , result.BAlone.Profile , result.Seats , result.Fair * 100 , result.Turns )
	line( result.AAlone , result.BAlone.Profile )
	line( result.BAlone , result.AAlone.Profile )
	fmt.Fprintf( &out , "  verdict: %s" , result.Verdict() )
	if result.Stalled > 0 || result.Refusals > 0 { fmt.Fprintf( &out , "  [stalled %d, refused moves %d]" , result.Stalled , result.Refusals ) }
	out.WriteString( "\n" )
	text = out.String()
	return
}
