// What Cities & Knights adds to the table (js/table.js, which asks for each
// part): the knight, wall and improvement buttons, the progress cards, every
// choice the expansion puts to a player, the panel with the barbarians, and
// the log lines only it writes. In any other game view.cities is missing and
// nothing here shows.
const Cities = {
  tracks: [ "science" , "trade" , "politics" ],
  // The first step of a move in two: a knight's corner, an Invention's hex or
  // a raider's side.
  from: -1,
  // The progress card being aimed on the map, one of legal.knights.cards.
  card: null,

  cards: {
    science: [ "alchemy" , "crane" , "engineering" , "invention" , "irrigation" , "medicine" , "mining" , "road_building" , "smithing" , "printing" ],
    trade: [ "commercial_harbor" , "guild_dues" , "merchant" , "merchant_fleet" , "resource_monopoly" , "trade_monopoly" ],
    politics: [ "constitution" , "diplomacy" , "encouragement" , "espionage" , "intrigue" , "sabotage" , "taxation" , "treason" , "wedding" ],
  },

  on() { return Boolean( Table.view && Table.view.cities ); },
  // What this seat may do beyond the base game, or null.
  legal() { return Table.view.legal ? Table.view.legal.knights : null; },
  // A text under game.cities that says something else where there are ships:
  // its own key with _sea on the end.
  atSea: [ "effect.city" , "effect.knight" , "effect.activate" , "hint.knight" , "hint.diplomacy" , "card_help.diplomacy" , "card_help.intrigue" , "card_help.merchant" , "no_robber" ],
  // The same on Raider Coast, where knights stand on sides and no fleet sails:
  // _coast.
  onCoast: [ "need_city" , "effect.knight" , "effect.activate" , "hint.knight" , "hint.intrigue" , "hint.taxation" , "card_help.invention" ,
    "card_help.intrigue" , "card_help.taxation" , "card_help.treason" , "log.knight_retreat" ],
  // And on the sea maps whose bandit, pirate or fleet works another way.
  mapText: {
    open: { "no_robber": "_open" },
    works: { "no_robber": "" , "effect.activate": "_calm" },
    corsairs: { "no_robber": "_fleet" , "effect.activate": "_fleet" , "hint.taxation": "_fleet" , "card_help.taxation": "_fleet" , "log.pirate_arrives": "_fleet" },
  },
  // Where an Explorers & Pirates scenario has its own: _voyage.
  onVoyage: [ "effect.activate" , "no_robber" , "card_help.merchant" , "card_help.medicine" , "hint.medicine" , "card_help.taxation" , "hint.taxation" ],
  text( key ) {
    if ( Traders.siege() && this.onCoast.includes( key ) ) return I18n.get( "game.cities." + key + "_coast" );
    if ( Explorers.on() && this.onVoyage.includes( key ) ) {
      // Landfall has no pirate ships to send.
      const plain = key.endsWith( ".taxation" ) && !Explorers.pirates();
      return I18n.get( "game.cities." + key + ( plain ? "_fleet" : "_voyage" ) );
    }
    let more = Table.view.map && this.atSea.includes( key ) ? "_sea" : "";
    const own = Table.view.map ? this.mapText[ Table.view.map.id ] || {} : {};
    if ( key in own ) more = own[ key ];
    if ( key === "card_help.diplomacy" && Traders.plays( "rivers" ) ) more = "_river";
    if ( [ "card_help.taxation" , "no_robber" ].includes( key ) && Traders.plays( "commerce" ) ) more = "_wagons";
    // No desert to land on: the bandit waits for a 7.
    if ( key === "no_robber" && [ "fishing" , "trains" ].some( ( id ) => Traders.plays( id ) ) ) more = "_later";
    return I18n.get( "game.cities." + key + more );
  },
  trackName( track ) { return I18n.get( "game.cities.tracks." + track ); },
  levelName( track , level ) { return I18n.get( "game.cities.levels." + track + "." + level ); },
  trackOf( kind ) { return this.tracks.find( ( track ) => this.cards[ track ].includes( kind ) ); },

  // ---- pictures and counts -------------------------------------------------

  // A commodity, track or progress card this file has a picture for.
  icon( name ) {
    if ( ArtKnights.icons[ name ] ) return ArtKnights.icon( name );
    const key = name === "treason" ? "treason_progress" : name;
    return ArtProgress.icons[ key ] ? ArtProgress.icon( key ) : null;
  },

  // A piece as an icon.
  piece( markup ) { return Art.svg( markup , "-17 -17 34 34" , "art-icon" ); },

  // The server leaves the commodities off a list of counts that has none; the
  // table works with lists of one length, so they go back on.
  pad( view ) {
    if ( !view || !view.cities ) return view;
    const size = view.resources.length;
    const full = ( counts ) => ( counts ? counts.concat( Array( Math.max( 0 , size - counts.length ) ).fill( 0 ) ) : counts );
    view.bank = full( view.bank );
    view.players.forEach( ( player ) => { if ( player.hand ) player.hand = full( player.hand ); } );
    Object.keys( view.costs ).forEach( ( key ) => { view.costs[ key ] = full( view.costs[ key ] ); } );
    if ( view.trade ) {
      [ view.trade , ...( view.trade.responses || [] ) ].filter( Boolean ).forEach( ( side ) => {
        side.give = full( side.give );
        side.want = full( side.want );
      } );
    }
    const knights = view.legal && view.legal.knights;
    if ( knights ) {
      knights.improve_costs = knights.improve_costs.map( full );
      if ( knights.seen_hand ) knights.seen_hand = full( knights.seen_hand );
    }
    return view;
  },

  // ---- the build guide and trade goals -------------------------------------

  items: [
    { key: "knight" , cities: true },
    { key: "activate" , cities: true },
    { key: "wall" , cities: true },
    { key: "science" , cities: true , track: 0 },
    { key: "trade" , cities: true , track: 1 },
    { key: "politics" , cities: true , track: 2 },
  ],

  itemIcon( item , color ) {
    if ( item.key === "knight" ) return this.piece( ArtKnights.knight( color , 1 , false ) );
    if ( item.key === "activate" ) return this.piece( ArtKnights.knight( color , 1 , true ) );
    if ( item.key === "wall" ) return this.piece( ArtKnights.walled( color ) );
    return ArtKnights.icon( item.key );
  },

  itemName( item ) {
    return item.track === undefined ? I18n.get( "game.cities.items." + item.key ) : this.trackName( item.key );
  },

  // Raider Coast's knights stand on sides (view.siege), the rest on corners.
  myKnights( ok ) {
    const view = Table.view;
    const all = Traders.siege() ? view.siege.knights : view.board.vertices.map( ( vertex ) => vertex.knight ).filter( Boolean );
    return all.filter( ( knight ) => knight.seat === Table.you() && ok( knight ) );
  },
  // What a knight stands on, as the map and the moves name it.
  ground() { return Traders.siege() ? "edge" : "vertex"; },

  // What a row of the guide says: the cost, how many are left of how many, and
  // whether the server allows it now.
  itemState( item ) {
    const view = Table.view;
    const me = Table.mine();
    const legal = Replay.active || !view.legal ? null : view.legal.knights;
    if ( item.track !== undefined ) {
      const level = me.levels[ item.track ];
      const cost = view.resources.map( () => 0 );
      const offered = legal && legal.improve_costs[ item.track ];
      cost[ 5 + item.track ] = offered && ( TradePlan.total( offered ) || legal.improve.includes( item.key ) ) ? offered[ 5 + item.track ] : level + 1;
      // The server quotes a price only for a level that may be bought.
      const open = !legal || view.actor !== view.you || view.phase !== "main" || ( offered && ( TradePlan.total( offered ) > 0 || legal.improve.includes( item.key ) ) );
      return { cost: cost , left: 5 - level , total: 5 , text: Table.fill( "game.cities.level_of" , { n: level } ) , ready: Boolean( legal && legal.improve.includes( item.key ) ) , open: Boolean( open ) };
    }
    if ( item.key === "wall" ) {
      const built = view.board.vertices.filter( ( vertex ) => vertex.owner === view.you && vertex.wall ).length;
      return { cost: view.costs.wall , left: view.pieces.walls - built , total: view.pieces.walls , ready: Boolean( legal && legal.can_wall ) , open: !legal || view.actor !== view.you || legal.walls.length > 0 };
    }
    if ( item.key === "knight" ) {
      const each = view.cities.knights_each;
      return { cost: view.costs.knight , left: each - this.myKnights( ( one ) => one.level === 1 ).length , total: each , ready: Boolean( legal && legal.can_recruit ) , open: !legal || view.actor !== view.you || legal.recruit.length > 0 };
    }
    const asleep = this.myKnights( ( one ) => !one.active ).length;
    return { cost: view.costs.activate , left: asleep , total: this.myKnights( () => true ).length , text: Table.fill( "game.cities.asleep" , { n: asleep } ) , ready: Boolean( legal && legal.can_activate ) , open: asleep > 0 };
  },

  itemBuild( item ) {
    if ( item.track !== undefined ) Table.move( { type: "improve" , track: item.key } );
    else Table.setMode( item.key );
  },

  // Every progress card under its track, for the guide.
  guideCards() { return this.tracks.flatMap( ( track ) => this.cards[ track ] ); },

  // ---- picking on the map --------------------------------------------------

  // The choices answered on the map, and the field each answers with.
  onMap: { metropolis: "vertex" , pillage: "vertex" , retreat: "vertex" , desertion: "vertex" , turncoat: "vertex" , desert: "hex" },
  fieldOf( kind ) { return [ "retreat" , "desertion" ].includes( kind ) ? this.ground() : this.onMap[ kind ]; },

  // The spots of a choice that waits on this seat, whoever's turn it is.
  choicePicks() {
    const choice = this.on() && Table.view.legal ? Table.view.legal.choice : null;
    if ( !choice || !this.onMap[ choice.kind ] ) return null;
    return [ { kind: this.fieldOf( choice.kind ) , act: "choose_spot" , spots: choice.spots } ];
  },

  // The spots of this file's own modes, or null for a mode it does not know.
  picks( mode ) {
    const legal = this.legal();
    if ( !legal ) return null;
    switch ( mode ) {
      case "wall": return [ { kind: "vertex" , act: "build_wall" , spots: legal.walls } ];
      case "knight": return [ { kind: this.ground() , act: "recruit_knight" , spots: legal.recruit } ];
      case "activate": return [ { kind: this.ground() , act: "activate_knight" , spots: legal.activate } ];
      case "promote": return [ { kind: this.ground() , act: "promote_knight" , spots: legal.promote } ];
      case "chase": return [ { kind: "vertex" , act: "chase_robber" , spots: legal.chase } ];
      case "chase_pirate": return [ { kind: "vertex" , act: "chase_pirate" , spots: legal.chase_pirate } ];
      // The raider first; its knight too where more than one stands beside it.
      case "chase_raider":
        if ( this.from < 0 ) return [ { kind: "edge" , act: "pick_raider" , spots: [ ...new Set( legal.chase_raiders.flatMap( ( one ) => one.edges ) ) ] } ];
        return [ { kind: "vertex" , act: "chase_raider" , spots: this.chasersOf( this.from ) } ];
      case "move_knight": {
        const move = legal.moves.find( ( one ) => one.from === this.from );
        if ( !move ) return [ { kind: "vertex" , act: "pick_knight" , spots: legal.moves.map( ( one ) => one.from ) } ];
        return [ { kind: "vertex" , act: "move_knight" , spots: move.to } , { kind: "vertex" , act: "displace_knight" , spots: move.foes } ];
      }
      case "card": {
        const card = this.card;
        if ( !card ) return null;
        const kind = card.needs === "hexes" ? "hex" : card.needs;
        const spots = [ ...new Set( card.spots.concat( card.ports || [] ) ) ];
        return [ { kind: kind , act: "aim_card" , spots: spots.filter( ( index ) => index !== this.from ) } ];
      }
      default: return null;
    }
  },

  // The knights that may drive off the raider on a side.
  chasersOf( edge ) { return this.legal().chase_raiders.filter( ( one ) => one.edges.includes( edge ) ).map( ( one ) => one.from ); },

  // A press on one of them; false for a spot that is not this file's.
  pick( act , index ) {
    switch ( act ) {
      case "choose_spot": {
        const choice = Table.view.legal.choice;
        Table.move( { type: "choose" , choice: choice.id , [ this.fieldOf( choice.kind ) ]: index } );
        return true;
      }
      case "recruit_knight":
      case "activate_knight":
      case "promote_knight": Table.move( { type: act , [ this.ground() ]: index } ); return true;
      case "build_wall":
      case "chase_robber":
      case "chase_pirate": Table.move( { type: act , vertex: index } ); return true;
      case "pick_raider": {
        const knights = this.chasersOf( index );
        if ( knights.length === 1 ) Table.move( { type: "chase_raider" , vertex: knights[ 0 ] , edge: index } );
        else {
          this.from = index;
          Table.render();
        }
        return true;
      }
      case "chase_raider": Table.move( { type: act , vertex: index , edge: this.from } ); return true;
      case "pick_knight":
        this.from = index;
        Table.render();
        return true;
      case "move_knight":
      case "displace_knight": Table.move( { type: "move_knight" , from: this.from , vertex: index } ); return true;
      case "aim_card": this.aim( index ); return true;
      default: return false;
    }
  },

  aim( index ) {
    const card = this.card;
    if ( card.needs === "hexes" && this.from < 0 ) {
      this.from = index;
      Table.render();
      return;
    }
    const move = { type: "play_card" , card: card.card };
    if ( card.needs === "hexes" ) {
      move.hex = this.from;
      move.hex2 = index;
    } else move[ card.needs ] = index;
    // On a voyage Medicine makes a city or a harbor settlement.
    if ( ( card.ports || [] ).includes( index ) ) {
      const harbor = Object.assign( { answer: "harbor" } , move );
      if ( !card.spots.includes( index ) ) {
        Table.move( harbor );
        return;
      }
      const color = Table.mine().color;
      this.buttonsDialog( I18n.get( "game.cards.medicine" ) , I18n.get( "game.cities.medicine_which" ) , [
        { icon: Art.piece( "city" , color ) , text: I18n.get( "game.cities.medicine_city" ) , click: () => Table.move( move ) },
        { icon: ArtExplorers.piece( "harbor_settlement" , color ) , text: I18n.get( "game.cities.medicine_harbor" ) , click: () => Table.move( harbor ) },
      ] );
      return;
    }
    Table.move( move );
  },

  // What the status line adds while a mode is on, or "".
  modeHint( mode ) {
    const say = ( key ) => this.text( "hint." + key );
    if ( mode === "chase_raider" ) return say( this.from < 0 ? "chase_raider" : "chase_raider_by" );
    if ( mode === "move_knight" ) return say( this.from < 0 ? "move_knight" : "move_knight_to" );
    if ( mode === "card" && this.card ) return say( this.card.card === "invention" && this.from >= 0 ? "invention_second" : this.card.card );
    return [ "wall" , "knight" , "activate" , "promote" , "chase" , "chase_pirate" ].includes( mode ) ? say( mode ) : "";
  },

  // ---- the dock ------------------------------------------------------------

  buttons( me ) {
    const legal = this.legal();
    const costs = Table.view.costs;
    const list = [];
    const mode = ( key , icon , settings ) => list.push( Table.button( I18n.get( "game.cities.dock." + key ) , icon ,
      Object.assign( { active: Table.mode === key , click: () => Table.setMode( key ) } , settings ) ) );
    list.push( Table.button( I18n.get( "game.cities.dock.improve" ) , ArtKnights.icon( this.tracks[ 0 ] ) , { tone: legal.improve.length ? "btn-success" : "btn-outline-primary" , click: () => this.improveDialog() } ) );
    mode( "wall" , this.piece( ArtKnights.walled( me.color ) ) , { disabled: !legal.can_wall , title: Table.costText( costs.wall ) } );
    mode( "knight" , this.piece( ArtKnights.knight( me.color , 1 , false ) ) , { disabled: !legal.can_recruit , title: Table.costText( costs.knight ) } );
    // The rest show only while there is a knight to do it with.
    if ( legal.activate.length ) mode( "activate" , this.piece( ArtKnights.knight( me.color , 1 , true ) ) , { disabled: !legal.can_activate , title: Table.costText( costs.activate ) } );
    if ( legal.promote.length ) {
      const free = Table.view.cities.promotions;
      mode( "promote" , this.piece( ArtKnights.knight( me.color , 2 , true ) ) , { disabled: !legal.can_promote , title: free ? Table.fill( "game.cities.free_promotions" , { n: free } ) : Table.costText( costs.knight ) } );
    }
    if ( legal.moves.length ) mode( "move_knight" , "bi-person-walking" );
    if ( legal.chase.length ) mode( "chase" , this.piece( Art.robber() ) );
    if ( legal.chase_raiders.length ) mode( "chase_raider" , this.piece( ArtTraders.barbarian() ) );
    if ( legal.chase_pirate.length ) mode( "chase_pirate" , this.piece( ArtSea.pirate() ) );
    if ( legal.offers.length ) list.push( Table.button( I18n.get( "game.cities.dock.offer" ) , this.icon( "commercial_harbor" ) , { tone: "btn-warning" , click: () => this.offerDialog() } ) );
    return list;
  },

  // The button that opens a choice's dialog again, or lets a choice on the map
  // go; nothing for one the map alone answers.
  choiceButtons( choice ) {
    if ( choice.kind === "turncoat" ) {
      return [ Table.button( I18n.get( "game.cities.dock.no_knight" ) , "bi-x" , { tone: "btn-outline-secondary" , click: () => Table.move( { type: "choose" , choice: choice.id , answer: "decline" } ) } ) ];
    }
    if ( choice.gold ) {
      return [ Table.button( Table.fill( "game.cities.dock.pay_ransom" , { gold: choice.gold } ) , "bi-coin" , { tone: "btn-warning" , click: () => Table.move( { type: "choose" , choice: choice.id , answer: "pay" } ) } ) ];
    }
    if ( this.onMap[ choice.kind ] ) return [];
    return [ Table.button( I18n.get( "game.cities.dock.choose" ) , "bi-hand-index" , { tone: "btn-warning" , click: () => this.choiceDialog() } ) ];
  },

  // ---- choices in a dialog -------------------------------------------------

  // Opens the dialog for the choice that waits on this seat, if it has one.
  choiceDialog() {
    const choice = Table.view.legal.choice;
    const answer = ( more ) => Table.move( Object.assign( { type: "choose" , choice: choice.id } , more ) );
    const legal = this.legal();
    switch ( choice.kind ) {
      case "science": this.countDialog( choice , Table.view.bank.map( ( n , i ) => ( i < 5 ? Math.min( n , choice.count ) : 0 ) ) , ( counts ) => answer( { want: counts } ) ); break;
      case "dues": this.countDialog( choice , legal.seen_hand , ( counts ) => answer( { want: counts } ) ); break;
      case "gift": this.countDialog( choice , Table.mine().hand , ( counts ) => answer( { give: counts } ) ); break;
      case "draw":
        this.choose( choice , this.tracks.filter( ( track , i ) => Table.view.cities.decks[ i ] > 0 ).map( ( track ) => ( {
          icon: ArtKnights.icon( track ) , text: this.trackName( track ) , click: () => answer( { track: track } ) } ) ) );
        break;
      case "progress": this.choose( choice , this.cardChoices( Table.mine().progress , ( kind ) => answer( { card: kind } ) ) ); break;
      case "spy": this.choose( choice , this.cardChoices( legal.seen_cards , ( kind ) => answer( { card: kind } ) ).concat( [
        { icon: Dom.el( "i" , { class: "bi bi-x" , attrs: { "aria-hidden": "true" } } ) , text: I18n.get( "game.cities.take_none" ) , click: () => answer( { answer: "decline" } ) } ] ) );
        break;
      case "harbor":
        this.choose( choice , this.held( 5 , 8 ).map( ( name ) => ( { icon: Table.icon( name ) , text: Table.word( name ) , click: () => answer( { resource: name } ) } ) ) );
        break;
      default: break;
    }
  },

  // What this seat has at least one of, of the resources from..to.
  held( from , to ) {
    const hand = Table.mine().hand;
    return Table.resources().filter( ( name , i ) => i >= from && i < to && hand[ i ] > 0 );
  },

  words( choice ) {
    return { name: choice.other === undefined ? "" : Table.nameOf( choice.other ) , count: choice.count , resource: choice.resource ? Table.word( choice.resource ) : "" };
  },

  cardChoices( kinds , click ) {
    return kinds.filter( ( kind , i ) => kinds.indexOf( kind ) === i ).map( ( kind ) => ( {
      icon: Table.icon( kind ) , text: I18n.get( "game.cards." + kind ) + ": " + Table.cardHelp( kind ) , click: () => click( kind ) } ) );
  },

  choose( choice , list ) {
    this.buttonsDialog( I18n.get( "game.cities.choice." + choice.kind + "_heading" ) , Table.fill( "game.cities.choice." + choice.kind + "_hint" , this.words( choice ) ) , list );
  },

  // One button per choice; a click that comes back true closes the dialog.
  buttonsDialog( heading , hint , list ) {
    let mine = 0;
    Table.dialog( heading , [
      Dom.el( "p" , { text: hint } ),
      Dom.el( "div" , { class: "d-flex flex-column gap-2" , children: list.map( ( one ) => {
        const button = Dom.el( "button" , { class: "btn btn-outline-primary d-flex align-items-center gap-2" , attrs: { type: "button" } ,
          children: [ one.icon , Dom.el( "span" , { class: "me-auto text-start text-wrap" , text: one.text } ) , one.more ].filter( Boolean ) ,
          on: { click: async () => { if ( await one.click() && Table.dialogs === mine ) Table.close(); } } } );
        button.disabled = Boolean( one.disabled );
        return button;
      } ) } ),
    ] , [ { label: I18n.get( "game.dialog.cancel" ) , tone: "btn-outline-secondary" } ] );
    mine = Table.dialogs;
  },

  // Plus and minus for exactly choice.count cards out of limits.
  countDialog( choice , limits , click ) {
    let send = null;
    const counter = Dom.el( "p" , { class: "small text-body-secondary mb-0" } );
    const update = ( counts ) => {
      const chosen = TradePlan.total( counts );
      counter.textContent = Table.fill( "game.dialog.chosen" , { n: chosen , total: choice.count } );
      if ( send ) send.disabled = chosen !== choice.count;
    };
    const picker = Table.picker( limits , null , update , null , null , true );
    update( picker.counts );
    Table.dialog( I18n.get( "game.cities.choice." + choice.kind + "_heading" ) , [
      Dom.el( "p" , { text: Table.fill( "game.cities.choice." + choice.kind + "_hint" , this.words( choice ) ) } ), picker.node, counter,
    ] , [
      { label: I18n.get( "game.dialog.cancel" ) , tone: "btn-outline-secondary" },
      { label: I18n.get( choice.kind === "gift" ? "game.cities.give_button" : "game.dialog.take_button" ) , bind: ( button ) => { send = button; update( picker.counts ); } , click: () => click( picker.counts ) },
    ] );
  },

  // ---- improvements --------------------------------------------------------

  improveDialog() {
    const me = Table.mine();
    const legal = this.legal();
    const cards = this.tracks.map( ( track , i ) => {
      const level = me.levels[ i ];
      const state = this.itemState( this.items.find( ( item ) => item.key === track ) );
      const steps = Dom.el( "div" , { class: "track-steps" , attrs: { role: "img" , "aria-label": Table.fill( "game.cities.level_of" , { n: level } ) } ,
        children: [ 1 , 2 , 3 , 4 , 5 ].map( ( n ) => Dom.el( "span" , { class: "track-step track-" + track + ( n <= level ? " track-done" : "" ) } ) ) } );
      const buy = Dom.el( "button" , { class: "btn btn-sm " + ( state.ready ? "btn-success" : "btn-outline-secondary" ) , text: I18n.get( "game.cities.improve_button" ) ,
        attrs: { type: "button" , "data-write": "" , "aria-label": I18n.get( "game.cities.improve_button" ) + ": " + this.trackName( track ) } ,
        on: { click: async () => { if ( await Table.move( { type: "improve" , track: track } ) ) this.reopen(); } } } );
      buy.disabled = !state.ready;
      const next = level < 5
        ? Table.fill( "game.cities.next_level" , { level: level + 1 , name: this.levelName( track , level + 1 ) } ) + " " + I18n.get( "game.cities.gains." + track + "." + ( level + 1 ) )
        : I18n.get( "game.cities.track_done" );
      const note = level < 5 && !state.open ? this.text( "need_city" ) : "";
      return Dom.el( "li" , { class: "list-group-item track-row" , children: [
        Dom.el( "div" , { class: "d-flex align-items-center gap-2" , children: [
          ArtKnights.icon( track ), Dom.el( "strong" , { text: this.trackName( track ) } ),
          Dom.el( "span" , { class: "small text-body-secondary me-auto" , text: level ? this.levelName( track , level ) : "" } ),
          level < 5 ? Table.guideChips( state.cost , Table.shortOf( state.cost , me.hand ) ) : null , level < 5 ? buy : null,
        ].filter( Boolean ) } ),
        steps,
        Dom.el( "div" , { class: "small text-body-secondary" , text: next } ),
        note ? Dom.el( "div" , { class: "small text-warning-emphasis" , text: note } ) : null,
      ].filter( Boolean ) } );
    } );
    const hint = [ I18n.get( "game.cities.improve_hint" ) ];
    if ( Table.view.cities.cranes ) hint.push( I18n.get( "game.cities.crane_hint" ) );
    if ( legal ) Table.dialog( I18n.get( "game.cities.improve_heading" ) , [
      Dom.el( "p" , { text: hint.join( " " ) } ) , Dom.el( "ul" , { class: "list-group" , children: cards } ),
    ] , [ { label: I18n.get( "game.cities.close_button" ) , tone: "btn-outline-secondary" } ] );
  },

  // After an improvement the same dialog shows the new levels, unless there is
  // a metropolis to place or the game is won.
  reopen() {
    const view = Table.view;
    if ( view.phase === "main" && view.actor === view.you && view.legal.knights.improve.length ) this.improveDialog();
    else Table.close();
  },

  // ---- progress cards ------------------------------------------------------

  // The cards in hand for the dock, as { kind , count }.
  hand( me ) {
    const list = me.progress || [];
    return list.filter( ( kind , i ) => list.indexOf( kind ) === i ).map( ( kind ) => ( { kind: kind , count: list.filter( ( one ) => one === kind ).length } ) );
  },

  play( kind ) {
    const card = this.legal().cards.find( ( one ) => one.card === kind );
    if ( !card ) return;
    const send = ( more ) => Table.move( Object.assign( { type: "play_card" , card: kind } , more || {} ) );
    const name = I18n.get( "game.cards." + kind );
    const help = Table.cardHelp( kind );
    const names = ( from , to ) => Table.resources().slice( from , to ).map( ( one ) => ( { icon: Table.icon( one ) , text: Table.word( one ) , click: () => send( { resource: one } ) } ) );
    switch ( card.needs ) {
      case "": send(); break;
      case "vertex":
      case "edge":
      case "hex":
      case "hexes":
        Table.mode = null;
        Table.setMode( "card" );
        this.card = card;
        Table.render();
        break;
      case "seat": this.buttonsDialog( name , help , card.spots.map( ( seat ) => this.seatChoice( seat , () => send( { target: seat } ) ) ) ); break;
      case "resource": this.buttonsDialog( name , help , names( 0 , 5 ) ); break;
      case "commodity": this.buttonsDialog( name , help , names( 5 , 8 ) ); break;
      case "card": this.buttonsDialog( name , help , names( 0 , 8 ) ); break;
      case "dice": this.diceDialog( name , help , send ); break;
      default: break;
    }
  },

  seatChoice( seat , click ) {
    const player = Table.player( seat );
    // A duel's neutral color (Treason).
    if ( !player ) return { icon: Duel.swatch( seat - Table.view.players.length ) , text: Table.nameOf( seat ) , click: click };
    return { icon: Dom.el( "span" , { class: "seat-swatch seat-color-" + player.color , attrs: { "aria-hidden": "true" } } ) , text: Table.nameOf( seat ) , click: click ,
      more: Dom.el( "span" , { class: "small" , text: Table.fill( "game.players.points" , { n: player.points } ) + " · " + Table.fill( "game.players.cards" + ( player.cards === 1 ? "_one" : "" ) , { n: player.cards } ) } ) };
  },

  // Both dice of an Alchemy card: the red one also says who draws a card.
  diceDialog( name , help , send ) {
    const dice = [ 3 , 3 ];
    const total = Dom.el( "p" , { class: "mb-0 fw-semibold" , attrs: { "aria-live": "polite" } } );
    // Trade Wagons on the smaller island has no 2 or 12: they cannot be chosen.
    const again = () => Traders.commerce() && [ 2 , 12 ].includes( dice[ 0 ] + dice[ 1 ] )
      && !Table.view.board.hexes.some( ( hex ) => [ 2 , 12 ].includes( hex.number ) );
    const update = () => { total.textContent = Table.fill( "game.cities.dice_total" , { n: dice[ 0 ] + dice[ 1 ] } ) + ( again() ? ". " + I18n.get( "game.cities.dice_again" ) : "" ); };
    const row = ( which ) => {
      const buttons = [ 1 , 2 , 3 , 4 , 5 , 6 ].map( ( n ) => Dom.el( "button" , { class: "btn btn-outline-primary dice-pick" , children: [ Art.die( n , which === 0 ) ] ,
        attrs: { type: "button" , "aria-label": String( n ) , "aria-pressed": String( dice[ which ] === n ) } , on: { click: () => {
          dice[ which ] = n;
          buttons.forEach( ( button , i ) => {
            button.classList.toggle( "active" , i + 1 === n );
            button.setAttribute( "aria-pressed" , String( i + 1 === n ) );
          } );
          update();
        } } } ) );
      buttons[ dice[ which ] - 1 ].classList.add( "active" );
      return Dom.el( "div" , { children: [ Dom.el( "h3" , { class: "h6" , text: I18n.get( which === 0 ? "game.cities.red_die" : "game.cities.other_die" ) } ) ,
        Dom.el( "div" , { class: "d-flex flex-wrap gap-1" , attrs: { role: "group" } , children: buttons } ) ] } );
    };
    const body = [ Dom.el( "p" , { text: help } ) , row( 0 ) , Dom.el( "div" , { class: "my-2" , children: [ row( 1 ) ] } ) , total ];
    update();
    Table.dialog( name , body , [
      { label: I18n.get( "game.dialog.cancel" ) , tone: "btn-outline-secondary" },
      { label: I18n.get( "game.dock.play" ) , click: () => ( again() ? Dom.toast( I18n.get( "game.cities.dice_again" ) , "bad" ) : send( { dice: dice } ) ) },
    ] );
  },

  // A Commercial Harbor offer: whom to, then which resource.
  offerDialog() {
    const heading = I18n.get( "game.cards.commercial_harbor" );
    const pickCard = ( seat ) => this.buttonsDialog( heading , Table.fill( "game.cities.offer_card" , { name: Table.nameOf( seat ) } ) ,
      this.held( 0 , 5 ).map( ( name ) => ( { icon: Table.icon( name ) , text: Table.word( name ) , click: () => Table.move( { type: "offer_harbor" , target: seat , resource: name } ) } ) ) );
    this.buttonsDialog( heading , I18n.get( "game.cities.offer_to" ) , this.legal().offers.map( ( seat ) => this.seatChoice( seat , () => { pickCard( seat ); return false; } ) ) );
  },

  // ---- the status line -----------------------------------------------------

  // The key of this phase's line where the expansion words it its own way.
  statusKey( key ) {
    const view = Table.view;
    if ( !this.on() ) return key;
    // The last round of the setup places a city.
    if ( key.startsWith( "setup_settlement" ) && Table.player( view.actor ).settlements < view.pieces.settlements ) return key.replace( "settlement" , "city" );
    if ( key === "roll_you" && this.legal().cards.length === 0 ) return "roll_you_cities";
    // At sea a knight moves only the one it drove off, and a Diplomacy card
    // builds again only what it removed.
    const you = key.includes( "_you" ) ? "_you" : "";
    if ( key.startsWith( "robber" ) && view.cities.chasing === "pirate" ) return "chased_pirate" + you;
    if ( key.startsWith( "road_building" ) && view.map && view.cities.rebuild ) return "rebuild_" + view.cities.rebuild + you;
    return key;
  },

  // Whether cards are being dropped for a Sabotage and not a 7.
  sabotage() {
    if ( !this.on() ) return false;
    const log = Table.view.log;
    for ( let i = log.length - 1; i >= 0 && log[ i ].kind !== "roll"; i-- ) {
      if ( log[ i ].kind === "play_card" && log[ i ].args.card === "sabotage" ) return true;
    }
    return false;
  },

  // ---- the players panel ---------------------------------------------------

  // What a player has beyond the base game, as [ icon , text , award ].
  stats( player , seat ) {
    const view = Table.view;
    if ( !this.on() ) return [];
    const list = [];
    const add = ( icon , key , n , award ) => list.push( [ icon , Table.fill( "game.cities.stats." + key , { n: n } ) , award ] );
    add( ArtKnights.icon( "politicsBack" ) , "progress" , player.progress_count || 0 );
    add( this.piece( ArtKnights.knight( player.color , 1 , true ) ) , "strength" , player.strength || 0 );
    this.tracks.forEach( ( track , i ) => list.push( [ ArtKnights.icon( track ) , this.trackName( track ) + " " + player.levels[ i ] ,
      view.board.vertices.some( ( vertex ) => vertex.owner === seat && vertex.metropolis === track ) ] ) );
    if ( player.hand_limit > view.options.discard_limit ) add( "bi-bricks" , "hand_limit" , player.hand_limit );
    if ( player.tokens ) add( "bi-shield-check" , "tokens" , player.tokens );
    return list;
  },

  // The points a player has from the expansion, as badges.
  awards( player , seat ) {
    const view = Table.view;
    if ( !this.on() ) return [];
    const list = this.tracks.filter( ( track ) => view.board.vertices.some( ( vertex ) => vertex.owner === seat && vertex.metropolis === track ) )
      .map( ( track ) => Table.fill( "game.cities.metropolis_of" , { track: this.trackName( track ) } ) );
    if ( view.cities.trader === seat ) list.push( I18n.get( "game.pieces.merchant" ) );
    ( player.honors || [] ).forEach( ( kind ) => list.push( I18n.get( "game.cards." + kind ) ) );
    return list;
  },

  panelRow( icon , text ) { return Dom.el( "li" , { class: "d-flex align-items-center gap-2" , children: [ icon , Dom.el( "span" , { text: text } ) ] } ); },
  deckRows() {
    return this.tracks.map( ( track , i ) => this.panelRow( ArtKnights.icon( track + "Back" ) , Table.fill( "game.cities.deck_left" , { track: this.trackName( track ) , n: Table.view.cities.decks[ i ] } ) ) );
  },

  // The barbarians, how the defense stands, and what is left to win.
  renderPanel() {
    const holder = Dom.get( "play-cities" );
    Dom.show( holder , this.on() );
    if ( !this.on() ) {
      Dom.clear( holder );
      return;
    }
    const cities = Table.view.cities;
    if ( Traders.siege() ) {
      // No fleet and no defender points: what brings raiders ashore instead.
      Dom.swap( holder ,
        Dom.el( "div" , { class: "fw-semibold" , text: I18n.get( "games.cities_name" ) } ),
        Dom.el( "div" , { class: "small" , text: I18n.get( "game.cities.coast_raids" ) } ),
        Dom.el( "ul" , { class: "list-unstyled small mb-0 d-flex flex-column gap-1" , children: this.deckRows() } ) );
      return;
    }
    const left = cities.ship_track - cities.ship;
    const safe = cities.defense >= cities.strength;
    const steps = [];
    for ( let n = 1; n <= cities.ship_track; n++ ) steps.push( Dom.el( "span" , { class: "raid-step" + ( n <= cities.ship ? " raid-done" : "" ) } ) );
    const lines = this.deckRows();
    lines.push( this.panelRow( Dom.el( "i" , { class: "bi bi-shield-check" , attrs: { "aria-hidden": "true" } } ) , Table.fill( "game.cities.tokens_left" , { n: cities.tokens } ) ) );
    Dom.swap( holder ,
      Dom.el( "div" , { class: "fw-semibold" , text: I18n.get( "games.cities_name" ) } ),
      Dom.el( "div" , { class: "raid" , children: [
        Art.svg( ArtKnights.raidShip() , "-25 -18 50 36" , "raid-ship" ),
        Dom.el( "div" , { class: "raid-track" , attrs: { role: "img" , "aria-label": Table.fill( "game.cities.ship_at" , { n: cities.ship , total: cities.ship_track } ) } , children: steps } ),
      ] } ),
      Dom.el( "div" , { class: "small" , text: Table.fill( "game.cities.raid_left" + ( left === 1 ? "_one" : "" ) , { n: left } ) } ),
      Dom.el( "div" , { class: "small " + ( safe ? "text-success-emphasis" : "text-danger-emphasis" ) , text: Table.fill( safe ? "game.cities.raid_held" : "game.cities.raid_lost" , { strength: cities.strength , defense: cities.defense } ) } ),
      cities.attacks ? null : Dom.el( "div" , { class: "small text-body-secondary" , text: this.text( "no_robber" ) } ),
      Dom.el( "ul" , { class: "list-unstyled small mb-0 d-flex flex-column gap-1" , children: lines } ) );
  },

  // ---- the log -------------------------------------------------------------

  // A line only this expansion writes, or null.
  logLine( entry , values ) {
    if ( !this.on() ) return null;
    const args = entry.args || {};
    const secret = entry.private || {};
    const say = ( key , more ) => Table.fill( "game.cities.log." + key , Object.assign( {} , values , more || {} ) );
    const track = args.track ? this.trackName( args.track ) : "";
    const target = args.target === undefined ? "" : Table.nameOf( args.target );
    const level = args.level && entry.kind !== "improve" ? I18n.get( "game.cities.knights." + args.level ) : "";
    switch ( entry.kind ) {
      case "roll": return say( "roll" , { sum: args.sum , event: args.event === "ship" ? I18n.get( "game.cities.event_ship" ) : this.trackName( args.event ) } );
      case "improve": return say( "improve" , { track: track , level: args.level , building: this.levelName( args.track , args.level ) } );
      case "metropolis": return args.from >= 0 ? say( "metropolis_from" , { track: track , target: Table.nameOf( args.from ) } ) : say( "metropolis" , { track: track } );
      case "build_wall":
      case "recruit_knight":
      case "activate_knight":
      case "move_knight":
      case "chase_robber":
      case "chase_pirate":
      case "chase_raider":
      case "robber_lands":
      case "pillage":
      case "defender":
      case "swap_numbers": return say( entry.kind , { numbers: ( args.numbers || [] ).join( " / " ) } );
      case "pirate_arrives": return this.text( "log.pirate_arrives" );
      case "knight_retreat": return Object.entries( values ).reduce( ( text , [ key , value ] ) => text.replace( "{" + key + "}" , () => value ) , this.text( "log.knight_retreat" ) );
      case "knight_demoted": return say( entry.kind , { level: level , gold: args.gold } );
      case "merchant_lost": return say( entry.kind );
      case "promote_knight":
      case "knight_lost":
      case "knight_deserts":
      case "knight_joins": return say( entry.kind , { level: level } );
      case "displace_knight": return say( entry.kind , { target: target } );
      case "city_ransom": return say( entry.kind , { gold: args.gold } );
      case "barbarians": return args.left > 0 ? say( args.left === 1 ? "barbarians_one" : "barbarians" , { n: args.left } ) : say( "barbarians_land" );
      case "attack": return say( args.won ? "attack_won" : "attack_lost" , { strength: args.strength , defense: args.defense } );
      case "draw_progress": return secret.card ? say( "draw_progress_private" , { card: I18n.get( "game.cards." + secret.card ) } ) : say( "draw_progress" , { track: track } );
      case "draw_honor": return say( "draw_honor" , { card: I18n.get( "game.cards." + args.card ) } );
      case "drop_progress": return say( "drop_progress" , { track: track } );
      case "card_gain": return say( "card_gain" , { cards: Table.resText( args.got ) } );
      case "hand_over": return say( secret.cards ? "hand_over_private" : "hand_over" , { target: target , count: args.count , cards: Table.resText( secret.cards ) } );
      case "remove_road": {
        const line = say( args.target === entry.seat ? "remove_road_own" : "remove_road" , { target: target } );
        return args.gold ? line + " " + say( "river_toll" , { gold: args.gold } ) : line;
      }
      case "remove_ship": return say( args.target === entry.seat ? "remove_ship_own" : "remove_ship" , { target: target } );
      case "harbor_refused": return say( entry.kind , { target: target } );
      case "harbor_swap": return say( entry.kind , { target: target , give: Table.resText( args.give ) , want: Table.resText( args.want ) } );
      case "spy_card": return say( secret.card ? "spy_card_private" : "spy_card" , { target: target , card: secret.card ? I18n.get( "game.cards." + secret.card ) : "" } );
      case "play_card": {
        const card = I18n.get( "game.cards." + args.card );
        if ( args.dice ) return say( "play_dice" , { card: card , a: args.dice[ 0 ] , b: args.dice[ 1 ] } );
        if ( args.target !== undefined ) return say( "play_target" , { card: card , target: target } );
        if ( args.resource ) return say( "play_resource" , { card: card , resource: Table.word( args.resource ) } );
        return null;
      }
      default: return null;
    }
  },
};
