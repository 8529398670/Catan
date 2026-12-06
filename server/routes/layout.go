package routes

import (
	json "encoding/json"

	fiber "github.com/gofiber/fiber/v3"

	models "settlers/server/models"
	security "settlers/server/security"
)

type setMyLayoutRequest struct {
	Layout map[string]any `json:"layout" jsonschema:"nullable" jsonschema_description:"Your table layout: one JSON object of at most 64 KB. The browser (static/js/layout.js) writes and cleans it: v, preset, zones (left, right, bottom, board, bar_left, bar_center, bar_right, hidden, each with panels and, for the first three, mode tabs|stack and a width or height), autohide, side_hidden, resizable (zone edges draggable outside customizing), and saved (named layouts, each {id, name, layout}). null puts the default arrangement back."`
}

type setMyLayoutReply struct {
	Ok     bool           `json:"ok"`
	Layout map[string]any `json:"layout" jsonschema:"nullable" jsonschema_description:"What is saved now; null for the default arrangement."`
}

// myGameLayout is what /api/me says about the table layout: the saved object,
// or nil. A row that does not parse reads as none.
func myGameLayout( user *models.User ) ( layout map[string]any ) {
	if len( user.GameLayout ) == 0 { return }
	if json.Unmarshal( user.GameLayout , &layout ) != nil { layout = nil }
	return
}

// setMyLayout replaces the caller's table layout, from the Options tab at a
// game table or the Table layout screen. The whole object is sent each time.
//
// @route("POST /api/account/layout", summary="Save your table layout",
//     tag="Account",
//     description="Replace where your panels (players, chat, log, options) and pieces (status, dice, trade, roll, hand, ...) sit on the "
//         "game screen: one JSON object of at most 64 KB. null puts the default arrangement back.",
//     mcp_note="whoami shows the current layout.",
//     mcp="set_game_layout",
// )
func ( handlers *Handlers ) setMyLayout( c fiber.Ctx , in *setMyLayoutRequest ) ( reply *setMyLayoutReply , err error ) {
	var raw json.RawMessage
	if in.Layout != nil {
		var marshal_err error
		if raw , marshal_err = json.Marshal( in.Layout ); marshal_err != nil {
			err = refuse( fiber.StatusBadRequest , marshal_err.Error() )
			return
		}
	}
	if invalid := models.ValidGameLayout( raw ); invalid != nil {
		err = refuse( fiber.StatusBadRequest , invalid.Error() )
		return
	}
	user := security.UserFrom( c )
	if err = models.SetGameLayout( handlers.Store , user.ID , raw ); err != nil { return }
	reply = &setMyLayoutReply{ Ok: true , Layout: in.Layout }
	return
}
