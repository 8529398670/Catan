package routes

import (
	errors "errors"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	apidoc "settlers/server/apidoc"
	db "settlers/server/db"
	engine "settlers/server/engine"
	logs "settlers/server/logs"
	models "settlers/server/models"
	security "settlers/server/security"
	stream "settlers/server/stream"
)

// The game tables: a lobby anyone signed in can open, join and leave, the
// host starting play, each seat's view of the game and its moves, and a
// stream that tells open pages a table changed. The rules are in
// server/engine; the state lives in Game.State and never leaves the server
// whole, only as one seat's view.

type gameIDPath struct {
	GameID string `json:"game_id" path:"game_id" jsonschema_description:"The game's id, from GET /api/games."`
}

type gameRow struct {
	ID         string        `json:"id"`
	Name       string        `json:"name"`
	HostID     uint64        `json:"host_id"`
	MaxPlayers int           `json:"max_players"`
	Status     string        `json:"status" jsonschema:"enum=lobby,enum=playing,enum=finished"`
	Seats      []models.Seat `json:"seats"`
	Options    engine.Options `json:"options" jsonschema_description:"House settings: board size (standard, large or huge), sea (a sea map's id, empty for the base game), win_points, discard_limit, friendly_robber, paired."`
	CreatedAt  time.Time     `json:"created_at"`
	UpdatedAt  time.Time     `json:"updated_at"`
}

func ( gameRow ) APIName() ( name string ) { name = "Game"; return }

func newGameRow( game *models.Game ) ( row gameRow ) {
	row = gameRow{
		ID: game.ID , Name: game.Name , HostID: game.HostID , MaxPlayers: game.MaxPlayers ,
		Status: game.Status , Seats: game.Seats , Options: game.Rules() , CreatedAt: game.CreatedAt , UpdatedAt: game.UpdatedAt ,
	}
	if row.Seats == nil { row.Seats = []models.Seat{} }
	return
}

// gameRefusal maps a model error to what the caller is told.
func gameRefusal( err error ) ( result error ) {
	switch {
	case errors.Is( err , db.ErrNotFound ):
		result = refuse( fiber.StatusNotFound , "no such game" )
	case errors.Is( err , models.ErrGameFull ) , errors.Is( err , models.ErrGameStarted ) , errors.Is( err , models.ErrAlreadyInGame ):
		result = refuse( fiber.StatusConflict , err.Error() )
	case errors.Is( err , models.ErrNotInGame ) , errors.Is( err , models.ErrTooFewPlayers ) , errors.Is( err , models.ErrNoSuchBot ) , errors.Is( err , models.ErrNoSuchSeat ):
		result = refuse( fiber.StatusBadRequest , err.Error() )
	case errors.Is( err , models.ErrNotHost ) , errors.Is( err , models.ErrNotHostEnd ) , errors.Is( err , models.ErrNotHostBots ):
		result = refuse( fiber.StatusForbidden , err.Error() )
	case errors.Is( err , models.ErrNotPlaying ) , errors.Is( err , models.ErrSeatIsBot ) ,
		errors.Is( err , models.ErrSeatIsHuman ) , errors.Is( err , models.ErrNoHuman ) , engine.IsRule( err ):
		result = refuse( fiber.StatusConflict , err.Error() )
	default:
		result = err
	}
	return
}

// gameChanged tells every open games page of the request's instance to look
// again. Pages of other instances never hear of it.
func ( handlers *Handlers ) gameChanged( c fiber.Ctx , game_id string ) {
	handlers.gameChangedIn( security.ScopeFrom( c ) , game_id )
}

func ( handlers *Handlers ) gameChangedIn( scope string , game_id string ) {
	if handlers.GameStreams != nil && scope != "" { handlers.GameStreams.Publish( scope , "game" , game_id ) }
}

type listGamesReply struct {
	Games []gameRow `json:"games"`
	Paged
}

// @route("GET /api/games", summary="List games",
//     tag="Games",
//     description="Every game table, newest first, a page at a time.",
//     mcp="list_games", read_only=True,
// )
func ( handlers *Handlers ) listGames( c fiber.Ctx , in *Page ) ( reply *listGamesReply , err error ) {
	games , err := models.ListGames( handlers.store( c ) )
	if err != nil { return }
	rows := make( []gameRow , 0 , len( games ) )
	for _ , game := range games { rows = append( rows , newGameRow( game ) ) }
	reply = &listGamesReply{}
	reply.Games , reply.Paged = cutPage( rows , *in )
	return
}

type createGameRequest struct {
	Name       string `json:"name" jsonschema:"minLength=1,maxLength=80" jsonschema_description:"1-80 characters." error:"name must be 1-80 characters"`
	MaxPlayers int    `json:"max_players,omitempty" jsonschema:"minimum=2,maximum=6,default=4" jsonschema_description:"Seats at the table, 2-6. Default 4." error:"max_players must be 2-6"`
	Board          string `json:"board,omitempty" jsonschema:"enum=standard,enum=large,enum=huge" jsonschema_description:"Island size: standard (19 hexes), large (30) or huge (37). Default standard, or large for 5-6 seats. A sea map sizes itself and ignores this." error:"board must be standard, large or huge"`
	Sea            string `json:"sea,omitempty" jsonschema:"enum=islets,enum=archipelago,enum=mist,enum=divide,enum=castaways,enum=weavers,enum=corsairs,enum=works,enum=open" jsonschema_description:"Play on a sea map, with ships, gold fields and usually a pirate; leave out for the base game. islets: a main island and small ones worth 2 points each. archipelago: several islands, 2 points for each new one. mist: the middle is hidden until a route reaches it. divide: a desert wall with good land behind it. castaways: ships pick up points, cards and harbors. weavers: ships open trade for cloth, two a point. corsairs: a roaming fleet, and a stronghold to win back. works: great buildings in four levels. open: land scattered anywhere." error:"unknown sea map"`
	WinPoints      int    `json:"win_points,omitempty" jsonschema:"minimum=8,maximum=15" jsonschema_description:"Points that win, 8-15. Default 10, or the sea map's own (10-14)." error:"win_points must be 8-15"`
	DiscardLimit   int    `json:"discard_limit,omitempty" jsonschema:"minimum=7,maximum=12,default=7" jsonschema_description:"Most cards a player may hold when a 7 is rolled without discarding half, 7-12. Default 7." error:"discard_limit must be 7-12"`
	FriendlyRobber bool   `json:"friendly_robber,omitempty" jsonschema_description:"When true the bandit cannot be put next to, or rob, a player with 2 points or fewer."`
	Paired         *bool  `json:"paired,omitempty" jsonschema_description:"5-6 player games: give the player three seats on an action phase after each turn. Default true."`
}

type gameReply struct {
	Game gameRow `json:"game"`
}

// @route("POST /api/games", summary="Create a game",
//     tag="Games", status=201,
//     description="Opens a lobby with you in the first seat.",
//     mcp="create_game",
// )
func ( handlers *Handlers ) createGame( c fiber.Ctx , in *createGameRequest ) ( reply *gameReply , err error ) {
	max_players := in.MaxPlayers
	if max_players == 0 { max_players = 4 }
	if max_players < models.GameMinPlayers || max_players > models.GameMaxPlayers {
		err = refuse( fiber.StatusBadRequest , "max_players must be 2-6" )
		return
	}
	user := security.UserFrom( c )
	if in.Sea != "" && !engine.ValidSea( in.Sea ) {
		err = refuse( fiber.StatusBadRequest , "unknown sea map" )
		return
	}
	options := engine.SeaOptions( max_players , in.Sea )
	if in.Board != "" {
		if !engine.ValidBoard( in.Board ) {
			err = refuse( fiber.StatusBadRequest , "board must be standard, large or huge" )
			return
		}
		options.Board = in.Board
	}
	if in.WinPoints != 0 {
		if in.WinPoints < engine.WinMin || in.WinPoints > engine.WinMax {
			err = refuse( fiber.StatusBadRequest , "win_points must be 8-15" )
			return
		}
		options.WinPoints = in.WinPoints
	}
	if in.DiscardLimit != 0 {
		if in.DiscardLimit < engine.HandLimit || in.DiscardLimit > engine.HandLimitMax {
			err = refuse( fiber.StatusBadRequest , "discard_limit must be 7-12" )
			return
		}
		options.DiscardLimit = in.DiscardLimit
	}
	options.FriendlyRobber = in.FriendlyRobber
	if in.Paired != nil { options.Paired = *in.Paired }
	game , err := models.CreateGame( handlers.store( c ) , in.Name , max_players , options , user.ID , user.DisplayName )
	if errors.Is( err , models.ErrBadGameName ) {
		err = refuse( fiber.StatusBadRequest , err.Error() )
		return
	}
	if err != nil { return }
	handlers.audit( c , logs.KindAdmin , "game created" , fiber.Map{ "game_id": game.ID , "name": game.Name } )
	handlers.gameChanged( c , game.ID )
	reply = &gameReply{ Game: newGameRow( game ) }
	return
}

// @route("GET /api/games/{game_id}", summary="Get a game",
//     tag="Games", errors=(404,),
//     description="One table: its seats, status and host.",
//     mcp="get_game", read_only=True,
// )
func ( handlers *Handlers ) getGame( c fiber.Ctx , in *gameIDPath ) ( reply *gameReply , err error ) {
	game , err := models.GetGame( handlers.store( c ) , in.GameID )
	if err != nil {
		err = gameRefusal( err )
		return
	}
	reply = &gameReply{ Game: newGameRow( game ) }
	return
}

// @route("POST /api/games/{game_id}/join", summary="Join a game",
//     tag="Games", errors=(404, 409),
//     description="Takes a free seat in a game that has not started.",
//     mcp="join_game",
// )
func ( handlers *Handlers ) joinGame( c fiber.Ctx , in *gameIDPath ) ( reply *gameReply , err error ) {
	user := security.UserFrom( c )
	game , err := models.JoinGame( handlers.store( c ) , in.GameID , user.ID , user.DisplayName )
	if err != nil {
		err = gameRefusal( err )
		return
	}
	handlers.audit( c , logs.KindAdmin , "game joined" , fiber.Map{ "game_id": game.ID } )
	handlers.gameChanged( c , game.ID )
	reply = &gameReply{ Game: newGameRow( game ) }
	return
}

type leaveGameReply struct {
	Ok      bool `json:"ok"`
	Deleted bool `json:"deleted" jsonschema_description:"True when you were the last player, which removes the game."`
}

// @route("POST /api/games/{game_id}/leave", summary="Leave a game",
//     tag="Games", errors=(404, 409),
//     description="Gives up your seat in a game that has not started. The last player leaving removes it.",
//     mcp="leave_game",
// )
func ( handlers *Handlers ) leaveGame( c fiber.Ctx , in *gameIDPath ) ( reply *leaveGameReply , err error ) {
	user := security.UserFrom( c )
	_ , deleted , err := models.LeaveGame( handlers.store( c ) , in.GameID , user.ID )
	if err != nil {
		err = gameRefusal( err )
		return
	}
	handlers.audit( c , logs.KindAdmin , "game left" , fiber.Map{ "game_id": in.GameID , "deleted": deleted } )
	handlers.gameChanged( c , in.GameID )
	reply = &leaveGameReply{ Ok: true , Deleted: deleted }
	return
}

// @route("POST /api/games/{game_id}/start", summary="Start a game",
//     tag="Games", errors=(400, 403, 404, 409),
//     description="The host deals a random board for the players seated now (2-6) with the options chosen when it was made. Seats close.",
//     mcp="start_game",
// )
func ( handlers *Handlers ) startGame( c fiber.Ctx , in *gameIDPath ) ( reply *gameReply , err error ) {
	user := security.UserFrom( c )
	game , err := models.StartGame( handlers.store( c ) , in.GameID , user.ID )
	if err != nil {
		err = gameRefusal( err )
		return
	}
	handlers.audit( c , logs.KindAdmin , "game started" , fiber.Map{ "game_id": game.ID , "players": len( game.Seats ) } )
	handlers.gameChanged( c , game.ID )
	handlers.kickBots( c , game )
	reply = &gameReply{ Game: newGameRow( game ) }
	return
}

type gameStateReply struct {
	Game gameRow     `json:"game"`
	View engine.View `json:"view" jsonschema_description:"The game as you may see it: the board, every player's public counts, your own hand and cards, the log, and under legal what you may do now (spots are indexes into board.vertices, board.edges and board.hexes). Resource counts are arrays in the order of resources."`
}

// @route("POST /api/games/{game_id}/end", summary="End a game",
//     tag="Games", errors=(403, 404, 409),
//     description="The host stops a game being played. It is kept as finished with no winner.",
//     mcp="end_game",
// )
func ( handlers *Handlers ) endGame( c fiber.Ctx , in *gameIDPath ) ( reply *gameReply , err error ) {
	user := security.UserFrom( c )
	game , err := models.EndGame( handlers.store( c ) , in.GameID , user.ID )
	if err != nil {
		err = gameRefusal( err )
		return
	}
	handlers.audit( c , logs.KindAdmin , "game ended" , fiber.Map{ "game_id": game.ID } )
	handlers.gameChanged( c , game.ID )
	reply = &gameReply{ Game: newGameRow( game ) }
	return
}

type deleteGameReply struct {
	Ok bool `json:"ok"`
}

// @route("POST /api/games/{game_id}/delete", summary="Delete a game",
//     tag="Games", errors=(403, 404),
//     description="The host, or an admin, removes a game and its chat for everyone, in any status. restore_game puts it back within 10 minutes.",
//     mcp="delete_game", destructive=True,
// )
func ( handlers *Handlers ) deleteGame( c fiber.Ctx , in *gameIDPath ) ( reply *deleteGameReply , err error ) {
	actor := security.ActorFrom( c )
	if err = models.DeleteGame( handlers.store( c ) , in.GameID , actor.User.ID , actor.IsAdmin() ); err != nil {
		err = gameRefusal( err )
		return
	}
	handlers.audit( c , logs.KindAdmin , "game deleted" , fiber.Map{ "game_id": in.GameID } )
	handlers.gameChanged( c , in.GameID )
	reply = &deleteGameReply{ Ok: true }
	return
}

// @route("POST /api/games/{game_id}/restore", summary="Undo deleting a game",
//     tag="Games", errors=(403, 404, 409),
//     description="Puts back a game deleted in the last 10 minutes, as it was, with its history and chat. "
//         "Whoever deleted it, or an admin, may restore it.",
//     mcp="restore_game",
// )
func ( handlers *Handlers ) restoreGame( c fiber.Ctx , in *gameIDPath ) ( reply *gameReply , err error ) {
	actor := security.ActorFrom( c )
	game , err := models.RestoreGame( handlers.store( c ) , in.GameID , actor.User.ID , actor.IsAdmin() )
	if err != nil {
		err = restoreRefusal( err )
		return
	}
	handlers.audit( c , logs.KindAdmin , "game restored" , fiber.Map{ "game_id": game.ID } )
	handlers.gameChanged( c , game.ID )
	reply = &gameReply{ Game: newGameRow( game ) }
	return
}

type renameGameRequest struct {
	gameIDPath
	Name string `json:"name" jsonschema:"minLength=1,maxLength=80" jsonschema_description:"The table's new name, 1-80 characters." error:"name must be 1-80 characters"`
}

// @route("POST /api/games/{game_id}/rename", summary="Rename a game",
//     tag="Games", errors=(400, 403, 404),
//     description="The host, or an admin, gives a table a new name.",
//     mcp="rename_game",
// )
func ( handlers *Handlers ) renameGame( c fiber.Ctx , in *renameGameRequest ) ( reply *gameReply , err error ) {
	actor := security.ActorFrom( c )
	game , err := models.RenameGame( handlers.store( c ) , in.GameID , actor.User.ID , actor.IsAdmin() , in.Name )
	if errors.Is( err , models.ErrBadGameName ) {
		err = refuse( fiber.StatusBadRequest , err.Error() )
		return
	}
	if err != nil {
		err = gameRefusal( err )
		return
	}
	handlers.audit( c , logs.KindAdmin , "game renamed" , fiber.Map{ "game_id": game.ID , "name": game.Name } )
	handlers.gameChanged( c , game.ID )
	reply = &gameReply{ Game: newGameRow( game ) }
	return
}

// @route("GET /api/games/{game_id}/state", summary="See a game being played",
//     tag="Games", errors=(404, 409),
//     description="Your view of a started game. A spectator sees everything public; a player also sees their own cards and legal moves.",
//     mcp="get_game_state", read_only=True,
// )
func ( handlers *Handlers ) gameState( c fiber.Ctx , in *gameIDPath ) ( reply *gameStateReply , err error ) {
	game , err := models.GetGame( handlers.store( c ) , in.GameID )
	if err != nil {
		err = gameRefusal( err )
		return
	}
	state , err := game.Engine()
	if err != nil {
		err = gameRefusal( err )
		return
	}
	user := security.UserFrom( c )
	view := state.ViewFor( state.SeatOf( user.ID ) )
	if security.ActorFrom( c ).Role == models.RoleViewer {
		// A viewer (a viewer account, or a view link to a player) sees the
		// seat's cards but has no moves: the table shows none to make. Bots
		// due a move are started by whoever looks next, but a viewer only
		// looks and never sets anything running.
		view.Legal = nil
	} else {
		handlers.kickBots( c , game )
	}
	reply = &gameStateReply{ Game: newGameRow( game ) , View: view }
	return
}

type gameActionRequest struct {
	gameIDPath
	Type      string     `json:"type" jsonschema:"enum=roll,enum=build_road,enum=build_settlement,enum=build_city,enum=buy_card,enum=play_card,enum=discard,enum=move_robber,enum=steal,enum=bank_trade,enum=offer_trade,enum=respond_trade,enum=accept_trade,enum=cancel_trade,enum=end_turn,enum=build_ship,enum=move_ship,enum=move_pirate,enum=choose,enum=place_harbor,enum=claim_work,enum=build_work" jsonschema_description:"The move. choose answers legal.choice, which play waits for: of kind gold, want is count cards from the bank. On sea maps also build_ship, move_ship (once a turn), move_pirate (in place of move_robber); place_harbor on the castaways map; claim_work and build_work (one level of your work) on the works map." error:"unknown move"`
	Vertex    int        `json:"vertex,omitempty" jsonschema:"minimum=0" jsonschema_description:"build_settlement, build_city: a board.vertices index."`
	Edge      int        `json:"edge,omitempty" jsonschema:"minimum=0" jsonschema_description:"build_road, build_ship, place_harbor: a board.edges index. move_ship: the edge the ship goes to."`
	Hex       int        `json:"hex,omitempty" jsonschema:"minimum=0" jsonschema_description:"move_robber, move_pirate: a board.hexes index."`
	Target    int        `json:"target,omitempty" jsonschema:"minimum=0" jsonschema_description:"steal: the seat to rob. accept_trade: the seat whose answer you take."`
	Card      string     `json:"card,omitempty" jsonschema:"enum=knight,enum=road_building,enum=year_of_plenty,enum=monopoly" jsonschema_description:"play_card: which card."`
	Resource  string     `json:"resource,omitempty" jsonschema:"enum=wood,enum=brick,enum=wool,enum=grain,enum=ore,enum=any" jsonschema_description:"play_card monopoly or year_of_plenty: a resource. place_harbor: which of your harbors, any for a 3:1."`
	Resource2 string     `json:"resource2,omitempty" jsonschema:"enum=wood,enum=brick,enum=wool,enum=grain,enum=ore" jsonschema_description:"play_card year_of_plenty: the second resource."`
	Give      engine.Res `json:"give,omitempty" jsonschema_description:"discard, bank_trade, offer_trade, respond_trade counter: cards given, five counts in resources order (wood, brick, wool, grain, ore); three more may follow, for paper, cloth and coin, and are 0 in a game without them. For a counter, what the offering player would give."`
	Want      engine.Res `json:"want,omitempty" jsonschema_description:"bank_trade, offer_trade, respond_trade counter, choose: cards wanted, same order. For a counter, what the offering player would get."`
	Answer    string     `json:"answer,omitempty" jsonschema:"enum=accept,enum=decline,enum=counter" jsonschema_description:"respond_trade: your answer to the open offer."`
	From      int        `json:"from,omitempty" jsonschema:"minimum=0" jsonschema_description:"move_ship: the board.edges index the ship leaves."`
	Take      string     `json:"take,omitempty" jsonschema:"enum=cloth" jsonschema_description:"steal with the pirate: cloth takes a cloth instead of a card."`
	Work      string     `json:"work,omitempty" jsonschema:"enum=rampart,enum=strait,enum=column,enum=stage,enum=keep,enum=beacon,enum=archive" jsonschema_description:"claim_work: an id from legal.works."`
	Choice    int        `json:"choice,omitempty" jsonschema:"minimum=0" jsonschema_description:"choose: the id of the choice answered, from legal.choice. Left out, your next one."`
}

// @route("POST /api/games/{game_id}/act", summary="Make a move",
//     tag="Games", errors=(400, 404, 409),
//     description="One move in a game you are playing. A move the rules do not allow now answers 409 with the reason. Replies with your new view.",
//     mcp="game_move",
// )
func ( handlers *Handlers ) gameAction( c fiber.Ctx , in *gameActionRequest ) ( reply *gameStateReply , err error ) {
	user := security.UserFrom( c )
	action := engine.Action{
		Type: in.Type , Vertex: in.Vertex , Edge: in.Edge , Hex: in.Hex , Target: in.Target , Card: in.Card ,
		Resource: in.Resource , Resource2: in.Resource2 , Give: in.Give , Want: in.Want , Answer: in.Answer ,
		From: in.From , Take: in.Take , Work: in.Work , Choice: in.Choice ,
	}
	game , state , err := models.PlayGame( handlers.store( c ) , in.GameID , user.ID , action )
	if err != nil {
		err = gameRefusal( err )
		return
	}
	if game.Status == models.GameFinished {
		handlers.audit( c , logs.KindAdmin , "game finished" , fiber.Map{ "game_id": game.ID , "winner": state.Winner } )
	}
	handlers.gameChanged( c , game.ID )
	handlers.kickBots( c , game )
	reply = &gameStateReply{ Game: newGameRow( game ) , View: state.ViewFor( state.SeatOf( user.ID ) ) }
	return
}

// streamGames nudges open pages when any table changes: event "game", data
// the game's id. The page then reads that game the usual way.
//
// @route("GET /api/games/stream", summary="Game changes as they happen",
//     tag="Games", access=SESSION_ONLY, reply_type="text/event-stream",
// )
func ( handlers *Handlers ) streamGames( c fiber.Ctx , in *apidoc.None ) ( err error ) {
	credential , cookie_err := handlers.Guard.DecryptCookie( c.Cookies( handlers.cfg().SessionCookieName() ) )
	scope := security.ScopeFrom( c )
	if cookie_err != nil || handlers.GameStreams == nil || scope == "" {
		err = refuse( fiber.StatusNotFound , "not found" )
		return
	}
	err = stream.Serve( c , handlers.GameStreams.For( scope ) , func() bool {
		return handlers.Guard.StillSignedInAs( credential )
	} )
	return
}
