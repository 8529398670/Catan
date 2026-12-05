// Replaying a game: step back through every move it has had, on the same map,
// read only. Every save of a game is a recorded step (GET /api/games/<id>/history),
// and each step's view, as this seat could see it then, is
// GET /api/games/<id>/history/<version>.
//
// While it runs, <html> carries play-replay, the bar over the bottom of the
// map (#replay-bar) has the controls, and Table (js/table.js) draws the
// fetched view instead of the live one. The live game keeps arriving: Table
// keeps its newest view in Table.live, which leaving the replay draws again.
// A log line in the panel opens the replay at its move, and an admin may make
// the move being shown the game's current state again.
const Replay = {
  active: false,
  admin: false,
  gameId: "",
  steps: [],
  index: -1,
  // Fetched views by version, and the fetches under way.
  views: new Map(),
  pending: new Map(),
  cacheMax: 200,
  seq: 0,
  playing: false,
  timer: null,
  stepMs: 1000,
  asking: null,

  init( me ) {
    this.admin = me.role === "admin";
    Dom.get( "replay-open" ).addEventListener( "click" , ( event ) => Dom.busy( event.currentTarget , () => this.enter() ) );
    Dom.get( "replay-exit" ).addEventListener( "click" , () => this.leave() );
    Dom.get( "replay-first" ).addEventListener( "click" , () => this.step( 0 ) );
    Dom.get( "replay-prev" ).addEventListener( "click" , () => this.step( this.index - 1 ) );
    Dom.get( "replay-next" ).addEventListener( "click" , () => this.step( this.index + 1 ) );
    Dom.get( "replay-last" ).addEventListener( "click" , () => this.step( this.steps.length - 1 ) );
    Dom.get( "replay-play" ).addEventListener( "click" , () => this.toggle() );
    Dom.get( "replay-rollback" ).addEventListener( "click" , () => this.rollbackDialog() );
    Dom.get( "replay-range" ).addEventListener( "input" , ( event ) => this.step( Number( event.currentTarget.value ) ) );
    Dom.get( "replay-bar" ).addEventListener( "keydown" , ( event ) => this.onBarKey( event ) );
    // A log line, by mouse or by keyboard, opens the replay at its move.
    const log = Dom.get( "play-log" );
    log.addEventListener( "click" , ( event ) => this.onLogPick( event ) );
    log.addEventListener( "keydown" , ( event ) => {
      if ( event.key !== "Enter" && event.key !== " " ) return;
      event.preventDefault();
      this.onLogPick( event );
    } );
    document.addEventListener( "keydown" , ( event ) => {
      if ( event.key !== "Escape" || !this.active || event.defaultPrevented ) return;
      if ( document.querySelector( ".modal.show" ) ) return;
      this.leave();
    } );
    // A panel that was folded away when the step changed scrolls to it now.
    window.addEventListener( "play-panel-shown" , ( event ) => {
      if ( this.active && event.detail.key === "log" ) this.mark();
    } );
    window.addEventListener( "nav" , () => {
      if ( Nav.current() !== "play" ) this.forget();
    } );
    this.syncOpen();
  },

  // ---- the game's steps ----------------------------------------------------

  // Another game, or none: everything held is dropped, and a replay ends.
  forget() {
    if ( this.active ) this.leave();
    this.gameId = Table.game ? Table.game.id : "";
    this.steps = [];
    this.index = -1;
    this.views.clear();
    this.pending.clear();
    this.syncOpen();
  },

  // Table has a new live view. A game with no steps yet is asked again, so
  // the button wakes up once it has some; one with steps need not be.
  noteLive() {
    if ( this.active || this.steps.length || !Table.game ) return;
    this.refresh();
  },

  async refresh() {
    if ( !Table.game ) return false;
    const id = Table.game.id;
    if ( this.gameId !== id ) {
      this.gameId = id;
      this.steps = [];
      this.views.clear();
      this.pending.clear();
    }
    let reply;
    try {
      reply = await Api.gameHistory( id );
    } catch ( error ) {
      return false;
    }
    if ( this.gameId !== id || this.active ) return true;
    this.steps = reply.steps || [];
    this.syncOpen();
    return true;
  },

  // The Replay button: there is nothing to replay for a game from before
  // history was kept. A disabled button shows no tooltip, so the wrapper has it.
  syncOpen() {
    const button = Dom.get( "replay-open" );
    const empty = this.steps.length === 0;
    button.disabled = empty;
    Dom.get( "replay-open-wrap" ).setAttribute( "title" , I18n.get( empty ? "replay.open_empty" : "replay.open_hint" ) );
  },

  // The first step whose version has reached the one asked for, or the last.
  indexFor( version ) {
    const found = this.steps.findIndex( ( step ) => step.version >= version );
    return found < 0 ? this.steps.length - 1 : found;
  },

  // ---- starting and stopping ----------------------------------------------

  // Opens the replay at a version (a log line's), or at the latest step.
  async enter( version ) {
    if ( !Table.game || !Table.live ) return;
    if ( this.active ) {
      if ( version !== undefined ) await this.goTo( this.indexFor( version ) );
      return;
    }
    // The newest steps, so the replay reaches the move just made.
    if ( !( await this.refresh() ) || !this.steps.length ) {
      Dom.toast( I18n.get( "replay.no_history" ) , "error" );
      return;
    }
    Table.close();
    const root = document.documentElement;
    this.active = true;
    root.classList.add( "play-replay" );
    Dom.show( Dom.get( "replay-bar" ) , true );
    Dom.show( Dom.get( "replay-banner" ) , true );
    Dom.show( Dom.get( "replay-rollback" ) , this.admin );
    Dom.get( "replay-range" ).max = String( this.steps.length - 1 );
    await this.goTo( version === undefined ? this.steps.length - 1 : this.indexFor( version ) );
    if ( this.active ) Dom.get( "replay-play" ).focus( { preventScroll: true } );
  },

  // Back to the live game, drawn from the newest view Table kept.
  leave( redraw ) {
    if ( !this.active ) return;
    this.pause();
    this.seq++;
    this.active = false;
    document.documentElement.classList.remove( "play-replay" );
    Dom.show( Dom.get( "replay-bar" ) , false );
    Dom.show( Dom.get( "replay-banner" ) , false );
    if ( redraw !== false && Table.live ) {
      Table.view = Table.live;
      Table.render();
    }
    this.syncOpen();
  },

  // ---- moving through the steps -------------------------------------------

  // A press of a button or the scrubber.
  step( index ) {
    if ( !this.active ) return;
    this.pause();
    this.goTo( index );
  },

  async goTo( index ) {
    if ( !this.steps.length ) return false;
    index = Math.max( 0 , Math.min( this.steps.length - 1 , index ) );
    this.index = index;
    this.drawBar();
    const token = ++this.seq;
    let view;
    try {
      view = await this.fetch( this.steps[ index ].version );
    } catch ( error ) {
      if ( token !== this.seq ) return false;
      this.pause();
      App.showError( error.message );
      return false;
    }
    if ( token !== this.seq || !this.active ) return false;
    Table.showReplay( view );
    this.mark();
    this.drawBar();
    this.prefetch( index );
    return true;
  },

  fetch( version ) {
    if ( this.views.has( version ) ) return Promise.resolve( this.views.get( version ) );
    if ( !this.pending.has( version ) ) {
      const id = this.gameId;
      const request = Api.gameVersion( id , version ).then( ( reply ) => {
        this.pending.delete( version );
        if ( this.gameId === id ) {
          this.views.set( version , reply.view );
          // The oldest fetched views go first.
          while ( this.views.size > this.cacheMax ) this.views.delete( this.views.keys().next().value );
        }
        return reply.view;
      } , ( error ) => {
        this.pending.delete( version );
        throw error;
      } );
      this.pending.set( version , request );
    }
    return this.pending.get( version );
  },

  // The steps either side are ready before they are asked for; more ahead
  // while playing.
  prefetch( index ) {
    const ahead = this.playing ? 3 : 1;
    const wanted = [ index - 1 ];
    for ( let i = 1; i <= ahead; i++ ) wanted.push( index + i );
    wanted.forEach( ( at ) => {
      if ( at >= 0 && at < this.steps.length ) this.fetch( this.steps[ at ].version ).catch( () => {} );
    } );
  },

  toggle() {
    if ( this.playing ) {
      this.pause();
      return;
    }
    // Played from the end, it starts over.
    if ( this.index >= this.steps.length - 1 ) this.goTo( 0 );
    this.playing = true;
    this.drawBar();
    this.timer = setTimeout( () => this.tick() , this.stepMs );
  },

  async tick() {
    this.timer = null;
    if ( !this.playing || !this.active ) return;
    if ( this.index >= this.steps.length - 1 ) {
      this.pause();
      return;
    }
    const ok = await this.goTo( this.index + 1 );
    if ( !this.playing || !this.active ) return;
    if ( !ok || this.index >= this.steps.length - 1 ) {
      this.pause();
      return;
    }
    this.timer = setTimeout( () => this.tick() , this.stepMs );
  },

  pause() {
    clearTimeout( this.timer );
    this.timer = null;
    if ( !this.playing ) return;
    this.playing = false;
    this.drawBar();
  },

  // Arrows on a button of the bar step; the scrubber keeps its own.
  onBarKey( event ) {
    if ( event.target.id === "replay-range" || event.altKey || event.ctrlKey || event.metaKey ) return;
    const to = {
      ArrowLeft: this.index - 1 , ArrowUp: this.index - 1 ,
      ArrowRight: this.index + 1 , ArrowDown: this.index + 1 ,
      Home: 0 , End: this.steps.length - 1,
    }[ event.key ];
    if ( to === undefined ) return;
    event.preventDefault();
    this.step( to );
  },

  // ---- drawing ------------------------------------------------------------

  // What a step did, in words: its log entries as the log panel words them.
  text( step ) {
    return ( step.log || [] ).map( ( entry ) => Table.logLine( entry ) ).filter( Boolean ).join( " " );
  },

  drawBar() {
    if ( !this.active ) return;
    const total = this.steps.length;
    const at = this.index;
    const step = this.steps[ at ];
    // Moves are numbered by state version, the same number the log's
    // rollback line and the server use.
    const move = step ? step.version : 0;
    const last = total ? this.steps[ total - 1 ].version : 0;
    const count = I18n.get( "replay.move_of" ).replace( "{n}" , String( move ) ).replace( "{total}" , String( last ) );
    Dom.text( Dom.get( "replay-count" ) , count );
    Dom.text( Dom.get( "replay-line" ) , step ? this.text( step ) : "" );
    Dom.text( Dom.get( "replay-banner" ) , I18n.get( "replay.banner" ).replace( "{n}" , String( move ) ) );
    const range = Dom.get( "replay-range" );
    range.max = String( Math.max( 0 , total - 1 ) );
    range.value = String( at );
    range.setAttribute( "aria-valuetext" , count );
    Dom.get( "replay-first" ).disabled = at <= 0;
    Dom.get( "replay-prev" ).disabled = at <= 0;
    Dom.get( "replay-next" ).disabled = at >= total - 1;
    Dom.get( "replay-last" ).disabled = at >= total - 1;
    Dom.get( "replay-rollback" ).disabled = at >= total - 1;
    const play = Dom.get( "replay-play" );
    const label = I18n.get( this.playing ? "replay.pause" : "replay.play" );
    play.setAttribute( "aria-label" , label );
    play.setAttribute( "title" , label );
    play.querySelector( ".bi" ).className = "bi " + ( this.playing ? "bi-pause-fill" : "bi-play-fill" );
  },

  // The log lines of the step shown stand out in the panel.
  mark() {
    const step = this.steps[ this.index ];
    const mine = new Set( ( step ? step.log || [] : [] ).map( ( entry ) => String( entry.n ) ) );
    let first = null;
    Dom.get( "play-log" ).querySelectorAll( ".game-log-line" ).forEach( ( line ) => {
      const on = this.active && mine.has( line.getAttribute( "data-n" ) );
      line.classList.toggle( "game-log-current" , on );
      if ( on && !first ) first = line;
    } );
    if ( first ) first.scrollIntoView( { block: "nearest" } );
  },

  onLogPick( event ) {
    const line = event.target.closest && event.target.closest( ".game-log-line" );
    if ( !line || !Table.live ) return;
    const version = Number( line.getAttribute( "data-v" ) );
    if ( Number.isNaN( version ) ) return;
    this.pause();
    this.enter( version );
  },

  // ---- rolling back (admins) ----------------------------------------------

  rollbackDialog() {
    const step = this.steps[ this.index ];
    if ( !this.admin || !step ) return;
    const move = step.version;
    this.pause();
    Table.dialog( I18n.get( "replay.rollback_heading" ) , [
      Dom.el( "p" , { class: "mb-0" , text: I18n.get( "replay.rollback_body" ).replace( "{n}" , String( move ) ) } ),
    ] , [
      { label: I18n.get( "game.dialog.cancel" ) , tone: "btn-outline-secondary" },
      { label: I18n.get( "replay.rollback_confirm" ) , tone: "btn-danger" , click: async () => {
        let reply;
        try {
          reply = await Api.adminRollback( Table.game.id , step.version );
        } catch ( error ) {
          App.showError( error.message );
          return false;
        }
        // The live view first (a replay only keeps it), then back to it.
        Table.game = reply.game;
        Table.take( reply.view );
        this.steps = [];
        this.views.clear();
        this.leave();
        this.refresh();
        Dom.toast( I18n.get( "replay.rollback_toast" ).replace( "{n}" , String( move ) ) , "ok" );
        return true;
      } },
    ] );
  },
};
