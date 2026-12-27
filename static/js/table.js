// The game at a table: what play.js shows inside #board-stage once a game is
// loaded. In the lobby it is the start card; once dealt it is the map
// (js/board.js), the status line and dice, an open trade, and the dock with
// your hand, your development cards and the moves you can make. It also
// fills the panel's Players and Log tabs.
//
// The server holds the game. Every move is POST /api/games/<id>/act, which
// answers with this seat's new view; everyone else hears "game-changed" from
// the games stream and asks for theirs. Legal moves come from view.legal, so
// nothing here decides the rules: it only offers what the server allows.
const Table = {
  me: null,
  game: null,
  view: null,
  // The newest view of the live game. view is what is drawn: the same,
  // unless a replay (js/replay.js) is showing an earlier version.
  live: null,
  mode: null,
  busy: false,
  prompted: "",
  // How many dialogs have opened: a choice only closes its own.
  dialogs: 0,
  modal: null,
  // What the trades are for: a guideItems key, null when cleared, undefined
  // until one is picked (the closest one is suggested).
  tradeGoal: undefined,
  // The trade dialog while it is open: { id (its dialog number) , refresh }.
  tradeWatch: null,

  init( me ) {
    this.me = me;
    Board.init( Dom.get( "board-svg" ) , ( act , index ) => this.pick( act , index ) );
    Dom.get( "table-start" ).addEventListener( "click" , ( event ) => Dom.busy( event.currentTarget , () => this.start() ) );
    Dom.get( "table-add-bot" ).addEventListener( "click" , ( event ) => Dom.busy( event.currentTarget , () => this.lobbyChange( () => Api.addBot( this.game.id ) ) ) );
    Dom.get( "table-zoom-in" ).addEventListener( "click" , () => Board.zoomBy( 1.25 ) );
    Dom.get( "table-zoom-out" ).addEventListener( "click" , () => Board.zoomBy( 0.8 ) );
    Dom.get( "table-zoom-fit" ).addEventListener( "click" , () => Board.fit() );
    Dom.get( "table-autoplay" ).addEventListener( "change" , () => this.toggleAutoplay() );
    Dom.get( "table-open-to-trades" ).addEventListener( "change" , ( event ) => this.setOpenToTrades( event.currentTarget.checked ) );
    Dom.get( "table-pace" ).addEventListener( "change" , ( event ) => {
      const value = event.currentTarget.value;
      this.setPace( value === "" ? null : Number( value ) , false );
    } );
    Dom.get( "account-pace" ).addEventListener( "change" , ( event ) => this.setPace( Number( event.currentTarget.value ) , true ) );
    Dom.get( "account-trade-stays" ).addEventListener( "change" , ( event ) => this.setTradeStays( event.currentTarget.checked ) );
    Dom.get( "account-possible-offers" ).addEventListener( "change" , ( event ) => this.setPossibleOffers( event.currentTarget.checked ) );
    this.renderAccountOptions();
    // Zoom, Esc and the moves have keys in js/play_keys.js.
  },

  resourceName( index ) { return this.view ? this.view.resources[ index ] : [ "wood" , "brick" , "wool" , "grain" , "ore" ][ index ]; },
  // Whether seat has a choice to make before play goes on.
  choosing( seat ) { return ( this.view.choices || [] ).some( ( choice ) => choice.seat === seat ); },
  resources() { return this.view ? this.view.resources : [ "wood" , "brick" , "wool" , "grain" , "ore" ]; },
  // A resource's picture and its name, for a button or a row.
  named( name ) {
    return Dom.el( "span" , { class: "art-label" , children: [ this.icon( name ) , Dom.el( "span" , { text: this.word( name ) } ) ] } );
  },
  // The picture of a resource, commodity or card.
  icon( name ) {
    // Trade Wagons: its own pictures for the cards that differ.
    if ( this.view && this.view.commerce && [ "journey" , "knight" ].includes( name ) ) return ArtTradersCards.icon( name === "journey" ? "swift_journey" : "wagon_knight" );
    if ( this.view && this.view.siege && Traders.siegeIcons[ name ] ) return ArtTradersCards.icon( Traders.siegeIcons[ name ] );
    return this.view && this.view.cities && Cities.icon( name ) || Art.icon( name );
  },
  word( name ) { return I18n.get( "game.resources." + name ); },
  // "2:1 Wood", or "3:1" for a harbor that takes anything ("any").
  harborName( name ) {
    return name === "any" ? I18n.get( "game.board.harbor_any" ) : I18n.get( "game.board.harbor" ) + " " + this.word( name );
  },
  fill( key , values ) {
    let text = I18n.get( key );
    Object.entries( values || {} ).forEach( ( [ name , value ] ) => {
      text = text.split( "{" + name + "}" ).join( String( value ) );
    } );
    return text;
  },
  player( seat ) { return this.view && seat >= 0 ? this.view.players[ seat ] : null; },
  nameOf( seat ) {
    const player = this.player( seat );
    // Past the players come a duel's neutral colors, whose knights are named
    // by such a number.
    if ( !player && Duel.on() && seat >= this.view.players.length ) return Duel.name( seat - this.view.players.length );
    return player ? Avatar.name( player.user_id , player.name ) : "";
  },
  you() { return this.view ? this.view.you : -1; },
  mine() { return this.player( this.you() ); },

  // "2 Wood, 1 Brick" from a list of counts.
  // gold is coins beside the cards (T-6), left out when there are none.
  resText( counts , gold ) {
    const parts = [];
    ( counts || [] ).forEach( ( n , i ) => {
      if ( n > 0 ) parts.push( n + " " + this.word( this.resourceName( i ) ) );
    } );
    if ( gold > 0 ) parts.push( this.fill( "game.traders.gold.amount" , { n: gold } ) );
    return parts.length ? parts.join( ", " ) : I18n.get( "game.trade.nothing" );
  },

  // Chips with an icon per resource, for offers and costs.
  resChips( counts , gold ) {
    const chips = [];
    ( counts || [] ).forEach( ( n , i ) => {
      if ( n <= 0 ) return;
      const name = this.resourceName( i );
      chips.push( Dom.el( "span" , { class: "res-chip res-" + name , attrs: { title: this.word( name ) } , children: [
        this.icon( name ),
        Dom.el( "span" , { class: "res-count" , text: String( n ) } ),
        Dom.el( "span" , { class: "visually-hidden" , text: " " + this.word( name ) } ),
      ] } ) );
    } );
    if ( gold > 0 ) chips.push( Traders.goldChip( gold ) );
    if ( !chips.length ) chips.push( Dom.el( "span" , { class: "text-body-secondary" , text: I18n.get( "game.trade.nothing" ) } ) );
    return Dom.el( "span" , { class: "res-chips" , children: chips } );
  },

  costText( cost ) {
    return I18n.get( "game.dock.cost" ).replace( "{cost}" , () => this.resText( cost ) );
  },

  // ---- loading -------------------------------------------------------------

  // play.js has the game row: a lobby shows the start card, a dealt game
  // fetches this seat's view, unless play.js already has it (view).
  async show( game , view ) {
    const changedGame = !this.game || this.game.id !== game.id;
    this.game = game;
    if ( changedGame ) this.reset();
    if ( game.status === "lobby" ) {
      this.view = null;
      this.live = null;
      this.renderLobby();
      return;
    }
    let reply = view ? { view: view } : null;
    if ( !reply ) {
      try {
        reply = await Api.gameState( game.id );
      } catch ( error ) {
        App.showError( error.message );
        return;
      }
    }
    if ( !this.game || this.game.id !== game.id ) return;
    this.take( reply.view );
  },

  // Drops what belongs to the table shown before.
  reset() {
    Board.zoom = 1;
    Board.center = null;
    this.view = null;
    this.live = null;
    this.mode = null;
    this.prompted = "";
    this.tradeGoal = undefined;
    this.stopPlayback();
    Board.drawn = null;
    Replay.forget();
  },

  // No table shows: another one is on its way, or this one is gone.
  clear() {
    this.close();
    this.game = null;
    this.reset();
    this.hidePieces();
    Dom.show( Dom.get( "table-lobby" ) , false );
    Dom.swap( Dom.get( "play-log" ) );
    Dom.show( Dom.get( "replay-open" ) , false );
    AdminGames.renderTable();
  },

  hidePieces() {
    this.pieceIds.concat( [ "table-zoom" ] ).forEach( ( id ) => Dom.show( Dom.get( id ) , false ) );
    this.showMap( false );
  },

  // Whether id is still the table shown, for a reply that took a while.
  isShown( id ) { return Boolean( this.game && this.game.id === id ); },

  // A newer view than the one showing (a slow reply never rolls it back).
  // While a replay shows, a live view is only kept, for when it ends.
  //
  // A view a few moves ahead of the one showing (bots, or autoplay, moved
  // meanwhile) is played up to one move at a time, so each move can be seen.
  // That never leaves the table behind: the moves share one pace (paceMs)
  // between them, and anything further behind than maxBehind, a hidden page,
  // or a live game waiting on this person goes straight to the live game,
  // unless what it is behind by is this person's own turn (playedForYou).
  take( view ) {
    if ( this.live && view.version < this.live.version ) return;
    this.live = Cities.pad( view );
    // By this device's clock, so a wrong one does not matter.
    if ( view.trade && view.trade_ms ) view.trade.deadline = Date.now() + view.trade_ms;
    if ( this.passedOver( view ) ) view.trade = null;
    if ( Replay.active ) return;
    const shown = this.view ? this.view.version : null;
    const catchUp = shown !== null && view.version > shown + 1 && this.paceMs() > 0 && !this.mustBeLive();
    if ( catchUp ) {
      if ( !this.playing ) this.playBack();
      return;
    }
    if ( this.playing ) this.stopPlayback();
    Board.flash = shown !== null && view.version > shown;
    this.view = view;
    this.render();
  },

  // ---- pace and autoplay ---------------------------------------------------

  // Whether moves are being played up to the live game.
  playing: false,
  // Bumped to stop a playback that is waiting.
  playSeq: 0,

  // How long each computer move shows: this table's choice, else the account's.
  paceMs() {
    const seat = this.game && ( this.game.seats || [] ).find( ( one ) => one.user_id === this.me.id );
    if ( seat && seat.pace_ms != null ) return seat.pace_ms;
    return this.me && this.me.pace_ms != null ? this.me.pace_ms : 800;
  },

  // The most moves shown one at a time, and the longest wait for one of them.
  maxBehind: 4,
  maxFetchMs: 1500,

  // Whether the live game has to show now, with no moves played up to it.
  mustBeLive() {
    const live = this.live;
    if ( document.hidden || live.version - this.view.version > this.maxBehind ) return true;
    const legal = live.legal;
    if ( live.you < 0 || !legal ) return false;
    const asked = live.trade && legal.can_respond && !live.trade.responses[ live.you ];
    return Boolean( ( live.actor === live.you && !this.playedForYou() ) || legal.discard > 0 || legal.choice || asked );
  },

  // Whether the moves still to show are your own turn's, made somewhere else (an
  // agent playing for you): they are played up to like anybody's. An open
  // trade window needs the live game to act on.
  playedForYou() {
    const view = this.view;
    return view.you >= 0 && view.actor === view.you && view.turn_no === this.live.turn_no && !this.tradeOpen();
  },

  pacing() {
    return this.playing;
  },

  async playBack() {
    const seq = ++this.playSeq;
    this.playing = true;
    const gameId = this.game.id;
    const still = () => this.playSeq === seq && !Replay.active && this.game && this.game.id === gameId && this.live;
    try {
      while ( still() && this.view.version < this.live.version ) {
        const next = this.view.version + 1;
        // Each earlier move is one request: past the budget, straight to now.
        let view = next === this.live.version || this.mustBeLive() || !this.historyBudget() ? this.live : null;
        if ( !view ) {
          try {
            // An earlier move is shown, never played: no moves on it.
            const late = new Promise( ( done , fail ) => window.setTimeout( () => fail( new Error( "late" ) ) , this.maxFetchMs ) );
            view = Cities.pad( ( await Promise.race( [ Api.gameVersion( gameId , next ) , late ] ) ).view );
            if ( this.passedOver( view ) ) view.trade = null;
            view.legal = null;
          } catch ( error ) {
            view = this.live;
          }
        }
        if ( !still() ) break;
        Board.flash = true;
        this.view = view;
        this.render();
        const behind = this.live.version - this.view.version;
        if ( behind > 0 ) await new Promise( ( done ) => window.setTimeout( done , this.paceMs() / ( behind + 1 ) ) );
      }
    } finally {
      if ( this.playSeq === seq ) {
        this.playing = false;
        if ( still() && this.view !== this.live ) {
          this.view = this.live;
          this.render();
        }
      }
    }
  },

  // At most historyMax requests for earlier moves a minute, so a fast pace
  // with busy bots stays well inside the server's request limit.
  historyMax: 30,
  historyTimes: [],
  historyBudget() {
    const now = Date.now();
    this.historyTimes = this.historyTimes.filter( ( at ) => now - at < 60000 );
    if ( this.historyTimes.length >= this.historyMax ) return false;
    this.historyTimes.push( now );
    return true;
  },

  stopPlayback() {
    this.playSeq++;
    this.playing = false;
  },

  // Straight to the live game, past the moves still to show.
  skipToLive() {
    this.stopPlayback();
    if ( !this.live || Replay.active ) return;
    this.view = this.live;
    this.render();
  },

  paceSteps: [ 0 , 300 , 800 , 1500 , 2500 ],

  paceName( ms ) {
    return I18n.get( "game.pace.step_" + ms );
  },

  option( value , text , chosen ) {
    return Dom.el( "option" , { text: text , attrs: Object.assign( { value: value } , chosen ? { selected: "" } : {} ) } );
  },

  // The account's own choices, on the Account screen: the usual pace and
  // whether the trade window stays open.
  renderAccountOptions() {
    const account = this.me.pace_ms != null ? this.me.pace_ms : 800;
    Dom.swap( Dom.get( "account-pace" ) , ...this.paceSteps.map( ( ms ) => this.option( String( ms ) , this.paceName( ms ) , ms === account ) ) );
    Dom.get( "account-trade-stays" ).checked = Boolean( this.me.trade_stays_open );
    Dom.get( "account-possible-offers" ).checked = this.me.possible_offers_only !== false;
  },

  // The Options tab's switches (autoplay, open to trades) and this table's pace.
  renderOptions() {
    const me = this.view && this.mine();
    Dom.show( Dom.get( "play-pace-options" ) , Boolean( me ) );
    if ( !me ) return;
    const autoplay = Dom.get( "table-autoplay" );
    autoplay.checked = Boolean( me.auto );
    autoplay.disabled = this.view.phase === "finished" || Replay.active;
    const open = Dom.get( "table-open-to-trades" );
    open.checked = !me.closed_to_trades;
    open.disabled = autoplay.disabled;
    const seat = ( this.game.seats || [] ).find( ( one ) => one.user_id === this.me.id );
    const own = seat && seat.pace_ms != null ? String( seat.pace_ms ) : "";
    const account = this.me.pace_ms != null ? this.me.pace_ms : 800;
    const option = ( value , text , chosen ) => this.option( value , text , chosen );
    Dom.swap( Dom.get( "table-pace" ) ,
      option( "" , this.fill( "game.pace.use_account" , { pace: this.paceName( account ) } ) , own === "" ) ,
      ...this.paceSteps.map( ( ms ) => option( String( ms ) , this.paceName( ms ) , own === String( ms ) ) ) );
  },

  async toggleAutoplay() {
    const me = this.mine();
    if ( !me || !this.game ) return;
    const on = !me.auto;
    try {
      await Api.seatOptions( this.game.id , { autoplay: on } );
      Dom.toast( I18n.get( on ? "game.autoplay.on_toast" : "game.autoplay.off_toast" ) , "ok" );
      await this.refetch();
    } catch ( error ) {
      App.showError( error.message );
    }
  },

  // The table shown as the server has it now, after a setting that a reply
  // brings no view for.
  async refetch() {
    const id = this.game && this.game.id;
    if ( !id ) return;
    const reply = await Api.gameState( id );
    if ( !this.isShown( id ) ) return;
    this.game = reply.game;
    this.take( reply.view );
  },

  // Whether this person is asked about trade offers, at every table. While
  // they are not, the server declines each offer for them.
  async setOpenToTrades( on ) {
    try {
      const reply = await Api.setOpenToTrades( on );
      this.me.open_to_trades = reply.open;
      Dom.toast( I18n.get( reply.open ? "game.trade.open_on_toast" : "game.trade.open_off_toast" ) , "ok" );
      await this.refetch();
    } catch ( error ) {
      App.showError( error.message );
      this.renderOptions();
    }
  },

  // Whether the trade window stays open after a trade, at every table.
  async setTradeStays( on ) {
    try {
      const reply = await Api.setTradeWindow( on );
      this.me.trade_stays_open = reply.stays_open;
      Dom.toast( I18n.get( "ui.saved" ) , "ok" );
    } catch ( error ) {
      App.showError( error.message );
    }
    this.renderAccountOptions();
  },

  // Whether bots offer only trades this person has the cards for.
  async setPossibleOffers( on ) {
    try {
      const reply = await Api.setBotOffers( on );
      this.me.possible_offers_only = reply.possible_only;
      Dom.toast( I18n.get( "ui.saved" ) , "ok" );
    } catch ( error ) {
      App.showError( error.message );
    }
    this.renderAccountOptions();
  },

  // A bot's offer that passes this person over is not theirs to see.
  passedOver( view ) {
    return Boolean( view.trade && view.phase === "main" && view.you >= 0 && view.trade.from !== view.you && view.legal && !view.legal.can_respond );
  },

  // A wide screen: the trade window has two columns.
  wide() { return window.matchMedia( "(min-width: 992px)" ).matches; },

  // Whether the trade window is open. It shows your own offer and its answers,
  // so the board does not show them as well.
  tradeOpen() { return Boolean( this.tradeWatch && this.tradeWatch.id === this.dialogs ); },

  // The pace at this table (null: the account's) or for every table.
  async setPace( ms , everywhere ) {
    try {
      if ( everywhere ) {
        const reply = await Api.setPace( ms );
        this.me.pace_ms = reply.pace_ms;
      } else if ( this.game ) {
        const reply = await Api.seatOptions( this.game.id , ms === null ? { clear_pace: true } : { pace_ms: ms } );
        const seat = this.isShown( reply.game_id ) && ( this.game.seats || [] ).find( ( one ) => one.user_id === this.me.id );
        if ( seat ) seat.pace_ms = reply.pace_ms;
      }
      Dom.toast( I18n.get( "ui.saved" ) , "ok" );
      this.renderOptions();
      this.renderAccountOptions();
    } catch ( error ) {
      App.showError( error.message );
    }
  },

  // Replay shows an earlier version of the game, read only.
  showReplay( view ) {
    this.view = Cities.pad( view );
    if ( this.passedOver( this.view ) ) this.view.trade = null;
    this.mode = null;
    this.render();
  },

  async start() {
    try {
      const id = this.game.id;
      const reply = await Api.startGame( id );
      if ( !this.isShown( id ) ) return;
      Dom.toast( I18n.get( "game.lobby.started_toast" ) , "ok" );
      await this.show( reply.game );
    } catch ( error ) {
      App.showError( error.message );
    }
  },

  // The host adds or removes a bot; the lobby redraws from the reply.
  async lobbyChange( call ) {
    try {
      const id = this.game.id;
      const reply = await call();
      if ( this.isShown( id ) ) await this.show( reply.game );
    } catch ( error ) {
      App.showError( error.message );
    }
  },

  async move( move ) {
    if ( this.busy || Replay.active ) return false;
    this.busy = true;
    try {
      const id = this.game.id;
      const reply = await Api.gameMove( id , move );
      // Another table was opened meanwhile: the move is made, but not shown.
      if ( !this.isShown( id ) ) return true;
      this.game = reply.game;
      this.mode = null;
      this.take( reply.view );
      return true;
    } catch ( error ) {
      App.showError( error.message );
      return false;
    } finally {
      this.busy = false;
    }
  },

  // ---- drawing -------------------------------------------------------------

  // Every piece of the table's controls (js/layout.js places each one).
  pieceIds: [ "table-status" , "table-dice" , "table-trade" , "table-actions" , "table-roll" , "table-end" , "table-hand" , "table-builds" , "table-offer" , "table-cards" , "table-auto" ],

  renderLobby() {
    const game = this.game;
    Dom.show( Dom.get( "table-lobby" ) , true );
    this.hidePieces();
    Dom.text( Dom.get( "table-lobby-text" ) , this.fill( "game.lobby.waiting" , { seated: game.seats.length , max: game.max_players } ) );
    AdminGames.renderTable();
    const host = game.host_id === this.me.id;
    const enough = game.seats.length >= 2;
    Dom.show( Dom.get( "table-start" ) , host );
    Dom.get( "table-start" ).disabled = !enough;
    Dom.show( Dom.get( "table-add-bot" ) , host && game.seats.length < game.max_players );
    Dom.swap( Dom.get( "table-lobby-seats" ) , ...game.seats.map( ( seat ) => {
      const children = [
        Dom.el( "span" , { class: "seat-swatch seat-color-" + seat.color , attrs: { "aria-hidden": "true" } } ),
        seat.bot ? Dom.el( "i" , { class: "bi bi-robot" , attrs: { "aria-hidden": "true" } } ) : Avatar.of( seat.user_id , seat.name , "sm" ),
        Dom.el( "span" , { text: seat.name } ),
      ];
      if ( seat.bot && host ) {
        children.push( Dom.el( "button" , { class: "btn btn-sm btn-link p-0 ms-1 text-body-secondary" ,
          attrs: { type: "button" , "data-write": "" , title: I18n.get( "game.lobby.remove_bot" ) , "aria-label": this.fill( "game.lobby.remove_bot_named" , { name: seat.name } ) } ,
          children: [ Dom.el( "i" , { class: "bi bi-x-lg" , attrs: { "aria-hidden": "true" } } ) ] ,
          on: { click: ( event ) => Dom.busy( event.currentTarget , () => this.lobbyChange( () => Api.removeBot( this.game.id , seat.user_id ) ) ) } } ) );
      }
      return Dom.el( "li" , { class: "badge rounded-pill text-bg-light border d-inline-flex align-items-center gap-1 fw-normal" , attrs: { "data-key": "lobby-seat-" + seat.user_id } , children: children } );
    } ) );
    Dom.text( Dom.get( "table-lobby-hint" ) , I18n.get( host && !enough ? "game.lobby.need_more" : "game.lobby.host_starts" ) );
    Dom.text( Dom.get( "table-lobby-settings" ) , Games.summary( game ) );
    Dom.swap( Dom.get( "play-log" ) );
    Dom.show( Dom.get( "replay-open" ) , false );
  },

  // An <svg> has no .hidden property, so Dom.show cannot fold it.
  showMap( shown ) {
    Dom.get( "board-svg" ).toggleAttribute( "hidden" , !shown );
  },

  render() {
    Dom.show( Dom.get( "table-lobby" ) , false );
    this.showMap( true );
    Dom.show( Dom.get( "table-status" ) , true );
    Dom.show( Dom.get( "table-zoom" ) , true );
    if ( this.view.phase !== "main" && !( this.view.phase === "roll" && this.rollModes.includes( this.mode ) ) ) this.mode = null;
    Board.draw( this.view , this.picks() );
    this.renderStatus();
    this.renderTrade();
    this.renderDock();
    this.renderGuide();
    this.renderPlayers();
    this.renderLog();
    this.renderOptions();
    if ( this.tradeOpen() ) this.tradeWatch.refresh();
    // The next choice takes over an open dialog before a stale one is closed: a
    // dialog cannot open again while it is still closing.
    this.prompt();
    this.closeStale();
    AdminGames.renderTable();
  },

  // The modes that work before the roll too: fish may buy a road, a ship or a
  // bridge, or move a knight (Fishing Grounds), and tokens may send the bandit
  // away (a duel).
  rollModes: [ "fish_road" , "fish_ship" , "fish_bridge" , "fish_march" , "send_robber" , "cash_knight" ],

  // Which spots on the map can be pressed now.
  picks() {
    const view = this.view;
    const legal = view.legal;
    if ( Replay.active || !legal ) return null;
    // A choice answered on the map can be anybody's.
    if ( view.phase === "choice" ) return Explorers.choicePicks() || Traders.choicePicks() || Cities.choicePicks();
    if ( view.actor !== view.you ) return null;
    switch ( view.phase ) {
      case "setup_settlement": return [ { kind: "vertex" , act: "build_settlement" , spots: legal.settlements } ];
      case "setup_road":
      case "road_building": return Sea.routePicks( legal );
      case "robber": return [ { kind: "hex" , act: "move_robber" , spots: legal.robber } , { kind: "hex" , act: "move_pirate" , spots: legal.pirate } , { kind: "ground" , act: "berth_robber" , spots: legal.berths || [] } ];
      case "main":
        if ( this.mode === "road" ) return [ { kind: "edge" , act: "build_road" , spots: legal.roads } ];
        if ( this.mode === "settlement" ) return [ { kind: "vertex" , act: "build_settlement" , spots: legal.settlements } ];
        if ( this.mode === "city" ) return [ { kind: "vertex" , act: "build_city" , spots: legal.cities } ];
        return this.mode ? Cities.picks( this.mode ) || Traders.picks( this.mode ) || Explorers.picks( this.mode ) || Sea.picks( this.mode , legal ) : Traders.movePicks() || Explorers.fleetPicks();
      case "roll": return this.rollModes.includes( this.mode ) ? Traders.picks( this.mode ) : null;
      default: return null;
    }
  },

  // act is the move a spot makes (picks); Cities and Sea have their own.
  pick( act , index ) {
    if ( Replay.active ) return;
    switch ( act ) {
      case "move_robber": this.move( { type: act , hex: index } ); break;
      case "berth_robber": this.move( { type: "move_robber" , ground: index } ); break;
      case "build_road": this.move( { type: act , edge: index } ); break;
      case "build_settlement":
      case "build_city": this.move( { type: act , vertex: index } ); break;
      default: if ( !Cities.pick( act , index ) && !Traders.pick( act , index ) && !Explorers.pick( act , index ) ) Sea.pick( act , index );
    }
  },

  setMode( mode ) {
    this.mode = this.mode === mode ? null : mode;
    Sea.from = -1;
    Cities.from = -1;
    Cities.card = null;
    Traders.marching = -1;
    Explorers.reset();
    this.render();
  },

  statusText() {
    const view = this.view;
    const youAct = view.you >= 0 && view.actor === view.you;
    const name = this.nameOf( view.actor );
    if ( view.phase === "finished" ) {
      if ( view.winner < 0 ) return I18n.get( "game.status.ended" );
      if ( this.winners().length > 1 ) return this.fill( "game.status.finished_shared" , { names: this.winners().map( ( seat ) => this.nameOf( seat ) ).join( ", " ) } );
      return view.winner === view.you ? I18n.get( "game.status.finished_you" ) : this.fill( "game.status.finished" , { name: this.nameOf( view.winner ) } );
    }
    if ( view.phase === "discard" ) {
      const owed = view.legal ? view.legal.discard : 0;
      const why = Cities.sabotage() ? "sabotage" : "discard";
      return owed > 0 ? this.fill( "game.status." + why + "_you" , { count: owed } ) : I18n.get( "game.status." + why );
    }
    if ( view.phase === "choice" ) {
      const mine = view.legal && view.legal.choice;
      if ( mine ) return this.fill( "game.status." + ( mine.gold ? mine.kind + "_pay" : Duel.choiceKey( mine.kind ) ) + "_you" , Object.assign( { count: mine.count , gold: mine.gold } , Traders.ballot() ) );
      const kind = view.choices[ 0 ].kind;
      const names = view.players.map( ( player , seat ) => ( view.choices.some( ( choice ) => choice.seat === seat && choice.kind === kind ) ? this.nameOf( seat ) : "" ) ).filter( Boolean );
      return this.fill( "game.status." + kind , { names: names.join( ", " ) } );
    }
    // An earlier move being shown has no moves of its own (playBack).
    const legal = view.legal || {};
    let key = view.phase;
    if ( view.phase === "main" && view.paired ) key = "paired";
    if ( view.phase === "main" && view.building ) key = "building";
    // Raider Coast: once knights march the action phase is over.
    if ( view.phase === "main" && view.siege && view.siege.marching ) key = "march";
    // Trade Wagons: once the wagon moves the action phase is over.
    if ( view.phase === "main" && view.commerce && view.commerce.moving ) key = "cart";
    // All five scenarios: knights and then the wagon, after any vote.
    if ( key === "march" && Traders.allFive() ) key = "closing";
    key += youAct ? "_you" : "";
    // These three say more where there are ships and a pirate.
    if ( view.map && ( [ "setup_road_you" , "road_building_you" ].includes( key ) || ( key === "robber_you" && ( legal.pirate || [] ).length ) ) ) key += "_sea";
    // All five scenarios: the bandit may also go to a fishing ground.
    if ( key === "robber_you" && ( legal.berths || [] ).length ) key += "_grounds";
    key = Cities.statusKey( key );
    // Landfall: no cards to play, and once a ship moves the building is over.
    key = Explorers.statusKey( key );
    if ( view.events && key === "roll_you" ) key = "roll_you_events";
    if ( view.events && key === "roll_you_cities" ) key = "roll_you_draw";
    key = Duel.statusKey( key );
    let text = this.fill( "game.status." + key , { name: name , count: view.free_roads , mp: view.commerce ? view.commerce.mp : 0 } );
    if ( youAct && this.mode ) text += " " + ( Cities.modeHint( this.mode ) || Traders.modeHint( this.mode ) || Explorers.modeHint( this.mode ) || Sea.modeHint( this.mode ) );
    else if ( youAct && view.phase === "road_building" && ( legal.repairs || [] ).length ) text += " " + I18n.get( "game.traders.hint.repair_free" );
    else if ( youAct && view.phase === "main" ) text += Traders.voteHint() || Traders.siegeHint() + Traders.wagonHint() + Explorers.hint();
    if ( view.you < 0 ) text += " " + I18n.get( "game.status.spectating" );
    return text;
  },

  // Whoever won: more than one seat when a game ends in a tie.
  winners() {
    const view = this.view;
    if ( view.winners && view.winners.length ) return view.winners;
    return view.winner >= 0 ? [ view.winner ] : [];
  },

  renderStatus() {
    const view = this.view;
    const status = Dom.get( "table-status" );
    const actor = this.player( view.phase === "finished" ? view.winner : view.actor );
    Dom.swap( status ,
      actor ? Dom.el( "span" , { class: "seat-swatch seat-color-" + actor.color , attrs: { "aria-hidden": "true" } } ) : Dom.el( "span" ),
      Dom.el( "span" , { text: this.statusText() } ) );
    const dice = Dom.get( "table-dice" );
    const rolled = view.dice[ 0 ] > 0;
    Dom.show( dice , rolled );
    if ( rolled ) {
      dice.setAttribute( "aria-label" , this.fill( "game.dock.dice" , { a: view.dice[ 0 ] , b: view.dice[ 1 ] } ) );
      const event = view.cities ? view.cities.event : "";
      // With Cities & Knights the red die matters by itself: it is the red one.
      const faces = view.dice.map( ( n , i ) => Art.die( n , view.cities ? i === 0 : view.dice[ 0 ] + view.dice[ 1 ] === 7 ) );
      if ( event ) {
        faces.push( ArtKnights.eventDie( event ) );
        dice.setAttribute( "aria-label" , this.fill( "game.cities.dice" , { a: view.dice[ 0 ] , b: view.dice[ 1 ] , event: event === "ship" ? I18n.get( "game.cities.event_ship" ) : Cities.trackName( event ) } ) );
      }
      // With the event deck the dice only show the card's number.
      const card = Traders.eventFace();
      if ( card ) {
        faces.push( card );
        dice.setAttribute( "aria-label" , Traders.diceLabel() );
      }
      Dom.swap( dice , ...faces );
    }
  },

  // A computer player's offer waits only so long: the seconds left to answer.
  tradeLeft( trade ) {
    return this.fill( "game.trade.time_left" , { n: Math.max( 0 , Math.ceil( ( trade.deadline - Date.now() ) / 1000 ) ) } );
  },

  // Counts the seconds down while such an offer shows.
  tradeClock( holder ) {
    window.clearInterval( this.tradeTimer );
    this.tradeTimer = window.setInterval( () => {
      const left = holder.querySelector( "[data-trade-left]" );
      const trade = this.view && this.view.trade;
      if ( !left || !trade || !trade.deadline ) {
        window.clearInterval( this.tradeTimer );
        return;
      }
      left.textContent = this.tradeLeft( trade );
    } , 1000 );
  },

  // An offer declined for this person because they are not open to trades. It
  // shows as one line, until they ask to see it (shownOffer).
  quietOffer() {
    const view = this.view;
    const me = this.mine();
    const answer = view.trade && me && view.trade.responses[ view.you ];
    return Boolean( answer && answer.auto && me.closed_to_trades && !Replay.active && this.shownOffer !== this.offerKey() );
  },

  offerKey() {
    const trade = this.view.trade;
    return [ this.view.turn_no , trade.from , trade.give , trade.want , trade.give_gold , trade.want_gold ].join( "|" );
  },

  // The open offer, for the one who made it (answers, and who to close
  // with) and for everyone else (accept, decline, counter).
  renderTrade() {
    const view = this.view;
    const holder = Dom.get( "table-trade" );
    const trade = view.trade;
    Dom.show( holder , Boolean( trade ) );
    if ( !trade ) {
      Dom.clear( holder );
      return;
    }
    const mine = trade.from === view.you && !Replay.active;
    // Your own offer shows in the trade window while that is open. With it
    // closed, or for an offer an agent made for you, it shows here.
    if ( mine && this.tradeOpen() ) {
      Dom.show( holder , false );
      Dom.clear( holder );
      return;
    }
    this.tradeClock( holder );
    if ( this.quietOffer() ) {
      Dom.swap( holder , Dom.el( "div" , { class: "card-body p-2 d-flex flex-wrap align-items-center gap-2 small" , children: [
        Dom.el( "span" , { class: "text-body-secondary me-auto" , text: this.fill( "game.trade.auto_declined" , { name: this.nameOf( trade.from ) } ) } ),
        Dom.el( "button" , { class: "btn btn-sm btn-outline-secondary" , text: I18n.get( "game.trade.show_offer" ) , attrs: { type: "button" } ,
          on: { click: () => {
            this.shownOffer = this.offerKey();
            this.renderTrade();
          } } } ),
      ] } ) );
      return;
    }
    const rows = [];
    const title = mine ? I18n.get( "game.trade.your_offer" ) : this.fill( "game.trade.offer_title" , { name: this.nameOf( trade.from ) } );
    rows.push( Dom.el( "div" , { class: "fw-semibold" , text: title } ) );
    if ( trade.deadline && !mine && !Replay.active ) rows.push( Dom.el( "div" , { class: "small text-body-secondary" , attrs: { "data-trade-left": "" } , text: this.tradeLeft( trade ) } ) );
    rows.push( Dom.el( "div" , { class: "trade-terms" , children: [
      Dom.el( "span" , { class: "text-body-secondary small" , text: I18n.get( "game.trade.gives" ) } ), this.resChips( trade.give , trade.give_gold ),
      Dom.el( "span" , { class: "text-body-secondary small" , text: I18n.get( "game.trade.wants" ) } ), this.resChips( trade.want , trade.want_gold ),
    ] } ) );
    rows.push( this.tradeAnswers( trade , mine ) );
    // What taking the offer means for a player who can answer it: they give
    // what it wants and get what it gives.
    if ( !mine && !Replay.active && view.legal && view.legal.can_respond ) {
      const hand = this.mine().hand;
      const touched = this.resources().map( ( name , i ) => i ).filter( ( i ) => trade.give[ i ] > 0 || trade.want[ i ] > 0 );
      rows.push( Dom.el( "div" , { class: "trade-stake small" , children: [
        Dom.el( "div" , { class: "d-flex flex-wrap align-items-center gap-2" , children: [
          Dom.el( "span" , { class: "text-body-secondary" , text: I18n.get( "game.trade.you_have" ) } ),
          Dom.el( "span" , { class: "res-chips" , children: touched.map( ( i ) => this.countChip( i , String( hand[ i ] ) , hand[ i ] < trade.want[ i ] ) )
            .concat( trade.give_gold || trade.want_gold ? [ Traders.goldChip( this.mine().gold || 0 , ( this.mine().gold || 0 ) < ( trade.want_gold || 0 ) ) ] : [] ) } ),
        ] } ),
        this.effectNode( trade.want , trade.give , this.tradeGoal ),
      ] } ) );
      const answer = trade.responses[ view.you ];
      if ( answer ) rows.push( Dom.el( "div" , { class: "small text-body-secondary" , text: I18n.get( "game.trade.you_" + answer.answer ) } ) );
    }
    const buttons = [];
    if ( mine ) {
      buttons.push( Dom.el( "button" , { class: "btn btn-sm btn-outline-secondary" , text: I18n.get( "game.trade.cancel_offer" ) ,
        attrs: { type: "button" , "data-write": "" } , on: { click: () => this.move( { type: "cancel_trade" } ) } } ) );
    } else if ( !Replay.active && view.legal && view.legal.can_respond ) {
      const hand = this.mine().hand;
      const can = trade.want.every( ( n , i ) => hand[ i ] >= n ) && ( this.mine().gold || 0 ) >= ( trade.want_gold || 0 );
      const accept = Dom.el( "button" , { class: "btn btn-sm btn-success" , text: I18n.get( "game.trade.accept" ) ,
        attrs: { type: "button" , "data-write": "" } , on: { click: () => this.move( { type: "respond_trade" , answer: "accept" } ) } } );
      accept.disabled = !can;
      buttons.push( accept );
      buttons.push( Dom.el( "button" , { class: "btn btn-sm btn-outline-secondary" , text: I18n.get( "game.trade.decline" ) ,
        attrs: { type: "button" , "data-write": "" } , on: { click: () => this.move( { type: "respond_trade" , answer: "decline" } ) } } ) );
      buttons.push( Dom.el( "button" , { class: "btn btn-sm btn-outline-primary" , text: I18n.get( "game.trade.counter" ) ,
        attrs: { type: "button" , "data-write": "" } , on: { click: () => this.counterDialog() } } ) );
    }
    if ( buttons.length ) rows.push( Dom.el( "div" , { class: "d-flex flex-wrap gap-2" , children: buttons } ) );
    Dom.swap( holder , Dom.el( "div" , { class: "card-body p-2 d-flex flex-column gap-2" , children: rows } ) );
  },

  // Each other player's answer to an open offer, with a button to close
  // with them for the one who made it (the table and the trade dialog).
  tradeAnswers( trade , mine ) {
    const answers = [];
    trade.responses.forEach( ( response , seat ) => {
      if ( seat === trade.from ) return;
      const children = [
        Dom.el( "span" , { class: "seat-swatch seat-color-" + this.player( seat ).color , attrs: { "aria-hidden": "true" } } ),
        Dom.el( "span" , { class: "text-truncate" , text: this.nameOf( seat ) } ),
      ];
      if ( response ) {
        children.push( Dom.el( "span" , { class: "text-body-secondary small" , text: I18n.get( "game.trade.answer_" + response.answer ) } ) );
        if ( response.answer === "counter" ) {
          children.push( Dom.el( "span" , { class: "trade-counter small" , children: [ this.resChips( response.give , response.give_gold ) , Dom.el( "i" , { class: "bi bi-arrow-left-right" , attrs: { "aria-hidden": "true" } } ) , this.resChips( response.want , response.want_gold ) ] } ) );
          if ( mine ) children.push( this.effectNode( response.give , response.want , this.tradeGoal ) );
        }
        if ( mine && response.answer !== "decline" ) {
          children.push( Dom.el( "button" , { class: "btn btn-sm btn-success ms-auto" , text: this.fill( "game.trade.take" , { name: this.nameOf( seat ) } ) ,
            attrs: { type: "button" , "data-write": "" } , on: { click: () => this.move( { type: "accept_trade" , target: seat } ) } } ) );
        }
      }
      answers.push( Dom.el( "li" , { class: "d-flex flex-wrap align-items-center gap-2" , children: children } ) );
    } );
    return Dom.el( "ul" , { class: "list-unstyled mb-0 d-flex flex-column gap-1 small" , children: answers } );
  },

  button( label , icon , options ) {
    const settings = options || {};
    const button = Dom.el( "button" , {
      class: "btn btn-sm " + ( settings.tone || "btn-outline-primary" ) + ( settings.active ? " active" : "" ),
      // The label folds away on narrower screens (style.css), so the name is
      // also the button's accessible name and the start of its tooltip.
      // A dock button makes a move, so a viewer never sees it (data-write);
      // settings.read marks one that only shows something.
      attrs: Object.assign( { type: "button" , "aria-label": label , title: settings.title ? label + " (" + settings.title + ")" : label } , settings.active ? { "aria-pressed": "true" } : {} , settings.read ? {} : { "data-write": "" } ),
      // icon is a Bootstrap icon's name or a picture from js/art.js.
      children: [ typeof icon === "string" ? Dom.el( "i" , { class: "bi " + icon , attrs: { "aria-hidden": "true" } } ) : icon , Dom.el( "span" , { class: "btn-label" , text: " " + label } ) ],
      on: { click: settings.click },
    } );
    button.disabled = Boolean( settings.disabled );
    return button;
  },

  // The pieces of the dock, each one placed on its own by js/layout.js. An
  // empty one folds away (style.css).
  dockIds: [ "table-actions" , "table-roll" , "table-end" , "table-hand" , "table-builds" , "table-offer" , "table-cards" , "table-auto" ],

  renderDock() {
    const view = this.view;
    const me = this.mine();
    this.dockIds.forEach( ( id ) => Dom.show( Dom.get( id ) , Boolean( me ) ) );
    if ( !me ) return;
    // An earlier version has nothing to play: the hand shows, no moves.
    const legal = Replay.active ? null : view.legal;

    // Eight kinds of card and twice the buttons: two columns where they stack.
    [ "table-hand" , "table-builds" ].forEach( ( id ) => Dom.get( id ).classList.toggle( "table-many" , Boolean( view.cities ) ) );
    Dom.swap( Dom.get( "table-hand" ) , ...this.resources().map( ( name , i ) => Dom.el( "span" , {
      class: "hand-card res-" + name + ( me.hand[ i ] === 0 ? " hand-empty" : "" ),
      attrs: { title: this.word( name ) },
      children: [
        Dom.el( "span" , { class: "hand-icon" , children: [ this.icon( name ) ] } ),
        Dom.el( "span" , { class: "hand-count" , text: String( me.hand[ i ] ) } ),
        Dom.el( "span" , { class: "visually-hidden" , text: " " + this.word( name ) } ),
      ],
    } ) ) );

    const counts = {};
    const fresh = {};
    ( me.dev || [] ).forEach( ( card ) => {
      counts[ card.kind ] = ( counts[ card.kind ] || 0 ) + 1;
      if ( card.turn >= view.turn_no ) fresh[ card.kind ] = ( fresh[ card.kind ] || 0 ) + 1;
    } );
    if ( view.cities ) Cities.hand( me ).forEach( ( held ) => { counts[ held.kind ] = held.count; } );
    const cards = Object.keys( counts ).map( ( kind ) => {
      const playable = legal && legal.playable.includes( kind );
      const label = I18n.get( "game.cards." + kind ) + ( counts[ kind ] > 1 ? " ×" + counts[ kind ] : "" );
      let help = this.cardHelp( kind );
      if ( fresh[ kind ] === counts[ kind ] && kind !== "victory_point" ) help += " (" + I18n.get( "game.dock.new_card" ) + ")";
      if ( playable ) {
        return Dom.el( "button" , { class: "btn btn-sm btn-warning dev-card" , children: [ this.icon( kind ) , Dom.el( "span" , { text: I18n.get( "game.dock.play" ) + ": " + label } ) ] ,
          attrs: { type: "button" , title: help , "data-write": "" } , on: { click: () => this.playCard( kind ) } } );
      }
      return Dom.el( "span" , { class: "dev-card dev-card-held" , children: [ this.icon( kind ) , Dom.el( "span" , { text: label } ) ] , attrs: { title: help } } );
    } );
    Dom.swap( Dom.get( "table-cards" ) , ...cards );

    const actions = [];
    if ( legal && legal.choice && legal.choice.kind !== "gold" ) {
      actions.push( ...( Traders.mine( legal.choice ) ? Traders.choiceButtons( legal.choice ) : Cities.choiceButtons( legal.choice ) ) );
    } else if ( legal && legal.choice ) {
      actions.push( this.button( I18n.get( "game.dock.gold" ) + " " + legal.choice.count , ArtSea.icon( "gold" ) , { tone: "btn-warning" , click: () => Sea.goldDialog() } ) );
    }
    const acting = legal && view.actor === view.you;
    if ( legal && legal.discard > 0 ) {
      actions.push( this.button( this.fill( "game.dock.discard" ) + " " + legal.discard , "bi-trash" , { tone: "btn-danger" , click: () => this.discardDialog() } ) );
    }
    if ( acting && view.phase === "steal" ) {
      actions.push( this.button( I18n.get( "game.dialog.steal_heading" ) , "bi-person-fill-down" , { tone: "btn-danger" , click: () => this.stealDialog() } ) );
    }
    const roll = [];
    if ( acting && legal.can_roll ) roll.push( this.button( I18n.get( view.events ? "game.traders.dock.draw" : "game.dock.roll" ) , view.events ? "bi-card-heading" : "bi-dice-5" , { tone: "btn-primary" , click: () => this.move( { type: "roll" } ) } ) );
    // Fish can be spent before the roll too.
    if ( acting && legal.can_roll && Traders.fishing() ) roll.push( Traders.fishButton() );
    if ( acting && legal.can_roll && Duel.tokens() ) roll.push( Duel.button() );
    // Discard and steal, roll, end turn, the builds and the trade button are
    // separate pieces, so each can sit where the person wants it.
    const builds = [];
    const offer = [];
    const end = [];
    // The guide is there on every turn, so what could be built is never
    // hidden behind whose turn it is.
    builds.push( this.guideButton() );
    if ( acting && view.phase === "main" ) {
      const costs = view.costs;
      builds.push( this.button( I18n.get( "game.dock.road" ) , Art.piece( "road" , me.color ) , { disabled: !legal.can_road , active: this.mode === "road" , title: this.costText( costs.road ) , click: () => this.setMode( "road" ) } ) );
      if ( view.map ) builds.push( Sea.shipButton( legal , costs , me ) );
      builds.push( this.button( I18n.get( "game.dock.settlement" ) , Art.piece( "settlement" , me.color ) , { disabled: !legal.can_settlement , active: this.mode === "settlement" , title: this.costText( costs.settlement ) , click: () => this.setMode( "settlement" ) } ) );
      // Landfall has no development cards, and cities only with Knights and Guilds.
      if ( !view.explorers || view.cities ) builds.push( this.button( I18n.get( "game.dock.city" ) , Art.piece( "city" , me.color ) , { disabled: !legal.can_city , active: this.mode === "city" , title: this.costText( costs.city ) , click: () => this.setMode( "city" ) } ) );
      builds.push( ...Traders.buttons( me ) );
      if ( view.explorers ) builds.push( ...Explorers.buttons( me ) );
      if ( view.cities ) builds.push( ...Cities.buttons( me ) );
      else if ( !view.explorers ) builds.push( this.button( I18n.get( "game.dock.buy_card" ) , Art.icon( "development" ) , { disabled: !legal.can_buy , title: this.costText( costs.card ) + Traders.deckText() , click: () => this.move( { type: "buy_card" } ) } ) );
      if ( view.map ) builds.push( ...Sea.buttons( legal , me ) );
      // No trading at all in a special building phase.
      offer.push( this.button( I18n.get( "game.dock.trade" ) , "bi-arrow-left-right" , { disabled: !legal.can_bank_trade && !legal.can_offer , click: () => this.tradeDialog() } ) );
      end.push( this.button( I18n.get( Traders.voteDue() ? "game.dock.hold_vote" : "game.dock.end_turn" ) , "bi-skip-end" , { tone: "btn-primary" , disabled: legal.can_end === false , title: legal.can_end === false ? I18n.get( "game.siege.bound" ) : "" , click: () => this.move( { type: "end_turn" } ) } ) );
    }
    if ( this.mode ) builds.push( this.button( I18n.get( "game.dock.cancel_build" ) , "bi-x" , { tone: "btn-outline-secondary" , click: () => this.setMode( null ) } ) );
    // Autoplay's button, for those who added it to their layout; the Options
    // tab always has the switch.
    const auto = [];
    if ( !Replay.active && view.phase !== "finished" ) {
      auto.push( this.button( I18n.get( me.auto ? "game.autoplay.on" : "game.autoplay.button" ) , "bi-robot" ,
        { tone: me.auto ? "btn-info" : "btn-outline-secondary" , active: me.auto , title: Shortcuts.keys( "game_autoplay" ).map( ( key ) => Shortcuts.caps( key ).join( "+" ) ).join( ", " ) ,
          click: () => this.toggleAutoplay() } ) );
    }
    Dom.swap( Dom.get( "table-auto" ) , ...auto );
    Dom.swap( Dom.get( "table-actions" ) , ...actions );
    Dom.swap( Dom.get( "table-roll" ) , ...roll );
    Dom.swap( Dom.get( "table-end" ) , ...end );
    Dom.swap( Dom.get( "table-builds" ) , ...builds );
    Dom.swap( Dom.get( "table-offer" ) , ...offer );
  },

  // ---- build guide ---------------------------------------------------------

  // Everything a player can build, with its cost against their hand, the
  // pieces they have left and why it can or can't be built now. It opens
  // from the builds piece as a sheet: from the bottom on a phone, the side
  // otherwise.
  allItems: [
    { key: "road" , pieces: "roads" , can: "can_road" },
    { key: "ship" , pieces: "ships" , can: "can_ship" , sea: true },
    { key: "settlement" , pieces: "settlements" , can: "can_settlement" },
    { key: "city" , pieces: "cities" , can: "can_city" },
    { key: "bridge" , pieces: "bridges" , can: "can_bridge" , rivers: true },
    { key: "card" , can: "can_buy" },
  ],
  get guideItems() {
    if ( this.view && this.view.cities ) return this.allItems.filter( ( item ) => ( !item.sea || this.view.map ) && !item.rivers && item.key !== "card" ).concat( Cities.items );
    // Landfall's ships are in the dock, and it has no cities or cards.
    if ( this.view && this.view.explorers ) return this.allItems.filter( ( item ) => [ "road" , "settlement" ].includes( item.key ) );
    return this.allItems.filter( ( item ) => ( !item.sea || ( this.view && this.view.map ) ) && ( !item.rivers || Traders.rivers() ) );
  },
  itemIcon( item , color ) {
    if ( item.cities ) return Cities.itemIcon( item , color );
    if ( !item.pieces ) return Art.icon( "development" );
    if ( item.key === "bridge" ) return Traders.piece( ArtTraders.bridge( 26 , color ) );
    return item.key === "ship" ? ArtSea.piece( "ship" , color ) : Art.piece( item.key , color );
  },
  guideCards: [ "knight" , "road_building" , "year_of_plenty" , "monopoly" , "victory_point" ],
  // What an item costs this seat now.
  itemCost( item ) { return item.cities ? Cities.itemState( item ).cost : this.view.costs[ item.key ]; },

  // What a card does, which a map may change.
  cardHelp( kind ) {
    const map = this.view.map;
    let key = kind;
    if ( map && kind === "knight" ) key = map.army ? ( map.pirate ? "knight_pirate" : kind ) : "knight_warship";
    if ( map && kind === "road_building" ) key = "road_building_sea";
    if ( Traders.siegeIcons[ kind ] ) return I18n.get( "game.siege.card_help." + kind );
    if ( this.view.commerce && kind === "knight" ) key = "knight_raider";
    if ( this.view.cities && kind !== "road_building" ) return Cities.text( "card_help." + kind );
    return I18n.get( "game.card_help." + key );
  },

  // What a build does: a road counts for nothing more on a map without the
  // longest route.
  guideEffect( item ) {
    const map = this.view.map;
    if ( item.key === "road" && ( this.view.commerce || this.view.explorers ) ) return I18n.get( "game.guide.effect.road_plain" );
    if ( item.key === "bridge" && this.view.commerce ) return I18n.get( "game.guide.effect.bridge_trade" );
    if ( item.key === "road" && map ) return I18n.get( "game.guide.effect.road_" + ( map.route ? "sea" : "plain" ) );
    if ( this.view.cities && ( item.cities || item.key === "city" ) ) return Cities.text( "effect." + item.key );
    return I18n.get( "game.guide.effect." + item.key );
  },

  // What hand lacks of cost, per resource.
  shortOf( cost , hand ) {
    return TradePlan.short( cost , hand );
  },

  guideName( item ) {
    if ( item.cities ) return Cities.itemName( item );
    return I18n.get( item.key === "card" ? "game.cards.development" : "game.dock." + item.key );
  },

  // One guide row's facts for the viewing seat.
  guideState( item ) {
    const view = this.view;
    const me = this.mine();
    const legal = Replay.active ? null : view.legal;
    const extra = item.cities ? Cities.itemState( item ) : null;
    const cost = extra ? extra.cost : view.costs[ item.key ];
    const left = extra ? extra.left : item.pieces ? me[ item.pieces ] || 0 : view.deck_count;
    const short = this.shortOf( cost , me.hand || [] );
    const missing = short.some( ( n ) => n > 0 );
    const ready = extra ? extra.ready : Boolean( legal && legal[ item.can ] );
    let status;
    if ( ready ) status = I18n.get( "game.guide.ready" );
    else if ( left <= 0 && item.cities ) status = I18n.get( "game.cities.none." + ( item.track === undefined ? item.key : "track" ) );
    else if ( left <= 0 ) status = I18n.get( item.pieces ? "game.guide.none_left" : "game.guide.deck_empty" );
    else if ( missing ) status = this.fill( "game.guide.need" , { list: this.resText( short ) } );
    else if ( view.phase === "finished" ) status = I18n.get( "game.guide.finished" );
    else if ( view.actor !== view.you ) status = I18n.get( "game.guide.not_your_turn" );
    else if ( view.phase === "roll" ) status = I18n.get( "game.guide.roll_first" );
    else if ( view.phase !== "main" ) status = I18n.get( "game.guide.not_now" );
    else status = I18n.get( item.track === undefined ? "game.guide.no_spot" : "game.cities.need_city" );
    return { cost: cost , left: left , short: short , affordable: !missing && left > 0 , ready: ready , status: status };
  },

  guideButton() {
    const count = this.guideItems.filter( ( item ) => this.guideState( item ).affordable ).length;
    const label = I18n.get( "game.dock.guide" );
    const button = this.button( label , "bi-book" , { tone: "btn-outline-success guide-button" , read: true , click: () => this.openGuide() } );
    if ( count > 0 ) {
      button.append( Dom.el( "span" , { class: "badge rounded-pill text-bg-success guide-badge" , text: String( count ) ,
        attrs: { title: this.fill( "game.guide.affordable" , { count: count } ) } } ) );
      button.setAttribute( "aria-label" , label + ", " + this.fill( "game.guide.affordable" , { count: count } ) );
    }
    return button;
  },

  // One resource's chip with any text as its count, marked when short.
  countChip( index , text , short ) {
    const name = this.resourceName( index );
    return Dom.el( "span" , { class: "res-chip res-" + name + ( short ? " res-short" : "" ) , attrs: { title: this.word( name ) } , children: [
      this.icon( name ),
      Dom.el( "span" , { class: "res-count" , text: text } ),
      Dom.el( "span" , { class: "visually-hidden" , text: " " + this.word( name ) } ),
    ] } );
  },

  // Cost chips, each marked when the hand is short of it.
  guideChips( cost , short ) {
    const chips = [];
    cost.forEach( ( n , i ) => { if ( n > 0 ) chips.push( this.countChip( i , String( n ) , short[ i ] > 0 ) ); } );
    return Dom.el( "span" , { class: "res-chips" , children: chips } );
  },

  // As a drawer or a dialog, as the person's layout says (js/layout.js).
  openGuide() {
    this.renderGuide();
    Layout.openGuide();
  },

  closeGuide() {
    Layout.closeGuide();
  },

  guideBuild( item ) {
    this.closeGuide();
    if ( item.key === "card" ) this.move( { type: "buy_card" } );
    else if ( item.cities ) Cities.itemBuild( item );
    else if ( this.mode !== item.key ) this.setMode( item.key );
  },

  renderGuide() {
    const body = Dom.get( "build-guide-body" );
    const me = this.view && this.mine();
    if ( !body || !me ) return;
    const rows = this.guideItems.map( ( item ) => {
      const state = this.guideState( item );
      const name = this.guideName( item );
      const extra = item.cities ? Cities.itemState( item ) : null;
      const left = extra ? extra.text || this.fill( "game.guide.left" , { count: extra.left , total: extra.total } ) : item.pieces
        ? this.fill( "game.guide.left" , { count: state.left , total: this.view.pieces[ item.pieces ] } )
        : this.fill( "game.guide.deck_left" , { count: state.left } );
      const build = Dom.el( "button" , { class: "btn " + ( state.ready ? "btn-success" : "btn-outline-secondary" ) + " guide-build" ,
        text: I18n.get( item.key === "card" ? "game.guide.buy" : "game.guide.build" ) ,
        attrs: { type: "button" , "data-write": "" , "aria-label": I18n.get( item.key === "card" ? "game.guide.buy" : "game.guide.build" ) + " " + name } ,
        on: { click: () => this.guideBuild( item ) } } );
      build.disabled = !state.ready;
      return Dom.el( "li" , { class: "guide-item list-group-item" + ( state.ready ? " guide-ready" : state.affordable ? " guide-affordable" : "" ) , children: [
        Dom.el( "div" , { class: "guide-icon" , children: [ this.itemIcon( item , me.color ) ] } ),
        Dom.el( "div" , { class: "guide-main" , children: [
          Dom.el( "div" , { class: "guide-head" , children: [
            Dom.el( "strong" , { text: name } ),
            Dom.el( "span" , { class: "guide-left text-body-secondary small" , text: left } ),
          ] } ),
          Dom.el( "div" , { class: "guide-effect small text-body-secondary" , text: this.guideEffect( item ) } ),
          Dom.el( "div" , { class: "guide-cost" , children: [ this.guideChips( state.cost , state.short ) ] } ),
          Dom.el( "div" , { class: "guide-status small" , text: state.status } ),
        ] } ),
        build,
      ] } );
    } );
    const held = {};
    ( me.dev || [] ).forEach( ( card ) => { held[ card.kind ] = ( held[ card.kind ] || 0 ) + 1; } );
    if ( this.view.cities ) Cities.hand( me ).forEach( ( card ) => { held[ card.kind ] = card.count; } );
    const cards = ( this.view.cities ? Cities.guideCards() : Traders.siege() ? Object.keys( Traders.siegeIcons ) : this.view.commerce ? [ "knight" , "road_building" , "journey" , "victory_point" ] : this.guideCards ).map( ( kind ) => Dom.el( "li" , { class: "list-group-item guide-card" , children: [
      Dom.el( "div" , { class: "guide-picture" , children: [ this.icon( kind ) ] } ),
      Dom.el( "div" , { class: "guide-head" , children: [
        Dom.el( "strong" , { text: I18n.get( ( Traders.siegeIcons[ kind ] ? "game.siege.cards." : "game.cards." ) + kind ) } ),
        held[ kind ] ? Dom.el( "span" , { class: "badge text-bg-warning" , text: this.fill( "game.guide.held" , { count: held[ kind ] } ) } ) : null,
      ].filter( Boolean ) } ),
      Dom.el( "div" , { class: "small text-body-secondary" , text: this.cardHelp( kind ) } ),
    ] } ) );
    Dom.swap( body ,
      Dom.el( "ul" , { class: "list-group guide-list" , children: rows } ),
      Dom.el( "h3" , { class: "h6 mt-3 mb-2" , text: I18n.get( this.view.cities ? "game.cities.cards_heading" : "game.guide.cards_heading" ) } ),
      Dom.el( "ul" , { class: "list-group list-group-flush guide-cards" , children: cards } ),
    );
  },

  renderPlayers() {
    const view = this.view;
    const list = Dom.get( "play-seats" );
    Dom.swap( list , ...view.players.map( ( player , seat ) => {
      const turn = view.phase !== "finished" && seat === view.actor;
      const head = [
        Dom.el( "i" , { class: "bi bi-caret-right-fill turn-marker" + ( turn ? "" : " invisible" ) , attrs: { "aria-hidden": "true" , title: I18n.get( "game.players.turn" ) } } ),
        Dom.el( "span" , { class: "seat-swatch seat-color-" + player.color , attrs: { "aria-hidden": "true" } } ),
        Avatar.of( player.user_id , player.name , "sm" ),
        Dom.el( "span" , { class: "me-auto text-truncate fw-semibold" , text: this.nameOf( seat ) } ),
        Dom.el( "span" , { class: "badge text-bg-primary" , text: this.fill( "game.players.points" , { n: player.points } ) } ),
      ];
      if ( this.winners().includes( seat ) ) head.push( Dom.badge( I18n.get( "game.players.winner" ) , "success" ) );
      if ( player.discard > 0 ) head.push( Dom.badge( I18n.get( "game.players.discarding" ) , "danger" ) );
      if ( this.choosing( seat ) ) head.push( Dom.badge( I18n.get( view.choices.some( ( choice ) => choice.kind === "gold" ) ? "game.players.choosing_gold" : "game.players.choosing" ) , "warning" ) );
      if ( seat === view.you ) head.push( Dom.badge( I18n.get( "games.you_badge" ) , "secondary" ) );
      if ( player.bot ) head.push( Dom.badge( I18n.get( "games.bot_badge" ) , "info" ) );
      if ( player.auto ) head.push( Dom.badge( I18n.get( "game.autoplay.badge" ) , "info" ) );
      if ( player.closed_to_trades ) {
        const closed = Dom.badge( I18n.get( "game.trade.closed_badge" ) , "secondary" );
        closed.title = I18n.get( "game.trade.closed_title" );
        head.push( closed );
      }
      const stat = ( icon , text , extra ) => Dom.el( "span" , { class: "player-stat" + ( extra || "" ) , attrs: { title: text } , children: [
        typeof icon === "string" ? Dom.el( "i" , { class: "bi " + icon , attrs: { "aria-hidden": "true" } } ) : icon , Dom.el( "span" , { text: " " + text } ) ] } );
      const stats = [
        stat( "bi-stack" , this.fill( "game.players.cards" + ( player.cards === 1 ? "_one" : "" ) , { n: player.cards } ) ),
        view.cities || Traders.siege() || view.explorers ? null : stat( "bi-postcard" , this.fill( "game.players.dev" + ( player.dev_count === 1 ? "_one" : "" ) , { n: player.dev_count } ) ),
        view.cities || Traders.siege() || view.explorers || view.map && !view.map.army ? null : stat( "bi-shield" , this.fill( "game.players.knights" + ( player.knights === 1 ? "_one" : "" ) , { n: player.knights } ) , view.largest_army === seat ? " player-award" : "" ),
        ( view.map && !view.map.route ) || view.commerce || view.explorers ? null : stat( "bi-signpost-split" , this.fill( Sea.key( "game.players.road" ) , { n: player.road_length } ) , view.longest_road === seat ? " player-award" : "" ),
        ...Sea.stats( player ).concat( Cities.stats( player , seat ) , Traders.stats( player , seat ) , Explorers.stats( player , seat ) ).map( ( [ icon , text , award ] ) => stat( icon , text , award ? " player-award" : "" ) ),
      ].filter( Boolean );
      const awards = [];
      if ( view.longest_road === seat ) awards.push( Dom.badge( I18n.get( Sea.key( "game.awards.longest_road" ) ) , "warning" ) );
      Cities.awards( player , seat ).concat( Traders.awards( seat ) ).forEach( ( text ) => awards.push( Dom.badge( text , "warning" ) ) );
      if ( view.largest_army === seat ) awards.push( Dom.badge( I18n.get( "game.awards.largest_army" ) , "warning" ) );
      return Dom.el( "li" , { class: "list-group-item d-flex flex-column gap-1" + ( turn ? " player-turn" : "" ) , attrs: { "data-key": "player-" + seat } , children: [
        Dom.el( "div" , { class: "d-flex flex-wrap align-items-center gap-2" , children: head } ),
        Dom.el( "div" , { class: "d-flex flex-wrap gap-2 small text-body-secondary ps-4" , children: stats } ),
        awards.length ? Dom.el( "div" , { class: "d-flex flex-wrap gap-1 ps-4" , children: awards } ) : Dom.el( "span" , { attrs: { hidden: "" } } ),
      ] } );
    } ) , ...Duel.rows() );
    Sea.renderPanel();
    Cities.renderPanel();
  },

  logLine( entry ) {
    const args = entry.args || {};
    const values = { name: this.nameOf( entry.seat ) };
    const line = Explorers.logLine( entry , values ) || Traders.logLine( entry , values ) || Sea.logLine( entry , values ) || Cities.logLine( entry , values );
    if ( line ) return line;
    switch ( entry.kind ) {
      case "start": values.first = this.nameOf( args.first ); break;
      case "ended": break;
      case "roll": values.sum = args.sum; break;
      case "produce":
        return Object.entries( args.gains || {} ).map( ( [ seat , gains ] ) =>
          this.fill( "game.log.produce" , { name: this.nameOf( Number( seat ) ) , cards: this.resText( gains ) } ) ).join( " " );
      case "bank_short": values.resource = this.word( args.resource ); break;
      case "buy_card":
        if ( entry.private ) return this.fill( "game.log.buy_card_private" , { card: I18n.get( "game.cards." + entry.private.card ) } );
        break;
      case "play_card": values.card = I18n.get( "game.cards." + args.card ); break;
      case "discard": values.count = args.count; break;
      case "steal":
        values.target = this.nameOf( args.target );
        if ( entry.private ) {
          values.resource = this.word( entry.private.resource );
          return this.fill( "game.log.steal_private" , values );
        }
        break;
      case "bank_trade":
      case "offer_trade":
        values.give = this.resText( args.give , args.give_gold );
        values.want = this.resText( args.want , args.want_gold );
        break;
      case "buy_resource": values.resource = this.word( args.resource ); break;
      case "trade":
        values.give = this.resText( args.give , args.give_gold );
        values.want = this.resText( args.want , args.want_gold );
        values.target = this.nameOf( args.target );
        break;
      case "respond_trade": values.answer = I18n.get( "game.trade.answer_" + args.answer ); break;
      case "longest_road":
        if ( entry.seat < 0 ) return I18n.get( Sea.key( "game.log.longest_road_none" ) );
        return this.fill( Sea.key( "game.log.longest_road" ) , Object.assign( values , { length: args.length } ) );
      case "largest_army": values.knights = args.knights; break;
      case "win": values.points = args.points; break;
      case "rollback": values.by = args.by; values.to = args.to; break;
      case "undo":
      case "redo": values.by = args.by; break;
      case "autoplay_on":
      case "autoplay_off":
      case "seat_left": break;
      case "seat_bot":
      case "seat_human":
      case "admin_end_turn": values.by = args.by; break;
      case "admin_edit": {
        // Counts only: which cards are not the table's to know.
        values.by = args.by;
        const parts = [];
        if ( args.cards !== undefined ) parts.push( this.fill( "game.log.admin_edit_cards" , Object.assign( {} , values , { n: args.cards } ) ) );
        if ( args.dev !== undefined ) parts.push( this.fill( this.view.cities ? "game.log.admin_edit_progress" : "game.log.admin_edit_dev" , Object.assign( {} , values , { n: args.dev } ) ) );
        if ( args.hex !== undefined ) parts.push( this.fill( "game.log.admin_edit_robber" , values ) );
        if ( args.pirate !== undefined ) parts.push( this.fill( "game.log.admin_edit_pirate" , values ) );
        return parts.join( " " );
      }
      default: break;
    }
    return this.fill( "game.log." + entry.kind , values );
  },

  renderLog() {
    const list = Dom.get( "play-log" );
    const entries = this.view.log;
    Dom.show( Dom.get( "replay-open" ) , !Replay.active );
    if ( !entries.length ) {
      Dom.swap( list , Dom.el( "li" , { class: "text-body-secondary" , text: I18n.get( "game.log.empty" ) } ) );
      return;
    }
    const nearBottom = list.scrollHeight - list.scrollTop - list.clientHeight < 40;
    Dom.swap( list , ...entries.map( ( entry ) => {
      const player = this.player( entry.seat );
      // While a replay shows, a line goes to its move (js/replay.js). In the
      // live game it is only text, so a stray press never leaves the game.
      const jump = Replay.active ? { role: "button" , tabindex: "0" , title: I18n.get( "replay.jump_hint" ) } : {};
      return Dom.el( "li" , { class: "game-log-line" , attrs: Object.assign( { "data-key": "log-" + entry.n , "data-n": String( entry.n ) , "data-v": String( entry.v ) } , jump ) , children: [
        Dom.el( "span" , { class: "seat-swatch seat-swatch-sm " + ( player ? "seat-color-" + player.color : "seat-swatch-none" ) , attrs: { "aria-hidden": "true" } } ),
        // The move number: the state version, as the replay bar counts.
        Dom.el( "span" , { class: "game-log-move" , text: String( entry.v ) , attrs: { title: this.fill( "game.log.move" , { n: entry.v } ) } } ),
        Dom.el( "span" , { text: this.logLine( entry ) } ),
      ] } );
    } ) );
    if ( nearBottom ) list.scrollTop = list.scrollHeight;
  },

  // A discard, a gold choice or a robbery waiting on you opens its dialog once
  // by itself; the dock button opens it again if it is closed.
  prompt() {
    const view = this.view;
    const legal = view.legal;
    if ( !legal || Replay.active ) return;
    let kind = "";
    let open = null;
    if ( legal.discard > 0 ) {
      kind = "discard";
      open = () => this.discardDialog();
    } else if ( legal.choice && legal.choice.kind === "gold" ) {
      kind = "choice" + legal.choice.id;
      open = () => Sea.goldDialog();
    } else if ( legal.choice && Traders.mine( legal.choice ) ) {
      if ( !Traders.onMap.includes( legal.choice.kind ) ) {
        kind = "choice" + legal.choice.id;
        open = () => Traders.choiceDialog();
      }
    } else if ( legal.choice && Explorers.onMap( legal.choice ) ) {
      kind = "";
    } else if ( legal.choice && !Cities.onMap[ legal.choice.kind ] ) {
      kind = "choice" + legal.choice.id;
      open = () => Cities.choiceDialog();
    } else if ( view.phase === "steal" && view.actor === view.you ) {
      kind = "steal";
      open = () => this.stealDialog();
    }
    if ( !open ) {
      this.prompted = "";
      return;
    }
    const key = kind + ":" + view.turn_no;
    if ( this.prompted === key ) return;
    this.prompted = key;
    open();
  },

  // ---- dialogs -------------------------------------------------------------

  // One modal for every choice: a title, a body, and buttons whose click
  // returns true to close it. A dialog for a move closes by itself once the
  // game moves past what it was opened for (situation()): a robbery autoplay
  // or a bot already made, a choice answered elsewhere, a turn that ended.
  // options.keep leaves it open whatever the game does (a dialog that is not
  // a move, or one that watches the game itself, like the trade window).
  dialog( title , body , buttons , options ) {
    this.dialogs += 1;
    const mine = this.dialogs;
    this.dialogSituation = options && options.keep ? null : this.situation();
    const element = Dom.get( "game-modal" );
    element.querySelector( ".modal-dialog" ).classList.remove( "modal-xl" );
    Dom.text( Dom.get( "game-modal-title" ) , title );
    Dom.swap( Dom.get( "game-modal-body" ) , ...body );
    const modal = bootstrap.Modal.getOrCreateInstance( element );
    Dom.swap( Dom.get( "game-modal-footer" ) , ...buttons.map( ( spec ) => {
      const button = Dom.el( "button" , { class: "btn " + ( spec.tone || "btn-primary" ) , text: spec.label , attrs: { type: "button" } } );
      button.addEventListener( "click" , async () => {
        if ( !spec.click ) {
          modal.hide();
          return;
        }
        button.disabled = true;
        const done = await spec.click();
        button.disabled = false;
        // The move may have opened the next choice in this same modal.
        if ( done && this.dialogs === mine ) modal.hide();
      } );
      if ( spec.bind ) spec.bind( button );
      return button;
    } ) );
    modal.show();
    return modal;
  },

  // What a move dialog was opened for, from the live game: whose turn and
  // which part of it, the choice or discard waiting, and the open offer.
  situation() {
    const view = this.live || this.view;
    if ( !view ) return "";
    const legal = view.legal || {};
    return JSON.stringify( [ view.turn_no , view.actor , view.phase , legal.choice ? legal.choice.id : 0 , legal.discard > 0 , view.trade ? view.trade.id : 0 ] );
  },

  // Closes the open move dialog once the game has moved past it.
  closeStale() {
    if ( this.dialogSituation === null || this.dialogSituation === undefined ) return;
    if ( this.situation() === this.dialogSituation ) return;
    this.dialogSituation = null;
    this.close();
  },

  close() {
    const element = Dom.get( "game-modal" );
    const modal = window.bootstrap && bootstrap.Modal.getInstance( element );
    if ( modal ) modal.hide();
  },

  // Plus and minus for each resource. limits caps each count (null: no cap);
  // onChange hears the counts after each press. hints, on the trade screens,
  // adds to each row what the hand holds and would hold ( have and after() )
  // and a word on the goal ( tag( index ) ). refresh() redraws the rows after
  // the counts or the hints change from outside. brief leaves out the rows a
  // limit of 0 makes useless.
  picker( limits , start , onChange , notes , hints , brief ) {
    const counts = ( start || this.resources().map( () => 0 ) ).slice();
    const refreshers = [];
    const rows = this.resources().map( ( name , i ) => {
      if ( brief && limits[ i ] === 0 ) return null;
      const held = Dom.el( "span" , { class: "picker-held small text-body-secondary" } );
      const tag = Dom.el( "span" , { class: "picker-tag" } );
      const value = Dom.el( "span" , { class: "picker-count" , text: String( counts[ i ] ) } );
      const minus = Dom.el( "button" , { class: "btn btn-sm btn-outline-secondary" , attrs: { type: "button" , "aria-label": "− " + this.word( name ) } ,
        children: [ Dom.el( "i" , { class: "bi bi-dash" , attrs: { "aria-hidden": "true" } } ) ] } );
      const plus = Dom.el( "button" , { class: "btn btn-sm btn-outline-secondary" , attrs: { type: "button" , "aria-label": "+ " + this.word( name ) } ,
        children: [ Dom.el( "i" , { class: "bi bi-plus" , attrs: { "aria-hidden": "true" } } ) ] } );
      const sync = () => {
        value.textContent = String( counts[ i ] );
        minus.disabled = counts[ i ] <= 0;
        plus.disabled = limits && limits[ i ] != null && counts[ i ] >= limits[ i ];
        if ( !hints ) return;
        const have = hints.have[ i ];
        const after = hints.after()[ i ];
        Dom.swap( held , ...( after === have
          ? [ Dom.el( "span" , { text: this.fill( "game.trade.have" , { n: have } ) } ) ]
          : [ Dom.el( "span" , { attrs: { "aria-hidden": "true" } , text: have + " → " } ) , Dom.el( "strong" , { attrs: { "aria-hidden": "true" } , text: String( after ) } ),
            Dom.el( "span" , { class: "visually-hidden" , text: this.fill( "game.trade.have_after" , { n: have , after: after } ) } ) ] ) );
        tag.textContent = hints.tag( i );
        Dom.show( tag , tag.textContent !== "" );
      };
      refreshers.push( sync );
      minus.addEventListener( "click" , () => { counts[ i ]--; sync(); onChange( counts ); } );
      plus.addEventListener( "click" , () => { counts[ i ]++; sync(); onChange( counts ); } );
      sync();
      const label = [ this.named( name ) ];
      if ( notes && notes[ i ] ) label.push( Dom.el( "span" , { class: "text-body-secondary small ms-1" , text: notes[ i ] } ) );
      if ( hints ) label.push( tag );
      return Dom.el( "div" , { class: "picker-row" , children: [
        Dom.el( "span" , { class: "me-auto" + ( hints ? " picker-about" : "" ) , children: label } ), hints ? held : null, minus, value, plus,
      ].filter( Boolean ) } );
    } ).filter( Boolean );
    return { node: Dom.el( "div" , { class: "picker" , children: rows } ) , counts: counts , refresh: () => refreshers.forEach( ( work ) => work() ) };
  },

  discardDialog() {
    const legal = this.view.legal;
    const total = legal.discard;
    const hand = this.mine().hand;
    let send = null;
    const counter = Dom.el( "p" , { class: "small text-body-secondary mb-0" } );
    const update = ( counts ) => {
      const chosen = counts.reduce( ( a , b ) => a + b , 0 );
      counter.textContent = this.fill( "game.dialog.chosen" , { n: chosen , total: total } );
      if ( send ) send.disabled = chosen !== total;
    };
    const picker = this.picker( hand , null , update );
    update( picker.counts );
    this.dialog( this.fill( "game.dialog.discard_heading" , { count: total } ) , [
      Dom.el( "p" , { text: this.fill( "game.dialog.discard_hint" , { count: total } ) } ), picker.node, counter,
    ] , [
      { label: I18n.get( "game.dialog.cancel" ) , tone: "btn-outline-secondary" },
      { label: I18n.get( "game.dialog.discard_button" ) , tone: "btn-danger" , bind: ( button ) => { send = button; update( picker.counts ); } ,
        click: () => this.move( { type: "discard" , give: picker.counts } ) },
    ] );
  },

  stealDialog() {
    const legal = this.view.legal;
    const cards = legal.steal.map( ( seat ) => ( { seat: seat , count: "game.players.cards" + ( this.player( seat ).cards === 1 ? "_one" : "" ) , n: this.player( seat ).cards } ) );
    const cloth = legal.steal_cloth.map( ( seat ) => ( { seat: seat , count: "game.players.cloth" , n: this.player( seat ).cloth , take: "cloth" } ) );
    const buttons = cards.concat( cloth ).map( ( { seat , count , n , take } ) => {
      const player = this.player( seat );
      return Dom.el( "button" , { class: "btn btn-outline-danger d-flex align-items-center gap-2" , attrs: { type: "button" } , children: [
        Dom.el( "span" , { class: "seat-swatch seat-color-" + player.color , attrs: { "aria-hidden": "true" } } ),
        Avatar.of( player.user_id , player.name , "sm" ),
        Dom.el( "span" , { class: "me-auto" , text: this.nameOf( seat ) } ),
        Dom.el( "span" , { class: "small" , text: this.fill( count , { n: n } ) } ),
      ] , on: { click: async () => {
        if ( await this.move( Object.assign( { type: "steal" , target: seat } , take ? { take: take } : {} ) ) ) this.close();
      } } } );
    } );
    this.dialog( I18n.get( "game.dialog.steal_heading" ) , [
      Dom.el( "p" , { text: I18n.get( cloth.length ? "game.dialog.steal_cloth_hint" : "game.dialog.steal_hint" ) } ),
      Dom.el( "div" , { class: "d-flex flex-column gap-2" , children: buttons } ),
    ] , [ { label: I18n.get( "game.dialog.cancel" ) , tone: "btn-outline-secondary" } ] );
  },

  playCard( kind ) {
    if ( this.view.cities ) {
      Cities.play( kind );
      return;
    }
    if ( kind === "knight" || kind === "road_building" || kind === "journey" ) {
      this.move( { type: "play_card" , card: kind } );
      return;
    }
    if ( kind === "monopoly" ) {
      const buttons = this.resources().map( ( name ) => Dom.el( "button" , { class: "btn btn-outline-primary" , attrs: { type: "button" } ,
        children: [ this.named( name ) ] , on: { click: async () => {
          if ( await this.move( { type: "play_card" , card: "monopoly" , resource: name } ) ) this.close();
        } } } ) );
      this.dialog( I18n.get( "game.dialog.monopoly_heading" ) , [
        Dom.el( "p" , { text: I18n.get( "game.dialog.monopoly_hint" ) } ),
        Dom.el( "div" , { class: "d-flex flex-wrap gap-2" , children: buttons } ),
      ] , [ { label: I18n.get( "game.dialog.cancel" ) , tone: "btn-outline-secondary" } ] );
      return;
    }
    // Year of plenty: two resources, the same one twice if wanted.
    let send = null;
    const counter = Dom.el( "p" , { class: "small text-body-secondary mb-0" } );
    const update = ( counts ) => {
      const chosen = counts.reduce( ( a , b ) => a + b , 0 );
      counter.textContent = this.fill( "game.dialog.chosen" , { n: chosen , total: 2 } );
      if ( send ) send.disabled = chosen !== 2;
    };
    const bank = this.view.bank.map( ( n ) => Math.min( n , 2 ) );
    const picker = this.picker( bank , null , update );
    update( picker.counts );
    this.dialog( I18n.get( "game.dialog.plenty_heading" ) , [
      Dom.el( "p" , { text: I18n.get( "game.dialog.plenty_hint" ) } ), picker.node, counter,
    ] , [
      { label: I18n.get( "game.dialog.cancel" ) , tone: "btn-outline-secondary" },
      { label: I18n.get( "game.dialog.take_button" ) , bind: ( button ) => { send = button; update( picker.counts ); } , click: () => {
        const names = [];
        picker.counts.forEach( ( n , i ) => { for ( let k = 0; k < n; k++ ) names.push( this.resourceName( i ) ); } );
        return this.move( { type: "play_card" , card: "year_of_plenty" , resource: names[ 0 ] , resource2: names[ 1 ] } );
      } },
    ] );
  },

  // ---- trades --------------------------------------------------------------

  // Whether a build could still be made at some point: pieces or cards left.
  goalOpen( item ) { return this.guideState( item ).left > 0; },

  // On your own turn the server lists every open spot, whatever your hand
  // holds. On anyone else's turn the lists are empty and say nothing.
  goalHasSpot( item ) {
    const view = this.view;
    if ( item.cities ) return Cities.itemState( item ).open;
    if ( !item.pieces || !view.legal || view.phase !== "main" || view.actor !== view.you ) return true;
    return view.legal[ item.pieces ].length > 0;
  },

  // What a trade would do for this seat, as lines: builds it would have the
  // cards for, builds it could no longer afford, or what goal still needs.
  // give and get are from this seat's side.
  tradeEffect( give , get , goal ) {
    const hand = this.mine().hand;
    const lacking = this.shortOf( give , hand );
    if ( TradePlan.total( lacking ) > 0 ) return [ { kind: "lose" , text: this.fill( "game.trade.effect_lacking" , { list: this.resText( lacking ) } ) } ];
    const after = TradePlan.after( hand , give , get );
    const open = this.guideItems.filter( ( item ) => this.goalOpen( item ) );
    const names = ( from , to ) => open.filter( ( item ) => {
      const cost = this.itemCost( item );
      return !TradePlan.covers( from , cost ) && TradePlan.covers( to , cost );
    } ).map( ( item ) => this.guideName( item ) ).join( ", " );
    const gained = names( hand , after );
    const lost = names( after , hand );
    const lines = [];
    if ( gained ) lines.push( { kind: "gain" , text: this.fill( "game.trade.effect_gain" , { list: gained } ) } );
    if ( lost ) lines.push( { kind: "lose" , text: this.fill( "game.trade.effect_lose" , { list: lost } ) } );
    const item = open.find( ( one ) => one.key === goal );
    if ( !lines.length && item ) {
      const short = this.shortOf( this.itemCost( item ) , after );
      if ( TradePlan.total( short ) > 0 ) lines.push( { kind: "still" , text: this.fill( "game.trade.effect_still" , { name: this.guideName( item ) , list: this.resText( short ) } ) } );
    }
    return lines;
  },

  effectIcons: { gain: "bi-check-circle" , lose: "bi-exclamation-triangle" , still: "bi-hourglass-split" },

  effectLines( give , get , goal ) {
    return this.tradeEffect( give , get , goal ).map( ( line ) => Dom.el( "div" , { class: "trade-effect-" + line.kind , children: [
      Dom.el( "i" , { class: "bi " + this.effectIcons[ line.kind ] , attrs: { "aria-hidden": "true" } } ),
      Dom.el( "span" , { text: line.text } ),
    ] } ) );
  },

  effectNode( give , get , goal ) {
    return Dom.el( "div" , { class: "trade-effect small" , children: this.effectLines( give , get , goal ) } );
  },

  // The body of a trade window: the build goal, what you give, what you get,
  // and what that would do. rates is set for a trade with the bank. onChange
  // runs after every change to the counts and says if they make a trade.
  tradeForm( settings ) {
    const view = this.view;
    const hand = this.mine().hand;
    const rates = settings.rates;
    let goal = this.tradeGoal;
    if ( goal === undefined ) {
      goal = TradePlan.defaultGoal( this.guideItems.map( ( item ) => ( {
        key: item.key , cost: this.itemCost( item ) , open: this.goalOpen( item ) && this.goalHasSpot( item ),
      } ) ) , hand );
    }
    const goalCost = () => {
      const item = this.guideItems.find( ( one ) => one.key === goal );
      return item && this.goalOpen( item ) ? this.itemCost( item ) : null;
    };
    let give = null;
    let get = null;
    const after = () => ( give && get ? TradePlan.after( hand , give.counts , get.counts ) : hand );
    const effect = Dom.el( "div" , { class: "trade-effect trade-effect-form small" , attrs: { "aria-live": "polite" } } );
    const sync = () => {
      give.refresh();
      get.refresh();
      const entered = TradePlan.total( give.counts ) + TradePlan.total( get.counts ) > 0;
      const valid = settings.onChange();
      // The bank takes whole sets or nothing, so half a trade promises nothing.
      Dom.swap( effect , ...( entered && ( valid || !rates ) ? this.effectLines( give.counts , get.counts , goal ) : [] ) );
    };
    const giveTag = ( i ) => {
      const cost = goalCost();
      if ( !cost || hand[ i ] === 0 ) return "";
      const spare = TradePlan.spare( cost , hand )[ i ];
      return spare > 0 ? this.fill( "game.trade.tag_spare" , { n: spare } ) : I18n.get( "game.trade.tag_keep" );
    };
    const getTag = ( i ) => {
      const cost = goalCost();
      const short = cost ? this.shortOf( cost , hand )[ i ] : 0;
      return short > 0 ? this.fill( "game.trade.tag_need" , { n: short } ) : "";
    };
    const notes = rates ? rates.map( ( rate ) => this.fill( "game.trade.rate" , { rate: rate } ) ) : null;
    give = this.picker( hand , settings.give , sync , notes , { have: hand , after: after , tag: giveTag } );
    get = this.picker( rates ? view.bank : null , settings.get , sync , null , { have: hand , after: after , tag: getTag } );

    // The goal buttons stay put, so the keyboard focus does too; only the
    // lines under them are redrawn.
    const detail = Dom.el( "div" );
    const buttons = this.guideItems.map( ( item ) => Dom.el( "button" , { class: "btn btn-outline-primary" , attrs: { type: "button" } , children: [
      this.itemIcon( item , this.mine().color ),
      Dom.el( "span" , { text: item.key === "card" ? I18n.get( "game.trade.goal_card" ) : this.guideName( item ) } ),
    ] , on: { click: () => {
      goal = goal === item.key ? null : item.key;
      this.tradeGoal = goal;
      drawGoal();
      sync();
    } } } ) );
    const drawGoal = () => {
      this.guideItems.forEach( ( item , i ) => {
        buttons[ i ].classList.toggle( "active" , item.key === goal );
        buttons[ i ].setAttribute( "aria-pressed" , String( item.key === goal ) );
      } );
      const item = this.guideItems.find( ( one ) => one.key === goal );
      if ( !item ) {
        Dom.swap( detail , Dom.el( "div" , { class: "trade-goal-detail small text-body-secondary" , text: I18n.get( "game.trade.goal_pick" ) } ) );
        return;
      }
      const cost = this.itemCost( item );
      const short = this.shortOf( cost , hand );
      const spare = TradePlan.spare( cost , hand );
      const lines = [];
      let plan = null;
      if ( !this.goalOpen( item ) ) lines.push( this.guideState( item ).status );
      else {
        if ( TradePlan.total( short ) === 0 ) lines.push( I18n.get( "game.trade.goal_have_all" ) );
        else {
          plan = rates ? TradePlan.suggestBank( cost , hand , rates , view.bank ) : TradePlan.suggestPlayers( cost , hand );
          lines.push( this.fill( "game.trade.goal_need" , { list: this.resText( short ) } ) );
          if ( TradePlan.total( spare ) > 0 ) lines.push( this.fill( "game.trade.goal_spare" , { list: this.resText( spare ) } ) );
          if ( !plan ) lines.push( I18n.get( TradePlan.total( spare ) > 0 ? "game.trade.goal_no_bank" : "game.trade.goal_no_spare" ) );
        }
        if ( !this.goalHasSpot( item ) ) lines.push( I18n.get( "game.guide.no_spot" ) );
      }
      const fill = Dom.el( "button" , { class: "btn btn-sm btn-primary" , text: I18n.get( "game.trade.fill_in" ) ,
        attrs: { type: "button" , title: I18n.get( "game.trade.fill_in_title" ) } , on: { click: () => {
          plan.give.forEach( ( n , i ) => { give.counts[ i ] = n; } );
          plan.get.forEach( ( n , i ) => { get.counts[ i ] = n; } );
          sync();
        } } } );
      fill.disabled = !plan;
      const chips = [];
      cost.forEach( ( n , i ) => { if ( n > 0 ) chips.push( this.countChip( i , hand[ i ] + "/" + n , short[ i ] > 0 ) ); } );
      Dom.swap( detail , Dom.el( "div" , { class: "trade-goal-detail" , children: [
        Dom.el( "div" , { children: [
          Dom.el( "span" , { class: "res-chips" , children: chips } ),
          Dom.el( "div" , { class: "small text-body-secondary mt-1" , text: lines.join( " " ) } ),
        ] } ),
        fill,
      ] } ) );
    };

    const section = ( key , node ) => Dom.el( "div" , { children: [ Dom.el( "h3" , { class: "h6" , text: I18n.get( key ) } ) , node ] } );
    drawGoal();
    return {
      nodes: [
        section( "game.trade.goal" , Dom.el( "div" , { children: [
          Dom.el( "div" , { class: "trade-goals" , attrs: { role: "group" , "aria-label": I18n.get( "game.trade.goal" ) } , children: buttons } ), detail,
        ] } ) ),
        section( "game.trade.you_give" , give.node ),
        section( "game.trade.you_get" , get.node ),
        effect,
      ],
      give: give.counts,
      get: get.counts,
      sync: sync,
    };
  },

  // Trading on your turn: an offer to the players, or a swap with the bank
  // at your harbor rates. On a wide screen the window has two columns, the
  // terms on the left and the open offer with its answers on the right (on a
  // narrow one they stack). An offer to the players keeps it open on every
  // screen: as the answers come in the terms can be changed and sent again
  // (a new offer replaces the open one) or the offer withdrawn. Once a
  // trade goes through it closes, unless the account keeps it open
  // (trade_stays_open), with the terms cleared for the next one.
  tradeDialog() {
    const legal = this.view.legal;
    if ( !legal || ( !legal.can_bank_trade && !legal.can_offer ) ) return;
    const rates = legal.rates;
    const wide = this.wide();
    const keep = () => Boolean( this.me.trade_stays_open );
    let withBank = !legal.can_offer;
    let form = null;
    let built = "";
    const open = () => {
      const trade = this.view.trade;
      return Boolean( trade && trade.from === this.view.you );
    };
    // Opened again while an offer is out: start from its terms.
    const start = open() ? { give: this.view.trade.give.slice() , get: this.view.trade.want.slice() } : null;
    // Gold beside the cards (T-6), when the game has it.
    const gold = Traders.goldRow( { give: start ? this.view.trade.give_gold : 0 , get: start ? this.view.trade.want_gold : 0 , onChange: () => sync() } );
    const main = Dom.el( "div" , { class: "d-flex flex-column gap-3" } );
    const side = Dom.el( "div" , { class: "trade-dialog-side d-flex flex-column gap-3" , attrs: { "aria-live": "polite" } } );
    const body = wide
      ? Dom.el( "div" , { class: "trade-dialog-wide" , children: [ main , side ] } )
      : Dom.el( "div" , { class: "d-flex flex-column gap-3" , children: [ main , side ] } );
    let send = null;
    let withdraw = null;
    const sync = () => {
      if ( !send || !form ) return false;
      if ( gold ) gold.bank( withBank );
      const goldGive = gold && !withBank ? gold.give() : 0;
      const goldGet = gold ? gold.get() : 0;
      const getting = TradePlan.total( form.get ) + goldGet;
      let ok = TradePlan.total( form.give ) + goldGive > 0 && getting > 0 && !form.give.some( ( n , i ) => n > 0 && form.get[ i ] > 0 ) && !( goldGive > 0 && goldGet > 0 );
      if ( withBank ) {
        let credit = 0;
        form.give.forEach( ( n , i ) => {
          if ( n % rates[ i ] !== 0 ) ok = false;
          credit += Math.floor( n / rates[ i ] );
        } );
        ok = ok && credit === getting && form.get.every( ( n , i ) => n <= this.view.bank[ i ] );
      }
      send.disabled = !ok;
      send.textContent = I18n.get( withBank ? "game.trade.trade_button" : open() ? "game.trade.update_offer" : "game.trade.offer" );
      return ok;
    };
    // fresh clears the terms (after a trade went through).
    const build = ( fresh ) => {
      built = this.mine().hand.join( "," ) + "/" + ( this.mine().gold || 0 );
      const from = fresh ? null : form || start;
      form = this.tradeForm( { rates: withBank ? rates : null , give: from && from.give , get: from && from.get , onChange: sync } );
      const tab = ( key , bank ) => Dom.el( "button" , { class: "btn btn-sm btn-outline-primary" + ( withBank === bank ? " active" : "" ) , text: I18n.get( key ) ,
        attrs: { type: "button" , "aria-pressed": String( withBank === bank ) } , on: { click: () => { withBank = bank; build(); } } } );
      const tabs = Dom.el( "div" , { class: "btn-group w-100" , attrs: { role: "group" } , children: [ tab( "game.trade.with_players" , false ) , tab( "game.trade.with_bank" , true ) ] } );
      tabs.firstChild.disabled = !this.view.legal || !this.view.legal.can_offer;
      if ( gold && fresh ) gold.reset();
      Dom.swap( main , tabs , ...form.nodes , ...( gold ? [ gold.node ] : [] ) );
      form.sync();
      drawSide();
    };
    // The open offer and its answers (with the withdraw button while there
    // is one), or on a wide screen what goes there before an offer.
    const drawSide = () => {
      const trade = this.view.trade;
      if ( withdraw ) Dom.show( withdraw , open() );
      const parts = [];
      if ( withBank ) {
        if ( wide ) parts.push( Dom.el( "p" , { class: "small text-body-secondary mb-0" , text: I18n.get( "game.trade.bank_hint" ) } ) );
      } else if ( open() ) {
        parts.push( Dom.el( "div" , { class: "d-flex flex-column gap-2" , children: [
          Dom.el( "div" , { class: "fw-semibold" , text: I18n.get( "game.trade.your_offer" ) } ),
          Dom.el( "div" , { class: "trade-terms" , children: [
            Dom.el( "span" , { class: "text-body-secondary small" , text: I18n.get( "game.trade.gives" ) } ), this.resChips( trade.give , trade.give_gold ),
            Dom.el( "span" , { class: "text-body-secondary small" , text: I18n.get( "game.trade.wants" ) } ), this.resChips( trade.want , trade.want_gold ),
          ] } ),
        ] } ) );
        parts.push( Dom.el( "div" , { class: "d-flex flex-column gap-2" , children: [
          Dom.el( "div" , { class: "fw-semibold" , text: I18n.get( "game.trade.answers" ) } ),
          this.tradeAnswers( trade , true ),
        ] } ) );
      } else if ( wide ) {
        parts.push( Dom.el( "div" , { class: "fw-semibold" , text: I18n.get( "game.trade.answers" ) } ) );
        parts.push( Dom.el( "p" , { class: "small text-body-secondary mb-0" , text: I18n.get( "game.trade.answers_none" ) } ) );
      }
      if ( !withBank || wide ) Dom.swap( side , ...parts );
      else Dom.swap( side , Dom.el( "p" , { class: "small text-body-secondary mb-0" , text: I18n.get( "game.trade.bank_hint" ) } ) );
      Dom.show( side , parts.length > 0 || ( withBank && !wide ) );
    };
    build();
    const id = this.dialogs + 1;
    this.tradeWatch = { id: id , refresh: () => {
      const view = this.view;
      // The turn moved on: nothing here can be sent any more.
      if ( !view.legal || view.actor !== view.you || view.phase !== "main" ) {
        this.tradeWatch = null;
        this.close();
        return;
      }
      // A trade went through: the hand the form counts from has changed.
      if ( this.mine().hand.join( "," ) + "/" + ( this.mine().gold || 0 ) !== built ) {
        if ( !keep() ) {
          this.tradeWatch = null;
          this.close();
          return;
        }
        build( true );
      } else {
        drawSide();
        sync();
      }
    } };
    this.dialog( I18n.get( "game.trade.heading" ) , [ body ] , [
      { label: I18n.get( "game.dialog.cancel" ) , tone: "btn-outline-secondary" },
      { label: I18n.get( "game.trade.cancel_offer" ) , tone: "btn-outline-danger" , bind: ( button ) => { withdraw = button; Dom.show( button , open() ); } ,
        // The button hides itself, so focus stays in the window (Esc).
        click: async () => { await this.move( { type: "cancel_trade" } ); if ( send ) send.focus(); return false; } },
      { label: I18n.get( "game.trade.offer" ) , bind: ( button ) => { send = button; sync(); } , click: async () => {
        const bank = withBank;
        const terms = { type: bank ? "bank_trade" : "offer_trade" , give: form.give , want: form.get };
        if ( gold ) Object.assign( terms , { give_gold: bank ? 0 : gold.give() , want_gold: gold.get() } );
        const done = await this.move( terms );
        // A bank trade went through (the refresh above already kept or
        // closed the window); an offer keeps it open to watch the answers.
        return done && bank && !keep();
      } },
    ] , { keep: true } );
    const element = Dom.get( "game-modal" );
    if ( wide ) element.querySelector( ".modal-dialog" ).classList.add( "modal-xl" );
    element.addEventListener( "hidden.bs.modal" , () => {
      if ( this.tradeWatch && this.tradeWatch.id === id ) this.tradeWatch = null;
      // An offer still out goes back on the board.
      this.renderTrade();
    } , { once: true } );
    this.renderTrade();
  },

  // Answering an offer with other terms. The terms go to the server from the
  // offering player's side, the same as their offer.
  counterDialog() {
    const trade = this.view.trade;
    let form = null;
    let send = null;
    const sync = () => {
      if ( !send || !form ) return false;
      const goldGive = gold ? gold.give() : 0;
      const goldGet = gold ? gold.get() : 0;
      send.disabled = TradePlan.total( form.give ) + goldGive === 0 || TradePlan.total( form.get ) + goldGet === 0 || form.give.some( ( n , i ) => n > 0 && form.get[ i ] > 0 ) || ( goldGive > 0 && goldGet > 0 );
      return !send.disabled;
    };
    const hand = this.mine().hand;
    // Your side of the counter: you give what the offer wants.
    const gold = Traders.goldRow( { give: Math.min( trade.want_gold || 0 , this.mine().gold || 0 ) , get: trade.give_gold || 0 , onChange: () => sync() } );
    form = this.tradeForm( { rates: null , give: trade.want.map( ( n , i ) => Math.min( n , hand[ i ] ) ) , get: trade.give , onChange: sync } );
    form.sync();
    this.dialog( I18n.get( "game.trade.counter_heading" ) , [ Dom.el( "div" , { class: "d-flex flex-column gap-3" , children: form.nodes.concat( gold ? [ gold.node ] : [] ) } ) ] , [
      { label: I18n.get( "game.dialog.cancel" ) , tone: "btn-outline-secondary" },
      { label: I18n.get( "game.trade.send_counter" ) , bind: ( button ) => { send = button; sync(); } , click: () =>
        this.move( Object.assign( { type: "respond_trade" , answer: "counter" , give: form.get , want: form.give } ,
          gold ? { give_gold: gold.get() , want_gold: gold.give() } : {} ) ) },
    ] );
  },
};
