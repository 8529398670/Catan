// What the Explorers & Pirates scenarios (options.scenarios "land_ho", shown
// as Landfall, "pirate_lairs", shown as Pirate Coves, "fish_for_catan",
// shown as Shoal Runs, "spices_for_catan", shown as Spice Trails, and
// "explorers_and_pirates", shown as Grand Voyage;
// view.explorers) add to the table; js/table.js and js/board.js ask for each part: the
// face-down hexes, the ships on the sides with what they carry, harbor
// settlements and the settlers and crews on them, the neutral starts of a
// 2-player game, the builds in the dock, picking a ship and what it does,
// and the log lines only they write. Pirate Coves adds the lairs on the gold
// fields, the pirate ships, the crews, the mission track and its own setup
// rounds. Shoal Runs adds the shoals with their die faces, the fish hauls,
// casting nets, the Guildhall and the catch tally. Spice Trails has all of
// that but the lairs, and adds the spice farms with their perks, the sacks,
// selling a card for gold and the spice trade. Grand Voyage has all of it,
// lairs included. In any other game
// view.explorers is missing and nothing here shows.
const Explorers = {
  // The id of the ship picked up to move, or 0.
  sailing: 0,
  // While building a ship with none in stock: the side it goes on, until the
  // ship to take off the board is picked; -1 otherwise.
  launching: -1,

  on() { return Boolean( Table.view && Table.view.explorers ); },
  scenario( ...ids ) { return this.on() && Boolean( Table.view.options ) && ( Table.view.options.scenarios || [] ).some( ( id ) => ids.includes( id ) ); },
  // From Pirate Coves on: the pirates and crews.
  pirates() { return this.scenario( "pirate_lairs" , "fish_for_catan" , "spices_for_catan" , "explorers_and_pirates" ); },
  // The lairs and the pirate hunt.
  lairs() { return this.scenario( "pirate_lairs" , "fish_for_catan" , "explorers_and_pirates" ); },
  // The shoals, the hauls and the Guildhall.
  fish() { return this.scenario( "fish_for_catan" , "spices_for_catan" , "explorers_and_pirates" ); },
  // From Spice Trails on: the farms, the sacks and the spice trade.
  spices() { return this.scenario( "spices_for_catan" , "explorers_and_pirates" ); },
  farms() { return Table.view.explorers.farms || []; },
  // The farms with one of seat's crews on them.
  friends( seat ) { return this.farms().filter( ( farm ) => farm.crews.includes( seat ) ); },
  // A farm's perk in words.
  perkText( farm ) { return Table.fill( "game.explorers.perks." + farm.perk , { face: farm.face || 6 } ); },
  // The Guildhall's hex, -1 for none.
  council() { return Table.view.board.hexes.findIndex( ( hex ) => hex.council ); },
  legal() { return Table.view && Table.view.legal ? Table.view.legal.explorers : null; },
  ships() { return Table.view.explorers.ships || []; },
  ship( id ) { return this.ships().find( ( ship ) => ship.id === id ); },

  // ---- picks ------------------------------------------------------------------

  // The spots of a build picked in the dock; null for a mode not this file's.
  picks( mode ) {
    const legal = this.legal();
    if ( !legal ) return null;
    switch ( mode ) {
      case "harbor_settlement": return [ { kind: "vertex" , act: "build_harbor" , spots: legal.ports , title: I18n.get( "game.explorers.title.harbor" ) } ];
      case "vessel":
        if ( this.launching >= 0 ) {
          const own = this.ships().filter( ( ship ) => ship.seat === Table.view.you );
          return [ { kind: "edge" , act: "scrap_ship" , spots: own.map( ( ship ) => ship.edge ) , title: I18n.get( "game.explorers.title.scrap" ) } ];
        }
        return [ { kind: "edge" , act: "build_vessel" , spots: legal.ships , title: I18n.get( "game.explorers.title.ship" ) } ];
      case "settler": return [
        { kind: "vertex" , act: "settler_port" , spots: legal.settler_ports , title: I18n.get( "game.explorers.title.settler" ) },
        { kind: "edge" , act: "settler_ship" , spots: legal.settler_ships.map( ( id ) => this.ship( id ).edge ) , title: I18n.get( "game.explorers.title.settler" ) },
      ];
      case "crew": return [
        { kind: "vertex" , act: "crew_port" , spots: legal.crew_ports || [] , title: I18n.get( "game.explorers.title.crew" ) },
        { kind: "edge" , act: "crew_ship" , spots: ( legal.crew_ships || [] ).map( ( id ) => this.ship( id ).edge ) , title: I18n.get( "game.explorers.title.crew" ) },
      ];
      default: return null;
    }
  },

  // In the main phase with no build picked: the ships that can do something
  // are lit; one picked up shows where it can sail, grouped by what that
  // costs, and where it can load, unload or found a settlement.
  fleetPicks() {
    const legal = this.legal();
    if ( !legal || !legal.fleet.length ) {
      this.sailing = 0;
      return null;
    }
    const chosen = legal.fleet.find( ( move ) => move.ship === this.sailing );
    const others = legal.fleet.filter( ( move ) => move !== chosen ).map( ( move ) => move.edge );
    if ( !chosen ) {
      this.sailing = 0;
      return [ { kind: "edge" , act: "ship_select" , spots: others , title: I18n.get( "game.explorers.title.pick" ) } ];
    }
    const list = [ { kind: "edge" , act: "ship_unselect" , spots: [ chosen.edge ] , title: I18n.get( "game.explorers.title.drop" ) } ];
    const free = others.filter( ( edge ) => !chosen.reach.some( ( reach ) => reach.edge === edge ) );
    if ( free.length ) list.push( { kind: "edge" , act: "ship_select" , spots: free , title: I18n.get( "game.explorers.title.pick" ) } );
    const groups = {};
    chosen.reach.forEach( ( reach ) => {
      let title = Table.fill( "game.explorers.title.sail" + ( reach.mp === 1 ? "_one" : "" ) , { mp: reach.mp } );
      if ( reach.explore ) title += " " + I18n.get( "game.explorers.title.explore" );
      if ( reach.tribute ) title += " " + I18n.get( "game.explorers.title.tribute" );
      ( groups[ title ] = groups[ title ] || [] ).push( reach.edge );
    } );
    Object.entries( groups ).forEach( ( [ title , spots ] ) => list.push( { kind: "edge" , act: "sail" , spots: spots , title: title } ) );
    const stows = this.stows( chosen );
    if ( stows.length ) list.push( { kind: "vertex" , act: "stow" , spots: [ ...new Set( stows.map( ( stow ) => stow.vertex ) ) ] , title: I18n.get( "game.explorers.title.stow" ) } );
    if ( chosen.landings.length ) list.push( { kind: "vertex" , act: "land_settler" , spots: chosen.landings , title: I18n.get( "game.explorers.title.land" ) } );
    const farms = new Set( this.farms().map( ( farm ) => farm.hex ) );
    const raids = ( chosen.raids || [] ).filter( ( hex ) => !farms.has( hex ) );
    const visits = ( chosen.raids || [] ).filter( ( hex ) => farms.has( hex ) );
    if ( raids.length ) list.push( { kind: "hex" , act: "land_crew" , spots: raids , title: I18n.get( "game.explorers.title.raid" ) } );
    if ( visits.length ) list.push( { kind: "hex" , act: "land_crew" , spots: visits , title: I18n.get( "game.explorers.title.befriend" ) } );
    if ( ( chosen.boards || [] ).length ) list.push( { kind: "hex" , act: "board_crew" , spots: chosen.boards , title: I18n.get( "game.explorers.title.board" ) } );
    if ( ( chosen.catches || [] ).length ) list.push( { kind: "hex" , act: "catch_fish" , spots: chosen.catches , title: I18n.get( "game.explorers.title.catch" ) } );
    if ( chosen.deliver ) list.push( { kind: "hex" , act: "deliver_fish" , spots: [ this.council() ] , title: I18n.get( "game.explorers.title.deliver" ) } );
    if ( chosen.deliver_spice ) list.push( { kind: "hex" , act: "deliver_spice" , spots: [ this.council() ] , title: I18n.get( "game.explorers.title.deliver_spice" ) } );
    return list;
  },

  // Each piece the ship can load or unload: { vertex, cargo, load }.
  stows( move ) {
    const one = ( load ) => ( stow ) => ( { vertex: stow.vertex , cargo: stow.cargo , load: load } );
    return ( move.loads || [] ).map( one( true ) ).concat( ( move.unloads || [] ).map( one( false ) ) );
  },

  // A harbor settlement picked to load or unload at: one move goes at once,
  // several are offered in a dialog.
  stowAt( vertex ) {
    const move = this.legal().fleet.find( ( one ) => one.ship === this.sailing );
    const ship = this.sailing;
    const choices = this.stows( move ).filter( ( stow ) => stow.vertex === vertex );
    const send = ( stow ) => Table.move( { type: stow.load ? "load" : "unload" , ship: ship , vertex: vertex , cargo: stow.cargo } );
    if ( choices.length === 1 ) {
      send( choices[ 0 ] );
      return;
    }
    Cities.buttonsDialog( I18n.get( "game.explorers.stow_heading" ) , I18n.get( "game.explorers.stow_hint" ) , choices.map( ( stow ) => ( {
      icon: ArtExplorers.piece( stow.cargo , Table.player( Table.view.you ).color ) ,
      text: I18n.get( "game.explorers.stow." + ( stow.load ? "load_" : "unload_" ) + stow.cargo ) ,
      click: () => send( stow ) } ) ) );
  },

  // A choice answered on the map: where a pirate ship goes.
  choicePicks() {
    const choice = Table.view.legal ? Table.view.legal.choice : null;
    if ( !choice || choice.kind !== "pirate_ship" ) return null;
    return [ { kind: "hex" , act: "choose_pirate" , spots: choice.spots , title: I18n.get( "game.explorers.title.pirate" ) } ];
  },

  // Whether a choice is this file's, answered on the map.
  onMap( choice ) { return Boolean( choice ) && choice.kind === "pirate_ship"; },

  // An own ship on edge that is not the one picked up, or the one there.
  shipOn( edge ) {
    const fleet = ( this.legal() || { fleet: [] } ).fleet.filter( ( move ) => move.edge === edge );
    const other = fleet.find( ( move ) => move.ship !== this.sailing );
    return ( other || fleet[ 0 ] || { ship: 0 } ).ship;
  },

  // A press on one of them; false for a spot that is not this file's.
  pick( act , index ) {
    switch ( act ) {
      case "build_harbor": Table.move( { type: "build_harbor" , vertex: index } ); return true;
      case "build_vessel":
        if ( Table.view.legal.explorers.scrap ) {
          this.launching = index;
          Table.render();
          return true;
        }
        Table.move( { type: "build_ship" , edge: index } );
        return true;
      case "scrap_ship": {
        const edge = this.launching;
        const ship = this.ships().find( ( one ) => one.seat === Table.view.you && one.edge === index );
        this.launching = -1;
        Table.move( { type: "build_ship" , edge: edge , ship: ship ? ship.id : 0 } );
        return true;
      }
      case "settler_port": Table.move( { type: "build_settler" , vertex: index } ); return true;
      case "crew_port": Table.move( { type: "build_crew" , vertex: index } ); return true;
      case "crew_ship": {
        const ids = this.legal().crew_ships;
        const ship = this.ships().find( ( one ) => one.edge === index && ids.includes( one.id ) );
        Table.move( { type: "build_crew" , ship: ship.id } );
        return true;
      }
      case "choose_pirate": Table.move( { type: "choose" , choice: Table.view.legal.choice.id , hex: index } ); return true;
      case "stow": this.stowAt( index ); return true;
      case "land_crew": Table.move( { type: "land_crew" , ship: this.sailing , hex: index } ); return true;
      case "board_crew": Table.move( { type: "board_crew" , ship: this.sailing , hex: index } ); return true;
      case "catch_fish": Table.move( { type: "catch_fish" , ship: this.sailing , hex: index } ); return true;
      case "deliver_fish": Table.move( { type: "deliver_fish" , ship: this.sailing } ); return true;
      case "deliver_spice": Table.move( { type: "deliver_spice" , ship: this.sailing } ); return true;
      case "settler_ship": {
        const ids = this.legal().settler_ships;
        const ship = this.ships().find( ( one ) => one.edge === index && ids.includes( one.id ) );
        Table.move( { type: "build_settler" , ship: ship.id } );
        return true;
      }
      case "ship_select": this.sailing = this.shipOn( index ); Table.render(); return true;
      case "ship_unselect": this.sailing = 0; Table.render(); return true;
      case "sail": Table.move( { type: "sail" , ship: this.sailing , edge: index } ); return true;
      case "land_settler": {
        const ship = this.sailing;
        this.sailing = 0;
        Table.move( { type: "land_settler" , ship: ship , vertex: index } );
        return true;
      }
      default: return false;
    }
  },

  // A build mode is left: forget a half-built ship.
  reset() { this.launching = -1; },

  modeHint( mode ) {
    if ( mode === "vessel" && this.launching >= 0 ) return I18n.get( "game.explorers.hint.scrap" );
    return [ "harbor_settlement" , "vessel" , "settler" , "crew" ].includes( mode ) ? I18n.get( "game.explorers.hint." + mode ) : "";
  },

  // The status once a ship has moved: building is over for the turn. In
  // Pirate Coves' setup each round says what it places.
  statusKey( key ) {
    if ( !this.on() ) return key;
    // Only Knights and Guilds has a card to play before the roll.
    if ( key === "roll_you" && !Cities.on() ) return "roll_you_cities";
    const explorers = Table.view.explorers;
    if ( explorers.round && key.startsWith( "setup" ) ) {
      const you = key.endsWith( "_you" ) ? "_you" : "";
      if ( explorers.round === 1 ) return ( explorers.for_neutral ? "setup_neutral_harbor" : "setup_harbor" ) + you;
      if ( explorers.round === 2 ) return ( explorers.for_neutral ? "setup_neutral" : Cities.on() ? "setup_inland_city" : "setup_inland" ) + you;
      if ( explorers.launch ) return "setup_launch" + you;
    }
    // With 5-6 players the paired player builds, then moves ships, too.
    if ( key.startsWith( "paired" ) ) return key.replace( "paired" , explorers.moving ? "paired_sailing" : "paired_voyage" );
    return explorers.moving && key.startsWith( "main" ) ? key.replace( "main" , "sailing" ) : key;
  },

  // What to do on a turn: build first, then move the ships.
  hint() {
    const legal = this.legal();
    if ( !legal ) return "";
    if ( this.sailing ) {
      const move = legal.fleet.find( ( one ) => one.ship === this.sailing );
      if ( move && move.left > 0 ) return " " + Table.fill( "game.explorers.hint.ship" , { mp: move.left } );
    }
    if ( !legal.fleet.length ) return "";
    return " " + I18n.get( Table.view.explorers.moving ? "game.explorers.hint.moving" : "game.explorers.hint.turn" );
  },

  // ---- the dock ----------------------------------------------------------------

  buttons( me ) {
    const legal = this.legal();
    const costs = Table.view.costs;
    if ( !legal ) return [];
    const list = [];
    list.push( Table.button( I18n.get( "game.explorers.dock.harbor" ) , ArtExplorers.piece( "harbor_settlement" , me.color ) ,
      { disabled: !legal.can_port , active: Table.mode === "harbor_settlement" , title: Table.costText( costs.port ) , click: () => Table.setMode( "harbor_settlement" ) } ) );
    list.push( Table.button( I18n.get( "game.explorers.dock.ship" ) , ArtExplorers.piece( "vessel" , me.color ) ,
      { disabled: !legal.can_ship , active: Table.mode === "vessel" , title: Table.costText( costs.ship ) + ( legal.scrap ? " " + I18n.get( "game.explorers.scrap_note" ) : "" ) , click: () => Table.setMode( "vessel" ) } ) );
    list.push( Table.button( I18n.get( "game.explorers.dock.settler" ) , ArtExplorers.piece( "settler" , me.color ) ,
      { disabled: !legal.can_settler , active: Table.mode === "settler" , title: Table.costText( costs.settler ) , click: () => Table.setMode( "settler" ) } ) );
    if ( this.pirates() ) {
      list.push( Table.button( I18n.get( "game.explorers.dock.crew" ) , ArtExplorers.piece( "crew" , me.color ) ,
        { disabled: !legal.can_crew , active: Table.mode === "crew" , title: Table.costText( costs.crew ) , click: () => Table.setMode( "crew" ) } ) );
    }
    if ( this.fish() ) {
      list.push( Table.button( I18n.get( "game.explorers.dock.net" ) , ArtExplorers.icon( "mission_fish" ) ,
        { disabled: !legal.can_net , title: I18n.get( "game.explorers.net_title" ) , click: () => Table.move( { type: "cast_net" } ) } ) );
    }
    if ( this.friends( Table.view.you ).some( ( farm ) => farm.perk === "fast_gold" ) ) {
      list.push( Table.button( I18n.get( "game.explorers.dock.sell" ) , ArtExplorers.icon( "perk_fast_gold" ) ,
        { disabled: !legal.can_sell , title: I18n.get( "game.explorers.sell_title" ) , click: () => this.sellDialog() } ) );
    }
    const move = legal.fleet.find( ( one ) => one.ship === this.sailing );
    if ( move ) {
      list.push( Table.button( I18n.get( "game.explorers.dock.boost" ) , "bi-wind" ,
        { disabled: !move.can_boost , title: I18n.get( "game.explorers.boost_title" ) , click: () => Table.move( { type: "boost_ship" , ship: this.sailing } ) } ) );
      if ( this.pirates() ) {
        list.push( Table.button( I18n.get( "game.explorers.dock.chase" ) , ArtExplorers.icon( "pirate_ship" ) ,
          { disabled: !move.can_chase , title: this.chaseTitle() , click: () => Table.move( { type: "chase_pirate" , ship: this.sailing } ) } ) );
      }
    }
    return list;
  },

  // What chases a pirate away: a 6, and the faces of farms with a crew.
  chaseTitle() {
    const faces = this.friends( Table.view.you ).filter( ( farm ) => farm.face ).map( ( farm ) => farm.face ).sort();
    return I18n.get( "game.explorers.chase_title" ) + faces.map( ( face ) => " " + Table.fill( "game.explorers.chase_also" , { face: face } ) ).join( "" );
  },

  // One card to the bank for a gold, at a farm that buys.
  sellDialog() {
    const legal = this.legal();
    if ( !legal || !legal.can_sell ) return;
    const hand = Table.player( Table.view.you ).hand || [];
    const buttons = Table.resources().map( ( name , i ) => {
      const button = Dom.el( "button" , { class: "btn btn-outline-primary" , attrs: { type: "button" } , children: [ Table.named( name ) ] ,
        on: { click: async () => { if ( await Table.move( { type: "sell_card" , resource: name } ) ) Table.close(); } } } );
      button.disabled = !hand[ i ];
      return button;
    } );
    Table.dialog( I18n.get( "game.explorers.sell_heading" ) , [
      Dom.el( "p" , { text: Table.fill( "game.explorers.sell_hint" , { n: legal.sales } ) } ),
      Dom.el( "div" , { class: "d-flex flex-wrap gap-2" , children: buttons } ),
    ] , [ { label: I18n.get( "game.dialog.cancel" ) , tone: "btn-outline-secondary" } ] );
  },

  // ---- the board ----------------------------------------------------------------

  // The back of a face-down hex, by the stack it is dealt from.
  hiddenTile( hex ) { return hex.region === 2 ? "hidden_south" : "hidden_north"; },

  // Each ship along its side, side by side where two share one, with what
  // it carries; the one picked up is marked.
  drawShips( board , view , layer ) {
    const there = {};
    this.ships().forEach( ( ship ) => ( there[ ship.edge ] = there[ ship.edge ] || [] ).push( ship ) );
    Object.entries( there ).forEach( ( [ index , ships ] ) => {
      const edge = board.edges[ Number( index ) ];
      const [ ax , ay ] = Board.vertexPoint( board , edge.a );
      const [ bx , by ] = Board.vertexPoint( board , edge.b );
      const [ x , y ] = Board.shipPoint( board , edge );
      const angle = ArtExplorers.angle( bx - ax , by - ay );
      ships.forEach( ( ship , i ) => {
        const lane = ArtExplorers.lane( ships.length , i );
        const color = view.players[ ship.seat ].color;
        const picked = ship.id === this.sailing && ship.seat === view.you;
        const group = Board.place( ArtExplorers.vessel( color , ship.cargo || [] ) , x , y ,
          { class: "vessel" + ( picked ? " vessel-picked" : "" ) + ( ship.done ? " vessel-done" : "" ) } , ` rotate(${angle.toFixed( 2 )}) translate(0 ${lane}) scale(1.5)` );
        const cargo = ship.cargo || [];
        const crews = cargo.filter( ( piece ) => piece === "crew" ).length;
        const sacks = cargo.filter( ( piece ) => piece === "spice_sack" ).length;
        let text = Table.fill( sacks ? "game.explorers.ship_spice" + ( crews ? "_crew" : sacks === 1 ? "_one" : "" ) : cargo.includes( "settler" ) ? "game.explorers.ship_loaded" : cargo.includes( "fish_haul" ) ? "game.explorers.ship_fish" : crews ? "game.explorers.ship_crews" + ( crews === 1 ? "_one" : "" ) : "game.explorers.ship_empty" ,
          { name: Table.nameOf( ship.seat ) , n: sacks || crews } );
        if ( ship.done ) text += " " + I18n.get( "game.explorers.ship_done" );
        layer.appendChild( Board.titled( group , text ) );
      } );
    } );
  },

  // A settler, crews, a fish haul or spice waiting on a harbor settlement, at its
  // upper right.
  drawCargo( board , view , layer ) {
    board.vertices.forEach( ( vertex , index ) => {
      if ( !vertex.port || !( vertex.cargo || [] ).length || vertex.owner < 0 ) return;
      const [ x , y ] = Board.vertexPoint( board , index );
      const color = view.players[ vertex.owner ].color;
      vertex.cargo.forEach( ( piece , i ) => {
        const art = piece === "crew" ? ArtExplorers.crew( color ) : piece === "fish_haul" ? ArtExplorers.fishHaul() : piece === "spice_sack" ? ArtExplorers.spiceSack() : ArtExplorers.settler( color );
        const group = Board.place( art , x + 13 + i * 8 , y - 13 , { class: "harbor-cargo" } , " scale(0.9)" );
        const key = piece === "crew" ? "waiting_crew" : piece === "fish_haul" ? "waiting_fish" : piece === "spice_sack" ? "waiting_spice" : "waiting";
        layer.appendChild( Board.titled( group , Table.fill( "game.explorers." + key , { name: Table.nameOf( vertex.owner ) } ) ) );
      } );
    } );
  },

  // Pirate Coves: a lair on each gold field found, face down with its crews
  // until captured; then the crews still there beside the number token.
  drawLairs( board , view , layer ) {
    ( view.explorers.lairs || [] ).forEach( ( lair ) => {
      const hex = board.hexes[ lair.hex ];
      const colors = ( lair.crews || [] ).map( ( seat ) => view.players[ seat ].color );
      const names = ( lair.crews || [] ).map( ( seat ) => Table.nameOf( seat ) ).join( ", " );
      const art = lair.captured ? ArtExplorers.crewRowOf( colors ) : ArtExplorers.lair( null , colors );
      if ( lair.captured && !colors.length ) return;
      const group = Board.place( art , Board.px( hex.x ) , Board.py( hex.y ) , { class: "lair" } );
      let text = I18n.get( lair.captured ? "game.explorers.lair_captured" : lair.taken ? "game.explorers.lair_taken" : "game.explorers.lair" );
      if ( names ) text += " " + Table.fill( "game.explorers.lair_crews" , { names: names } );
      layer.appendChild( Board.titled( group , text ) );
    } );
  },

  // A shoal or the Guildhall, face up on the sea: its tile, by scene. Other
  // sea hexes are plain sea, drawn by Board; null for those.
  seaTile( hex , scene ) {
    if ( hex.council ) return "council-0";
    if ( hex.shoal ) return "shoal-" + ( scene % 3 );
    return null;
  },

  // Shoal Runs: each shoal's die face at its left and a haul on it at its
  // right (ArtExplorers.shoalSpots).
  drawFish( board , view , layer ) {
    const spots = ArtExplorers.shoalSpots;
    const hauls = new Set( view.explorers.hauls || [] );
    board.hexes.forEach( ( hex , index ) => {
      if ( !hex.shoal ) return;
      const x = Board.px( hex.x );
      const y = Board.py( hex.y );
      const scale = spots.die.half / 18;
      const die = Art.rect( -18 , -18 , 36 , 36 , "#e0c792" , 'rx="8"' ) + Art.rect( -18 , -18 , 36 , 33.5 , "#fff4d6" , 'rx="8"' )
        + Art.spots[ hex.shoal ].map( ( i ) => Art.circle( ( i % 3 - 1 ) * 9.2 , ( Math.floor( i / 3 ) - 1 ) * 9.2 , 3.3 , Art.ink ) ).join( "" );
      layer.appendChild( Board.titled( Board.place( die , x + spots.die.x , y + spots.die.y , { class: "shoal-die" } , ` scale(${scale.toFixed( 3 )})` ) ,
        Table.fill( "game.explorers.shoal" , { face: hex.shoal } ) ) );
      if ( !hauls.has( index ) ) return;
      const haul = ArtExplorers.pieceHalf.fish_haul;
      const fit = Math.min( spots.haul.halfX / haul.x , spots.haul.halfY / haul.y );
      layer.appendChild( Board.titled( Board.place( ArtExplorers.fishHaul() , x + spots.haul.x , y + spots.haul.y , { class: "fish-haul" } , ` scale(${fit.toFixed( 3 )})` ) ,
        I18n.get( "game.explorers.haul" ) ) );
    } );
  },

  // Spice Trails: each farm's perk in its middle, and below it the crews
  // there and the sacks left.
  drawFarms( board , view , layer ) {
    this.farms().forEach( ( farm ) => {
      const hex = board.hexes[ farm.hex ];
      const colors = farm.crews.map( ( seat ) => view.players[ seat ].color );
      const perk = { swift: "perk_swift" , pirate: "perk_pirate" , fast_gold: "perk_fast_gold" }[ farm.perk ];
      const group = Board.place( ArtExplorers.perkMarker( perk , farm.face || 0 ) + ArtExplorers.farmRow( colors , farm.sacks ) , Board.px( hex.x ) , Board.py( hex.y ) , { class: "spice-farm" } );
      let text = I18n.get( "game.explorers.farm" ) + " " + this.perkText( farm );
      if ( colors.length ) text += " " + Table.fill( "game.explorers.lair_crews" , { names: farm.crews.map( ( seat ) => Table.nameOf( seat ) ).join( ", " ) } );
      layer.appendChild( Board.titled( group , text ) );
    } );
  },

  // The pirate ship at sea, in its captain's color.
  drawPirate( board , view , layer ) {
    const explorers = view.explorers;
    if ( !( explorers.pirate >= 0 ) || !( explorers.captain >= 0 ) ) return;
    const hex = board.hexes[ explorers.pirate ];
    const group = Board.place( ArtExplorers.pirateShip( view.players[ explorers.captain ].color ) , Board.px( hex.x ) , Board.py( hex.y ) , { class: "robber" } , " scale(1.3)" );
    layer.appendChild( Board.titled( group , Table.fill( "game.explorers.pirate_of" , { name: Table.nameOf( explorers.captain ) } ) ) );
  },

  // Pirate Coves' setup: the marked corners a harbor settlement starts on.
  drawStarts( board , view , layer ) {
    if ( view.explorers.round !== 1 ) return;
    ( view.explorers.starts || [] ).forEach( ( index ) => {
      const vertex = board.vertices[ index ];
      if ( vertex.owner >= 0 || vertex.neutral ) return;
      const [ x , y ] = Board.vertexPoint( board , index );
      layer.appendChild( Board.titled( Board.node( "circle" , { class: "start-mark" , cx: x , cy: y , r: 7 } ) , I18n.get( "game.explorers.start_mark" ) ) );
    } );
  },

  // ---- the players panel -------------------------------------------------------

  stats( player , seat ) {
    if ( !this.on() ) return [];
    const fleet = this.ships().filter( ( ship ) => ship.seat === seat ).length;
    const list = [
      [ ArtExplorers.piece( "vessel" , player.color ) , Table.fill( "game.explorers.fleet" + ( fleet === 1 ? "_one" : "" ) , { n: fleet , left: player.ships || 0 } ) , false ],
      [ ArtExplorers.piece( "settler" , player.color ) , Table.fill( "game.explorers.settlers" + ( player.settlers === 1 ? "_one" : "" ) , { n: player.settlers || 0 } ) , false ],
      [ ArtExplorers.piece( "harbor_settlement" , player.color ) , Table.fill( "game.explorers.harbors" + ( player.ports === 1 ? "_one" : "" ) , { n: player.ports || 0 } ) , false ],
    ];
    if ( this.pirates() ) {
      const explorers = Table.view.explorers;
      const space = ( explorers.track || [] )[ seat ] || 0;
      list.push( [ ArtExplorers.piece( "crew" , player.color ) , Table.fill( "game.explorers.crews" + ( player.crews === 1 ? "_one" : "" ) , { n: player.crews || 0 } ) , false ] );
      if ( this.lairs() ) list.push( [ ArtExplorers.icon( "mission_lairs" ) , Table.fill( "game.explorers.track" , { n: space , max: 7 } ) , false ] );
      if ( this.lairs() && explorers.scourge === seat ) list.push( [ ArtExplorers.icon( "bonus_lairs" ) , I18n.get( "game.explorers.scourge" ) , true ] );
      if ( this.fish() ) {
        list.push( [ ArtExplorers.icon( "mission_fish" ) , Table.fill( "game.explorers.fish_track" , { n: ( explorers.fish || [] )[ seat ] || 0 , max: 7 } ) , false ] );
        if ( explorers.fisher === seat ) list.push( [ ArtExplorers.icon( "bonus_fish" ) , I18n.get( "game.explorers.fisher" ) , true ] );
      }
      if ( this.spices() ) {
        list.push( [ ArtExplorers.icon( "mission_spices" ) , Table.fill( "game.explorers.spice_track" , { n: ( explorers.spice || [] )[ seat ] || 0 , max: 7 } ) , false ] );
        if ( explorers.merchant === seat ) list.push( [ ArtExplorers.icon( "bonus_spices" ) , I18n.get( "game.explorers.merchant" ) , true ] );
        this.friends( seat ).forEach( ( farm ) => list.push( [ ArtExplorers.icon( "perk_" + farm.perk ) , this.perkText( farm ) , false ] ) );
      }
    }
    return list;
  },

  // ---- the log -------------------------------------------------------------------

  logLine( entry , values ) {
    if ( !this.on() ) return null;
    const args = entry.args || {};
    const say = ( key , more ) => Table.fill( "game.explorers.log." + key , Object.assign( {} , values , more || {} ) );
    switch ( entry.kind ) {
      case "build_harbor": return say( "build_harbor" );
      case "build_vessel": return say( args.scrapped !== undefined ? "build_vessel_scrap" : "build_vessel" );
      case "build_settler": return say( args.ship ? "build_settler_ship" : "build_settler" );
      case "sail": return say( args.mp === 1 ? "sail_one" : "sail" , { mp: args.mp } ) + ( args.tribute !== undefined ? " " + say( "tribute" , { target: Table.nameOf( args.tribute ) } ) : "" );
      case "boost_ship": return say( "boost_ship" );
      case "load": return say( args.cargo === "crew" ? "load_crew" : args.cargo === "fish_haul" ? "load_fish" : args.cargo === "spice_sack" ? "load_spice" : "load" );
      case "unload": return say( args.cargo === "crew" ? "unload_crew" : args.cargo === "fish_haul" ? "unload_fish" : args.cargo === "spice_sack" ? "unload_spice" : "unload" );
      case "cast_net": return say( args.hex >= 0 ? "cast_net" : "cast_net_none" , { face: args.face } );
      case "catch_fish": return say( "catch_fish" );
      case "deliver_fish": return say( "deliver_fish" );
      case "fish_scared": return say( "fish_scared" );
      case "befriend": return say( "befriend" , { perk: this.perkText( args ) } );
      case "deliver_spice": return say( args.sacks === 1 ? "deliver_spice_one" : "deliver_spice" , { n: args.sacks } );
      case "sell_card": return say( "sell_card" , { resource: Table.word( args.resource ) } );
      case "land_settler": return say( "land_settler" );
      case "build_crew": return say( args.ship ? "build_crew_ship" : "build_crew" );
      case "land_crew": return say( "land_crew" , { n: args.crews } );
      case "lair_taken": return say( "lair_taken" );
      case "board_crew": return say( "board_crew" );
      case "lair_captured": return say( "lair_captured" , { names: ( args.seats || [] ).map( ( seat ) => Table.nameOf( seat ) ).join( ", " ) , gold: args.gold } );
      case "hero_roll": return say( "hero_roll" , { rolls: Object.entries( args.rolls || {} ).map( ( [ seat , roll ] ) => Table.fill( "game.explorers.log.hero_score" , { name: Table.nameOf( Number( seat ) ) , face: roll[ 0 ] , total: roll[ 1 ] } ) ).join( ", " ) } );
      case "hero": return say( "hero" , { number: args.number } );
      case "progress": return say( args.mission === "fish" ? "progress_fish" : args.mission === "spices" ? "progress_spice" : "progress" , { n: args.space } );
      case "pirate_ship": return say( args.home !== undefined ? "pirate_ship_home" : "pirate_ship" , { target: args.home !== undefined ? Table.nameOf( args.home ) : "" } );
      case "steal_gold": return say( "steal_gold" , { target: Table.nameOf( args.target ) } );
      case "chase": return say( args.won ? "chase_won" : "chase_lost" , { face: args.face , target: Table.nameOf( args.target ) } );
      case "field_gold": return say( "field_gold" , { gains: Object.entries( args.gold || {} ).map( ( [ seat , n ] ) => Table.fill( "game.explorers.log.gold_gain" , { name: Table.nameOf( Number( seat ) ) , n: n } ) ).join( ", " ) } );
      case "place_neutral": return say( args.harbor ? "place_neutral_harbor" : "place_neutral" );
      case "compensation": return say( "compensation" , { gold: args.gold || 1 } );
      case "explore": {
        const terrain = I18n.get( "game.terrain." + args.terrain );
        if ( args.lair ) return say( "explore_lair" , { terrain: terrain , gold: args.gold || 2 } );
        if ( args.terrain === "fish_shoal" ) return say( "explore_shoal" , { face: args.shoal || "" , gold: args.gold || 2 } );
        if ( args.perk ) return say( "explore_farm" , { gold: args.gold || 2 } );
        if ( args.gold ) return say( "explore_sea" , { terrain: terrain , gold: args.gold } );
        const more = { terrain: terrain , number: args.number || "" , resource: args.resource ? Table.word( args.resource ) : "" };
        if ( !args.number ) return say( args.resource ? "explore_plain" : "explore_none" , more );
        return say( args.resource ? "explore_land" : "explore_land_none" , more );
      }
      default: return null;
    }
  },
};
