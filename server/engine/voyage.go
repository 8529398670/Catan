package engine

// Explorers & Pirates' last scenario (E-21), named after the expansion: all
// three missions at once. Its face-down hexes hold the gold fields and pirate
// lairs of Pirate Lairs (pirates.go), the shoals of Fish for Catan (fish.go)
// and the spice farms of Spices for Catan (spice.go), so every one of the
// three tracks and bonus tiles is in play, and a crew may go to a lair or to
// a farm. Nothing here has rules of its own: lairMission, fishMission and
// spiceMission are all true. Played to 17.

// The map of E-21, read from the printed one: the island and the council hex
// of Spices for Catan, and both regions a hex wider again, with two gaps in
// the row nearest the middle. The island's land is shuffled in startFish.
var voyageRows = [][]mapCell{
	{ { 3 , Pasture , 11 } , { 5 , Forest , 9 } , { 7 , "s" , 0 } , { 9 , "s" , 0 } , { 11 , "n" , 0 } , { 13 , "n" , 0 } , { 15 , "n" , 0 } , { 17 , "n" , 0 } , { 19 , "n" , 0 } },
	{ { 2 , Fields , 3 } , { 4 , Pasture , 8 } , { 6 , "s" , 0 } , { 8 , "s" , 0 } , { 10 , "n" , 0 } , { 12 , "n" , 0 } , { 14 , "n" , 0 } , { 16 , "n" , 0 } , { 18 , "n" , 0 } , { 20 , "n" , 0 } },
	{ { 1 , Hills , 4 } , { 3 , Mountains , 10 } , { 5 , "s" , 0 } , { 7 , "s" , 0 } , { 9 , "n" , 0 } , { 11 , "n" , 0 } , { 13 , "s" , 0 } , { 15 , "n" , 0 } , { 17 , "s" , 0 } , { 19 , "n" , 0 } , { 21 , "n" , 0 } },
	{ { 0 , Pasture , 6 } , { 2 , Mountains , 12 } , { 4 , Forest , 8 } , { 6 , "c" , 0 } , { 8 , "s" , 0 } , { 10 , "s" , 0 } , { 12 , "s" , 0 } , { 14 , "s" , 0 } , { 16 , "s" , 0 } , { 18 , "s" , 0 } , { 20 , "s" , 0 } },
	{ { 1 , Fields , 10 } , { 3 , Pasture , 4 } , { 5 , "s" , 0 } , { 7 , "s" , 0 } , { 9 , "g" , 0 } , { 11 , "g" , 0 } , { 13 , "s" , 0 } , { 15 , "g" , 0 } , { 17 , "s" , 0 } , { 19 , "g" , 0 } , { 21 , "g" , 0 } },
	{ { 2 , Forest , 11 } , { 4 , Mountains , 6 } , { 6 , "s" , 0 } , { 8 , "s" , 0 } , { 10 , "g" , 0 } , { 12 , "g" , 0 } , { 14 , "g" , 0 } , { 16 , "g" , 0 } , { 18 , "g" , 0 } , { 20 , "g" , 0 } },
	{ { 3 , Hills , 3 } , { 5 , Forest , 5 } , { 7 , "s" , 0 } , { 9 , "s" , 0 } , { 11 , "g" , 0 } , { 13 , "g" , 0 } , { 15 , "g" , 0 } , { 17 , "g" , 0 } , { 19 , "g" , 0 } },
}

// What each region's face-down hexes are: one of its two sea hexes stays in
// the box (E-21). The number discs are the other scenarios'.
var (
	voyageNorth = map[ string ]int{ Sea: 1 , Hills: 1 , Forest: 1 , Pasture: 1 , Fields: 1 , Mountains: 2 , GoldField: 3 , FishShoal: 3 , SpiceFarm: 3 }
	voyageSouth = map[ string ]int{ Sea: 1 , Hills: 1 , Forest: 1 , Pasture: 1 , Fields: 2 , Mountains: 1 , GoldField: 3 , FishShoal: 3 , SpiceFarm: 3 }
)

// NewVoyageBoard lays out the map of E-21.
func NewVoyageBoard() ( board Board ) {
	board = explorersBoard( voyageRows )
	return
}
