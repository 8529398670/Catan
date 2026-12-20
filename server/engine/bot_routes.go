package engine

// Where a bot builds next: the search for a spot worth reaching by road or
// ship, and what it does at sea.

// route is the first piece to build toward a place worth reaching: edge -1
// when there is none, ship for a ship, length the pieces it still takes.
type route struct {
	target int
	edge   int
	ship   bool
	length int
	value  int
}

func ( way route ) goal() ( goal botGoal ) {
	goal = botGoal{ kind: ActBuildRoad , cost: CostRoad , edge: way.edge }
	if way.ship { goal.kind , goal.cost = ActBuildShip , CostShip }
	return
}

func ( way route ) action() ( action Action ) {
	action = way.goal().action()
	return
}

func ( state *State ) fits( seat int , way route , setup_vertex int ) ( result bool ) {
	if way.ship {
		result = state.Players[ seat ].Ships > 0 && state.freeKind( RebuildShip ) && state.shipSpot( seat , way.edge , setup_vertex )
	} else {
		result = state.Players[ seat ].Roads > 0 && state.freeKind( RebuildRoad ) && state.roadSpot( seat , way.edge , setup_vertex )
	}
	return
}

// anyRoute is the first road or ship seat may place for nothing.
func ( state *State ) anyRoute( seat int , setup_vertex int ) ( action Action ) {
	if spots := state.roadSpots( seat , setup_vertex ); len( spots ) > 0 && state.Players[ seat ].Roads > 0 && state.freeKind( RebuildRoad ) {
		action = Action{ Type: ActBuildRoad , Edge: spots[ 0 ] }
		return
	}
	if state.Phase == PhaseRoadBuilding && state.freeRepair( seat ) {
		action = Action{ Type: ActRepairRoad , Edge: state.damaged( seat )[ 0 ] }
		return
	}
	action = Action{ Type: ActBuildShip , Edge: first( state.shipSpots( seat , setup_vertex ) ) }
	return
}

// lures is whether this map has things to reach beyond places to settle.
func ( state *State ) lures() ( result bool ) {
	mode := state.mode()
	result = mode != nil && mode.aim != nil
	return
}

// botRoute is the best open settlement spot seat can reach, or whatever else
// the map offers on the way (seaMode.aim), and the first piece to build
// toward it. Roads and ships are searched together, changing from one to the
// other only at seat's own buildings. From from_vertex alone during setup.
func ( state *State ) botRoute( p *BotProfile , seat int , from_vertex int ) ( best route ) {
	board := &state.Board
	mode := state.mode()
	player := state.Players[ seat ]
	scarce , have := state.scarcity( p ) , state.production( seat )
	best = route{ target: -1 , edge: -1 }
	depth := p.RoadSearchDepth
	if mode != nil { depth += 2 }
	type step struct{
		vertex , first int
		ship , first_ship bool
		depth int
	}
	seen := map[ [ 2 ]int ]bool{}
	queue := []step{}
	push := func( next step ) {
		kind := 0
		if next.ship { kind = 1 }
		key := [ 2 ]int{ next.vertex , kind }
		if seen[ key ] { return }
		seen[ key ] = true
		queue = append( queue , next )
	}
	// arrive carries on by the same kind of piece, or by either from a
	// building of seat's own.
	arrive := func( next step ) {
		push( next )
		if mode != nil && board.Vertices[ next.vertex ].Owner == seat {
			next.ship = !next.ship
			push( next )
		}
	}
	consider := func( value int , target int , at step ) {
		value = value * 10 / ( 10 + p.RoadDistancePenalty * at.depth )
		if value > best.value { best = route{ target: target , edge: at.first , ship: at.first_ship , length: at.depth , value: value } }
	}
	if from_vertex >= 0 {
		arrive( step{ vertex: from_vertex , first: -1 } )
	} else {
		for v , vertex := range board.Vertices {
			// No ship sails on from a conquered building (X-16).
			if vertex.Owner == seat && state.fallen( v ) { push( step{ vertex: v , first: -1 } ) } else if vertex.Owner == seat { arrive( step{ vertex: v , first: -1 } ) }
			if vertex.Owner == seat || state.blocks( v , seat ) { continue }
			for _ , e := range vertex.Edges {
				if board.Edges[ e ].Owner == seat && ( !board.Edges[ e ].ship() || state.anchored( seat , e ) ) { push( step{ vertex: v , first: -1 , ship: board.Edges[ e ].ship() } ) }
			}
		}
	}
	for len( queue ) > 0 {
		current := queue[ 0 ]
		queue = queue[ 1: ]
		if current.depth > 0 && ( mode == nil || player.Settlements > 0 ) && state.freeSpot( seat , current.vertex ) {
			value := state.spotValue( p , seat , current.vertex , scarce , have )
			if state.lures() { value += mode.aim( state , seat , current.vertex , -1 ) }
			consider( value , current.vertex , current )
		}
		if current.depth >= depth { continue }
		// A rival's building blocks the way on, along our own roads too.
		if state.blocks( current.vertex , seat ) { continue }
		for _ , e := range board.Vertices[ current.vertex ].Edges {
			edge := board.Edges[ e ]
			if edge.Neutral { continue }
			if edge.Owner >= 0 && ( edge.Owner != seat || edge.ship() != current.ship ) { continue }
			next := current
			next.vertex = edge.other( current.vertex )
			if edge.Owner < 0 {
				if current.ship {
					if state.explorers() || player.Ships <= current.depth || !board.seaSide( e ) || state.pirateBlocks( e ) { continue }
					if mode.sail != nil && !mode.sail( state , seat , e ) { continue }
				} else if player.Roads <= current.depth || !board.roadSide( e ) {
					continue
				}
				next.depth++
				if next.first < 0 { next.first , next.first_ship = e , current.ship }
				if state.lures() { consider( mode.aim( state , seat , next.vertex , e ) , next.vertex , next ) }
			}
			arrive( next )
		}
	}
	return
}

// botFreeRoad spends a road building card's piece: toward the best spot, or
// else where it makes the route longest.
func ( state *State ) botFreeRoad( p *BotProfile , seat int ) ( action Action ) {
	if state.freeRepair( seat ) {
		action = state.anyRoute( seat , -1 )
		return
	}
	way := state.botRoute( p , seat , -1 )
	if way.edge >= 0 && state.fits( seat , way , -1 ) {
		action = way.action()
		return
	}
	action = state.anyRoute( seat , -1 )
	best := -1
	try := func( spots []int , ship bool ) {
		for _ , spot := range spots {
			edge := &state.Board.Edges[ spot ]
			kind := KindRoad
			if ship { kind = KindShip }
			edge.lay( seat , kind )
			length := state.roadLength( seat )
			edge.lift()
			if length > best { best , action = length , route{ edge: spot , ship: ship }.action() }
		}
	}
	if state.Players[ seat ].Roads > 0 && state.freeKind( RebuildRoad ) { try( state.roadSpots( seat , -1 ) , false ) }
	if state.Players[ seat ].Ships > 0 && state.freeKind( RebuildShip ) { try( state.shipSpots( seat , -1 ) , true ) }
	return
}

// ---- at sea --------------------------------------------------------------------

// What a point is worth to a bot beside production, in tenths of a pip, and
// what a pip of gold is.
const (
	seaPoint = 40
	goldPip  = 12
)

// seaValue is what a settlement on vertex is worth on a sea map beyond its
// resources: gold, and the points for a new island.
func ( state *State ) seaValue( seat int , vertex int ) ( value int ) {
	if state.mode() == nil { return }
	for _ , index := range state.Board.Vertices[ vertex ].Hexes {
		if hex := state.Board.Hexes[ index ]; hex.Terrain == GoldField { value += goldPip * pips( hex.Number ) }
	}
	if state.Board.Vertices[ vertex ].Owner < 0 { value += seaPoint * state.newIsland( seat , vertex ) }
	return
}

// seaStart favors a starting corner on the water until seat has one.
func ( state *State ) seaStart( seat int , vertex int ) ( value int ) {
	if state.mode() == nil || !state.Board.touches( vertex , Sea ) { return }
	for v , other := range state.Board.Vertices {
		if other.Owner == seat && state.Board.touches( v , Sea ) { return }
	}
	value = 25
	return
}

// botRob sends the bandit or the pirate, whichever gains more: the bandit by
// how much better its new hex is than the one it leaves, the pirate by whom
// it can rob.
func ( state *State ) botRob( p *BotProfile , seat int ) ( action Action ) {
	hex , value := state.botRobberHex( p , seat )
	action = Action{ Type: ActMoveRobber , Hex: hex }
	if hex >= 0 { value -= state.blockValue( p , seat , state.Board.Robber ) } else { value = -1 << 30 }
	for _ , spot := range state.pirateSpots() {
		gain := -30 * state.shipsBeside( seat , spot )
		best := 0
		for _ , rival := range state.pirateVictims( spot ) {
			worth := 15 + 2 * state.threat( p , rival )
			if state.Players[ rival ].Cloth > 0 { worth += 25 }
			best = max( best , worth )
		}
		gain += best
		if gain > value { value , action = gain , Action{ Type: ActMovePirate , Hex: spot } }
	}
	return
}

// shipsBeside is how many of seat's ships lie along hex.
func ( state *State ) shipsBeside( seat int , hex int ) ( count int ) {
	for _ , edge := range state.Board.Edges {
		if edge.ship() && edge.Owner == seat && has( edge.Hexes , hex ) { count++ }
	}
	return
}

// robbing is the steal from target: its cloth when the pirate may take it.
func ( state *State ) robbing( target int ) ( action Action ) {
	action = Action{ Type: ActSteal , Target: target }
	if state.StealBy == StealPirate && state.Players[ target ].Cloth > 0 { action.Take = TakeCloth }
	return
}

// botGold picks count resources the bank has, the most needed first.
func ( state *State ) botGold( need Res , count int ) ( want Res ) {
	for ; count > 0; count-- {
		pick := -1
		for r := 0; r < NumResources; r++ {
			if state.Bank[ r ] > want[ r ] && ( pick < 0 || need[ r ] > need[ pick ] ) { pick = r }
		}
		if pick < 0 { return }
		want[ pick ]++
		need[ pick ] -= 4
	}
	return
}
