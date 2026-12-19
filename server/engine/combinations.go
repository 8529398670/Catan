package engine

import (
	strconv "strconv"
)

// Which options go together (docs/spec/06-combinations.md), and what a
// combination is played to. clashes is the one list of what does not: Clash
// reads the reason from it, for whoever sets a game up, and Normalize what to
// leave out.

// CitiesScenarios is the scenarios Cities & Knights can be played with, and
// the points the two are played to. Fishing and Rivers have no target of
// their own (X-20, X-21), so they keep the higher of the parts' (X-0.1).
var CitiesScenarios = map[ string ]int{
	ScenarioFishing: CitiesWinPoints , // X-20
	ScenarioRivers:  CitiesWinPoints , // X-21
	ScenarioTrains:  15 ,              // X-19
	ScenarioCommerce: 15 ,             // X-17
	ScenarioBarbarians: 13 ,           // X-18
}

// clash is one pairing that cannot be played: the reason, whether these
// options have it, and what Normalize drops.
type clash struct {
	reason string
	has    func( options Options , seats int ) bool
	drop   func( options *Options )
}

func dropScenario( options *Options ) { options.Scenario , options.Scenario2 = "" , "" }
func dropSecond( options *Options )   { options.Scenario2 = "" }
func dropFixed( options *Options )    { options.Fixed = false }
func dropEvents( options *Options )   { options.Events = false }
func dropBuilding( options *Options ) { options.Building = false }
func dropDuel( options *Options )     { options.Duel = false }

// clashes is in the order they are dropped: what is left after one is what the
// next looks at.
var clashes = []clash{
	{ "choose two different scenarios" ,
		func( options Options , seats int ) bool { return options.Scenario2 != "" && options.Scenario2 == options.Scenario } , dropSecond } ,
	{ "the beginner board is for the base game only" ,
		func( options Options , seats int ) bool { return options.Fixed && ( options.Sea != "" || options.Cities ) } , dropFixed } ,
	{ "a scenario cannot be combined with a sea map or the beginner board" ,
		func( options Options , seats int ) bool { return options.Scenario != "" && ( options.Sea != "" || options.Fixed ) } , dropScenario } ,
	{ "that scenario cannot be combined with cities" ,
		func( options Options , seats int ) bool { return options.Scenario != "" && options.Cities && CitiesScenarios[ options.Scenario ] == 0 } , dropScenario } ,
	{ "that scenario is for at most " + strconv.Itoa( ScenarioSeats ) + " players" ,
		func( options Options , seats int ) bool { return options.Scenario != "" && seats > ScenarioMaxSeats( options.Scenario ) } , dropScenario } ,
	{ "those two scenarios cannot be played together" ,
		func( options Options , seats int ) bool { return options.Scenario2 != "" && ScenarioPairs[ options.pair() ] == 0 } , dropSecond } ,
	{ "two scenarios together cannot be combined with cities" ,
		func( options Options , seats int ) bool { return options.Scenario2 != "" && options.Cities } , dropSecond } ,
	// The sheets have no board for more (X-26).
	{ "two scenarios together are for at most " + strconv.Itoa( ScenarioSeats ) + " players" ,
		func( options Options , seats int ) bool { return options.Scenario2 != "" && seats > ScenarioSeats } , dropSecond } ,
	{ "the event deck is for the base game only" ,
		func( options Options , seats int ) bool { return options.Events && ( options.Sea != "" || options.Cities ) } , dropEvents } ,
	{ "the special building phase cannot be combined with cities or a sea map" ,
		func( options Options , seats int ) bool { return options.Building && ( options.Sea != "" || options.Cities ) } , dropBuilding } ,
	// The scenarios pair their turns with five or six players (T-12.1, E-22.3).
	{ "the special building phase cannot be combined with a scenario" ,
		func( options Options , seats int ) bool { return options.Building && options.Scenario != "" } ,
		func( options *Options ) { options.Building , options.Paired = false , true } } ,
	{ "duel cannot be combined with two scenarios together" ,
		func( options Options , seats int ) bool { return options.Duel && options.Scenario2 != "" } , dropDuel } ,
	{ "duel is for 2 players, with the base game or the fishing, rivers, trains, barbarians or commerce scenario" ,
		func( options Options , seats int ) bool { return options.Duel && !DuelAllowed( options , seats ) } , dropDuel } ,
}

// Clash is why this many seats cannot play these options together, "" when
// they can. The ids in them must be known ones.
func Clash( options Options , seats int ) ( reason string ) {
	options.orderScenarios()
	for _ , pair := range clashes {
		if pair.has( options , seats ) {
			reason = pair.reason
			return
		}
	}
	return
}

// settle drops what clashes.
func ( options *Options ) settle( seats int ) {
	if _ , known := seaModes[ options.Sea ]; !known { options.Sea = "" }
	if !ValidScenario( options.Scenario ) { options.Scenario = "" }
	if !ValidScenario( options.Scenario2 ) { options.Scenario2 = "" }
	options.orderScenarios()
	for _ , pair := range clashes {
		if pair.has( *options , seats ) { pair.drop( options ) }
	}
}

// UsualPoints is what a game with these options is played to when the host
// sets nothing, the harbor masters award not counted.
func UsualPoints( options Options ) ( points int ) {
	options.orderScenarios()
	points = WinningPoints
	if mode , at_sea := seaModes[ options.Sea ]; at_sea {
		points = mode.win
		if options.Cities { points += CitiesSeaPoints }
		return
	}
	if options.Cities { points = CitiesWinPoints }
	if options.Scenario == "" { return }
	if own := ScenarioWinPoints( options.Scenario ); own > 0 { points = own }
	if together := ScenarioPairs[ options.pair() ]; together > 0 { points = together }
	if options.Cities { points = CitiesScenarios[ options.Scenario ] }
	return
}
