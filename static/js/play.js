// One game's table, at /games/<id>. The board fills the window under the
// navbar; the back link and the "..." panel button sit in the navbar
// (#play-bar), and everything else in the tabbed panel on the right
// (#play-side: Players, Chat, Log, Options; an offcanvas below lg). The game
// itself (the map, your hand, your moves) is js/table.js, inside
// #board-stage; this file owns loading the game, keeping it current from the
// games stream (games.js sends "game-changed"), the panel, auto-hide and
// fullscreen.
//
// While the screen shows, <html> carries:
//   play-mode          the table layout (style.css)
//   play-side-hidden   the panel folded away on a wide screen (remembered)
//   play-autohide      navbar and panel slide off screen (remembered)
//   play-bars-shown    auto-hidden bars brought back for now
//   play-toolbar       the status line in the navbar, not over the board
//                      (remembered)
//   play-toolbar-dock  the dock there too (wide screens only: on a phone it
//                      stays at the bottom of the board)
const Play = {
  me: null,
  game: null,
  chat: null,
  sideKey: "play-side-hidden",
  autohideKey: "play-autohide",
  toolbarKey: "play-toolbar",
  edge: 6,
  touchEdge: 32,
  hideDelay: 700,
  hideTimer: null,

  init( me ) {
    this.me = me;
    Table.init( me );
    const root = document.documentElement;
    root.classList.toggle( "play-side-hidden" , this.stored( this.sideKey ) );
    const fullscreen = Boolean( document.fullscreenEnabled );
    const fullscreenButton = Dom.get( "play-side-fullscreen" );
    Dom.show( fullscreenButton , fullscreen );
    fullscreenButton.addEventListener( "click" , () => this.toggleFullscreen() );
    document.addEventListener( "fullscreenchange" , () => this.fullscreenLabel() );
    Dom.get( "play-panel-toggle" ).addEventListener( "click" , () => this.toggleSide() );
    Dom.get( "play-autohide" ).addEventListener( "click" , () => this.setAutohide( !root.classList.contains( "play-autohide" ) ) );
    Dom.get( "play-toolbar" ).addEventListener( "click" , () => this.setToolbar( !this.stored( this.toolbarKey ) ) );
    Nav.wide.addEventListener( "change" , () => this.placeTools() );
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
    // The table's own chat, in the panel's Chat tab. The dot says there is
    // something new while another tab is showing.
    this.chat = new ChatPanel( Dom.get( "play-chat" ) , { compact: true , onUnread: ( count ) => {
      const showing = Dom.get( "play-tab-chat" ).classList.contains( "active" );
      Dom.show( Dom.get( "play-chat-dot" ) , count > 0 && !showing );
    } } );
    Dom.get( "play-tab-chat" ).addEventListener( "shown.bs.tab" , () => {
      Dom.show( Dom.get( "play-chat-dot" ) , false );
      this.chat.log.scrollTop = this.chat.log.scrollHeight;
      this.chat.markRead();
    } );
    window.addEventListener( "people-changed" , () => {
      if ( Nav.current() === "play" && this.game ) this.renderSeats();
    } );
    window.addEventListener( "game-changed" , ( event ) => {
      if ( Nav.current() === "play" && this.game && event.detail.id === this.game.id ) this.loadSoon();
    } );
    // The navbar holds the table's tools and wraps to more rows when they do
    // not fit, so the board's height follows its real height.
    const navbar = document.querySelector( ".app-navbar" );
    if ( window.ResizeObserver ) {
      new ResizeObserver( () => root.style.setProperty( "--play-navbar-height" , navbar.offsetHeight + "px" ) ).observe( navbar );
    }
    this.syncAutohide();
    this.placeTools();
  },

  // "Tools in the top bar": the status line and the dock move from over the
  // board into the navbar, so the map has the stage to itself. On a narrow
  // screen the bar has no room for the dock, so it stays at the bottom.
  setToolbar( on ) {
    this.store( this.toolbarKey , on );
    this.placeTools();
  },

  placeTools() {
    const root = document.documentElement;
    const on = this.stored( this.toolbarKey );
    const dockUp = on && Nav.wide.matches;
    const tools = Dom.get( "play-tools" );
    const stage = Dom.get( "board-stage" );
    const top = Dom.get( "table-top" );
    const dock = Dom.get( "table-dock" );
    if ( on ) tools.appendChild( top );
    else stage.insertBefore( top , Dom.get( "table-trade" ) );
    if ( dockUp ) tools.appendChild( dock );
    else stage.appendChild( dock );
    root.classList.toggle( "play-toolbar" , on );
    root.classList.toggle( "play-toolbar-dock" , dockUp );
    const button = Dom.get( "play-toolbar" );
    button.setAttribute( "aria-pressed" , String( on ) );
    button.classList.toggle( "active" , on );
  },

  stored( key ) {
    try {
      return window.localStorage.getItem( key ) === "1";
    } catch ( error ) {
      return false;
    }
  },

  store( key , on ) {
    try {
      if ( on ) window.localStorage.setItem( key , "1" );
      else window.localStorage.removeItem( key );
    } catch ( error ) { /* storage blocked: it just is not remembered */ }
  },

  // Entering or leaving the table screen.
  setMode( on ) {
    const root = document.documentElement;
    root.classList.toggle( "play-mode" , on );
    Dom.show( Dom.get( "play-bar" ) , on );
    if ( on ) {
      root.classList.toggle( "play-autohide" , this.stored( this.autohideKey ) );
      this.syncAutohide();
      return;
    }
    root.classList.remove( "play-autohide" , "play-bars-shown" , "play-sidebar-open" );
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
  loadTimer: null,
  loadedAt: 0,
  loadSoon() {
    if ( this.loadTimer ) return;
    const wait = Math.max( 0 , this.loadedAt + this.loadGap - Date.now() );
    this.loadTimer = setTimeout( () => {
      this.loadTimer = null;
      this.loadedAt = Date.now();
      this.load();
    } , wait );
  },

  async load() {
    let reply;
    try {
      reply = await Api.getGame( this.gameId() );
    } catch ( error ) {
      App.showError( error.status === 404 ? I18n.get( "play.not_found" ) : error.message );
      return;
    }
    this.game = reply.game;
    Dom.text( Dom.get( "play-title" ) , this.game.name );
    Dom.text( Dom.get( "play-heading" ) , this.game.name );
    const title = I18n.get( "nav.page_title" );
    if ( title !== "" ) document.title = title.replace( "{screen}" , this.game.name ).replace( "{app}" , I18n.get( "app.title" ) );
    this.renderSeats();
    Table.show( this.game );
    const channel = "game:" + this.game.id;
    if ( this.chat.channel !== channel ) this.chat.open( channel , this.game.name );
    const seated = this.game.seats.some( ( seat ) => seat.user_id === this.me.id );
    Dom.show( Dom.get( "play-leave" ) , this.game.status === "lobby" && seated );
    const host = this.game.host_id === this.me.id;
    Dom.show( Dom.get( "play-end" ) , host && this.game.status === "playing" );
    Dom.show( Dom.get( "play-delete" ) , host && this.game.status === "finished" );
    Dom.text( Dom.get( "play-settings" ) , Games.summary( this.game ) );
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

  // The people button: folds the panel on a wide screen (remembered,
  // undoable), slides it in on a phone.
  toggleSide() {
    if ( !Nav.wide.matches ) {
      if ( window.bootstrap ) bootstrap.Offcanvas.getOrCreateInstance( Dom.get( "play-side" ) ).toggle();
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
    document.documentElement.classList.toggle( "play-side-hidden" , hidden );
    this.store( this.sideKey , hidden );
  },

  autohiding() {
    const root = document.documentElement;
    return root.classList.contains( "play-mode" ) && root.classList.contains( "play-autohide" );
  },

  setAutohide( on ) {
    const root = document.documentElement;
    root.classList.toggle( "play-autohide" , on );
    root.classList.remove( "play-bars-shown" );
    this.store( this.autohideKey , on );
    this.syncAutohide();
  },

  syncAutohide() {
    const on = document.documentElement.classList.contains( "play-autohide" );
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
    if ( !this.autohiding() ) return;
    document.documentElement.classList.toggle( "play-bars-shown" , shown );
  },

  // With auto-hide on, touching the top edge (or the right edge, where the
  // panel lives) brings the bars back; leaving them hides them again.
  onPointer( event ) {
    if ( !this.autohiding() ) return;
    const root = document.documentElement;
    const atEdge = event.clientY <= this.edge || ( Nav.wide.matches && event.clientX >= window.innerWidth - this.edge );
    if ( atEdge ) {
      this.showBars( true );
      return;
    }
    if ( !root.classList.contains( "play-bars-shown" ) ) return;
    const over = event.target.closest && event.target.closest( ".app-navbar, #play-side, .dropdown-menu, .app-sidebar" );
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
