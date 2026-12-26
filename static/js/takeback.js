// Take-backs at the game table: undo and redo of the latest move
// (server: models/takeback.go). Ctrl+Z and Ctrl+Y (each person's own keys
// for undo and redo, shortcuts.js) do this while the live table shows, and
// the page's own Undo everywhere else.
//
// The host and admins take moves back at once, and so does a person playing
// alone against bots. Anyone else seated does as the host chose: never, by
// asking the host (who gets an Allow / Refuse dialog), or freely. After a
// take-back the bots wait, so they do not play the same move again at once:
// a person's next move, or Resume, lets them go on.
const Takeback = {
  me: null,
  game: null,
  busy: false,
  // The request the host was last asked about, so the dialog opens once.
  prompted: "",
  // Which of Table's dialogs that was (Table.dialogs).
  promptDialog: 0,

  init( me ) {
    this.me = me;
    Dom.get( "takeback-undo" ).addEventListener( "click" , () => this.take( "undo" ) );
    Dom.get( "takeback-redo" ).addEventListener( "click" , () => this.take( "redo" ) );
    Dom.get( "takeback-resume" ).addEventListener( "click" , ( event ) => Dom.busy( event.currentTarget , () => this.resume() ) );
    Dom.get( "takeback-withdraw" ).addEventListener( "click" , ( event ) => Dom.busy( event.currentTarget , () => this.answer( false ) ) );
    Dom.get( "takeback-mode" ).addEventListener( "change" , ( event ) => this.setMode( event.currentTarget ) );
  },

  // The live table of a dealt game, not a replay.
  live() {
    if ( typeof Nav === "undefined" || Nav.current() !== "play" ) return false;
    return Boolean( this.game && this.game.status !== "lobby" && this.game.takeback && Table.view && !Replay.active );
  },

  seated( game ) {
    return game.seats.some( ( seat ) => seat.user_id === this.me.id );
  },

  host( game ) {
    return game.host_id === this.me.id || game.may_admin;
  },

  // Alone at the table with bots.
  solo( game ) {
    return this.seated( game ) && game.seats.filter( ( seat ) => !seat.bot || seat.human ).length === 1;
  },

  // "direct", "ask" or "" for this person in game.
  right( game ) {
    if ( document.documentElement.hasAttribute( "data-view-only" ) ) return "";
    if ( this.host( game ) || this.solo( game ) ) return "direct";
    if ( !this.seated( game ) ) return "";
    const mode = ( game.options || {} ).takebacks || "off";
    return mode === "free" ? "direct" : mode === "request" ? "ask" : "";
  },

  // The keys: false lets the page's own Undo have them.
  key( kind ) {
    if ( !this.live() ) return false;
    this.take( kind );
    return true;
  },

  async take( kind ) {
    const game = this.game;
    // A replay shows what was; the live game is not on screen to change.
    if ( !game || this.busy || Replay.active ) return;
    const info = game.takeback || {};
    if ( !this.right( game ) ) {
      Dom.toast( I18n.get( "game.takeback.not_allowed" ) , "error" );
      return;
    }
    if ( kind === "undo" ? !info.can_undo : !info.can_redo ) {
      Dom.toast( I18n.get( kind === "undo" ? "game.takeback.nothing_undo" : "game.takeback.nothing_redo" ) , "ok" );
      return;
    }
    this.busy = true;
    try {
      const reply = kind === "undo" ? await Api.undoMove( game.id ) : await Api.redoMove( game.id );
      this.took( reply.game );
      await Play.load();
      const waiting = reply.game.takeback && reply.game.takeback.bot_waiting;
      if ( reply.requested ) {
        Dom.toast( I18n.get( "game.takeback.asked" ) , "ok" );
      } else if ( waiting ) {
        // One toast at a time: with the bots waiting, Resume is the button
        // needed; Ctrl+Y and the panel still redo.
        Dom.toast( I18n.get( kind === "undo" ? "game.takeback.undone" : "game.takeback.redone" ) + ". " + I18n.get( "game.takeback.held" ) , "ok" ,
          { text: I18n.get( "game.takeback.resume_short" ) , run: () => this.resume() } );
      } else {
        const other = kind === "undo" ? "redo" : "undo";
        const text = I18n.get( other === "redo" ? "undo.redo_button" : "undo.button" );
        Dom.toast( I18n.get( kind === "undo" ? "game.takeback.undone" : "game.takeback.redone" ) , "ok" ,
          text === "" ? null : { text: text , run: () => this.take( other ) } );
      }
    } catch ( error ) {
      App.showError( error.message );
    } finally {
      this.busy = false;
    }
  },

  async answer( allow ) {
    try {
      const reply = await Api.answerTakeback( this.game.id , allow );
      this.took( reply.game );
      await Play.load();
      return true;
    } catch ( error ) {
      App.showError( error.message );
      return false;
    }
  },

  async resume() {
    try {
      const reply = await Api.resumeBots( this.game.id );
      this.took( reply.game );
    } catch ( error ) {
      App.showError( error.message );
    }
  },

  async setMode( select ) {
    const previous = ( this.game.options || {} ).takebacks || "off";
    const next = select.value;
    const id = this.game.id;
    try {
      await Undo.run( {
        label: I18n.get( "undo.game_takebacks" ),
        do: async () => this.took( ( await Api.setTakebacks( id , next ) ).game ),
        undo: async () => this.took( ( await Api.setTakebacks( id , previous ) ).game ),
      } );
    } catch ( error ) {
      select.value = previous;
      App.showError( error.message );
    }
  },

  // The row a take-back's reply brought, unless another table shows by now.
  took( game ) {
    if ( this.game && this.game.id === game.id ) this.render( game );
  },

  // Whether the host's question is the dialog showing now.
  asking() {
    return this.promptDialog > 0 && this.promptDialog === Table.dialogs && Dom.get( "game-modal" ).classList.contains( "show" );
  },

  // Closes the host's question, unless another dialog took its place. One
  // still opening ignores that, so it is closed again once it is open.
  closePrompt() {
    const close = () => {
      if ( this.prompted === "" && this.promptDialog === Table.dialogs ) Table.close();
    };
    close();
    Dom.get( "game-modal" ).addEventListener( "shown.bs.modal" , close , { once: true } );
  },

  // Play.load hands over every new game row, or null when no table shows.
  // Replay calls it too, as it starts and stops.
  render( game ) {
    this.game = game;
    const section = Dom.get( "takeback-section" );
    const info = game && game.status !== "lobby" ? game.takeback : null;
    const right = info ? this.right( game ) : "";
    const watching = info && ( right || this.host( game ) || this.seated( game ) );
    Dom.show( section , Boolean( watching ) );
    // Withdrawn, or answered by someone else: the question goes away.
    if ( this.prompted !== "" && !( info && info.request ) ) {
      this.prompted = "";
      this.closePrompt();
    }
    if ( !watching ) return;
    const request = info.request || null;
    const mine = request && request.user_id === this.me.id;
    Dom.get( "takeback-undo" ).disabled = Replay.active || !right || !info.can_undo || Boolean( request && !mine && right === "ask" );
    Dom.get( "takeback-redo" ).disabled = Replay.active || !right || !info.can_redo || Boolean( request && !mine && right === "ask" );
    Dom.show( Dom.get( "takeback-resume" ) , info.bot_waiting && this.seated( game ) );
    Dom.show( Dom.get( "takeback-withdraw" ) , Boolean( mine ) );

    const host = game.host_id === this.me.id || game.may_admin;
    const options = game.options || {};
    Dom.show( Dom.get( "takeback-mode-row" ) , host && game.status === "playing" );
    Dom.get( "takeback-mode" ).value = options.takebacks || "off";

    let status = "";
    if ( request ) {
      status = this.fill( mine ? "game.takeback.waiting_mine" : "game.takeback.waiting" , request );
    } else if ( info.bot_waiting ) {
      status = I18n.get( "game.takeback.held" );
    } else if ( this.solo( game ) ) {
      status = I18n.get( "game.takeback.solo" );
    } else if ( !right ) {
      status = I18n.get( "game.takeback.off" );
    } else if ( right === "ask" ) {
      status = I18n.get( "game.takeback.ask_hint" );
    }
    Dom.text( Dom.get( "takeback-status" ) , status );
    if ( request && host && !mine ) this.prompt( game , request );
  },

  fill( key , request ) {
    return I18n.get( key ).replace( "{name}" , () => request.name ).replace( "{kind}" , () => I18n.get( "game.takeback.kind_" + request.kind ) );
  },

  // The host's question, once for each request.
  prompt( game , request ) {
    const id = game.id + ":" + request.at;
    if ( this.prompted === id ) return;
    // Another dialog is open, half filled in perhaps: ask at the next change.
    if ( Dom.get( "game-modal" ).classList.contains( "show" ) && !this.asking() ) return;
    this.prompted = id;
    Table.dialog( I18n.get( "game.takeback.prompt_heading" ) , [
      Dom.el( "p" , { class: "mb-0" , text: this.fill( "game.takeback.prompt_body" , request ) } ),
    ] , [
      { label: I18n.get( "game.takeback.refuse" ) , tone: "btn-outline-secondary" , click: () => this.answer( false ) },
      { label: I18n.get( "game.takeback.allow" ) , tone: "btn-primary" , click: () => this.answer( true ) },
    ] , { keep: true } );
    this.promptDialog = Table.dialogs;
  },
};
