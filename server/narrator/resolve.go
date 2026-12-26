package narrator

import (
	maps "maps"
	reflect "reflect"
	slices "slices"
	strconv "strconv"
	strings "strings"
	unicode "unicode"

	engine "settlers/server/engine"
)

// From words back to a move. The words only ever pick among the open moves, so
// a name heard wrong finds nothing, and one that fits two asks which: neither
// makes a move nobody meant.

// synonyms is what people call the cards and the land they come from, beside
// the game's own names.
var synonyms = map[ string ]string{
	"lumber": "wood" , "timber": "wood" , "clay": "brick" , "bricks": "brick" , "sheep": "wool" , "wheat": "grain" , "corn": "grain" , "stone": "ore" , "rock": "ore" , "coins": "coin" ,
	"forests": "forest" , "woods": "forest" , "hill": "hills" , "pastures": "pasture" , "meadow": "pasture" , "field": "fields" , "farmland": "fields" , "mountain": "mountains" ,
}

var landOf = map[ string ]string{ "wood": engine.Forest , "brick": engine.Hills , "wool": engine.Pasture , "grain": engine.Fields , "ore": engine.Mountains }

var numerals = map[ string ]int{ "a": 1 , "an": 1 , "one": 1 , "two": 2 , "three": 3 , "four": 4 , "five": 5 , "six": 6 , "seven": 7 , "eight": 8 , "nine": 9 , "ten": 10 , "eleven": 11 , "twelve": 12 }

// fillers are the words a place or a list of cards may have that say nothing.
var fillers = []string{ "and" , "the" , "of" , "at" , "on" , "in" , "to" , "a" , "an" , "between" , "toward" , "towards" , "going" , "my" , "corner" , "side" , "edge" , "tile" , "hex" , "number" , "with" , "from" , "by" , "near" , "next" ,
	"beside" , "where" , "meet" , "meets" , "touching" , "harbor" , "port" , "coast" , "spot" , "place" , "road" , "for" , "card" , "cards" , "resource" , "resources" , "bounded" }

func tokens( text string ) ( result []string ) {
	result = strings.FieldsFunc( strings.ToLower( strings.ReplaceAll( text , "'" , "" ) ) , func( letter rune ) bool {
		return !unicode.IsLetter( letter ) && !unicode.IsDigit( letter ) && letter != ':'
	} )
	return
}

func same( a string , b string ) ( result bool ) {
	result = strings.Join( tokens( a ) , " " ) == strings.Join( tokens( b ) , " " )
	return
}

// means is whether what was said is one of these names, or a part of one.
func means( said string , names ...string ) ( result bool ) {
	wanted := strings.Join( tokens( said ) , " " )
	if wanted == "" { return }
	for _ , name := range names {
		known := strings.Join( tokens( spaced( name ) ) , " " )
		result = result || known == wanted || len( wanted ) > 2 && strings.Contains( " " + known + " " , " " + wanted + " " )
	}
	return
}

// ParseCards reads "2 brick, 3 wool and a gold". wrong is the word it does not
// know.
func ( narrator *Narrator ) ParseCards( text string ) ( cards engine.Res , gold int , wrong string ) {
	count := -1
	for _ , word := range tokens( text ) {
		if n , err := strconv.Atoi( word ); err == nil { count = n; continue }
		if n , found := numerals[ word ]; found { count = n; continue }
		if slices.Contains( fillers , word ) || word == "nothing" || word == "none" || word == narrator.text( "game.trade.nothing" ) { continue }
		n := max( count , 0 )
		if count < 0 { n = 1 }
		count = -1
		if word == "gold" { gold += n; continue }
		card := narrator.cardNamed( word )
		if card < 0 { wrong = word; return }
		cards[ card ] += n
	}
	return
}

func ( narrator *Narrator ) cardNamed( word string ) ( card int ) {
	card = -1
	for _ , name := range []string{ word , synonyms[ word ] , strings.TrimSuffix( word , "s" ) } {
		for index , known := range engine.CardNames {
			if name != "" && ( name == known || name == narrator.resource( known ) ) { card = index; return }
		}
	}
	return
}

// Resolve is the args to send for a move said in words. refusal says why there
// are none, for the player.
func ( narrator *Narrator ) Resolve( kind string , said Words ) ( args map[ string ]any , refusal string ) {
	left := []engine.Move{}
	for _ , move := range narrator.view.Moves() {
		if move.Args[ "type" ] == kind { left = append( left , move ) }
	}
	if len( left ) == 0 {
		refusal = narrator.closed( kind )
		return
	}
	if kind == engine.ActRespondTrade && said.Answer == "" && ( said.Give != "" || said.Want != "" ) { said.Answer = "counter" }
	if kind == engine.ActBankTrade || len( left[ 0 ].Needs ) > 0 && len( left ) == 1 {
		args , refusal = narrator.filled( left[ 0 ] , said )
		return
	}
	before := left
	keep := func( field string , value string , fits func( words Words , move engine.Move ) bool ) {
		if value == "" || refusal != "" { return }
		before = left
		left = slices.DeleteFunc( slices.Clone( left ) , func( move engine.Move ) bool {
			return !slices.Contains( move.Needs , field ) && !fits( narrator.words( move ) , move )
		} )
		if len( left ) == 0 { refusal = narrator.fill( "talk.refuse.none" , values{ "said": value , "options": narrator.listed( before ) } ) }
	}
	id := func( move engine.Move , name string ) ( result string ) { result , _ = move.Args[ name ].( string ); return }
	keep( "answer" , said.Answer , func( words Words , move engine.Move ) bool { return means( said.Answer , words.Answer ) } )
	keep( "card" , said.Card , func( words Words , move engine.Move ) bool { return means( said.Card , words.Card , id( move , "card" ) ) } )
	keep( "fish" , said.Fish , func( words Words , move engine.Move ) bool { return means( said.Fish , words.Fish ) } )
	keep( "take" , said.Take , func( words Words , move engine.Move ) bool { return means( said.Take , words.Take ) } )
	keep( "track" , said.Track , func( words Words , move engine.Move ) bool { return means( said.Track , words.Track , narrator.text( "game.cities.tracks." + words.Track ) ) } )
	keep( "work" , said.Work , func( words Words , move engine.Move ) bool { return means( said.Work , words.Work , id( move , "work" ) ) } )
	keep( "cargo" , said.Cargo , func( words Words , move engine.Move ) bool { return means( said.Cargo , words.Cargo ) } )
	keep( "target" , said.Player , func( words Words , move engine.Move ) bool { return means( said.Player , words.Player ) } )
	resources := func( value string , name string ) ( fits func( words Words , move engine.Move ) bool ) {
		fits = func( words Words , move engine.Move ) ( result bool ) {
			card := narrator.cardNamed( strings.Join( tokens( value ) , " " ) )
			result = card >= 0 && id( move , name ) == engine.CardNames[ card ] || id( move , name ) == "any" && slices.ContainsFunc( tokens( value ) , func( word string ) bool { return word == "any" || word == "3:1" } )
			return
		}
		return
	}
	if kind == engine.ActPlayCard && said.Resource != "" && said.Resource2 != "" {
		// Two resources are a pair, whichever is said first.
		pair := func( a string , b string ) ( n int ) {
			for _ , move := range left {
				if resources( a , "resource" )( Words{} , move ) && resources( b , "resource2" )( Words{} , move ) { n++ }
			}
			return
		}
		if pair( said.Resource , said.Resource2 ) == 0 && pair( said.Resource2 , said.Resource ) > 0 { said.Resource , said.Resource2 = said.Resource2 , said.Resource }
	}
	keep( "resource" , said.Resource , resources( said.Resource , "resource" ) )
	keep( "resource2" , said.Resource2 , resources( said.Resource2 , "resource2" ) )
	for _ , field := range []struct{ name string; value string }{ { "give" , said.Give } , { "want" , said.Want } } {
		wanted , _ , wrong := narrator.ParseCards( field.value )
		if wrong != "" { refusal = narrator.fill( "talk.refuse.card" , values{ "said": wrong } ); return }
		keep( field.name , field.value , func( words Words , move engine.Move ) bool { return move.Args[ field.name ] == wanted } )
	}
	keep( "ship" , said.Ship , func( words Words , move engine.Move ) bool {
		for _ , word := range tokens( said.Ship ) {
			if n , err := strconv.Atoi( word ); err == nil { return move.Args[ "ship" ] == n }
		}
		return false
	} )
	origin := "from"
	if kind == engine.ActChaseRaider { origin = "vertex" }
	for _ , field := range []struct{ names []string; value string }{ { []string{ origin } , said.From } , { []string{ "edge" , "vertex" , "hex" , "ground" } , said.At } , { []string{ "hex2" } , said.Other } } {
		if field.value == "" || refusal != "" { continue }
		if len( left ) == 1 && slices.Contains( left[ 0 ].Needs , "edge" ) { continue }
		before = left
		left = narrator.placedAt( left , field.names , field.value , kind )
		if len( left ) == 0 { refusal = narrator.fill( "talk.refuse.none" , values{ "said": field.value , "options": narrator.listed( before ) } ) }
	}
	if refusal != "" { return }
	if len( left ) > 1 {
		// Nothing more was said, and there is an option with nothing more to it.
		exact := slices.DeleteFunc( slices.Clone( left ) , func( move engine.Move ) bool { return len( move.Needs ) > 0 || !covers( said , narrator.words( move ) ) } )
		if len( exact ) == 1 { left = exact }
	}
	if len( left ) > 1 {
		refusal = narrator.fill( "talk.refuse.which" , values{ "options": narrator.listed( left ) } )
		return
	}
	args , refusal = narrator.filled( left[ 0 ] , said )
	return
}

// covers is whether every field an option has was said.
func covers( said Words , option Words ) ( result bool ) {
	result = true
	a , b := reflect.ValueOf( said ) , reflect.ValueOf( option )
	for index := 0; index < a.NumField(); index++ {
		if b.Field( index ).String() != "" && a.Field( index ).String() == "" { result = false }
	}
	return
}

// filled is a move's args with what an open-ended one leaves to the player.
func ( narrator *Narrator ) filled( move engine.Move , said Words ) ( args map[ string ]any , refusal string ) {
	args = maps.Clone( move.Args )
	needs := move.Needs
	if args[ "type" ] == engine.ActBankTrade {
		needs = []string{ "give" , "want" }
		delete( args , "want_gold" )
	}
	for _ , name := range needs {
		switch name {
		case "give" , "want":
			value := map[ string ]string{ "give": said.Give , "want": said.Want }[ name ]
			if value == "" {
				refusal = narrator.needs( args[ "type" ].( string ) , engine.Move{ Args: move.Args , Needs: needs , Count: move.Count } )
				if refusal == "" { refusal = narrator.fill( "talk.refuse.missing" , values{ "field": name } ) }
				return
			}
			cards , gold , wrong := narrator.ParseCards( value )
			if wrong != "" { refusal = narrator.fill( "talk.refuse.card" , values{ "said": wrong } ); return }
			if gold == 0 || cards.Total() > 0 { args[ name ] = cards } else { delete( args , name ) }
			if gold > 0 { args[ name + "_gold" ] = gold }
		case "dice":
			dice := []int{}
			for _ , word := range tokens( said.Dice ) {
				n , err := strconv.Atoi( word )
				if spelled , found := numerals[ word ]; found { n , err = spelled , nil }
				if err == nil { dice = append( dice , n ) }
			}
			if len( dice ) != 2 { refusal = narrator.text( "talk.needs.play_card" ); return }
			args[ name ] = dice
		case "edge":
			sides := []engine.Move{}
			for _ , edge := range move.Places { sides = append( sides , engine.Move{ Args: map[ string ]any{ "type": args[ "type" ] , "edge": edge } } ) }
			found := narrator.placedAt( sides , []string{ "edge" } , said.At , "" )
			if len( found ) != 1 {
				if len( found ) == 0 { found = sides }
				refusal = narrator.fill( "talk.refuse.which" , values{ "options": narrator.listed( found ) } )
				return
			}
			args[ name ] = found[ 0 ].Args[ "edge" ]
		}
	}
	args = plain( args )
	return
}

// closed says why a type of move is not open: what it costs, when that is what
// is missing.
func ( narrator *Narrator ) closed( kind string ) ( refusal string ) {
	view := narrator.view
	open := []string{}
	for _ , move := range view.Moves() {
		if name := move.Args[ "type" ].( string ); !slices.Contains( open , name ) { open = append( open , name ) }
	}
	if len( open ) == 0 { refusal = narrator.fill( "talk.refuse.not_you" , values{ "status": narrator.Status() } ); return }
	refusal = narrator.fill( "talk.refuse.closed" , values{ "type": kind , "open": strings.Join( open , ", " ) } )
	cost , found := map[ string ]engine.Res{ engine.ActBuildRoad: view.Costs.Road , engine.ActBuildSettlement: view.Costs.Settlement , engine.ActBuildCity: view.Costs.City ,
		engine.ActBuyCard: view.Costs.Card , engine.ActBuildShip: view.Costs.Ship , engine.ActBuildWall: view.Costs.Wall , engine.ActBuildBridge: view.Costs.Bridge }[ kind ]
	if hand := view.Players[ view.You ].Hand; found && hand != nil && !hand.Has( cost ) && view.Actor == view.You && view.Phase == engine.PhaseMain {
		refusal = narrator.fill( "talk.refuse.cost" , values{ "cost": narrator.Cards( cost , 0 ) , "hand": narrator.Cards( *hand , 0 ) } )
	}
	return
}

// listed is moves as options to choose from, the first few of them.
func ( narrator *Narrator ) listed( moves []engine.Move ) ( result string ) {
	const most = 12
	parts := []string{}
	for index , move := range moves {
		if index == most { parts = append( parts , "..." ); break }
		words , fields := reflect.ValueOf( narrator.words( move ) ) , []string{}
		for field := 0; field < words.NumField(); field++ {
			name , _ , _ := strings.Cut( words.Type().Field( field ).Tag.Get( "json" ) , "," )
			if value := words.Field( field ).String(); value != "" { fields = append( fields , name + " \"" + value + "\"" ) }
		}
		if len( fields ) > 0 { parts = append( parts , strings.Join( fields , ", " ) ) }
	}
	result = strings.Join( parts , "; " )
	return
}

// ---- places ------------------------------------------------------------------

// spot is a place somebody named: the tiles, each its terrains (none for a
// number alone) and number, the ways, and the harbor.
type spot struct {
	tiles   []tile
	ways    []string
	harbor  string
	unknown bool
	// ahead is which of the tiles came after "toward", -1 for none.
	ahead   int
}

type tile struct {
	terrain string
	number  int
}

func ( narrator *Narrator ) terrainNamed( word string ) ( terrain string ) {
	for _ , name := range []string{ word , synonyms[ word ] } {
		if name == "" { continue }
		if found := landOf[ name ]; found != "" { terrain = found; return }
		for _ , hex := range narrator.view.Board.Hexes {
			if name == strings.ReplaceAll( hex.Terrain , "_" , " " ) || name == narrator.word( "game.terrain." + hex.Terrain ) { terrain = hex.Terrain; return }
		}
	}
	return
}

func ( narrator *Narrator ) parsePlace( text string ) ( found spot ) {
	found.ahead = -1
	said := tokens( text )
	toward := false
	for index := 0; index < len( said ); index++ {
		word , next := said[ index ] , ""
		if index + 1 < len( said ) { next = said[ index + 1 ] }
		if word == "toward" || word == "towards" { toward = true; continue }
		if word == "2:1" || word == "3:1" {
			found.harbor = word
			// "wool 2:1" is the harbor, not a pasture.
			if last := len( found.tiles ) - 1; last >= 0 && found.tiles[ last ].number == 0 && word == "2:1" { found.harbor , found.tiles = found.tiles[ last ].terrain , found.tiles[ :last ] }
			continue
		}
		way := word
		if ( word == "north" || word == "south" ) && ( next == "east" || next == "west" ) { way = word + next }
		if known := narrator.wayNamed( way ); known != "" {
			if way != word { index++ }
			found.ways = append( found.ways , known )
			continue
		}
		terrain := narrator.terrainNamed( word + " " + next )
		if terrain != "" { index++ } else { terrain = narrator.terrainNamed( word ) }
		number := 0
		if n , err := strconv.Atoi( word ); err == nil { number = n }
		if terrain != "" && index + 1 < len( said ) {
			if n , err := strconv.Atoi( said[ index + 1 ] ); err == nil { number , index = n , index + 1 } else if n , spelled := numerals[ said[ index + 1 ] ]; spelled && n > 1 { number , index = n , index + 1 }
		}
		if terrain == "" && number == 0 {
			if !slices.Contains( fillers , word ) && word != "any" { found.unknown = true }
			continue
		}
		if toward { found.ahead , toward = len( found.tiles ) , false }
		found.tiles = append( found.tiles , tile{ terrain , number } )
	}
	return
}

func ( narrator *Narrator ) wayNamed( word string ) ( way string ) {
	for _ , name := range append( slices.Clone( compassNames ) , "middle" ) {
		if word == name || word == narrator.compass( name ) { way = name }
	}
	return
}

func ( narrator *Narrator ) isTile( hex int , wanted tile ) ( result bool ) {
	if hex < 0 || hex >= len( narrator.view.Board.Hexes ) { return }
	is := narrator.view.Board.Hexes[ hex ]
	result = ( wanted.terrain == "" || wanted.terrain == is.Terrain ) && ( wanted.number == 0 || wanted.number == is.Number || wanted.number == is.Second || slices.Contains( is.Lake , wanted.number ) || wanted.number == is.Shoal && is.Shoal > 0 )
	return
}

// placedAt keeps the moves whose place is the one named: field is the args that
// may hold it.
func ( narrator *Narrator ) placedAt( moves []engine.Move , fields []string , text string , kind string ) ( left []engine.Move ) {
	board := narrator.view.Board
	type place struct {
		move  engine.Move
		field string
		index int
		name  string
	}
	places := []place{}
	for _ , move := range moves {
		for _ , field := range fields {
			index , found := move.Args[ field ].( int )
			if !found { continue }
			words := narrator.words( move )
			name := map[ string ]string{ "from": words.From , "hex2": words.Other }[ field ]
			if field == "vertex" && kind == engine.ActChaseRaider { name = words.From }
			if name == "" { name = words.At }
			places = append( places , place{ move , field , index , name } )
			break
		}
	}
	filter := func( fits func( one place ) bool ) { places = slices.DeleteFunc( places , func( one place ) bool { return !fits( one ) } ) }
	prefer := func( fits func( one place ) bool ) {
		if len( places ) > 1 && slices.ContainsFunc( places , fits ) { filter( fits ) }
	}
	done := func() {
		for _ , one := range places { left = append( left , one.move ) }
	}
	if slices.ContainsFunc( places , func( one place ) bool { return same( one.name , text ) } ) {
		filter( func( one place ) bool { return same( one.name , text ) } )
		done()
		return
	}
	said := tokens( text )
	if len( said ) > 0 && len( said ) <= 2 && ( len( said ) == 1 || slices.Contains( []string{ "vertex" , "corner" , "edge" , "side" , "hex" } , said[ 0 ] ) ) {
		if n , err := strconv.Atoi( said[ len( said ) - 1 ] ); err == nil {
			filter( func( one place ) bool { return one.index == n } )
			done()
			return
		}
	}
	wanted := narrator.parsePlace( text )
	if wanted.unknown || len( wanted.tiles ) == 0 && len( wanted.ways ) == 0 && wanted.harbor == "" { return }
	// around is the hexes a place touches, and pointed the one a road goes to.
	around := func( one place ) ( hexes []int , pointed int ) {
		pointed = -1
		switch {
		case one.index < 0:
		case one.field == "vertex" || one.field == "from" && narrator.view.Siege == nil && kind == engine.ActMoveKnight: hexes = board.Vertices[ one.index ].Hexes
		case one.field == "edge" || one.field == "from":
			hexes = board.Edges[ one.index ].Hexes
			_ , pointed = narrator.course( one.index )
		case one.field == "ground":
		default: hexes = []int{ one.index }
		}
		return
	}
	touches := func( hexes []int ) ( result bool ) {
		// Each tile named is a hex of its own.
		used := []int{}
		for _ , tile := range wanted.tiles {
			at := slices.IndexFunc( hexes , func( hex int ) bool { return !slices.Contains( used , hex ) && narrator.isTile( hex , tile ) } )
			if at < 0 { return }
			used = append( used , hexes[ at ] )
		}
		result = true
		return
	}
	filter( func( one place ) bool {
		hexes , pointed := around( one )
		if one.field == "ground" { return len( wanted.tiles ) == 1 && wanted.tiles[ 0 ].terrain == "" && same( strconv.Itoa( wanted.tiles[ 0 ].number ) , tokens( one.name )[ len( tokens( one.name ) ) - 1 ] ) }
		return touches( append( slices.Clone( hexes ) , pointed ) )
	} )
	if wanted.harbor != "" {
		filter( func( one place ) bool {
			if one.field != "vertex" || board.Vertices[ one.index ].Harbor < 0 { return false }
			harbor := board.Harbors[ board.Vertices[ one.index ].Harbor ].Resource
			if harbor < 0 { return wanted.harbor == "3:1" }
			return wanted.harbor == "2:1" || landOf[ engine.CardNames[ harbor ] ] == wanted.harbor
		} )
	}
	if wanted.ahead >= 0 { filter( func( one place ) bool { _ , pointed := around( one ); return pointed < 0 || narrator.isTile( pointed , wanted.tiles[ wanted.ahead ] ) } ) }
	for _ , way := range wanted.ways {
		word := narrator.compass( way )
		first := func( one place ) bool { return len( tokens( one.name ) ) > 0 && tokens( one.name )[ 0 ] == word }
		if slices.ContainsFunc( places , first ) { filter( first ) } else { filter( func( one place ) bool { return slices.Contains( tokens( one.name ) , word ) } ) }
	}
	prefer( func( one place ) bool { hexes , _ := around( one ); return touches( hexes ) } )
	prefer( func( one place ) bool { hexes , _ := around( one ); return len( narrator.around( hexes ) ) == len( wanted.tiles ) } )
	done()
	return
}
