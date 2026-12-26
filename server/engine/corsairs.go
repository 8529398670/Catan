package engine

import (
	rand "math/rand/v2"
	slices "slices"
	sort "sort"
)

// Corsair Coast (S-9.4): everybody lives on the main island in the east, and
// each has a stronghold to win back on the isles in the west. A fleet sails
// round the rocks between them and raids every building it stops beside. A
// player sails one line of ships past their landing to their stronghold,
// turns its ships into warships with knights, and fights for it turn by turn.
// With Cities & Knights there are no knight cards: the knights on the board
// crew the line instead (C-15).

// Stronghold is what one seat has to win back. Home is where that seat's
// line of ships starts, Landing the one corner of the isles it may settle,
// Lairs how many more attacks must succeed; at 0 it is the seat's own
// settlement.
type Stronghold struct {
	Seat    int `json:"seat"`
	Vertex  int `json:"vertex"`
	Landing int `json:"landing"`
	Home    int `json:"home"`
	Lairs   int `json:"lairs"`
}

// LairsEach is how many attacks a stronghold takes.
const LairsEach = 3

var corsairsMode = &seaMode{}

func init() {
	*corsairsMode = seaMode{
		win: 10 , no_bandit: true , no_pirate: true , no_route: true , board: mapCorsairs , begin: corsairsBegin ,
		settle: corsairsSettle , sail: corsairsSail , moored: corsairsMoored , placed: corsairsPlaced , rolled: corsairsRolled ,
		ending: corsairsEnding , knight: corsairsKnight , goals: corsairsGoals ,
		won: func( state *State , seat int , enough bool ) bool { return enough && state.stronghold( seat ).Lairs == 0 } ,
	}
}

// mapCorsairs has a fixed skeleton, since the fleet's course and the lanes
// the lines sail through have to work; what is on the land is dealt anew.
// Columns are counted from the west shore: the isles, the course with its
// rocks, then the main island.
func mapCorsairs( rng *rand.Rand , seats int , scenario string ) ( board Board ) {
	board = retry( func() ( c *chart , ok bool ) {
		width := bySeats( seats , 9 , 9 , 11 )
		c = newChart( rng , seats , scenario , 9 , width )
		// at is the hex in an inner row, by its place from the west.
		at := func( row int , place int ) int {
			first := -width + 2 + row % 2
			return c.at[ [ 2 ]int{ row + 1 , first + 2 * place } ]
		}
		rocks , around , main := []int{} , []int{} , []int{}
		for row := 0; row <= 6; row++ {
			// The course: the hexes round places 2 (odd rows) and 3 (even).
			middle := 3 - row % 2
			if row == 0 || row == 6 {
				around = append( around , at( row , 2 ) , at( row , 3 ) )
			} else {
				around = append( around , at( row , middle - 1 ) , at( row , middle + 1 ) )
				if row % 2 == 1 { rocks = append( rocks , at( row , middle ) ) }
			}
			from := middle + 2
			if row == 0 || row == 6 { from = 4 }
			count := width - 1 - row % 2
			for place := from; place < count; place++ { main = append( main , at( row , place ) ) }
		}
		// Smaller tables lose some of the far east.
		for spare := len( main ) - bySeats( seats , 18 , 21 , 31 ); spare > 0; spare-- {
			edge := []int{}
			far := -1 << 30
			for _ , cell := range main { far = max( far , c.board.Hexes[ cell ].X ) }
			for _ , cell := range main {
				if c.board.Hexes[ cell ].X >= far - 1 { edge = append( edge , cell ) }
			}
			main = without( main , []int{ c.any( edge ) } )
		}
		c.orderLoop( around )

		type site struct{ west , east , stronghold , landing int }
		sites := []site{}
		isles := [][]int{}
		for _ , row := range []int{ 0 , 2 , 4 , 6 } {
			west , east := at( row , 0 ) , at( row , 1 )
			isles = append( isles , []int{ west , east } )
			north := site{ west , east , c.board.Hexes[ west ].Vertices[ 0 ] , c.board.Hexes[ east ].Vertices[ 1 ] }
			south := site{ west , east , c.board.Hexes[ west ].Vertices[ 3 ] , c.board.Hexes[ east ].Vertices[ 3 ] }
			if seats <= 4 || row == 0 {
				sites = append( sites , north )
			} else if row == 6 {
				sites = append( sites , south )
			} else {
				sites = append( sites , north , south )
			}
		}
		c.paint( main , 1 , bySeats( seats , 0 , 0 , 1 ) , 0 )
		c.paint( rocks , 0 , 0 , len( rocks ) )
		c.paintIslands( isles , 2 , bySeats( seats , 2 , 2 , 3 ) , 0 )
		c.board.Start = []int{ 1 }

		shore := c.westShore( main )
		homes := []int{ 1 , 5 , 8 , 12 }
		if seats >= 5 { homes = []int{ 1 , 3 , 5 , 8 , 10 , 12 } }
		if len( shore ) < 14 { return }
		for len( sites ) > seats {
			drop := rng.IntN( len( sites ) )
			sites = append( append( []site{} , sites[ :drop ]... ) , sites[ drop + 1: ]... )
			homes = append( append( []int{} , homes[ :drop ]... ) , homes[ drop + 1: ]... )
		}
		order := rng.Perm( seats )
		for i , place := range sites {
			c.board.Strongholds = append( c.board.Strongholds , Stronghold{ Seat: order[ i ] , Vertex: place.stronghold , Landing: place.landing , Home: shore[ homes[ i ] ] , Lairs: LairsEach } )
		}
		sort.Slice( c.board.Strongholds , func( i int , j int ) bool { return c.board.Strongholds[ i ].Seat < c.board.Strongholds[ j ].Seat } )
		at_home := func( edge int ) bool {
			e := c.board.Edges[ edge ]
			for _ , hold := range c.board.Strongholds {
				if hold.Home == e.A || hold.Home == e.B { return true }
			}
			return false
		}
		kinds := []int{ Wood , Brick , Wool , Grain , Ore , -1 , -1 , -1 }
		if seats >= 5 { kinds = append( kinds , -1 ) }
		ok = c.castles( main , Pasture ) && c.numberHome( main , jointDiscs ) && c.number( flat( isles ) ) && c.harbors( c.board.Start , kinds , at_home )
		if ok {
			for _ , hold := range c.board.Strongholds { c.board.Vertices[ hold.Home ].Owner = hold.Seat }
			ok = c.roomToStart( c.board.Start , 2 )
		}
		return
	} )
	return
}

// orderLoop walks the course clockwise round the rocks, from its south end up
// the isles' side. With five or more there is one hex, on that side, where a
// stop does no harm.
func ( c *chart ) orderLoop( around []int ) {
	hexes := c.board.Hexes
	at := around[ 0 ]
	for _ , cell := range around {
		if hexes[ cell ].Y > hexes[ at ].Y || ( hexes[ cell ].Y == hexes[ at ].Y && hexes[ cell ].X < hexes[ at ].X ) { at = cell }
	}
	for at >= 0 {
		c.board.Loop = append( c.board.Loop , at )
		next := -1
		for _ , cell := range c.near[ at ] {
			if has( around , cell ) && !has( c.board.Loop , cell ) && ( next < 0 || hexes[ cell ].X < hexes[ next ].X ) { next = cell }
		}
		at = next
	}
	c.board.LoopAt = 0
	c.board.Pirate = c.board.Loop[ 0 ]
	if c.seats >= 5 { c.board.Haven = c.board.Loop[ 3 ] }
}

// westShore is the corners of the main island's west coast, north to south,
// from the top west corner of its first row to the bottom west corner of its
// last.
func ( c *chart ) westShore( main []int ) ( shore []int ) {
	firsts := map[ int ]int{}
	for _ , cell := range main {
		if best , found := firsts[ c.row[ cell ] ]; !found || c.board.Hexes[ cell ].X < c.board.Hexes[ best ].X { firsts[ c.row[ cell ] ] = cell }
	}
	for row := 1; row <= 7; row++ {
		cell , found := firsts[ row ]
		if !found { return nil }
		for _ , corner := range []int{ 5 , 4 } {
			if vertex := c.board.Hexes[ cell ].Vertices[ corner ]; !has( shore , vertex ) { shore = append( shore , vertex ) }
		}
	}
	return
}

// corsairsBegin gives every seat its home and first ship, and turns the
// deck's points into knights, or takes them out with three players or fewer.
func corsairsBegin( state *State , rng *rand.Rand ) {
	deck := []string{}
	for _ , kind := range state.Deck {
		if kind == VictoryPoint {
			if len( state.Players ) < 4 { continue }
			kind = Knight
		}
		deck = append( deck , kind )
	}
	state.Deck = deck
	for seat := range state.Players {
		hold := state.stronghold( seat )
		player := &state.Players[ seat ]
		// One settlement is on the board and one waits in the stronghold.
		player.Settlements -= 2
		player.LineFrom = hold.Home
		state.settleRegion( seat , hold.Home , true )
		edge := first( state.lineNext( seat ) )
		state.Board.Edges[ edge ].lay( seat , KindShip )
		player.Ships--
		player.Line = []int{ edge }
	}
}

// stronghold is seat's own.
func ( state *State ) stronghold( seat int ) ( hold *Stronghold ) {
	hold = &state.Board.Strongholds[ seat ]
	return
}

// lineTip is the corner the line has reached, and whether it has passed the
// landing on its way.
func ( state *State ) lineTip( seat int ) ( tip int , landed bool ) {
	player := state.Players[ seat ]
	landing := state.stronghold( seat ).Landing
	tip = player.LineFrom
	for _ , edge := range player.Line {
		tip = state.Board.Edges[ edge ].other( tip )
		if tip == landing { landed = true }
	}
	return
}

// reached is whether the line touches the stronghold.
func ( state *State ) reached( seat int ) ( result bool ) {
	tip , landed := state.lineTip( seat )
	result = landed && tip == state.stronghold( seat ).Vertex
	return
}

// distances is how many free sea edges each corner is from goal, for seat's
// line: -1 where it cannot get there.
func ( state *State ) distances( seat int , goal int ) ( far []int ) {
	board := &state.Board
	far = make( []int , len( board.Vertices ) )
	for i := range far { far[ i ] = -1 }
	far[ goal ] = 0
	queue := []int{ goal }
	for len( queue ) > 0 {
		at := queue[ 0 ]
		queue = queue[ 1: ]
		for _ , index := range board.Vertices[ at ].Edges {
			next := board.Edges[ index ].other( at )
			if far[ next ] >= 0 || board.Edges[ index ].Owner >= 0 || !board.seaSide( index ) { continue }
			if state.blocks( next , seat ) { continue }
			far[ next ] = far[ at ] + 1
			queue = append( queue , next )
		}
	}
	return
}

// lineNext is the edges that carry the line on along a shortest open way: to
// the landing first, then to the stronghold, and nowhere after that.
func ( state *State ) lineNext( seat int ) ( edges []int ) {
	edges = []int{}
	hold := state.stronghold( seat )
	tip , landed := state.lineTip( seat )
	goal := hold.Landing
	if landed { goal = hold.Vertex }
	if tip == goal { return }
	far := state.distances( seat , goal )
	best := -1
	for _ , index := range state.Board.Vertices[ tip ].Edges {
		edge := state.Board.Edges[ index ]
		next := edge.other( tip )
		if edge.Owner >= 0 || !state.Board.seaSide( index ) || far[ next ] < 0 { continue }
		if best < 0 || far[ next ] < best { best , edges = far[ next ] , nil }
		if far[ next ] == best { edges = append( edges , index ) }
	}
	return
}

// corsairsSettle: the main island, and a seat's own landing once its line has
// called there.
func corsairsSettle( state *State , seat int , vertex int , setup bool ) ( result bool ) {
	if has( state.Board.regions( vertex ) , 1 ) { return true }
	if setup || seat < 0 { return }
	_ , landed := state.lineTip( seat )
	result = landed && vertex == state.stronghold( seat ).Landing
	return
}

// corsairsSail: along the main island, or the line's next step. Elsewhere a
// seat has no business.
func corsairsSail( state *State , seat int , edge int ) ( result bool ) {
	if state.cutFromHome( seat ) { return }
	for _ , hex := range state.Board.Edges[ edge ].Hexes {
		if state.Board.Hexes[ hex ].Region == 1 { return true }
	}
	result = has( state.lineNext( seat ) , edge )
	return
}

func corsairsMoored( state *State , seat int , edge int ) ( result bool ) {
	result = has( state.Players[ seat ].Line , edge )
	return
}

// corsairsPlaced takes a new ship into the line when it carries it on.
func corsairsPlaced( state *State , seat int , edge int ) {
	if !state.Board.Edges[ edge ].ship() { return }
	carries := false
	state.lift( edge , func() { carries = has( state.lineNext( seat ) , edge ) } )
	if carries { state.Players[ seat ].Line = append( state.Players[ seat ].Line , edge ) }
}

// strongholdAt is whether a stronghold still to be won back is on vertex.
func ( board *Board ) strongholdAt( vertex int ) ( result bool ) {
	for _ , hold := range board.Strongholds {
		if hold.Vertex == vertex && hold.Lairs > 0 { result = true }
	}
	return
}

// liberated is whether there were strongholds and all of them are won back.
func ( board *Board ) liberated() ( result bool ) {
	result = len( board.Strongholds ) > 0
	for _ , hold := range board.Strongholds {
		if hold.Lairs > 0 { result = false }
	}
	return
}

// crewLines marks the warships of a Cities & Knights game: each level of a
// seat's active knights arms one ship of its line, from home outward (C-15).
func ( state *State ) crewLines() {
	if state.Cities == nil || state.mode() != corsairsMode { return }
	for seat , player := range state.Players {
		armed := state.warships( seat )
		for i , edge := range player.Line { state.Board.Edges[ edge ].War = i < armed }
	}
}

// warships is how many ships of seat's line are armed.
func ( state *State ) warships( seat int ) ( count int ) {
	if state.Cities != nil && state.mode() == corsairsMode {
		count = min( len( state.Players[ seat ].Line ) , state.contribution( seat ) )
		return
	}
	for _ , edge := range state.Players[ seat ].Line {
		if state.Board.Edges[ edge ].War { count++ }
	}
	return
}

// corsairsRolled sails the fleet on by the smaller die and raids everybody
// with a building beside the hex it stops on, before anything else happens.
func corsairsRolled( state *State , rng *rand.Rand ) {
	board := &state.Board
	if board.Pirate < 0 { return }
	strength := min( state.Dice[ 0 ] , state.Dice[ 1 ] )
	board.LoopAt = ( board.LoopAt + strength ) % len( board.Loop )
	board.Pirate = board.Loop[ board.LoopAt ]
	state.log( -1 , "fleet" , map[ string ]any{ "hex": board.Pirate , "strength": strength } )
	if board.Pirate == board.Haven { return }
	for k := range state.Players {
		seat := ( state.Turn + k ) % len( state.Players )
		beside := false
		for _ , vertex := range board.Hexes[ board.Pirate ].Vertices {
			if board.Vertices[ vertex ].Owner == seat { beside = true }
		}
		if !beside { continue }
		player := &state.Players[ seat ]
		warships := state.warships( seat )
		args := map[ string ]any{ "strength": strength , "warships": warships }
		switch {
		case warships > strength:
			state.owe( seat , ChoiceGold , 1 )
			args[ "result" ] = "won"
		case warships == strength:
			args[ "result" ] = "even"
		default:
			lost := Res{}
			for n := 1 + state.cities( seat ); n > 0 && player.Hand.Total() > 0; n-- {
				card := one( randomCard( rng , player.Hand ) , 1 )
				player.Hand = player.Hand.Minus( card )
				lost = lost.Plus( card )
			}
			state.Bank = state.Bank.Plus( lost )
			args[ "result" ] = "lost"
			args[ "count" ] = lost.Total()
			entry := state.log( seat , "raid" , args )
			entry.Private = map[ string ]any{ "lost": lost }
			entry.Only = []int{ seat }
			continue
		}
		state.log( seat , "raid" , args )
	}
}

// corsairsKnight arms the line's first unarmed ship.
func corsairsKnight( state *State , seat int , play bool ) ( err error ) {
	for _ , edge := range state.Players[ seat ].Line {
		if state.Board.Edges[ edge ].War { continue }
		if play {
			state.Board.Edges[ edge ].War = true
			state.log( seat , "warship" , map[ string ]any{ "edge": edge , "warships": state.warships( seat ) } )
		}
		return
	}
	err = refuse( "you have no ship left to arm" )
	return
}

// corsairsEnding is the attack a seat makes at the end of its action phase
// when its line touches its stronghold.
func corsairsEnding( state *State , rng *rand.Rand , seat int ) {
	hold := state.stronghold( seat )
	if hold.Lairs == 0 || !state.reached( seat ) { return }
	die , warships := rng.IntN( 6 ) + 1 , state.warships( seat )
	args := map[ string ]any{ "strength": die , "warships": warships }
	state.log( seat , "assault" , args )
	if warships > die {
		hold.Lairs--
		args[ "result" ] = "won"
		args[ "lairs" ] = hold.Lairs
		if hold.Lairs > 0 { return }
		state.Board.Vertices[ hold.Vertex ].Owner = seat
		state.log( seat , "stronghold" , map[ string ]any{ "vertex": hold.Vertex } )
		if !state.Board.liberated() { return }
		state.Board.Pirate = -1
		state.log( -1 , "fleet_gone" , nil )
		return
	}
	args[ "result" ] = "lost"
	sunk := 2
	if warships == die { args[ "result" ] , sunk = "even" , 1 }
	player := &state.Players[ seat ]
	for ; sunk > 0 && len( player.Line ) > 0; sunk-- {
		last := len( player.Line ) - 1
		edge := state.Board.Edges[ player.Line[ last ] ]
		state.Board.Edges[ player.Line[ last ] ].lift()
		player.Line = player.Line[ :last ]
		player.Ships++
		// A knight left with no road or ship goes back to the supply (C-15).
		for _ , end := range []int{ edge.A , edge.B } {
			if piece := state.knightAt( seat , end ); piece != nil && !state.onRoute( seat , end ) {
				state.log( seat , "knight_lost" , map[ string ]any{ "vertex": end , "level": piece.Level } )
				state.liftKnight( end )
			}
		}
	}
}

// corsairsGoals sails the line, but holds back its last ship until there are
// warships enough to fight, since reaching the stronghold starts the attack.
func corsairsGoals( state *State , p *BotProfile , seat int ) ( goals []botGoal ) {
	if state.stronghold( seat ).Lairs == 0 { return }
	player := state.Players[ seat ]
	next := slices.DeleteFunc( state.lineNext( seat ) , func( edge int ) bool { return !state.shipSpot( seat , edge , -1 ) } )
	if len( next ) > 0 && player.Ships > 0 && !state.cutFromHome( seat ) {
		end := state.Board.Edges[ next[ 0 ] ]
		tip , landed := state.lineTip( seat )
		last := landed && end.other( tip ) == state.stronghold( seat ).Vertex
		ready := state.warships( seat ) >= 4 || ( state.cardsLeft() == 0 && !state.holds( seat , Knight ) )
		// The fleet's landing puts every knight to sleep: not just before it.
		if state.Cities != nil { ready = state.contribution( seat ) >= 5 && state.shipsLeft() > 1 }
		if !last || ready {
			goals = append( goals , botGoal{ kind: ActBuildShip , cost: CostShip , edge: next[ 0 ] } )
		}
	}
	// Knights are the only way in, so cards come before cities until there
	// are enough.
	if state.cardsLeft() > 0 && len( player.Line ) >= 3 && state.warships( seat ) + state.count( seat , Knight ) < 5 {
		goals = append( goals , botGoal{ kind: ActBuyCard , cost: CostCard } )
	}
	return
}

// count is how many development cards of a kind seat holds.
func ( state *State ) count( seat int , kind string ) ( held int ) {
	for _ , card := range state.Players[ seat ].Dev {
		if card.Kind == kind { held++ }
	}
	return
}

func ( state *State ) holds( seat int , kind string ) ( result bool ) {
	result = state.count( seat , kind ) > 0
	return
}
