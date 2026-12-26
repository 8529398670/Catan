package narrator

import (
	slices "slices"
	strconv "strconv"
	strings "strings"

	engine "settlers/server/engine"
)

// Status is the page's line on what the game waits for (statusText in
// static/js/table.js).
func ( narrator *Narrator ) Status() ( result string ) {
	view := narrator.view
	mine , you := view.You >= 0 && view.Actor == view.You , ""
	if mine { you = "_you" }
	say := func( key string , with values ) { result = narrator.fill( "game.status." + key , with ) }
	switch view.Phase {
	case engine.PhaseFinished:
		winners := view.Winners
		if len( winners ) == 0 && view.Winner >= 0 { winners = []int{ view.Winner } }
		switch {
		case len( winners ) == 0: say( "ended" , nil )
		case len( winners ) > 1: say( "finished_shared" , values{ "names": narrator.seats( winners ) } )
		case winners[ 0 ] == view.You: say( "finished_you" , nil )
		default: say( "finished" , values{ "name": narrator.Seat( winners[ 0 ] ) } )
		}
		return
	case engine.PhaseDiscard:
		if view.Legal != nil && view.Legal.Discard > 0 { say( "discard_you" , values{ "count": strconv.Itoa( view.Legal.Discard ) } ) } else { say( "discard" , nil ) }
		return
	case engine.PhaseChoice:
		narrator.choosing( say )
		return
	}
	key := narrator.statusKey( you )
	mp := 0
	if view.Commerce != nil { mp = view.Commerce.MP }
	say( key , values{ "name": narrator.Seat( view.Actor ) , "count": strconv.Itoa( view.FreeRoads ) , "mp": strconv.Itoa( mp ) } )
	return
}

func ( narrator *Narrator ) choosing( say func( key string , with values ) ) {
	view := narrator.view
	if view.Legal != nil && view.Legal.Choice != nil {
		choice := view.Legal.Choice
		key := choice.Kind
		if choice.Gold > 0 { key += "_pay" }
		if choice.Kind == engine.ChoiceBid && view.Duel != nil { key = "bid_duel" }
		cards := []string{ "wool" , "grain" }
		if view.Trains != nil && len( view.Trains.Cards ) > 0 { cards = view.Trains.Cards }
		names := []string{}
		for _ , card := range cards { names = append( names , narrator.resource( card ) ) }
		say( key + "_you" , values{ "count": strconv.Itoa( choice.Count ) , "gold": strconv.Itoa( choice.Gold ) , "cards": strings.Join( names , " " + narrator.text( "game.traders.trains.or" ) + " " ) } )
		return
	}
	if len( view.Choices ) == 0 { return }
	kind , seats := view.Choices[ 0 ].Kind , []int{}
	for _ , choice := range view.Choices {
		if choice.Kind == kind && !slices.Contains( seats , choice.Seat ) { seats = append( seats , choice.Seat ) }
	}
	say( kind , values{ "names": narrator.seats( seats ) } )
}

// statusKey is the text for a phase of the turn, in the words of the
// expansion being played.
func ( narrator *Narrator ) statusKey( you string ) ( key string ) {
	view := narrator.view
	key = view.Phase
	legal := view.Legal
	if legal == nil { legal = &engine.Legal{} }
	if view.Phase == engine.PhaseMain {
		switch {
		case view.Commerce != nil && view.Commerce.Moving: key = "cart"
		case view.Siege != nil && view.Siege.Marching && len( view.Options.Scenarios ) > 2: key = "closing"
		case view.Siege != nil && view.Siege.Marching: key = "march"
		case view.Building: key = "building"
		case view.Paired: key = "paired"
		}
	}
	key += you
	if view.Map != nil && ( key == "setup_road_you" || key == "road_building_you" || key == "robber_you" && len( legal.Pirate ) > 0 ) { key += "_sea" }
	if key == "robber_you" && len( legal.Berths ) > 0 { key += "_grounds" }
	if cities := view.Cities; cities != nil {
		switch {
		case strings.HasPrefix( key , "setup_settlement" ) && view.Players[ view.Actor ].Settlements < view.Pieces.Settlements: key = strings.Replace( key , "settlement" , "city" , 1 )
		case key == "roll_you" && ( legal.Knights == nil || len( legal.Knights.Cards ) == 0 ): key = "roll_you_cities"
		case strings.HasPrefix( key , "robber" ) && cities.Chasing == "pirate": key = "chased_pirate" + you
		case strings.HasPrefix( key , "road_building" ) && view.Map != nil && cities.Rebuild != "": key = "rebuild_" + cities.Rebuild + you
		}
	}
	if voyage := view.Explorers; voyage != nil {
		switch {
		case key == "roll_you" && view.Cities == nil: key = "roll_you_cities"
		case voyage.Round == 1 && strings.HasPrefix( key , "setup" ): key = "setup_harbor" + you
			if voyage.ForNeutral { key = "setup_neutral_harbor" + you }
		case voyage.Round == 2 && strings.HasPrefix( key , "setup" ): key = "setup_inland" + you
			if view.Cities != nil { key = "setup_inland_city" + you }
			if voyage.ForNeutral { key = "setup_neutral" + you }
		case voyage.Round > 0 && voyage.Launch && strings.HasPrefix( key , "setup" ): key = "setup_launch" + you
		case strings.HasPrefix( key , "paired" ) && voyage.Moving: key = "paired_sailing" + you
		case strings.HasPrefix( key , "paired" ): key = "paired_voyage" + you
		case strings.HasPrefix( key , "main" ) && voyage.Moving: key = "sailing" + you
		}
	}
	if view.Events != nil && key == "roll_you" { key = "roll_you_events" }
	if view.Events != nil && key == "roll_you_cities" { key = "roll_you_draw" }
	if view.Duel != nil && view.Duel.Rolls == 1 && ( key == "roll" || key == "roll_you" || key == "roll_you_events" ) { key = strings.Replace( key , "roll" , "roll_again" , 1 ) }
	return
}
