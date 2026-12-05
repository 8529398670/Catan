package routes

import (
	errors "errors"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	apidoc "settlers/server/apidoc"
	db "settlers/server/db"
	logs "settlers/server/logs"
	models "settlers/server/models"
	security "settlers/server/security"
	stream "settlers/server/stream"
)

// The game tables: a lobby anyone signed in can open, join and leave, and a
// stream that tells open pages a table changed. The rules engine itself is
// browser-side state carried in Game.State; this file only seats people.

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
	CreatedAt  time.Time     `json:"created_at"`
	UpdatedAt  time.Time     `json:"updated_at"`
}

func ( gameRow ) APIName() ( name string ) { name = "Game"; return }

func newGameRow( game *models.Game ) ( row gameRow ) {
	row = gameRow{
		ID: game.ID , Name: game.Name , HostID: game.HostID , MaxPlayers: game.MaxPlayers ,
		Status: game.Status , Seats: game.Seats , CreatedAt: game.CreatedAt , UpdatedAt: game.UpdatedAt ,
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
	case errors.Is( err , models.ErrNotInGame ):
		result = refuse( fiber.StatusBadRequest , err.Error() )
	default:
		result = err
	}
	return
}

// gameChanged tells every open games page to look again.
func ( handlers *Handlers ) gameChanged( game_id string ) {
	if handlers.GameStream != nil { handlers.GameStream.Publish( "game" , game_id ) }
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
	games , err := models.ListGames( handlers.Store )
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
	game , err := models.CreateGame( handlers.Store , in.Name , max_players , user.ID , user.DisplayName )
	if errors.Is( err , models.ErrBadGameName ) {
		err = refuse( fiber.StatusBadRequest , err.Error() )
		return
	}
	if err != nil { return }
	handlers.audit( c , logs.KindAdmin , "game created" , fiber.Map{ "game_id": game.ID , "name": game.Name } )
	handlers.gameChanged( game.ID )
	reply = &gameReply{ Game: newGameRow( game ) }
	return
}

// @route("GET /api/games/{game_id}", summary="Get a game",
//     tag="Games", errors=(404,),
//     description="One table: its seats, status and host.",
//     mcp="get_game", read_only=True,
// )
func ( handlers *Handlers ) getGame( c fiber.Ctx , in *gameIDPath ) ( reply *gameReply , err error ) {
	game , err := models.GetGame( handlers.Store , in.GameID )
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
	game , err := models.JoinGame( handlers.Store , in.GameID , user.ID , user.DisplayName )
	if err != nil {
		err = gameRefusal( err )
		return
	}
	handlers.audit( c , logs.KindAdmin , "game joined" , fiber.Map{ "game_id": game.ID } )
	handlers.gameChanged( game.ID )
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
	_ , deleted , err := models.LeaveGame( handlers.Store , in.GameID , user.ID )
	if err != nil {
		err = gameRefusal( err )
		return
	}
	handlers.audit( c , logs.KindAdmin , "game left" , fiber.Map{ "game_id": in.GameID , "deleted": deleted } )
	handlers.gameChanged( in.GameID )
	reply = &leaveGameReply{ Ok: true , Deleted: deleted }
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
	if cookie_err != nil || handlers.GameStream == nil {
		err = refuse( fiber.StatusNotFound , "not found" )
		return
	}
	err = stream.Serve( c , handlers.GameStream , func() bool {
		return handlers.Guard.StillSignedIn( credential )
	} )
	return
}
