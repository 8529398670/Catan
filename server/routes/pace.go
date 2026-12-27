package routes

import (
	errors "errors"

	fiber "github.com/gofiber/fiber/v3"

	logs "settlers/server/logs"
	models "settlers/server/models"
	narrator "settlers/server/narrator"
	security "settlers/server/security"
)

// A person's own options at a table: autoplay, and how fast computer moves
// are shown (models/pace.go). The account's pace is the default for every
// table.

type setPaceRequest struct {
	PaceMs int `json:"pace_ms" jsonschema:"enum=0,enum=300,enum=800,enum=1500,enum=2500" jsonschema_description:"How long each computer move is shown, in milliseconds: 0 instant, 300 fast, 800 normal, 1500 slow, 2500 very slow." error:"pace_ms must be 0, 300, 800, 1500 or 2500"`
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

type setBotOffersRequest struct {
	PossibleOnly bool `json:"possible_only" jsonschema_description:"true has bots offer you only trades you have the cards for (the default); false has them ask you either way." error:"possible_only must be true or false"`
}

type setBotOffersReply struct {
	Ok           bool `json:"ok"`
	PossibleOnly bool `json:"possible_only"`
}

// @route("POST /api/account/bot-offers", summary="Choose which trades bots offer you",
//     tag="Account", errors=(400,),
//     description="By default a bot's offer passes you over when you do not have the cards it wants: it counts as declined and you are not asked. "
//         "Turn that off to be asked either way, for example to make counter-offers. Applies at every table, from the next offer on.",
//     mcp="set_bot_offers",
// )
func ( handlers *Handlers ) setMyBotOffers( c fiber.Ctx , in *setBotOffersRequest ) ( reply *setBotOffersReply , err error ) {
	user := security.UserFrom( c )
	if err = models.SetAnyBotOffers( handlers.store( c ) , user.ID , !in.PossibleOnly ); err != nil { return }
	reply = &setBotOffersReply{ Ok: true , PossibleOnly: in.PossibleOnly }
	return
}

type setOpenToTradesRequest struct {
	Open bool `json:"open" jsonschema_description:"false declines every trade offer for you, without asking; true asks you again (the default)." error:"open must be true or false"`
}

// openOffer is an offer a person may still answer, or change their answer to.
type openOffer struct {
	GameID     string `json:"game_id"`
	Name       string `json:"name" jsonschema_description:"The game's name."`
	Offer      string `json:"offer" jsonschema_description:"The offer in words."`
	YourAnswer string `json:"your_answer,omitempty" jsonschema_description:"What you have said to it, or what was said for you."`
}

func ( openOffer ) APIName() ( name string ) { name = "OpenOffer"; return }

type setOpenToTradesReply struct {
	Ok     bool        `json:"ok"`
	Open   bool        `json:"open"`
	Offers []openOffer `json:"offers" jsonschema_description:"The offers open to you now, at any table: answer them with respond_trade while they last."`
}

// @route("POST /api/account/open-to-trades", summary="Choose whether you are open to trades",
//     tag="Account", errors=(400,),
//     description="While you are not open to trades, every offer from a person or a bot is declined for you at once: you are not asked and the game does not wait. "
//         "You may still change that answer while the offer is open, make offers of your own and trade with the bank. The others see that you are not open to trades. "
//         "Applies at every table at once: an offer waiting for your answer is declined, and opening up again shows you an offer that is still open.",
//     mcp="set_open_to_trades",
// )
func ( handlers *Handlers ) setMyOpenToTrades( c fiber.Ctx , in *setOpenToTradesRequest ) ( reply *setOpenToTradesReply , err error ) {
	user := security.UserFrom( c )
	if err = models.SetClosedToTrades( handlers.store( c ) , user.ID , !in.Open ); err != nil { return }
	reply = &setOpenToTradesReply{ Ok: true , Open: in.Open , Offers: []openOffer{} }
	for _ , at := range handlers.everywhere( c ) {
		games , changed , close_err := models.CloseSeats( at.store , at.me , !in.Open )
		for _ , game := range games {
			if changed[ game.ID ] { handlers.gameChangedIn( at.scope , game.ID ) }
			state , state_err := game.Engine()
			// Only a table with an offer out can go on for this.
			if state_err != nil || state.Trade == nil { continue }
			if changed[ game.ID ] { handlers.kickBotsIn( at.scope , game ) }
			view := at.view( state )
			if view.Legal == nil || !view.Legal.CanRespond { continue }
			talk := narrator.New( &view , handlers.words )
			reply.Offers = append( reply.Offers , openOffer{ GameID: game.ID , Name: game.Name , Offer: talk.Offer() , YourAnswer: talk.MyAnswer() } )
		}
		if close_err != nil {
			err = close_err
			return
		}
	}
	return
}

type seatOptionsRequest struct {
	gameIDPath
	Autoplay  *bool `json:"autoplay,omitempty" jsonschema_description:"true has the strongest bot play your seat for you until you turn it off; your hand stays yours to see. Only in a game being played." error:"autoplay must be true or false"`
	PaceMs    *int  `json:"pace_ms,omitempty" jsonschema:"enum=0,enum=300,enum=800,enum=1500,enum=2500" jsonschema_description:"This table's pace for you, in milliseconds (see POST /api/account/pace)." error:"pace_ms must be 0, 300, 800, 1500 or 2500"`
	ClearPace bool  `json:"clear_pace,omitempty" jsonschema_description:"true goes back to your account's pace at this table."`
}

type seatOptionsReply struct {
	Ok       bool   `json:"ok"`
	GameID   string `json:"game_id"`
	Version  int    `json:"version" jsonschema_description:"The game's version now."`
	Autoplay bool   `json:"autoplay" jsonschema_description:"Whether a bot plays your seat."`
	PaceMs   *int   `json:"pace_ms" jsonschema:"nullable" jsonschema_description:"This table's pace for you. null: your account's."`
}

// @route("POST /api/games/{game_id}/seat", summary="Your options at a table",
//     tag="Games", errors=(400, 404, 409),
//     description="Turn autoplay on or off for your own seat, and choose how fast computer moves are shown at this table. "
//         "Autoplay is a setting, not a move: it is in the log, and an undo leaves it as it is. Replies with your options as they are now.",
//     mcp="set_seat_options",
// )
func ( handlers *Handlers ) setSeatOptions( c fiber.Ctx , in *seatOptionsRequest ) ( reply *seatOptionsReply , err error ) {
	at , err := handlers.tableOf( c , in.GameID )
	if err != nil { return }
	game , err := models.SeatOptions( at.store , in.GameID , at.me , in.Autoplay , in.PaceMs , in.ClearPace )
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
		handlers.gameChangedIn( at.scope , game.ID )
	}
	handlers.kickBotsIn( at.scope , game )
	seat := game.SeatOf( at.me )
	reply = &seatOptionsReply{ Ok: true , GameID: game.ID , PaceMs: game.Seats[ seat ].PaceMs }
	if state , state_err := game.Engine(); state_err == nil { reply.Version , reply.Autoplay = state.Version , state.Players[ seat ].Auto }
	return
}
