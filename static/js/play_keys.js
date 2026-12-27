// The game table's keyboard shortcuts, listed with the rest on the Shortcuts
// screen (js/shortcuts.js) under their own heading. Each one only acts on the
// play screen, when its move is one the server allows now (view.legal); any
// other time it returns false, so the key does whatever it would otherwise.
const PlayKeys = {
  // The live table, ready for a move: not a replay, not the lobby, not busy.
  table() {
    if ( typeof Nav === "undefined" || Nav.current() !== "play" ) return null;
    if ( !Table.view || !Table.game || Replay.active ) return null;
    return Table;
  },

  // The table when it is this person's main phase.
  acting() {
    const table = this.table();
    if ( !table ) return null;
    const view = table.view;
    const legal = view.legal;
    if ( !legal || view.actor !== view.you || view.phase !== "main" ) return null;
    return table;
  },

  // A click on a dock button that is there and enabled; false otherwise.
  press( selector ) {
    const button = document.querySelector( selector );
    if ( !button || button.disabled || button.offsetParent === null ) return false;
    button.click();
    return true;
  },

  roll() {
    const table = this.table();
    const view = table && table.view;
    if ( !view || !view.legal || view.actor !== view.you || !view.legal.can_roll ) return false;
    table.move( { type: "roll" } );
  },

  endTurn() {
    const table = this.acting();
    if ( !table ) return false;
    table.move( { type: "end_turn" } );
  },

  trade() {
    const table = this.acting();
    if ( !table ) return false;
    table.tradeDialog();
  },

  build( mode , can ) {
    const table = this.acting();
    if ( !table || !table.view.legal[ can ] ) return false;
    if ( table.mode !== mode ) table.setMode( mode );
  },

  buyCard() {
    const table = this.acting();
    if ( !table || !table.view.legal.can_buy || table.view.cities ) return false;
    table.move( { type: "buy_card" } );
  },

  guide() {
    const table = this.table();
    if ( !table || !table.mine() ) return false;
    table.openGuide();
  },

  cancelBuild() {
    const table = this.table();
    if ( !table || !table.mode ) return false;
    table.setMode( null );
  },

  // An offer someone else made that this seat can answer.
  answerable() {
    const table = this.table();
    if ( !table ) return null;
    const view = table.view;
    if ( !view.trade || view.trade.from === view.you || !view.legal || !view.legal.can_respond || table.quietOffer() ) return null;
    return table;
  },

  accept() {
    const table = this.answerable();
    if ( !table ) return false;
    const hand = table.mine().hand;
    if ( !table.view.trade.want.every( ( n , i ) => hand[ i ] >= n ) ) return false;
    table.move( { type: "respond_trade" , answer: "accept" } );
  },

  decline() {
    const table = this.answerable();
    if ( !table ) return false;
    table.move( { type: "respond_trade" , answer: "decline" } );
  },

  counter() {
    const table = this.answerable();
    if ( !table ) return false;
    table.counterDialog();
  },

  zoom( factor ) {
    if ( !this.table() ) return false;
    if ( factor ) Board.zoomBy( factor );
    else Board.fit();
  },

  autoplay() {
    const table = this.table();
    if ( !table || !table.mine() || table.view.phase === "finished" ) return false;
    table.toggleAutoplay();
  },

  skip() {
    const table = this.table();
    if ( !table || !table.pacing() ) return false;
    table.skipToLive();
  },
};

[
  { id: "game_roll" , keys: [ "R" ] , run: () => PlayKeys.roll() },
  { id: "game_end_turn" , keys: [ "E" ] , run: () => PlayKeys.endTurn() },
  { id: "game_trade" , keys: [ "T" ] , run: () => PlayKeys.trade() },
  { id: "game_road" , keys: [ "1" ] , run: () => PlayKeys.build( "road" , "can_road" ) },
  { id: "game_settlement" , keys: [ "2" ] , run: () => PlayKeys.build( "settlement" , "can_settlement" ) },
  { id: "game_city" , keys: [ "3" ] , run: () => PlayKeys.build( "city" , "can_city" ) },
  { id: "game_buy_card" , keys: [ "4" ] , run: () => PlayKeys.buyCard() },
  { id: "game_guide" , keys: [ "G" ] , run: () => PlayKeys.guide() },
  { id: "game_cancel_build" , keys: [ "Escape" ] , run: () => PlayKeys.cancelBuild() },
  { id: "game_accept" , keys: [ "A" ] , run: () => PlayKeys.accept() },
  { id: "game_decline" , keys: [ "D" ] , run: () => PlayKeys.decline() },
  { id: "game_counter" , keys: [ "C" ] , run: () => PlayKeys.counter() },
  { id: "game_zoom_in" , keys: [ "+" , "=" ] , run: () => PlayKeys.zoom( 1.25 ) },
  { id: "game_zoom_out" , keys: [ "-" , "_" ] , run: () => PlayKeys.zoom( 0.8 ) },
  { id: "game_zoom_fit" , keys: [ "0" ] , run: () => PlayKeys.zoom( 0 ) },
  { id: "game_autoplay" , keys: [ "Ctrl+A" ] , run: () => PlayKeys.autoplay() },
  { id: "game_skip" , keys: [ "L" ] , run: () => PlayKeys.skip() },
].forEach( ( action ) => Shortcuts.register( Object.assign( { label: "shortcuts." + action.id , group: "shortcuts.group_game" } , action ) ) );
