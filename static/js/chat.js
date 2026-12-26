// Chat: the global room, each table's chat and conversations between two
// people.
//
// ChatPanel is one channel's log and composer. The Chat screen (/chat) puts
// one beside the list of conversations; a table (play.js) puts one in its
// side panel. Chat owns the screen, the unread badge in the sidebar, and the
// one EventSource on /api/chat/stream, which says which channel changed;
// whoever shows that channel reads it again. Its events go out on window:
//
//   chat-changed    { channel }   a message was sent, edited or deleted
//   chat-read       { channel }   you read a channel (maybe in another tab)
//   person-changed  { id }        someone's name or avatar changed
//
// Every message is text: it is always set with textContent, never as HTML.

class ChatPanel {
  // options: compact (no header), onUnread( count ) for a tab's dot.
  constructor( holder , options ) {
    this.options = options || {};
    this.channel = null;
    this.messages = new Map();
    this.readSeq = 0;
    this.more = false;
    this.mayPost = false;
    this.loading = null;
    this.title = Dom.el( "span" , { class: "text-truncate" } );
    this.header = Dom.el( "div" , { class: "chat-header" , children: [ this.title ] } );
    this.older = Dom.el( "button" , { class: "btn btn-sm btn-link chat-older" , text: I18n.get( "chat.older" ) ,
      attrs: { type: "button" } , on: { click: () => this.loadOlder() } } );
    this.items = Dom.el( "div" , { attrs: { role: "list" } } );
    this.empty = Dom.el( "p" , { class: "chat-empty text-body-secondary" , text: I18n.get( "chat.empty" ) } );
    this.log = Dom.el( "div" , { class: "chat-log" , attrs: { role: "log" , "aria-live": "polite" , tabindex: "0" } ,
      children: [ this.older , this.empty , this.items ] } );
    this.input = Dom.el( "textarea" , { class: "form-control" , attrs: {
      rows: "1" , maxlength: "2000" , "aria-label": I18n.get( "chat.message_label" ) , placeholder: I18n.get( "chat.placeholder" ) ,
    } } );
    this.sendButton = Dom.el( "button" , { class: "btn btn-primary" , attrs: { type: "submit" , "aria-label": I18n.get( "chat.send" ) , title: I18n.get( "chat.send" ) } ,
      children: [ Dom.el( "i" , { class: "bi bi-send-fill" , attrs: { "aria-hidden": "true" } } ) ] } );
    this.composer = Dom.el( "form" , { class: "chat-composer" , children: [ this.input , this.sendButton ] } );
    this.readonly = Dom.el( "p" , { class: "chat-readonly text-body-secondary mb-0" } );
    this.root = Dom.el( "div" , { class: "chat-panel" , children: [ this.header , this.log , this.composer , this.readonly ] } );
    Dom.show( this.header , !this.options.compact );
    Dom.show( this.older , false );
    Dom.show( this.composer , false );
    Dom.show( this.readonly , false );
    holder.replaceChildren( this.root );

    this.composer.addEventListener( "submit" , ( event ) => {
      event.preventDefault();
      this.send();
    } );
    this.input.addEventListener( "keydown" , ( event ) => {
      if ( event.key === "Enter" && !event.shiftKey && !event.isComposing ) {
        event.preventDefault();
        this.send();
      }
    } );
    this.input.addEventListener( "input" , () => this.grow() );
    this.log.addEventListener( "scroll" , () => {
      if ( this.log.scrollTop < 40 && this.more && !this.loading ) this.loadOlder();
      this.markRead();
    } );
    window.addEventListener( "chat-changed" , ( event ) => {
      if ( event.detail.channel === this.channel ) this.refresh();
    } );
    window.addEventListener( "chat-read" , ( event ) => {
      if ( event.detail.channel === this.channel ) this.reportUnread();
    } );
    window.addEventListener( "people-changed" , () => this.render() );
    document.addEventListener( "visibilitychange" , () => this.markRead() );
  }

  // Opens a channel. title is what the header says.
  async open( channel , title ) {
    if ( this.channel !== channel ) {
      this.channel = channel;
      this.messages = new Map();
      this.readSeq = 0;
      this.more = false;
      this.input.value = "";
      this.grow();
      Dom.swap( this.items );
    }
    Dom.text( this.title , title || "" );
    await this.refresh( true );
  }

  close() {
    this.channel = null;
    this.messages = new Map();
    Dom.swap( this.items );
  }

  atBottom() {
    return this.log.scrollHeight - this.log.scrollTop - this.log.clientHeight < 60;
  }

  // Reads the channel again: everything from the oldest message shown on, so
  // an edit or delete anywhere in view shows too.
  async refresh( first ) {
    const channel = this.channel;
    if ( !channel ) return;
    const stick = first || this.atBottom();
    const seqs = Array.from( this.messages.keys() );
    const oldest = seqs.length ? Math.min( ...seqs ) : 0;
    let reply;
    try {
      if ( oldest === 0 ) {
        reply = await Api.chatMessages( channel , { limit: 50 } );
        if ( channel === this.channel ) this.more = reply.more;
      } else {
        reply = await Api.chatMessages( channel , { after: oldest - 1 , limit: 200 } );
        // More newer than 200: start again from the newest.
        if ( reply.more ) {
          if ( channel !== this.channel ) return;
          this.messages = new Map();
          reply = await Api.chatMessages( channel , { limit: 50 } );
          if ( channel === this.channel ) this.more = reply.more;
        }
      }
    } catch ( error ) {
      if ( channel === this.channel && first ) App.showError( error.message );
      return;
    }
    if ( channel !== this.channel ) return;
    reply.messages.forEach( ( message ) => this.messages.set( message.seq , message ) );
    this.readSeq = Math.max( this.readSeq , reply.read_seq );
    this.mayPost = reply.may_post;
    this.mayModerate = reply.may_moderate;
    this.render();
    if ( stick ) this.log.scrollTop = this.log.scrollHeight;
    this.markRead();
  }

  async loadOlder() {
    const channel = this.channel;
    const seqs = Array.from( this.messages.keys() );
    if ( !channel || !seqs.length || this.loading ) return;
    const before = this.log.scrollHeight - this.log.scrollTop;
    this.loading = Api.chatMessages( channel , { before: Math.min( ...seqs ) , limit: 50 } );
    let reply;
    try {
      reply = await this.loading;
    } catch ( error ) {
      App.showError( error.message );
      return;
    } finally {
      this.loading = null;
    }
    if ( channel !== this.channel ) return;
    reply.messages.forEach( ( message ) => this.messages.set( message.seq , message ) );
    this.more = reply.more;
    this.render();
    // Keep what was on screen where it was.
    this.log.scrollTop = this.log.scrollHeight - before;
  }

  sorted() {
    return Array.from( this.messages.values() ).sort( ( a , b ) => a.seq - b.seq );
  }

  // Messages from one person within a few minutes of each other share one
  // avatar and name.
  render() {
    if ( !this.channel ) return;
    const groups = [];
    let current = null;
    this.sorted().forEach( ( message ) => {
      const at = new Date( message.created_at ).getTime();
      if ( !current || current.author !== message.author_id || at - current.last > 5 * 60 * 1000 ) {
        current = { author: message.author_id , name: message.author_name , first: message , last: at , messages: [] };
        groups.push( current );
      }
      current.last = at;
      current.messages.push( message );
    } );
    Dom.swap( this.items , ...groups.map( ( group ) => this.group( group ) ) );
    Dom.show( this.empty , groups.length === 0 );
    Dom.show( this.older , this.more );
    const viewer = Chat.me && Chat.me.role === "viewer";
    Dom.show( this.composer , this.mayPost && !viewer );
    const why = viewer ? "chat.view_only" : ( this.channel.startsWith( "game:" ) ? "chat.players_only" : "chat.cannot_post" );
    Dom.text( this.readonly , I18n.get( why ) );
    Dom.show( this.readonly , !( this.mayPost && !viewer ) );
    this.reportUnread();
  }

  group( group ) {
    const person = Avatar.person( group.author , group.name );
    const time = Dom.when( group.first.created_at );
    time.classList.add( "chat-group-time" , "text-body-secondary" );
    return Dom.el( "div" , { class: "chat-group" + ( Chat.me && group.author === Chat.me.id ? " chat-mine" : "" ) , attrs: { role: "listitem" } , children: [
      Avatar.el( person , "md" ),
      Dom.el( "div" , { class: "chat-group-body" , children: [
        Dom.el( "div" , { class: "chat-group-head" , children: [
          Dom.el( "span" , { class: "chat-group-name" , text: person.display_name } ),
          time,
        ] } ),
        ...group.messages.map( ( message ) => this.message( message ) ),
      ] } ),
    ] } );
  }

  message( message ) {
    const mine = Chat.me && message.author_id === Chat.me.id;
    const deleted = Boolean( message.deleted_at );
    const text = Dom.el( "div" , { class: "chat-text" + ( deleted ? " chat-deleted text-body-secondary" : "" ) ,
      text: deleted ? I18n.get( "chat.deleted" ) : message.body ,
      attrs: { title: new Date( message.created_at ).toLocaleString() } } );
    if ( message.edited_at && !deleted ) {
      text.appendChild( Dom.el( "span" , { class: "chat-edited text-body-secondary" , text: I18n.get( "chat.edited" ) ,
        attrs: { title: new Date( message.edited_at ).toLocaleString() } } ) );
    }
    const row = Dom.el( "div" , { class: "chat-message" , attrs: { "data-seq": String( message.seq ) } , children: [ text ] } );
    if ( !deleted && ( mine || this.mayModerate ) ) {
      const buttons = [];
      if ( mine ) buttons.push( this.action( "pencil" , "chat.edit" , () => this.startEdit( message , row ) ) );
      buttons.push( this.action( "trash" , mine ? "chat.delete" : "chat.delete_any" , () => this.remove( message ) ) );
      row.appendChild( Dom.el( "div" , { class: "chat-actions" , attrs: { "data-write": "" } , children: buttons } ) );
    }
    return row;
  }

  action( icon , key , run ) {
    const label = I18n.get( key );
    return Dom.el( "button" , { class: "btn btn-sm btn-link text-body-secondary" , attrs: { type: "button" , "aria-label": label , title: label } ,
      children: [ Dom.el( "i" , { class: "bi bi-" + icon , attrs: { "aria-hidden": "true" } } ) ] , on: { click: run } } );
  }

  startEdit( message , row ) {
    const channel = this.channel;
    const field = Dom.el( "textarea" , { class: "form-control form-control-sm" , attrs: { rows: "2" , maxlength: "2000" , "aria-label": I18n.get( "chat.edit" ) } } );
    field.value = message.body;
    const cancel = () => this.render();
    const save = async () => {
      const body = field.value.trim();
      if ( body === "" || body === message.body ) return cancel();
      try {
        const reply = await Api.editMessage( channel , message.seq , body );
        if ( channel !== this.channel ) return;
        this.messages.set( reply.message.seq , reply.message );
        this.render();
      } catch ( error ) {
        App.showError( error.message );
      }
    };
    field.addEventListener( "keydown" , ( event ) => {
      if ( event.key === "Escape" ) { event.preventDefault(); cancel(); }
      if ( event.key === "Enter" && !event.shiftKey && !event.isComposing ) { event.preventDefault(); save(); }
    } );
    const editor = Dom.el( "div" , { class: "chat-edit" , children: [
      field,
      Dom.el( "div" , { class: "d-flex gap-2 mt-1" , children: [
        Dom.el( "button" , { class: "btn btn-sm btn-primary" , text: I18n.get( "chat.save" ) , attrs: { type: "button" } , on: { click: save } } ),
        Dom.el( "button" , { class: "btn btn-sm btn-outline-secondary" , text: I18n.get( "chat.cancel" ) , attrs: { type: "button" } , on: { click: cancel } } ),
      ] } ),
    ] } );
    row.replaceChildren( editor );
    field.focus();
    field.setSelectionRange( field.value.length , field.value.length );
  }

  async remove( message ) {
    const channel = this.channel;
    if ( !( await Dom.confirm( I18n.get( "chat.delete_confirm" ) ) ) ) return;
    try {
      const reply = await Api.deleteMessage( channel , message.seq );
      if ( channel !== this.channel ) return;
      this.messages.set( reply.message.seq , reply.message );
      this.render();
    } catch ( error ) {
      App.showError( error.message );
    }
  }

  async send() {
    const body = this.input.value.trim();
    const channel = this.channel;
    if ( body === "" || !channel ) return;
    this.sendButton.disabled = true;
    try {
      const reply = await Api.sendMessage( channel , body );
      // Another conversation was opened meanwhile: it is not this one's.
      if ( channel !== this.channel ) return;
      this.messages.set( reply.message.seq , reply.message );
      this.readSeq = Math.max( this.readSeq , reply.message.seq );
      this.input.value = "";
      this.grow();
      this.render();
      this.log.scrollTop = this.log.scrollHeight;
    } catch ( error ) {
      App.showError( error.status === 429 ? I18n.get( "chat.slow_down" ) || error.message : error.message );
    } finally {
      this.sendButton.disabled = false;
      this.input.focus();
    }
  }

  grow() {
    this.input.style.height = "auto";
    this.input.style.height = Math.min( this.input.scrollHeight + 2 , 144 ) + "px";
  }

  visible() {
    return !document.hidden && this.root.offsetParent !== null;
  }

  newest() {
    let newest = 0;
    this.messages.forEach( ( message , seq ) => { newest = Math.max( newest , seq ); } );
    return newest;
  }

  unread() {
    let count = 0;
    this.messages.forEach( ( message ) => {
      if ( message.seq > this.readSeq && !message.deleted_at && !( Chat.me && message.author_id === Chat.me.id ) ) count += 1;
    } );
    return count;
  }

  reportUnread() {
    if ( this.options.onUnread ) this.options.onUnread( this.unread() );
  }

  // Seen once it is on screen and scrolled to the bottom.
  markRead() {
    const newest = this.newest();
    if ( !this.channel || newest <= this.readSeq || !this.visible() || !this.atBottom() ) return;
    this.readSeq = newest;
    this.reportUnread();
    // A viewer only looks: how far the account has read stays the account's.
    if ( document.documentElement.hasAttribute( "data-view-only" ) ) return;
    Api.markChatRead( this.channel , newest ).catch( () => {} );
  }
}

const Chat = {
  me: null,
  source: null,
  panel: null,
  channel: "global",
  storageKey: "chat-channel",
  conversations: [],
  globalUnread: 0,
  refreshTimer: null,

  async init( me ) {
    this.me = me;
    this.panel = new ChatPanel( Dom.get( "chat-panel-holder" ) );
    try {
      const saved = window.localStorage.getItem( this.storageKey );
      if ( saved ) this.channel = saved;
    } catch ( error ) { /* storage blocked: start in global */ }
    Dom.get( "chat-new-search" ).addEventListener( "input" , () => this.renderPeople() );
    Dom.get( "chat-new-toggle" ).addEventListener( "click" , () => {
      const box = Dom.get( "chat-new" );
      Dom.show( box , box.hidden );
      if ( !box.hidden ) {
        Dom.get( "chat-new-search" ).value = "";
        this.renderPeople();
        Dom.get( "chat-new-search" ).focus();
      }
    } );
    window.addEventListener( "nav" , () => {
      if ( Nav.current() === "chat" ) this.openScreen();
      else this.panel.close();
    } );
    window.addEventListener( "chat-changed" , ( event ) => this.changed( event.detail.channel ) );
    window.addEventListener( "chat-read" , () => this.soon() );
    window.addEventListener( "people-changed" , () => this.renderList() );
    this.listen();
    await this.refreshList();
  },

  // The one stream for the page. Every event says what to look at again.
  listen() {
    if ( typeof EventSource === "undefined" ) return;
    this.source = new EventSource( "/api/chat/stream" );
    const forward = ( name , detail ) => window.dispatchEvent( new CustomEvent( name , { detail: detail } ) );
    this.source.addEventListener( "chat" , ( event ) => forward( "chat-changed" , { channel: event.data } ) );
    this.source.addEventListener( "read" , ( event ) => forward( "chat-read" , { channel: event.data } ) );
    this.source.addEventListener( "person" , ( event ) => forward( "person-changed" , { id: Number( event.data ) } ) );
    // The first event after (re)connecting: something may have been missed.
    this.source.addEventListener( "changed" , () => {
      this.soon();
      if ( this.panel && this.panel.channel ) this.panel.refresh();
    } );
  },

  changed( channel ) {
    // A table's chat counts on its own tab, not here.
    if ( channel === "global" || channel.startsWith( "dm:" ) ) this.soon();
  },

  // Many changes at once read the list once.
  soon() {
    clearTimeout( this.refreshTimer );
    this.refreshTimer = setTimeout( () => this.refreshList() , 250 );
  },

  async refreshList() {
    try {
      const reply = await Api.conversations();
      this.conversations = reply.conversations;
      this.globalUnread = reply.global_unread;
    } catch ( error ) {
      return;
    }
    this.renderList();
  },

  totalUnread() {
    return this.conversations.reduce( ( total , row ) => total + row.unread , this.globalUnread );
  },

  badge( count ) {
    return Dom.el( "span" , { class: "chat-unread" , text: count > 99 ? "99+" : String( count ) ,
      attrs: { "aria-label": I18n.get( "chat.unread_label" ).replace( "{count}" , String( count ) ) } } );
  },

  renderList() {
    const total = this.totalUnread();
    const navBadge = Dom.get( "nav-chat-unread" );
    if ( navBadge ) {
      Dom.text( navBadge , total > 99 ? "99+" : String( total ) );
      Dom.show( navBadge , total > 0 );
    }
    const rows = [ this.listRow( "global" , Dom.el( "span" , { class: "avatar avatar-md chat-room-icon" , attrs: { "aria-hidden": "true" } ,
      children: [ Dom.el( "i" , { class: "bi bi-globe2" } ) ] } ) , I18n.get( "chat.global" ) , I18n.get( "chat.global_hint" ) , this.globalUnread ) ];
    this.conversations.forEach( ( row ) => {
      const person = Avatar.people.get( row.with.id ) || row.with;
      const preview = row.last_at && !row.last_text ? I18n.get( "chat.deleted" ) : row.last_text;
      rows.push( this.listRow( row.channel , Avatar.el( person , "md" ) , person.display_name , preview , row.unread ) );
    } );
    Dom.swap( Dom.get( "chat-list" ) , ...rows );
  },

  listRow( channel , avatar , name , preview , unread ) {
    const active = channel === this.channel;
    const children = [
      avatar,
      Dom.el( "span" , { class: "chat-list-text" , children: [
        Dom.el( "span" , { class: "d-block text-truncate fw-semibold" , text: name } ),
        Dom.el( "span" , { class: "chat-list-preview text-body-secondary" , text: preview || "" } ),
      ] } ),
    ];
    if ( unread > 0 ) children.push( this.badge( unread ) );
    return Dom.el( "button" , { class: "list-group-item list-group-item-action" + ( active ? " active" : "" ) ,
      attrs: { type: "button" , "aria-current": active ? "true" : "false" } , children: children ,
      on: { click: () => this.select( channel ) } } );
  },

  // Who you could start a conversation with, matching what is typed.
  renderPeople() {
    const typed = Dom.get( "chat-new-search" ).value.trim().toLowerCase();
    const people = Array.from( Avatar.people.values() )
      .filter( ( person ) => person.id !== this.me.id )
      .filter( ( person ) => typed === "" || person.display_name.toLowerCase().includes( typed ) )
      .sort( ( a , b ) => a.display_name.localeCompare( b.display_name ) )
      .slice( 0 , 50 );
    const rows = people.map( ( person ) => Dom.el( "button" , { class: "list-group-item list-group-item-action d-flex align-items-center gap-2" ,
      attrs: { type: "button" } , children: [ Avatar.el( person , "sm" ) , Dom.el( "span" , { class: "text-truncate" , text: person.display_name } ) ] ,
      on: { click: () => this.startWith( person ) } } ) );
    if ( !rows.length ) rows.push( Dom.el( "p" , { class: "text-body-secondary small m-2" , text: I18n.get( "chat.nobody" ) } ) );
    Dom.swap( Dom.get( "chat-people" ) , ...rows );
  },

  dmWith( id ) {
    const low = Math.min( id , this.me.id );
    const high = Math.max( id , this.me.id );
    return "dm:" + low + "-" + high;
  },

  startWith( person ) {
    Dom.show( Dom.get( "chat-new" ) , false );
    this.select( this.dmWith( person.id ) );
  },

  // Opens a conversation from elsewhere (a seat, a name): the Chat screen
  // with that dm.
  message( id ) {
    this.channel = this.dmWith( id );
    this.remember();
    Nav.go( "/chat" );
  },

  remember() {
    try { window.localStorage.setItem( this.storageKey , this.channel ); } catch ( error ) { /* not remembered */ }
  },

  select( channel ) {
    this.channel = channel;
    this.remember();
    this.renderList();
    this.openScreen();
  },

  titleOf( channel ) {
    if ( channel === "global" ) return I18n.get( "chat.global" );
    const row = this.conversations.find( ( conversation ) => conversation.channel === channel );
    if ( row ) return Avatar.name( row.with.id , row.with.display_name );
    const ids = channel.replace( "dm:" , "" ).split( "-" ).map( Number );
    const other = ids[ 0 ] === this.me.id ? ids[ 1 ] : ids[ 0 ];
    return Avatar.name( other );
  },

  openScreen() {
    // A table's chat lives at its table; anything unknown falls back to global.
    if ( !( this.channel === "global" || /^dm:\d+-\d+$/.test( this.channel ) ) ) this.channel = "global";
    this.panel.open( this.channel , this.titleOf( this.channel ) );
  },
};
