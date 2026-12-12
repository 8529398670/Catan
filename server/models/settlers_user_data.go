package models

import (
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
// Never registered: the sign-in PIN, password, two-factor secrets and
// recovery codes on the user record, which are credentials.
func init() {
	RegisterUserData( UserData{ Name: "avatar" , Copy: copyAvatar , NotMirrored: settingsNotMirrored } )
	RegisterUserData( UserData{ Name: "table_layout" , Copy: copyTableLayout , NotMirrored: settingsNotMirrored } )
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
