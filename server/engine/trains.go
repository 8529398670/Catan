package engine

import (
	math "math"
	rand "math/rand/v2"
	strings "strings"
)

// Merchant Trains (docs/spec/04, T-9), a scenario on the base island. A
// watering hole takes the desert's place in the middle of the island; the
// bigger island for five and six seats has two (T-12.5). A turn
// in which the player builds a settlement or a city earns a wagon; at the end
// of that turn everyone may bid cards (ballot) on where it goes. Wagons make
// up to three trains running out from each hole. A road under a wagon counts
// twice toward the longest route, and a building on a corner where two
// wagons meet is worth a point more.
//
// The trains are public and live in State.Trains; the board only knows the
// watering hole as a terrain.

// ScenarioTrains is the Options.Scenarios id for Merchant Trains.
const ScenarioTrains = "trains"

const (
	// WateringHole is a hex that replaces a desert: no number,
	// no production, and the bandit never stands on it.
	WateringHole = "watering_hole"
	// TrainsWagons is the wagons in the supply at the start, and
	// TrainsWagonsLarge those with five or six seats.
	TrainsWagons      = 22
	TrainsWagonsLarge = 33
	// TrainsWinPoints is the scenario's points to win, without the harbor
	// masters award.
	TrainsWinPoints = 12
	// WagonRoute is what a road under a wagon counts toward the longest
	// route, and WagonCorner how many wagons must meet at a corner for its
	// building to earn WagonBonus.
	WagonRoute  = 2
	WagonCorner = 2
	WagonBonus  = 1
)

// trainHoles is where the watering holes lie, by board coordinates: the middle
// of the 3-4 player island, or the two places of the 5-6 one (T-12.5).
var (
	trainHoles      = [][ 2 ]int{ { 0 , 0 } }
	trainHolesLarge = [][ 2 ]int{ { -2 , -3 } , { 2 , 3 } }
)

// trainStarts are a watering hole's corners a train starts at (T-9.4):
// upper left, upper right and bottom, as the hex numbers its corners.
var trainStarts = []int{ 5 , 1 , 3 }

// ChoiceBid is a seat's bid in a voting round: Give holds the cards (ballot)
// laid out (none is a pass) and Edge the location they vote for, one of
// Spots. ChoiceWagon is the seat that won the vote picking where the wagon
// goes: Edge, one of Spots.
const (
	ChoiceBid   = "bid"
	ChoiceWagon = "wagon"
)

// Train is one merchant train: its wagons from the watering hole outward, as
// edges, the start edge it began on, and the corner at its front, which the
// next wagon is laid from.
type Train struct {
	Start int   `json:"start"`
	Edges []int `json:"edges"`
	Front int   `json:"front"`
}

// Bid is one seat's part in a voting round: how many cards it laid out and
// the location they vote for (-1 for a pass).
type Bid struct {
	Seat  int `json:"seat"`
	Votes int `json:"votes"`
	Edge  int `json:"edge"`
}

// Trains is the table's side of the scenario: the start edges, three to a
// watering hole, the wagons left, the trains laid, whether the actor has
// earned a wagon this turn, and the bids of a voting round under way (nil
// when none is).
type Trains struct {
	Starts []int   `json:"starts"`
	Supply int     `json:"supply"`
	Trains []Train `json:"trains"`
	Earned bool    `json:"earned,omitempty"`
	Bids   []Bid   `json:"bids,omitempty"`
	// Due is the seats still to place a wagon after Catan for Two's vote, two
	// of them, and Barred the train the first went on when one seat places
	// both, -1 for none.
	Due    []int   `json:"due,omitempty"`
	Barred int     `json:"barred,omitempty"`
	// Cards is the two resources that are votes, filled in for a view.
	Cards  []string `json:"cards,omitempty"`
}

// NewTrainsBoard lays out the Merchant Trains island for this many seats: the
// watering holes in their places, the base hexes but the deserts at random
// round them, every number on them, and no bandit on the island until the
// first 7 or Knight.
func NewTrainsBoard( rng *rand.Rand , seats int ) ( board Board ) {
	size , holes := standardLayout , trainHoles
	if seats > ScenarioSeats { size , holes = largeLayout , trainHolesLarge }
	board = buildGrid( size.rows )
	board.Robber , board.Pirate = -1 , -1
	terrains := []string{}
	for _ , name := range []string{ Forest , Pasture , Fields , Hills , Mountains } {
		for i := 0; i < size.terrain[ name ]; i++ { terrains = append( terrains , name ) }
	}
	rng.Shuffle( len( terrains ) , func( i int , j int ) { terrains[ i ] , terrains[ j ] = terrains[ j ] , terrains[ i ] } )
	for i := range board.Hexes {
		for _ , hole := range holes {
			if board.Hexes[ i ].X == hole[ 0 ] && board.Hexes[ i ].Y == hole[ 1 ] { board.Hexes[ i ].Terrain = WateringHole }
		}
		if board.Hexes[ i ].Terrain == WateringHole { continue }
		board.Hexes[ i ].Terrain , terrains = terrains[ 0 ] , terrains[ 1: ]
	}
	placeNumbers( &board , rng , size.numbers )
	placeHarbors( &board , rng , size.harbors )
	return
}

// trains is whether the game is Merchant Trains.
func ( state *State ) trains() ( result bool ) {
	result = state.Options.Plays( ScenarioTrains ) && state.Trains != nil
	return
}

// startTrains finds the edges that lead away from each watering hole at its
// three start corners, and fills the supply.
func ( state *State ) startTrains() {
	board := &state.Board
	trains := &Trains{ Starts: []int{} , Supply: TrainsWagons , Trains: []Train{} }
	if len( state.Players ) > ScenarioSeats { trains.Supply = TrainsWagonsLarge }
	for i , hole := range board.Hexes {
		if hole.Terrain != WateringHole { continue }
		for _ , corner := range trainStarts {
			for _ , edge := range board.Vertices[ hole.Vertices[ corner ] ].Edges {
				if !has( board.Edges[ edge ].Hexes , i ) { trains.Starts = append( trains.Starts , edge ) }
			}
		}
	}
	state.Trains = trains
}

// wagons is which edges carry a wagon, nil outside the scenario.
func ( state *State ) wagons() ( on []bool ) {
	if !state.trains() { return }
	on = make( []bool , len( state.Board.Edges ) )
	for _ , train := range state.Trains.Trains {
		for _ , edge := range train.Edges { on[ edge ] = true }
	}
	return
}

// wagonCorner is how many wagons meet at vertex, given wagons().
func ( state *State ) wagonCorner( on []bool , vertex int ) ( count int ) {
	if on == nil { return }
	for _ , edge := range state.Board.Vertices[ vertex ].Edges {
		if on[ edge ] { count++ }
	}
	return
}

// trainPoints is what seat's buildings earn from the trains (T-9.5): a point
// for each that stands where two wagons meet, unless it is conquered (X-2).
func ( state *State ) trainPoints( seat int ) ( points int ) {
	on := state.wagons()
	if on == nil { return }
	for i , vertex := range state.Board.Vertices {
		if vertex.Owner == seat && !state.fallen( i ) && state.wagonCorner( on , i ) >= WagonCorner { points += WagonBonus }
	}
	return
}

// routeWorth is what the road on edge counts toward a route: twice under a
// wagon (T-9.5). on is wagons().
func routeWorth( on []bool , edge int ) ( worth int ) {
	worth = 1
	if on != nil && on[ edge ] { worth = WagonRoute }
	return
}

// trainEnds is where the next wagon of each train could go: the free edges at
// its front. A train with none is finished.
func ( state *State ) trainEnds( on []bool , train Train ) ( edges []int ) {
	edges = []int{}
	for _ , edge := range state.Board.Vertices[ train.Front ].Edges {
		if !on[ edge ] && !state.Board.closedSide( edge ) { edges = append( edges , edge ) }
	}
	return
}

// wagonSpots is every location a wagon may go now (T-9.4): the start edges no
// train has used and nothing lies on, and the ends of the unfinished trains.
// Empty when the supply is.
func ( state *State ) wagonSpots() ( spots []int ) {
	spots = []int{}
	if !state.trains() || state.Trains.Supply == 0 { return }
	on := state.wagons()
	for _ , train := range state.Trains.Trains {
		for _ , edge := range state.trainEnds( on , train ) {
			if !has( spots , edge ) { spots = append( spots , edge ) }
		}
	}
	for _ , start := range state.Trains.Starts {
		used := on[ start ]
		for _ , train := range state.Trains.Trains {
			if train.Start == start { used = true }
		}
		if !used && !has( spots , start ) { spots = append( spots , start ) }
	}
	return
}

// earnWagon marks a building put up in the action phase (T-9.2): the turn
// ends with a voting round.
func ( state *State ) earnWagon() {
	if state.trains() { state.Trains.Earned = true }
}

// startVote is endTurn's part: a voting round when a wagon was earned and has
// somewhere to go. It reports whether one began. The actor, who may have the
// paired part of a turn (T-12.5), counts as the active player in it.
func ( state *State ) startVote() ( started bool ) {
	if !state.trains() || !state.Trains.Earned { return }
	state.Trains.Earned = false
	if len( state.wagonSpots() ) == 0 { return }
	state.Trains.Bids = []Bid{}
	state.log( state.Actor , "vote" , nil )
	// With all five scenarios the knights and the wagon still move (X-11).
	after := StepEndTurn
	if state.ultimate() { after = PhaseMain }
	state.queue( StepVote , after )
	state.resume()
	started = true
	return
}

// ballot is the resources that are votes: wool and grain, or with Cities &
// Knights brick and wood (X-19), and with all five scenarios wool alone (X-11).
func ( state *State ) ballot() ( kinds []int ) {
	kinds = []int{ Wool , Grain }
	if state.Cities != nil { kinds = []int{ Brick , Wood } }
	if state.ultimate() { kinds = []int{ Wool } }
	return
}

// trainsView is the scenario's side of a view.
func ( state *State ) trainsView() ( view *Trains ) {
	if state.Trains == nil { return }
	copied := *state.Trains
	copied.Cards = []string{}
	for _ , kind := range state.ballot() { copied.Cards = append( copied.Cards , ResourceNames[ kind ] ) }
	view = &copied
	return
}

// voteCards is how many votes seat could bid.
func ( state *State ) voteCards( seat int ) ( count int ) {
	for _ , kind := range state.ballot() { count += state.Players[ seat ].Hand[ kind ] }
	return
}

// nextBid is StepVote: the next seat round the table from the active player
// is asked for its bid, a seat with nothing to bid passing at once; once all
// have bid, the vote is counted.
func ( state *State ) nextBid() {
	trains := state.Trains
	if trains == nil || trains.Bids == nil { return }
	count := len( state.Players )
	for len( trains.Bids ) < count {
		seat := ( state.Actor + len( trains.Bids ) ) % count
		if state.voteCards( seat ) == 0 {
			trains.Bids = append( trains.Bids , Bid{ Seat: seat , Edge: -1 } )
			state.log( seat , "bid" , map[ string ]any{ "votes": 0 } )
			continue
		}
		state.ask( Choice{ Kind: ChoiceBid , Seat: seat , Count: state.voteCards( seat ) , Spots: state.wagonSpots() } )
		state.queue( StepVote )
		return
	}
	state.countVotes()
}

// bid is seat's answer to ChoiceBid: the cards go to the bank at once, face
// up for all to see.
func ( state *State ) bid( choice Choice , action Action ) ( err error ) {
	seat := choice.Seat
	give := action.Give
	for i := range give {
		if !has( state.ballot() , i ) && give[ i ] != 0 {
			names := state.trainsView().Cards
			err = refuse( "only " + strings.Join( names , " and " ) + " counts as votes" )
			return
		}
	}
	if !give.valid() || !state.Players[ seat ].Hand.Has( give ) {
		err = refuse( "you do not have those cards" )
		return
	}
	votes := give.Total()
	edge := -1
	if votes > 0 {
		// With two players the winner places, so a vote names no place.
		if state.Duel == nil {
			if !has( choice.Spots , action.Edge ) {
				err = refuse( "choose one of the places shown" )
				return
			}
			edge = action.Edge
		}
		state.Players[ seat ].Hand = state.Players[ seat ].Hand.Minus( give )
		state.Bank = state.Bank.Plus( give )
	}
	state.Trains.Bids = append( state.Trains.Bids , Bid{ Seat: seat , Votes: votes , Edge: edge } )
	args := map[ string ]any{ "votes": votes }
	if edge >= 0 { args[ "edge" ] = edge }
	state.log( seat , "bid" , args )
	return
}

// countVotes decides the round (T-9.3): a seat with more than half of the
// votes picks the place; failing that the place with the most votes gets the
// wagon; failing that the seat that bid most picks; failing that the active
// player does.
func ( state *State ) countVotes() {
	if state.Duel != nil {
		state.countDuelVotes()
		return
	}
	bids := state.Trains.Bids
	total := 0
	places := map[ int ]int{}
	for _ , bid := range bids {
		total += bid.Votes
		if bid.Votes > 0 { places[ bid.Edge ] += bid.Votes }
	}
	picker := -1
	for _ , bid := range bids {
		if bid.Votes * 2 > total { picker = bid.Seat }
	}
	if picker < 0 {
		if edge , single := top( places ); single {
			state.log( -1 , "votes" , map[ string ]any{ "total": total , "edge": edge } )
			state.layWagon( edge )
			return
		}
		seats := map[ int ]int{}
		for _ , bid := range bids {
			if bid.Votes > 0 { seats[ bid.Seat ] = bid.Votes }
		}
		if seat , single := top( seats ); single { picker = seat }
	}
	if picker < 0 { picker = state.Actor }
	state.log( picker , "votes" , map[ string ]any{ "total": total , "picker": picker } )
	state.ask( Choice{ Kind: ChoiceWagon , Seat: picker , Count: 1 , Spots: state.wagonSpots() } )
}

// countDuelVotes is countVotes in Catan for Two (T-9.6): two wagons, both
// placed by the player with more votes, on different trains, or on a tie one by
// each, the active player first.
func ( state *State ) countDuelVotes() {
	trains := state.Trains
	votes := make( []int , len( state.Players ) )
	total := 0
	for _ , bid := range trains.Bids {
		votes[ bid.Seat ] += bid.Votes
		total += bid.Votes
	}
	actor , other := state.Actor , state.rival( state.Actor )
	trains.Due , trains.Barred = []int{ actor , other } , -1
	args := map[ string ]any{ "total": total , "wagons": 2 }
	picker := -1
	if votes[ actor ] != votes[ other ] {
		picker = actor
		if votes[ other ] > votes[ actor ] { picker = other }
		trains.Due = []int{ picker , picker }
		args[ "picker" ] = picker
	}
	state.log( picker , "votes" , args )
	state.nextWagon()
}

// nextWagon asks the next seat in Due where its wagon goes. With no place left
// the round is over.
func ( state *State ) nextWagon() {
	trains := state.Trains
	if len( trains.Due ) == 0 { return }
	spots := state.wagonSpots()
	if trains.Barred >= 0 {
		// The second wagon goes on another train than the first.
		ends := state.trainEnds( state.wagons() , trains.Trains[ trains.Barred ] )
		kept := []int{}
		for _ , spot := range spots {
			if !has( ends , spot ) { kept = append( kept , spot ) }
		}
		spots = kept
	}
	if len( spots ) == 0 {
		trains.Due , trains.Barred , trains.Bids = nil , 0 , nil
		return
	}
	seat := trains.Due[ 0 ]
	state.ask( Choice{ Kind: ChoiceWagon , Seat: seat , Count: len( trains.Due ) , Spots: spots } )
}

// wagonLaid follows a wagon of Catan for Two's round onto train.
func ( state *State ) wagonLaid( train int ) {
	trains := state.Trains
	if len( trains.Due ) == 0 { return }
	seat := trains.Due[ 0 ]
	trains.Due = trains.Due[ 1: ]
	trains.Barred = -1
	if has( trains.Due , seat ) { trains.Barred = train }
	if len( trains.Due ) == 0 {
		trains.Due , trains.Barred = nil , 0
		return
	}
	state.nextWagon()
}

// top is the key with the most, and whether it has it alone; nothing for an
// empty map.
func top( counts map[ int ]int ) ( key int , single bool ) {
	most := 0
	for k , n := range counts {
		if n > most {
			key , most , single = k , n , true
		} else if n == most {
			single = false
		}
	}
	return
}

// layWagon puts the round's wagon on edge, one of wagonSpots: the next wagon
// of the train whose end it is, or the first of a new train on a start edge.
// The round is over, but for a second wagon in Catan for Two. It returns the
// train the wagon joined, by its index.
func ( state *State ) layWagon( edge int ) ( joined int ) {
	trains := state.Trains
	on := state.wagons()
	laid := false
	for i := range trains.Trains {
		train := &trains.Trains[ i ]
		if laid || !has( state.trainEnds( on , *train ) , edge ) { continue }
		train.Edges = append( train.Edges , edge )
		train.Front = state.Board.Edges[ edge ].other( train.Front )
		laid = true
		joined = i
	}
	if !laid {
		joined = len( trains.Trains )
		// A new train points away from its hole: its front is the end of the
		// start edge that is not one of the hole's corners.
		front := state.Board.Edges[ edge ].A
		if state.Board.touches( front , WateringHole ) { front = state.Board.Edges[ edge ].B }
		trains.Trains = append( trains.Trains , Train{ Start: edge , Edges: []int{ edge } , Front: front } )
	}
	trains.Supply--
	trains.Bids = nil
	state.log( -1 , "wagon" , map[ string ]any{ "edge": edge , "left": trains.Supply } )
	state.updateLongestRoad()
	return
}

// chooseTrains answers ChoiceBid and ChoiceWagon; handled is false for other
// kinds.
func ( state *State ) chooseTrains( choice Choice , action Action ) ( handled bool , err error ) {
	handled = true
	switch choice.Kind {
	case ChoiceBid:
		err = state.bid( choice , action )
	case ChoiceWagon:
		if !has( choice.Spots , action.Edge ) {
			err = refuse( "choose one of the places shown" )
			return
		}
		state.log( choice.Seat , "pick_wagon" , map[ string ]any{ "edge": action.Edge } )
		state.wagonLaid( state.layWagon( action.Edge ) )
	default:
		handled = false
	}
	return
}

// anyTrains is an answer always allowed: a pass, or the first place.
func ( state *State ) anyTrains( choice Choice , action *Action ) ( handled bool ) {
	handled = true
	switch choice.Kind {
	case ChoiceBid:
		action.Give = Res{}
	case ChoiceWagon:
		action.Edge = first( choice.Spots )
	default:
		handled = false
	}
	return
}

// ---- bots ----------------------------------------------------------------------

// wagonValue is what a wagon on edge is worth to seat, in points of a sort:
// 10 for each of its buildings it would make worth a point more, 3 when it
// lies on one of its roads. on is wagons().
func ( state *State ) wagonValue( on []bool , seat int , edge int ) ( value int ) {
	board := &state.Board
	// Without a longest road a road gains nothing from it (X-3).
	if board.Edges[ edge ].Owner == seat && !state.commerce() { value += 3 }
	for _ , end := range []int{ board.Edges[ edge ].A , board.Edges[ edge ].B } {
		if board.Vertices[ end ].Owner == seat && state.wagonCorner( on , end ) == WagonCorner - 1 { value += 10 }
	}
	return
}

// wagonAway is how far edge is from the nearest of seat's buildings, squared.
func ( state *State ) wagonAway( seat int , edge int ) ( away int ) {
	board := &state.Board
	a , b := board.Vertices[ board.Edges[ edge ].A ] , board.Vertices[ board.Edges[ edge ].B ]
	away = math.MaxInt
	for _ , vertex := range board.Vertices {
		if vertex.Owner != seat { continue }
		// From the middle of the side, in units where X and Y are as long.
		x , y := a.X + b.X - 2 * vertex.X , a.Y + b.Y - 2 * vertex.Y
		away = min( away , 3 * x * x + y * y )
	}
	return
}

// botTrainsChoice is how a computer player bids and picks: it votes for the
// place worth most to it, with a card for a road and two for a point, and
// picks that place when it may. Of places worth the same it takes the one
// nearest its own buildings, so that a train does not wander out to sea.
func ( state *State ) botTrainsChoice( choice Choice , action *Action ) ( handled bool ) {
	if handled = state.anyTrains( choice , action ); !handled { return }
	seat := choice.Seat
	on := state.wagons()
	best , value , nearest := -1 , 0 , 0
	for _ , edge := range choice.Spots {
		worth , away := state.wagonValue( on , seat , edge ) , state.wagonAway( seat , edge )
		if best < 0 || worth > value || ( worth == value && away < nearest ) { best , value , nearest = edge , worth , away }
	}
	switch choice.Kind {
	case ChoiceWagon:
		action.Edge = best
	case ChoiceBid:
		if value == 0 { return }
		votes := 1
		if value >= 10 { votes = 2 }
		hand := state.Players[ seat ].Hand
		for _ , kind := range state.ballot() {
			take := min( votes , hand[ kind ] )
			action.Give[ kind ] += take
			votes -= take
		}
		action.Edge = best
	}
	return
}
