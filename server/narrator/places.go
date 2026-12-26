package narrator

import (
	math "math"
	slices "slices"
	strconv "strconv"
	strings "strings"

	engine "settlers/server/engine"
)

// Places by name. A hex is "mountains 8", a corner the hexes it touches
// ("mountains 8 + hills 5"), a side the two hexes it runs between, and a road
// the way it goes. Two places never share a name: more is said until they
// differ.

var compassNames = []string{ "east" , "southeast" , "south" , "southwest" , "west" , "northwest" , "north" , "northeast" }

// Coordinates are half hex widths and quarter hex heights, y downward
// (engine/board.go).
func heading( dx float64 , dy float64 ) ( way string ) {
	turn := math.Atan2( dy * 0.5 , dx * math.Sqrt( 3 ) / 2 ) / ( math.Pi / 4 )
	way = compassNames[ ( int( math.Round( turn ) ) + 8 ) % 8 ]
	return
}

func land( hex engine.Hex ) ( result bool ) { result = hex.Terrain != engine.Sea && hex.Terrain != engine.Fog; return }

func pips( hex engine.Hex ) ( count int ) {
	for _ , sum := range append( []int{ hex.Number , hex.Second } , hex.Lake... ) {
		if sum >= 2 && sum <= 12 && sum != 7 { count += 6 - max( sum - 7 , 7 - sum ) }
	}
	return
}

func ( narrator *Narrator ) compass( way string ) ( result string ) { result = narrator.text( "talk.compass." + way ); return }

// tell makes names differ: the ones shared get more( index ) added, and any
// still shared their number.
func tell( names []string , plain func( index int ) string , more func( index int ) string ) {
	for _ , add := range []func( index int ) string{ more , plain } {
		seen := map[ string ]int{}
		for _ , name := range names { seen[ name ]++ }
		for index , name := range names {
			if seen[ name ] > 1 { names[ index ] = name + add( index ) }
		}
	}
}

func ( narrator *Narrator ) nameHexes() {
	board := narrator.view.Board
	middle_x , middle_y , count := 0.0 , 0.0 , 0.0
	for _ , hex := range board.Hexes {
		if !land( hex ) { continue }
		middle_x , middle_y , count = middle_x + float64( hex.X ) , middle_y + float64( hex.Y ) , count + 1
	}
	if count > 0 { middle_x , middle_y = middle_x / count , middle_y / count }
	names := make( []string , len( board.Hexes ) )
	for index , hex := range board.Hexes {
		name := narrator.word( "game.terrain." + hex.Terrain )
		if hex.Council { name = narrator.word( "talk.council" ) }
		if hex.Shoal > 0 { name = narrator.word( "game.terrain.fish_shoal" ) + " " + strconv.Itoa( hex.Shoal ) }
		if hex.Number > 0 { name += " " + strconv.Itoa( hex.Number ) }
		if hex.Second > 0 { name += " " + narrator.text( "game.board.and" ) + " " + strconv.Itoa( hex.Second ) }
		names[ index ] = name
	}
	tell( names , func( index int ) string { return narrator.fill( "talk.numbered" , values{ "n": strconv.Itoa( index ) } ) } , func( index int ) ( more string ) {
		dx , dy := float64( board.Hexes[ index ].X ) - middle_x , float64( board.Hexes[ index ].Y ) - middle_y
		way := "middle"
		if math.Abs( dx ) > 1.01 || math.Abs( dy ) > 1.51 { way = heading( dx , dy ) }
		more = " " + narrator.fill( "talk.in_the" , values{ "way": narrator.compass( way ) } )
		return
	} )
	narrator.hexes = names
}

func ( narrator *Narrator ) nameCorners() {
	board := narrator.view.Board
	names := make( []string , len( board.Vertices ) )
	corner := func( index int , hex int ) ( result string ) {
		dx , dy := board.Vertices[ index ].X - board.Hexes[ hex ].X , board.Vertices[ index ].Y - board.Hexes[ hex ].Y
		result = narrator.fill( "talk.corner_of" , values{ "way": narrator.compass( heading( float64( dx ) , float64( dy ) ) ) , "hex": narrator.hexes[ hex ] } )
		return
	}
	for index , vertex := range board.Vertices {
		around := narrator.around( vertex.Hexes )
		switch {
		case len( around ) > 1:
			parts := []string{}
			for _ , hex := range around { parts = append( parts , narrator.hexes[ hex ] ) }
			names[ index ] = strings.Join( parts , " + " )
		case len( around ) == 1: names[ index ] = corner( index , around[ 0 ] )
		case len( vertex.Hexes ) > 0: names[ index ] = corner( index , vertex.Hexes[ 0 ] )
		}
	}
	tell( names , func( index int ) string { return narrator.fill( "talk.numbered_corner" , values{ "n": strconv.Itoa( index ) } ) } , func( index int ) ( more string ) {
		if around := narrator.around( board.Vertices[ index ].Hexes ); len( around ) > 1 { more = ", " + corner( index , around[ 0 ] ) }
		return
	} )
	narrator.corners = names
}

// around is the land among hexes.
func ( narrator *Narrator ) around( hexes []int ) ( result []int ) {
	for _ , hex := range hexes {
		if land( narrator.view.Board.Hexes[ hex ] ) { result = append( result , hex ) }
	}
	return
}

// Hex, Corner and Side name a place by its number.
func ( narrator *Narrator ) Hex( index int ) ( name string ) {
	if index >= 0 && index < len( narrator.hexes ) { name = narrator.hexes[ index ] }
	return
}

func ( narrator *Narrator ) Corner( index int ) ( name string ) {
	if index >= 0 && index < len( narrator.corners ) { name = narrator.corners[ index ] }
	return
}

func ( narrator *Narrator ) Side( index int ) ( name string ) {
	if index >= 0 && index < len( narrator.sides ) { name = narrator.sides[ index ] }
	return
}

func ( narrator *Narrator ) nameSides() {
	names := make( []string , len( narrator.view.Board.Edges ) )
	for index := range names { names[ index ] = narrator.sideName( index ) }
	numbered := func( index int ) string { return narrator.fill( "talk.numbered_side" , values{ "n": strconv.Itoa( index ) } ) }
	tell( names , numbered , numbered )
	narrator.sides = names
}

// sideName is "between mountains 8 and hills 5", or at the shore "north of
// mountains 8". The paths inside a hex (Traders & Barbarians) can come out
// alike.
func ( narrator *Narrator ) sideName( index int ) ( name string ) {
	board := narrator.view.Board
	edge := board.Edges[ index ]
	around := narrator.around( edge.Hexes )
	if len( around ) == 0 { around = edge.Hexes }
	switch {
	case len( around ) > 1:
		name = narrator.fill( "talk.between" , values{ "a": narrator.hexes[ around[ 0 ] ] , "b": narrator.hexes[ around[ 1 ] ] } )
	case len( around ) == 1:
		a , b , hex := board.Vertices[ edge.A ] , board.Vertices[ edge.B ] , board.Hexes[ around[ 0 ] ]
		way := heading( float64( a.X + b.X ) / 2 - float64( hex.X ) , float64( a.Y + b.Y ) / 2 - float64( hex.Y ) )
		name = narrator.fill( "talk.side_of" , values{ "way": narrator.compass( way ) , "hex": narrator.hexes[ around[ 0 ] ] } )
	}
	return
}

// reaches is whether the seat's own network comes to a corner.
func ( narrator *Narrator ) reaches( corner int ) ( result bool ) {
	board := narrator.view.Board
	result = board.Vertices[ corner ].Owner == narrator.view.You
	for _ , edge := range board.Vertices[ corner ].Edges { result = result || board.Edges[ edge ].Owner == narrator.view.You }
	return
}

// course is which way a new road on a side goes from the seat's network: its
// compass name, and the hex it points at (-1 for none). way is "" for one that
// joins two ends, or touches neither.
func ( narrator *Narrator ) course( index int ) ( way string , ahead int ) {
	ahead = -1
	board := narrator.view.Board
	edge := board.Edges[ index ]
	from , to := edge.A , edge.B
	if narrator.reaches( from ) == narrator.reaches( to ) { return }
	if narrator.reaches( to ) { from , to = to , from }
	start , end := board.Vertices[ from ] , board.Vertices[ to ]
	way = heading( float64( end.X - start.X ) , float64( end.Y - start.Y ) )
	for _ , hex := range end.Hexes {
		if !slices.Contains( edge.Hexes , hex ) { ahead = hex }
	}
	return
}

// Road is where a new road or ship goes: "north, toward forest 3, between
// hills 5 and fields 9".
func ( narrator *Narrator ) Road( index int ) ( name string ) {
	name = narrator.Side( index )
	way , ahead := narrator.course( index )
	if way == "" { return }
	toward := narrator.text( "talk.coast" )
	if ahead >= 0 && land( narrator.view.Board.Hexes[ ahead ] ) { toward = narrator.hexes[ ahead ] }
	if ahead >= 0 && narrator.view.Board.Hexes[ ahead ].Terrain == engine.Fog { toward = narrator.word( "game.terrain.fog" ) }
	name = narrator.fill( "talk.road" , values{ "way": narrator.compass( way ) , "toward": toward , "side": name } )
	return
}

// worth is what a corner is good for: how often it pays, and its harbor.
func ( narrator *Narrator ) worth( index int ) ( note string ) {
	vertex , count := narrator.view.Board.Vertices[ index ] , 0
	for _ , hex := range vertex.Hexes { count += pips( narrator.view.Board.Hexes[ hex ] ) }
	note = narrator.count( "talk.pips" , count , nil )
	if vertex.Harbor >= 0 { note += ", " + narrator.fill( "talk.with_harbor" , values{ "harbor": narrator.Harbor( narrator.view.Board.Harbors[ vertex.Harbor ].Resource ) } ) }
	return
}
