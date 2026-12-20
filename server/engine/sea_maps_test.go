package engine

import (
	flag "flag"
	fmt "fmt"
	testing "testing"
	rand "math/rand/v2"
)

var seaDraw = flag.Bool( "sea.draw" , false , "print one board of every sea map" )

const seaSeeds = 150

// eachSeaMap runs check on many boards of every sea map and table size.
func eachSeaMap( t *testing.T , check func( t *testing.T , sea string , seats int , board *Board ) ) {
	for _ , sea := range SeaMaps {
		for seats := 2; seats <= 6; seats++ {
			t.Run( fmt.Sprintf( "%s/%d" , sea , seats ) , func( t *testing.T ) {
				t.Parallel()
				for seed := uint64( 1 ); seed <= seaSeeds; seed++ {
					rng := rand.New( rand.NewPCG( seed , 77 ) )
					board := seaModes[ sea ].board( rng , seats , false )
					check( t , sea , seats , &board )
					if t.Failed() { t.Fatalf( "seed %d" , seed ) }
				}
			} )
		}
	}
}

func TestSeaMapsList( t *testing.T ) {
	if len( SeaMaps ) != len( seaModes ) { t.Fatalf( "%d maps listed, %d modes" , len( SeaMaps ) , len( seaModes ) ) }
	for _ , sea := range SeaMaps {
		if !ValidSea( sea ) { t.Errorf( "%s has no mode" , sea ) }
	}
}

// Every board keeps to what the rules need of it.
func TestSeaMaps( t *testing.T ) {
	eachSeaMap( t , func( t *testing.T , sea string , seats int , board *Board ) {
		near := board.neighbors()
		land , gold := 0 , 0
		for i , hex := range board.Hexes {
			if len( near[ i ] ) < 6 && hex.Terrain != Sea { t.Errorf( "hex %d on the rim is %s" , i , hex.Terrain ) }
			if hex.land() || hex.Terrain == Fog { land++ }
			if hex.Terrain == GoldField { gold++ }
			switch hex.Terrain {
			case Sea , Fog , Desert:
				if hex.Number != 0 { t.Errorf( "%s hex %d has number %d" , hex.Terrain , i , hex.Number ) }
			default:
				if hex.Number == 0 && sea != "castaways" && sea != "weavers" { t.Errorf( "%s hex %d has no number" , hex.Terrain , i ) }
			}
			if red( hex.Number ) {
				if hex.Terrain == GoldField { t.Errorf( "red number on gold hex %d" , i ) }
				for _ , other := range near[ i ] {
					if red( board.Hexes[ other ].Number ) { t.Errorf( "red numbers touch at hexes %d and %d" , i , other ) }
				}
			}
		}
		if land < 6 * seats / 2 + 8 { t.Errorf( "only %d land hexes" , land ) }
		// Harbors: on the shore, no two on the same or neighboring corners.
		corners := map[ int ]bool{}
		for _ , harbor := range board.Harbors {
			if board.seaOf( harbor.Edge ) < 0 || !board.roadSide( harbor.Edge ) { t.Errorf( "harbor edge %d is not coast" , harbor.Edge ) }
			edge := board.Edges[ harbor.Edge ]
			if corners[ edge.A ] || corners[ edge.B ] { t.Errorf( "harbors share a corner" ) }
			corners[ edge.A ] , corners[ edge.B ] = true , true
		}
		want := len( seaHarborKinds( seats ) )
		switch sea {
		case "castaways": want = 0
		case "corsairs": want = bySeats( seats , 8 , 8 , 9 )
		}
		if len( board.Harbors ) != want { t.Errorf( "%d harbors, want %d" , len( board.Harbors ) , want ) }
		if board.Pirate >= 0 && board.Hexes[ board.Pirate ].Terrain != Sea { t.Errorf( "the pirate is on %s" , board.Hexes[ board.Pirate ].Terrain ) }
		if board.Robber >= 0 && !board.Hexes[ board.Robber ].land() { t.Errorf( "the bandit is at sea" ) }
		// Islands: one region is one piece of land, and a ship can reach all.
		seen := map[ int ]int{}
		for i , hex := range board.Hexes {
			if hex.Region == 0 || seen[ i ] > 0 { continue }
			for at , piece := range seen {
				if piece > 0 && board.Hexes[ at ].Region == hex.Region { t.Fatalf( "region %d is in two pieces" , hex.Region ) }
			}
			queue := []int{ i }
			seen[ i ] = 1
			for len( queue ) > 0 {
				at := queue[ 0 ]
				queue = queue[ 1: ]
				for _ , next := range near[ at ] {
					if seen[ next ] == 0 && board.Hexes[ next ].Region == hex.Region {
						seen[ next ] = 1
						queue = append( queue , next )
					}
				}
			}
		}
	} )
}

// The corsair fleet's course is a ring of open sea round the rocks, and every
// seat's line can be sailed at once.
func TestCorsairCourse( t *testing.T ) {
	for seats := 2; seats <= 6; seats++ {
		for seed := uint64( 1 ); seed <= seaSeeds; seed++ {
			state := seaGame( "corsairs" , seats , seed )
			board := &state.Board
			if len( board.Loop ) != 14 { t.Fatalf( "the course has %d hexes" , len( board.Loop ) ) }
			near := board.neighbors()
			for i , hex := range board.Loop {
				if board.Hexes[ hex ].Terrain != Sea { t.Fatalf( "the course crosses %s" , board.Hexes[ hex ].Terrain ) }
				if !has( near[ hex ] , board.Loop[ ( i + 1 ) % 14 ] ) { t.Fatalf( "the course jumps after step %d" , i ) }
			}
			if ( board.Haven >= 0 ) != ( seats >= 5 ) || ( board.Haven >= 0 && !has( board.Loop , board.Haven ) ) { t.Fatalf( "haven %d with %d seats" , board.Haven , seats ) }
			open := seats
			for step := 0; open > 0 && step < 40; step++ {
				open = 0
				for seat := range state.Players {
					next := state.lineNext( seat )
					if len( next ) == 0 { continue }
					open++
					if !state.shipSpot( seat , next[ 0 ] , -1 ) { t.Fatalf( "seat %d cannot sail edge %d" , seat , next[ 0 ] ) }
					board.Edges[ next[ 0 ] ].Owner = seat
					board.Edges[ next[ 0 ] ].Kind = KindShip
					state.Players[ seat ].Line = append( state.Players[ seat ].Line , next[ 0 ] )
				}
			}
			for seat := range state.Players {
				if !state.reached( seat ) { t.Fatalf( "%d seats, seed %d: seat %d cannot reach its stronghold" , seats , seed , seat ) }
				if length := len( state.Players[ seat ].Line ); length < 5 || length > 13 { t.Errorf( "a line of %d ships" , length ) }
			}
		}
	}
}

// seaGame is a new game on a sea map.
func seaGame( sea string , seats int , seed uint64 ) ( state *State ) {
	list := []SeatInfo{}
	for i := 0; i < seats; i++ { list = append( list , SeatInfo{ UserID: uint64( i + 1 ) , Name: string( rune( 'A' + i ) ) , Color: i } ) }
	state = New( rand.New( rand.NewPCG( seed , 77 ) ) , list , SeaOptions( seats , sea ) )
	return
}

func TestSeaDraw( t *testing.T ) {
	if !*seaDraw { t.Skip( "pass -sea.draw to print the boards" ) }
	short := map[ string ]string{ Sea: " ~ " , Fog: " ? " , Desert: "De" , GoldField: "Go" , Forest: "Fo" , Hills: "Hl" , Pasture: "Pa" , Fields: "Fi" , Mountains: "Mo" , Lake: "La" }
	for _ , sea := range SeaMaps {
		for _ , seats := range []int{ 3 , 4 , 6 } {
			board := seaGame( sea , seats , 3 ).Board
			fmt.Printf( "\n%s, %d seats: %d harbors, bandit %d, pirate %d\n" , sea , seats , len( board.Harbors ) , board.Robber , board.Pirate )
			last := -99
			for _ , hex := range board.Hexes {
				if hex.Y != last {
					fmt.Print( "\n" )
					if ( hex.X - board.Hexes[ 0 ].X ) % 2 == 0 { fmt.Print( "   " ) }
					last = hex.Y
				}
				text := short[ hex.Terrain ]
				if hex.land() { text = fmt.Sprintf( "%s%-2d%d" , text , hex.Number , hex.Region ) } else { text = " " + text + " " }
				fmt.Printf( "%-6s" , text )
			}
			fmt.Print( "\n" )
		}
	}
}
