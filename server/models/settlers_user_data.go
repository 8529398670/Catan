package models

import (
	json "encoding/json"

	db "settlers/server/db"
	encryption "settlers/server/encryption"
)

// Settlers' own parts of an account for the admin copy and mirrors
// (user_data.go, mirror.go).
//
// What belongs to one person here is how they look (their avatar) and how
// they like the table laid out. Both are settings, so they are copied only to
// an account that has none of its own, and not mirrored, like themes and
// shortcuts. Everything a game holds is shared by its players: copying it
// would put a second, fake player into other people's games.
//
// A move to another instance (transfer.go) carries the same two, by the same
// rule as a copy: they go only to an account that has none of its own. Both
// belong to the account alone, so the delete after a move removes them.
// Games and chat stay behind: the plain delete already leaves a person's
// seats and messages in the games and conversations they belong to, shown by
// the missing account's name, and a moved delete does the same. Shared
// layouts stay too: they are links other people hold, so they must keep
// working at the source, and a copy would get ids nobody has.
//
// Never registered: the sign-in PIN, password, two-factor secrets and
// recovery codes on the user record, which are credentials.
func init() {
	RegisterUserData( UserData{ Name: "avatar" , Copy: copyAvatar , NotMirrored: settingsNotMirrored , Export: exportAvatar , Import: importAvatar , Left: leftAvatar } )
	RegisterUserData( UserData{ Name: "table_layout" , Copy: copyTableLayout , NotMirrored: settingsNotMirrored , Export: exportTableLayout , Import: importTableLayout , Left: leftTableLayout } )
	RegisterUserDataNotCopied( "games" , "shared with the other players at the table, with its moves and history: join the copy to a game instead" )
	RegisterUserDataNotCopied( "chat" , "messages belong to conversations shared with other people, and how far someone has read is theirs alone" )
	RegisterUserDataNotCopied( "shared_layouts" , "table layouts shared by link with everyone: whoever has the link can load one" )
}

// copyAvatar gives to from's avatar, and its picture when it is one, only
// when to has none of its own.
func copyAvatar( tx *db.Tx , from *User , to *User , ids *IDMap , options CopyOptions ) ( report PartReport , err error ) {
	if from.Avatar == nil { return }
	if to.Avatar != nil {
		report.Skipped = 1
		return
	}
	made := *from.Avatar
	if made.Kind == AvatarImage {
		picture := avatarPicture{}
		get_err := tx.Get( db.BucketAvatars , encryption.Uint64ToBytes( from.ID ) , &picture )
		if get_err != nil || len( picture.PNG ) == 0 {
			// The record says picture but there is none: nothing to show.
			report.Skipped = 1
			return
		}
		if err = tx.Put( db.BucketAvatars , encryption.Uint64ToBytes( to.ID ) , picture ); err != nil { return }
	}
	to.Avatar = &made
	report.Copied = 1
	err = tx.Put( db.BucketUsers , encryption.Uint64ToBytes( to.ID ) , to )
	return
}

// copyTableLayout gives to from's table layout, only when to has none.
func copyTableLayout( tx *db.Tx , from *User , to *User , ids *IDMap , options CopyOptions ) ( report PartReport , err error ) {
	if len( from.GameLayout ) == 0 { return }
	if len( to.GameLayout ) > 0 {
		report.Skipped = 1
		return
	}
	to.GameLayout = append( []byte{} , from.GameLayout... )
	report.Copied = 1
	err = tx.Put( db.BucketUsers , encryption.Uint64ToBytes( to.ID ) , to )
	return
}

// avatarRecord is the avatar part's one line: the avatar as the account
// keeps it, and the picture's PNG when it is one.
type avatarRecord struct {
	Avatar Avatar `json:"avatar"`
	PNG    []byte `json:"png,omitempty"`
}

// exportAvatar writes the account's avatar, with its picture when it is one.
func exportAvatar( tx *db.Tx , user *User , out *PartWriter ) ( err error ) {
	if user.Avatar == nil { return }
	record := avatarRecord{ Avatar: *user.Avatar }
	if user.Avatar.Kind == AvatarImage {
		picture := avatarPicture{}
		get_err := tx.Get( db.BucketAvatars , encryption.Uint64ToBytes( user.ID ) , &picture )
		if get_err != nil || len( picture.PNG ) == 0 { return } // the record says picture but there is none: nothing to move
		record.PNG = picture.PNG
	}
	err = out.Write( record )
	return
}

// importAvatar gives user the bundle's avatar only when user has none of
// its own, as a copy does.
func importAvatar( tx *db.Tx , user *User , in *PartReader , ids *IDMap , options CopyOptions ) ( report PartReport , err error ) {
	record := &avatarRecord{}
	for in.Next( record ) {
		// A bundle is checked whether or not this account takes the line.
		made := record.Avatar
		var picture []byte
		if made.Kind == AvatarImage {
			if made.Color < 0 || made.Color >= AvatarColors {
				err = BadBundle( "avatar: " + ErrBadAvatar.Error() )
				return
			}
			var picture_err error
			if picture , picture_err = AvatarPNG( record.PNG ); picture_err != nil {
				err = BadBundle( "avatar: the picture is not an image this app takes" )
				return
			}
			if made.Image < 1 { made.Image = 1 }
			made.Icon , made.Emoji = "" , ""
		} else {
			if check_err := CheckAvatar( made ); check_err != nil {
				err = BadBundle( "avatar: " + check_err.Error() )
				return
			}
			made.Image = 0
			if made.Kind == AvatarIcon { made.Emoji = "" } else { made.Icon = "" }
		}
		if user.Avatar != nil {
			report.Skipped++
			continue
		}
		if picture != nil {
			if err = tx.Put( db.BucketAvatars , encryption.Uint64ToBytes( user.ID ) , avatarPicture{ PNG: picture } ); err != nil { return }
		}
		user.Avatar = &made
		report.Copied++
		if err = tx.Put( db.BucketUsers , encryption.Uint64ToBytes( user.ID ) , user ); err != nil { return }
	}
	return
}

// leftAvatar removes the account's avatar and its picture when the account
// moved away (AUTH-89). The picture is in its own bucket, which the plain
// delete does not clear.
func leftAvatar( tx *db.Tx , user *User ) ( err error ) {
	if err = tx.Delete( db.BucketAvatars , encryption.Uint64ToBytes( user.ID ) ); err != nil { return }
	user.Avatar = nil
	err = tx.Put( db.BucketUsers , encryption.Uint64ToBytes( user.ID ) , user )
	return
}

// tableLayoutRecord is the table_layout part's one line.
type tableLayoutRecord struct {
	Layout json.RawMessage `json:"layout"`
}

func exportTableLayout( tx *db.Tx , user *User , out *PartWriter ) ( err error ) {
	if len( user.GameLayout ) == 0 { return }
	err = out.Write( tableLayoutRecord{ Layout: user.GameLayout } )
	return
}

// importTableLayout gives user the bundle's layout only when user has none,
// as a copy does.
func importTableLayout( tx *db.Tx , user *User , in *PartReader , ids *IDMap , options CopyOptions ) ( report PartReport , err error ) {
	record := &tableLayoutRecord{}
	for in.Next( record ) {
		if len( record.Layout ) == 0 || string( record.Layout ) == "null" { continue }
		// A bundle is checked whether or not this account takes the line.
		if check_err := ValidGameLayout( record.Layout ); check_err != nil {
			err = BadBundle( "table_layout: " + check_err.Error() )
			return
		}
		if len( user.GameLayout ) > 0 {
			report.Skipped++
			continue
		}
		user.GameLayout = append( []byte{} , record.Layout... )
		report.Copied++
		if err = tx.Put( db.BucketUsers , encryption.Uint64ToBytes( user.ID ) , user ); err != nil { return }
	}
	return
}

// leftTableLayout clears the account's layout when it moved away. It lives in
// the account's record, which the delete then removes.
func leftTableLayout( tx *db.Tx , user *User ) ( err error ) {
	user.GameLayout = nil
	err = tx.Put( db.BucketUsers , encryption.Uint64ToBytes( user.ID ) , user )
	return
}
