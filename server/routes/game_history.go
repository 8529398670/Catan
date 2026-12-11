package routes

import (
	errors "errors"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	engine "settlers/server/engine"
	logs "settlers/server/logs"
	models "settlers/server/models"
	security "settlers/server/security"
)

// A game's history: every version its state has been, written as each move
// is made (models/history.go). Anyone who may see a game may step back
// through it, each seat seeing only what it could see at the time; an admin
// may make an earlier version the current one.

type historyStepRow struct {
	Version int               `json:"version" jsonschema_description:"The state version this step made."`
	At      time.Time         `json:"at"`
	Log     []engine.LogEntry `json:"log" jsonschema_description:"The log entries the step added, as you may see them."`
}

type gameHistoryReply struct {
	Steps []historyStepRow `json:"steps" jsonschema_description:"Every recorded version, oldest first. A game started before history was kept has none."`
}

// @route("GET /api/games/{game_id}/history", summary="List a game's moves",
//     tag="Games", errors=(404,),
//     description="Every version the game's state has been, oldest first, with the log entries each one added. "
//         "Read one with GET /api/games/{game_id}/history/{version}.",
//     mcp="get_game_history", read_only=True,
// )
func ( handlers *Handlers ) gameHistory( c fiber.Ctx , in *gameIDPath ) ( reply *gameHistoryReply , err error ) {
	game , err := models.GetGame( handlers.store( c ) , in.GameID )
	if err != nil {
		err = gameRefusal( err )
		return
	}
	steps , err := models.GameHistory( handlers.store( c ) , game.ID )
	if err != nil { return }
	seat := game.SeatOf( security.UserFrom( c ).ID )
	reply = &gameHistoryReply{ Steps: make( []historyStepRow , 0 , len( steps ) ) }
	for _ , step := range steps {
		reply.Steps = append( reply.Steps , historyStepRow{ Version: step.Version , At: step.At , Log: engine.LogFor( step.Log , seat ) } )
	}
	return
}

type gameVersionPath struct {
	gameIDPath
	Version int `json:"version" path:"version" jsonschema:"minimum=0" jsonschema_description:"A version from GET /api/games/{game_id}/history."`
}

// @route("GET /api/games/{game_id}/history/{version}", summary="See a game as it was",
//     tag="Games", errors=(404,),
//     description="Your view of the game at an earlier version, the same shape as GET /api/games/{game_id}/state. "
//         "legal is what the seat could do then; nothing here can be played.",
//     mcp="get_game_version", read_only=True,
// )
func ( handlers *Handlers ) gameVersion( c fiber.Ctx , in *gameVersionPath ) ( reply *gameStateReply , err error ) {
	game , err := models.GetGame( handlers.store( c ) , in.GameID )
	if err != nil {
		err = gameRefusal( err )
		return
	}
	state , err := models.GameSnapshot( handlers.store( c ) , game.ID , in.Version )
	if err != nil {
		err = historyRefusal( err )
		return
	}
	reply = &gameStateReply{ Game: newGameRow( game ) , View: state.ViewFor( state.SeatOf( security.UserFrom( c ).ID ) ) }
	return
}

type rollbackGameRequest struct {
	gameIDPath
	Version int `json:"version" jsonschema:"minimum=0" jsonschema_description:"The version to go back to, from GET /api/games/{game_id}/history." error:"version must be 0 or more"`
}

// @route("POST /api/admin/games/{game_id}/rollback", summary="Rewind a game",
//     tag="Admin", role=ADMIN, errors=(404, 409),
//     description="Make an earlier version of a game its current state. The rewind is recorded as one more "
//         "version, with a log entry naming who did it, so it can itself be rewound. A finished game "
//         "rewound to before its end is being played again.",
//     mcp="admin_rollback_game",
// )
func ( handlers *Handlers ) rollbackGame( c fiber.Ctx , in *rollbackGameRequest ) ( reply *gameStateReply , err error ) {
	user := security.UserFrom( c )
	game , err := models.RollbackGame( handlers.store( c ) , in.GameID , in.Version , user.DisplayName )
	if err != nil {
		err = historyRefusal( err )
		return
	}
	handlers.audit( c , logs.KindAdmin , "game rolled back" , fiber.Map{ "game_id": game.ID , "version": in.Version } )
	handlers.gameChanged( c , game.ID )
	handlers.kickBots( c , game )
	state , err := game.Engine()
	if err != nil { return }
	reply = &gameStateReply{ Game: newGameRow( game ) , View: state.ViewFor( state.SeatOf( user.ID ) ) }
	return
}

func historyRefusal( err error ) ( result error ) {
	if errors.Is( err , models.ErrNoSuchVersion ) {
		result = refuse( fiber.StatusNotFound , err.Error() )
		return
	}
	result = gameRefusal( err )
	return
}
