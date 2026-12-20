package engine

import (
	rand "math/rand/v2"
)

// Castaway Shores (S-9.1): everybody lives on the big numbered island, and
// the bare shores to the north and south hold things for the first ship to
// call: points, development cards and harbors.

// Gift is something waiting on a shore. A card's kind stays secret
// (State.GiftCards); a harbor's Resource is for all to see.
type Gift struct {
	Kind     string `json:"kind"`
	Edge     int    `json:"edge"`
	Resource int    `json:"resource"`
}

const (
	GiftPoint  = "point"
	GiftCard   = "card"
	GiftHarbor = "harbor"
)

var castawaysMode = &seaMode{
	win: 13 , board: mapCastaways , begin: castawaysBegin , settle: castawaysSettle , bandit: castawaysBandit ,
	placed: castawaysPlaced , act: castawaysAct , aim: castawaysAim , goals: castawaysGoals ,
	points: func( state *State , seat int ) int { return state.Players[ seat ].Finds } ,
}

func mapCastaways( rng *rand.Rand , seats int , scenario string ) ( board Board ) {
	board = retry( func() ( c *chart , ok bool ) {
		c = newChart( rng , seats , scenario , 9 , seaWidth( seats ) )
		main := []int{}
		strips := [][]int{}
		for _ , cell := range c.inner {
			if c.row[ cell ] >= 3 && c.row[ cell ] <= 5 { main = append( main , cell ) }
		}
		for _ , row := range []int{ 1 , 7 } {
			line := []int{}
			for _ , cell := range c.inner {
				if c.row[ cell ] == row { line = append( line , cell ) }
			}
			// Open water cuts each strip once or twice, never at its ends.
			gaps := bySeats( seats , 1 , 1 , 2 )
			for ; gaps > 0; gaps-- { line = without( line , []int{ line[ 1 + rng.IntN( len( line ) - 2 ) ] } ) }
			for len( line ) > 0 {
				island := c.grow( line[ 0 ] , len( line ) , line )
				strips = append( strips , island )
				line = without( line , island )
			}
		}
		c.paint( main , 1 , 0 , 0 )
		c.paintIslands( strips , 2 , bySeats( seats , 2 , 2 , 3 ) , 3 )
		c.board.Start = []int{ 1 }
		c.spread = [][]string{ { Mountains , Fields } , { Mountains , Fields } }
		ok = c.rivers( c.riverReaches( main , main ) , main , castawaysRiverDrop ) && c.lake( main , 12 ) && c.holes( main , true ) && c.castles( main , Pasture ) && c.islandDesert( main ) && c.numberHome( main , shoreDiscs ) && c.grounds( c.board.Start , nil , 0 ) && c.gifts( strips ) && c.roomToStart( c.board.Start , 2 )
		c.blockers( c.board.Start )
		// The bandit starts on a watering hole (X-14) or a swamp (X-15), where
		// there is one.
		for i , hex := range c.board.Hexes {
			if hex.Terrain == WateringHole || hex.Terrain == Swamp { c.board.Robber = i }
		}
		return
	} )
	return
}

// gifts lays the finds along the shores of the strips, apart from each other
// while there is room.
func ( c *chart ) gifts( strips [][]int ) ( ok bool ) {
	regions := []int{}
	for i := range strips { regions = append( regions , i + 2 ) }
	edges := c.coast( regions )
	c.rng.Shuffle( len( edges ) , func( i int , j int ) { edges[ i ] , edges[ j ] = edges[ j ] , edges[ i ] } )
	list := []Gift{}
	for i := 0; i < bySeats( c.seats , 8 , 8 , 10 ); i++ { list = append( list , Gift{ Kind: GiftPoint , Resource: -1 } ) }
	for i := 0; i < bySeats( c.seats , 4 , 4 , 6 ); i++ { list = append( list , Gift{ Kind: GiftCard , Resource: -1 } ) }
	harbors := []int{ Wood , Brick , Wool , Grain , Ore , -1 }
	if c.seats >= 5 { harbors = append( harbors , -1 , -1 ) }
	for _ , resource := range harbors { list = append( list , Gift{ Kind: GiftHarbor , Resource: resource } ) }
	c.rng.Shuffle( len( list ) , func( i int , j int ) { list[ i ] , list[ j ] = list[ j ] , list[ i ] } )
	taken := map[ int ]bool{}
	used := map[ int ]bool{}
	for pass := 0; pass < 2; pass++ {
		for _ , edge := range edges {
			e := c.board.Edges[ edge ]
			if len( c.board.Gifts ) == len( list ) || used[ edge ] { continue }
			if pass == 0 && ( taken[ e.A ] || taken[ e.B ] ) { continue }
			gift := list[ len( c.board.Gifts ) ]
			gift.Edge = edge
			c.board.Gifts = append( c.board.Gifts , gift )
			taken[ e.A ] , taken[ e.B ] , used[ edge ] = true , true , true
		}
	}
	ok = len( c.board.Gifts ) == len( list )
	return
}

// castawaysBegin puts cards from the top of the deck on the shores, unseen.
// Cities & Knights has no such deck: there a find is a progress card, drawn
// when it is reached (C-15).
func castawaysBegin( state *State , rng *rand.Rand ) {
	if state.Cities != nil { return }
	for _ , gift := range state.Board.Gifts {
		if gift.Kind != GiftCard { continue }
		state.GiftCards = append( state.GiftCards , state.Deck[ 0 ] )
		state.Deck = state.Deck[ 1: ]
	}
}

// castawaysSettle: only where every land hex has a number, or numbers of its
// own as a lake does (X-13), or is a watering hole (X-14), a swamp (X-15), or
// the castle or the desert beside it (X-16).
func castawaysSettle( state *State , seat int , vertex int , setup bool ) ( result bool ) {
	result = true
	for _ , index := range state.Board.Vertices[ vertex ].Hexes {
		hex := state.Board.Hexes[ index ]
		if hex.land() && hex.pips() == 0 && hex.Terrain != WateringHole && hex.Terrain != Swamp && hex.Region != 1 { result = false }
	}
	return
}

// castawaysBandit: only on a number, or where it starts: on a watering hole
// (X-14) or a swamp (X-15).
func castawaysBandit( state *State , hex int ) ( result bool ) {
	terrain := state.Board.Hexes[ hex ].Terrain
	result = state.Board.Hexes[ hex ].pips() > 0 || terrain == WateringHole || terrain == Swamp
	return
}

func castawaysPlaced( state *State , seat int , edge int ) {
	if !state.Board.Edges[ edge ].ship() { return }
	player := &state.Players[ seat ]
	for i , gift := range state.Board.Gifts {
		if gift.Edge != edge { continue }
		state.Board.Gifts = append( append( []Gift{} , state.Board.Gifts[ :i ]... ) , state.Board.Gifts[ i + 1: ]... )
		entry := state.log( seat , "find" , map[ string ]any{ "find": gift.Kind , "edge": edge } )
		switch gift.Kind {
		case GiftPoint:
			player.Finds++
		case GiftCard:
			if state.Cities != nil {
				state.ask( Choice{ Kind: ChoiceDraw , Seat: seat , Count: 1 } )
				return
			}
			if state.siege() {
				state.interrupt( PhaseSteps )
				state.queue( StepFound )
				return
			}
			kind := state.GiftCards[ 0 ]
			state.GiftCards = state.GiftCards[ 1: ]
			player.Dev = append( player.Dev , DevCard{ Kind: kind , Turn: state.TurnNo } )
			entry.Private = map[ string ]any{ "card": kind }
			entry.Only = []int{ seat }
		case GiftHarbor:
			player.Harbors = append( player.Harbors , gift.Resource )
			entry.Args[ "harbor" ] = harborName( gift.Resource )
		}
		return
	}
}

// harborName is a harbor's resource as the page and the API name it: "any"
// for a 3:1.
func harborName( resource int ) ( name string ) {
	name = "any"
	if resource >= 0 { name = ResourceNames[ resource ] }
	return
}

// harborSpot is whether seat may put a harbor it holds on edge: shore beside
// its own building, with no other harbor on either corner.
func ( state *State ) harborSpot( seat int , edge_index int ) ( result bool ) {
	board := &state.Board
	if edge_index < 0 || edge_index >= len( board.Edges ) || !board.harborFits( edge_index ) { return }
	edge := board.Edges[ edge_index ]
	result = board.Vertices[ edge.A ].Owner == seat || board.Vertices[ edge.B ].Owner == seat
	return
}

// harborSpots is empty unless seat holds a harbor.
func ( state *State ) harborSpots( seat int ) ( spots []int ) {
	spots = []int{}
	if len( state.Players[ seat ].Harbors ) == 0 { return }
	for i := range state.Board.Edges {
		if state.harborSpot( seat , i ) { spots = append( spots , i ) }
	}
	return
}

func castawaysAct( state *State , seat int , action Action ) ( err error ) {
	if action.Type != ActPlaceHarbor {
		err = refuse( "this map has no such move" )
		return
	}
	if err = state.mainPhase(); err != nil { return }
	player := &state.Players[ seat ]
	held := -1
	for i , resource := range player.Harbors {
		if harborName( resource ) == action.Resource || ( action.Resource == "" && resource < 0 ) { held = i }
	}
	if held < 0 {
		err = refuse( "you do not hold that harbor" )
		return
	}
	if !state.harborSpot( seat , action.Edge ) {
		err = refuse( "a harbor goes on the shore beside your own building, away from other harbors" )
		return
	}
	resource := player.Harbors[ held ]
	player.Harbors = append( append( []int{} , player.Harbors[ :held ]... ) , player.Harbors[ held + 1: ]... )
	state.Board.addHarbor( action.Edge , resource )
	state.log( seat , "place_harbor" , map[ string ]any{ "harbor": harborName( resource ) , "edge": action.Edge } )
	return
}

func castawaysAim( state *State , seat int , vertex int , edge int ) ( value int ) {
	if edge < 0 { return }
	for _ , gift := range state.Board.Gifts {
		if gift.Edge != edge { continue }
		switch gift.Kind {
		case GiftPoint: value = 150
		case GiftCard: value = 90
		case GiftHarbor: value = 60
		}
	}
	return
}

// castawaysGoals puts a harbor down as soon as there is a place for it.
func castawaysGoals( state *State , p *BotProfile , seat int ) ( goals []botGoal ) {
	if spots := state.harborSpots( seat ); len( spots ) > 0 {
		goals = []botGoal{ { kind: ActPlaceHarbor , edge: spots[ 0 ] , resource: harborName( state.Players[ seat ].Harbors[ 0 ] ) } }
	}
	return
}
