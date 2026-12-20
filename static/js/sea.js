// What a sea map adds to the table (js/table.js, which asks for each part): the
// ship, harbor and great work buttons, the gold choice, the panel under the
// players with the map's own rules and numbers, and the log lines only a sea
// map writes. On a base board view.map is missing and nothing here shows.
const Sea = {
  // The ship a move starts from, and the harbor being placed ("wood", ...,
  // or "any"), while their mode is on.
  from: -1,
  holding: "",

  map() { return Table.view ? Table.view.map : null; },

  // A key's sea wording on a sea map: "longest road" is a route there.
  key( key ) { return this.map() ? key + "_sea" : key; },

  workName( id ) { return I18n.get( "game.sea.works." + id ); },
  work( id ) { return ( Table.view.works || [] ).find( ( one ) => one.id === id ); },

  // ---- picking on the map --------------------------------------------------

  // Roads and ships together, for the setup and the free ones. A side that
  // could take either asks which.
  routePicks( legal ) {
    const both = legal.roads.filter( ( edge ) => legal.ships.includes( edge ) );
    const only = ( list ) => list.filter( ( edge ) => !both.includes( edge ) );
    return [
      { kind: "edge" , act: "build_road" , spots: only( legal.roads ) },
      { kind: "edge" , act: "build_ship" , spots: only( legal.ships ) },
      { kind: "edge" , act: "build_route" , spots: both },
      // A free road may mend a damaged one instead.
      { kind: "edge" , act: "repair_road" , spots: legal.repairs || [] },
    ];
  },

  // The spots of this file's own modes.
  picks( mode , legal ) {
    switch ( mode ) {
      case "ship": return [ { kind: "edge" , act: "build_ship" , spots: legal.ships } ];
      case "move_ship": {
        const move = legal.ship_moves.find( ( one ) => one.from === this.from );
        if ( !move ) return [ { kind: "edge" , act: "pick_ship" , spots: legal.ship_moves.map( ( one ) => one.from ) } ];
        return [ { kind: "edge" , act: "move_ship" , spots: move.to } ];
      }
      case "harbor": return [ { kind: "edge" , act: "place_harbor" , spots: legal.harbors } ];
      default: return [];
    }
  },

  // A press on one of them.
  pick( act , index ) {
    switch ( act ) {
      case "build_ship": Table.move( { type: "build_ship" , edge: index } ); break;
      case "build_route": this.routeDialog( index ); break;
      case "move_pirate": Table.move( { type: "move_pirate" , hex: index } ); break;
      case "move_ship": Table.move( { type: "move_ship" , from: this.from , edge: index } ); break;
      case "place_harbor": Table.move( { type: "place_harbor" , edge: index , resource: this.holding } ); break;
      case "pick_ship":
        this.from = index;
        Table.render();
        break;
      default: break;
    }
  },

  // What the status line adds while a mode is on.
  modeHint( mode ) {
    if ( mode === "move_ship" ) return I18n.get( this.from < 0 ? "game.dock.pick_ship" : "game.dock.pick_ship_to" );
    if ( mode === "harbor" ) return Table.fill( "game.dock.pick_harbor" , { harbor: Table.harborName( this.holding ) } );
    return I18n.get( "game.dock.pick_spot" );
  },

  // ---- the dock ------------------------------------------------------------

  shipButton( legal , costs , me ) {
    return Table.button( I18n.get( "game.dock.ship" ) , ArtSea.piece( "ship" , me.color ) , { disabled: !legal.can_ship , active: Table.mode === "ship" ,
      title: Table.costText( costs.ship ) , click: () => Table.setMode( "ship" ) } );
  },

  // The rest show only while there is something to do with them.
  buttons( legal , me ) {
    const list = [];
    if ( legal.ship_moves.length ) {
      list.push( Table.button( I18n.get( "game.dock.move_ship" ) , "bi-arrows-move" , { active: Table.mode === "move_ship" , click: () => Table.setMode( "move_ship" ) } ) );
    }
    if ( ( me.harbors || [] ).length ) {
      list.push( Table.button( I18n.get( "game.dock.harbor" ) , ArtSea.harbor( me.harbors[ 0 ] ) , { disabled: !legal.harbors.length , active: Table.mode === "harbor" ,
        title: legal.harbors.length ? "" : I18n.get( "game.sea.no_harbor_spot" ) , click: () => this.harborMode( me.harbors ) } ) );
    }
    if ( legal.works.length ) list.push( Table.button( I18n.get( "game.dock.claim_work" ) , ArtSea.icon( legal.works[ 0 ] ) , { tone: "btn-warning" , click: () => this.workDialog() } ) );
    if ( me.work ) {
      const work = this.work( me.work );
      list.push( Table.button( this.workName( me.work ) , ArtSea.icon( me.work ) , { disabled: !legal.can_work ,
        title: Table.costText( work.cost ) , click: () => Table.move( { type: "build_work" } ) } ) );
    }
    return list;
  },

  // Which harbor to place, when more than one kind is held.
  harborMode( held ) {
    const kinds = held.filter( ( name , i ) => held.indexOf( name ) === i );
    const choose = ( name ) => {
      this.holding = name;
      Table.setMode( "harbor" );
    };
    if ( Table.mode === "harbor" || kinds.length === 1 ) {
      choose( kinds[ 0 ] );
      return;
    }
    this.choices( "game.dialog.harbor_heading" , "game.dialog.harbor_hint" , kinds.map( ( name ) => ( {
      icon: ArtSea.harbor( name ) , text: Table.harborName( name ) , click: () => {
        choose( name );
        return true;
      },
    } ) ) );
  },

  // ---- dialogs -------------------------------------------------------------

  // One button per choice; a click that comes back true closes the dialog.
  choices( heading , hint , list ) {
    let mine = 0;
    Table.dialog( I18n.get( heading ) , [
      Dom.el( "p" , { text: I18n.get( hint ) } ),
      Dom.el( "div" , { class: "d-flex flex-column gap-2" , children: list.map( ( choice ) => Dom.el( "button" , {
        class: "btn btn-outline-primary d-flex align-items-center gap-2" , attrs: { type: "button" } ,
        children: [ choice.icon , Dom.el( "span" , { class: "me-auto text-start" , text: choice.text } ) , choice.more ].filter( Boolean ) ,
        on: { click: async () => { if ( await choice.click() && Table.dialogs === mine ) Table.close(); } } ,
      } ) ) } ),
    ] , [ { label: I18n.get( "game.dialog.cancel" ) , tone: "btn-outline-secondary" } ] );
    mine = Table.dialogs;
  },

  routeDialog( edge ) {
    const color = Table.mine().color;
    this.choices( "game.dialog.route_heading" , "game.dialog.route_hint" , [
      { icon: Art.piece( "road" , color ) , text: I18n.get( "game.pieces.road" ) , click: () => Table.move( { type: "build_road" , edge: edge } ) },
      { icon: ArtSea.piece( "ship" , color ) , text: I18n.get( "game.pieces.ship" ) , click: () => Table.move( { type: "build_ship" , edge: edge } ) },
    ] );
  },

  workDialog() {
    this.choices( "game.dialog.work_heading" , "game.dialog.work_hint" , Table.view.legal.works.map( ( id ) => ( {
      icon: ArtSea.icon( id ) , text: this.workName( id ) , more: Table.resChips( this.work( id ).cost ) ,
      click: () => Table.move( { type: "claim_work" , work: id } ),
    } ) ) );
  },

  goldDialog() {
    const choice = Table.view.legal.choice;
    const total = choice.count;
    let send = null;
    const counter = Dom.el( "p" , { class: "small text-body-secondary mb-0" } );
    const update = ( counts ) => {
      const chosen = TradePlan.total( counts );
      counter.textContent = Table.fill( "game.dialog.chosen" , { n: chosen , total: total } );
      if ( send ) send.disabled = chosen !== total;
    };
    const picker = Table.picker( Table.view.bank.map( ( n ) => Math.min( n , total ) ) , null , update );
    update( picker.counts );
    Table.dialog( I18n.get( "game.dialog.gold_heading" ) , [
      Dom.el( "p" , { text: Table.fill( "game.dialog.gold_hint" + ( total === 1 ? "_one" : "" ) , { count: total } ) } ), picker.node, counter,
    ] , [
      { label: I18n.get( "game.dialog.cancel" ) , tone: "btn-outline-secondary" },
      { label: I18n.get( "game.dialog.take_button" ) , bind: ( button ) => { send = button; update( picker.counts ); } ,
        click: () => Table.move( { type: "choose" , choice: choice.id , want: picker.counts } ) },
    ] );
  },

  // ---- the players panel ---------------------------------------------------

  // What a player has beyond the base game, as [ icon , text ]; an icon is a
  // Bootstrap icon's name or a picture.
  stats( player ) {
    const map = this.map();
    const list = [];
    if ( !map ) return list;
    const add = ( icon , key , n ) => list.push( [ icon , Table.fill( "game.players." + key , { n: n } ) ] );
    if ( !map.army ) add( "bi-shield" , "warships" , player.warships || 0 );
    if ( map.id === "weavers" ) add( ArtSea.icon( "cloth" ) , "cloth" , player.cloth || 0 );
    if ( player.finds ) add( "bi-star" , "finds" , player.finds );
    if ( player.harbors ) add( ArtSea.harbor( player.harbors[ 0 ] ) , "harbors" , player.harbors.map( ( name ) => Table.harborName( name ) ).join( ", " ) );
    if ( player.work ) list.push( [ ArtSea.icon( player.work ) , Table.fill( "game.players.work" , { work: this.workName( player.work ) , n: player.work_level || 0 } ) ] );
    return list;
  },

  // Two maps play another way with Cities & Knights, which has no development
  // cards, and with Raider Coast, which has its own.
  rulesKey( id ) {
    const other = Table.view.cities ? "_cities" : Table.view.siege ? "_barbarians" : "";
    return "game.sea.rules." + id + ( [ "castaways" , "corsairs" ].includes( id ) ? other : "" );
  },

  // The map's name, its rules in a line or two, and its own numbers.
  renderPanel() {
    const holder = Dom.get( "play-map" );
    const view = Table.view;
    const map = this.map();
    Dom.show( holder , Boolean( map ) );
    if ( !map ) {
      Dom.clear( holder );
      return;
    }
    const rows = [
      Dom.el( "div" , { class: "fw-semibold" , text: I18n.get( "games.maps." + map.id ) } ),
      Dom.el( "div" , { class: "small text-body-secondary" , text: Table.fill( this.rulesKey( map.id ) , { points: view.options.win_points } ) } ),
    ];
    const row = ( icon , text , more ) => Dom.el( "li" , { class: "d-flex flex-wrap align-items-center gap-2" , children: [ icon , Dom.el( "span" , { class: "me-auto" , text: text } ) , more ].filter( Boolean ) } );
    const swatch = ( seat ) => Dom.el( "span" , { class: "seat-swatch seat-color-" + view.players[ seat ].color , attrs: { "aria-hidden": "true" } } );
    const lines = [];
    if ( view.board.villages && view.board.villages.length ) {
      const left = view.board.villages.filter( ( village ) => village.cloth > 0 ).length;
      lines.push( row( ArtSea.icon( "cloth" ) , Table.fill( "game.sea.cloth_stock" , { n: view.cloth_stock } ) ) );
      lines.push( row( ArtSea.icon( "cloth" ) , Table.fill( "game.sea.villages_left" , { n: left , total: view.board.villages.length } ) ) );
    }
    ( view.board.strongholds || [] ).forEach( ( hold ) => lines.push( row( swatch( hold.seat ) ,
      hold.lairs ? Table.fill( "game.sea.stronghold" , { name: Table.nameOf( hold.seat ) , n: hold.lairs } ) : Table.fill( "game.sea.stronghold_won" , { name: Table.nameOf( hold.seat ) } ) ) ) );
    ( view.works || [] ).forEach( ( work ) => {
      const owner = work.owner >= 0 ? Table.fill( "game.sea.work_owner" , { name: Table.nameOf( work.owner ) , n: work.level } ) : I18n.get( "game.sea.need." + work.id );
      lines.push( Dom.el( "li" , { class: "sea-work" , children: [
        row( ArtSea.icon( work.id ) , this.workName( work.id ) , Table.resChips( work.cost ) ),
        Dom.el( "div" , { class: "d-flex align-items-center gap-2 text-body-secondary" , children: [ work.owner >= 0 ? swatch( work.owner ) : null , Dom.el( "span" , { text: owner } ) ].filter( Boolean ) } ),
      ] } ) );
    } );
    if ( lines.length ) rows.push( Dom.el( "ul" , { class: "list-unstyled small mb-0 d-flex flex-column gap-1" , children: lines } ) );
    Dom.swap( holder , ...rows );
  },

  // ---- the log -------------------------------------------------------------

  // A sea move's line, or null for a kind this file does not know. values has
  // the mover's name already.
  logLine( entry , values ) {
    const args = entry.args || {};
    const secret = entry.private || {};
    const say = ( key , more ) => Table.fill( "game.log." + key , Object.assign( {} , values , more || {} ) );
    switch ( entry.kind ) {
      case "build_ship":
      case "move_pirate":
      case "warship":
      case "stronghold":
      case "fleet_gone": return say( entry.kind );
      // Leaving a river costs gold (River Crossings).
      case "move_ship": return args.gold ? say( "move_ship_river" , { gold: args.gold } ) : say( entry.kind );
      case "take_gold": return say( "take_gold" , { cards: Table.resText( args.got ) } );
      case "island_bonus": return say( "island_bonus" , { points: args.points } );
      case "steal_cloth": return say( "steal_cloth" , { target: Table.nameOf( args.target ) } );
      case "discover": {
        const terrain = I18n.get( "game.terrain." + args.terrain ) + ( args.number ? " " + args.number : "" );
        return say( args.resource ? "discover_found" : "discover" , { terrain: terrain , resource: args.resource ? Table.word( args.resource ) : "" } );
      }
      case "find":
        if ( secret.card ) return say( "find_card_private" , { card: I18n.get( "game.cards." + secret.card ) } );
        return say( "find_" + args.find + ( args.find === "card" && Table.view.cities ? "_cities" : "" ) , { harbor: args.harbor ? Table.harborName( args.harbor ) : "" } );
      case "place_harbor": return say( "place_harbor" , { harbor: Table.harborName( args.harbor ) } );
      case "village": return say( "village" , { number: args.number } );
      case "cloth": return say( "cloth" , { number: args.number , names: args.seats.map( ( seat ) => Table.nameOf( seat ) ).join( ", " ) } );
      case "villages_empty": return say( "villages_empty" , { count: args.count } );
      case "claim_work": return say( "claim_work" , { work: this.workName( args.work ) } );
      case "build_work": return say( "build_work" , { work: this.workName( args.work ) , level: args.level } );
      case "fleet": return say( "fleet" , { strength: args.strength } );
      case "raid":
        if ( secret.lost ) return say( "raid_lost_private" , { strength: args.strength , warships: args.warships , cards: Table.resText( secret.lost ) } );
        return say( "raid_" + args.result , { strength: args.strength , warships: args.warships , count: args.count } );
      case "assault": return say( "assault_" + args.result , { strength: args.strength , warships: args.warships , lairs: args.lairs } );
      default: return null;
    }
  },
};
