package engine

import (
	rand "math/rand/v2"
)

// Great Works (S-9.5): each player may take on one great building, in four
// levels. Finishing it wins; so do enough points with the highest one.

// WorkLevels is how many payments finish a work.
const WorkLevels = 4

// Marks on corners, where a building lets its owner claim a work. Nobody may
// start on one, nor on a barred corner beside the strait.
const (
	MarkRampart = "rampart"
	MarkStrait  = "strait"
	MarkBeacon  = "beacon"
	MarkBarred  = "barred"
)

// Work is one great building. Every level costs Cost. Two of them are only
// for five and six players.
type Work struct {
	ID    string
	Cost  Res
	large bool
	ready func( state *State , seat int ) bool
}

func ( state *State ) cities( seat int ) ( count int ) {
	for _ , vertex := range state.Board.Vertices {
		if vertex.Owner == seat && vertex.City { count++ }
	}
	return
}

// standing is seat's cities that barbarians have not conquered (X-16.6).
func ( state *State ) standing( seat int ) ( count int ) {
	for i , vertex := range state.Board.Vertices {
		if vertex.Owner == seat && vertex.City && !state.fallen( i ) { count++ }
	}
	return
}

func ( state *State ) onMark( seat int , mark string ) ( result bool ) {
	for i , vertex := range state.Board.Vertices {
		if vertex.Owner == seat && vertex.Mark == mark && !state.fallen( i ) { result = true }
	}
	return
}

// The works themselves. Costs are our own, five cards a level each (S-12).
var allWorks = []Work{
	{ ID: "rampart" , Cost: Res{ 1 , 2 , 0 , 1 , 1 } , ready: func( state *State , seat int ) bool { return state.onMark( seat , MarkRampart ) } },
	{ ID: "strait" , Cost: Res{ 2 , 1 , 1 , 1 , 0 } , ready: func( state *State , seat int ) bool { return state.onMark( seat , MarkStrait ) } },
	{ ID: "column" , Cost: Res{ 0 , 0 , 1 , 2 , 2 } , ready: func( state *State , seat int ) bool {
		for i , vertex := range state.Board.Vertices {
			if vertex.Owner == seat && vertex.City && !state.fallen( i ) && vertex.Harbor >= 0 && state.Players[ seat ].RoadLength >= LongestMin { return true }
		}
		return false
	} },
	{ ID: "stage" , Cost: Res{ 1 , 1 , 2 , 1 , 0 } , ready: func( state *State , seat int ) bool { return state.standing( seat ) >= 2 } },
	{ ID: "keep" , Cost: Res{ 0 , 1 , 1 , 1 , 2 } , ready: func( state *State , seat int ) bool { return state.standing( seat ) >= 1 && state.Points( seat , true ) >= 6 } },
	{ ID: "beacon" , Cost: Res{ 2 , 0 , 1 , 1 , 1 } , large: true , ready: func( state *State , seat int ) bool { return state.onMark( seat , MarkBeacon ) } },
	{ ID: "archive" , Cost: Res{ 1 , 0 , 2 , 2 , 0 } , large: true , ready: func( state *State , seat int ) bool { return state.standing( seat ) >= 2 } },
}

// works is the great buildings in this game, none on other maps.
func ( state *State ) works() ( list []Work ) {
	if state.mode() != worksMode { return }
	for _ , work := range allWorks {
		if !work.large || len( state.Players ) >= 5 { list = append( list , work ) }
	}
	return
}

func ( state *State ) work( id string ) ( work Work , found bool ) {
	for _ , known := range state.works() {
		if known.ID == id { work , found = known , true }
	}
	return
}

// workable is whether seat may go on with the work it has: with Barbarian Attack
// only while what it asks for still holds (X-16.6).
func ( state *State ) workable( seat int ) ( result bool ) {
	work , found := state.work( state.Players[ seat ].Work )
	result = found && ( !state.siege() || work.ready( state , seat ) )
	return
}

// claimable is whether seat may take on this work now.
func ( state *State ) claimable( seat int , work Work ) ( result bool ) {
	for _ , player := range state.Players {
		if player.Work == work.ID { return }
	}
	result = state.Players[ seat ].Work == "" && work.ready( state , seat )
	return
}

// Filled in by init, as the hooks look the mode itself up.
var worksMode = &seaMode{}

func init() {
	*worksMode = seaMode{ win: 10 , bonus: 1 , no_pirate: true , board: mapWorks , settle: worksSettle , act: worksAct , won: worksWon , aim: worksAim , goals: worksGoals }
}

func mapWorks( rng *rand.Rand , seats int , scenario string ) ( board Board ) {
	board = retry( func() ( c *chart , ok bool ) {
		c = newChart( rng , seats , scenario , 9 , seaWidth( seats ) )
		length := bySeats( seats , 3 , 3 , 4 )
		side := 1 - 2 * rng.IntN( 2 )
		top := 2 + rng.IntN( 5 - length + 1 )
		waste := []int{}
		for row := top; row < top + length; row++ {
			line := []int{}
			for _ , cell := range c.inner {
				if c.row[ cell ] == row { line = append( line , cell ) }
			}
			if side > 0 { waste = append( waste , line[ len( line ) - 1 ] ) } else { waste = append( waste , line[ 0 ] ) }
		}
		size := bySeats( seats , 16 , 19 , 28 )
		region := without( c.fromSide( side , size * 5 / 4 + len( waste ) ) , waste )
		starts := []int{}
		for _ , cell := range c.shore( waste ) {
			if has( region , cell ) { starts = append( starts , cell ) }
		}
		main := c.grow( c.any( starts ) , size , region )
		land := append( append( []int{} , main... ) , waste... )
		islets := c.scatter( land , c.inner , bySeats( seats , 5 , 6 , 8 ) , 3 )
		if len( main ) < size || len( islets ) < 2 { return }
		c.paint( main , 1 , 0 , 0 )
		c.paint( waste , 1 , 0 , len( waste ) )
		c.paintIslands( islets , 2 , bySeats( seats , 2 , 2 , 3 ) , 0 )
		c.board.Start = []int{ 1 }
		ok = c.castles( main , Mountains ) && c.numberHome( main , jointDiscs ) && c.number( flat( islets ) ) && c.grounds( c.board.Start , upTo( len( islets ) + 1 )[ 1: ] , 3 ) && c.harbors( c.board.Start , seaHarborKinds( seats ) , nil ) && c.marks() && c.roomToStart( c.board.Start , 2 )
		c.blockers( c.board.Start )
		c.board.Pirate = -1
		return
	} )
	return
}

// marks puts the claim corners on the main island: the rampart's where the
// desert meets good land, the strait's and the beacon's on the open coast.
func ( c *chart ) marks() ( ok bool ) {
	board := &c.board
	walls , coasts := []int{} , []int{}
	for v , vertex := range board.Vertices {
		waste , good , sea , land := 0 , 0 , 0 , 0
		for _ , index := range vertex.Hexes {
			hex := board.Hexes[ index ]
			if hex.Terrain == Sea { sea++ }
			if hex.Region != 1 { continue }
			land++
			if hex.Terrain == Desert { waste++ } else { good++ }
		}
		if waste > 0 && good > 0 { walls = append( walls , v ) }
		if waste == 0 && sea > 0 && land > 0 && vertex.Harbor < 0 { coasts = append( coasts , v ) }
	}
	if len( walls ) < 5 { return }
	c.rng.Shuffle( len( walls ) , func( i int , j int ) { walls[ i ] , walls[ j ] = walls[ j ] , walls[ i ] } )
	for _ , v := range walls[ :5 ] { board.Vertices[ v ].Mark = MarkRampart }
	c.rng.Shuffle( len( coasts ) , func( i int , j int ) { coasts[ i ] , coasts[ j ] = coasts[ j ] , coasts[ i ] } )
	wanted := []string{ MarkStrait , MarkStrait }
	if c.seats >= 5 { wanted = append( wanted , MarkBeacon , MarkBeacon ) }
	for _ , v := range coasts {
		if len( wanted ) == 0 { break }
		clear := board.Vertices[ v ].Mark == ""
		for _ , edge := range board.Vertices[ v ].Edges {
			if board.Vertices[ board.Edges[ edge ].other( v ) ].Mark != "" { clear = false }
		}
		if !clear { continue }
		board.Vertices[ v ].Mark = wanted[ 0 ]
		wanted = wanted[ 1: ]
		for _ , edge := range board.Vertices[ v ].Edges {
			if next := &board.Vertices[ board.Edges[ edge ].other( v ) ]; board.dry( board.Edges[ edge ].other( v ) ) { next.Mark = MarkBarred }
		}
	}
	ok = len( wanted ) == 0
	return
}

func worksSettle( state *State , seat int , vertex int , setup bool ) ( result bool ) {
	result = !setup || state.Board.Vertices[ vertex ].Mark == ""
	return
}

func worksAct( state *State , seat int , action Action ) ( err error ) {
	if err = state.mainPhase(); err != nil { return }
	player := &state.Players[ seat ]
	switch action.Type {
	case ActClaimWork:
		work , found := state.work( action.Work )
		switch {
		case !found:
			err = refuse( "there is no such work" )
		case player.Work != "":
			err = refuse( "you have already taken on a work" )
		case !state.claimable( seat , work ):
			err = refuse( "you cannot take on that work" )
		default:
			player.Work = work.ID
			state.log( seat , "claim_work" , map[ string ]any{ "work": work.ID } )
		}
	case ActBuildWork:
		work , found := state.work( player.Work )
		if !found {
			err = refuse( "take on a work first" )
			return
		}
		if !state.workable( seat ) {
			err = refuse( "the barbarians hold what your work needs: free it first" )
			return
		}
		if err = state.pay( seat , work.Cost ); err != nil { return }
		player.WorkLevel++
		state.log( seat , "build_work" , map[ string ]any{ "work": work.ID , "level": player.WorkLevel } )
	default:
		err = refuse( "this map has no such move" )
	}
	return
}

// worksWon: a finished work, or the points with a higher work than anybody.
func worksWon( state *State , seat int , enough bool ) ( result bool ) {
	level := state.Players[ seat ].WorkLevel
	if level >= WorkLevels { return true }
	result = enough && level > 0
	for other , player := range state.Players {
		if other != seat && player.WorkLevel >= level { result = false }
	}
	return
}

// worksAim pulls a bot without a work toward a corner that lets it claim one.
func worksAim( state *State , seat int , vertex int , edge int ) ( value int ) {
	mark := state.Board.Vertices[ vertex ].Mark
	if state.Players[ seat ].Work != "" || mark == "" || mark == MarkBarred || state.Players[ seat ].Settlements == 0 || !state.freeSpot( seat , vertex ) { return }
	for _ , player := range state.Players {
		if player.Work == mark { return }
	}
	value = 60
	return
}

func worksGoals( state *State , p *BotProfile , seat int ) ( goals []botGoal ) {
	player := state.Players[ seat ]
	if work , found := state.work( player.Work ); found {
		if state.workable( seat ) { goals = []botGoal{ { kind: ActBuildWork , cost: work.Cost } } }
		return
	}
	// The cheapest work for this seat: the one whose cards it makes most of.
	made := state.production( seat )
	best := -1
	for _ , work := range state.works() {
		if !state.claimable( seat , work ) { continue }
		value := 0
		for r , count := range work.Cost { value += count * min( made[ r ] , 10 ) }
		if value > best { best , goals = value , []botGoal{ { kind: ActClaimWork , work: work.ID } } }
	}
	return
}
