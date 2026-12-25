// Admin tools for game tables (admins only; the server refuses anyone else).
//
// Two places. The Games screen under Admin lists every table with where it
// has got to and lets an admin end or delete one whoever hosts it. And on a
// table that is being played, the Options tab gets an Admin block: hand a seat
// to a bot and back, force the turn of a player who has gone away to end, and
// edit a player's cards or the bandit. Every change is one more version in the
// game's history, with a line in the log saying who made it.
const AdminGames = {
  me: null,
  // The development cards an edit can name, in the order the form shows them.
  cards: [ "knight" , "road_building" , "year_of_plenty" , "monopoly" , "victory_point" ],

  async init( me ) {
    this.me = me;
    Dom.show( Dom.get( "admin-games-panel" ) , true );
    window.addEventListener( "nav" , () => {
      if ( Nav.current() === "admin-games" ) this.refresh();
    } );
    window.addEventListener( "game-changed" , () => {
      if ( Nav.current() === "admin-games" ) this.refresh();
    } );
    Dom.get( "play-admin-end-turn" ).addEventListener( "click" , ( event ) => Dom.busy( event.currentTarget , () => this.endTurn() ) );
    Dom.get( "play-admin-edit" ).addEventListener( "click" , () => this.editDialog() );
    await this.refresh();
  },

  // ---- the Games screen ----------------------------------------------------

  async refresh() {
    const body = Dom.get( "admin-games-table" ).querySelector( "tbody" );
    await Pager.load( "admin-games-table" , "games" , ( offset ) => Api.adminGames( offset ) ,
      ( game ) => body.appendChild( this.row( game ) ) );
  },

  // "3 of 4: Ann, Bo, Cy"
  players( game ) {
    const names = game.seats.map( ( seat ) => Avatar.name( seat.user_id , seat.name ) + ( seat.bot ? " (" + I18n.get( "games.bot_badge" ) + ")" : "" ) );
    return I18n.get( "games.players_count" ).replace( "{seated}" , String( game.seats.length ) ).replace( "{max}" , String( game.max_players ) )
      + ( names.length ? ": " + names.join( ", " ) : "" );
  },

  // Whose move it is, and in what phase, for a game being played.
  turn( game ) {
    if ( game.status === "lobby" ) return Dom.el( "span" , { class: "text-body-secondary" , text: I18n.get( "admin_games.not_started" ) } );
    const phase = I18n.get( "admin_games.phase_" + game.phase ) || game.phase;
    if ( game.status === "finished" ) return Dom.el( "span" , { text: I18n.get( "admin_games.turn_finished" ).replace( "{turn}" , String( game.turn_no ) ) } );
    const seat = game.seats[ game.actor ];
    return Dom.el( "span" , { text: I18n.get( "admin_games.turn_line" )
      .replace( "{turn}" , String( game.turn_no ) ).replace( "{phase}" , phase )
      .replace( "{name}" , seat ? Avatar.name( seat.user_id , seat.name ) : "" ) } );
  },

  actions( game ) {
    const buttons = [
      Dom.el( "a" , { class: "btn btn-sm btn-outline-primary" , text: I18n.get( "games.open_button" ) , attrs: { href: "/games/" + encodeURIComponent( game.id ) } } ),
    ];
    if ( game.status === "playing" ) {
      buttons.push( Dom.el( "button" , { class: "btn btn-sm btn-outline-danger" , text: I18n.get( "admin_games.end_button" ) , attrs: { type: "button" , "data-write": "" } ,
        on: { click: ( event ) => Dom.busy( event.currentTarget , () => this.end( game ) ) } } ) );
    }
    buttons.push( Dom.el( "button" , { class: "btn btn-sm btn-outline-danger" , text: I18n.get( "games.delete_button" ) , attrs: { type: "button" , "data-write": "" } ,
      on: { click: ( event ) => Dom.busy( event.currentTarget , () => this.remove( game ) ) } } ) );
    return Dom.el( "div" , { class: "d-flex flex-wrap gap-2" , children: buttons } );
  },

  row( game ) {
    return Dom.el( "tr" , { attrs: { "data-key": "admin-game-" + game.id } , children: [
      Dom.el( "td" , { children: [ Dom.el( "div" , { text: game.name } ) , Dom.el( "div" , { class: "small text-body-secondary" , text: Games.summary( game ) } ) ] } ),
      Dom.el( "td" , { children: [ Games.status( game ) ] } ),
      Dom.el( "td" , { class: "small" , text: this.players( game ) } ),
      Dom.el( "td" , { children: [ this.turn( game ) ] } ),
      Dom.el( "td" , { children: [ Dom.when( game.last_move_at , "" ) ] } ),
      Dom.el( "td" , { children: [ this.actions( game ) ] } ),
    ] } );
  },

  async end( game ) {
    if ( !( await Dom.confirm( I18n.get( "admin_games.end_confirm" ).replace( "{name}" , () => game.name ) ) ) ) return;
    try {
      await Api.adminEndGame( game.id );
    } catch ( error ) {
      App.showError( error.message );
      return;
    }
    Dom.toast( I18n.get( "admin_games.ended_toast" ) , "ok" );
    await this.refresh();
  },

  async remove( game ) {
    if ( !( await Dom.confirm( I18n.get( "admin_games.delete_confirm" ).replace( "{name}" , () => game.name ) ) ) ) return;
    try {
      await Api.adminDeleteGame( game.id );
    } catch ( error ) {
      App.showError( error.message );
      return;
    }
    await this.refresh();
    Undo.record( {
      label: I18n.get( "undo.deleted_game" ),
      toast: true,
      undo: async () => { await Api.restoreGame( game.id ); await this.refresh(); },
      redo: async () => { await Api.adminDeleteGame( game.id ); await this.refresh(); },
    } );
  },

  // ---- the Admin block on a table ------------------------------------------

  // Table draws it each time it has a view: shown for a game being played.
  renderTable() {
    const block = Dom.get( "play-admin" );
    if ( !block || !this.me ) return;
    const view = Table.view;
    const game = Table.game;
    const playing = Boolean( view && game && game.may_admin && game.status === "playing" && !Replay.active );
    Dom.show( block , playing );
    if ( !playing ) return;
    Dom.swap( Dom.get( "play-admin-seats" ) , ...view.players.map( ( player , seat ) => this.seatRow( game , player , seat ) ) );
  },

  seatRow( game , player , seat ) {
    const seated = game.seats[ seat ] || {};
    const label = Avatar.name( player.user_id , player.name );
    // A seat that was a bot's from the start has no person to go back to.
    const canGiveBack = player.bot && Boolean( seated.human );
    const button = Dom.el( "button" , { class: "btn btn-sm btn-outline-secondary text-nowrap" , attrs: { type: "button" , "data-write": "" } ,
      text: I18n.get( player.bot ? "admin_games.give_back" : "admin_games.hand_to_bot" ) } );
    button.hidden = player.bot && !canGiveBack;
    button.addEventListener( "click" , () => Dom.busy( button , () => this.seatBot( seat , !player.bot , label ) ) );
    return Dom.el( "div" , { class: "d-flex align-items-center justify-content-between gap-2" , attrs: { "data-key": "admin-seat-" + seat } , children: [
      Dom.el( "span" , { class: "text-truncate" , text: label + ( player.bot ? " (" + I18n.get( "games.bot_badge" ) + ")" : "" ) } ),
      button,
    ] } );
  },

  // What the server sent back is this admin's view, and the others hear of it
  // from the games stream.
  taken( reply ) {
    Table.game = reply.game;
    Table.take( reply.view );
  },

  async seatBot( seat , bot , name ) {
    try {
      this.taken( await Api.adminSeatBot( Table.game.id , seat , bot ) );
    } catch ( error ) {
      App.showError( error.message );
      return;
    }
    Dom.toast( I18n.get( bot ? "admin_games.handed_toast" : "admin_games.given_back_toast" ).replace( "{name}" , () => name ) , "ok" );
  },

  async endTurn() {
    const view = Table.view;
    const name = Table.nameOf( view.actor );
    if ( !( await Dom.confirm( I18n.get( "admin_games.end_turn_confirm" ).replace( "{name}" , () => name ) ) ) ) return;
    try {
      this.taken( await Api.adminEndTurn( Table.game.id ) );
    } catch ( error ) {
      App.showError( error.message );
      return;
    }
    Dom.toast( I18n.get( "admin_games.end_turn_toast" ) , "ok" );
  },

  // A row of labelled number boxes, empty for "leave as it is".
  numberRow( heading , names , start ) {
    const inputs = names.map( ( name , i ) => Dom.el( "input" , { class: "form-control form-control-sm" ,
      attrs: { type: "number" , min: "0" , step: "1" , inputmode: "numeric" , "aria-label": name , value: start && start[ i ] !== undefined ? String( start[ i ] ) : "" } } ) );
    const cells = names.map( ( name , i ) => Dom.el( "div" , { class: "col" , children: [
      Dom.el( "label" , { class: "form-label small mb-1" , text: name } ), inputs[ i ] ] } ) );
    return { inputs: inputs , node: Dom.el( "div" , { class: "mb-3" , children: [
      Dom.el( "div" , { class: "fw-semibold mb-1" , text: heading } ),
      Dom.el( "div" , { class: "row g-2" , children: cells } ) ] } ) };
  },

  // The counts in a row of boxes, or null when every box is empty.
  counts( inputs ) {
    if ( inputs.every( ( input ) => input.value.trim() === "" ) ) return null;
    return inputs.map( ( input ) => Math.max( 0 , Math.floor( Number( input.value || 0 ) ) ) );
  },

  editDialog() {
    const view = Table.view;
    const kinds = view.cities ? Cities.guideCards().filter( ( kind ) => ![ "printing" , "constitution" ].includes( kind ) ) : this.cards;
    const seats = Dom.el( "select" , { class: "form-select" , attrs: { id: "admin-edit-seat" } , children: view.players.map( ( player , seat ) =>
      Dom.el( "option" , { text: Avatar.name( player.user_id , player.name ) , attrs: { value: String( seat ) } } ) ) } );
    const hand = this.numberRow( I18n.get( "admin_games.edit_hand" ) , Table.resources().map( ( name ) => Table.word( name ) ) );
    const dev = this.numberRow( I18n.get( view.cities ? "admin_games.edit_progress" : "admin_games.edit_dev" ) , kinds.map( ( card ) => I18n.get( "game.cards." + card ) ) );
    const robber = Dom.el( "input" , { class: "form-control" , attrs: { id: "admin-edit-robber" , type: "number" , min: "0" , step: "1" , inputmode: "numeric" , placeholder: view.board.robber >= 0 ? String( view.board.robber ) : "" } } );
    const sails = Boolean( view.map && view.map.pirate );
    const pirate = Dom.el( "input" , { class: "form-control" , attrs: { id: "admin-edit-pirate" , type: "number" , min: "0" , step: "1" , inputmode: "numeric" , placeholder: view.board.pirate >= 0 ? String( view.board.pirate ) : "" } } );
    // Your own seat's cards are known: start from them.
    const fillFrom = () => {
      const player = view.players[ Number( seats.value ) ];
      const known = player && player.hand ? player.hand : null;
      hand.inputs.forEach( ( input , i ) => { input.value = known ? String( known[ i ] ) : ""; } );
      const held = player && ( view.cities ? player.progress || ( known ? [] : null ) : player.dev ? player.dev.map( ( card ) => card.kind ) : null );
      dev.inputs.forEach( ( input , i ) => {
        input.value = held ? String( held.filter( ( kind ) => kind === kinds[ i ] ).length ) : "";
      } );
    };
    seats.addEventListener( "change" , fillFrom );
    fillFrom();
    Table.dialog( I18n.get( "admin_games.edit_heading" ) , [
      Dom.el( "p" , { class: "text-body-secondary small" , text: I18n.get( "admin_games.edit_hint" ) } ),
      Dom.el( "div" , { class: "mb-3" , children: [
        Dom.el( "label" , { class: "form-label fw-semibold" , text: I18n.get( "admin_games.edit_seat" ) , attrs: { for: "admin-edit-seat" } } ), seats ] } ),
      hand.node,
      dev.node,
      Dom.el( "div" , { class: "mb-1" , children: [
        Dom.el( "label" , { class: "form-label fw-semibold" , text: I18n.get( "admin_games.edit_robber" ) , attrs: { for: "admin-edit-robber" } } ), robber ] } ),
      sails ? Dom.el( "div" , { class: "mt-3 mb-1" , children: [
        Dom.el( "label" , { class: "form-label fw-semibold" , text: I18n.get( "admin_games.edit_pirate" ) , attrs: { for: "admin-edit-pirate" } } ), pirate ] } ) : null,
    ] , [
      { label: I18n.get( "game.dialog.cancel" ) , tone: "btn-outline-secondary" },
      { label: I18n.get( "admin_games.edit_button" ) , click: async () => {
        const edit = { seat: Number( seats.value ) };
        const cards = this.counts( hand.inputs );
        if ( cards ) edit.hand = cards;
        const held = this.counts( dev.inputs );
        if ( held ) edit.dev = held.flatMap( ( count , i ) => Array( count ).fill( kinds[ i ] ) );
        if ( robber.value.trim() !== "" ) edit.robber = Math.max( 0 , Math.floor( Number( robber.value ) ) );
        if ( pirate.value.trim() !== "" ) edit.pirate = Math.max( 0 , Math.floor( Number( pirate.value ) ) );
        if ( Object.keys( edit ).length === 1 ) {
          App.showError( I18n.get( "admin_games.edit_nothing" ) );
          return false;
        }
        try {
          this.taken( await Api.adminEditGame( Table.game.id , edit ) );
        } catch ( error ) {
          App.showError( error.message );
          return false;
        }
        Dom.toast( I18n.get( "admin_games.edit_toast" ) , "ok" );
        return true;
      } },
    ] , { keep: true } );
  },
};
