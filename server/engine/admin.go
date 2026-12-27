package engine

import (
	rand "math/rand/v2"
)

// What an admin may do to a game that is being played, outside the rules:
// change a player's cards, move the bandit or the pirate, hand a seat to a computer
// player, or push a stuck turn along. Each leaves one version behind it,
// with a log entry naming who did it, so it can be looked at and rewound
// like any move. The log says what was touched and how many cards it holds,
// never which cards.

// Edit is what AdminEdit changes. A field left nil is left as it is.
// Hand is the seat's whole hand; Dev is the kinds of development card the
// seat holds, or of progress card in Cities & Knights; Robber is the hex the bandit stands on and Pirate the pirate's.
// By is the admin's name, for the log.
type Edit struct {
	Seat   int
	Hand   *Res
	Dev    *[]string
	Robber *int
	Pirate *int
	By     string
}

func knownCard( kind string ) ( result bool ) {
	result = kind == Knight || kind == RoadBuilding || kind == YearOfPlenty || kind == Monopoly || kind == VictoryPoint
	return
}

// AdminEdit makes the changes in edit, taking cards from and giving them back
// to the bank and the deck, so the cards in the game stay the same in total.
// Cards a seat is given are counted as bought on an earlier turn, so they can
// be played at once. On an error nothing has changed.
func AdminEdit( state *State , edit Edit ) ( err error ) {
	if state.Phase == PhaseFinished {
		err = refuse( "the game is over" )
		return
	}
	if edit.Seat < 0 || edit.Seat >= len( state.Players ) {
		err = refuse( "there is no such seat" )
		return
	}
	if edit.Hand == nil && edit.Dev == nil && edit.Robber == nil && edit.Pirate == nil {
		err = refuse( "there is nothing to change" )
		return
	}
	player := state.Players[ edit.Seat ]
	bank := state.Bank
	deck := append( []string{} , state.Deck... )
	decks := [ NumTracks ][]string{}
	if state.Cities != nil { decks = state.Cities.Decks }
	args := map[ string ]any{ "by": edit.By }

	if edit.Hand != nil {
		if !state.dealt( *edit.Hand ) {
			err = refuse( "card counts cannot be negative, and only of cards this game has" )
			return
		}
		bank = bank.Plus( player.Hand ).Minus( *edit.Hand )
		if !bank.valid() {
			err = refuse( "the bank cannot cover that hand" )
			return
		}
		if edit.Hand.Total() < player.Discard {
			err = refuse( "that hand is smaller than the discard the seat owes" )
			return
		}
		player.Hand = *edit.Hand
		args[ "cards" ] = player.Hand.Total()
	}

	if edit.Dev != nil && state.Cities != nil {
		if player.Progress , decks , err = state.dealProgress( edit.Seat , *edit.Dev ); err != nil { return }
		args[ "dev" ] = len( player.Progress )
	} else if edit.Dev != nil {
		want := map[ string ]int{}
		for _ , kind := range *edit.Dev {
			if !knownCard( kind ) {
				err = refuse( "unknown development card: " + kind )
				return
			}
			want[ kind ]++
		}
		// Cards the seat keeps stay as they are, the newest of a kind going
		// first when there are too many.
		kept := []DevCard{}
		have := map[ string ]int{}
		for _ , card := range player.Dev {
			if have[ card.Kind ] < want[ card.Kind ] {
				have[ card.Kind ]++
				kept = append( kept , card )
			} else {
				deck = append( deck , card.Kind )
			}
		}
		for _ , kind := range []string{ Knight , VictoryPoint , RoadBuilding , YearOfPlenty , Monopoly } {
			for ; have[ kind ] < want[ kind ]; have[ kind ]++ {
				index := -1
				for i , card := range deck {
					if card == kind {
						index = i
						break
					}
				}
				if index < 0 {
					err = refuse( "the deck has no " + kind + " card left to give" )
					return
				}
				deck = append( deck[ :index ] , deck[ index + 1: ]... )
				kept = append( kept , DevCard{ Kind: kind , Turn: state.TurnNo - 1 } )
			}
		}
		player.Dev = kept
		args[ "dev" ] = len( kept )
	}

	if edit.Robber != nil {
		hex := *edit.Robber
		if hex < 0 || hex >= len( state.Board.Hexes ) {
			err = refuse( "there is no such hex" )
			return
		}
		if state.Cities != nil && state.Cities.Attacks == 0 {
			err = refuse( "the bandit is off the island until the barbarians first land" )
			return
		}
		if hex == state.Board.Robber {
			err = refuse( "the bandit is already there" )
			return
		}
		if !state.banditHex( hex ) {
			err = refuse( "the bandit cannot stand there on this map" )
			return
		}
		args[ "hex" ] = hex
	}

	if edit.Pirate != nil {
		hex := *edit.Pirate
		if !state.piratePlays() {
			err = refuse( "there is no pirate to move on this map" )
			return
		}
		if state.Cities != nil && state.Cities.Attacks == 0 {
			err = refuse( "the pirate is off the board until the barbarians first land" )
			return
		}
		if hex < 0 || hex >= len( state.Board.Hexes ) || state.Board.Hexes[ hex ].Terrain != Sea {
			err = refuse( "the pirate belongs on the sea" )
			return
		}
		if hex == state.Board.Pirate {
			err = refuse( "the pirate is already there" )
			return
		}
		args[ "pirate" ] = hex
	}

	// Nothing was refused: now it is written.
	state.Players[ edit.Seat ] = player
	state.Bank = bank
	state.Deck = deck
	if state.Cities != nil { state.Cities.Decks = decks }
	if edit.Robber != nil { state.standBandit( *edit.Robber ) }
	if edit.Pirate != nil { state.Board.Pirate = *edit.Pirate }
	state.log( edit.Seat , "admin_edit" , args )
	state.Version++
	return
}

// SetSeatBot hands a seat to the computer (bot true) or back to a person.
// user_id is the id the seat is known by from now on: a computer player's
// synthetic id, or the person's own. by is the admin who did it, or "" when
// the person has left the game for good.
func SetSeatBot( state *State , seat int , bot bool , user_id uint64 , by string ) ( err error ) {
	if state.Phase == PhaseFinished {
		err = refuse( "the game is over" )
		return
	}
	if seat < 0 || seat >= len( state.Players ) {
		err = refuse( "there is no such seat" )
		return
	}
	player := &state.Players[ seat ]
	if player.Bot == bot {
		if bot {
			err = refuse( "that seat is already played by the computer" )
		} else {
			err = refuse( "that seat is already played by a person" )
		}
		return
	}
	player.Bot = bot
	player.UserID = user_id
	kind := "seat_human"
	args := map[ string ]any{ "by": by }
	if bot { kind = "seat_bot" }
	if bot && by == "" { kind , args = "seat_left" , nil }
	state.log( seat , kind , args )
	state.Version++
	return
}

// ForceEndTurn finishes the turn of whoever is holding the game up, for a
// player who has gone away: whatever is waiting for them is settled with the
// simplest allowed move (cards owed to the bandit are discarded for every
// seat that owes them, every open choice is made, the dice rolled, the bandit moved, an open offer
// withdrawn), then their turn ends. During setup the placement they owe is
// made instead. In a game with paired turns or special building phases this
// ends the turn or phase of one seat only; the next phase may need the same
// again.
func ForceEndTurn( state *State , rng *rand.Rand , by string ) ( err error ) {
	if state.Phase == PhaseFinished {
		err = refuse( "the game is over" )
		return
	}
	actor := state.Actor
	setup := state.Phase == PhaseSetupSettlement || state.Phase == PhaseSetupRoad
	index , turn , paired , building := state.SetupIndex , state.TurnNo , state.Paired , state.Actor
	// Logged first, so it reads before the moves it makes. The first move
	// bumps the version, so this entry is stamped with the version it makes.
	state.log( actor , "admin_end_turn" , map[ string ]any{ "by": by } )
	for step := 0; step < 200; step++ {
		if state.Phase == PhaseFinished { return }
		if setup && ( state.SetupIndex != index || ( state.Phase != PhaseSetupSettlement && state.Phase != PhaseSetupRoad ) ) { return }
		seat := state.Actor
		if state.Phase == PhaseDiscard || state.Phase == PhaseChoice {
			for i , player := range state.Players {
				if player.Discard > 0 || state.choiceOf( i ) != nil {
					seat = i
					break
				}
			}
		}
		action := BotFallback( state , seat )
		if err = Apply( state , rng , seat , action ); err != nil { return }
		// Ending it may first ask for something more, so look at whose turn it is.
		if !setup && ( state.TurnNo != turn || state.Paired != paired || ( state.Building && state.Actor != building ) ) { return }
	}
	err = refuse( "the turn could not be finished" )
	return
}

// SetAuto turns autoplay on or off for a person's seat: while it is on the
// computer makes the seat's moves (Bots), as well as the strongest bot plays.
// It is a version of its own, with a line in the log.
func SetAuto( state *State , seat int , on bool ) ( err error ) {
	if state.Phase == PhaseFinished {
		err = refuse( "the game is over" )
		return
	}
	if seat < 0 || seat >= len( state.Players ) {
		err = refuse( "you are not playing in this game" )
		return
	}
	player := &state.Players[ seat ]
	if player.Bot {
		err = refuse( "that seat is played by the computer" )
		return
	}
	if player.Auto == on { return }
	player.Auto = on
	state.log( seat , autoKind( on ) , nil )
	state.Version++
	return
}

func autoKind( on bool ) ( kind string ) {
	kind = "autoplay_off"
	if on { kind = "autoplay_on" }
	return
}
