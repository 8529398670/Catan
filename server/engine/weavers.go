package engine

import (
	rand "math/rand/v2"
)

// Weaver Isles (S-9.3): two long islands with villages of weavers between
// them. Ships that link a building to a village open trade with it, and its
// number then pays cloth. Two cloth are a point.

// Village is a place on a corner of a village island, with the cloth it
// still has. Its Number is rolled like a hex's.
type Village struct {
	Vertex int `json:"vertex"`
	Number int `json:"number"`
	Cloth  int `json:"cloth"`
}

const (
	VillageCloth = 5
	ClothStock   = 10
)

var weaversMode = &seaMode{
	win: 14 , no_route: true , board: mapWeavers , begin: weaversBegin , settle: weaversSettle , bandit: weaversBandit ,
	placed: weaversPlaced , moored: weaversMoored , pirate_ready: weaversPirate , produced: weaversProduced , ending: weaversEnding , aim: weaversAim ,
	points: func( state *State , seat int ) int { return state.Players[ seat ].Cloth / 2 } ,
}

func mapWeavers( rng *rand.Rand , seats int , scenario string ) ( board Board ) {
	board = retry( func() ( c *chart , ok bool ) {
		c = newChart( rng , seats , scenario , 11 , seaWidth( seats ) )
		size := bySeats( seats , 10 , 11 , 15 )
		islands := [][]int{}
		for _ , rows := range [][ 2 ]int{ { 1 , 2 } , { 8 , 9 } } {
			free := []int{}
			for _ , cell := range c.inner {
				if c.row[ cell ] == rows[ 0 ] || c.row[ cell ] == rows[ 1 ] { free = append( free , cell ) }
			}
			island := c.grow( c.any( free ) , size , free )
			if len( island ) < size { return }
			islands = append( islands , island )
		}
		// One village island near each shore, the rest in the middle.
		rows := []int{ 4 , 5 , 5 , 6 }
		numbers := []int{ 3 , 4 , 5 , 6 , 8 , 9 , 10 , 11 }
		if seats >= 5 { rows , numbers = []int{ 4 , 4 , 5 , 5 , 6 , 6 } , append( numbers , 4 , 5 , 9 , 10 ) }
		rng.Shuffle( len( numbers ) , func( i int , j int ) { numbers[ i ] , numbers[ j ] = numbers[ j ] , numbers[ i ] } )
		isles := []int{}
		for _ , row := range rows {
			free := []int{}
			for _ , cell := range c.inner {
				if c.row[ cell ] == row && !has( isles , cell ) && !has( c.shore( isles ) , cell ) { free = append( free , cell ) }
			}
			if len( free ) == 0 { return }
			isles = append( isles , c.any( free ) )
		}
		c.paintIslands( islands , 1 , 0 , 0 )
		for i , isle := range isles {
			hex := &c.board.Hexes[ isle ]
			hex.Terrain = Desert
			if i % 2 == 0 { hex.Terrain = GoldField }
			for k , corner := range []int{ 0 , 3 } {
				c.board.Villages = append( c.board.Villages , Village{ Vertex: hex.Vertices[ corner ] , Number: numbers[ i * 2 + k ] , Cloth: VillageCloth } )
			}
		}
		c.board.Start = []int{ 1 , 2 }
		ok = c.number( flat( islands ) ) && c.grounds( []int{ 1 } , []int{ 2 } , 2 ) && c.harbors( c.board.Start , seaHarborKinds( seats ) , nil ) && c.roomToStart( c.board.Start , 3 )
		c.blockers( c.board.Start )
		// The village deserts are not the bandit's.
		for i , hex := range c.board.Hexes {
			if hex.Number == 12 { c.board.Robber = i }
		}
		return
	} )
	return
}

// weaversBegin adds the third settlement's round, which is the one that pays.
func weaversBegin( state *State , rng *rand.Rand ) {
	state.ClothStock = ClothStock
	state.SetupOrder = append( state.SetupOrder , state.SetupOrder[ :len( state.Players ) ]... )
}

// weaversSettle and weaversBandit keep to the two long islands.
func weaversSettle( state *State , seat int , vertex int , setup bool ) ( result bool ) {
	result = len( state.Board.regions( vertex ) ) > 0
	return
}

func weaversBandit( state *State , hex int ) ( result bool ) {
	result = state.Board.Hexes[ hex ].Region > 0
	return
}

// linked is whether seat's own ships join a corner to one of its buildings. A
// rival's knight on the way does not undo it (C-15).
func ( state *State ) linked( seat int , vertex int ) ( result bool ) {
	board := &state.Board
	seen := map[ int ]bool{ vertex: true }
	queue := []int{ vertex }
	for len( queue ) > 0 {
		at := queue[ 0 ]
		queue = queue[ 1: ]
		if owner := board.Vertices[ at ].Owner; owner >= 0 {
			if owner == seat { return true }
			continue
		}
		for _ , index := range board.Vertices[ at ].Edges {
			edge := board.Edges[ index ]
			if next := edge.other( at ); edge.Owner == seat && edge.ship() && !seen[ next ] {
				seen[ next ] = true
				queue = append( queue , next )
			}
		}
	}
	return
}

func weaversPlaced( state *State , seat int , edge int ) {
	player := &state.Players[ seat ]
	for i := range state.Board.Villages {
		village := &state.Board.Villages[ i ]
		if has( player.Villages , i ) || !state.linked( seat , village.Vertex ) { continue }
		player.Villages = append( player.Villages , i )
		got := min( 1 , village.Cloth )
		village.Cloth -= got
		player.Cloth += got
		state.log( seat , "village" , map[ string ]any{ "vertex": village.Vertex , "number": village.Number , "cloth": got } )
	}
}

// weaversMoored is a ship a village link would break without.
func weaversMoored( state *State , seat int , edge int ) ( result bool ) {
	for _ , i := range state.Players[ seat ].Villages {
		vertex := state.Board.Villages[ i ].Vertex
		if vertex != state.Board.Edges[ edge ].A && vertex != state.Board.Edges[ edge ].B { continue }
		state.lift( edge , func() {
			if !state.linked( seat , vertex ) { result = true }
		} )
	}
	return
}

func weaversPirate( state *State , seat int ) ( result bool ) {
	result = len( state.Players[ seat ].Villages ) > 0
	return
}

// weaversProduced pays cloth from each village whose number came up: from its
// own pile, and what that cannot cover from the stock beside the board. An
// empty village pays nothing.
func weaversProduced( state *State , sum int ) {
	for i := range state.Board.Villages {
		village := &state.Board.Villages[ i ]
		if village.Number != sum || village.Cloth == 0 { continue }
		takers := []int{}
		for k := range state.Players {
			seat := ( state.Turn + k ) % len( state.Players )
			player := &state.Players[ seat ]
			if !has( player.Villages , i ) || village.Cloth + state.ClothStock == 0 { continue }
			if village.Cloth > 0 { village.Cloth-- } else { state.ClothStock-- }
			player.Cloth++
			takers = append( takers , seat )
		}
		if len( takers ) > 0 { state.log( -1 , "cloth" , map[ string ]any{ "seats": takers , "number": village.Number , "left": village.Cloth } ) }
	}
}

// weaversEnding stops the game once five of every eight villages are empty:
// most points wins, then most cloth, and a tie in both is shared.
func weaversEnding( state *State , rng *rand.Rand , seat int ) {
	empty := 0
	for _ , village := range state.Board.Villages {
		if village.Cloth == 0 { empty++ }
	}
	if empty * 8 < len( state.Board.Villages ) * 5 { return }
	best := -1
	winners := []int{}
	for other := range state.Players {
		score := state.Points( other , true ) * 1000 + state.Players[ other ].Cloth
		if score > best { best , winners = score , nil }
		if score == best { winners = append( winners , other ) }
	}
	state.log( -1 , "villages_empty" , map[ string ]any{ "count": empty } )
	state.finish( winners... )
}

// weaversAim: a village not traded with yet is worth its pips in cloth.
func weaversAim( state *State , seat int , vertex int , edge int ) ( value int ) {
	for i , village := range state.Board.Villages {
		if village.Vertex == vertex && village.Cloth > 1 && !has( state.Players[ seat ].Villages , i ) { value = 60 + 22 * pips( village.Number ) }
	}
	return
}
