package routes

import (
	errors "errors"
	time "time"

	fiber "github.com/gofiber/fiber/v3"

	logs "settlers/server/logs"
	models "settlers/server/models"
	security "settlers/server/security"
)

// Take-backs: undo and redo of a game's latest move (models/takeback.go).
// The host and admins make them at once, and so does a person playing alone
// against bots; other players as the game's takebacks option says: never,
// by asking the host, or freely.

type takebackRequestRow struct {
	Seat   int       `json:"seat" jsonschema_description:"The seat that asked."`
	UserID uint64    `json:"user_id"`
	Name   string    `json:"name"`
	Kind   string    `json:"kind" jsonschema:"enum=undo,enum=redo"`
	At     time.Time `json:"at"`
}

type takebackRow struct {
	CanUndo    bool                `json:"can_undo" jsonschema_description:"There is a move to take back."`
	CanRedo    bool                `json:"can_redo" jsonschema_description:"A move was taken back and can be put back: any new move clears it."`
	Held       bool                `json:"held" jsonschema_description:"The bots wait after a take-back until a person moves or someone resumes them."`
	BotWaiting bool                `json:"bot_waiting" jsonschema_description:"A bot would move now but for held: POST /api/games/{game_id}/resume lets it."`
	Request    *takebackRequestRow `json:"request,omitempty" jsonschema_description:"A take-back waiting for the host to allow or refuse it."`
}

func newTakebackRow( game *models.Game ) ( row *takebackRow ) {
	row = &takebackRow{ CanUndo: game.CanUndo() , CanRedo: game.CanRedo() , Held: game.BotsHeld() , BotWaiting: game.BotWaiting() }
	if game.Undo != nil && game.Undo.Request != nil {
		request := game.Undo.Request
		row.Request = &takebackRequestRow{ Seat: request.Seat , UserID: request.UserID , Name: request.Name , Kind: request.Kind , At: request.At }
	}
	return
}

type takebackReply struct {
	Game      gameRow `json:"game"`
	Requested bool    `json:"requested" jsonschema_description:"true when the take-back waits for the host, who has been asked; false when it was made."`
}

// @route("POST /api/games/{game_id}/undo", summary="Take back the latest move",
//     tag="Games", errors=(400, 403, 404, 409),
//     description="Put the game back to before its latest move, whoever made it. The host, an admin, and a person "
//         "playing alone against bots may always; other players as the game's takebacks option says: free does it, "
//         "request asks the host (requested is then true), off refuses. Bots wait afterwards until a person moves "
//         "or POST /api/games/{game_id}/resume.",
//     mcp="game_undo",
// )
func ( handlers *Handlers ) undoMove( c fiber.Ctx , in *gameIDPath ) ( reply *takebackReply , err error ) {
	reply , err = handlers.takeBack( c , in.GameID , models.TakebackUndo )
	return
}

// @route("POST /api/games/{game_id}/redo", summary="Put back a move taken back",
//     tag="Games", errors=(400, 403, 404, 409),
//     description="Make again the move the latest undo took back, exactly as it was. Who may is as for undo. "
//         "Any new move in between clears what can be redone.",
//     mcp="game_redo",
// )
func ( handlers *Handlers ) redoMove( c fiber.Ctx , in *gameIDPath ) ( reply *takebackReply , err error ) {
	reply , err = handlers.takeBack( c , in.GameID , models.TakebackRedo )
	return
}

func ( handlers *Handlers ) takeBack( c fiber.Ctx , game_id string , kind string ) ( reply *takebackReply , err error ) {
	at , err := handlers.tableOf( c , game_id )
	if err != nil { return }
	game , requested , err := models.TakeBack( at.store , game_id , at.me , security.UserFrom( c ).DisplayName , at.admin , kind )
	if err != nil {
		err = takebackRefusal( err )
		return
	}
	what := "game " + kind
	if requested { what = "game " + kind + " asked" }
	handlers.audit( c , logs.KindAdmin , what , fiber.Map{ "game_id": game.ID } )
	handlers.gameChangedIn( at.scope , game.ID )
	reply = &takebackReply{ Game: at.row( game ) , Requested: requested }
	return
}

type answerTakebackRequest struct {
	gameIDPath
	Allow bool `json:"allow" jsonschema_description:"true makes the take-back; false refuses it. The player who asked may refuse their own, to withdraw it."`
}

// @route("POST /api/games/{game_id}/takeback/answer", summary="Allow or refuse a take-back",
//     tag="Games", errors=(403, 404, 409),
//     description="The host's answer to the take-back a player asked for (takeback.request on the game).",
//     mcp="answer_takeback",
// )
func ( handlers *Handlers ) answerTakeback( c fiber.Ctx , in *answerTakebackRequest ) ( reply *gameReply , err error ) {
	at , err := handlers.tableOf( c , in.GameID )
	if err != nil { return }
	game , err := models.AnswerTakeback( at.store , in.GameID , at.me , at.admin , in.Allow )
	if err != nil {
		err = takebackRefusal( err )
		return
	}
	handlers.audit( c , logs.KindAdmin , "game take-back answered" , fiber.Map{ "game_id": game.ID , "allow": in.Allow } )
	handlers.gameChangedIn( at.scope , game.ID )
	reply = &gameReply{ Game: at.row( game ) }
	return
}

// @route("POST /api/games/{game_id}/resume", summary="Let the bots go on",
//     tag="Games", errors=(400, 404),
//     description="After a take-back the bots wait, so they do not make the move again at once. This lets them play. It also starts bots again that have stopped for any other reason.",
//     mcp="resume_bots",
// )
func ( handlers *Handlers ) resumeBots( c fiber.Ctx , in *gameIDPath ) ( reply *gameReply , err error ) {
	at , err := handlers.tableOf( c , in.GameID )
	if err != nil { return }
	game , err := models.ResumeBots( at.store , in.GameID , at.me , at.admin )
	if err != nil {
		err = takebackRefusal( err )
		return
	}
	handlers.gameChangedIn( at.scope , game.ID )
	// Bots that stand still without being held have lost their runner.
	handlers.bots.drop( at.scope , game.ID )
	handlers.kickBotsIn( at.scope , game )
	reply = &gameReply{ Game: at.row( game ) }
	return
}

type setTakebacksRequest struct {
	gameIDPath
	Takebacks string `json:"takebacks" jsonschema:"enum=off,enum=request,enum=free" jsonschema_description:"What players other than the host may do: off, never; request, ask the host each time; free, undo and redo as they like." error:"takebacks must be off, request or free"`
}

// @route("POST /api/games/{game_id}/takebacks", summary="Choose who may take back moves",
//     tag="Games", errors=(400, 403, 404),
//     description="The host sets what players other than the host may do about take-backs. "
//         "A person playing alone against bots may always.",
//     mcp="set_takebacks",
// )
func ( handlers *Handlers ) setTakebacks( c fiber.Ctx , in *setTakebacksRequest ) ( reply *gameReply , err error ) {
	at , err := handlers.tableOf( c , in.GameID )
	if err != nil { return }
	game , err := models.SetTakebacks( at.store , in.GameID , at.me , at.admin , in.Takebacks )
	if err != nil {
		err = takebackRefusal( err )
		return
	}
	handlers.audit( c , logs.KindAdmin , "game take-backs set" , fiber.Map{ "game_id": game.ID , "takebacks": in.Takebacks } )
	handlers.gameChangedIn( at.scope , game.ID )
	reply = &gameReply{ Game: at.row( game ) }
	return
}

func takebackRefusal( err error ) ( result error ) {
	switch {
	case errors.Is( err , models.ErrBadTakebackMode ) , errors.Is( err , models.ErrBadTakebackKind ):
		result = refuse( fiber.StatusBadRequest , err.Error() )
	case errors.Is( err , models.ErrTakebacksOff ) , errors.Is( err , models.ErrNotHostTakeback ):
		result = refuse( fiber.StatusForbidden , err.Error() )
	case errors.Is( err , models.ErrNothingToUndo ) , errors.Is( err , models.ErrNothingToRedo ) ,
		errors.Is( err , models.ErrTakebackPending ) , errors.Is( err , models.ErrNoTakeback ) ,
		errors.Is( err , models.ErrTakebackMoved ):
		result = refuse( fiber.StatusConflict , err.Error() )
	default:
		result = historyRefusal( err )
	}
	return
}
