// One game's table, at /games/<id>. The board fills the window under the
// navbar; the back link and the "..." panel button sit in the navbar
// (#play-bar), and everything else in panels (Players, Chat, Log, Options, and
// the table's pieces: status, dice, roll, hand, ...) that js/layout.js places in
// zones: left and right (offcanvases below lg), bottom, over the board or at
// the navbar's left, center or right. The game
// itself (the map, your hand, your moves) is js/table.js, inside
// #board-stage; this file owns loading the game, keeping it current from the
// games stream (games.js sends "game-changed"), the panel, auto-hide and
// fullscreen.
//
// While the screen shows, <html> carries:
//   play-mode          the table layout (style.css)
//   play-side-hidden   the side zones folded away on a wide screen
//   play-autohide      navbar and side zones slide off screen
//   play-bars-shown    auto-hidden bars brought back for now
//   play-edge-top, play-edge-left, play-edge-right, play-edge-bottom
//                      that edge of the board holds something (the map keeps
//                      clear of it)
//   play-has-left      the left zone has panels
//   play-customizing   the layout editor is open
// The first four, and where every panel sits, are the person's layout
// (js/layout.js, remembered in their account).
const Play = {
  me: null,
  game: null,
  chat: null,
  edge: 6,
  touchEdge: 32,
  hideDelay: 700,
  hideTimer: null,
  // The pointer must rest at an edge this long before the bars come back,
  // so passing by on the way to a group near the edge does not bring them.
  revealDelay: 350,
  revealTimer: null,

  init( me ) {
    this.me = me;
    Table.init( me );
    Replay.init();
    Takeback.init( me );
    const root = document.documentElement;
    Layout.init( me );
    const fullscreen = Boolean( document.fullscreenEnabled );
    const fullscreenButton = Dom.get( "play-side-fullscreen" );
    Dom.show( fullscreenButton , fullscreen );
    fullscreenButton.addEventListener( "click" , () => this.toggleFullscreen() );
    document.addEventListener( "fullscreenchange" , () => this.fullscreenLabel() );
    Dom.get( "play-panel-toggle" ).addEventListener( "click" , () => this.toggleSide() );
    Dom.get( "play-left-toggle" ).addEventListener( "click" , () => this.toggleSide( "play-left" ) );
    Dom.get( "play-autohide" ).addEventListener( "click" , () => this.setAutohide( !Layout.autohide() ) );
    Dom.get( "play-toolbar" ).addEventListener( "click" , () => Layout.setToolbar( !Layout.toolbarOn() ) );
    window.addEventListener( "play-layout" , () => this.syncLayout() );
    Dom.get( "play-leave" ).addEventListener( "click" , ( event ) => Dom.busy( event.currentTarget , () => this.leave() ) );
    Dom.get( "play-end" ).addEventListener( "click" , ( event ) => Dom.busy( event.currentTarget , () => this.end() ) );
    Dom.get( "play-delete" ).addEventListener( "click" , ( event ) => Dom.busy( event.currentTarget , async () => {
      if ( await Games.remove( this.game ) ) Nav.go( "/games" );
    } ) );
    // A touch screen has no hover: a tap along the top edge brings the bars
    // back, a tap anywhere else on the board sends them away.
    Dom.get( "board-stage" ).addEventListener( "pointerdown" , ( event ) => this.showBars( event.clientY <= this.touchEdge ) );
    document.addEventListener( "mousemove" , ( event ) => this.onPointer( event ) );
    document.addEventListener( "keydown" , ( event ) => {
      if ( event.key === "Escape" && this.autohiding() && !document.fullscreenElement ) this.setAutohide( false );
    } );
    window.addEventListener( "nav" , () => {
      const on = Nav.current() === "play";
      this.setMode( on );
      if ( on ) this.load();
      else {
        this.chat.close();
        Table.close();
      }
    } );
    // The table's own chat, in whichever zone the layout puts it. The dot
    // says there is something new while it is not showing.
    this.chat = new ChatPanel( Dom.get( "play-chat" ) , { compact: true , onUnread: ( count ) => {
      Layout.setUnread( "chat" , count > 0 && !Layout.isShown( "chat" ) );
    } } );
    window.addEventListener( "play-panel-shown" , ( event ) => {
      if ( event.detail.key !== "chat" ) return;
      Layout.setUnread( "chat" , false );
      this.chat.log.scrollTop = this.chat.log.scrollHeight;
      this.chat.markRead();
    } );
    Layout.announce();
    window.addEventListener( "people-changed" , () => {
      if ( Nav.current() === "play" && this.game ) this.renderSeats();
    } );
    window.addEventListener( "game-changed" , ( event ) => {
      // No id: who plays with whom changed, so any table may be gone.
      if ( Nav.current() === "play" && this.game && ( event.detail.id === this.game.id || event.detail.id === "" ) ) this.loadSoon();
    } );
    // A page coming back may have missed changes without hearing of them (a
    // sleeping phone drops the stream), so it always asks.
    document.addEventListener( "visibilitychange" , () => {
      if ( !document.hidden && Nav.current() === "play" && this.game ) this.loadSoon();
    } );
    // The same for a table that has heard nothing for a while.
    window.setInterval( () => {
      if ( document.hidden || Nav.current() !== "play" || !this.game || this.game.status === "finished" ) return;
      if ( Date.now() - this.loadedAt >= this.checkGap ) this.loadSoon();
    } , 1000 );
    // The navbar holds the table's tools and wraps to more rows when they do
    // not fit, so the board's height follows its real height.
    const navbar = document.querySelector( ".app-navbar" );
    if ( window.ResizeObserver ) {
      new ResizeObserver( () => root.style.setProperty( "--play-navbar-height" , navbar.offsetHeight + "px" ) ).observe( navbar );
      // The side panels open, close and resize, so the board's middle moves.
      const center = new ResizeObserver( () => this.centerTools() );
      center.observe( Dom.get( "board-stage" ) );
      center.observe( Dom.get( "play-tools" ) );
      // On a phone the hand and the moves are a bar along the board's bottom,
      // as tall as what is in it, and the status line may take two rows; the
      // map fits between them (--board-top, --board-bottom).
      [ [ ".table-mid" , "--play-bar-height" ] , [ ".table-edge-top" , "--play-top-height" ] ].forEach( ( [ selector , name ] ) => {
        const host = document.querySelector( selector );
        new ResizeObserver( () => root.style.setProperty( name , host.offsetHeight + "px" ) ).observe( host );
      } );
    }
    this.syncLayout();
  },

  // The buttons in the Options tab that show the layout's switches.
  syncLayout() {
    this.syncAutohide();
    const on = Layout.toolbarOn();
    const button = Dom.get( "play-toolbar" );
    button.setAttribute( "aria-pressed" , String( on ) );
    button.classList.toggle( "active" , on );
  },

  // Lines the navbar's center zone up over the middle of the board: the
  // brand and menu buttons on the bar's left and the side panels under it
  // are not the same width, so the bar's own middle is off the board's.
  // Padding one side of #play-tools moves the middle of its content box by
  // half the padding; its border box, which is measured, does not move.
  centerTools() {
    const tools = Dom.get( "play-tools" );
    const stage = Dom.get( "board-stage" );
    tools.style.paddingLeft = "";
    tools.style.paddingRight = "";
    if ( !document.documentElement.classList.contains( "play-mode" ) ) return;
    if ( !window.matchMedia( "(min-width: 992px)" ).matches ) return;
    const board = stage.getBoundingClientRect();
    const bar = tools.getBoundingClientRect();
    if ( board.width === 0 || bar.width === 0 ) return;
    const shift = Math.round( ( board.left + board.width / 2 ) - ( bar.left + bar.width / 2 ) );
    const pad = Math.min( Math.abs( shift ) * 2 , bar.width / 2 );
    if ( shift > 0 ) tools.style.paddingLeft = pad + "px";
    else if ( shift < 0 ) tools.style.paddingRight = pad + "px";
  },

  // Entering or leaving the table screen.
  setMode( on ) {
    const root = document.documentElement;
    root.classList.toggle( "play-mode" , on );
    Dom.show( Dom.get( "play-bar" ) , on );
    if ( on ) {
      Layout.classes();
      this.syncAutohide();
      this.centerTools();
      return;
    }
    root.classList.remove( "play-autohide" , "play-bars-shown" , "play-sidebar-open" );
    this.centerTools();
    const panel = window.bootstrap && bootstrap.Offcanvas.getInstance( Dom.get( "play-side" ) );
    if ( panel ) panel.hide();
    if ( document.fullscreenElement ) document.exitFullscreen();
  },

  // The id is the last part of the path: /games/<id>.
  gameId() {
    return decodeURIComponent( window.location.pathname.replace( /\/+$/ , "" ).split( "/" ).pop() );
  },

  // A burst of changes (bots move every second or so) is one load at most
  // every loadGap ms, the last change always included, so a watched game
  // stays well inside the server's request limit.
  loadGap: 1500,
  // How long a table may go without looking at its game.
  checkGap: 5000,
  loadTimer: null,
  loadedAt: 0,
  // Failed loads in a row: one is tried again quietly, a second is told.
  failures: 0,
  loadSoon() {
    // A table in a background tab waits until it is shown.
    if ( document.hidden ) return;
    if ( this.loadTimer ) return;
    const wait = Math.max( 0 , this.loadedAt + this.loadGap - Date.now() );
    this.loadTimer = setTimeout( () => {
      this.loadTimer = null;
      this.loadedAt = Date.now();
      this.load();
    } , wait );
  },

  // Takes the table shown away, with its chat and its take-backs.
  clear() {
    this.game = null;
    Table.clear();
    Takeback.render( null );
    this.chat.close();
    Dom.text( Dom.get( "play-heading" ) , "" );
    Dom.text( Dom.get( "play-settings" ) , "" );
    Dom.swap( Dom.get( "play-seats" ) );
    [ "play-leave" , "play-end" , "play-delete" ].forEach( ( id ) => Dom.show( Dom.get( id ) , false ) );
  },

  // A game being played is one request: its view comes with its row. A
  // lobby, or a game not loaded yet, asks for the row first.
  async load() {
    const id = this.gameId();
    // Nothing may act on the table shown before while another one loads.
    if ( this.game && this.game.id !== id ) this.clear();
    let reply;
    let view = null;
    try {
      if ( this.game && this.game.id === id && this.game.status === "playing" ) {
        reply = await Api.gameState( id );
        view = reply.view;
      } else {
        reply = await Api.getGame( id );
      }
    } catch ( error ) {
      if ( this.gameId() !== id ) return;
      const again = error.status !== 404 && this.game && this.game.id === id;
      this.failures++;
      // Deleted, or no longer shared with this person.
      if ( error.status === 404 ) this.clear();
      if ( again ) this.loadSoon();
      if ( !again || this.failures === 2 ) App.showError( error.status === 404 ? I18n.get( "play.not_found" ) : error.message );
      return;
    }
    this.failures = 0;
    // Another table was opened, or a newer reply got here first.
    if ( Nav.current() !== "play" || this.gameId() !== id ) return;
    if ( view && Table.live && Table.game && Table.game.id === id && view.version < Table.live.version ) return;
    this.game = reply.game;
    Dom.text( Dom.get( "play-heading" ) , this.game.name );
    const title = I18n.get( "nav.page_title" );
    if ( title !== "" ) document.title = title.replace( "{screen}" , () => this.game.name ).replace( "{app}" , () => I18n.get( "app.title" ) );
    this.renderSeats();
    Table.show( this.game , view );
    const channel = "game:" + this.game.id;
    if ( this.chat.channel !== channel ) this.chat.open( channel , this.game.name );
    const seated = this.game.seats.some( ( seat ) => seat.user_id === this.me.id );
    Dom.show( Dom.get( "play-leave" ) , this.game.status === "lobby" && seated );
    const host = this.game.host_id === this.me.id;
    Dom.show( Dom.get( "play-end" ) , host && this.game.status === "playing" );
    Dom.show( Dom.get( "play-delete" ) , host && this.game.status === "finished" );
    Dom.text( Dom.get( "play-settings" ) , Games.summary( this.game ) );
    Takeback.render( this.game );
  },

  // The lobby's seats. Once the game is dealt, Table draws the players with
  // their points and cards instead.
  renderSeats() {
    if ( this.game.status !== "lobby" ) {
      if ( Table.view ) Table.renderPlayers();
      return;
    }
    const list = Dom.get( "play-seats" );
    Dom.swap( list , ...this.game.seats.map( ( seat ) => {
      const children = [
        Dom.el( "span" , { class: "seat-swatch seat-color-" + seat.color , attrs: { "aria-hidden": "true" } } ),
        Avatar.of( seat.user_id , seat.name , "sm" ),
        Dom.el( "span" , { class: "me-auto text-truncate" , text: Avatar.name( seat.user_id , seat.name ) } ),
      ];
      if ( seat.user_id === this.game.host_id ) children.push( Dom.badge( I18n.get( "games.host_badge" ) , "secondary" ) );
      if ( seat.user_id === this.me.id ) children.push( Dom.badge( I18n.get( "games.you_badge" ) , "primary" ) );
      else if ( seat.bot ) children.push( Dom.badge( I18n.get( "games.bot_badge" ) , "info" ) );
      else {
        const label = I18n.get( "chat.message_person" ).replace( "{name}" , () => seat.name );
        children.push( Dom.el( "button" , { class: "btn btn-sm btn-link p-0" , attrs: { type: "button" , "aria-label": label , title: label , "data-write": "" } ,
          children: [ Dom.el( "i" , { class: "bi bi-chat-dots" , attrs: { "aria-hidden": "true" } } ) ] , on: { click: () => Chat.message( seat.user_id ) } } ) );
      }
      return Dom.el( "li" , { class: "list-group-item d-flex flex-wrap align-items-center gap-2" , attrs: { "data-key": "seat-" + seat.user_id } , children: children } );
    } ) );
  },

  // The host stops the game for everyone, after asking. It cannot be undone.
  async end() {
    if ( !( await Dom.confirm( I18n.get( "game.end.confirm" ) ) ) ) return;
    try {
      await Api.endGame( this.game.id );
    } catch ( error ) {
      App.showError( error.message );
      return;
    }
    Dom.toast( I18n.get( "game.end.ended_toast" ) , "ok" );
    await this.load();
  },

  // Gives up the seat and goes back to the lobby; undo takes it again.
  async leave() {
    const game = this.game;
    try {
      await Undo.run( {
        label: I18n.get( "undo.game_leave" ),
        screen: "games",
        toast: true,
        do: () => Api.leaveGame( game.id ),
        undo: () => Api.joinGame( game.id ),
      } );
    } catch ( error ) {
      App.showError( error.message );
      return;
    }
    Dom.toast( I18n.get( "games.left_toast" ).replace( "{name}" , () => game.name ) , "ok" );
    Nav.go( "/games" );
  },

  // The panel button: folds the side zones on a wide screen (remembered,
  // undoable), slides one in on a phone (the left one by its own button).
  toggleSide( id ) {
    if ( !Nav.wide.matches ) {
      if ( window.bootstrap ) bootstrap.Offcanvas.getOrCreateInstance( Dom.get( id || Layout.sideId() ) ).toggle();
      return;
    }
    if ( this.autohiding() ) {
      this.showBars( !document.documentElement.classList.contains( "play-bars-shown" ) );
      return;
    }
    const hidden = !document.documentElement.classList.contains( "play-side-hidden" );
    Undo.run( {
      label: I18n.get( "undo.play_panel" ),
      screen: null,
      do: () => this.setSideHidden( hidden ),
      undo: () => this.setSideHidden( !hidden ),
    } );
  },

  setSideHidden( hidden ) {
    Layout.setSideHidden( hidden );
  },

  autohiding() {
    const root = document.documentElement;
    return root.classList.contains( "play-mode" ) && root.classList.contains( "play-autohide" );
  },

  setAutohide( on ) {
    document.documentElement.classList.remove( "play-bars-shown" );
    Layout.setAutohide( on );
  },

  syncAutohide() {
    const on = Layout.autohide();
    const button = Dom.get( "play-autohide" );
    button.setAttribute( "aria-pressed" , String( on ) );
    const icon = button.querySelector( ".bi" );
    icon.classList.toggle( "bi-arrows-collapse" , !on );
    icon.classList.toggle( "bi-arrows-expand" , on );
    button.classList.toggle( "active" , on );
  },

  showBars( shown ) {
    clearTimeout( this.hideTimer );
    this.hideTimer = null;
    clearTimeout( this.revealTimer );
    this.revealTimer = null;
    if ( !this.autohiding() ) return;
    document.documentElement.classList.toggle( "play-bars-shown" , shown );
  },

  // With auto-hide on, touching the top edge (or the right or left edge, where
  // the side zones live) brings the bars back; leaving them hides them again.
  onPointer( event ) {
    if ( !this.autohiding() ) return;
    const root = document.documentElement;
    // Over one of the board's groups is never the edge, however close.
    const onGroup = event.target.closest && event.target.closest( ".play-slot" );
    const atEdge = !onGroup && ( event.clientY <= this.edge
      || ( Nav.wide.matches && Layout.has( "right" ) && event.clientX >= window.innerWidth - this.edge )
      || ( Nav.wide.matches && Layout.has( "left" ) && event.clientX <= this.edge ) );
    if ( atEdge ) {
      if ( !root.classList.contains( "play-bars-shown" ) && this.revealTimer === null ) {
        this.revealTimer = setTimeout( () => this.showBars( true ) , this.revealDelay );
      }
      return;
    }
    clearTimeout( this.revealTimer );
    this.revealTimer = null;
    if ( !root.classList.contains( "play-bars-shown" ) ) return;
    const over = event.target.closest && event.target.closest( ".app-navbar, .play-zone, .dropdown-menu, .app-sidebar" );
    if ( over ) {
      clearTimeout( this.hideTimer );
      this.hideTimer = null;
    } else if ( this.hideTimer === null ) {
      this.hideTimer = setTimeout( () => this.showBars( false ) , this.hideDelay );
    }
  },

  // The whole page goes fullscreen, not just the board, so the bars and the
  // panel are still there (auto-hide makes it board only).
  async toggleFullscreen() {
    try {
      if ( document.fullscreenElement ) await document.exitFullscreen();
      else await document.documentElement.requestFullscreen();
    } catch ( error ) {
      App.showError( error.message );
    }
  },

  fullscreenLabel() {
    const on = Boolean( document.fullscreenElement );
    const label = I18n.get( on ? "play.exit_fullscreen" : "play.fullscreen" );
    Dom.text( Dom.get( "play-fullscreen-label" ) , label );
    const button = Dom.get( "play-side-fullscreen" );
    button.setAttribute( "aria-pressed" , String( on ) );
    const icon = button.querySelector( ".bi" );
    icon.classList.toggle( "bi-arrows-fullscreen" , !on );
    icon.classList.toggle( "bi-fullscreen-exit" , on );
  },
};
