package routes

import (
	json "encoding/json"
	errors "errors"

	fiber "github.com/gofiber/fiber/v3"

	models "settlers/server/models"
	security "settlers/server/security"
)

type setMyLayoutRequest struct {
	Layout map[string]any `json:"layout" jsonschema:"nullable" jsonschema_description:"Your table layout: one JSON object of at most 64 KB. The browser (static/js/layout.js) writes and cleans it: v, preset, zones (left, right, bottom, the board slots board_top_left, board_top_center, board_top_right, board_left, board_left_2, board_left_foot, board_right, board_bottom_left, board_bottom and board_bottom_right, bar_left, bar_center, bar_right, hidden, each with panels (players, chat, log and options may also float in a board slot) and, for the first three, mode tabs|stack and a width or height), autohide, side_hidden, resizable (zone edges draggable outside customizing), and saved (named layouts, each {id, name, layout}). null puts the default arrangement back."`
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
	if err = models.SetGameLayout( handlers.store( c ) , user.ID , raw ); err != nil { return }
	reply = &setMyLayoutReply{ Ok: true , Layout: in.Layout }
	return
}

type shareLayoutRequest struct {
	Name   string         `json:"name" jsonschema_description:"What the layout is called; at most 60 characters."`
	Layout map[string]any `json:"layout" jsonschema_description:"The layout to share: one JSON object of at most 64 KB, the core of a table layout (v, preset, zones, autohide, side_hidden). The browser cleans it when it is opened."`
}

type sharedLayoutReply struct {
	ID     string         `json:"id" jsonschema_description:"The layout's share id. The link is /table-layout#share=<id>."`
	Name   string         `json:"name"`
	Layout map[string]any `json:"layout"`
}

type sharedLayoutIDPath struct {
	LayoutID string `json:"layout_id" path:"layout_id" jsonschema_description:"A shared layout's id, from a share link."`
}

// shareLayout saves one layout under a random id for a short share link.
//
// @route("POST /api/layouts/shared", summary="Share a table layout",
//     tag="Account",
//     description="Saves a table layout under a short random id, so it can be shared as /table-layout#share=<id>. "
//         "Sharing the same name and layout again returns the same id. Each account keeps its 100 newest.",
//     mcp="share_game_layout",
// )
func ( handlers *Handlers ) shareLayout( c fiber.Ctx , in *shareLayoutRequest ) ( reply *sharedLayoutReply , err error ) {
	if in.Layout == nil {
		err = refuse( fiber.StatusBadRequest , "the layout must be a JSON object" )
		return
	}
	raw , marshal_err := json.Marshal( in.Layout )
	if marshal_err != nil {
		err = refuse( fiber.StatusBadRequest , marshal_err.Error() )
		return
	}
	if invalid := models.ValidGameLayout( raw ); invalid != nil {
		err = refuse( fiber.StatusBadRequest , invalid.Error() )
		return
	}
	user := security.UserFrom( c )
	shared , err := models.SaveSharedLayout( handlers.store( c ) , user.ID , in.Name , raw )
	if err != nil { return }
	reply = &sharedLayoutReply{ ID: shared.ID , Name: shared.Name , Layout: in.Layout }
	return
}

// getSharedLayout reads a layout someone shared.
//
// @route("GET /api/layouts/shared/{layout_id}", summary="Open a shared table layout",
//     tag="Account", errors=(404,),
//     description="The name and layout saved under a share id, for anyone signed in who has the link.",
//     mcp="get_shared_game_layout", read_only=True,
// )
func ( handlers *Handlers ) getSharedLayout( c fiber.Ctx , in *sharedLayoutIDPath ) ( reply *sharedLayoutReply , err error ) {
	shared , err := models.GetSharedLayout( handlers.store( c ) , in.LayoutID )
	if errors.Is( err , models.ErrSharedLayoutNotFound ) {
		err = refuse( fiber.StatusNotFound , err.Error() )
		return
	}
	if err != nil { return }
	reply = &sharedLayoutReply{ ID: shared.ID , Name: shared.Name }
	if json.Unmarshal( shared.Layout , &reply.Layout ) != nil {
		err = refuse( fiber.StatusNotFound , models.ErrSharedLayoutNotFound.Error() )
		reply = nil
	}
	return
}
