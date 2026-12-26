package narrator

import (
	math "math"
	strconv "strconv"
	strings "strings"

	engine "settlers/server/engine"
)

// Advice in words: what a computer player would do in the player's seat, and
// why (server/engine/advice.go).

type Advice struct {
	Type  string `json:"type,omitempty" jsonschema_description:"The move's type, for game_move with the fields beside it. Left out when the advice is to wait or save up."`
	Words
	Say   string   `json:"say" jsonschema_description:"What the move does."`
	Goal  string   `json:"goal,omitempty" jsonschema_description:"What it works toward."`
	Why   []string `json:"why,omitempty" jsonschema_description:"The reasons, to explain it by."`
}

func ( narrator *Narrator ) Advice( list []engine.Advice ) ( result []Advice ) {
	result = []Advice{}
	for _ , one := range list {
		advice := Advice{ Say: narrator.text( "talk.advice.save" ) }
		if kind , found := one.Move.Args[ "type" ].( string ); found {
			advice.Type , advice.Words , advice.Say = kind , narrator.words( one.Move ) , narrator.saying( kind )
		}
		if one.Goal != "" && one.Goal != advice.Type { advice.Goal = narrator.goal( one ) }
		for _ , reason := range one.Reasons {
			if reason.Kind == engine.ReasonAnswers && advice.Type == "" { advice.Say = narrator.text( "talk.advice.hold" ) }
			if text := narrator.why( reason ); text != "" { advice.Why = append( advice.Why , text ) }
		}
		result = append( result , advice )
	}
	return
}

// goal is "Build a settlement: mountains 8 + hills 5."
func ( narrator *Narrator ) goal( one engine.Advice ) ( result string ) {
	place := ""
	switch {
	case one.Edge >= 0: place = narrator.side( one.Goal , one.Edge )
	case one.Vertex >= 0: place = narrator.Corner( one.Vertex )
	case one.Track != "": place = one.Track
	}
	result = narrator.saying( one.Goal )
	if place != "" { result = strings.TrimSuffix( result , "." ) + ": " + place + "." }
	return
}

func ( narrator *Narrator ) why( reason engine.Reason ) ( result string ) {
	key , n := "talk.advice.why." + reason.Kind , int( math.Round( reason.N ) )
	with := values{ "cards": narrator.Cards( reason.Cards , 0 ) }
	if reason.Vertex >= 0 { with[ "place" ] = narrator.Corner( reason.Vertex ) }
	if reason.Hex >= 0 { with[ "hex" ] = narrator.Hex( reason.Hex ) }
	switch reason.Kind {
	case engine.ReasonRival , engine.ReasonLeader: with[ "name" ] = narrator.Seat( n )
	case engine.ReasonWait: n = max( n , 1 )
	case engine.ReasonGets:
		if reason.Cards.Total() == 0 { with[ "cards" ] = narrator.Cards( engine.Res{} , 1 ) }
	case engine.ReasonNew:
		names := []string{}
		for index , count := range reason.Cards {
			if count > 0 { names = append( names , narrator.resource( engine.CardNames[ index ] ) ) }
		}
		with[ "cards" ] = strings.Join( names , ", " )
	case engine.ReasonHarbor:
		resource := -1
		for index , count := range reason.Cards {
			if count > 0 { resource = index }
		}
		with[ "harbor" ] = narrator.Harbor( resource )
	}
	with[ "n" ] = strconv.Itoa( n )
	result = narrator.count( key , n , with )
	return
}
