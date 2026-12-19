package engine

// The knights on the board (spec C-7.4 and C-8).

const KnightMax = 3

// KnightPiece is a knight on a corner. Ready is whether it may still act in
// its owner's present action phase, Promoted whether it has gone up this turn.
type KnightPiece struct {
	Seat     int  `json:"seat"`
	Level    int  `json:"level"`
	Active   bool `json:"active"`
	Ready    bool `json:"ready"`
	Promoted bool `json:"promoted,omitempty"`
}

// KnightMove is a ready knight and where it may go: To are empty corners, Foes
// corners with a weaker rival it can drive off.
type KnightMove struct {
	From int   `json:"from"`
	To   []int `json:"to"`
	Foes []int `json:"foes"`
}

// rivalKnight is whether a knight of somebody else's than seat stands on vertex.
func ( state *State ) rivalKnight( vertex int , seat int ) ( result bool ) {
	piece := state.Board.Vertices[ vertex ].Knight
	result = piece != nil && piece.Seat != seat
	return
}

// knightAt is seat's own knight on vertex, or nil.
func ( state *State ) knightAt( seat int , vertex int ) ( piece *KnightPiece ) {
	if vertex < 0 || vertex >= len( state.Board.Vertices ) { return }
	if found := state.Board.Vertices[ vertex ].Knight; found != nil && found.Seat == seat { piece = found }
	return
}

// knightSpots is the corners where seat has a knight that ok accepts.
func ( state *State ) knightSpots( seat int , ok func( piece KnightPiece ) bool ) ( spots []int ) {
	spots = []int{}
	for i , vertex := range state.Board.Vertices {
		if vertex.Knight != nil && vertex.Knight.Seat == seat && ok( *vertex.Knight ) { spots = append( spots , i ) }
	}
	return
}

func anyKnight( KnightPiece ) ( result bool ) { result = true; return }

// knightsLeft is seat's pieces of a level not on the board.
func ( state *State ) knightsLeft( seat int , level int ) ( count int ) {
	count = PiecesKnights - len( state.knightSpots( seat , func( piece KnightPiece ) bool { return piece.Level == level } ) )
	return
}

// contribution is the strength seat's active knights add to the defense.
func ( state *State ) contribution( seat int ) ( strength int ) {
	for _ , vertex := range state.Board.Vertices {
		if vertex.Knight != nil && vertex.Knight.Seat == seat && vertex.Knight.Active { strength += vertex.Knight.Level }
	}
	return
}

// beginActions starts the actor's action phase: the knights awake now may act
// in it, and none has been promoted yet (C-7.4.3).
func ( state *State ) beginActions() {
	for i := range state.Board.Vertices {
		piece := state.Board.Vertices[ i ].Knight
		if piece == nil { continue }
		piece.Ready = piece.Active && piece.Seat == state.Actor
		piece.Promoted = false
	}
}

// empty is a corner with nothing on it that a piece may stand on: a knight
// passes a commodity hex's plaza but never stops there (X-17).
func ( state *State ) empty( vertex int ) ( result bool ) {
	corner := state.Board.Vertices[ vertex ]
	result = corner.Owner < 0 && corner.Knight == nil && state.Board.plazaAt( vertex ) < 0
	return
}

// recruitSpots is the empty corners on seat's routes (C-7.4.1), those with sea
// on every side aside (C-15).
func ( state *State ) recruitSpots( seat int ) ( spots []int ) {
	spots = []int{}
	for i := range state.Board.Vertices {
		if state.empty( i ) && state.Board.dry( i ) && state.onRoute( seat , i ) { spots = append( spots , i ) }
	}
	return
}

func ( state *State ) onRoute( seat int , vertex int ) ( result bool ) {
	for _ , edge := range state.Board.Vertices[ vertex ].Edges {
		if state.Board.Edges[ edge ].Owner == seat { result = true }
	}
	return
}

// reach is what seat's knight on from can walk to along its own routes: empty
// corners, and corners where a rival's knight stands. It passes seat's own
// pieces and stops at anybody else's. A route changes between roads and ships
// only at a building of seat's (S-6.1), or where the knight sets out.
func ( state *State ) reach( seat int , from int ) ( open []int , foes []int ) {
	open , foes = []int{} , []int{}
	type step struct{
		vertex int
		ship   bool
	}
	seen , found := map[ step ]bool{} , map[ int ]bool{ from: true }
	queue := []step{ { vertex: from } }
	for len( queue ) > 0 {
		at := queue[ 0 ]
		queue = queue[ 1: ]
		either := at.vertex == from || state.Board.Vertices[ at.vertex ].Owner == seat
		for _ , index := range state.Board.Vertices[ at.vertex ].Edges {
			edge := state.Board.Edges[ index ]
			next := step{ vertex: edge.other( at.vertex ) , ship: edge.ship() }
			if edge.Owner != seat || seen[ next ] || next.vertex == from || ( !either && next.ship != at.ship ) { continue }
			seen[ next ] = true
			known := found[ next.vertex ]
			found[ next.vertex ] = true
			if !known && state.rivalKnight( next.vertex , seat ) { foes = append( foes , next.vertex ) }
			if state.blocks( next.vertex , seat ) { continue }
			if !known && state.empty( next.vertex ) { open = append( open , next.vertex ) }
			queue = append( queue , next )
		}
	}
	return
}

func ( state *State ) knightMoves( seat int ) ( moves []KnightMove ) {
	moves = []KnightMove{}
	for _ , from := range state.knightSpots( seat , func( piece KnightPiece ) bool { return piece.Ready && piece.Active } ) {
		open , foes := state.reach( seat , from )
		weaker := []int{}
		for _ , vertex := range foes {
			if state.Board.Vertices[ vertex ].Knight.Level < state.Board.Vertices[ from ].Knight.Level { weaker = append( weaker , vertex ) }
		}
		if len( open ) + len( weaker ) > 0 { moves = append( moves , KnightMove{ From: from , To: open , Foes: weaker } ) }
	}
	return
}

// promotable is seat's knights that may go up a level now, the cost aside
// (C-7.4.2).
func ( state *State ) promotable( seat int ) ( spots []int ) {
	spots = state.knightSpots( seat , func( piece KnightPiece ) bool {
		if piece.Promoted || piece.Level >= KnightMax || state.knightsLeft( seat , piece.Level + 1 ) <= 0 { return false }
		return piece.Level + 1 < KnightMax || state.level( seat , Politics ) >= ImproveSkill
	} )
	return
}

// chasers is seat's knights that may drive off the bandit (C-8.3) or the pirate
// (C-15), whichever stands on hex, -1 while it is off the board.
func ( state *State ) chasers( seat int , hex int ) ( spots []int ) {
	spots = []int{}
	if hex < 0 { return }
	for _ , vertex := range state.knightSpots( seat , func( piece KnightPiece ) bool { return piece.Ready && piece.Active } ) {
		if has( state.Board.Vertices[ vertex ].Hexes , hex ) { spots = append( spots , vertex ) }
	}
	return
}

// ---- the moves ---------------------------------------------------------------

func ( state *State ) recruitKnight( seat int , vertex int ) ( err error ) {
	if err = state.citiesPhase(); err != nil { return }
	if state.knightsLeft( seat , 1 ) <= 0 {
		err = refuse( "you have no basic knights left: promote one first" )
		return
	}
	if !has( state.recruitSpots( seat ) , vertex ) {
		err = refuse( "a knight starts on an empty corner beside your road" )
		return
	}
	if err = state.pay( seat , CostKnight ); err != nil { return }
	state.log( seat , "recruit_knight" , map[ string ]any{ "vertex": vertex } )
	state.placeKnight( vertex , KnightPiece{ Seat: seat , Level: 1 } )
	return
}

// placeKnight stands a knight on a corner, which may cut a route.
func ( state *State ) placeKnight( vertex int , piece KnightPiece ) {
	state.Board.Vertices[ vertex ].Knight = &piece
	state.updateLongestRoad()
}

func ( state *State ) promoteKnight( seat int , vertex int ) ( err error ) {
	if err = state.citiesPhase(); err != nil { return }
	if !has( state.promotable( seat ) , vertex ) {
		err = refuse( "that knight cannot be promoted now" )
		return
	}
	if state.Cities.Promotions > 0 {
		state.Cities.Promotions--
	} else if err = state.pay( seat , CostKnight ); err != nil {
		return
	}
	piece := state.Board.Vertices[ vertex ].Knight
	piece.Level++
	piece.Promoted = true
	state.log( seat , "promote_knight" , map[ string ]any{ "vertex": vertex , "level": piece.Level } )
	return
}

func ( state *State ) activateKnight( seat int , vertex int ) ( err error ) {
	if err = state.citiesPhase(); err != nil { return }
	piece := state.knightAt( seat , vertex )
	if piece == nil || piece.Active {
		err = refuse( "choose one of your inactive knights" )
		return
	}
	if err = state.pay( seat , CostActivate ); err != nil { return }
	piece.Active = true
	state.log( seat , "activate_knight" , map[ string ]any{ "vertex": vertex } )
	return
}

// moveKnight walks a knight to an empty corner or drives a weaker rival off
// its corner (C-8.1, C-8.2).
func ( state *State ) moveKnight( seat int , from int , to int ) ( err error ) {
	if err = state.citiesPhase(); err != nil { return }
	for _ , move := range state.knightMoves( seat ) {
		if move.From != from { continue }
		foe := has( move.Foes , to )
		if !foe && !has( move.To , to ) { break }
		piece := *state.Board.Vertices[ from ].Knight
		piece.Active , piece.Ready = false , false
		state.Board.Vertices[ from ].Knight = nil
		var driven *KnightPiece
		if foe {
			driven = state.Board.Vertices[ to ].Knight
			state.log( seat , "displace_knight" , map[ string ]any{ "target": driven.Seat , "from": from , "vertex": to } )
		} else {
			state.log( seat , "move_knight" , map[ string ]any{ "from": from , "vertex": to } )
		}
		state.placeKnight( to , piece )
		if driven != nil { state.rehome( to , *driven ) }
		return
	}
	err = refuse( "that knight cannot go there now" )
	return
}

// rehome finds a place for a knight driven off vertex: its owner chooses, and
// with nowhere to go it leaves the board.
func ( state *State ) rehome( vertex int , piece KnightPiece ) {
	open , _ := state.reach( piece.Seat , vertex )
	switch len( open ) {
	case 0:
		state.log( piece.Seat , "knight_lost" , map[ string ]any{ "vertex": vertex , "level": piece.Level } )
		state.updateLongestRoad()
	case 1:
		state.retreat( open[ 0 ] , piece )
	default:
		state.ask( Choice{ Kind: ChoiceRetreat , Seat: piece.Seat , Count: 1 , Spots: open , Knight: &piece } )
	}
}

func ( state *State ) retreat( vertex int , piece KnightPiece ) {
	state.log( piece.Seat , "knight_retreat" , map[ string ]any{ "vertex": vertex } )
	state.placeKnight( vertex , piece )
}

func ( state *State ) chaseRobber( seat int , vertex int ) ( err error ) {
	if err = state.citiesPhase(); err != nil { return }
	if !has( state.chasers( seat , state.Board.Robber ) , vertex ) {
		err = refuse( "only a ready knight beside the bandit can chase it off" )
		return
	}
	state.log( seat , "chase_robber" , map[ string ]any{ "vertex": vertex } )
	state.chase( vertex , StealBandit )
	return
}

// drivePirate is chaseRobber for the pirate of a sea map (C-15).
func ( state *State ) drivePirate( seat int , vertex int ) ( err error ) {
	if err = state.citiesPhase(); err != nil { return }
	if !has( state.chasers( seat , state.Board.Pirate ) , vertex ) {
		err = refuse( "only a ready knight beside the pirate can chase it off" )
		return
	}
	state.log( seat , "chase_pirate" , map[ string ]any{ "vertex": vertex } )
	state.chase( vertex , StealPirate )
	return
}

// chase spends the knight on vertex, and has the actor move what it drove off
// and not the other of the two.
func ( state *State ) chase( vertex int , what string ) {
	piece := state.Board.Vertices[ vertex ].Knight
	piece.Active , piece.Ready = false , false
	state.Cities.Chasing = what
	state.interrupt( PhaseRobber )
}

// chased is whether a knight has driven this one of the two off and the actor
// is to move it.
func ( state *State ) chased( what string ) ( result bool ) {
	result = state.Cities != nil && state.Cities.Chasing == what
	return
}

// strands is whether a knight of seat's would stand on no road or ship of its
// own without this ship, which therefore may not move (C-15).
func ( state *State ) strands( seat int , edge_index int ) ( result bool ) {
	edge := state.Board.Edges[ edge_index ]
	for _ , end := range []int{ edge.A , edge.B } {
		if state.knightAt( seat , end ) == nil { continue }
		held := false
		for _ , next := range state.Board.Vertices[ end ].Edges {
			if next != edge_index && state.Board.Edges[ next ].Owner == seat { held = true }
		}
		if !held { result = true }
	}
	return
}
