// The Games screen: the lobby. Create a table, take or give up a seat, open
// one. Any change to any table comes in over /api/games/stream, so every open
// lobby (and play.js) looks again without polling.
const Games = {
  me: null,
  source: null,
  // The maps in the order the form lists them ("": the base game), each with
  // the points it is usually played to (server/engine/sea_modes.go).
  maps: { "": 10 , islets: 14 , archipelago: 13 , mist: 12 , divide: 14 , castaways: 13 , weavers: 14 , corsairs: 10 , works: 10 , open: 12 , fishing: 10 , rivers: 10 , trains: 12 , barbarians: 12 , commerce: 13 , land_ho: 8 , pirate_lairs: 12 , fish_for_catan: 15 , spices_for_catan: 15 , explorers_and_pirates: 17 },
  // The sea maps Cities & Knights is played on, for 2 points more
  // (ValidCitiesSea in server/engine/sea_modes.go).
  citiesMaps: [ "islets" , "divide" ],
  // The entries of the map list that are scenarios on the base island rather
  // than sea maps (server/engine/fishing.go, rivers.go), with the most seats
  // each takes.
  scenarios: { fishing: 6 , rivers: 6 , trains: 6 , barbarians: 6 , commerce: 6 , land_ho: 4 , pirate_lairs: 6 , fish_for_catan: 6 , spices_for_catan: 6 , explorers_and_pirates: 6 },

  async init( me ) {
    this.me = me;
    Dom.onSubmit( Dom.get( "create-game-form" ) , this.onCreate.bind( this ) );
    // Five or six seats suggest the large board and allow paired turns; the
    // host can still pick any board.
    Dom.get( "game-players" ).addEventListener( "change" , () => this.seatsChanged( true ) );
    Dom.swap( Dom.get( "game-sea" ) , ...Object.keys( this.maps ).map( ( id ) =>
      Dom.el( "option" , { text: I18n.get( "games.maps." + ( id || "base" ) ) , attrs: { value: id } } ) ) );
    Dom.get( "game-sea" ).addEventListener( "change" , () => this.mapChanged( true ) );
    Dom.get( "game-duel" ).addEventListener( "change" , () => this.mapChanged( false ) );
    Dom.get( "game-board" ).addEventListener( "change" , () => this.duelChanged() );
    Dom.get( "game-cities" ).addEventListener( "change" , () => this.mapChanged( true ) );
    Dom.get( "game-ports" ).addEventListener( "change" , () => this.mapChanged( true ) );
    this.seatsChanged( false );
    this.mapChanged( false );
    window.addEventListener( "nav" , () => {
      if ( Nav.current() === "games" ) this.refresh();
    } );
    // Someone's avatar or name changed: the seats show it.
    window.addEventListener( "people-changed" , () => {
      if ( Nav.current() === "games" ) this.refresh();
    } );
    this.listen();
    await this.refresh();
  },

  // One EventSource for the whole page. Event "game" carries the game's id.
  listen() {
    if ( typeof EventSource === "undefined" ) return;
    this.source = new EventSource( "/api/games/stream" );
    this.source.addEventListener( "game" , ( event ) => {
      if ( Nav.current() === "games" ) this.refreshSoon();
      window.dispatchEvent( new CustomEvent( "game-changed" , { detail: { id: event.data } } ) );
    } );
    // A tab in the background loads nothing; it catches up when shown.
    document.addEventListener( "visibilitychange" , () => {
      if ( !document.hidden && this.stale && Nav.current() === "games" ) this.refreshSoon();
    } );
  },

  // Bots change a game every second or so, and every change is an event: the
  // list loads at most once every refreshGap ms, the last change included,
  // and not at all while the tab is hidden, so it stays well inside the
  // server's request limit beside an open table.
  refreshGap: 3000,
  refreshTimer: null,
  refreshedAt: 0,
  stale: false,
  refreshSoon() {
    if ( document.hidden ) {
      this.stale = true;
      return;
    }
    if ( this.refreshTimer ) return;
    const wait = Math.max( 0 , this.refreshedAt + this.refreshGap - Date.now() );
    this.refreshTimer = setTimeout( () => {
      this.refreshTimer = null;
      this.refreshedAt = Date.now();
      this.stale = false;
      if ( Nav.current() === "games" ) this.refresh();
    } , wait );
  },

  seatsChanged( suggest ) {
    const seats = Number( Dom.get( "game-players" ).value );
    const many = seats >= 5;
    Dom.get( "game-turns" ).disabled = !many;
    this.duelChanged();
    // A scenario is for so many seats.
    const sea = Dom.get( "game-sea" );
    Object.entries( this.scenarios ).forEach( ( [ id , most ] ) => {
      const option = sea.querySelector( `option[value="${id}"]` );
      if ( option ) option.disabled = seats > most;
      if ( sea.value === id && seats > most ) {
        sea.value = "";
        this.mapChanged( true );
      }
    } );
    if ( !suggest ) return;
    const board = Dom.get( "game-board" );
    if ( many && board.value === "standard" ) board.value = "large";
    if ( !many && board.value === "large" ) board.value = "standard";
  },

  // The duel is for two seats on the standard island, with the base game or one
  // of its scenarios (DuelAllowed in server/engine/duel.go).
  duelMaps: [ "" , "fishing" , "rivers" , "trains" , "barbarians" , "commerce" ],
  duelChanged() {
    const duel = Dom.get( "game-duel" );
    const board = Dom.get( "game-board" );
    const map = Dom.get( "game-sea" ).value;
    duel.disabled = Number( Dom.get( "game-players" ).value ) !== 2 || !this.duelMaps.includes( map ) || Dom.get( "game-cities" ).checked;
    if ( duel.disabled ) duel.checked = false;
    if ( duel.checked ) board.value = "standard";
    board.disabled = map !== "" || duel.checked;
  },

  // A sea map sets its own size from the seats, so it has no board to pick, and
  // Cities & Knights is for the base board and some of the sea maps.
  mapChanged( suggest ) {
    const id = Dom.get( "game-sea" ).value;
    const scenario = id in this.scenarios;
    // A scenario has its own board: this is the size the form goes back to.
    if ( scenario ) Dom.get( "game-board" ).value = Number( Dom.get( "game-players" ).value ) >= 5 ? "large" : "standard";
    Dom.text( Dom.get( "game-sea-help" ) , I18n.get( "games.map_help." + ( id || "base" ) ) );
    const cities = Dom.get( "game-cities" );
    cities.disabled = id !== "" && !this.citiesMaps.includes( id );
    if ( cities.disabled ) cities.checked = false;
    // The beginner board is the base game's, and the special building phase
    // is not a Cities & Knights or a scenario rule.
    const board = Dom.get( "game-board" );
    board.querySelector( 'option[value="fixed"]' ).disabled = cities.checked;
    if ( cities.checked && board.value === "fixed" ) board.value = "standard";
    const turns = Dom.get( "game-turns" );
    const pairs = cities.checked || scenario;
    turns.querySelector( 'option[value="building"]' ).disabled = pairs;
    if ( pairs && turns.value === "building" ) turns.value = "paired";
    // The event deck replaces plain dice, so it is for the base island alone.
    const events = Dom.get( "game-events" );
    events.disabled = ( id !== "" && !scenario ) || cities.checked;
    if ( events.disabled ) events.checked = false;
    this.duelChanged();
    // Harbor masters adds a point to whatever the game is played to.
    const ports = Dom.get( "game-ports" ).checked ? 1 : 0;
    if ( suggest ) Dom.get( "game-points" ).value = String( Math.min( 17 , this.maps[ id ] + ( cities.checked ? ( id ? 2 : 3 ) : 0 ) + ports ) );
  },

  // A short line of a game's settings: "Huge board · 12 points · friendly bandit".
  summary( game ) {
    const options = game.options || {};
    const board = options.fixed ? "fixed" : ( options.board || "standard" );
    const map = options.sea || options.scenario;
    const parts = [ map ? I18n.get( "games.maps." + map ) : I18n.get( "games.summary_board_" + board ) ,
      I18n.get( "games.summary_points" ).replace( "{n}" , String( options.win_points || 10 ) ) ];
    if ( options.cities ) parts.splice( 1 , 0 , I18n.get( "games.cities_name" ) );
    if ( options.discard_limit && options.discard_limit !== 7 ) parts.push( I18n.get( "games.summary_discard" ).replace( "{n}" , String( options.discard_limit ) ) );
    if ( options.ports ) parts.push( I18n.get( "games.summary_ports" ) );
    if ( options.events ) parts.push( I18n.get( "games.summary_events" ) );
    if ( options.duel ) parts.push( I18n.get( "games.summary_duel" ) );
    if ( options.friendly_robber ) parts.push( I18n.get( "games.summary_friendly" ) );
    if ( options.paired && game.max_players >= 5 ) parts.push( I18n.get( "games.summary_paired" ) );
    if ( options.building && game.max_players >= 5 ) parts.push( I18n.get( "games.summary_building" ) );
    if ( options.takebacks && options.takebacks !== "off" ) parts.push( I18n.get( "games.summary_takebacks_" + options.takebacks ) );
    if ( options.same_dice ) parts.push( I18n.get( "games.summary_same_dice" ) );
    return parts.join( I18n.get( "games.summary_separator" ) );
  },

  // The host, or an admin, may rename or delete a table, in any status.
  canManage( game ) {
    if ( document.documentElement.hasAttribute( "data-view-only" ) ) return false;
    return game.host_id === this.me.id || App.isAdmin( this.me );
  },

  // The host or an admin removes a game for everyone, after asking. A table
  // still open or in play gets the stronger question. The server keeps it
  // restorable for a few minutes, so the toast offers Undo and Ctrl+Z works.
  async remove( game ) {
    const question = game.status === "finished" ? "games.delete_confirm" : "games.delete_confirm_active";
    if ( !( await Dom.confirm( I18n.get( question ).replace( "{name}" , () => game.name ) ) ) ) return false;
    try {
      await Api.deleteGame( game.id );
    } catch ( error ) {
      App.showError( error.message );
      return false;
    }
    if ( Nav.current() === "games" ) await this.refresh();
    Undo.record( {
      label: I18n.get( "undo.deleted_game" ),
      toast: true,
      // Undo from wherever it was deleted lands on the games list.
      screen: "games",
      undo: async () => { await Api.restoreGame( game.id ); if ( Nav.current() === "games" ) await this.refresh(); },
      redo: async () => { await Api.deleteGame( game.id ); if ( Nav.current() === "games" ) await this.refresh(); },
    } );
    return true;
  },

  seated( game ) {
    return game.seats.some( ( seat ) => seat.user_id === this.me.id );
  },

  status( game ) {
    const tone = { lobby: "primary" , playing: "success" , finished: "secondary" }[ game.status ] || "secondary";
    return Dom.badge( I18n.get( "games.status_" + game.status ) , tone );
  },

  actions( game ) {
    const buttons = [
      Dom.el( "a" , { class: "btn btn-sm btn-outline-primary" , text: I18n.get( "games.open_button" ) , attrs: { href: "/games/" + encodeURIComponent( game.id ) } } ),
    ];
    if ( game.status === "lobby" && !this.seated( game ) && game.seats.length < game.max_players ) {
      buttons.push( Dom.el( "button" , { class: "btn btn-sm btn-primary" , text: I18n.get( "games.join_button" ) , attrs: { type: "button" , "data-write": "" } ,
        on: { click: ( event ) => Dom.busy( event.currentTarget , () => this.join( game ) ) } } ) );
    }
    if ( game.status === "lobby" && this.seated( game ) ) {
      buttons.push( Dom.el( "button" , { class: "btn btn-sm btn-outline-secondary" , text: I18n.get( "games.leave_button" ) , attrs: { type: "button" , "data-write": "" } ,
        on: { click: ( event ) => Dom.busy( event.currentTarget , () => this.leave( game ) ) } } ) );
    }
    if ( this.canManage( game ) ) {
      buttons.push( Dom.el( "button" , { class: "btn btn-sm btn-outline-danger" , text: I18n.get( "games.delete_button" ) , attrs: { type: "button" , "data-write": "" } ,
        on: { click: ( event ) => Dom.busy( event.currentTarget , () => this.remove( game ) ) } } ) );
    }
    return Dom.el( "div" , { class: "d-flex flex-wrap gap-2" , children: buttons } );
  },

  // The name edits in place for the host or an admin, with undo. It is
  // someone's own text, and Dom.editable builds with textContent.
  nameCell( game ) {
    if ( !this.canManage( game ) ) return Dom.el( "div" , { text: game.name } );
    return Dom.editable( game.name , {
      label: I18n.get( "games.rename_label" ),
      maxLength: 80,
      save: async ( value ) => {
        const previous = game.name;
        const reply = await Api.renameGame( game.id , value );
        const renamed = reply.game.name;
        if ( renamed === previous ) return previous;
        game.name = renamed;
        Undo.record( {
          label: I18n.get( "undo.game_rename" ),
          toast: true,
          undo: async () => { await Api.renameGame( game.id , previous ); await this.refresh(); },
          redo: async () => { await Api.renameGame( game.id , renamed ); await this.refresh(); },
        } );
        return renamed;
      },
    } );
  },

  row( game ) {
    const players = I18n.get( "games.players_count" )
      .replace( "{seated}" , String( game.seats.length ) )
      .replace( "{max}" , String( game.max_players ) );
    return Dom.el( "tr" , { attrs: { "data-key": "game-" + game.id } , children: [
      Dom.el( "td" , { children: [ Dom.el( "div" , { children: [ this.nameCell( game ) ] } ) , Dom.el( "div" , { class: "small text-body-secondary" , text: this.summary( game ) } ) ] } ),
      Dom.el( "td" , { children: [ Dom.el( "div" , { class: "d-flex align-items-center gap-2" , children: [
        Dom.el( "span" , { class: "avatar-stack" , children: game.seats.map( ( seat ) => Avatar.of( seat.user_id , seat.name , "sm" ) ) } ),
        Dom.el( "span" , { text: players } ),
      ] } ) ] } ),
      Dom.el( "td" , { children: [ this.status( game ) ] } ),
      Dom.el( "td" , { children: [ this.actions( game ) ] } ),
    ] } );
  },

  async refresh() {
    const body = Dom.get( "games-table" ).querySelector( "tbody" );
    await Pager.load( "games-table" , "games" , ( offset ) => Api.listGames( offset ) ,
      ( game ) => body.appendChild( this.row( game ) ) );
  },

  async onCreate( event ) {
    event.preventDefault();
    const form = Dom.get( "create-game-form" );
    const name = Dom.get( "game-name" ).value.trim();
    const players = Number( Dom.get( "game-players" ).value );
    const board = Dom.get( "game-board" ).value;
    const turns = Dom.get( "game-turns" ).value;
    // The base game leaves sea out: the API knows only the maps' ids. A
    // scenario is sent as one, on the standard board.
    const map = Dom.get( "game-sea" ).value;
    const scenario = map in this.scenarios ? map : undefined;
    const options = {
      sea: scenario ? undefined : map || undefined,
      scenario: scenario,
      board: board === "fixed" ? ( players >= 5 ? "large" : "standard" ) : board,
      fixed: board === "fixed",
      cities: Dom.get( "game-cities" ).checked,
      win_points: Number( Dom.get( "game-points" ).value ),
      discard_limit: Number( Dom.get( "game-discard" ).value ),
      friendly_robber: Dom.get( "game-friendly" ).checked,
      ports: Dom.get( "game-ports" ).checked,
      events: Dom.get( "game-events" ).checked,
      duel: Dom.get( "game-duel" ).checked,
      paired: turns === "paired",
      building: turns === "building",
      takebacks: Dom.get( "game-takebacks" ).value,
      same_dice: Dom.get( "game-same-dice" ).value === "same",
    };
    let game = null;
    try {
      await Undo.run( {
        label: I18n.get( "undo.game_create" ),
        do: async () => {
          const reply = await Api.createGame( name , players , options );
          game = reply.game;
        },
        undo: async () => { if ( game ) await Api.leaveGame( game.id ); },
      } );
    } catch ( error ) {
      App.showError( error.message );
      return;
    }
    form.reset();
    this.seatsChanged( false );
    this.mapChanged( false );
    Undo.saved( form );
    Dom.toast( I18n.get( "games.created_toast" ) , "ok" );
    await this.refresh();
  },

  async join( game ) {
    try {
      await Undo.run( {
        label: I18n.get( "undo.game_join" ),
        toast: true,
        do: () => Api.joinGame( game.id ),
        undo: () => Api.leaveGame( game.id ),
      } );
      Dom.toast( I18n.get( "games.joined_toast" ).replace( "{name}" , () => game.name ) , "ok" );
    } catch ( error ) {
      App.showError( error.message );
    }
    await this.refresh();
  },

  async leave( game ) {
    try {
      await Undo.run( {
        label: I18n.get( "undo.game_leave" ),
        toast: true,
        do: () => Api.leaveGame( game.id ),
        undo: () => Api.joinGame( game.id ),
      } );
      Dom.toast( I18n.get( "games.left_toast" ).replace( "{name}" , () => game.name ) , "ok" );
    } catch ( error ) {
      App.showError( error.message );
    }
    await this.refresh();
  },
};
