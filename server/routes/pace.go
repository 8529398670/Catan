package routes

import (
	errors "errors"

	fiber "github.com/gofiber/fiber/v3"

	logs "settlers/server/logs"
	models "settlers/server/models"
	security "settlers/server/security"
)

// A person's own options at a table: autoplay, and how fast computer moves
// are shown (models/pace.go). The account's pace is the default for every
// table.

type setPaceRequest struct {
	PaceMs int `json:"pace_ms" jsonschema:"enum=0,enum=2500,enum=4000,enum=6000,enum=9000" jsonschema_description:"How long each computer move is shown, in milliseconds: 0 instant, 2500 fast, 4000 normal, 6000 slow, 9000 very slow." error:"pace_ms must be 0, 2500, 4000, 6000 or 9000"`
}

type setPaceReply struct {
	Ok     bool `json:"ok"`
	PaceMs int  `json:"pace_ms"`
}

// @route("POST /api/account/pace", summary="Set how fast computer moves are shown",
//     tag="Account", errors=(400,),
//     description="Your pace for every table: how long each move by a bot, or by a seat on autoplay, is shown before the next. "
//         "A table where you chose another pace (POST /api/games/{game_id}/seat) keeps it. The bots wait for the slowest pace among the people seated.",
//     mcp="set_play_pace",
// )
func ( handlers *Handlers ) setMyPace( c fiber.Ctx , in *setPaceRequest ) ( reply *setPaceReply , err error ) {
	user := security.UserFrom( c )
	if err = models.SetAccountPace( handlers.store( c ) , user.ID , in.PaceMs ); err != nil {
		if errors.Is( err , models.ErrBadPace ) { err = refuse( fiber.StatusBadRequest , err.Error() ) }
		return
	}
	reply = &setPaceReply{ Ok: true , PaceMs: in.PaceMs }
	return
}

type setTradeWindowRequest struct {
	StaysOpen bool `json:"stays_open" jsonschema_description:"true keeps the trade window open after a trade goes through, ready for the next one; false closes it (the default)." error:"stays_open must be true or false"`
}

type setTradeWindowReply struct {
	Ok        bool `json:"ok"`
	StaysOpen bool `json:"stays_open"`
}

// @route("POST /api/account/trade-window", summary="Keep the trade window open after a trade",
//     tag="Account", errors=(400,),
//     description="On a wide screen the trade window stays open while an offer is out. This chooses whether it also stays open once a trade goes through. Applies at every table.",
//     mcp="set_trade_window",
// )
func ( handlers *Handlers ) setMyTradeWindow( c fiber.Ctx , in *setTradeWindowRequest ) ( reply *setTradeWindowReply , err error ) {
	user := security.UserFrom( c )
	if err = models.SetTradeStaysOpen( handlers.store( c ) , user.ID , in.StaysOpen ); err != nil { return }
	reply = &setTradeWindowReply{ Ok: true , StaysOpen: in.StaysOpen }
	return
}

type seatOptionsRequest struct {
	gameIDPath
	Autoplay  *bool `json:"autoplay,omitempty" jsonschema_description:"true has the strongest bot play your seat for you until you turn it off; your hand stays yours to see. Only in a game being played." error:"autoplay must be true or false"`
	PaceMs    *int  `json:"pace_ms,omitempty" jsonschema:"enum=0,enum=2500,enum=4000,enum=6000,enum=9000" jsonschema_description:"This table's pace for you, in milliseconds (see POST /api/account/pace)." error:"pace_ms must be 0, 2500, 4000, 6000 or 9000"`
	ClearPace bool  `json:"clear_pace,omitempty" jsonschema_description:"true goes back to your account's pace at this table."`
}

// @route("POST /api/games/{game_id}/seat", summary="Your options at a table",
//     tag="Games", errors=(400, 404, 409),
//     description="Turn autoplay on or off for your own seat, and choose how fast computer moves are shown at this table. "
//         "Autoplay is a move of its own in the log. Replies with your new view.",
//     mcp="set_seat_options",
// )
func ( handlers *Handlers ) setSeatOptions( c fiber.Ctx , in *seatOptionsRequest ) ( reply *gameStateReply , err error ) {
	user := security.UserFrom( c )
	game , err := models.SeatOptions( handlers.store( c ) , in.GameID , user.ID , in.Autoplay , in.PaceMs , in.ClearPace )
	if err != nil {
		if errors.Is( err , models.ErrBadPace ) {
			err = refuse( fiber.StatusBadRequest , err.Error() )
		} else {
			err = gameRefusal( err )
		}
		return
	}
	if in.Autoplay != nil {
		handlers.audit( c , logs.KindAdmin , "autoplay changed" , fiber.Map{ "game_id": game.ID , "on": *in.Autoplay } )
		handlers.gameChanged( c , game.ID )
	}
	handlers.kickBots( c , game )
	reply = &gameStateReply{ Game: newGameRow( game ) }
	if state , state_err := game.Engine(); state_err == nil {
		reply.View = state.ViewFor( state.SeatOf( user.ID ) )
	}
	return
}
