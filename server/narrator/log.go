package narrator

import (
	json "encoding/json"
	slices "slices"
	sort "sort"
	strconv "strconv"
	strings "strings"

	engine "settlers/server/engine"
)

// The log in words: the page's own lines (logLine in static/js/table.js and
// the expansions' files), and where a piece went, which the page shows on the
// map instead.

// entry is a log entry the way the page gets it, so a saved game and one just
// played read alike.
type entry struct {
	Seat    int            `json:"seat"`
	Kind    string         `json:"kind"`
	Args    map[ string ]any `json:"args"`
	Private map[ string ]any `json:"private"`
}

// placed is the kinds whose line says where.
var placed = []string{ "build_road" , "build_ship" , "build_settlement" , "build_city" , "build_harbor" , "build_bridge" , "build_wall" , "move_robber" , "move_pirate" ,
	"recruit_knight" , "promote_knight" , "move_knight" , "pillage" , "repair_road" , "road_damaged" }

// counted is the args a line's {n} stands for, in the order looked for.
var counted = []string{ "n" , "space" , "sacks" , "tokens" , "crews" , "count" , "left" }

// spread is the kinds whose own value picks between two lines: the line's
// ending for each.
var spread = map[ string ]string{ "raid": "result" , "assault": "result" }

// Since is the log after version in words: at most limit lines, the newest.
func ( narrator *Narrator ) Since( version int , limit int ) ( lines []string ) {
	log := narrator.view.Log
	first := 0
	for index , one := range log {
		if one.V > 0 && one.V <= version { first = index + 1 }
	}
	lines = narrator.lines( log[ first: ] , limit )
	return
}

// Line is one line of the log, and the version of the game it came with.
type Line struct {
	Version int
	Text    string
}

// After is Since with the version each line came with.
func ( narrator *Narrator ) After( version int , limit int ) ( lines []Line ) {
	log := narrator.view.Log
	if len( log ) > limit { log = log[ len( log ) - limit: ] }
	for index , one := range log {
		if one.V <= version { continue }
		for _ , text := range narrator.lines( log[ index:index + 1 ] , 1 ) { lines = append( lines , Line{ Version: one.V , Text: text } ) }
	}
	return
}

// MyLastTurn is the version the log's news since the seat's last turn starts
// after.
func ( narrator *Narrator ) MyLastTurn() ( version int ) {
	log := narrator.view.Log
	if first := narrator.sinceMyTurn(); first < len( log ) { version = max( log[ first ].V - 1 , 0 ) } else { version = narrator.view.Version }
	return
}

// SinceMyTurn is the log from the end of the seat's last turn to now.
func ( narrator *Narrator ) SinceMyTurn( limit int ) ( lines []string ) {
	lines = narrator.lines( narrator.view.Log[ narrator.sinceMyTurn(): ] , limit )
	return
}

// sinceMyTurn is where in the log that starts.
func ( narrator *Narrator ) sinceMyTurn() ( first int ) {
	log , you := narrator.view.Log , narrator.view.You
	turns := []int{}
	for index , one := range log {
		if one.Kind == "turn" { turns = append( turns , index ) }
	}
	// The turn going on now is not the last one.
	last := len( turns ) - 1
	for last >= 0 && log[ turns[ last ] ].Seat == you { last-- }
	for last >= 0 && log[ turns[ last ] ].Seat != you { last-- }
	switch {
	case last >= 0 && last + 1 < len( turns ):
		first = turns[ last + 1 ]
	case last < 0:
		// Their first turn, or the setup: from the last piece they placed.
		setup := len( log )
		if len( turns ) > 0 { setup = turns[ 0 ] }
		for index , one := range log[ :setup ] {
			if one.Seat == you { first = index + 1 }
		}
	}
	return
}

func ( narrator *Narrator ) lines( log []engine.LogEntry , limit int ) ( lines []string ) {
	lines = []string{}
	if len( log ) > limit { log = log[ len( log ) - limit: ] }
	raw , err := json.Marshal( log )
	if err != nil { return }
	entries := []entry{}
	if json.Unmarshal( raw , &entries ) != nil { return }
	for _ , one := range entries {
		if line := narrator.line( one ); line != "" { lines = append( lines , line ) }
	}
	return
}

func cardsOf( value any ) ( cards engine.Res ) {
	raw , _ := json.Marshal( value )
	json.Unmarshal( raw , &cards )
	return
}

func texts( value any ) ( result []string ) {
	list , _ := value.( []any )
	for _ , one := range list {
		if text , found := one.( string ); found { result = append( result , text ) } else { result = append( result , strconv.Itoa( number( one ) ) ) }
	}
	return
}

// logs is the texts' places, an expansion's own first.
func ( narrator *Narrator ) logs() ( prefixes []string ) {
	view := narrator.view
	if view.Explorers != nil { prefixes = append( prefixes , "game.explorers.log." ) }
	if view.Duel != nil { prefixes = append( prefixes , "game.duel.log." ) }
	if view.Commerce != nil { prefixes = append( prefixes , "game.commerce.log." ) }
	if view.Siege != nil { prefixes = append( prefixes , "game.siege.log." ) }
	prefixes = append( prefixes , "game.traders.log." )
	if view.Cities != nil { prefixes = append( prefixes , "game.cities.log." ) }
	prefixes = append( prefixes , "game.log." )
	return
}

// find is the first text there is for any of the keys, each looked for in
// every place before the next.
func ( narrator *Narrator ) find( keys ...string ) ( text string ) {
	for _ , key := range keys {
		for _ , prefix := range narrator.logs() {
			if text = narrator.text( prefix + key ); text != "" { return }
		}
	}
	return
}

func ( narrator *Narrator ) line( one entry ) ( result string ) {
	args , with := one.Args , narrator.logValues( one )
	has := func( name string ) bool { _ , found := args[ name ]; return found }
	yes := func( name string ) bool { found , _ := args[ name ].( bool ); return found }
	keys := []string{ one.Kind }
	switch one.Kind {
	case "roll":
		switch {
		case has( "card" ): keys = []string{ "draw" }
		case with[ "event" ] == "": result = narrator.fill( "game.log.roll" , with ); return
		}
	case "produce":
		result = narrator.produced( args[ "gains" ] )
		return
	case "admin_edit":
		result = narrator.edited( args , with )
		return
	case "ended":
	case "longest_road":
		if one.Seat < 0 { keys = []string{ "longest_road_none" } }
		if narrator.view.Map != nil { keys[ 0 ] += "_sea" }
	case "largest_army":
		if one.Seat < 0 { keys = []string{ "no_army" } }
	case "ports":
		if one.Seat < 0 { keys = []string{ "ports_none" } }
	case "find":
		find , _ := args[ "find" ].( string )
		keys = []string{ "find_" + find }
		if find == "card" && narrator.view.Cities != nil { keys = []string{ "find_card_cities" } }
	case "discover":
		if has( "resource" ) { keys = []string{ "discover_found" } }
	case "move_ship":
		if has( "gold" ) { keys = []string{ "move_ship_river" } }
	case "bandit_retreats":
		if number( args[ "hex" ] ) < 0 { keys = []string{ "bandit_leaves" } }
	case "fish":
		if len( one.Private ) == 0 && !has( "count" ) { keys = nil }
	case "spend_fish":
		buy , _ := args[ "buy" ].( string )
		with[ "buy" ] = narrator.text( "game.traders.fish.did." + buy )
		if buy == "card" && narrator.view.Cities != nil { with[ "buy" ] = narrator.text( "game.traders.fish.did.progress" ) }
		if buy != "card" || len( one.Private ) > 0 { keys = []string{ "spend_fish_" + buy , "spend_fish" } }
	case "bid":
		if number( args[ "votes" ] ) == 0 { keys = []string{ "bid_pass" } }
	case "votes":
		switch {
		case has( "picker" ): keys = []string{ "votes_picker" }
		case narrator.view.Duel != nil: keys = []string{ "votes_tie" }
		default: keys = []string{ "votes_place" }
		}
	case "landing":
		switch {
		case number( args[ "hex" ] ) < 0: keys = []string{ "landing_none" }
		case !has( "count" ): keys = []string{ "landing_full" }
		case yes( "conquered" ): keys = []string{ "landing_conquered" }
		}
	case "landing_missed": keys = []string{ "landing_none" }
	case "bribe_to" , "push":
		if yes( "conquered" ) { keys[ 0 ] += "_conquered" }
	case "march":
		if yes( "grain" ) { keys = []string{ "march_grain" } }
	case "knight_losses":
		if number( args[ "demoted" ] ) > 0 { keys = []string{ "knight_losses_demoted" } }
	case "knight_retreat":
		if narrator.view.Siege != nil { keys = []string{ "knight_retreat_coast" } }
	case "pirate_arrives":
		if narrator.view.Map != nil && narrator.view.Map.ID == "corsairs" { keys = []string{ "pirate_arrives_fleet" } }
	case "knight_lost":
		// Without gold it is Cities & Knights' own line.
		if !has( "gold" ) { result = narrator.fill( "game.cities.log.knight_lost" , with ); return }
	case "ransom":
		if narrator.view.Duel != nil && !has( "tokens" ) { result = narrator.fill( "game.siege.log.ransom" , with ); return }
	case "wagon_move":
		if has( "payee" ) { keys = []string{ "wagon_toll" } }
	case "drive_off":
		keys = []string{ "drive_lost" }
		if yes( "driven" ) { keys = []string{ "drive_won" } }
	case "drive_bandit":
		keys = []string{ "bandit_lost" }
		if yes( "driven" ) { keys = []string{ "bandit_won" } }
	case "forced_trade":
		if yes( "all" ) { keys = []string{ "forced_trade_all" } }
	case "send_robber":
		if number( args[ "hex" ] ) < 0 { keys = []string{ "send_off" } }
	case "send_barbarian": keys = []string{ "send_raider" }
	case "metropolis":
		if has( "from" ) && number( args[ "from" ] ) >= 0 { with[ "target" ] , keys = narrator.Seat( number( args[ "from" ] ) ) , []string{ "metropolis_from" } }
	case "barbarians":
		if number( args[ "left" ] ) <= 0 { keys = []string{ "barbarians_land" } }
	case "attack":
		keys = []string{ "attack_lost" }
		if yes( "won" ) { keys = []string{ "attack_won" } }
	case "chase":
		keys = []string{ "chase_lost" }
		if yes( "won" ) { keys = []string{ "chase_won" } }
	case "remove_road" , "remove_ship":
		if has( "target" ) && number( args[ "target" ] ) == one.Seat { keys[ 0 ] += "_own" }
	case "play_card":
		switch {
		case has( "dice" ): keys = []string{ "play_dice" , "play_card" }
		case has( "target" ): keys = []string{ "play_target" , "play_card" }
		case with[ "resource" ] != "": keys = []string{ "play_resource" , "play_card" }
		}
	case "build_vessel":
		if has( "scrapped" ) { keys = []string{ "build_vessel_scrap" } }
	case "build_settler" , "build_crew":
		if number( args[ "ship" ] ) > 0 { keys[ 0 ] += "_ship" }
	case "load" , "unload":
		cargo , _ := args[ "cargo" ].( string )
		keys = []string{ one.Kind + "_" + map[ string ]string{ "crew": "crew" , "fish_haul": "fish" , "spice_sack": "spice" }[ cargo ] , one.Kind }
	case "cast_net":
		if number( args[ "hex" ] ) < 0 { keys = []string{ "cast_net_none" } }
	case "progress":
		if narrator.view.Explorers != nil {
			mission , _ := args[ "mission" ].( string )
			keys = []string{ "progress_" + map[ string ]string{ "fish": "fish" , "spices": "spice" }[ mission ] , "progress" }
		}
	case "pirate_ship":
		if has( "home" ) { with[ "target" ] , keys = narrator.Seat( number( args[ "home" ] ) ) , []string{ "pirate_ship_home" } }
	case "place_neutral":
		if yes( "harbor" ) { keys = []string{ "place_neutral_harbor" } }
	case "explore":
		terrain , _ := args[ "terrain" ].( string )
		switch {
		case yes( "lair" ): keys = []string{ "explore_lair" }
		case terrain == engine.FishShoal: keys = []string{ "explore_shoal" }
		case has( "perk" ): keys = []string{ "explore_farm" }
		case number( args[ "gold" ] ) > 0: keys = []string{ "explore_sea" }
		case number( args[ "number" ] ) == 0 && with[ "resource" ] != "": keys = []string{ "explore_plain" }
		case number( args[ "number" ] ) == 0: keys = []string{ "explore_none" }
		case with[ "resource" ] != "": keys = []string{ "explore_land" }
		default: keys = []string{ "explore_land_none" }
		}
	default:
		if name , found := spread[ one.Kind ]; found {
			ending , _ := args[ name ].( string )
			keys = []string{ one.Kind + "_" + ending }
		}
	}
	single := with[ "n" ] == "1" || has( "mp" ) && one.Kind == "sail" && with[ "mp" ] == "1" || number( args[ "total" ] ) == 1 || number( args[ "lost" ] ) == 1
	tried := []string{}
	for _ , key := range keys {
		if len( one.Private ) > 0 { tried = append( tried , key + "_private" ) }
		if single { tried = append( tried , key + "_one" ) }
		tried = append( tried , key )
	}
	result = put( onSide( narrator.find( tried... ) ) , with )
	if yes( "boot" ) { result = strings.TrimSpace( result + " " + put( narrator.find( "boot_found" ) , with ) ) }
	if has( "tribute" ) { result += " " + narrator.fill( "game.explorers.log.tribute" , values{ "target": narrator.Seat( number( args[ "tribute" ] ) ) } ) }
	if where := narrator.where( args ); where != "" && slices.Contains( placed , one.Kind ) { result = strings.TrimSuffix( result , "." ) + ": " + where + "." }
	return
}

// onSide makes room for a side's name where the page has its number.
func onSide( text string ) ( result string ) {
	result = strings.NewReplacer( "side {edge}" , "the side {edge}" , "side {from}" , "the side {from}" , "side {to}" , "the side {to}" , "Side {edge}" , "The side {edge}" ).Replace( text )
	return
}

func ( narrator *Narrator ) where( args map[ string ]any ) ( result string ) {
	if value , found := args[ "vertex" ]; found { result = narrator.Corner( number( value ) ); return }
	if value , found := args[ "edge" ]; found { result = narrator.Side( number( value ) ); return }
	if value , found := args[ "hex" ]; found { result = narrator.Hex( number( value ) ) }
	return
}

// logValues is what fills an entry's line: its args in words.
func ( narrator *Narrator ) logValues( one entry ) ( with values ) {
	with = values{ "name": narrator.Seat( one.Seat ) }
	all := map[ string ]any{}
	for name , value := range one.Args { all[ name ] = value }
	for name , value := range one.Private { all[ name ] = value }
	for name , value := range all {
		text , is_text := value.( string )
		switch name {
		case "target" , "first" , "payee": with[ name ] = narrator.Seat( number( value ) )
		case "resource": with[ name ] = narrator.resource( text )
		case "harbor": if is_text { with[ name ] = narrator.harborNamed( text ) }
		case "card":
			with[ name ] = narrator.card( text )
			with[ "event" ] = narrator.text( "game.traders.events." + text )
		case "track": with[ name ] = narrator.text( "game.cities.tracks." + text )
		case "terrain":
			with[ name ] = narrator.word( "game.terrain." + text )
			if n := number( one.Args[ "number" ] ); n > 0 && one.Kind == "discover" { with[ name ] += " " + strconv.Itoa( n ) }
		case "work": with[ name ] = narrator.text( "game.sea.works." + text )
		case "good": with[ name ] = narrator.text( "game.commerce.goods." + text )
		case "answer": with[ name ] = narrator.text( "game.trade.answer_" + text )
		case "perk": with[ name ] = narrator.fill( "game.explorers.perks." + text , values{ "face": strconv.Itoa( max( 1 , number( one.Args[ "face" ] ) ) ) } )
		case "hex": with[ name ] = narrator.Hex( number( value ) )
		case "edge" , "from" , "to": if is_text || one.Kind == "rollback" { with[ name ] = strconv.Itoa( number( value ) ) } else { with[ name ] = narrator.Side( number( value ) ) }
		case "side": with[ "color" ] = narrator.neutral( number( value ) )
		case "got" , "lost" , "cards": if _ , list := value.( []any ); list { with[ "cards" ] = narrator.Cards( cardsOf( value ) , 0 ) } else { with[ name ] = strconv.Itoa( number( value ) ) }
		case "give" , "want": with[ name ] = narrator.Cards( cardsOf( value ) , number( one.Args[ name + "_gold" ] ) )
		case "seats": 
			seats := []int{}
			for _ , seat := range texts( value ) { seats = append( seats , number( seat ) ) }
			with[ "names" ] = narrator.seats( seats )
		case "numbers": with[ name ] = strings.Join( texts( value ) , " / " )
		case "fish":
			sum := 0
			for _ , worth := range texts( value ) { sum += number( worth ) }
			with[ name ] , with[ "n" ] = strings.Join( texts( value ) , ", " ) , strconv.Itoa( sum )
		case "dice": if dice := texts( value ); len( dice ) == 2 { with[ "a" ] , with[ "b" ] = dice[ 0 ] , dice[ 1 ] }
		case "event": with[ name ] = narrator.text( "game.cities.tracks." + text )
			if text == "ship" { with[ name ] = narrator.text( "game.cities.event_ship" ) }
		case "rolls": with[ name ] = narrator.rolls( one.Kind , value )
		case "gold":
			if by_seat , found := value.( map[ string ]any ); found { with[ "gains" ] = narrator.each( by_seat , "game.explorers.log.gold_gain" ) } else { with[ name ] = strconv.Itoa( number( value ) ) }
		default:
			if is_text { with[ name ] = text } else if _ , plain := value.( float64 ); plain { with[ name ] = strconv.Itoa( number( value ) ) }
		}
	}
	if level , found := one.Args[ "level" ]; found {
		n := strconv.Itoa( number( level ) )
		switch one.Kind {
		case "improve": with[ "building" ] = narrator.text( "game.cities.levels." + sent( one.Args[ "track" ] ) + "." + n )
		case "build_work" , "wagon_upgrade":
		default: with[ "level" ] = narrator.text( "game.cities.knights." + n )
		}
	}
	if with[ "n" ] == "" {
		for _ , name := range counted {
			if value , found := one.Args[ name ]; found { with[ "n" ] = strconv.Itoa( number( value ) ); break }
		}
	}
	if ground := number( one.Args[ "ground" ] ); ground > 0 && ground <= len( narrator.view.Board.Grounds ) { with[ "n" ] = strconv.Itoa( narrator.view.Board.Grounds[ ground - 1 ].Number ) }
	// What a rule leaves out when it is the usual amount.
	usual := values{ "gold": usualGold( one.Kind ) , "face": sent( one.Args[ "shoal" ] ) }
	for name , usual := range usual {
		if with[ name ] == "" { with[ name ] = usual }
	}
	return
}

func sent( value any ) ( result string ) {
	switch typed := value.( type ) {
	case string: result = typed
	case float64: result = strconv.Itoa( int( typed ) )
	}
	return
}

func usualGold( kind string ) ( result string ) {
	result = "2"
	if kind == "compensation" { result = "1" }
	return
}

func seatOrder( by_seat map[ string ]any ) ( seats []string ) {
	for seat := range by_seat { seats = append( seats , seat ) }
	sort.Slice( seats , func( a int , b int ) bool { return number( seats[ a ] ) < number( seats[ b ] ) } )
	return
}

func ( narrator *Narrator ) each( by_seat map[ string ]any , key string ) ( result string ) {
	parts := []string{}
	for _ , seat := range seatOrder( by_seat ) { parts = append( parts , narrator.fill( key , values{ "name": narrator.Seat( number( seat ) ) , "n": strconv.Itoa( number( by_seat[ seat ] ) ) } ) ) }
	result = strings.Join( parts , ", " )
	return
}

func ( narrator *Narrator ) rolls( kind string , value any ) ( result string ) {
	by_seat , _ := value.( map[ string ]any )
	parts := []string{}
	for _ , seat := range seatOrder( by_seat ) {
		name := narrator.Seat( number( seat ) )
		if number( seat ) < 0 { name = narrator.text( "game.duel.knight" ) }
		if roll := texts( by_seat[ seat ] ); kind == "hero_roll" && len( roll ) == 2 {
			parts = append( parts , narrator.fill( "game.explorers.log.hero_score" , values{ "name": name , "face": roll[ 0 ] , "total": roll[ 1 ] } ) )
			continue
		}
		parts = append( parts , name + " " + strconv.Itoa( number( by_seat[ seat ] ) ) )
	}
	result = strings.Join( parts , ", " )
	return
}

func ( narrator *Narrator ) produced( gains any ) ( result string ) {
	by_seat , _ := gains.( map[ string ]any )
	parts := []string{}
	for _ , seat := range seatOrder( by_seat ) {
		parts = append( parts , narrator.fill( "game.log.produce" , values{ "name": narrator.Seat( number( seat ) ) , "cards": narrator.Cards( cardsOf( by_seat[ seat ] ) , 0 ) } ) )
	}
	result = strings.Join( parts , " " )
	return
}

func ( narrator *Narrator ) edited( args map[ string ]any , with values ) ( result string ) {
	parts := []string{}
	for _ , change := range [][ 2 ]string{ { "cards" , "cards" } , { "dev" , "dev" } , { "hex" , "robber" } , { "pirate" , "pirate" } } {
		value , found := args[ change[ 0 ] ]
		if !found { continue }
		key := "game.log.admin_edit_" + change[ 1 ]
		if change[ 0 ] == "dev" && narrator.view.Cities != nil { key = "game.log.admin_edit_progress" }
		with[ "n" ] = strconv.Itoa( number( value ) )
		parts = append( parts , narrator.fill( key , with ) )
	}
	result = strings.Join( parts , " " )
	return
}
