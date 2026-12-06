// The Table layout screen (/table-layout): the layout js/layout.js keeps in
// the account, edited away from any game on a sketch of the table.
//
// Every change goes through Layout's own methods (move, setMode, setPreset,
// resize, ...), so the table, the localStorage cache and the account all
// follow, and a change made at a table shows here: Layout sends
// "play-layout" after each one and this screen redraws from Layout.state.
//
// The sketch is drag and drop, with an Add menu per zone; the list under it
// does the same with a menu per panel, for a keyboard or a phone.
//
// Named layouts are kept, renamed, shared and deleted in the card above the
// sketch. A share link (/table-layout#layout=...) is held in localStorage as
// soon as the page loads, so it survives signing in first; the next time this
// screen opens it shows the shared layout in the sketch until the person
// keeps it (it joins their named layouts and is put in use) or dismisses it.
const LayoutPage = {
  view: "table-layout",
  dragging: null,
  importKey: "layout-import",
  // A share link older than this, still waiting, is dropped.
  importMaxAge: 24 * 60 * 60 * 1000,
  preview: null,

  init() {
    this.sketch = Dom.get( "layout-page-sketch" );
    Dom.get( "layout-page-preset" ).addEventListener( "change" , ( event ) => {
      event.target.blur();
      Layout.choose( event.target.value );
    } );
    Dom.get( "layout-page-reset" ).addEventListener( "click" , () => Layout.reset() );
    Dom.get( "layout-page-autohide" ).addEventListener( "change" , ( event ) => {
      Layout.change( "undo.layout" , () => Layout.setAutohide( event.target.checked ) );
    } );
    Dom.get( "layout-page-side-hidden" ).addEventListener( "change" , ( event ) => {
      Layout.change( "undo.layout" , () => Layout.setSideHidden( event.target.checked ) );
    } );
    Dom.get( "layout-page-resizable" ).addEventListener( "change" , ( event ) => Layout.setResizable( event.target.checked ) );
    Dom.get( "layout-page-reset-sizes" ).addEventListener( "click" , () => Layout.resetSizes() );
    Dom.get( "layout-page-save-as" ).addEventListener( "click" , () => this.onSaveAs() );
    Dom.get( "layout-page-update" ).addEventListener( "click" , () => Layout.updateSaved() );
    Dom.get( "layout-page-share-current" ).addEventListener( "click" , () => this.share( null ) );
    Dom.get( "layout-page-import-use" ).addEventListener( "click" , () => this.keepImport() );
    Dom.get( "layout-page-import-cancel" ).addEventListener( "click" , () => this.dropImport() );
    window.addEventListener( "play-layout" , () => this.renderIfShown() );
    window.addEventListener( "nav" , () => {
      if ( Nav.current() === this.view ) this.render();
      else {
        Layout.flush();
        // Signed in from a share link that landed somewhere else: come here.
        if ( this.pending() ) Nav.show( this.view );
      }
    } );
    this.wireDrag();
  },

  // ---- Share links ----

  // Runs as the file loads, before Nav reads the address: the #layout= part
  // is put away and taken off the address bar.
  catchLink() {
    const match = /^#layout=([A-Za-z0-9_-]+)$/.exec( window.location.hash );
    if ( !match ) return;
    try {
      window.localStorage.setItem( this.importKey , JSON.stringify( { code: match[ 1 ] , at: Date.now() } ) );
    } catch ( error ) { /* storage blocked: it is still read below, this once */ }
    this.linkCode = match[ 1 ];
    window.history.replaceState( null , "" , window.location.pathname + window.location.search );
  },

  pending() {
    let code = this.linkCode || null;
    try {
      const saved = JSON.parse( window.localStorage.getItem( this.importKey ) );
      if ( saved && saved.code && Date.now() - saved.at < this.importMaxAge ) code = saved.code;
      else if ( saved ) window.localStorage.removeItem( this.importKey );
    } catch ( error ) { /* storage blocked or not JSON */ }
    if ( !code ) return null;
    const shared = Layout.readShared( code );
    if ( !shared ) this.forgetImport();
    return shared;
  },

  forgetImport() {
    this.linkCode = null;
    this.preview = null;
    try {
      window.localStorage.removeItem( this.importKey );
    } catch ( error ) { /* storage blocked */ }
  },

  keepImport() {
    const shared = this.pending();
    this.forgetImport();
    if ( !shared ) {
      this.render();
      return;
    }
    try {
      Layout.saveAs( shared.name , shared.layout );
      Dom.toast( I18n.get( "layout_page.import_done" ).replace( "{name}" , () => shared.name ) , "ok" );
    } catch ( error ) {
      Dom.toast( error.message , "error" );
    }
    this.render();
  },

  dropImport() {
    this.forgetImport();
    this.render();
  },

  async share( id ) {
    const link = Layout.shareLink( id );
    try {
      await navigator.clipboard.writeText( link );
      Dom.toast( I18n.get( "layout_page.share_copied" ) , "ok" );
    } catch ( error ) {
      // No clipboard (not https, or refused): show the link to copy by hand.
      await Dom.form( {
        title: I18n.get( "layout_page.share_title" ),
        fields: [ { name: "link" , label: I18n.get( "layout_page.share_label" ) , value: link } ],
        submit: I18n.get( "layout_page.share_done" ),
        save: () => true,
      } );
    }
  },

  // ---- Named layouts ----

  async onSaveAs() {
    await Dom.form( {
      title: I18n.get( "layout_page.save_as" ),
      fields: [ { name: "name" , label: I18n.get( "layout_page.name_label" ) , required: true , maxLength: Layout.nameMax ,
        value: Layout.state.from ? "" : Layout.currentName() } ],
      submit: I18n.get( "ui.save" ),
      save: ( values ) => {
        Layout.saveAs( values.name );
        return true;
      },
    } );
  },

  async onRename( entry ) {
    await Dom.form( {
      title: I18n.get( "layout_page.rename" ),
      fields: [ { name: "name" , label: I18n.get( "layout_page.name_label" ) , required: true , maxLength: Layout.nameMax , value: entry.name } ],
      save: ( values ) => {
        Layout.renameSaved( entry.id , values.name );
        return true;
      },
    } );
  },

  // Deleting is undoable (Ctrl+Z, or the toast's button), so it does not ask.
  onDelete( entry ) {
    Layout.deleteSaved( entry.id );
    Undo.offer( I18n.get( "undo.layout_deleted" ).replace( /^./ , ( first ) => first.toUpperCase() ) + ": " + entry.name , "undo" );
  },

  drawSaved() {
    const state = Layout.state;
    const current = Layout.savedOf( state.from );
    const update = Dom.get( "layout-page-update" );
    Dom.show( update , Boolean( current && state.custom ) );
    if ( current ) Dom.text( Dom.get( "layout-page-update-text" ) , I18n.get( "layout_page.update" ).replace( "{name}" , () => current.name ) );
    const list = Dom.get( "layout-page-saved" );
    if ( state.saved.length === 0 ) {
      list.replaceChildren( Dom.el( "li" , { class: "list-group-item small text-body-secondary" , text: I18n.get( "layout_page.saved_none" ) } ) );
      return;
    }
    list.replaceChildren( ...state.saved.map( ( entry ) => {
      const inUse = entry.id === state.from;
      const button = ( icon , key , run , tone ) => {
        const element = Dom.el( "button" , { class: "btn btn-sm " + ( tone || "btn-outline-secondary" ) , attrs: { type: "button" , title: I18n.get( key ) , "aria-label": I18n.get( key ) + ": " + entry.name } ,
          children: [ Dom.el( "i" , { class: "bi " + icon , attrs: { "aria-hidden": "true" } } ) ] } );
        element.addEventListener( "click" , run );
        return element;
      };
      const use = Dom.el( "button" , { class: "btn btn-sm " + ( inUse ? "btn-primary" : "btn-outline-primary" ) , text: I18n.get( inUse ? "layout_page.in_use" : "layout_page.use" ) ,
        attrs: { type: "button" , "aria-label": I18n.get( "layout_page.use" ) + ": " + entry.name } } );
      use.disabled = inUse && !state.custom;
      use.addEventListener( "click" , () => Layout.useSaved( entry.id ) );
      return Dom.el( "li" , { class: "list-group-item d-flex flex-wrap align-items-center gap-2" + ( inUse ? " lp-saved-current" : "" ) , attrs: { "data-key": entry.id } , children: [
        Dom.el( "i" , { class: "bi " + ( inUse ? "bi-bookmark-check-fill" : "bi-bookmark" ) , attrs: { "aria-hidden": "true" } } ) ,
        Dom.el( "span" , { class: "me-auto text-truncate" , text: entry.name } ) ,
        use ,
        button( "bi-link-45deg" , "layout_page.share" , () => this.share( entry.id ) ) ,
        button( "bi-pencil" , "layout_page.rename" , () => this.onRename( entry ) ) ,
        button( "bi-trash" , "layout_page.delete" , () => this.onDelete( entry ) , "btn-outline-danger" ) ,
      ] } );
    } ) );
  },

  renderIfShown() {
    if ( Nav.current() === this.view ) this.render();
  },

  render() {
    if ( !Layout.state ) return;
    const state = Layout.state;
    const shared = this.pending();
    this.preview = shared ? Layout.normalize( shared.layout ) : null;
    const banner = Dom.get( "layout-page-import" );
    Dom.show( banner , Boolean( shared ) );
    if ( shared ) Dom.text( Dom.get( "layout-page-import-text" ) , I18n.get( "layout_page.import_text" ).replace( "{name}" , () => shared.name ) );
    Dom.get( "table-layout-panel" ).classList.toggle( "lp-previewing" , Boolean( shared ) );
    Layout.fillChooser( Dom.get( "layout-page-preset" ) );
    Dom.get( "layout-page-autohide" ).checked = state.autohide;
    Dom.get( "layout-page-side-hidden" ).checked = state.side_hidden;
    Dom.get( "layout-page-resizable" ).checked = state.resizable;
    Dom.all( "[data-lp-zone]" , this.sketch ).forEach( ( element ) => this.drawZone( element ) );
    this.drawList();
    this.drawSaved();
  },

  // What the sketch shows: a shared layout being previewed, or the person's.
  shown() {
    return this.preview || Layout.state;
  },

  chip( key ) {
    const piece = Layout.isPiece( key );
    const attrs = { "data-lp-key": key };
    if ( !this.preview ) Object.assign( attrs , { draggable: "true" , "data-lp-drag": key , title: I18n.get( "play.layout.drag" ) } );
    return Dom.el( "span" , {
      class: "lp-chip badge rounded-pill " + ( piece ? "lp-chip-piece" : "lp-chip-panel" ) ,
      attrs: attrs ,
      children: [ Layout.icon( key ) , Dom.el( "span" , { text: " " + Layout.label( key ) } ) ] ,
    } );
  },

  drawZone( element ) {
    const zone = element.getAttribute( "data-lp-zone" );
    const state = this.shown();
    const readOnly = Boolean( this.preview );
    const config = state.zones[ zone ];
    const keys = config.panels;
    const head = Dom.el( "div" , { class: "lp-zone-head d-flex flex-wrap align-items-center gap-2" ,
      children: [ Dom.el( "span" , { class: "lp-zone-label me-auto small fw-semibold text-uppercase" , text: Layout.zoneLabel( zone ) } ) ] } );
    const rule = Layout.sized[ zone ];
    if ( rule ) {
      element.style.setProperty( "--lp-size" , config[ rule.key ] + "px" );
      const mode = Layout.modeChooser( zone , state , readOnly );
      if ( mode ) head.appendChild( mode );
    }
    head.appendChild( Layout.addButton( zone , state , readOnly ) );
    const children = [ head ];
    const body = Dom.el( "div" , { class: "lp-zone-body d-flex flex-wrap gap-1" } );
    if ( keys.length === 0 ) {
      body.appendChild( Dom.el( "span" , { class: "lp-zone-hint small text-body-secondary" ,
        text: I18n.get( zone === "hidden" ? "play.layout.hide_here" : "layout_page.drop_here" ) } ) );
    }
    keys.forEach( ( key ) => body.appendChild( this.chip( key ) ) );
    children.push( body );
    if ( rule ) children.push( this.sizeControl( zone , rule , config[ rule.key ] , readOnly ) );
    element.classList.toggle( "lp-zone-empty" , keys.length === 0 );
    element.replaceChildren( ...children );
  },

  // A slider for a zone's width or height: it follows the drag, and saves
  // when let go.
  sizeControl( zone , rule , value , readOnly ) {
    const id = "layout-page-size-" + zone;
    const output = Dom.el( "span" , { class: "small text-body-secondary" , text: value + " px" } );
    const label = Dom.el( "label" , { class: "small mb-0" , attrs: { for: id } ,
      text: I18n.get( "layout_page." + rule.key ) } );
    const input = Dom.el( "input" , { class: "form-range lp-size" , attrs: { id: id , type: "range" ,
      min: String( rule.min ) , max: String( rule.max ) , step: String( Layout.step ) , value: String( value ) } } );
    input.disabled = Boolean( readOnly );
    input.addEventListener( "input" , () => {
      Layout.setSize( zone , input.value );
      const now = Layout.state.zones[ zone ][ rule.key ];
      Dom.text( output , now + " px" );
      input.closest( "[data-lp-zone]" ).style.setProperty( "--lp-size" , now + "px" );
    } );
    input.addEventListener( "change" , () => {
      input.blur();
      Layout.resize( zone , input.value );
    } );
    return Dom.el( "div" , { class: "lp-size-row d-flex align-items-center gap-2" , children: [ label , input , output ] } );
  },

  // The same moves without dragging: a menu of zones per panel and piece.
  drawList() {
    const row = ( key ) => Dom.el( "li" , { class: "d-flex align-items-center gap-2" , children: [
      Layout.icon( key ) ,
      Dom.el( "span" , { class: "me-auto text-truncate small" , text: Layout.label( key ) } ) ,
      Layout.select( key ) ,
    ] } );
    const heading = ( key ) => Dom.el( "li" , { class: "small fw-semibold text-body-secondary text-uppercase mt-2" , text: I18n.get( key ) } );
    Dom.get( "layout-page-list" ).replaceChildren(
      heading( "play.layout.group_panels" ) ,
      ...Layout.panelNames.filter( ( key ) => !Layout.isPiece( key ) ).map( row ) ,
      heading( "play.layout.group_pieces" ) ,
      ...Layout.panelNames.filter( ( key ) => Layout.isPiece( key ) ).map( row ) );
  },

  // Its own attributes (data-lp-*), so the table's drag and drop in
  // js/layout.js never sees these drags, nor this screen the table's.
  wireDrag() {
    const clear = () => Dom.all( ".lp-drop-over" , this.sketch ).forEach( ( element ) => element.classList.remove( "lp-drop-over" ) );
    const zoneAt = ( event ) => {
      const target = event.target.closest && event.target.closest( "[data-lp-zone]" );
      if ( !target || !this.sketch.contains( target ) ) return null;
      return Layout.allowed( this.dragging , target.getAttribute( "data-lp-zone" ) ) ? target : null;
    };
    this.sketch.addEventListener( "dragstart" , ( event ) => {
      const source = event.target.closest && event.target.closest( "[data-lp-drag]" );
      if ( !source ) return;
      this.dragging = source.getAttribute( "data-lp-drag" );
      event.dataTransfer.setData( "text/plain" , this.dragging );
      event.dataTransfer.effectAllowed = "move";
      this.sketch.classList.add( "lp-dragging" );
      // Where it could go lights up; where it cannot is dimmed.
      Dom.all( "[data-lp-zone]" , this.sketch ).forEach( ( element ) => {
        element.classList.toggle( "lp-drop-no" , !Layout.allowed( this.dragging , element.getAttribute( "data-lp-zone" ) ) );
      } );
    } );
    this.sketch.addEventListener( "dragend" , () => {
      this.dragging = null;
      this.sketch.classList.remove( "lp-dragging" );
      Dom.all( ".lp-drop-no" , this.sketch ).forEach( ( element ) => element.classList.remove( "lp-drop-no" ) );
      clear();
    } );
    this.sketch.addEventListener( "dragover" , ( event ) => {
      if ( this.dragging === null ) return;
      clear();
      const target = zoneAt( event );
      if ( !target ) return;
      event.preventDefault();
      event.dataTransfer.dropEffect = "move";
      target.classList.add( "lp-drop-over" );
    } );
    this.sketch.addEventListener( "drop" , ( event ) => {
      if ( this.dragging === null ) return;
      const target = zoneAt( event );
      if ( !target ) return;
      event.preventDefault();
      const key = this.dragging;
      const next = event.target.closest( "[data-lp-key]" );
      const before = next && target.contains( next ) && next.getAttribute( "data-lp-key" ) !== key ? next.getAttribute( "data-lp-key" ) : null;
      this.dragging = null;
      clear();
      Layout.move( key , target.getAttribute( "data-lp-zone" ) , before );
    } );
  },
};

LayoutPage.catchLink();
