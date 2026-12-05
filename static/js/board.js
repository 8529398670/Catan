// The island map, drawn as SVG from a game view (js/table.js asks for it).
// The server sends every hex, corner and side with whole-number coordinates
// (X in half hex widths, Y in quarter hex heights), so nothing here works out
// geometry: it scales those and draws. Colors are CSS classes (style.css),
// never inline styles.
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
    const layers = {
      sea: this.node( "g" , { class: "board-sea" } ),
      land: this.node( "g" ),
      harbors: this.node( "g" ),
      roads: this.node( "g" ),
      buildings: this.node( "g" ),
      robber: this.node( "g" ),
      picks: this.node( "g" ),
    };
    board.hexes.forEach( ( hex , index ) => {
      layers.sea.appendChild( this.node( "polygon" , { class: "sea" , points: this.points( this.hexCorners( board , hex , 1.42 ) ) } ) );
      layers.land.appendChild( this.drawHex( board , hex , index ) );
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
    // The harbor discs (0.3) past their points, and a little sea around them.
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

  drawHex( board , hex , index ) {
    const cx = this.px( hex.x );
    const cy = this.py( hex.y );
    const group = this.node( "g" , { class: "hex" , "data-hex": index } );
    const title = this.node( "title" );
    title.textContent = this.hexLabel( hex );
    group.appendChild( title );
    group.appendChild( this.node( "polygon" , { class: "terrain terrain-" + hex.terrain , points: this.points( this.hexCorners( board , hex , 0.97 ) ) } ) );
    group.appendChild( this.text( cx , cy - this.size * 0.42 , I18n.get( "game.icons." + hex.terrain ) , { class: "hex-icon" , "aria-hidden": "true" } ) );
    if ( hex.number ) {
      const red = hex.number === 6 || hex.number === 8;
      const ty = cy + this.size * 0.12;
      group.appendChild( this.node( "circle" , { class: "token" , cx: cx , cy: ty , r: this.size * 0.31 } ) );
      group.appendChild( this.text( cx , ty - this.size * 0.04 , String( hex.number ) , { class: "token-number" + ( red ? " token-red" : "" ) } ) );
      const pips = 6 - Math.abs( 7 - hex.number );
      for ( let i = 0; i < pips; i++ ) {
        const x = cx + ( i - ( pips - 1 ) / 2 ) * this.size * 0.075;
        group.appendChild( this.node( "circle" , { class: "token-pip" + ( red ? " token-red" : "" ) , cx: x , cy: ty + this.size * 0.19 , r: this.size * 0.026 } ) );
      }
    }
    return group;
  },

  drawHarbor( board , harbor ) {
    const x = this.px( harbor.x );
    const y = this.py( harbor.y );
    const edge = board.edges[ harbor.edge ];
    const group = this.node( "g" , { class: "harbor" } );
    [ edge.a , edge.b ].forEach( ( index ) => {
      const [ vx , vy ] = this.vertexPoint( board , index );
      group.appendChild( this.node( "line" , { class: "harbor-pier" , x1: x , y1: y , x2: vx , y2: vy } ) );
    } );
    const any = harbor.resource < 0;
    const title = this.node( "title" );
    title.textContent = any ? I18n.get( "game.board.harbor_any" )
      : I18n.get( "game.board.harbor" ) + " " + I18n.get( "game.resources." + Table.resourceName( harbor.resource ) );
    group.appendChild( title );
    group.appendChild( this.node( "circle" , { class: "harbor-disc" , cx: x , cy: y , r: this.size * 0.3 } ) );
    if ( any ) {
      group.appendChild( this.text( x , y + this.size * 0.02 , I18n.get( "game.board.harbor_any" ) , { class: "harbor-rate" } ) );
    } else {
      group.appendChild( this.text( x , y - this.size * 0.08 , I18n.get( "game.icons." + Table.resourceName( harbor.resource ) ) , { class: "harbor-icon" } ) );
      group.appendChild( this.text( x , y + this.size * 0.16 , I18n.get( "game.board.harbor" ) , { class: "harbor-rate harbor-rate-small" } ) );
    }
    return group;
  },

  // A road stops short of each corner so the buildings sit clear of it.
  roadEnds( board , edge ) {
    const [ ax , ay ] = this.vertexPoint( board , edge.a );
    const [ bx , by ] = this.vertexPoint( board , edge.b );
    const cut = 0.16;
    return { x1: ax + ( bx - ax ) * cut , y1: ay + ( by - ay ) * cut , x2: bx + ( ax - bx ) * cut , y2: by + ( ay - by ) * cut };
  },

  drawRoad( board , edge , color ) {
    const ends = this.roadEnds( board , edge );
    return this.node( "g" , { class: "road" } , [
      this.node( "line" , Object.assign( { class: "road-outline" } , ends ) ),
      this.node( "line" , Object.assign( { class: "road-fill seat-stroke-" + color } , ends ) ),
    ] );
  },

  drawBuilding( board , index , city , color ) {
    const [ x , y ] = this.vertexPoint( board , index );
    const s = this.size * 0.17;
    const shape = city
      ? [ [ -1.5 , 0.9 ] , [ 1.5 , 0.9 ] , [ 1.5 , -0.4 ] , [ 0.2 , -0.4 ] , [ 0.2 , -0.9 ] , [ -0.65 , -1.6 ] , [ -1.5 , -0.9 ] ]
      : [ [ -0.95 , 0.85 ] , [ 0.95 , 0.85 ] , [ 0.95 , -0.25 ] , [ 0 , -1.05 ] , [ -0.95 , -0.25 ] ];
    return this.node( "polygon" , {
      class: "building seat-fill-" + color ,
      points: this.points( shape.map( ( [ dx , dy ] ) => [ x + dx * s , y + dy * s ] ) ),
    } );
  },

  // The bandit: a hooded figure standing to the left of the number.
  drawRobber( hex ) {
    const x = this.px( hex.x ) - this.size * 0.5;
    const y = this.py( hex.y ) + this.size * 0.1;
    const s = this.size * 0.13;
    const title = this.node( "title" );
    title.textContent = I18n.get( "game.pieces.robber" );
    return this.node( "g" , { class: "robber" } , [
      title,
      this.node( "path" , { d: `M ${x - s * 1.3} ${y + s * 2} Q ${x} ${y - s * 0.5} ${x + s * 1.3} ${y + s * 2} Z` } ),
      this.node( "circle" , { cx: x , cy: y - s * 0.3 , r: s * 0.85 } ),
    ] );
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
