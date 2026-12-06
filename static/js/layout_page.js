// The Table layout screen (/table-layout): the layout js/layout.js keeps in
// the account, edited away from any game on a sketch of the table.
//
// Every change goes through Layout's own methods (move, setMode, setPreset,
// resize, ...), so the table, the localStorage cache and the account all
// follow, and a change made at a table shows here: Layout sends
// "play-layout" after each one and this screen redraws from Layout.state.
//
// The sketch is drag and drop; the list under it does the same with a menu
// per panel, for a keyboard or a phone.
const LayoutPage = {
  view: "table-layout",
  dragging: null,

  init() {
    this.sketch = Dom.get( "layout-page-sketch" );
    Dom.get( "layout-page-preset" ).addEventListener( "change" , ( event ) => Layout.setPreset( event.target.value ) );
    Dom.get( "layout-page-reset" ).addEventListener( "click" , () => Layout.reset() );
    Dom.get( "layout-page-autohide" ).addEventListener( "change" , ( event ) => Layout.setAutohide( event.target.checked ) );
    Dom.get( "layout-page-side-hidden" ).addEventListener( "change" , ( event ) => Layout.setSideHidden( event.target.checked ) );
    window.addEventListener( "play-layout" , () => this.renderIfShown() );
    window.addEventListener( "nav" , () => {
      if ( Nav.current() === this.view ) this.render();
      else Layout.flush();
    } );
    this.wireDrag();
  },

  renderIfShown() {
    if ( Nav.current() === this.view ) this.render();
  },

  render() {
    if ( !Layout.state ) return;
    const state = Layout.state;
    const select = Dom.get( "layout-page-preset" );
    select.replaceChildren( ...Layout.presetNames.map( ( name ) => {
      let text = I18n.get( "play.layout.presets." + name );
      if ( name === state.preset && state.custom ) text += " (" + I18n.get( "play.layout.custom" ).toLowerCase() + ")";
      const option = Dom.el( "option" , { text: text , attrs: { value: name } } );
      option.selected = name === state.preset;
      return option;
    } ) );
    Dom.get( "layout-page-autohide" ).checked = state.autohide;
    Dom.get( "layout-page-side-hidden" ).checked = state.side_hidden;
    Dom.all( "[data-lp-zone]" , this.sketch ).forEach( ( element ) => this.drawZone( element ) );
    this.drawList();
  },

  chip( key ) {
    const piece = Layout.isPiece( key );
    return Dom.el( "span" , {
      class: "lp-chip badge rounded-pill " + ( piece ? "lp-chip-piece" : "lp-chip-panel" ) ,
      attrs: { draggable: "true" , "data-lp-drag": key , "data-lp-key": key , title: I18n.get( "play.layout.drag" ) } ,
      children: [ Layout.icon( key ) , Dom.el( "span" , { text: " " + Layout.label( key ) } ) ] ,
    } );
  },

  drawZone( element ) {
    const zone = element.getAttribute( "data-lp-zone" );
    const config = Layout.state.zones[ zone ];
    const keys = config.panels;
    const head = Dom.el( "div" , { class: "lp-zone-head d-flex flex-wrap align-items-center gap-2" ,
      children: [ Dom.el( "span" , { class: "lp-zone-label me-auto small fw-semibold text-uppercase" , text: Layout.zoneLabel( zone ) } ) ] } );
    const rule = Layout.sized[ zone ];
    if ( rule ) {
      element.style.setProperty( "--lp-size" , config[ rule.key ] + "px" );
      head.appendChild( this.modeGroup( zone , config.mode ) );
    }
    const children = [ head ];
    const body = Dom.el( "div" , { class: "lp-zone-body d-flex flex-wrap gap-1" } );
    if ( keys.length === 0 ) {
      body.appendChild( Dom.el( "span" , { class: "lp-zone-hint small text-body-secondary" ,
        text: I18n.get( zone === "hidden" ? "play.layout.hide_here" : "layout_page.drop_here" ) } ) );
    }
    keys.forEach( ( key ) => body.appendChild( this.chip( key ) ) );
    children.push( body );
    if ( rule ) children.push( this.sizeControl( zone , rule , config[ rule.key ] ) );
    element.classList.toggle( "lp-zone-empty" , keys.length === 0 );
    element.replaceChildren( ...children );
  },

  modeGroup( zone , mode ) {
    const group = Dom.el( "div" , { class: "btn-group btn-group-sm" ,
      attrs: { role: "group" , "aria-label": I18n.get( "play.layout.zone_mode" ) + ": " + Layout.zoneLabel( zone ) } } );
    [ "tabs" , "stack" ].forEach( ( each ) => {
      const on = each === mode;
      const button = Dom.el( "button" , { class: "btn btn-outline-primary" + ( on ? " active" : "" ) , text: I18n.get( "play.layout." + each ) ,
        attrs: { type: "button" , "aria-pressed": String( on ) } } );
      button.addEventListener( "click" , () => { if ( !on ) Layout.setMode( zone , each ); } );
      group.appendChild( button );
    } );
    return group;
  },

  // A slider for a zone's width or height: it follows the drag, and saves
  // when let go.
  sizeControl( zone , rule , value ) {
    const id = "layout-page-size-" + zone;
    const output = Dom.el( "span" , { class: "small text-body-secondary" , text: value + " px" } );
    const label = Dom.el( "label" , { class: "small mb-0" , attrs: { for: id } ,
      text: I18n.get( "layout_page." + rule.key ) } );
    const input = Dom.el( "input" , { class: "form-range lp-size" , attrs: { id: id , type: "range" ,
      min: String( rule.min ) , max: String( rule.max ) , step: String( Layout.step ) , value: String( value ) } } );
    input.addEventListener( "input" , () => {
      Layout.setSize( zone , input.value );
      const now = Layout.state.zones[ zone ][ rule.key ];
      Dom.text( output , now + " px" );
      input.closest( "[data-lp-zone]" ).style.setProperty( "--lp-size" , now + "px" );
    } );
    input.addEventListener( "change" , () => Layout.resize( zone , input.value ) );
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
