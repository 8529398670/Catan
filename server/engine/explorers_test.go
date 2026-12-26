package engine

import (
	fmt "fmt"
	rand "math/rand/v2"
	testing "testing"
)

// landHo is a Land Ho! game for n seats, seat 0 on turn in its main phase.
func landHo( n int ) ( state *State , rng *rand.Rand ) {
	rng = newRng()
	state = New( rng , seatList( n ) , Options{ Board: BoardStandard , Scenarios: []string{ ScenarioLandHo } } )
	state.First , state.Turn , state.Actor = 0 , 0 , 0
	state.Phase , state.Rolled = PhaseMain , true
	return
}

// handOut gives seat exactly hand, its old hand going back to the bank.
func handOut( state *State , seat int , hand Res ) {
	state.Bank = state.Bank.Plus( state.Players[ seat ].Hand ).Minus( hand )
	state.Players[ seat ].Hand = hand
}

// fleetOf is seat's ships.
func fleetOf( state *State , seat int ) ( ships []Vessel ) {
	for _ , ship := range state.Explorers.Ships {
		if ship.Seat == seat { ships = append( ships , ship ) }
	}
	return
}

// explorersSound checks what must always hold: every resource card is in a
// hand or the bank, no side has more than two ships, every piece is
// counted, and no face-down hex is shown.
func explorersSound( state *State ) ( err error ) {
	total := state.Bank
	for _ , player := range state.Players {
		if !player.Hand.valid() { return fmt.Errorf( "a hand of %v" , player.Hand ) }
		total = total.Plus( player.Hand )
	}
	cards := 19
	if len( state.Players ) >= 5 { cards = 24 }
	for r := 0; r < NumResources; r++ {
		if total[ r ] != cards { return fmt.Errorf( "%d %s in the game" , total[ r ] , ResourceNames[ r ] ) }
	}
	on := map[ int ]int{}
	for _ , ship := range state.Explorers.Ships {
		on[ ship.Edge ]++
		if on[ ship.Edge ] > VesselRoom { return fmt.Errorf( "%d ships on side %d" , on[ ship.Edge ] , ship.Edge ) }
		if !state.Board.voyageSide( ship.Edge ) { return fmt.Errorf( "a ship on land side %d" , ship.Edge ) }
	}
	for seat , player := range state.Players {
		ships , settlers , settlements , ports , roads , crews := player.Ships , player.Settlers , player.Settlements , player.Ports , player.Roads , player.Crews
		for _ , ship := range fleetOf( state , seat ) {
			ships++
			settlers += cargoCount( ship.Cargo , CargoSettler )
			crews += cargoCount( ship.Cargo , CargoCrew )
			if room( ship.Cargo ) < 0 { return fmt.Errorf( "ship %d holds %v" , ship.ID , ship.Cargo ) }
		}
		for _ , vertex := range state.Board.Vertices {
			if vertex.Owner != seat { continue }
			if vertex.Port {
				ports++
				settlers += cargoCount( vertex.Cargo , CargoSettler )
				crews += cargoCount( vertex.Cargo , CargoCrew )
				if room( vertex.Cargo ) < 0 { return fmt.Errorf( "a harbor settlement holds %v" , vertex.Cargo ) }
			} else if !vertex.City && !vertex.Ruined {
				settlements++
			}
		}
		for _ , edge := range state.Board.Edges {
			if edge.Owner == seat { roads++ }
		}
		if state.pirates() {
			for _ , lair := range state.Explorers.Lairs { crews += len( removeOthers( lair.Crews , seat ) ) }
			for _ , farm := range state.Explorers.Farms { crews += len( removeOthers( farm.Crews , seat ) ) }
		}
		want := 0
		if state.pirates() { want = CrewPieces }
		// Pieces still to be placed in Pirate Lairs' setup are in stock.
		if ships != VesselPieces || settlers != SettlerPieces || settlements != PiecesSettlements || ports != PortPieces || roads != PiecesRoads || crews != want {
			return fmt.Errorf( "seat %d has %d ships, %d settlers, %d settlements, %d harbor settlements, %d roads, %d crews" , seat , ships , settlers , settlements , ports , roads , crews )
		}
	}
	for i , hex := range state.Board.Hexes {
		if ( hex.Terrain == Fog ) != ( state.Explorers.Hidden[ i ] != "" ) { return fmt.Errorf( "hex %d is %s hiding %q" , i , hex.Terrain , state.Explorers.Hidden[ i ] ) }
	}
	if state.spiceMission() {
		sacks := state.Explorers.SackSupply
		for _ , farm := range state.Explorers.Farms {
			sacks += farm.Sacks
			if farm.Sacks + len( farm.Crews ) != len( state.Players ) { return fmt.Errorf( "farm %+v" , farm ) }
		}
		for _ , ship := range state.Explorers.Ships {
			sacks += cargoCount( ship.Cargo , CargoSack )
			if ship.Swift != state.perks( ship.Seat , PerkSwift ) { return fmt.Errorf( "ship %d is %d swift" , ship.ID , ship.Swift ) }
		}
		for _ , vertex := range state.Board.Vertices { sacks += cargoCount( vertex.Cargo , CargoSack ) }
		if sacks != state.spiceSacks() { return fmt.Errorf( "%d sacks in the game" , sacks ) }
	}
	if state.fishMission() {
		hauls := state.Explorers.HaulSupply + len( state.Explorers.Hauls )
		for _ , ship := range state.Explorers.Ships { hauls += cargoCount( ship.Cargo , CargoFish ) }
		for _ , vertex := range state.Board.Vertices { hauls += cargoCount( vertex.Cargo , CargoFish ) }
		if hauls != state.fishHauls() { return fmt.Errorf( "%d fish hauls in the game" , hauls ) }
		for _ , hex := range state.Explorers.Hauls {
			if state.Board.Hexes[ hex ].Shoal == 0 { return fmt.Errorf( "a haul on hex %d, no shoal" , hex ) }
		}
	}
	return
}

// E-17: the map, the face-down hexes, the discs and the starting pieces; the
// game starts on the first roll with 3 points each.
func TestLandHoBoard( t *testing.T ) {
	state , _ := landHo( 4 )
	terrains := map[ string ]int{}
	numbers := map[ int ]int{}
	for _ , hex := range state.Board.Hexes {
		terrains[ hex.Terrain ]++
		if hex.Number > 0 { numbers[ hex.Number ]++ }
	}
	if len( state.Board.Hexes ) != 50 || terrains[ Sea ] != 19 || terrains[ Fog ] != 16 {
		t.Fatalf( "%d hexes: %v" , len( state.Board.Hexes ) , terrains )
	}
	want := map[ string ]int{ Hills: 2 , Forest: 4 , Pasture: 4 , Fields: 2 , Mountains: 3 }
	for name , count := range want {
		if terrains[ name ] != count { t.Errorf( "%d %s, want %d" , terrains[ name ] , name , count ) }
	}
	for number , count := range map[ int ]int{ 3: 2 , 4: 2 , 5: 1 , 6: 2 , 8: 2 , 9: 1 , 10: 2 , 11: 2 , 12: 1 } {
		if numbers[ number ] != count { t.Errorf( "%d discs of %d, want %d" , numbers[ number ] , number , count ) }
	}
	hidden := map[ int ]map[ string ]int{ DeckNorth: {} , DeckSouth: {} }
	for i , hex := range state.Board.Hexes {
		if hex.Terrain == Fog { hidden[ hex.Region ][ state.Explorers.Hidden[ i ] ]++ }
	}
	for name , count := range landHoNorth {
		if hidden[ DeckNorth ][ name ] != count { t.Errorf( "north: %v" , hidden[ DeckNorth ] ) }
	}
	for name , count := range landHoSouth {
		if hidden[ DeckSouth ][ name ] != count { t.Errorf( "south: %v" , hidden[ DeckSouth ] ) }
	}
	if state.Phase != PhaseMain || state.TurnNo != 1 || len( state.Deck ) != 0 || !state.GoldOn || state.Board.Robber >= 0 {
		t.Fatalf( "phase %s, turn %d, deck %d, gold %v, robber %d" , state.Phase , state.TurnNo , len( state.Deck ) , state.GoldOn , state.Board.Robber )
	}
	hands := []Res{ { 0 , 0 , 1 , 1 , 1 } , { 1 , 1 , 0 , 0 , 1 } , { 0 , 0 , 1 , 1 , 1 } , { 0 , 1 , 1 , 0 , 0 } }
	for seat , player := range state.Players {
		if state.Points( seat , true ) != 3 { t.Errorf( "seat %d has %d points" , seat , state.Points( seat , true ) ) }
		if player.Hand != hands[ seat ] { t.Errorf( "seat %d starts with %v, want %v" , seat , player.Hand , hands[ seat ] ) }
		if player.Gold != ExplorerGold || player.Cities != 0 { t.Errorf( "seat %d: %d gold, %d cities" , seat , player.Gold , player.Cities ) }
		ships := fleetOf( state , seat )
		if len( ships ) != 1 || !ships[ 0 ].carries() || !state.Board.nearPort( ships[ 0 ].Edge , seat ) { t.Errorf( "seat %d ships %+v" , seat , ships ) }
		if len( state.Board.hiddenAt( ships[ 0 ].Edge ) ) > 0 { t.Errorf( "seat %d starts beside a face-down hex" , seat ) }
	}
	if err := explorersSound( state ); err != nil { t.Fatal( err ) }
	view := state.ViewFor( 0 )
	if view.Explorers == nil || view.Explorers.Hidden != nil || view.Explorers.Discs != nil || len( view.Explorers.DiscsLeft ) != 2 || view.Explorers.DiscsLeft[ 0 ] != 6 {
		t.Fatalf( "the view shows %+v" , view.Explorers )
	}
	if state.Rates( 0 ) != ( Res{ 3 , 3 , 3 , 3 , 3 } ) { t.Errorf( "rates %v" , state.Rates( 0 ) ) }
	if ScenarioWinPoints( ScenarioLandHo ) != 8 || state.Rules().WinPoints != 8 { t.Errorf( "played to %d" , state.Rules().WinPoints ) }
}

// E-16.5, E-17: three seats leave orange out; two seats leave white's and
// orange's pieces as neutral obstacles, without ships.
func TestLandHoSeats( t *testing.T ) {
	three , _ := landHo( 3 )
	if len( three.Explorers.Ships ) != 3 { t.Errorf( "3 seats: %d ships" , len( three.Explorers.Ships ) ) }
	for _ , vertex := range three.Board.Vertices {
		if vertex.Neutral { t.Fatal( "3 seats: a neutral piece" ) }
	}
	two , _ := landHo( 2 )
	neutral , ports , roads := 0 , 0 , 0
	for _ , vertex := range two.Board.Vertices {
		if vertex.Neutral { neutral++ }
		if vertex.Neutral && vertex.Port { ports++ }
	}
	for i , edge := range two.Board.Edges {
		if edge.Neutral {
			roads++
			if two.roadSpot( 0 , i , -1 ) { t.Error( "a road may go on a neutral one" ) }
		}
	}
	if neutral != 4 || ports != 2 || roads != 2 || len( two.Explorers.Ships ) != 2 {
		t.Fatalf( "2 seats: %d neutral buildings, %d harbor, %d roads, %d ships" , neutral , ports , roads , len( two.Explorers.Ships ) )
	}
	for seat := range two.Players {
		if two.Points( seat , true ) != 3 { t.Errorf( "seat %d has %d points" , seat , two.Points( seat , true ) ) }
	}
	if err := explorersSound( two ); err != nil { t.Fatal( err ) }
}

// E-8.2, E-9: a ship sails up to 4 sides; reaching a face-down hex turns it
// over, pays, and ends the ship's movement; moving another ship ends the
// first's; a wool adds 2.
func TestLandHoSailing( t *testing.T ) {
	state , rng := landHo( 4 )
	ship := fleetOf( state , 0 )[ 0 ]
	reach := state.reaches( ship )
	if len( reach ) == 0 { t.Fatal( "the ship cannot move" ) }
	for _ , target := range reach {
		if target.MP < 1 || target.MP > VesselMP { t.Fatalf( "reach %+v" , target ) }
	}
	// A side two steps away that turns nothing over.
	near := -1
	for _ , target := range reach {
		if target.MP == 2 && !target.Explore { near = target.Edge }
	}
	if near < 0 { t.Fatal( "nowhere two steps off" ) }
	if err := Apply( state , rng , 0 , Action{ Type: ActSail , Ship: ship.ID , Edge: near } ); err != nil { t.Fatal( err ) }
	moved , _ := state.ownShip( 0 , ship.ID )
	if moved.Edge != near || moved.left() != VesselMP - 2 || !state.Explorers.Moving { t.Fatalf( "after sailing: %+v" , *moved ) }
	// The movement phase has begun: no building or trading.
	handOut( state , 0 , Res{ 5 , 5 , 5 , 5 , 5 } )
	if err := Apply( state , rng , 0 , Action{ Type: ActBuildRoad , Edge: first( state.roadSpots( 0 , -1 ) ) } ); err == nil { t.Fatal( "built in the movement phase" ) }
	if err := Apply( state , rng , 0 , Action{ Type: ActBankTrade , Give: Res{ 3 , 0 , 0 , 0 , 0 } , Want: Res{ 0 , 1 , 0 , 0 , 0 } } ); err == nil { t.Fatal( "traded in the movement phase" ) }
	// A wool for 2 more.
	if err := Apply( state , rng , 0 , Action{ Type: ActBoostShip , Ship: ship.ID } ); err != nil { t.Fatal( err ) }
	moved , _ = state.ownShip( 0 , ship.ID )
	if moved.left() != VesselMP { t.Fatalf( "%d left after a wool" , moved.left() ) }
	if err := Apply( state , rng , 0 , Action{ Type: ActBoostShip , Ship: ship.ID } ); err == nil { t.Fatal( "a second wool" ) }
	// Sail to the nearest side that turns a hex over.
	explore := Reach{ MP: 99 }
	for _ , target := range state.reaches( *moved ) {
		if target.Explore && target.MP < explore.MP { explore = target }
	}
	if explore.MP == 99 { t.Fatal( "no hex to explore in reach" ) }
	hidden := state.Board.hiddenAt( explore.Edge )
	before := state.Players[ 0 ]
	if err := Apply( state , rng , 0 , Action{ Type: ActSail , Ship: ship.ID , Edge: explore.Edge } ); err != nil { t.Fatal( err ) }
	moved , _ = state.ownShip( 0 , ship.ID )
	if !moved.Done || len( state.reaches( *moved ) ) > 0 { t.Fatal( "the ship moves on after exploring" ) }
	paid := 0
	for _ , hex := range hidden {
		tile := state.Board.Hexes[ hex ]
		if tile.Terrain == Fog { t.Fatalf( "hex %d still face down" , hex ) }
		if _ , produces := terrainResource[ tile.Terrain ]; produces {
			if tile.Number == 0 { t.Errorf( "explored %s has no number" , tile.Terrain ) }
			paid++
		} else {
			paid += ExploreGold
		}
	}
	got := state.Players[ 0 ].Hand.Total() - before.Hand.Total() + state.Players[ 0 ].Gold - before.Gold
	if got != paid { t.Errorf( "exploring paid %d, want %d" , got , paid ) }
	if err := explorersSound( state ); err != nil { t.Fatal( err ) }
	// The turn passes and the ship may move again.
	if err := Apply( state , rng , 0 , Action{ Type: ActEndTurn } ); err != nil { t.Fatal( err ) }
	moved , _ = state.ownShip( 0 , ship.ID )
	if moved.Done || moved.MP != 0 || moved.Boost || state.Explorers.Moving { t.Fatalf( "not ready next turn: %+v" , *moved ) }
}

// E-8.2: a ship's movement ends once another ship starts.
func TestLandHoOneShipAtATime( t *testing.T ) {
	state , rng := landHo( 4 )
	lead := fleetOf( state , 0 )[ 0 ]
	handOut( state , 0 , Res{ 5 , 5 , 5 , 5 , 5 } )
	spot := first( state.shipSpotsExplorers( 0 ) )
	if err := Apply( state , rng , 0 , Action{ Type: ActBuildShip , Edge: spot } ); err != nil { t.Fatal( err ) }
	second := fleetOf( state , 0 )[ 1 ]
	step := func( ship Vessel ) int {
		for _ , target := range state.reaches( ship ) {
			if target.MP == 1 && !target.Explore { return target.Edge }
		}
		t.Fatal( "nowhere one step off" )
		return -1
	}
	if err := Apply( state , rng , 0 , Action{ Type: ActSail , Ship: lead.ID , Edge: step( lead ) } ); err != nil { t.Fatal( err ) }
	if err := Apply( state , rng , 0 , Action{ Type: ActSail , Ship: second.ID , Edge: step( second ) } ); err != nil { t.Fatal( err ) }
	again , _ := state.ownShip( 0 , lead.ID )
	if !again.Done { t.Fatal( "the first ship may still move" ) }
	if err := Apply( state , rng , 0 , Action{ Type: ActSail , Ship: lead.ID , Edge: lead.Edge } ); err == nil { t.Fatal( "the first ship moved again" ) }
}

// E-7.3 to E-7.5, E-8.3, E-8.5: a harbor settlement, a ship, a settler, and
// a settler founding a settlement from a ship.
func TestLandHoBuilding( t *testing.T ) {
	state , rng := landHo( 4 )
	handOut( state , 0 , Res{ 9 , 9 , 9 , 9 , 9 } )
	// The starting settlement is inland: no harbor settlement there.
	if len( state.portSpots( 0 ) ) != 0 { t.Fatalf( "harbor spots %v" , state.portSpots( 0 ) ) }
	// A settler: the harbor settlement is empty, the ship is full.
	ports , ships := state.settlerSpots( 0 )
	if len( ports ) != 1 || len( ships ) != 0 { t.Fatalf( "settler spots %v %v" , ports , ships ) }
	if err := Apply( state , rng , 0 , Action{ Type: ActBuildSettler , Vertex: ports[ 0 ] } ); err != nil { t.Fatal( err ) }
	if state.Players[ 0 ].Settlers != 0 || len( state.Board.Vertices[ ports[ 0 ] ].Cargo ) != 1 { t.Fatal( "the settler is not on the harbor settlement" ) }
	if err := Apply( state , rng , 0 , Action{ Type: ActBuildSettler , Vertex: ports[ 0 ] } ); err == nil { t.Fatal( "a third settler" ) }
	// Two more ships, then a fourth only by taking one off. Each new one is
	// moved out of the way, as if it had sailed on an earlier turn.
	away := func() {
		for i := range state.Explorers.Ships {
			ship := &state.Explorers.Ships[ i ]
			if ship.Seat != 0 || ship.carries() { continue }
			cost , _ := state.voyage( *ship , true )
			for edge , mp := range cost {
				if mp >= 3 && state.shipsOn( edge ) == 0 && len( state.Board.hiddenAt( edge ) ) == 0 {
					ship.Edge = edge
					break
				}
			}
		}
	}
	for i := 0; i < 2; i++ {
		spots := state.shipSpotsExplorers( 0 )
		if len( spots ) == 0 { t.Fatalf( "no room for ship %d" , i + 2 ) }
		if err := Apply( state , rng , 0 , Action{ Type: ActBuildShip , Edge: spots[ 0 ] } ); err != nil { t.Fatal( err ) }
		away()
	}
	spot := first( state.shipSpotsExplorers( 0 ) )
	if err := Apply( state , rng , 0 , Action{ Type: ActBuildShip , Edge: spot } ); err == nil { t.Fatal( "a fourth ship with none named to take off" ) }
	old := fleetOf( state , 0 )[ 2 ]
	if err := Apply( state , rng , 0 , Action{ Type: ActBuildShip , Edge: spot , Ship: old.ID } ); err != nil { t.Fatal( err ) }
	if state.shipAt( old.ID ) >= 0 || len( fleetOf( state , 0 ) ) != 3 { t.Fatal( "the old ship is still there" ) }
	if err := explorersSound( state ); err != nil { t.Fatal( err ) }
	// Sail the settler ship to land and found a settlement; the ship and
	// settler go back to stock.
	settler := fleetOf( state , 0 )[ 0 ]
	cost , _ := state.voyage( settler , true )
	target , corner := -1 , -1
	for edge , mp := range cost {
		if mp <= 0 || mp > VesselMP || state.shipsOn( edge ) > 0 { continue }
		moved := settler
		moved.Edge = edge
		if spots := state.landings( moved ); len( spots ) > 0 {
			target , corner = edge , spots[ 0 ]
			break
		}
	}
	if target < 0 { t.Fatal( "nowhere to land" ) }
	if err := Apply( state , rng , 0 , Action{ Type: ActSail , Ship: settler.ID , Edge: target } ); err != nil { t.Fatal( err ) }
	points := state.Points( 0 , true )
	if err := Apply( state , rng , 0 , Action{ Type: ActLandSettler , Ship: settler.ID , Vertex: corner } ); err != nil { t.Fatal( err ) }
	if state.Board.Vertices[ corner ].Owner != 0 || state.shipAt( settler.ID ) >= 0 || state.Points( 0 , true ) != points + 1 { t.Fatal( "no settlement founded" ) }
	if err := explorersSound( state ); err != nil { t.Fatal( err ) }
}

// E-8.3: a ship touching its owner's harbor settlement takes the settler
// waiting there, or leaves its own.
func TestLandHoTransfer( t *testing.T ) {
	state , rng := landHo( 4 )
	ship := fleetOf( state , 0 )[ 0 ]
	loads , unloads := state.stows( ship )
	if len( loads ) != 0 || len( unloads ) != 1 || unloads[ 0 ].Cargo != CargoSettler { t.Fatalf( "loads %v, unloads %v" , loads , unloads ) }
	port := unloads[ 0 ].Vertex
	if err := Apply( state , rng , 0 , Action{ Type: ActLoad , Ship: ship.ID , Vertex: port , Cargo: CargoSettler } ); err == nil { t.Fatal( "loaded a settler that is aboard already" ) }
	if err := Apply( state , rng , 0 , Action{ Type: ActUnload , Ship: ship.ID , Vertex: port , Cargo: CargoSettler } ); err != nil { t.Fatal( err ) }
	unloaded , _ := state.ownShip( 0 , ship.ID )
	if unloaded.carries() || len( state.Board.Vertices[ port ].Cargo ) != 1 { t.Fatal( "the settler did not go ashore" ) }
	if err := Apply( state , rng , 0 , Action{ Type: ActLoad , Ship: ship.ID , Vertex: port , Cargo: CargoSettler } ); err != nil { t.Fatal( err ) }
	loaded , _ := state.ownShip( 0 , ship.ID )
	if !loaded.settler() || len( state.Board.Vertices[ port ].Cargo ) != 0 { t.Fatal( "the settler did not come back aboard" ) }
	if err := explorersSound( state ); err != nil { t.Fatal( err ) }
}

// removeOthers is crews with only seat's left.
func removeOthers( crews []int , seat int ) ( mine []int ) {
	for _ , one := range crews {
		if one == seat { mine = append( mine , one ) }
	}
	return
}

// E-7.3: a coastal settlement becomes a harbor settlement worth 2.
func TestLandHoHarbor( t *testing.T ) {
	state , rng := landHo( 4 )
	handOut( state , 0 , Res{ 9 , 9 , 9 , 9 , 9 } )
	coast := -1
	for _ , spot := range state.settlementSpots( 0 , true ) {
		if state.Board.coastal( spot ) && state.Board.touches( spot , Sea ) { coast = spot }
	}
	if coast < 0 { t.Fatal( "no coastal corner" ) }
	state.Board.Vertices[ coast ].Owner = 0
	state.Players[ 0 ].Settlements--
	points := state.Points( 0 , true )
	if err := Apply( state , rng , 0 , Action{ Type: ActBuildPort , Vertex: coast } ); err != nil { t.Fatal( err ) }
	if state.Points( 0 , true ) != points + 1 || state.Players[ 0 ].Ports != PortPieces - 2 || state.Players[ 0 ].Settlements != PiecesSettlements - 1 {
		t.Fatalf( "%d points, %d harbor settlements, %d settlements left" , state.Points( 0 , true ) , state.Players[ 0 ].Ports , state.Players[ 0 ].Settlements )
	}
	if err := explorersSound( state ); err != nil { t.Fatal( err ) }
}

// E-5.2, E-5.3: a roller who gets nothing takes a coin; a 7 only discards.
func TestLandHoRolls( t *testing.T ) {
	state , rng := landHo( 4 )
	state.Phase , state.Rolled = PhaseRoll , false
	for tries := 0; tries < 200; tries++ {
		for seat := range state.Players { handOut( state , seat , Res{} ) }
		handOut( state , 0 , Res{ 4 , 4 , 0 , 0 , 0 } )
		before := state.Players[ 0 ]
		if err := Apply( state , rng , 0 , Action{ Type: ActRoll } ); err != nil { t.Fatal( err ) }
		sum := state.Dice[ 0 ] + state.Dice[ 1 ]
		if sum == 7 {
			if state.Phase != PhaseDiscard || state.Players[ 0 ].Discard != 4 { t.Fatalf( "a 7: phase %s, discard %d" , state.Phase , state.Players[ 0 ].Discard ) }
			if err := Apply( state , rng , 0 , Action{ Type: ActDiscard , Give: Res{ 2 , 2 , 0 , 0 , 0 } } ); err != nil { t.Fatal( err ) }
			if state.Phase != PhaseMain || state.Players[ 0 ].Gold != before.Gold { t.Fatalf( "after a 7: phase %s, gold %d" , state.Phase , state.Players[ 0 ].Gold ) }
		} else if state.Players[ 0 ].Hand == before.Hand && state.Players[ 0 ].Gold != before.Gold + 1 {
			t.Fatalf( "rolled %d, got nothing and no coin" , sum )
		} else if state.Players[ 0 ].Hand != before.Hand && state.Players[ 0 ].Gold != before.Gold {
			t.Fatalf( "rolled %d, got cards and a coin" , sum )
		}
		state.Phase , state.Rolled = PhaseRoll , false
		if err := explorersSound( state ); err != nil { t.Fatal( err ) }
	}
}

// Bots play Land Ho! to the end: ships sail, hexes turn over, settlers
// found settlements, and somebody reaches 8.
func TestLandHoBotGames( t *testing.T ) {
	counts := map[ string ]int{}
	for seed := uint64( 1 ); seed <= 12; seed++ {
		rng := rand.New( rand.NewPCG( seed , 222 ) )
		seats := 2 + int( seed % 3 )
		state := New( rng , seatList( seats ) , Options{ Board: BoardStandard , Scenarios: []string{ ScenarioLandHo } } )
		bots := make( []bool , seats )
		for i := range bots { bots[ i ] = true }
		for moves := 0; state.Phase != PhaseFinished; moves++ {
			if moves > arenaMoveLimit { t.Fatalf( "seed %d: no winner after %d turns" , seed , state.TurnNo ) }
			seat , action , ok := BotNext( state , bots )
			if !ok { t.Fatalf( "seed %d: nobody has a move in %s" , seed , state.Phase ) }
			if err := Apply( state , rng , seat , action ); err != nil {
				t.Fatalf( "seed %d turn %d: seat %d refused %+v: %v" , seed , state.TurnNo , seat , action , err )
			}
			counts[ action.Type ]++
			if last := state.Log[ len( state.Log ) - 1 ]; last.Kind == "explore" { counts[ last.Kind ]++ }
			if err := explorersSound( state ); err != nil { t.Fatalf( "seed %d: %v" , seed , err ) }
		}
		if !state.wins( state.Winner ) { t.Errorf( "seed %d: winner %d has %d points" , seed , state.Winner , state.Points( state.Winner , true ) ) }
		counts[ "turns" ] += state.TurnNo
	}
	for _ , kind := range []string{ ActSail , "explore" , ActLandSettler , ActBuildSettler , ActBuildShip , ActBuildPort , ActBuildSettlement , ActBuildRoad } {
		if counts[ kind ] == 0 { t.Errorf( "no %s in 12 games" , kind ) }
	}
	t.Logf( "in 12 games: %v" , counts )
}
