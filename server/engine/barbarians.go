package engine

import (
	rand "math/rand/v2"
)

// The event die, the barbarians (spec C-5.1 and C-9) and drawing progress
// cards.

const (
	// EventShip is the face that moves the barbarians; the others are tracks.
	EventShip = "ship"
	// ShipTrack is how many of them it takes to land (C-2.5).
	ShipTrack = 7
	// ProgressLimit is the most progress cards a hand may keep (C-10).
	ProgressLimit = 4
	// CityRansom is the gold that saves a city from the barbarians in Rivers
	// of Catan (X-21).
	CityRansom = 5
)

// rollEvent throws the event die: half its faces are the ship.
func rollEvent( rng *rand.Rand ) ( face string ) {
	face = EventShip
	if n := rng.IntN( 6 ); n >= NumTracks { face = TrackNames[ n - NumTracks ] }
	return
}

// resolveEvent is StepEvent: the event die, before the others count.
func ( state *State ) resolveEvent() {
	track := Track( state.Cities.Event )
	if track >= 0 {
		for i := range state.Players {
			seat := ( state.Actor + i ) % len( state.Players )
			if level := state.level( seat , track ); level > 0 && state.Dice[ 0 ] <= level + 1 { state.drawProgress( seat , track ) }
		}
		return
	}
	// Barbarian Attack has no fleet: the ship lands a barbarian on the coastal
	// hex with the number rolled (X-18).
	if state.siege() {
		state.land( state.Dice )
		return
	}
	state.Cities.Ship++
	state.log( -1 , "barbarians" , map[ string ]any{ "left": ShipTrack - state.Cities.Ship } )
	if state.Cities.Ship >= ShipTrack { state.attack() }
}

// defense is the barbarians' strength and everyone's against it (C-9.1).
func ( state *State ) defense() ( strength int , defense int ) {
	for seat := range state.Players {
		strength += len( state.cityCorners( seat , false ) )
		defense += state.contribution( seat )
	}
	return
}

// attack is the barbarians landing (C-9).
func ( state *State ) attack() {
	strength , defense := state.defense()
	given := make( []int , len( state.Players ) )
	for seat := range given { given[ seat ] = state.contribution( seat ) }
	won := defense >= strength
	state.log( -1 , "attack" , map[ string ]any{ "strength": strength , "defense": defense , "won": won , "given": given } )
	if won { state.reward( given ) } else { state.pillageLowest( given ) }
	state.Cities.Ship = 0
	state.Cities.Attacks++
	for i := range state.Board.Vertices {
		if piece := state.Board.Vertices[ i ].Knight; piece != nil { piece.Active , piece.Ready = false , false }
	}
	if state.Cities.Attacks > 1 { return }
	// The pirate sails in with the first attack, where its map starts it (C-15):
	// on Corsair Coast that is the fleet, unless nothing is left for it to guard.
	if hex := state.Cities.PirateStart; state.mode() != nil && hex >= 0 && !state.Board.liberated() {
		state.Board.Pirate = hex
		state.log( -1 , "pirate_arrives" , map[ string ]any{ "hex": hex } )
	}
	// Traders & Barbarians has no bandit (X-17).
	if state.commerce() { return }
	// A sea map says where its bandit starts. Where that is no desert it lands
	// there, whatever deserts there are, and with no start it stays off until
	// it is first moved (C-15).
	if state.mode() != nil {
		hex := state.Cities.RobberStart
		if hex < 0 { return }
		if state.Board.Hexes[ hex ].Terrain != Desert {
			state.landRobber( hex )
			return
		}
	}
	// The bandit lands too, on a desert of the actor's choosing where there are
	// two (C-9.6, C-14.1). A board without one says where it starts: the swamp of
	// Rivers of Catan (X-21). Fishing on Catan and Merchant
	// Trains have nowhere, so there it waits for the next 7 (X-19, X-20).
	deserts := []int{}
	for i , hex := range state.Board.Hexes {
		if hex.Terrain == Desert { deserts = append( deserts , i ) }
	}
	if len( deserts ) == 0 {
		if state.Cities.RobberStart >= 0 { state.landRobber( state.Cities.RobberStart ) }
		return
	}
	if len( deserts ) == 1 {
		state.landRobber( deserts[ 0 ] )
		return
	}
	state.ask( Choice{ Kind: ChoiceDesert , Seat: state.Actor , Count: 1 , Spots: deserts } )
}

func ( state *State ) landRobber( hex int ) {
	state.Board.Robber = hex
	state.log( -1 , "robber_lands" , map[ string ]any{ "hex": hex } )
}

// pillageLowest costs whoever gave least, of those with a city to lose, one
// each (C-9.2).
func ( state *State ) pillageLowest( given []int ) {
	lowest := -1
	for seat := range state.Players {
		if len( state.cityCorners( seat , true ) ) > 0 && ( lowest < 0 || given[ seat ] < lowest ) { lowest = given[ seat ] }
	}
	for seat := range state.Players {
		spots := state.cityCorners( seat , true )
		if len( spots ) == 0 || given[ seat ] != lowest { continue }
		// In Rivers of Catan gold buys the city off (X-21).
		ransom := 0
		if state.rivers() && state.Players[ seat ].Gold >= CityRansom { ransom = CityRansom }
		if len( spots ) == 1 && ransom == 0 {
			state.pillage( seat , spots[ 0 ] )
			continue
		}
		state.ask( Choice{ Kind: ChoicePillage , Seat: seat , Count: 1 , Spots: spots , Gold: ransom } )
	}
}

// saveCity is seat paying the barbarians to leave its city alone.
func ( state *State ) saveCity( choice Choice ) ( err error ) {
	player := &state.Players[ choice.Seat ]
	if choice.Gold == 0 || player.Gold < choice.Gold {
		err = refuse( "you cannot pay to keep that city" )
		return
	}
	player.Gold -= choice.Gold
	state.log( choice.Seat , "city_ransom" , map[ string ]any{ "gold": choice.Gold } )
	return
}

// pillage brings a city down to a settlement, its wall with it. With no
// settlement in stock the city piece stays and counts as one (C-9.4).
func ( state *State ) pillage( seat int , vertex int ) {
	corner , player := &state.Board.Vertices[ vertex ] , &state.Players[ seat ]
	corner.City , corner.Wall = false , false
	if player.Settlements > 0 {
		player.Settlements--
		player.Cities++
	} else {
		corner.Ruined = true
	}
	state.log( seat , "pillage" , map[ string ]any{ "vertex": vertex } )
}

// reward pays the strongest defender a point, or on a tie each of them a
// progress card of a track they choose (C-9.3).
func ( state *State ) reward( given []int ) {
	most , leaders := 0 , []int{}
	for i := range state.Players {
		seat := ( state.Actor + i ) % len( state.Players )
		if given[ seat ] > most { most , leaders = given[ seat ] , nil }
		if given[ seat ] == most && most > 0 { leaders = append( leaders , seat ) }
	}
	if len( leaders ) == 1 {
		// The point is earned even when the pieces have run out.
		if state.Cities.Tokens > 0 { state.Cities.Tokens-- }
		state.Players[ leaders[ 0 ] ].Tokens++
		state.log( leaders[ 0 ] , "defender" , nil )
		return
	}
	for _ , seat := range leaders { state.ask( Choice{ Kind: ChoiceDraw , Seat: seat , Count: 1 } ) }
}

// decksLeft is the tracks with a progress card to draw.
func ( state *State ) decksLeft() ( tracks []string ) {
	tracks = []string{}
	for track , deck := range state.Cities.Decks {
		if len( deck ) > 0 { tracks = append( tracks , TrackNames[ track ] ) }
	}
	return
}

// drawProgress gives seat a track's next card. One worth a point is laid open
// at once (C-5.1.1).
func ( state *State ) drawProgress( seat int , track int ) {
	if len( state.Cities.Decks[ track ] ) > 0 { state.dealCard( seat , track , 0 ) }
}

// dealCard is drawProgress for the card at index in the track's deck.
func ( state *State ) dealCard( seat int , track int , index int ) {
	deck := state.Cities.Decks[ track ]
	kind := deck[ index ]
	state.Cities.Decks[ track ] = append( append( []string{} , deck[ :index ]... ) , deck[ index + 1: ]... )
	player := &state.Players[ seat ]
	if kind == Printing || kind == Constitution {
		player.Honors = append( player.Honors , kind )
		state.log( seat , "draw_honor" , map[ string ]any{ "track": TrackNames[ track ] , "card": kind } )
		return
	}
	player.Progress = append( player.Progress , kind )
	entry := state.log( seat , "draw_progress" , map[ string ]any{ "track": TrackNames[ track ] } )
	entry.Private = map[ string ]any{ "card": kind }
	entry.Only = []int{ seat }
	if seat != state.Actor { state.trimProgress( seat ) }
}

// trimProgress asks seat to get back to the limit; due is whether it had to.
func ( state *State ) trimProgress( seat int ) ( due bool ) {
	over := len( state.Players[ seat ].Progress ) - ProgressLimit
	if over <= 0 { return }
	due = true
	for i := range state.Choices {
		if state.Choices[ i ].Seat == seat && state.Choices[ i ].Kind == ChoiceProgress {
			state.Choices[ i ].Count = over
			return
		}
	}
	state.ask( Choice{ Kind: ChoiceProgress , Seat: seat , Count: over } )
	return
}

// dropProgress puts one of seat's cards under its deck; done is whether seat
// had it.
func ( state *State ) dropProgress( seat int , kind string ) ( done bool ) {
	player := &state.Players[ seat ]
	for i , card := range player.Progress {
		if card != kind { continue }
		player.Progress = append( append( []string{} , player.Progress[ :i ]... ) , player.Progress[ i + 1: ]... )
		track := progressTrack( kind )
		state.Cities.Decks[ track ] = append( state.Cities.Decks[ track ] , kind )
		done = true
		return
	}
	return
}
