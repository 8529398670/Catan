// The Games screen: the lobby. Create a table, take or give up a seat, open
// one. Any change to any table comes in over /api/games/stream, so every open
// lobby (and play.js) looks again without polling.
const Games = {
  me: null,
  source: null,

  async init( me ) {
    this.me = me;
    Dom.onSubmit( Dom.get( "create-game-form" ) , this.onCreate.bind( this ) );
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
      if ( Nav.current() === "games" ) this.refresh();
      window.dispatchEvent( new CustomEvent( "game-changed" , { detail: { id: event.data } } ) );
    } );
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
    return Dom.el( "div" , { class: "d-flex flex-wrap gap-2" , children: buttons } );
  },

  row( game ) {
    const players = I18n.get( "games.players_count" )
      .replace( "{seated}" , String( game.seats.length ) )
      .replace( "{max}" , String( game.max_players ) );
    return Dom.el( "tr" , { attrs: { "data-key": "game-" + game.id } , children: [
      Dom.el( "td" , { text: game.name } ),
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
    let game = null;
    try {
      await Undo.run( {
        label: I18n.get( "undo.game_create" ),
        do: async () => {
          const reply = await Api.createGame( name , players );
          game = reply.game;
        },
        undo: async () => { if ( game ) await Api.leaveGame( game.id ); },
      } );
    } catch ( error ) {
      App.showError( error.message );
      return;
    }
    form.reset();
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
