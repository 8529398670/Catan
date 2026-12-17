// The island map, drawn as SVG from a game view (js/table.js asks for it).
// The server sends every hex, corner and side with whole-number coordinates
// (X in half hex widths, Y in quarter hex heights), so nothing here works out
// geometry: it scales those and places the pictures, which are all in
// js/art.js. Colors are CSS classes (style.css) or attributes, never inline
// styles.
//
// Board.draw( view , picks ) redraws everything. picks, when set, is
// { kind: "vertex" | "edge" | "hex", spots: [ indexes ] }: those spots are
// highlighted and pressing one calls the onPick given to init.
//
// Zoom and pan change only the viewBox: the wheel and a pinch zoom around
// the pointer, a drag pans, and zoomBy / fit serve the buttons and keys. The
// view survives redraws; reset() goes back to the whole island.
const Board = {
  svg: null,
  onPick: null,
  size: 60,
  ns: "http://www.w3.org/2000/svg",
  fitBox: null,
  zoom: 1,
  center: null,
  minZoom: 0.5,
  maxZoom: 4,
  dragSlop: 6,
  pointers: new Map(),
  dragged: false,
  pinch: 0,
  // What the tiles refer to (Art.defs), made once and kept through redraws.
  defs: null,

  init( svg , onPick ) {
    this.svg = svg;
    this.onPick = onPick;
    svg.addEventListener( "wheel" , ( event ) => {
      event.preventDefault();
      this.zoomAt( event.clientX , event.clientY , Math.exp( -event.deltaY * 0.0015 ) );
    } , { passive: false } );
    svg.addEventListener( "pointerdown" , ( event ) => this.pointerDown( event ) );
    svg.addEventListener( "pointermove" , ( event ) => this.pointerMove( event ) );
    [ "pointerup" , "pointercancel" , "pointerleave" ].forEach( ( type ) => svg.addEventListener( type , ( event ) => this.pointerUp( event ) ) );
    // A drag ends with a click on whatever was under it: that is not a pick.
    svg.addEventListener( "click" , ( event ) => {
      if ( !this.dragged ) return;
      this.dragged = false;
      event.stopPropagation();
      event.preventDefault();
    } , true );
  },

  // ---- zoom and pan --------------------------------------------------------

  reset() {
    this.zoom = 1;
    this.center = null;
    this.applyView();
  },

  fit() { this.reset(); },

  // zoomBy zooms around the middle of the view (the buttons and keys).
  zoomBy( factor ) {
    if ( !this.fitBox ) return;
    const rect = this.svg.getBoundingClientRect();
    this.zoomAt( rect.left + rect.width / 2 , rect.top + rect.height / 2 , factor );
  },

  // toUser is a screen point in board units.
  toUser( clientX , clientY ) {
    const matrix = this.svg.getScreenCTM();
    if ( !matrix ) return null;
    const point = new DOMPoint( clientX , clientY ).matrixTransform( matrix.inverse() );
    return [ point.x , point.y ];
  },

  // zoomAt keeps the board point under the pointer where it is.
  zoomAt( clientX , clientY , factor ) {
    if ( !this.fitBox ) return;
    const point = this.toUser( clientX , clientY );
    const zoom = Math.min( this.maxZoom , Math.max( this.minZoom , this.zoom * factor ) );
    if ( !point || zoom === this.zoom ) return;
    const [ cx , cy ] = this.currentCenter();
    const keep = this.zoom / zoom;
    this.center = [ point[ 0 ] + ( cx - point[ 0 ] ) * keep , point[ 1 ] + ( cy - point[ 1 ] ) * keep ];
    this.zoom = zoom;
    this.applyView();
  },

  currentCenter() {
    const box = this.fitBox;
    return this.center || [ box.x + box.w / 2 , box.y + box.h / 2 ];
  },

  // applyView sets the viewBox from the whole island, the zoom and the
  // center, which may not leave the island.
  applyView() {
    const box = this.fitBox;
    if ( !box ) return;
    let [ cx , cy ] = this.currentCenter();
    cx = Math.min( box.x + box.w , Math.max( box.x , cx ) );
    cy = Math.min( box.y + box.h , Math.max( box.y , cy ) );
    if ( this.center ) this.center = [ cx , cy ];
    const w = box.w / this.zoom;
    const h = box.h / this.zoom;
    this.svg.setAttribute( "viewBox" , [ cx - w / 2 , cy - h / 2 , w , h ].map( ( n ) => n.toFixed( 1 ) ).join( " " ) );
  },

  pointerDown( event ) {
    if ( event.pointerType === "mouse" && event.button !== 0 ) return;
    this.pointers.set( event.pointerId , { x: event.clientX , y: event.clientY , startX: event.clientX , startY: event.clientY } );
    if ( this.pointers.size === 1 ) this.dragged = false;
    if ( this.pointers.size === 2 ) this.pinch = this.pinchDistance();
  },

  pinchDistance() {
    const [ a , b ] = [ ...this.pointers.values() ];
    return Math.hypot( a.x - b.x , a.y - b.y );
  },

  pointerMove( event ) {
    const pointer = this.pointers.get( event.pointerId );
    if ( !pointer ) return;
    const previous = [ pointer.x , pointer.y ];
    pointer.x = event.clientX;
    pointer.y = event.clientY;
    if ( this.pointers.size >= 2 ) {
      const distance = this.pinchDistance();
      const [ a , b ] = [ ...this.pointers.values() ];
      if ( this.pinch > 0 && distance > 0 ) this.zoomAt( ( a.x + b.x ) / 2 , ( a.y + b.y ) / 2 , distance / this.pinch );
      this.pinch = distance;
      this.dragged = true;
      return;
    }
    if ( !this.dragged && Math.hypot( pointer.x - pointer.startX , pointer.y - pointer.startY ) < this.dragSlop ) return;
    if ( !this.dragged ) {
      this.dragged = true;
      this.svg.classList.add( "board-dragging" );
    }
    const from = this.toUser( previous[ 0 ] , previous[ 1 ] );
    const to = this.toUser( pointer.x , pointer.y );
    if ( !from || !to ) return;
    const [ cx , cy ] = this.currentCenter();
    this.center = [ cx + from[ 0 ] - to[ 0 ] , cy + from[ 1 ] - to[ 1 ] ];
    this.applyView();
  },

  pointerUp( event ) {
    if ( !this.pointers.delete( event.pointerId ) ) return;
    if ( this.pointers.size < 2 ) this.pinch = 0;
    if ( this.pointers.size === 0 ) this.svg.classList.remove( "board-dragging" );
  },

  px( x ) { return x * Math.sqrt( 3 ) / 2 * this.size; },
  py( y ) { return y * this.size / 2; },

  // An SVG element with these attributes and children.
  node( tag , attrs , children ) {
    const element = document.createElementNS( this.ns , tag );
    Object.entries( attrs || {} ).forEach( ( [ name , value ] ) => element.setAttribute( name , String( value ) ) );
    ( children || [] ).forEach( ( child ) => element.appendChild( child ) );
    return element;
  },

  text( x , y , value , attrs ) {
    const element = this.node( "text" , Object.assign( { x: x , y: y } , attrs || {} ) );
    element.textContent = value;
    return element;
  },

  points( list ) {
    return list.map( ( [ x , y ] ) => x.toFixed( 1 ) + "," + y.toFixed( 1 ) ).join( " " );
  },

  vertexPoint( board , index ) {
    const vertex = board.vertices[ index ];
    return [ this.px( vertex.x ) , this.py( vertex.y ) ];
  },

  hexCorners( board , hex , scale ) {
    const cx = this.px( hex.x );
    const cy = this.py( hex.y );
    return hex.vertices.map( ( index ) => {
      const [ x , y ] = this.vertexPoint( board , index );
      return [ cx + ( x - cx ) * scale , cy + ( y - cy ) * scale ];
    } );
  },

  draw( view , picks ) {
    const board = view.board;
    if ( !this.defs ) this.defs = Art.defs();
    const layers = {
      defs: this.defs,
      sea: this.node( "rect" , { class: "board-waves" , x: -6000 , y: -6000 , width: 12000 , height: 12000 , fill: "url(#art-waves)" } ),
      shallows: this.node( "g" , { class: "board-shallows" } ),
      beach: this.node( "g" , { class: "board-beach" } ),
      harbors: this.node( "g" ),
      land: this.node( "g" ),
      roads: this.node( "g" ),
      buildings: this.node( "g" ),
      robber: this.node( "g" ),
      picks: this.node( "g" ),
    };
    const seen = {};
    board.hexes.forEach( ( hex , index ) => {
      layers.shallows.appendChild( this.node( "polygon" , { points: this.points( this.hexCorners( board , hex , 1.14 ) ) } ) );
      layers.beach.appendChild( this.node( "polygon" , { points: this.points( this.hexCorners( board , hex , 1.06 ) ) } ) );
      // Each terrain's scenes are dealt out in turn.
      const scene = seen[ hex.terrain ] || 0;
      seen[ hex.terrain ] = scene + 1;
      layers.land.appendChild( this.drawHex( hex , index , scene , index === board.robber ) );
    } );
    board.harbors.forEach( ( harbor ) => layers.harbors.appendChild( this.drawHarbor( board , harbor ) ) );
    board.edges.forEach( ( edge ) => {
      if ( edge.owner >= 0 ) layers.roads.appendChild( this.drawRoad( board , edge , view.players[ edge.owner ].color ) );
    } );
    board.vertices.forEach( ( vertex , index ) => {
      if ( vertex.owner >= 0 ) layers.buildings.appendChild( this.drawBuilding( board , index , vertex.city , view.players[ vertex.owner ].color ) );
    } );
    if ( board.robber >= 0 ) layers.robber.appendChild( this.drawRobber( board.hexes[ board.robber ] ) );
    if ( picks ) this.drawPicks( board , picks , layers.picks );

    const xs = board.vertices.map( ( vertex ) => this.px( vertex.x ) ).concat( board.harbors.map( ( harbor ) => this.px( harbor.x ) ) );
    const ys = board.vertices.map( ( vertex ) => this.py( vertex.y ) ).concat( board.harbors.map( ( harbor ) => this.py( harbor.y ) ) );
    // The harbor ships (a third) past their points, and a little sea around them.
    const pad = this.size * 0.45;
    const left = Math.min( ...xs ) - pad;
    const top = Math.min( ...ys ) - pad;
    this.fitBox = { x: left , y: top , w: Math.max( ...xs ) + pad - left , h: Math.max( ...ys ) + pad - top };
    this.applyView();
    this.svg.classList.toggle( "board-picking" , Boolean( picks ) );
    while ( this.svg.firstChild ) this.svg.removeChild( this.svg.firstChild );
    Object.values( layers ).forEach( ( layer ) => this.svg.appendChild( layer ) );
  },

  hexLabel( hex ) {
    return I18n.get( "game.board.hex" )
      .replace( "{terrain}" , () => I18n.get( "game.terrain." + hex.terrain ) )
      .replace( "{number}" , hex.number ? String( hex.number ) : "" ).trim();
  },

  // A picture from js/art.js, moved to x, y.
  place( markup , x , y , attrs , more ) {
    return Art.group( markup , Object.assign( { transform: `translate(${x.toFixed( 2 )} ${y.toFixed( 2 )})${more || ""}` } , attrs || {} ) );
  },

  titled( element , text ) {
    const title = this.node( "title" );
    title.textContent = text;
    element.insertBefore( title , element.firstChild );
    return element;
  },

  // The tile and, in its exact middle, the number.
  drawHex( hex , index , scene , robbed ) {
    const name = hex.terrain + "-" + ( scene % Art.scenes( hex.terrain ) );
    const picture = robbed ? Art.tile( hex.terrain , scene , Boolean( hex.number ) ) : `<use href="#art-${name}"/>`;
    const group = this.place( picture + ( hex.number ? Art.token( hex.number ) : "" ) ,
      this.px( hex.x ) , this.py( hex.y ) , { class: "hex" , "data-hex": index } );
    return this.titled( group , this.hexLabel( hex ) );
  },

  // A ship off the coast, with a pier to each of the two corners that use it.
  drawHarbor( board , harbor ) {
    const x = this.px( harbor.x );
    const y = this.py( harbor.y );
    const edge = board.edges[ harbor.edge ];
    const name = harbor.resource < 0 ? "" : Table.resourceName( harbor.resource );
    const group = this.node( "g" , { class: "harbor" } );
    [ edge.a , edge.b ].forEach( ( index ) => {
      const [ vx , vy ] = this.vertexPoint( board , index );
      group.appendChild( this.node( "line" , { class: "harbor-pier" , x1: x , y1: y , x2: vx , y2: vy } ) );
    } );
    group.appendChild( this.place( Art.harbor( name ) , x , y , { class: "harbor-ship" } ) );
    return this.titled( group , name ? I18n.get( "game.board.harbor" ) + " " + I18n.get( "game.resources." + name ) : I18n.get( "game.board.harbor_any" ) );
  },

  // Where a road could go, as a line between its corners (the picks).
  roadEnds( board , edge ) {
    const [ ax , ay ] = this.vertexPoint( board , edge.a );
    const [ bx , by ] = this.vertexPoint( board , edge.b );
    const cut = 0.16;
    return { x1: ax + ( bx - ax ) * cut , y1: ay + ( by - ay ) * cut , x2: bx + ( ax - bx ) * cut , y2: by + ( ay - by ) * cut };
  },

  // Half the size of what stands on a corner; 0 for nothing.
  cornerSize( board , index ) {
    const vertex = board.vertices[ index ];
    if ( vertex.owner < 0 ) return 0;
    return vertex.city ? Art.cityHalf : Art.settlementHalf;
  },

  // A road fills the side it is on, centered between whatever stands at its
  // two ends, so it never runs under a building.
  drawRoad( board , edge , color ) {
    const [ ax , ay ] = this.vertexPoint( board , edge.a );
    const [ bx , by ] = this.vertexPoint( board , edge.b );
    const full = Math.hypot( bx - ax , by - ay );
    const along = [ ( bx - ax ) / full , ( by - ay ) / full ];
    const from = Art.roadStart( along , this.cornerSize( board , edge.a ) );
    const to = full - Art.roadStart( along , this.cornerSize( board , edge.b ) );
    const middle = ( from + to ) / 2;
    // Turned so its light side is always the upper one.
    let angle = Math.atan2( along[ 1 ] , along[ 0 ] ) * 180 / Math.PI;
    if ( angle > 90 ) angle -= 180;
    if ( angle <= -90 ) angle += 180;
    return this.place( Art.road( to - from , color ) , ax + along[ 0 ] * middle , ay + along[ 1 ] * middle , { class: "road" } , ` rotate(${angle.toFixed( 2 )})` );
  },

  // Centered on its corner.
  drawBuilding( board , index , city , color ) {
    const [ x , y ] = this.vertexPoint( board , index );
    return this.place( city ? Art.city( color ) : Art.settlement( color ) , x , y , { class: "building" } );
  },

  // The bandit stands above the number, or in the middle of a hex without one.
  drawRobber( hex ) {
    const x = this.px( hex.x );
    const y = this.py( hex.y );
    const figure = hex.number
      ? this.place( Art.robber() , x + Art.robberBox.x , y + Art.robberBox.y , { class: "robber" } )
      : this.place( Art.robber() , x , y , { class: "robber" } , " scale(1.35)" );
    return this.titled( figure , I18n.get( "game.pieces.robber" ) );
  },

  drawPicks( board , picks , layer ) {
    picks.spots.forEach( ( index ) => {
      let element;
      let label;
      if ( picks.kind === "vertex" ) {
        const [ x , y ] = this.vertexPoint( board , index );
        element = this.node( "circle" , { class: "pick pick-vertex" , cx: x , cy: y , r: this.size * 0.17 } );
        label = I18n.get( "game.board.vertex" ).replace( "{n}" , String( index ) );
      } else if ( picks.kind === "edge" ) {
        element = this.node( "line" , Object.assign( { class: "pick pick-edge" } , this.roadEnds( board , board.edges[ index ] ) ) );
        label = I18n.get( "game.board.edge" ).replace( "{n}" , String( index ) );
      } else {
        const hex = board.hexes[ index ];
        element = this.node( "polygon" , { class: "pick pick-hex" , points: this.points( this.hexCorners( board , hex , 0.9 ) ) } );
        label = this.hexLabel( hex );
      }
      element.setAttribute( "tabindex" , "0" );
      element.setAttribute( "role" , "button" );
      element.setAttribute( "aria-label" , label );
      const choose = () => this.onPick( picks.kind , index );
      element.addEventListener( "click" , choose );
      element.addEventListener( "keydown" , ( event ) => {
        if ( event.key === "Enter" || event.key === " " ) {
          event.preventDefault();
          choose();
        }
      } );
      layer.appendChild( element );
    } );
  },
};
