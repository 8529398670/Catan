package engine

import (
	rand "math/rand/v2"
)

// Cities & Knights (docs/spec/03-cities-and-knights.md): what the expansion keeps
// beside the base game, commodities, walls, improvements and metropolises. The
// knights are in knights.go, the barbarians in barbarians.go and the progress
// cards in progress.go. State.Cities is nil in a game without it.

const (
	// CitiesWinPoints is what the expansion is usually played to (C-13).
	CitiesWinPoints = 13
	// CitiesSeaPoints is what it adds to a sea map's own points (C-15).
	CitiesSeaPoints = 2
	// CitiesVoyagePoints is what it adds to an Explorers & Pirates scenario's
	// (X-24).
	CitiesVoyagePoints = 5

	PiecesWalls   = 3
	PiecesKnights = 2 // of each level
	WallHand      = 2 // cards a wall adds to the hand limit on a 7

	ImproveMax    = 5
	ImproveSkill  = 3 // the level that gives a track's ability
	ImproveClaim  = 4 // the level that may claim its metropolis
	MetroPoints   = 2
)

// Improvement tracks, by index and by the ids the API uses.
const (
	Science  = 0
	Trading  = 1
	Politics = 2

	NumTracks = 3
)

var TrackNames = []string{ "science" , "trade" , "politics" }

// trackCard is the commodity each track is paid in.
var trackCard = [ NumTracks ]int{ Paper , Cloth , Coin }

// terrainCommodity is the second card a city takes in place of a resource.
var terrainCommodity = map[ string ]int{ Forest: Paper , Pasture: Cloth , Mountains: Coin }

// Costs of the expansion (C-2.7).
var (
	CostWall     = Res{ Brick: 2 }
	CostKnight   = Res{ Wool: 1 , Ore: 1 }
	CostActivate = Res{ Grain: 1 }
	CostMedicine = Res{ Grain: 1 , Ore: 2 }
	// CostMedicinePort is what the card asks for a harbor settlement (X-24).
	CostMedicinePort = Res{ Grain: 1 , Ore: 1 }
)

// Track is the index of a track id, or -1.
func Track( name string ) ( index int ) {
	index = -1
	for i , known := range TrackNames {
		if known == name { index = i }
	}
	return
}

// Card is the index of a resource or commodity id, or -1.
func Card( name string ) ( index int ) {
	index = -1
	for i , known := range CardNames {
		if known == name { index = i }
	}
	return
}

// Cities is the table's side of the expansion. The players' side is in Player,
// and what stands on a corner in Vertex.
type Cities struct {
	// Decks are the progress cards left per track, the next one first.
	Decks   [ NumTracks ][]string `json:"decks"`
	// Event is the event die: EventShip or a track id, empty before a roll.
	Event   string `json:"event"`
	// Ship is how far the barbarians have sailed, Attacks how often they landed.
	Ship    int    `json:"ship"`
	Attacks int    `json:"attacks"`
	// Tokens is the defender points left to award.
	Tokens  int    `json:"tokens"`
	// Merchant is the hex the merchant stands on and Trader the seat that has
	// it, both -1 while nobody does.
	Merchant int   `json:"merchant"`
	Trader   int   `json:"trader"`

	// What cards played this turn still allow: the dice chosen, improvements
	// at one commodity less, free promotions, the cards that trade at 2:1 and
	// the harbor offers left per seat.
	Alchemy    [ 2 ]int `json:"alchemy"`
	Cranes     int      `json:"cranes"`
	Promotions int      `json:"promotions"`
	Fleet      []int    `json:"fleet,omitempty"`
	Offers     []int    `json:"offers,omitempty"`

	// Where the map starts the bandit and, on a sea map (C-15), the pirate, who
	// wait off the board for the first attack, -1 for nowhere; which of the two a knight is
	// chasing off (StealBandit or StealPirate) while the actor moves it; and
	// the kind of piece a Diplomacy card lets its player build again, RebuildRoad
	// or RebuildShip.
	RobberStart int    `json:"robber_start"`
	PirateStart int    `json:"pirate_start"`
	Chasing     string `json:"chasing,omitempty"`
	Rebuild     string `json:"rebuild,omitempty"`
}

const (
	RebuildRoad = "road"
	RebuildShip = "ship"
)

// CitiesOptions is DefaultOptions with Cities & Knights on.
func CitiesOptions( seats int ) ( options Options ) {
	options = DefaultOptions( seats )
	options.Cities = true
	options.WinPoints = CitiesWinPoints
	return
}

// CitiesSeaOptions is SeaOptions with Cities & Knights on.
func CitiesSeaOptions( seats int , sea string ) ( options Options ) {
	options = SeaOptions( seats , sea )
	options.Cities = true
	options.WinPoints += CitiesSeaPoints
	return
}

// startCities sets the expansion out: commodities, progress decks, and the
// bandit and the pirate off the board until the first attack (C-3, C-15). There is no development
// deck.
func ( state *State ) startCities( rng *rand.Rand , large bool ) {
	stock , tokens := 12 , 6
	if large { stock , tokens = 18 , 8 }
	for _ , card := range trackCard { state.Bank[ card ] = stock }
	state.Deck = nil
	state.Cities = &Cities{ Tokens: tokens , Merchant: -1 , Trader: -1 , RobberStart: state.Board.Robber , PirateStart: -1 }
	if state.mode() != nil {
		state.Cities.PirateStart = state.Board.Pirate
		state.Board.Pirate = -1
	}
	state.Board.Robber = -1
	for track := range state.Cities.Decks {
		deck := []string{}
		for _ , card := range progressCards {
			if card.track != track { continue }
			for i := 0; i < card.copies; i++ { deck = append( deck , card.kind ) }
		}
		rng.Shuffle( len( deck ) , func( i int , j int ) { deck[ i ] , deck[ j ] = deck[ j ] , deck[ i ] } )
		state.Cities.Decks[ track ] = deck
	}
	for i := range state.Players { state.Players[ i ].Levels = make( []int , NumTracks ) }
}

// level is how far seat has come on a track.
func ( state *State ) level( seat int , track int ) ( level int ) {
	if levels := state.Players[ seat ].Levels; track < len( levels ) { level = levels[ track ] }
	return
}

// citiesPoints is a seat's points beyond the base game's (C-2.8).
func ( state *State ) citiesPoints( seat int ) ( points int ) {
	if state.Cities == nil { return }
	for _ , vertex := range state.Board.Vertices {
		if vertex.Owner == seat && vertex.Metropolis != "" { points += MetroPoints }
	}
	player := state.Players[ seat ]
	points += player.Tokens + len( player.Honors )
	if state.Cities.Trader == seat { points++ }
	return
}

// clearTurn ends what a turn's cards allowed.
func ( state *State ) clearTurn() {
	state.GoldBought = 0
	state.clearCommerce()
	state.clearDuel()
	state.clearExplorers()
	if state.Cities == nil { return }
	state.Cities.Alchemy = [ 2 ]int{}
	state.Cities.Cranes , state.Cities.Promotions = 0 , 0
	state.Cities.Fleet , state.Cities.Offers = nil , nil
}

// citiesRates lowers what seat pays the bank (C-6).
func ( state *State ) citiesRates( seat int , rates *Res ) {
	if state.Cities == nil { return }
	if state.level( seat , Trading ) >= ImproveSkill {
		for _ , card := range trackCard { rates[ card ] = 2 }
	}
	if state.Cities.Trader == seat && state.Cities.Merchant >= 0 {
		if resource , produces := terrainResource[ state.Board.Hexes[ state.Cities.Merchant ].Terrain ]; produces { rates[ resource ] = 2 }
	}
	if seat == state.Actor {
		for _ , card := range state.Cities.Fleet { rates[ card ] = 2 }
	}
}

// science offers a resource to everyone with the ability who got nothing from
// a roll (C-2.3.1). Gold is something: who may choose from it is in gold.
func ( state *State ) science( gains []Res , gold []bool ) {
	if state.Cities == nil { return }
	for seat , got := range gains {
		if got.Total() == 0 && !gold[ seat ] && state.level( seat , Science ) >= ImproveSkill { state.owe( seat , ChoiceScience , 1 ) }
	}
}

// ---- cities ------------------------------------------------------------------

// cityCorners is the corners where seat has a city, and the plain ones are those
// without a metropolis.
func ( state *State ) cityCorners( seat int , plain bool ) ( list []int ) {
	list = []int{}
	for i , vertex := range state.Board.Vertices {
		if vertex.Owner == seat && vertex.City && !( plain && vertex.Metropolis != "" ) { list = append( list , i ) }
	}
	return
}

// openCities is cityCorners without those the barbarians of Barbarian Attack
// have cut off, which neither let their owner improve nor take a metropolis
// (X-18).
func ( state *State ) openCities( seat int , plain bool ) ( list []int ) {
	list = []int{}
	for _ , vertex := range state.cityCorners( seat , plain ) {
		if !state.cutOff( vertex ) { list = append( list , vertex ) }
	}
	return
}

// ruined is a pillaged city of seat's that kept its piece for want of a
// settlement, -1 for none. It is rebuilt before any other (C-9.4).
func ( state *State ) ruined( seat int ) ( vertex int ) {
	vertex = -1
	for i , corner := range state.Board.Vertices {
		if corner.Owner == seat && corner.Ruined { vertex = i }
	}
	return
}

// cityPiece is whether seat has a city piece to build with.
func ( state *State ) cityPiece( seat int ) ( result bool ) {
	result = state.Players[ seat ].Cities > 0 || state.ruined( seat ) >= 0
	return
}

// raiseCity turns a settlement into a city.
func ( state *State ) raiseCity( seat int , vertex int ) {
	corner , player := &state.Board.Vertices[ vertex ] , &state.Players[ seat ]
	corner.City = true
	if corner.Ruined {
		corner.Ruined = false
	} else {
		player.Cities--
		player.Settlements++
	}
	state.log( seat , "build_city" , map[ string ]any{ "vertex": vertex } )
}

// ---- walls -------------------------------------------------------------------

func ( state *State ) walls( seat int ) ( count int ) {
	for _ , vertex := range state.Board.Vertices {
		if vertex.Owner == seat && vertex.Wall { count++ }
	}
	return
}

// wallSpots is the cities of seat's that could get a wall (C-7.1).
func ( state *State ) wallSpots( seat int ) ( spots []int ) {
	spots = []int{}
	if state.Cities == nil || state.walls( seat ) >= PiecesWalls { return }
	for _ , vertex := range state.cityCorners( seat , false ) {
		if !state.Board.Vertices[ vertex ].Wall && !state.overrun( vertex ) { spots = append( spots , vertex ) }
	}
	return
}

func ( state *State ) buildWall( seat int , vertex int ) ( err error ) {
	if err = state.citiesPhase(); err != nil { return }
	if !has( state.wallSpots( seat ) , vertex ) {
		err = refuse( "a wall goes round one of your cities without one, 3 at most" )
		return
	}
	if err = state.pay( seat , CostWall ); err != nil { return }
	state.raiseWall( seat , vertex )
	return
}

func ( state *State ) raiseWall( seat int , vertex int ) {
	state.Board.Vertices[ vertex ].Wall = true
	state.log( seat , "build_wall" , map[ string ]any{ "vertex": vertex } )
}

// handLimit is the most cards seat may hold on a 7 (C-5.2.2).
func ( state *State ) handLimit( seat int ) ( limit int ) {
	limit = state.Rules().DiscardLimit + WallHand * state.walls( seat )
	return
}

// citiesPhase refuses unless this is an action phase of a game with the
// expansion.
func ( state *State ) citiesPhase() ( err error ) {
	if state.Cities == nil {
		err = refuse( "this game has no such move" )
		return
	}
	err = state.mainPhase()
	return
}

// ---- improvements and metropolises -------------------------------------------

// metropolis is the corner a track's metropolis stands on, -1 for none.
func ( state *State ) metropolis( track int ) ( vertex int ) {
	vertex = -1
	for i , corner := range state.Board.Vertices {
		if corner.Metropolis == TrackNames[ track ] { vertex = i }
	}
	return
}

// holder is the seat that has a track's metropolis, -1 for nobody.
func ( state *State ) holder( track int ) ( seat int ) {
	seat = -1
	if vertex := state.metropolis( track ); vertex >= 0 { seat = state.Board.Vertices[ vertex ].Owner }
	return
}

// improveCost is the next level's price, a crane's discount included.
func ( state *State ) improveCost( seat int , track int ) ( cost Res ) {
	level := state.level( seat , track )
	if level >= ImproveMax { return }
	count := level + 1
	if state.Cities.Cranes > 0 && seat == state.Actor { count-- }
	cost[ trackCard[ track ] ] = count
	return
}

// improvable is whether seat may buy the next level at all (C-7.2, C-7.3).
func ( state *State ) improvable( seat int , track int ) ( result bool ) {
	level := state.level( seat , track )
	if level >= ImproveMax || len( state.openCities( seat , false ) ) == 0 { return }
	result = level + 1 < ImproveClaim || state.holder( track ) == seat || len( state.openCities( seat , true ) ) > 0
	return
}

func ( state *State ) improve( seat int , name string ) ( err error ) {
	if err = state.citiesPhase(); err != nil { return }
	track := Track( name )
	if track < 0 {
		err = refuse( "choose a track to improve" )
		return
	}
	if state.level( seat , track ) >= ImproveMax {
		err = refuse( "that track is finished" )
		return
	}
	if !state.improvable( seat , track ) {
		err = refuse( "you need a city, and past level 3 one without a metropolis" )
		return
	}
	if err = state.pay( seat , state.improveCost( seat , track ) ); err != nil { return }
	if state.Cities.Cranes > 0 { state.Cities.Cranes-- }
	state.Players[ seat ].Levels[ track ]++
	level := state.Players[ seat ].Levels[ track ]
	state.log( seat , "improve" , map[ string ]any{ "track": name , "level": level } )
	state.provoke()
	holder := state.holder( track )
	if holder == seat || level < ImproveClaim { return }
	if holder >= 0 && ( level < ImproveMax || state.level( holder , track ) >= ImproveMax ) { return }
	spots := state.openCities( seat , true )
	if len( spots ) == 1 {
		state.claimMetropolis( seat , track , spots[ 0 ] )
		return
	}
	state.ask( Choice{ Kind: ChoiceMetropolis , Seat: seat , Count: 1 , Track: name , Spots: spots } )
	return
}

// claimMetropolis puts a track's metropolis on seat's city, taking it from
// whoever had it.
func ( state *State ) claimMetropolis( seat int , track int , vertex int ) {
	from := state.holder( track )
	if old := state.metropolis( track ); old >= 0 { state.Board.Vertices[ old ].Metropolis = "" }
	state.Board.Vertices[ vertex ].Metropolis = TrackNames[ track ]
	state.log( seat , "metropolis" , map[ string ]any{ "track": TrackNames[ track ] , "vertex": vertex , "from": from } )
}

// ---- what a seat may see and do ------------------------------------------------

func ( state *State ) citiesView() ( view *CitiesView ) {
	cities := state.Cities
	if cities == nil { return }
	view = &CitiesView{
		Event: cities.Event , Ship: cities.Ship , ShipTrack: ShipTrack , Attacks: cities.Attacks , Tracks: TrackNames , Tokens: cities.Tokens ,
		Merchant: cities.Merchant , Trader: cities.Trader , Alchemy: cities.Alchemy , Cranes: cities.Cranes , Promotions: cities.Promotions ,
		Fleet: []string{} , KnightsEach: PiecesKnights , Chasing: cities.Chasing , Rebuild: cities.Rebuild ,
	}
	view.Strength , view.Defense = state.defense()
	for _ , deck := range cities.Decks { view.Decks = append( view.Decks , len( deck ) ) }
	for _ , card := range cities.Fleet { view.Fleet = append( view.Fleet , CardNames[ card ] ) }
	return
}

func ( state *State ) citiesLegal( seat int ) ( legal *CitiesLegal ) {
	legal = &CitiesLegal{
		Walls: []int{} , Recruit: []int{} , Promote: []int{} , Activate: []int{} , Moves: []KnightMove{} , Chase: []int{} , ChasePirate: []int{} , ChaseRaiders: []RaiderChase{} ,
		Improve: []string{} , ImproveCosts: make( []Res , NumTracks ) , Cards: state.cardPlays( seat ) , Offers: []int{} ,
	}
	if choice := state.choiceOf( seat ); choice != nil {
		switch choice.Kind {
		case ChoiceDues:
			hand := state.Players[ choice.Other ].Hand
			legal.SeenHand = &hand
		case ChoiceSpy:
			legal.SeenCards = state.Players[ choice.Other ].Progress
		}
	}
	if seat != state.Actor || state.Phase != PhaseMain || state.marching() { return }
	hand := state.Players[ seat ].Hand
	legal.Walls = state.wallSpots( seat )
	if state.knightsLeft( seat , 1 ) > 0 { legal.Recruit = state.recruitSpots( seat ) }
	legal.Promote = state.promotable( seat )
	legal.Activate = state.knightSpots( seat , func( piece KnightPiece ) bool { return !piece.Active } )
	legal.Moves = state.knightMoves( seat )
	legal.Chase = state.chasers( seat , state.Board.Robber )
	legal.ChasePirate = state.pirateChasers( seat )
	legal.ChaseRaiders = state.raiderChases( seat )
	legal.CanWall = len( legal.Walls ) > 0 && hand.Has( CostWall )
	legal.CanRecruit = len( legal.Recruit ) > 0 && hand.Has( CostKnight )
	legal.CanPromote = len( legal.Promote ) > 0 && ( state.Cities.Promotions > 0 || hand.Has( CostKnight ) )
	legal.CanActivate = len( legal.Activate ) > 0 && hand.Has( CostActivate )
	for track , name := range TrackNames {
		if !state.improvable( seat , track ) { continue }
		legal.ImproveCosts[ track ] = state.improveCost( seat , track )
		if hand.Has( legal.ImproveCosts[ track ] ) { legal.Improve = append( legal.Improve , name ) }
	}
	for rival , left := range state.Cities.Offers {
		if left > 0 { legal.Offers = append( legal.Offers , rival ) }
	}
	return
}
