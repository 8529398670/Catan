// What the Traders & Barbarians variants add to the table (js/table.js asks
// for each part): the event card drawn in place of the dice, the harbor
// masters award, roads an earthquake damaged and their repair, the choices an
// event puts to a player, and the log lines only they write. In a game with
// neither variant view.events is missing, ports_holder is -1 and nothing here
// shows.
const Traders = {
  // The choices this file answers, and the one answered on the map.
  kinds: [ "quake" , "pass" , "help" , "rob" , "bounty" ],

  eventName( kind ) { return I18n.get( "game.traders.events." + kind ); },
  eventHelp( kind ) { return I18n.get( "game.traders.event_help." + kind ); },
  mine( choice ) { return Boolean( choice ) && this.kinds.includes( choice.kind ); },

  // A piece as an icon, like Cities.piece.
  piece( markup ) { return Art.svg( markup , "-17 -17 34 34" , "art-icon" ); },

  // ---- the event card ------------------------------------------------------

  // The card drawn this turn, shown after the dice; null without one.
  eventFace() {
    const events = Table.view.events;
    if ( !events || !events.card ) return null;
    const kind = events.card.kind;
    return Dom.el( "span" , { class: "event-card" + ( kind === "fair" ? " event-card-quiet" : "" ) , text: this.eventName( kind ) ,
      attrs: { title: this.eventHelp( kind ) + " " + Table.fill( "game.traders.cards_left" , { n: events.left } ) } } );
  },

  // What the dice say aloud with a card drawn, or "".
  diceLabel() {
    const view = Table.view;
    if ( !view.events || !view.events.card ) return "";
    return Table.fill( "game.traders.dice" , { sum: view.dice[ 0 ] + view.dice[ 1 ] , event: this.eventName( view.events.card.kind ) } );
  },

  // ---- picking on the map --------------------------------------------------

  // The quake's road, picked on the map by whoever is asked.
  choicePicks() {
    const choice = Table.view.legal ? Table.view.legal.choice : null;
    if ( !choice || choice.kind !== "quake" ) return null;
    return [ { kind: "edge" , act: "choose_quake" , spots: choice.spots } ];
  },

  picks( mode ) {
    const legal = Table.view.legal;
    if ( mode !== "repair" || !legal ) return null;
    return [ { kind: "edge" , act: "repair_road" , spots: legal.repairs } ];
  },

  // A press on one of them; false for a spot that is not this file's.
  pick( act , index ) {
    switch ( act ) {
      case "choose_quake": Table.move( { type: "choose" , choice: Table.view.legal.choice.id , edge: index } ); return true;
      case "repair_road": Table.move( { type: "repair_road" , edge: index } ); return true;
      default: return false;
    }
  },

  modeHint( mode ) { return mode === "repair" ? I18n.get( "game.traders.hint.repair" ) : ""; },

  // ---- the dock ------------------------------------------------------------

  buttons( me ) {
    const legal = Table.view.legal;
    if ( !legal || !legal.repairs || !legal.repairs.length ) return [];
    return [ Table.button( I18n.get( "game.traders.dock.repair" ) , this.piece( ArtTraders.damagedRoad( 28 , me.color ) ) ,
      { disabled: !legal.can_repair , active: Table.mode === "repair" , title: Table.costText( Table.view.costs.repair ) , click: () => Table.setMode( "repair" ) } ) ];
  },

  // The button that opens a choice's dialog again; nothing for the quake,
  // which the map answers.
  choiceButtons( choice ) {
    if ( choice.kind === "quake" ) return [];
    return [ Table.button( I18n.get( "game.traders.dock.choose" ) , "bi-hand-index" , { tone: "btn-warning" , click: () => this.choiceDialog() } ) ];
  },

  // ---- choices in a dialog -------------------------------------------------

  choiceDialog() {
    const choice = Table.view.legal.choice;
    const answer = ( more ) => Table.move( Object.assign( { type: "choose" , choice: choice.id } , more ) );
    const hand = Table.mine().hand.map( ( n , i ) => ( i < 5 ? n : 0 ) );
    switch ( choice.kind ) {
      case "bounty": this.countDialog( choice , Table.view.bank.map( ( n , i ) => ( i < 5 ? Math.min( n , choice.count ) : 0 ) ) , ( counts ) => answer( { want: counts } ) ); break;
      case "pass": this.countDialog( choice , hand , ( counts ) => answer( { give: counts } ) ); break;
      case "help":
        Cities.buttonsDialog( I18n.get( "game.traders.choice.help_heading" ) , I18n.get( "game.traders.choice.help_to" ) ,
          choice.spots.map( ( seat ) => Cities.seatChoice( seat , () => {
            this.countDialog( choice , hand , ( counts ) => answer( { target: seat , give: counts } ) , seat );
            return false;
          } ) ) );
        break;
      case "rob":
        Cities.buttonsDialog( I18n.get( "game.traders.choice.rob_heading" ) , I18n.get( "game.traders.choice.rob_hint" ) ,
          choice.spots.map( ( seat ) => Cities.seatChoice( seat , () => answer( { target: seat } ) ) ) );
        break;
      default: break;
    }
  },

  // Plus and minus for exactly choice.count cards out of limits; to is the
  // seat they go to, when the choice does not say.
  countDialog( choice , limits , click , to ) {
    let send = null;
    const counter = Dom.el( "p" , { class: "small text-body-secondary mb-0" } );
    const update = ( counts ) => {
      const chosen = TradePlan.total( counts );
      counter.textContent = Table.fill( "game.dialog.chosen" , { n: chosen , total: choice.count } );
      if ( send ) send.disabled = chosen !== choice.count;
    };
    const picker = Table.picker( limits , null , update , null , null , true );
    update( picker.counts );
    const other = to === undefined ? choice.other : to;
    const giving = choice.kind !== "bounty";
    Table.dialog( I18n.get( "game.traders.choice." + choice.kind + "_heading" ) , [
      Dom.el( "p" , { text: Table.fill( "game.traders.choice." + choice.kind + "_hint" , { name: other === undefined ? "" : Table.nameOf( other ) , count: choice.count } ) } ), picker.node, counter,
    ] , [
      { label: I18n.get( "game.dialog.cancel" ) , tone: "btn-outline-secondary" },
      { label: I18n.get( giving ? "game.traders.give_button" : "game.dialog.take_button" ) , bind: ( button ) => { send = button; update( picker.counts ); } , click: () => click( picker.counts ) },
    ] );
  },

  // ---- the players panel ---------------------------------------------------

  // The harbor points of a player, as [ icon , text , award ].
  stats( player , seat ) {
    const view = Table.view;
    if ( !view.options || !view.options.ports ) return [];
    return [ [ "bi-life-preserver" , Table.fill( "game.traders.port_points" , { n: player.port_points || 0 } ) , view.ports_holder === seat ] ];
  },

  awards( seat ) { return Table.view.ports_holder === seat ? [ I18n.get( "game.traders.award" ) ] : []; },

  // ---- the log -------------------------------------------------------------

  logLine( entry , values ) {
    const args = entry.args || {};
    const say = ( key , more ) => Table.fill( "game.traders.log." + key , Object.assign( {} , values , more || {} ) );
    switch ( entry.kind ) {
      case "roll": return args.card ? say( "draw" , { sum: args.sum , event: this.eventName( args.card ) } ) : null;
      case "new_year":
      case "bandit_retreats":
      case "road_damaged":
      case "repair_road": return say( entry.kind );
      case "ports":
        if ( entry.seat < 0 ) return say( "ports_none" );
        return say( "ports" , { points: args.points } );
      case "gift":
        values.target = Table.nameOf( args.target );
        if ( entry.private && entry.private.cards ) return say( "gift_private" , { target: values.target , cards: Table.resText( entry.private.cards ) } );
        return say( "gift" , { target: values.target } );
      default: return null;
    }
  },
};
