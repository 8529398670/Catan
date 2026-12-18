package engine

// Explorers & Pirates for five and six players (E-22): Pirate Lairs, Fish for
// Catan, Spices for Catan and Explorers & Pirates on maps of nine rows, with
// more of everything that lies face down or beside the board. Land Ho! has no
// such map. The rules are the same; the turns are paired (E-22.3), the second
// player's part being an action and a movement phase (passTurn in apply.go).

// largeIsland is the starting island every map shares (E-22.2), its first hex
// in the middle row the pasture printed on the frame. The other 21 are dealt
// at random in every scenario (shuffleIsland), so only how many there are of
// each terrain matters here; the numbers stay where they are.
var largeIsland = [][]mapCell{
	{ { 4 , Hills , 2 } , { 6 , Forest , 9 } },
	{ { 3 , Pasture , 11 } , { 5 , Fields , 8 } },
	{ { 2 , Mountains , 4 } , { 4 , Hills , 10 } },
	{ { 1 , Forest , 10 } , { 3 , Pasture , 3 } , { 5 , Fields , 8 } },
	{ { 0 , Pasture , 6 } , { 2 , Mountains , 5 } , { 4 , Hills , 4 } , { 6 , Forest , 5 } },
	{ { 1 , Pasture , 3 } , { 3 , Fields , 10 } , { 5 , Mountains , 6 } },
	{ { 2 , Forest , 8 } , { 4 , Pasture , 4 } },
	{ { 3 , Mountains , 11 } , { 5 , Forest , 6 } },
	{ { 4 , Pasture , 12 } , { 6 , Mountains , 9 } },
}

// largeMap is what the maps differ in, read from the printed ones: where the
// top row ends, the parrot hexes of rows 1 to 4, and whether the council hex
// is there. Each row down to the fourth ends a step further east and the
// middle one a step back; the goose region is the parrot one upside down, and
// every hex not named is sea.
type largeMap struct {
	east    int
	council bool
	parrots [][]int
}

var (
	largeLairsMap  = largeMap{ 16 , false , [][]int{ { 12 , 16 } , { 11 , 13 , 15 , 17 } , { 10 , 12 , 14 , 16 , 18 } , { 11 , 15 , 19 } } }
	largeFishMap   = largeMap{ 18 , true , [][]int{ { 12 , 16 , 18 } , { 11 , 13 , 15 , 17 , 19 } , { 10 , 12 , 14 , 20 } , { 11 , 15 , 17 , 21 } } }
	largeVoyageMap = largeMap{ 20 , true , [][]int{ { 12 , 16 , 20 } , { 11 , 13 , 15 , 17 , 19 , 21 } , { 10 , 12 , 14 , 16 , 18 , 20 , 22 } , { 11 , 15 , 19 , 23 } } }
)

// What each region's face-down hexes are, and its number discs (E-22.2). The
// land and the discs are the same in every scenario.
var (
	largeNorthLand  = map[ string ]int{ Hills: 1 , Forest: 2 , Pasture: 1 , Fields: 2 , Mountains: 3 }
	largeSouthLand  = map[ string ]int{ Hills: 2 , Forest: 1 , Pasture: 2 , Fields: 2 , Mountains: 2 }
	largeNorthDiscs = []int{ 2 , 3 , 4 , 5 , 5 , 6 , 9 , 9 , 10 }
	largeSouthDiscs = []int{ 3 , 4 , 4 , 5 , 8 , 9 , 10 , 10 , 11 }
	// largeExtras is what either region hides beside its land.
	largeExtras = map[ string ]map[ string ]int{
		ScenarioPirateLairs: { Sea: 1 , GoldField: 4 },
		ScenarioFish:        { GoldField: 4 , FishShoal: 3 },
		ScenarioSpices:      { Sea: 1 , FishShoal: 3 , SpiceFarm: 3 },
		ScenarioVoyage:      { Sea: 1 , GoldField: 4 , FishShoal: 3 , SpiceFarm: 3 },
	}
	// largeLairTokens is the lair tokens: two more, a 9 and a 10 (E-22.1).
	largeLairTokens = append( append( []int{} , lairTokens... ) , 9 , 10 )
)

const (
	// LargeFishHauls and LargeSpiceSacks are the hauls and sacks beside the
	// board (E-22.2).
	LargeFishHauls  = 8
	LargeSpiceSacks = 36
)

// largeVoyage is whether the game is played on one of these maps.
func ( state *State ) largeVoyage() ( result bool ) {
	result = len( state.Players ) > ScenarioSeats && state.explorers()
	return
}

// largeRows is a scenario's map, as explorersBoard takes it.
func largeRows( scenario string ) ( rows [][]mapCell ) {
	plan := largeFishMap
	if scenario == ScenarioPirateLairs { plan = largeLairsMap }
	if scenario == ScenarioVoyage { plan = largeVoyageMap }
	middle := len( largeIsland ) / 2
	for row , island := range largeIsland {
		// How far down its half the row is, from the outside in.
		depth , kind := row , "n"
		if row > middle { depth , kind = len( largeIsland ) - 1 - row , "g" }
		hidden , east := []int{} , plan.east + depth
		if row == middle { east = plan.east + middle - 2 } else { hidden = plan.parrots[ depth ] }
		cells := append( []mapCell{} , island... )
		for x := island[ len( island ) - 1 ].x + 2; x <= east; x += 2 {
			cell := mapCell{ x , "s" , 0 }
			if has( hidden , x ) { cell.kind = kind }
			cells = append( cells , cell )
		}
		if row == middle && plan.council { cells[ len( island ) ].kind = "c" }
		rows = append( rows , cells )
	}
	return
}

// NewLargeExplorersBoard lays out a scenario's map for five or six players.
func NewLargeExplorersBoard( scenario string ) ( board Board ) {
	board = explorersBoard( largeRows( scenario ) )
	return
}

// largeDeck is land with what the scenario hides beside it.
func largeDeck( land map[ string ]int , scenario string ) ( hexes map[ string ]int ) {
	hexes = map[ string ]int{}
	for name , count := range land { hexes[ name ] = count }
	for name , count := range largeExtras[ scenario ] { hexes[ name ] += count }
	return
}

// fishHauls and spiceSacks are how many there are in the game.
func ( state *State ) fishHauls() ( count int ) {
	count = FishHauls
	if state.largeVoyage() { count = LargeFishHauls }
	return
}

func ( state *State ) spiceSacks() ( count int ) {
	count = SpiceSacks
	if state.largeVoyage() { count = LargeSpiceSacks }
	return
}
