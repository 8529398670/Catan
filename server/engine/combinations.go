package engine

import (
	rand "math/rand/v2"
	slices "slices"
	strings "strings"
)

// Which options go together (docs/spec/06-combinations.md), the board each
// combination is played on, and the points it is played to. clashes is the one
// list of what does not go together: Clash reads the reason from it, for
// whoever sets a game up, Normalize what to leave out, and the Games screen
// what to grey out (SetupRules).

// CitiesScenarios is the scenarios Cities & Knights can be played with, and
// the points the two are played to. Fishing and Rivers have no target of
// their own (X-20, X-21), so they keep the higher of the parts' (X-0.1).
var CitiesScenarios = map[ string ]int{
	ScenarioFishing: CitiesWinPoints , // X-20
	ScenarioRivers:  CitiesWinPoints , // X-21
	ScenarioTrains:  15 ,              // X-19
	ScenarioCommerce: 15 ,             // X-17
	ScenarioBarbarians: 13 ,           // X-18
	// The Explorers & Pirates scenarios, each its own points and 5 (X-24).
	ScenarioLandHo:      LandHoWinPoints + CitiesVoyagePoints ,
	ScenarioPirateLairs: PirateLairsWinPoints + CitiesVoyagePoints ,
	ScenarioFish:        FishWinPoints + CitiesVoyagePoints ,
	ScenarioSpices:      SpiceWinPoints + CitiesVoyagePoints ,
	ScenarioVoyage:      VoyageWinPoints + CitiesVoyagePoints ,
}

// SeaScenarios is the scenarios that can be played on a sea map, and the maps
// each goes with. Corsair Coast has its starts laid down and too little coast
// for fishing (X-13). Wagons need one big mass of land to drive round (X-12).
// Trains and rivers stay off the maps their sheets reject or advise against
// (X-14, X-15), and raiders need one piece of land with a coast to fight over
// (X-16).
var SeaScenarios = map[ string ][]string{
	ScenarioFishing:  { "islets" , "archipelago" , "mist" , "divide" , "castaways" , "weavers" , "works" , "open" } ,
	ScenarioRivers:   { "islets" , "mist" , "divide" , "castaways" , "open" } ,
	ScenarioCommerce: { "islets" , "divide" , "open" } ,
	ScenarioTrains:   { "islets" , "archipelago" , "divide" , "castaways" , "open" } ,
	ScenarioBarbarians: { "islets" , "mist" , "divide" , "castaways" , "corsairs" , "works" } ,
}

// SeaScenarioPoints is what a scenario adds to the own points of the map sea.
func SeaScenarioPoints( id string , sea string ) ( points int ) {
	switch id {
	case ScenarioCommerce:
		points = CommerceSeaPoints
	case ScenarioTrains:
		points = TrainsSeaPoints
	case ScenarioBarbarians:
		points = siegeShores[ sea ].points
	}
	return
}

// ScenarioSet is scenarios that can be played together, in the order of
// Scenarios, and the points they are played to: the sheet's, or else the
// highest of the parts' (X-0.1).
type ScenarioSet struct {
	Scenarios []string `json:"scenarios"`
	Points    int      `json:"points" jsonschema_description:"What the set is usually played to."`
	// The pairs' sheets have no board for five or six (X-26).
	MaxPlayers int     `json:"max_players"`
	// Ports is the harbor masters award being part of the set, its points
	// counted in Points.
	Ports     bool     `json:"ports" jsonschema_description:"Whether ports is always on with the set, and counted in its points."`
}

// ScenarioSets is the sets there are. Each pair has its island in pairPlans,
// the five together theirs in ultimate.go, and fishing with an Explorers &
// Pirates scenario that scenario's map (explorers_fishing.go).
var ScenarioSets = []ScenarioSet{
	{ []string{ ScenarioFishing , ScenarioRivers } , WinningPoints , ScenarioSeats , false } ,       // X-6
	{ []string{ ScenarioFishing , ScenarioTrains } , 12 , ScenarioSeats , false } ,                  // X-5
	{ []string{ ScenarioFishing , ScenarioBarbarians } , SiegeWinPoints , ScenarioSeats , false } ,  // X-4
	{ []string{ ScenarioFishing , ScenarioCommerce } , CommerceWinPoints , ScenarioSeats , false } , // X-7
	{ []string{ ScenarioRivers , ScenarioTrains } , TrainsWinPoints , ScenarioSeats , false } ,      // X-9
	{ []string{ ScenarioRivers , ScenarioBarbarians } , SiegeWinPoints , ScenarioSeats , false } ,   // X-8
	{ []string{ ScenarioRivers , ScenarioCommerce } , CommerceWinPoints , ScenarioSeats , false } ,  // X-10
	{ []string{ ScenarioTrains , ScenarioBarbarians } , SiegeWinPoints , ScenarioSeats , false } ,   // X-2
	{ []string{ ScenarioTrains , ScenarioCommerce } , 15 , ScenarioSeats , false } ,                 // X-3
	{ []string{ ScenarioBarbarians , ScenarioCommerce } , 14 , ScenarioSeats , false } ,             // X-1
	{ ultimateScenarios , UltimateWinPoints , 6 , true } ,                   // X-11
	// Fishing with an Explorers & Pirates scenario, each its own points (X-25).
	{ []string{ ScenarioFishing , ScenarioLandHo } , LandHoWinPoints , ScenarioSeats , false } ,
	{ []string{ ScenarioFishing , ScenarioPirateLairs } , PirateLairsWinPoints , ScenarioSeats , false } ,
	{ []string{ ScenarioFishing , ScenarioFish } , FishWinPoints , ScenarioSeats , false } ,
	{ []string{ ScenarioFishing , ScenarioSpices } , SpiceWinPoints , ScenarioSeats , false } ,
	{ []string{ ScenarioFishing , ScenarioVoyage } , VoyageWinPoints , ScenarioSeats , false } ,
}

// setKey names a set of scenarios given in the order of Scenarios.
func setKey( ids ...string ) ( key string ) {
	key = strings.Join( ids , "+" )
	return
}

// set is the set the scenarios in these options are, an empty one when they
// are none.
func ( options Options ) set() ( found ScenarioSet ) {
	for _ , set := range ScenarioSets {
		if slices.Equal( set.Scenarios , options.Scenarios ) { found = set }
	}
	return
}

// Plays is whether id is one of the scenarios in these options.
func ( options Options ) Plays( id string ) ( result bool ) {
	result = slices.Contains( options.Scenarios , id )
	return
}

// voyage is the Explorers & Pirates scenario in these options, "" for none.
func ( options Options ) voyage() ( id string ) {
	for _ , one := range options.Scenarios {
		if ExplorersScenario( one ) { id = one }
	}
	return
}

// orderScenarios puts the scenarios in the order of Scenarios. The list is a
// new one, so that options copied from these are left alone.
func ( options *Options ) orderScenarios() {
	place := func( id string ) ( at int ) {
		at = slices.Index( Scenarios , id )
		if at < 0 { at = len( Scenarios ) }
		return
	}
	options.Scenarios = slices.Clone( options.Scenarios )
	slices.SortStableFunc( options.Scenarios , func( a string , b string ) int { return place( a ) - place( b ) } )
}

// ---- the boards ----------------------------------------------------------------

// scenarioBoards lays out the island of one scenario for this many seats.
var scenarioBoards = map[ string ]func( rng *rand.Rand , seats int , options Options ) Board{
	ScenarioFishing:     func( rng *rand.Rand , seats int , options Options ) Board { return NewFishingBoard( rng , seats ) } ,
	ScenarioRivers:      func( rng *rand.Rand , seats int , options Options ) Board { return NewRiversBoard( rng , seats ) } ,
	ScenarioTrains:      func( rng *rand.Rand , seats int , options Options ) Board { return NewTrainsBoard( rng , seats ) } ,
	ScenarioBarbarians:  func( rng *rand.Rand , seats int , options Options ) Board { return NewSiegeBoard( rng , seats ) } ,
	ScenarioCommerce:    func( rng *rand.Rand , seats int , options Options ) Board { return NewCommerceBoard( rng , seats , options.Cities ) } ,
	ScenarioLandHo:      voyageBoard( ScenarioLandHo , NewLandHoBoard ) ,
	ScenarioPirateLairs: voyageBoard( ScenarioPirateLairs , NewPirateLairsBoard ) ,
	ScenarioFish:        voyageBoard( ScenarioFish , NewFishBoard ) ,
	ScenarioSpices:      voyageBoard( ScenarioSpices , NewSpiceBoard ) ,
	ScenarioVoyage:      voyageBoard( ScenarioVoyage , NewVoyageBoard ) ,
}

// voyageBoard is an Explorers & Pirates scenario's map: the printed one, or
// the bigger one for five and six players.
func voyageBoard( id string , small func() Board ) ( layout func( rng *rand.Rand , seats int , options Options ) Board ) {
	layout = func( rng *rand.Rand , seats int , options Options ) Board {
		if seats > ScenarioSeats { return NewLargeExplorersBoard( id ) }
		return small()
	}
	return
}

// newBoard lays out the board these normalized options are played on.
func ( options Options ) newBoard( rng *rand.Rand , seats int ) ( board Board ) {
	switch {
	case options.Sea != "":
		board = seaModes[ options.Sea ].board( rng , seats , strings.Join( options.Scenarios , "" ) )
	case options.Fixed:
		board = NewFixedBoard( seats )
	case options.ultimate():
		board = NewUltimateBoard( rng , seats )
	case options.voyage() != "":
		board = scenarioBoards[ options.voyage() ]( rng , seats , options )
		if options.Plays( ScenarioFishing ) { board.addVoyageFishing( rng ) }
	case len( options.Scenarios ) > 1:
		board = NewPairBoard( rng , setKey( options.Scenarios... ) )
	case len( options.Scenarios ) == 1:
		board = scenarioBoards[ options.Scenarios[ 0 ] ]( rng , seats , options )
	default:
		board = NewBoard( rng , options.Board )
	}
	return
}

// ---- what does not go together -------------------------------------------------

// The parts of a game's options that clashes names.
const (
	PartSea      = "sea"
	PartCities   = "cities"
	PartScenario = "scenario" // any scenario
	PartVoyage   = "voyage"   // an Explorers & Pirates scenario
	PartTogether = "together" // two scenarios or more
	PartFixed    = "fixed"
	PartPorts    = "ports"
	PartEvents   = "events"
	PartFriendly = "friendly"
	PartBuilding = "building"
	PartDuel     = "duel"
)

// on is whether these options have the part.
func ( options Options ) on( part string ) ( result bool ) {
	switch part {
	case PartSea:
		result = options.Sea != ""
	case PartCities:
		result = options.Cities
	case PartScenario:
		result = len( options.Scenarios ) > 0
	case PartVoyage:
		result = options.voyage() != ""
	case PartTogether:
		result = len( options.Scenarios ) > 1
	case PartFixed:
		result = options.Fixed
	case PartPorts:
		result = options.Ports
	case PartEvents:
		result = options.Events
	case PartFriendly:
		result = options.FriendlyRobber
	case PartBuilding:
		result = options.Building
	case PartDuel:
		result = options.Duel
	}
	return
}

// clash is something that cannot be played: a part with any of the others, or
// what has finds. reason says why, and is empty for what is left out without a
// word; drop is what Normalize does about it.
type clash struct {
	part   string
	others []string
	has    func( options Options , seats int ) bool
	reason string
	drop   func( options *Options )
}

// found is whether these options have the clash.
func ( one clash ) found( options Options , seats int ) ( result bool ) {
	if one.has != nil {
		result = one.has( options , seats )
		return
	}
	result = options.on( one.part ) && slices.ContainsFunc( one.others , options.on )
	return
}

func dropScenarios( options *Options ) { options.Scenarios = nil }
func dropRest( options *Options )      { options.Scenarios = options.Scenarios[ :1 ] }
func dropRepeats( options *Options )   { options.Scenarios = slices.Compact( options.Scenarios ) }
func dropFixed( options *Options )     { options.Fixed = false }
func dropEvents( options *Options )    { options.Events = false }
func dropBuilding( options *Options )  { options.Building = false }
func dropDuel( options *Options )      { options.Duel = false }

// clashes is in the order they are dropped: what is left after one is what the
// next looks at.
var clashes = []clash{
	{ reason: "choose different scenarios" , drop: dropRepeats ,
		has: func( options Options , seats int ) bool { return len( slices.Compact( slices.Clone( options.Scenarios ) ) ) < len( options.Scenarios ) } } ,
	{ part: PartFixed , others: []string{ PartSea , PartCities } , reason: "the beginner board is for the base game only" , drop: dropFixed } ,
	{ part: PartScenario , others: []string{ PartFixed } , reason: "a scenario cannot be combined with the beginner board" , drop: dropScenarios } ,
	{ reason: "that scenario cannot be played on that sea map" , drop: dropScenarios ,
		has: func( options Options , seats int ) bool {
			return options.Sea != "" && slices.ContainsFunc( options.Scenarios , func( id string ) bool { return !slices.Contains( SeaScenarios[ id ] , options.Sea ) } )
		} } ,
	// The sheets put two expansions together, never three.
	{ reason: "a scenario on a sea map cannot be combined with cities" , drop: dropScenarios ,
		has: func( options Options , seats int ) bool { return options.Sea != "" && options.Cities && len( options.Scenarios ) > 0 } } ,
	{ reason: "that scenario cannot be combined with cities" , drop: dropScenarios ,
		has: func( options Options , seats int ) bool {
			return options.Cities && slices.ContainsFunc( options.Scenarios , func( id string ) bool { return CitiesScenarios[ id ] == 0 } )
		} } ,
	{ reason: "that scenario is for fewer players" , drop: dropScenarios ,
		has: func( options Options , seats int ) bool {
			return slices.ContainsFunc( options.Scenarios , func( id string ) bool { return seats > ScenarioMaxSeats( id ) } )
		} } ,
	{ reason: "those scenarios cannot be played together" , drop: dropRest ,
		has: func( options Options , seats int ) bool { return options.on( PartTogether ) && options.set().Points == 0 } } ,
	{ part: PartTogether , others: []string{ PartSea } , reason: "a sea map takes one scenario only" , drop: dropRest } ,
	{ part: PartTogether , others: []string{ PartCities } , reason: "scenarios together cannot be combined with cities" , drop: dropRest } ,
	{ reason: "scenarios together are for fewer players" , drop: dropRest ,
		has: func( options Options , seats int ) bool { return options.on( PartTogether ) && seats > options.set().MaxPlayers } } ,
	{ part: PartEvents , others: []string{ PartSea , PartCities } , reason: "the event deck is for the base game only" , drop: dropEvents } ,
	{ part: PartBuilding , others: []string{ PartSea , PartCities } , reason: "the special building phase cannot be combined with cities or a sea map" , drop: dropBuilding } ,
	// The scenarios pair their turns with five or six players (T-12.1, E-22.3).
	{ part: PartBuilding , others: []string{ PartScenario } , reason: "the special building phase cannot be combined with a scenario" ,
		drop: func( options *Options ) { options.Building , options.Paired = false , true } } ,
	{ part: PartDuel , others: []string{ PartTogether } , reason: "duel cannot be combined with scenarios together" , drop: dropDuel } ,
	{ part: PartDuel , others: []string{ PartSea , PartFixed , PartVoyage } , reason: duelReason , drop: dropDuel } ,
	{ reason: "duel with cities cannot be combined with a scenario" , drop: dropDuel ,
		has: func( options Options , seats int ) bool { return options.Duel && options.Cities && len( options.Scenarios ) > 0 } } ,
	{ reason: duelReason , drop: dropDuel ,
		has: func( options Options , seats int ) bool { return options.Duel && seats != DuelSeats } } ,
	// Explorers & Pirates has no harbors to master and no robber (X-25).
	{ part: PartVoyage , others: []string{ PartPorts , PartFriendly } ,
		drop: func( options *Options ) { options.Ports , options.FriendlyRobber = false , false } } ,
}

const duelReason = "duel is for 2 players, with the base game, cities, or the fishing, rivers, trains, barbarians or commerce scenario"

// Clash is why this many seats cannot play these options together, "" when
// they can. The ids in them must be known ones.
func Clash( options Options , seats int ) ( reason string ) {
	options.orderScenarios()
	for _ , one := range clashes {
		if one.reason != "" && one.found( options , seats ) {
			reason = one.reason
			return
		}
	}
	return
}

// settle drops what clashes.
func ( options *Options ) settle( seats int ) {
	if _ , known := seaModes[ options.Sea ]; !known { options.Sea = "" }
	options.orderScenarios()
	options.Scenarios = slices.DeleteFunc( options.Scenarios , func( id string ) bool { return !ValidScenario( id ) } )
	for _ , one := range clashes {
		if one.found( *options , seats ) { one.drop( options ) }
	}
	if len( options.Scenarios ) == 0 { options.Scenarios = nil }
	if options.set().Ports { options.Ports = true }
}

// UsualPoints is what a game with these options is played to when the host
// sets nothing, the harbor masters award not counted.
func UsualPoints( options Options ) ( points int ) {
	options.orderScenarios()
	points = WinningPoints
	if mode , at_sea := seaModes[ options.Sea ]; at_sea {
		points = mode.win
		if options.Cities { points += CitiesSeaPoints }
		for _ , id := range options.Scenarios { points += SeaScenarioPoints( id , options.Sea ) }
		return
	}
	if options.Cities { points = CitiesWinPoints }
	switch len( options.Scenarios ) {
	case 0:
	case 1:
		if own := ScenarioWinPoints( options.Scenarios[ 0 ] ); own > 0 { points = own }
		if options.Cities { points = CitiesScenarios[ options.Scenarios[ 0 ] ] }
	default:
		if together := options.set().Points; together > 0 { points = together }
	}
	return
}

// PortsCounted is whether UsualPoints already counts the harbor masters award.
func PortsCounted( options Options ) ( result bool ) {
	options.orderScenarios()
	result = options.set().Ports
	return
}

// ---- for the page that sets a game up ------------------------------------------

// SetupRules is what the Games screen needs to know to offer only what can be
// played, and to suggest the points.
type SetupRules struct {
	Points          int             `json:"points" jsonschema_description:"What the base game is usually played to."`
	CitiesPoints    int             `json:"cities_points" jsonschema_description:"The same with cities."`
	CitiesSeaPoints int             `json:"cities_sea_points" jsonschema_description:"What cities adds to a sea map's points."`
	PortsPoints     int             `json:"ports_points" jsonschema_description:"What ports adds to the usual points."`
	MinPoints       int             `json:"min_points"`
	MaxPoints       int             `json:"max_points"`
	Sea             []SetupMap      `json:"sea" jsonschema_description:"The sea maps."`
	Scenarios       []SetupScenario `json:"scenarios"`
	Sets            []ScenarioSet   `json:"sets" jsonschema_description:"The scenarios that can be played together. No others can."`
	DuelPlayers     int             `json:"duel_players" jsonschema_description:"The seats duel is for."`
	Clashes         []SetupClash    `json:"clashes" jsonschema_description:"Options that do not go together. The parts are sea, cities, scenario (any), voyage (an Explorers & Pirates scenario), together (two scenarios or more), fixed, ports, events, friendly (friendly_robber), building and duel."`
}

// SetupMap is one sea map.
type SetupMap struct {
	ID     string `json:"id"`
	Points int    `json:"points"`
}

// SetupScenario is one scenario.
type SetupScenario struct {
	ID           string `json:"id"`
	Voyage       bool   `json:"voyage" jsonschema_description:"Whether it is an Explorers & Pirates scenario."`
	Points       int    `json:"points"`
	CitiesPoints int    `json:"cities_points" jsonschema_description:"What it is played to with cities, 0 when it does not go with them."`
	MaxPlayers   int    `json:"max_players"`
	Sea          []string `json:"sea" jsonschema_description:"The sea maps it can be played on, without cities; empty for none."`
	SeaPoints    map[ string ]int `json:"sea_points" jsonschema_description:"What it adds to the points of each of those maps, by the map's id."`
}

// SetupClash is a part that goes with none of the others.
type SetupClash struct {
	Part   string   `json:"part"`
	Others []string `json:"others"`
}

// SetupRulesNow is the rules above as the engine has them.
func SetupRulesNow() ( rules SetupRules ) {
	rules = SetupRules{
		Points: WinningPoints , CitiesPoints: CitiesWinPoints , CitiesSeaPoints: CitiesSeaPoints , PortsPoints: PortsPoints , MinPoints: WinMin , MaxPoints: WinMax ,
		Sets: ScenarioSets , DuelPlayers: DuelSeats ,
	}
	for _ , id := range SeaMaps { rules.Sea = append( rules.Sea , SetupMap{ ID: id , Points: UsualPoints( Options{ Sea: id } ) } ) }
	for _ , id := range Scenarios {
		added := map[ string ]int{}
		for _ , sea := range SeaScenarios[ id ] { added[ sea ] = SeaScenarioPoints( id , sea ) }
		rules.Scenarios = append( rules.Scenarios , SetupScenario{
			ID: id , Voyage: ExplorersScenario( id ) , Points: UsualPoints( Options{ Scenarios: []string{ id } } ) ,
			CitiesPoints: CitiesScenarios[ id ] , MaxPlayers: ScenarioMaxSeats( id ) ,
			Sea: append( []string{} , SeaScenarios[ id ]... ) , SeaPoints: added ,
		} )
	}
	for _ , one := range clashes {
		if one.part != "" { rules.Clashes = append( rules.Clashes , SetupClash{ Part: one.part , Others: one.others } ) }
	}
	return
}
