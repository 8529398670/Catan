package routes

import (
	json "encoding/json"
	strconv "strconv"
	strings "strings"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	engine "settlers/server/engine"
	models "settlers/server/models"
	narrator "settlers/server/narrator"
	security "settlers/server/security"
)

// The game in words, for an agent that plays for somebody who only listens and
// talks: what happened, what waits on them, their hand and what they may do,
// and moves made by the same words (server/narrator). The page has the whole
// view instead (gameState, gameAction).

const (
	// maxWait is the longest a request holds on, under the server's
	// WriteTimeout and what MCP clients wait for one call.
	maxWait    = 20
	// turnWait is how long a move that ends the turn holds on unless told
	// otherwise. Some clients set a call aside after about 11 seconds.
	turnWait   = 10
	// answerWait is how long an offer waits for the bots to answer it.
	answerWait = 10 * time.Second
	// newsLines is the most log lines told at once.
	newsLines  = 60
	lookEvery  = 400 * time.Millisecond
)

type gameBriefRequest struct {
	gameIDPath
	WaitSeconds int  `json:"wait_seconds,omitempty" query:"wait_seconds" jsonschema:"minimum=0,maximum=20" jsonschema_description:"Wait up to this many seconds for the player to have something to do, and answer as soon as they have. When everyone at the table waits like this the bots play without their usual pauses, so 10 is enough for a round of bots. Otherwise a tool call answers as soon as there is news, told once. Call again while your_move is false."`
	Since       int  `json:"since,omitempty" query:"since" jsonschema:"minimum=0" jsonschema_description:"Tell only news after this version. Left out: everything since the player's last turn, or with wait_seconds what this agent has not been told."`
	Board       bool `json:"board,omitempty" query:"board" jsonschema_description:"Also list every tile and what stands on it."`
}

type briefPlayer struct {
	Name   string `json:"name"`
	Points int    `json:"points" jsonschema_description:"Points as this player may know them."`
	Say    string `json:"say" jsonschema_description:"Their cards, knights, road and awards."`
}

type gameBrief struct {
	GameID   string           `json:"game_id"`
	Name     string           `json:"name"`
	Status   string           `json:"status" jsonschema:"enum=lobby,enum=playing,enum=finished"`
	Version  int              `json:"version" jsonschema_description:"Send as since to hear only what is new."`
	You      string           `json:"you,omitempty" jsonschema_description:"The player's name in this game."`
	Autoplay bool             `json:"autoplay,omitempty" jsonschema_description:"A bot plays the player's seat until set_seat_options turns that off."`
	OpenToTrades *bool        `json:"open_to_trades,omitempty" jsonschema_description:"Whether the player is asked about offers. false: they are declined for them (set_open_to_trades)."`
	YourMove bool             `json:"your_move" jsonschema_description:"Whether the game waits on the player."`
	Say      string           `json:"say" jsonschema_description:"What the game waits for."`
	Offer    string           `json:"offer,omitempty" jsonschema_description:"The open trade offer."`
	Answers  []string         `json:"answers,omitempty" jsonschema_description:"What each player said to it."`
	YourAnswer string         `json:"your_answer,omitempty" jsonschema_description:"What the player has already said to it. respond_trade then changes that answer, while the offer is open."`
	Stopped  string           `json:"stopped,omitempty" jsonschema_description:"Why the later moves sent were not made."`
	News     []string         `json:"news" jsonschema_description:"What happened, oldest first."`
	Showing  []briefShowing   `json:"showing,omitempty" jsonschema_description:"What happened too, but the player's screen shows it only in in_ms milliseconds. Do not tell it before then."`
	Hand     string           `json:"hand,omitempty"`
	Cards    []string         `json:"cards,omitempty" jsonschema_description:"Development or progress cards held."`
	Pieces   []string         `json:"pieces,omitempty" jsonschema_description:"Where the player's buildings stand."`
	Players  []briefPlayer    `json:"players,omitempty"`
	Table    []string         `json:"table,omitempty" jsonschema_description:"The bandit, and what else moves on its own."`
	Moves    []narrator.Group `json:"moves" jsonschema_description:"Every open move, for game_move. Empty when the player has none."`
	Board    []string         `json:"board,omitempty" jsonschema_description:"Every tile, and the buildings at its corners."`
}

func ( gameBrief ) APIName() ( name string ) { name = "GameBrief"; return }

// told is one look at a game in words. state and talk are nil in a lobby.
type told struct {
	game  *models.Game
	state *engine.State
	view  engine.View
	talk  *narrator.Narrator
}

func ( handlers *Handlers ) words( key string ) ( text string ) {
	if handlers.Language != nil { text = handlers.Language.Get( key ) }
	return
}

func ( handlers *Handlers ) look( c fiber.Ctx , at *place , game_id string ) ( seen *told , err error ) {
	game , err := models.GetGame( at.store , game_id )
	if err != nil {
		err = gameRefusal( err )
		return
	}
	seen = &told{ game: game }
	if game.Status == models.GameLobby { return }
	if seen.state , err = game.Engine(); err != nil {
		err = gameRefusal( err )
		return
	}
	seen.view = at.view( seen.state )
	// A viewer only looks: see gameState.
	if security.ActorFrom( c ).Role == models.RoleViewer { seen.view.Legal = nil } else { handlers.kickBotsIn( at.scope , game ) }
	seen.talk = narrator.New( &seen.view , handlers.words )
	return
}

// waitFor looks at the game until done says so or the time is up.
func ( handlers *Handlers ) waitFor( c fiber.Ctx , at *place , seen *told , limit time.Duration , done func( seen *told ) bool ) ( last *told , err error ) {
	last = seen
	defer handlers.bots.watch( at.scope , seen.game.ID , at.me )()
	for until := time.Now().Add( limit ); !done( last ) && time.Now().Before( until ); {
		time.Sleep( lookEvery )
		if last , err = handlers.look( c , at , seen.game.ID ); err != nil { return }
	}
	return
}

// due is whether there is something for the player to hear now: their move,
// the end, or a lobby that has started.
func due( from string ) ( done func( seen *told ) bool ) {
	done = func( seen *told ) bool { return seen.game.Status != from || seen.game.Status == models.GameFinished || seen.view.MustAct() }
	return
}

// answered is whether every bot has said something to the player's own offer.
func answered( seen *told ) ( done bool ) {
	trade := seen.view.Trade
	done = true
	if trade == nil || trade.From != seen.view.You { return }
	for seat , player := range seen.view.Players {
		if seat != trade.From && ( player.Bot || player.Auto ) && trade.Responses[ seat ] == nil { done = false }
	}
	return
}

// brief is what is told of a look. since is the version the news starts
// after, -1 for the player's last turn.
func ( handlers *Handlers ) brief( seen *told , since int , board bool ) ( reply *gameBrief ) {
	game := seen.game
	reply = &gameBrief{ GameID: game.ID , Name: game.Name , Status: game.Status , News: []string{} , Players: []briefPlayer{} , Moves: []narrator.Group{} }
	if seen.talk == nil {
		reply.Say = strings.NewReplacer( "{seated}" , strconv.Itoa( len( game.Seats ) ) , "{seats}" , strconv.Itoa( game.MaxPlayers ) ).Replace( handlers.words( "talk.lobby" ) )
		for _ , seat := range game.Seats { reply.Players = append( reply.Players , briefPlayer{ Name: seat.Name } ) }
		return
	}
	view , talk := &seen.view , seen.talk
	reply.Version , reply.YourMove , reply.Say = view.Version , view.MustAct() , talk.Status()
	if view.You >= 0 {
		me := view.Players[ view.You ]
		open := !me.Closed
		reply.You , reply.Autoplay , reply.OpenToTrades = me.Name , me.Auto , &open
		reply.Hand , reply.Cards = talk.Hand()
		reply.Pieces = talk.Mine()
	} else {
		reply.Say = strings.TrimSpace( reply.Say + " " + handlers.words( "talk.watching" ) )
	}
	if since >= 0 { reply.News = talk.Since( since , newsLines ) } else { reply.News = talk.SinceMyTurn( newsLines ) }
	// An offer that passes the player over is not theirs to hear.
	if trade := view.Trade; trade != nil && ( trade.From == view.You || view.You < 0 || view.Legal != nil && view.Legal.CanRespond ) {
		reply.Offer , reply.Answers , reply.YourAnswer = talk.Offer() , talk.Answers() , talk.MyAnswer()
	}
	if reply.YourMove && view.Actor != view.You && view.Phase == engine.PhaseMain { reply.Say = reply.Offer }
	for seat , player := range view.Players { reply.Players = append( reply.Players , briefPlayer{ Name: player.Name , Points: player.Points , Say: talk.Player( seat ) } ) }
	reply.Table , reply.Moves = talk.Table() , talk.Moves()
	if board { reply.Board = talk.Tiles() }
	return
}

// @route("GET /api/games/{game_id}/brief", summary="Hear how a game stands",
//     tag="Games", errors=(404,),
//     description="The game in short, in words: what happened since the player's last turn, what waits on them (their turn, an offer to answer, a choice), their hand, and every open move, ready for game_move. With wait_seconds it answers when the player has something to do; a tool call also as soon as there is news, while others play. news is what the player can see now; showing is what their screen shows in in_ms milliseconds, not to be told before then. While your_move is false, tell the news and call again.",
//     mcp="game_brief", read_only=True,
// )
func ( handlers *Handlers ) gameBrief( c fiber.Ctx , in *gameBriefRequest ) ( reply *gameBrief , err error ) {
	at , err := handlers.tableOf( c , in.GameID )
	if err != nil { return }
	seen , err := handlers.look( c , at , in.GameID )
	if err != nil { return }
	since := -1
	if in.Since > 0 { since = in.Since }
	limit := time.Duration( min( in.WaitSeconds , maxWait ) ) * time.Second
	if agent , ok := agentAt( c , at , in.GameID ); ok {
		again := since
		// Without a wait it is a look at everything.
		if limit == 0 && again < 0 && seen.talk != nil { again = seen.talk.MyLastTurn() }
		if reply , seen , err = handlers.briefAgent( c , at , seen , limit , agent , since , again , in.Board ); reply != nil || err != nil { return }
	} else if in.WaitSeconds > 0 {
		if seen , err = handlers.waitFor( c , at , seen , time.Duration( min( in.WaitSeconds , maxWait ) ) * time.Second , due( seen.game.Status ) ); err != nil { return }
	}
	reply = handlers.brief( seen , since , in.Board )
	return
}

type gameAdviceRequest struct {
	gameIDPath
	Limit int `json:"limit,omitempty" query:"limit" jsonschema:"minimum=1,maximum=5" jsonschema_description:"How many suggestions, the best first; 3 when left out."`
}

type gameAdviceReply struct {
	YourMove bool              `json:"your_move"`
	Say      string            `json:"say" jsonschema_description:"What the game waits for."`
	Advice   []narrator.Advice `json:"advice" jsonschema_description:"The best first; none when the player has no move to make."`
}

// @route("GET /api/games/{game_id}/advice", summary="Ask what to do and why",
//     tag="Games", errors=(404, 409),
//     description="What a strong player would do now in the player's seat, best first, with the reasons, from only what the player can see. For when they ask for help or want to learn; game_theory has the strategy behind it.",
//     mcp="game_advice", read_only=True,
// )
func ( handlers *Handlers ) gameAdvice( c fiber.Ctx , in *gameAdviceRequest ) ( reply *gameAdviceReply , err error ) {
	at , err := handlers.tableOf( c , in.GameID )
	if err != nil { return }
	seen , err := handlers.look( c , at , in.GameID )
	if err != nil { return }
	if seen.talk == nil {
		err = gameRefusal( models.ErrNotPlaying )
		return
	}
	reply = &gameAdviceReply{ YourMove: seen.view.MustAct() , Say: seen.talk.Status() , Advice: []narrator.Advice{} }
	limit := in.Limit
	if limit == 0 { limit = 3 }
	if reply.YourMove { reply.Advice = seen.talk.Advice( seen.state.Advice( seen.view.You , limit ) ) }
	return
}

type spokenMove struct {
	Type string `json:"type" jsonschema_description:"The move's type, from the brief."`
	narrator.Words
}

type gameMovesRequest struct {
	gameIDPath
	Moves       []spokenMove `json:"moves" jsonschema:"minItems=1,maxItems=20" jsonschema_description:"Moves to make in order. Each is a type and the fields of one of its options in the brief, as many as tell it from the others."`
	WaitSeconds *int         `json:"wait_seconds,omitempty" jsonschema:"minimum=0,maximum=20" jsonschema_description:"After the moves, wait up to this many seconds for the player to have something to do again, to hear what the others did. Left out: 10 when the last move is end_turn, else 0. The bots then play without their usual pauses. When they cannot, as with other people at the table, a tool call answers as soon as there is news."`
}

// @route("POST /api/games/{game_id}/moves", summary="Make moves by name",
//     tag="Games", errors=(400, 404, 409),
//     description="Make one or more moves in words: {type: build_road, at: north, toward forest 3}, {type: offer_trade, give: 1 brick, want: 1 wool}, {type: end_turn}. The open moves and their options come with every reply and with game_brief. An offer goes to all the other players at once and replies once every bot has answered (people may answer later); then accept_trade chooses who to trade with. It stops at the first move that cannot be made and says why. Replies with what changed, the hand, whose turn it is and the open moves; news and showing are as in game_brief.",
//     mcp="game_move",
// )
func ( handlers *Handlers ) gameMoves( c fiber.Ctx , in *gameMovesRequest ) ( reply *gameBrief , err error ) {
	at , err := handlers.tableOf( c , in.GameID )
	if err != nil { return }
	seen , err := handlers.look( c , at , in.GameID )
	if err != nil { return }
	if seen.game.Status != models.GamePlaying {
		err = gameRefusal( models.ErrNotPlaying )
		return
	}
	if seen.view.You < 0 {
		err = gameRefusal( models.ErrNotInGame )
		return
	}
	since , stopped := seen.view.Version , ""
	agent , is_agent := agentAt( c , at , in.GameID )
	// The bots answer an offer at the table's pace: an agent hears each answer.
	is_slow := is_agent && !handlers.bots.hurry( at.scope , seen.game , at.me )
	for index , move := range in.Moves {
		move_err := handlers.speak( c , at , seen , move )
		if move_err != nil && index == 0 {
			err = move_err
			return
		}
		if seen , err = handlers.look( c , at , in.GameID ); err != nil { return }
		if move_err != nil {
			stopped = strings.NewReplacer( "{done}" , strconv.Itoa( index ) , "{all}" , strconv.Itoa( len( in.Moves ) ) , "{reason}" , move_err.Error() ).Replace( handlers.words( "talk.stopped" ) )
			break
		}
		if move.Type == engine.ActOfferTrade && !( is_slow && index == len( in.Moves ) - 1 ) {
			if seen , err = handlers.waitFor( c , at , seen , answerWait , answered ); err != nil { return }
		}
	}
	wait := 0
	if in.WaitSeconds != nil {
		wait = min( *in.WaitSeconds , maxWait )
	} else if in.Moves[ len( in.Moves ) - 1 ].Type == engine.ActEndTurn {
		wait = turnWait
	}
	if is_slow && in.Moves[ len( in.Moves ) - 1 ].Type == engine.ActOfferTrade { wait = max( wait , int( answerWait / time.Second ) ) }
	if stopped != "" { wait = 0 }
	if is_agent {
		if reply , seen , err = handlers.briefAgent( c , at , seen , time.Duration( wait ) * time.Second , agent , since , -1 , false ); err != nil { return }
	} else if wait > 0 {
		if seen , err = handlers.waitFor( c , at , seen , time.Duration( wait ) * time.Second , due( seen.game.Status ) ); err != nil { return }
	}
	if reply == nil { reply = handlers.brief( seen , since , false ) }
	// Only what changed: the rest is in game_brief.
	reply.Players , reply.Pieces , reply.Table = nil , nil , nil
	reply.Stopped = stopped
	return
}

// speak makes one move said in words.
func ( handlers *Handlers ) speak( c fiber.Ctx , at *place , seen *told , move spokenMove ) ( err error ) {
	args , refusal := seen.talk.Resolve( move.Type , move.Words )
	if refusal != "" {
		err = refuse( fiber.StatusConflict , refusal )
		return
	}
	raw , err := json.Marshal( args )
	if err != nil { return }
	action := engine.Action{}
	if err = json.Unmarshal( raw , &action ); err != nil { return }
	_ , _ , err = handlers.playAt( c , at , seen.game.ID , action )
	return
}
