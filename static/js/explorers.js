// What the Landfall scenario (options.scenario "land_ho", view.explorers)
// adds to the table; js/table.js and js/board.js ask for each part: the
// face-down hexes, the ships on the sides with what they carry, harbor
// settlements and the settlers on them, the neutral starts of a 2-player
// game, the builds in the dock, picking a ship and where it goes, and the
// log lines only it writes. In any other game view.explorers is missing and
// nothing here shows.
const Explorers = {
  // The id of the ship picked up to move, or 0.
  sailing: 0,
  // While building a ship with none in stock: the side it goes on, until the
  // ship to take off the board is picked; -1 otherwise.
  launching: -1,

  on() { return Boolean( Table.view && Table.view.explorers ); },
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
      ( groups[ title ] = groups[ title ] || [] ).push( reach.edge );
    } );
    Object.entries( groups ).forEach( ( [ title , spots ] ) => list.push( { kind: "edge" , act: "sail" , spots: spots , title: title } ) );
    const ship = this.ship( chosen.ship );
    const key = ship && ( ship.cargo || [] ).length ? "unload" : "load";
    if ( chosen.transfers.length ) list.push( { kind: "vertex" , act: "transfer" , spots: chosen.transfers , title: I18n.get( "game.explorers.title." + key ) } );
    if ( chosen.landings.length ) list.push( { kind: "vertex" , act: "land_settler" , spots: chosen.landings , title: I18n.get( "game.explorers.title.land" ) } );
    return list;
  },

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
      case "settler_ship": {
        const ids = this.legal().settler_ships;
        const ship = this.ships().find( ( one ) => one.edge === index && ids.includes( one.id ) );
        Table.move( { type: "build_settler" , ship: ship.id } );
        return true;
      }
      case "ship_select": this.sailing = this.shipOn( index ); Table.render(); return true;
      case "ship_unselect": this.sailing = 0; Table.render(); return true;
      case "sail": Table.move( { type: "sail" , ship: this.sailing , edge: index } ); return true;
      case "transfer": Table.move( { type: "transfer" , ship: this.sailing , vertex: index } ); return true;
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
    return [ "harbor_settlement" , "vessel" , "settler" ].includes( mode ) ? I18n.get( "game.explorers.hint." + mode ) : "";
  },

  // The status once a ship has moved: building is over for the turn.
  statusKey( key ) {
    if ( !this.on() ) return key;
    if ( key === "roll_you" ) return "roll_you_cities";
    return Table.view.explorers.moving && key.startsWith( "main" ) ? key.replace( "main" , "sailing" ) : key;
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
    const move = legal.fleet.find( ( one ) => one.ship === this.sailing );
    if ( move ) {
      list.push( Table.button( I18n.get( "game.explorers.dock.boost" ) , "bi-wind" ,
        { disabled: !move.can_boost , title: I18n.get( "game.explorers.boost_title" ) , click: () => Table.move( { type: "boost_ship" , ship: this.sailing } ) } ) );
    }
    return list;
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
        let text = Table.fill( ( ship.cargo || [] ).length ? "game.explorers.ship_loaded" : "game.explorers.ship_empty" , { name: Table.nameOf( ship.seat ) } );
        if ( ship.done ) text += " " + I18n.get( "game.explorers.ship_done" );
        layer.appendChild( Board.titled( group , text ) );
      } );
    } );
  },

  // A settler waiting on a harbor settlement, at its upper right.
  drawCargo( board , view , layer ) {
    board.vertices.forEach( ( vertex , index ) => {
      if ( !vertex.port || !( vertex.cargo || [] ).length || vertex.owner < 0 ) return;
      const [ x , y ] = Board.vertexPoint( board , index );
      const group = Board.place( ArtExplorers.settler( view.players[ vertex.owner ].color ) , x + 13 , y - 13 , { class: "harbor-cargo" } , " scale(0.9)" );
      layer.appendChild( Board.titled( group , Table.fill( "game.explorers.waiting" , { name: Table.nameOf( vertex.owner ) } ) ) );
    } );
  },

  // ---- the players panel -------------------------------------------------------

  stats( player , seat ) {
    if ( !this.on() ) return [];
    const fleet = this.ships().filter( ( ship ) => ship.seat === seat ).length;
    return [
      [ ArtExplorers.piece( "vessel" , player.color ) , Table.fill( "game.explorers.fleet" + ( fleet === 1 ? "_one" : "" ) , { n: fleet , left: player.ships || 0 } ) , false ],
      [ ArtExplorers.piece( "settler" , player.color ) , Table.fill( "game.explorers.settlers" + ( player.settlers === 1 ? "_one" : "" ) , { n: player.settlers || 0 } ) , false ],
      [ ArtExplorers.piece( "harbor_settlement" , player.color ) , Table.fill( "game.explorers.harbors" + ( player.ports === 1 ? "_one" : "" ) , { n: player.ports || 0 } ) , false ],
    ];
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
      case "sail": return say( args.mp === 1 ? "sail_one" : "sail" , { mp: args.mp } );
      case "boost_ship": return say( "boost_ship" );
      case "load": return say( "load" );
      case "unload": return say( "unload" );
      case "land_settler": return say( "land_settler" );
      case "compensation": return say( "compensation" , { gold: args.gold || 1 } );
      case "explore": {
        const terrain = I18n.get( "game.terrain." + args.terrain );
        if ( args.gold ) return say( "explore_sea" , { terrain: terrain , gold: args.gold } );
        const more = { terrain: terrain , number: args.number || "" , resource: args.resource ? Table.word( args.resource ) : "" };
        if ( !args.number ) return say( args.resource ? "explore_plain" : "explore_none" , more );
        return say( args.resource ? "explore_land" : "explore_land_none" , more );
      }
      default: return null;
    }
  },
};
