// The island map, drawn as SVG from a game view (js/table.js asks for it).
// The server sends every hex, corner and side with whole-number coordinates
// (X in half hex widths, Y in quarter hex heights), so nothing here works out
// geometry: it scales those and places the pictures, which are all in
// js/art.js and, for the sea maps, js/art_sea.js. Colors are CSS classes
// (style.css) or attributes, never inline styles.
//
// Board.draw( view , picks ) redraws everything. picks, when set, is a list of
// { kind: "vertex" | "edge" | "hex" , act , spots: [ indexes ] }: those spots
// are highlighted and pressing one calls the onPick given to init with act
// and the index.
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

  // What the last drawing held, by spot, so the next can mark what changed.
  drawn: null,
  // Set by Table for one drawing: mark the pieces new since the last one.
  flash: false,

  draw( view , picks ) {
    const board = view.board;
    const before = this.flash ? this.drawn : null;
    this.flash = false;
    const now = { edges: board.edges.map( ( edge ) => edge.owner + ":" + edge.kind + ":" + Boolean( edge.neutral ) ) ,
      vertices: board.vertices.map( ( vertex ) => vertex.owner + ":" + Boolean( vertex.city ) + Boolean( vertex.neutral ) + ":" + ( vertex.knight ? vertex.knight.seat + "/" + vertex.knight.level + "/" + vertex.knight.active : "" ) ) ,
      robber: board.berth ? "ground " + board.berth : board.robber , pirate: board.pirate };
    this.drawn = now;
    const same = before && before.edges.length === now.edges.length && before.vertices.length === now.vertices.length;
    const mark = ( element , changed ) => {
      if ( same && changed ) element.classList.add( "board-new" );
      return element;
    };
    if ( !this.defs ) this.defs = Art.defs();
    // The Traders & Barbarians terrains (a swamp) are drawn only where used.
    if ( !this.tradersDefs && board.hexes.some( ( hex ) => ArtTraders.terrain[ hex.terrain ] ) ) this.tradersDefs = ArtTraders.defs();
    // Landfall's face-down hexes, likewise.
    if ( !this.explorersDefs && view.explorers ) this.explorersDefs = ArtExplorers.defs();
    const layers = {
      defs: this.defs,
      tradersDefs: this.tradersDefs || this.node( "g" ),
      explorersDefs: this.explorersDefs || this.node( "g" ),
      sea: this.node( "rect" , { class: "board-waves" , x: -6000 , y: -6000 , width: 12000 , height: 12000 , fill: "url(#art-waves)" } ),
      deep: this.node( "g" , { class: "board-deep" } ),
      shallows: this.node( "g" , { class: "board-shallows" } ),
      beach: this.node( "g" , { class: "board-beach" } ),
      harbors: this.node( "g" ),
      land: this.node( "g" ),
      course: this.node( "g" ),
      roads: this.node( "g" ),
      ships: this.node( "g" ),
      marks: this.node( "g" ),
      buildings: this.node( "g" ),
      robber: this.node( "g" ),
      picks: this.node( "g" ),
    };
    const seen = {};
    const siege = view.siege;
    const taken = new Set( ( siege && siege.taken ) || [] );
    const fallen = new Set( ( siege && siege.fallen ) || [] );
    board.hexes.forEach( ( hex , index ) => {
      if ( hex.terrain === "sea" ) {
        layers.deep.appendChild( this.titled( this.node( "polygon" , { points: this.points( this.hexCorners( board , hex , 0.97 ) ) } ) , this.hexLabel( hex ) ) );
        // Shoal Runs: a shoal or the Guildhall is a sea hex with a tile.
        const tile = view.explorers ? Explorers.seaTile( hex , index ) : null;
        if ( tile ) {
          const text = hex.council ? I18n.get( "game.explorers.council" ) : Table.fill( "game.explorers.shoal" , { face: hex.shoal } );
          layers.land.appendChild( this.titled( this.place( `<use href="#art-${tile}"/>` , this.px( hex.x ) , this.py( hex.y ) , { class: "hex" , "data-hex": index } ) , text ) );
        }
        return;
      }
      if ( hex.terrain === "fog" && view.explorers ) {
        const group = this.place( `<use href="#art-${Explorers.hiddenTile( hex )}-0"/>` , this.px( hex.x ) , this.py( hex.y ) , { class: "hex" , "data-hex": index } );
        layers.land.appendChild( this.titled( group , I18n.get( "game.explorers.hidden_" + Explorers.hiddenTile( hex ).slice( 7 ) ) ) );
        return;
      }
      if ( hex.terrain === "fog" ) {
        layers.land.appendChild( this.drawHex( hex , index , 0 , false ) );
        return;
      }
      layers.shallows.appendChild( this.node( "polygon" , { points: this.points( this.hexCorners( board , hex , 1.14 ) ) } ) );
      layers.beach.appendChild( this.node( "polygon" , { points: this.points( this.hexCorners( board , hex , 1.06 ) ) } ) );
      // Each terrain's scenes are dealt out in turn.
      const scene = seen[ hex.terrain ] || 0;
      seen[ hex.terrain ] = scene + 1;
      layers.land.appendChild( this.drawHex( hex , index , scene , index === board.robber , Boolean( view.cities ) && index === view.cities.merchant , board , taken.has( index ) ) );
      if ( taken.has( index ) ) layers.land.appendChild( this.node( "polygon" , { class: "hex-conquered" , points: this.points( this.hexCorners( board , hex , 1 ) ) } ) );
    } );
    board.harbors.forEach( ( harbor ) => layers.harbors.appendChild( this.drawHarbor( board , harbor ) ) );
    ( board.grounds || [] ).forEach( ( ground ) => layers.harbors.appendChild( this.drawGround( board , ground ) ) );
    board.edges.forEach( ( edge , index ) => {
      // The road of a color nobody plays: a start of Landfall with 2 players, or
      // a neutral's in a duel, in its own color, where it may be a bridge too.
      if ( edge.neutral ) {
        const road = edge.kind === "bridge" ? this.drawBridge( board , edge , Duel.color( view , edge.side ) )
          : this.titled( this.drawRoad( board , edge , Duel.color( view , edge.side ) ) , I18n.get( "game.pieces.neutral_road" ) );
        road.classList.add( "neutral-piece" );
        layers.roads.appendChild( mark( road , same && before.edges[ index ] !== now.edges[ index ] ) );
      }
      if ( edge.owner < 0 ) return;
      const color = view.players[ edge.owner ].color;
      if ( edge.kind === "bridge" ) {
        layers.roads.appendChild( mark( this.drawBridge( board , edge , color ) , same && before.edges[ index ] !== now.edges[ index ] ) );
        return;
      }
      if ( edge.kind !== "ship" ) {
        layers.roads.appendChild( mark( this.drawRoad( board , edge , color ) , same && before.edges[ index ] !== now.edges[ index ] ) );
        return;
      }
      layers.roads.appendChild( this.node( "line" , Object.assign( { class: "ship-lane seat-stroke-" + color } , this.roadEnds( board , edge ) ) ) );
      layers.ships.appendChild( mark( this.drawShip( board , edge , color ) , same && before.edges[ index ] !== now.edges[ index ] ) );
    } );
    if ( view.trains ) this.drawTrains( board , view.trains , layers.marks );
    if ( siege ) this.drawSiege( board , view , siege , layers.marks );
    if ( ( board.plazas || [] ).length ) this.drawPlazas( board , view , layers.course , layers.marks );
    if ( view.commerce ) this.drawRaiders( board , view , layers.marks );
    board.vertices.forEach( ( vertex , index ) => {
      const changed = same && before.vertices[ index ] !== now.vertices[ index ];
      if ( vertex.owner >= 0 ) {
        const building = mark( this.drawBuilding( board , index , vertex.city , view.players[ vertex.owner ].color ) , changed );
        if ( fallen.has( index ) ) this.drawFallen( building );
        layers.buildings.appendChild( building );
      }
      // A settlement of a color nobody plays (5 players on the beginner board,
      // or a duel).
      if ( vertex.neutral ) {
        const home = this.titled( this.drawBuilding( board , index , false , Duel.color( view , vertex.side ) ) , I18n.get( vertex.port ? "game.pieces.neutral_harbor" : "game.pieces.neutral" ) );
        home.classList.add( "neutral-piece" );
        layers.buildings.appendChild( mark( home , changed ) );
      }
      if ( vertex.knight ) layers.buildings.appendChild( mark( this.drawKnight( board , index , this.knightColor( view , vertex.knight.seat ) ) , changed ) );
    } );
    if ( view.commerce ) this.drawWagons( board , view , layers.buildings );
    if ( view.explorers ) {
      Explorers.drawLairs( board , view , layers.marks );
      Explorers.drawFish( board , view , layers.marks );
      Explorers.drawFarms( board , view , layers.marks );
      Explorers.drawStarts( board , view , layers.marks );
      Explorers.drawShips( board , view , layers.ships );
      Explorers.drawCargo( board , view , layers.buildings );
      Explorers.drawPirate( board , view , layers.robber );
    }
    if ( view.map ) this.drawSea( view , layers );
    if ( board.robber >= 0 ) layers.robber.appendChild( mark( this.drawRobber( board.hexes[ board.robber ] ) , same && before.robber !== now.robber ) );
    // With all five Traders & Barbarians scenarios it may stand on a ground.
    if ( board.berth ) {
      const spot = this.groundSpot( board , board.grounds[ board.berth - 1 ] );
      const figure = this.titled( this.place( Art.robber() , spot.x , spot.y - 22 , { class: "robber" } ) , I18n.get( "game.pieces.robber" ) );
      layers.robber.appendChild( mark( figure , same && before.robber !== now.robber ) );
    }
    if ( view.cities && view.cities.merchant >= 0 ) layers.robber.appendChild( this.drawMerchant( board.hexes[ view.cities.merchant ] ) );
    if ( board.pirate >= 0 ) layers.robber.appendChild( mark( this.drawPirate( board , !view.map || view.map.pirate ) , same && before.pirate !== now.pirate ) );
    if ( picks ) picks.forEach( ( group ) => this.drawPicks( board , group , layers.picks ) );

    // The land's corners, the harbors and the middles of the sea round them.
    const shown = board.vertices.filter( ( vertex ) => vertex.hexes.some( ( index ) => board.hexes[ index ].terrain !== "sea" ) )
      .concat( board.harbors , board.hexes.filter( ( hex ) => hex.terrain === "sea" ) );
    const xs = shown.map( ( spot ) => this.px( spot.x ) );
    const ys = shown.map( ( spot ) => this.py( spot.y ) );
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

  // plain leaves out what a commodity hex trades.
  hexLabel( hex , plain ) {
    // A lake has no token but pays on numbers of its own.
    const lake = hex.terrain === "lake" ? "(" + ( hex.lake || ArtTraders.lakeNumbers ).join( ", " ) + ")" : "";
    const label = I18n.get( "game.board.hex" )
      .replace( "{terrain}" , () => I18n.get( "game.terrain." + hex.terrain ) )
      .replace( "{number}" , hex.number ? String( hex.number ) + ( hex.second ? " " + I18n.get( "game.board.and" ) + " " + hex.second : "" ) : lake ).trim();
    // Trade Wagons: what a commodity hex takes and gives.
    const trade = plain ? "" : Traders.hexTrade( hex );
    return trade ? label + ": " + trade : label;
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

  // The tile and, in its exact middle, the number; a second number (Rivers
  // of Catan's 2 beside the 12) on a small disc below it.
  drawHex( hex , index , scene , robbed , merchant , board , conquered ) {
    const traders = Boolean( ArtTraders.terrain[ hex.terrain ] );
    // Spice Trails' farms are ArtExplorers' to draw.
    const art = traders ? ArtTraders : hex.terrain === "spice_farm" ? ArtExplorers : Art;
    const name = hex.terrain + "-" + ( scene % art.scenes( hex.terrain ) );
    let picture;
    if ( hex.river && board ) picture = ArtTraders.tile( hex.terrain , scene , robbed , this.riverSides( board , hex ) );
    else if ( merchant ) picture = ArtKnights.tile( hex.terrain , scene , robbed , true );
    else if ( robbed ) picture = traders ? ArtTraders.tile( hex.terrain , scene , true ) : Art.tile( hex.terrain , scene , Boolean( hex.number ) );
    else picture = `<use href="#art-${name}"/>`;
    // Trade Wagons: a commodity hex is turned so its closed sides face the coast.
    const plaza = ( board && board.plazas || [] ).find( ( candidate ) => candidate.hex === index );
    const turns = plaza ? ArtTraders.turnsFor( plaza.kind , this.plazaCorners( board , plaza ) ) : 0;
    if ( turns ) picture = `<g transform="rotate(${60 * turns})">${picture}</g>`;
    if ( hex.lake && hex.lake.join() !== ArtTraders.lakeNumbers.join() ) picture += ArtTraders.lakeBoard( hex.lake );
    // A plaza has the middle: its hex's number goes beside it (drawPlazas).
    const group = this.place( picture + ( plaza ? "" : this.numberToken( hex , conquered ) ) ,
      this.px( hex.x ) , this.py( hex.y ) , { class: "hex" + ( conquered ? " hex-taken" : "" ) , "data-hex": index } );
    return this.titled( group , this.hexLabel( hex ) + ( conquered ? ". " + I18n.get( "game.siege.conquered" ) : "" ) );
  },

  // A hex's number, with a second one on a small disc; "" for none.
  numberToken( hex , conquered ) {
    const token = hex.number ? ( conquered ? this.faceDownToken() : Art.token( hex.number ) ) : "";
    return token + ( hex.second ? this.secondToken( hex.second ) : "" );
  },

  // Raider Coast: the number token of a conquered hex, turned face down.
  faceDownToken() {
    const r = Art.tokenRadius;
    return Art.circle( 0.6 , 1.2 , r , Art.shadow , 'opacity="0.28"' )
      + Art.circle( 0 , 0 , r , "#7d7468" , 'stroke="#4a443c" stroke-width="1.1"' )
      + Art.circle( 0 , 0 , r - 4 , "none" , 'stroke="#4a443c" stroke-width="0.8" stroke-dasharray="2 2.4"' )
      + Art.line( "M-4 -4L4 4M4 -4L-4 4" , "#3a352f" , 1.8 );
  },

  // Raider Coast: a raider, a horned helmet over a dark face, about 16 wide.
  raider() {
    return Art.ellipse( 0 , 7.600 , 6.500 , 1.400 , Art.shadow , 'opacity="0.35"' )
      + Art.path( "M-6 -2Q-9 -5 -8 -10Q-5 -8 -3.600 -5.500Z" , "#e3d6ae" , Art.outline.replace( "1.3" , "0.8" ) )
      + Art.path( "M6 -2Q9 -5 8 -10Q5 -8 3.600 -5.500Z" , "#e3d6ae" , Art.outline.replace( "1.3" , "0.8" ) )
      + Art.path( "M-6.500 6.500V-1Q-6.500 -7 0 -7Q6.500 -7 6.500 -1V6.500Q0 8.500 -6.500 6.500Z" , "#6b3f33" , Art.outline )
      + Art.path( "M-6.500 -1Q-6.500 -7 0 -7Q6.500 -7 6.500 -1Q0 0.500 -6.500 -1Z" , "#8e9aa6" , Art.outline )
      + Art.path( "M2 -6.800Q6.500 -6 6.500 -1Q4.500 -0.200 2 0.200Z" , "#000000" , 'opacity="0.22"' )
      + Art.circle( -2.4 , 3 , 0.9 , "#f4e9c9" ) + Art.circle( 2.4 , 3 , 0.9 , "#f4e9c9" );
  },

  // Raider Coast: the raiders on each hex, in a row below the number; the
  // knights on their sides, asleep once they have marched this turn. With
  // Cities & Knights they have a level, and sleep until they are activated.
  drawSiege( board , view , siege , layer ) {
    ( siege.camps || [] ).forEach( ( count , index ) => {
      if ( !count ) return;
      const hex = board.hexes[ index ];
      // With Trade Wagons most stand beside a path (drawRaiders).
      const here = view.commerce && view.commerce.homes ? view.commerce.homes.filter( ( home , i ) => home === index && view.commerce.raiders[ i ] < 0 ).length : count;
      // On a commodity hex they stand between its tracks, away from the coast.
      const plaza = ( board.plazas || [] ).find( ( candidate ) => candidate.hex === index );
      const [ ox , oy ] = plaza ? this.plazaInland( board , plaza ) : [ 0 , 31 ];
      for ( let i = 0; i < here; i++ ) {
        const x = this.px( hex.x ) + ox + ( i - ( here - 1 ) / 2 ) * ( plaza ? 13 : 17 );
        const y = this.py( hex.y ) + oy;
        const group = this.place( this.raider() , x , y , { class: "raider" } );
        layer.appendChild( this.titled( group , Table.fill( "game.siege.raiders_on" , { n: count } ) ) );
      }
    } );
    const moved = new Set( siege.moved || [] );
    ( siege.knights || [] ).forEach( ( lance ) => {
      const edge = board.edges[ lance.edge ];
      const [ ax , ay ] = this.vertexPoint( board , edge.a );
      const [ bx , by ] = this.vertexPoint( board , edge.b );
      const rested = moved.has( lance.edge );
      const name = lance.seat < 0 ? I18n.get( "game.duel.knight_owner" ) : Table.nameOf( lance.seat );
      const awake = view.cities ? lance.active : !rested;
      let text = Table.fill( rested ? "game.siege.knight_moved" : "game.siege.knight" , { name: name } );
      if ( view.cities ) text = Table.fill( awake ? "game.cities.knight_awake" : "game.cities.knight_asleep" , { level: I18n.get( "game.cities.knights." + lance.level ) , name: name } ) + ( rested ? ". " + I18n.get( "game.siege.marched" ) : "" );
      const group = this.place( ArtKnights.knight( lance.seat < 0 ? "neutral" : view.players[ lance.seat ].color , lance.level || 1 , awake ) , ( ax + bx ) / 2 , ( ay + by ) / 2 ,
        { class: "lance" + ( rested ? " lance-moved" : "" ) } , " scale(0.85)" );
      layer.appendChild( this.titled( group , text ) );
    } );
  },

  // Trade Wagons: the corners of its hex a plaza's paths reach, 0 at the top
  // and then clockwise: four, or all six of an open hex.
  plazaCorners( board , plaza ) {
    const ends = new Set( plaza.paths.map( ( path ) => board.edges[ path ].a === plaza.vertex ? board.edges[ path ].b : board.edges[ path ].a ) );
    return [ 0 , 1 , 2 , 3 , 4 , 5 ].filter( ( i ) => ends.has( board.hexes[ plaza.hex ].vertices[ i ] ) );
  },

  // Trade Wagons: from the middle of a commodity hex to between its tracks on
  // the side away from the closed ones.
  plazaInland( board , plaza ) {
    const hex = board.hexes[ plaza.hex ];
    let [ x , y ] = [ 0 , 0 ];
    this.plazaCorners( board , plaza ).forEach( ( i ) => {
      const [ vx , vy ] = this.vertexPoint( board , hex.vertices[ i ] );
      x += vx - this.px( hex.x );
      y += vy - this.py( hex.y );
    } );
    const length = Math.hypot( x , y );
    return length < 1 ? [ 0 , 31 ] : [ x / length * 34 , y / length * 34 ];
  },

  // Trade Wagons: the sides of a commodity hex on the coast, which no road,
  // ship or wagon uses: those that do not join two corners its paths reach
  // (closedSide in commerce.go).
  closedSides( board ) {
    const sides = [];
    board.plazas.filter( ( plaza ) => plaza.paths.length < 6 ).forEach( ( plaza ) => {
      const reached = new Set( this.plazaCorners( board , plaza ).map( ( i ) => board.hexes[ plaza.hex ].vertices[ i ] ) );
      board.edges.forEach( ( edge , index ) => {
        if ( !edge.hexes.includes( plaza.hex ) || edge.a === plaza.vertex || edge.b === plaza.vertex ) return;
        if ( !reached.has( edge.a ) || !reached.has( edge.b ) ) sides.push( index );
      } );
    } );
    return sides;
  },

  // Trade Wagons: each plaza with its dirt tracks under the roads, a small
  // red X on each closed side and the count of what is left to pick up.
  drawPlazas( board , view , course , marks ) {
    board.plazas.forEach( ( plaza , index ) => {
      const hex = board.hexes[ plaza.hex ];
      const [ cx , cy ] = this.vertexPoint( board , plaza.vertex );
      const open = new Set( plaza.paths.map( ( path ) => {
        const edge = board.edges[ path ];
        return edge.a === plaza.vertex ? edge.b : edge.a;
      } ) );
      const angles = hex.vertices.map( ( corner ) => {
        const [ x , y ] = this.vertexPoint( board , corner );
        return Math.atan2( y - cy , x - cx ) * 180 / Math.PI;
      } );
      // Corner 0 is at the top, then clockwise.
      const joined = hex.vertices.map( ( corner , i ) => open.has( corner ) ? Math.round( ( angles[ i ] + 90 ) / 60 ) % 6 : -1 ).filter( ( corner ) => corner >= 0 ).map( ( corner ) => ( corner + 6 ) % 6 );
      course.appendChild( this.titled( this.place( ArtTraders.plaza( joined ) , cx , cy , { class: "plaza" } ) , I18n.get( "game.commerce.plaza" ) ) );
      // The count sits toward the closed sides, away from the tracks, or in an
      // open hex to the right, between two of them.
      let fx = open.size < 6 ? 0 : 1;
      let fy = 0;
      hex.vertices.forEach( ( corner , i ) => {
        if ( open.has( corner ) ) return;
        fx += Math.cos( angles[ i ] * Math.PI / 180 );
        fy += Math.sin( angles[ i ] * Math.PI / 180 );
      } );
      // With a number on the hex (a second scenario) the two share that space.
      const side = Math.atan2( fy , fx );
      const spread = !hex.number ? 0 : open.size < 6 ? 0.66 : Math.PI / 2;
      const at = ( angle , far ) => [ cx + Math.cos( angle ) * far , cy + Math.sin( angle ) * far ];
      if ( hex.number ) {
        const [ tx , ty ] = at( side - spread , 30 );
        const taken = Boolean( view.siege ) && ( view.siege.taken || [] ).includes( plaza.hex );
        marks.appendChild( this.titled( this.place( this.numberToken( hex , taken ) , tx , ty , { class: "plaza-number" } , " scale(0.78)" ) , this.hexLabel( hex ) ) );
      }
      const [ bx , by ] = at( side + spread , hex.number ? 32 : 27 );
      const left = view.commerce && view.commerce.piles ? view.commerce.piles[ index ] : 0;
      const badge = this.node( "g" , { class: "pile" , transform: `translate(${bx.toFixed( 1 )} ${by.toFixed( 1 )})` } );
      badge.appendChild( this.node( "rect" , { x: -10 , y: -7.5 , width: 20 , height: 15 , rx: 3 , class: "pile-disc" } ) );
      badge.appendChild( this.text( 0 , 3.6 , String( left ) , { class: "pile-count" , "text-anchor": "middle" } ) );
      marks.appendChild( this.titled( badge , Table.fill( "game.commerce.pile" , { hex: I18n.get( "game.terrain." + plaza.kind ) , n: left } ) ) );
    } );
    this.closedSides( board ).forEach( ( index ) => {
      const edge = board.edges[ index ];
      const [ ax , ay ] = this.vertexPoint( board , edge.a );
      const [ bx , by ] = this.vertexPoint( board , edge.b );
      marks.appendChild( this.titled( this.place( ArtTraders.closed() , ( ax + bx ) / 2 , ( ay + by ) / 2 , { class: "closed-side" } ) , I18n.get( "game.commerce.closed" ) ) );
    } );
  },

  // Trade Wagons: the middle of a raider's side. With Raider Coast it stands
  // a little onto its own hex, as a knight may stand on the same side.
  raiderPoint( board , view , index ) {
    const edge = board.edges[ index ];
    const [ ax , ay ] = this.vertexPoint( board , edge.a );
    const [ bx , by ] = this.vertexPoint( board , edge.b );
    const [ x , y ] = [ ( ax + bx ) / 2 , ( ay + by ) / 2 ];
    const homes = view.commerce.homes;
    if ( !homes ) return [ x , y ];
    const hex = board.hexes[ homes[ view.commerce.raiders.indexOf( index ) ] ];
    const [ dx , dy ] = [ this.px( hex.x ) - x , this.py( hex.y ) - y ];
    const far = Math.hypot( dx , dy ) || 1;
    // A way to a plaza already points at the middle: step beside it.
    if ( board.plazas.some( ( plaza ) => plaza.paths.includes( index ) ) ) return [ x - dy / far * 13 , y + dx / far * 13 ];
    return [ x + dx / far * 13 , y + dy / far * 13 ];
  },

  drawRaiders( board , view , layer ) {
    const { raiders , homes } = view.commerce;
    raiders.forEach( ( index , i ) => {
      // In the middle of its hex (drawSiege), or on its way to another.
      if ( index < 0 ) return;
      const [ x , y ] = this.raiderPoint( board , view , index );
      const text = homes ? Table.fill( "game.siege.raiders_of" , { hex: this.hexLabel( board.hexes[ homes[ i ] ] , true ) , n: view.siege.camps[ homes[ i ] ] } ) : I18n.get( "game.commerce.raider" );
      layer.appendChild( this.titled( this.place( ArtTraders.barbarian() , x , y , { class: "raider" } ) , text ) );
    } );
  },

  // Trade Wagons: each wagon below its corner, side by side where several
  // share one, with a token for what it carries.
  drawWagons( board , view , layer ) {
    const plazas = new Set( board.plazas.map( ( plaza ) => plaza.vertex ) );
    const there = {};
    view.commerce.carts.forEach( ( cart , seat ) => {
      if ( cart.vertex < 0 ) return;
      ( there[ cart.vertex ] = there[ cart.vertex ] || [] ).push( seat );
    } );
    Object.entries( there ).forEach( ( [ vertex , seats ] ) => {
      const [ vx , vy ] = this.vertexPoint( board , Number( vertex ) );
      const lift = plazas.has( Number( vertex ) ) ? 0 : ArtTraders.wagonSpot[ 1 ];
      const scale = seats.length > 1 ? 0.85 : 1;
      seats.forEach( ( seat , i ) => {
        const cart = view.commerce.carts[ seat ];
        const x = vx + ( i - ( seats.length - 1 ) / 2 ) * 24;
        let body = ArtTraders.tradeWagon( view.players[ seat ].color , cart.level );
        if ( cart.load ) {
          body += Art.circle( 9 , -13 , 8 , "#fff4d6" , 'stroke="#3f2d2a" stroke-width="1"' )
            + Art.at( 9 , -13 , 0.28 , ArtTradersCards.paint( ArtTradersCards.icons[ "cargo_" + cart.load ] ) );
        }
        const group = this.place( body , x , vy + lift , { class: "cart" } , ` scale(${scale})` );
        const name = Table.nameOf( seat );
        const key = cart.load ? "game.commerce.wagon_loaded" : "game.commerce.wagon_empty";
        layer.appendChild( this.titled( group , Table.fill( key , { name: name , level: cart.level , good: cart.load ? I18n.get( "game.commerce.goods." + cart.load ) : "" } ) ) );
      } );
    } );
  },

  // Raider Coast: a conquered settlement or city, tipped over.
  drawFallen( group ) {
    group.setAttribute( "transform" , group.getAttribute( "transform" ) + " rotate(78) translate(0 4)" );
    group.setAttribute( "opacity" , "0.6" );
    this.titled( group , I18n.get( "game.siege.fallen" ) );
  },

  // A small disc with a second number, below the token.
  secondToken( number ) {
    const y = Art.tokenRadius + 3;
    return Art.circle( 0.4 , y + 0.8 , 7.5 , Art.shadow , 'opacity="0.28"' )
      + Art.circle( 0 , y , 7.5 , "#fff4d6" , 'stroke="#c9a873" stroke-width="0.9"' )
      + Art.number( number , 0 , y , 8 , Art.ink );
  },

  // The sides a river enters and leaves a hex by (0 to 5, as ArtTraders
  // numbers them), from the bridge sites on it: the upper one first, as
  // the drawing is the same whichever way the water runs. A source has one.
  riverSides( board , hex ) {
    const index = board.hexes.indexOf( hex );
    const sides = [];
    ( board.bridges || [] ).forEach( ( edge_index ) => {
      const edge = board.edges[ edge_index ];
      if ( !edge.hexes.includes( index ) ) return;
      const a = hex.vertices.indexOf( edge.a );
      const b = hex.vertices.indexOf( edge.b );
      sides.push( ( b - a + 6 ) % 6 === 1 ? a : b );
    } );
    const down = ( side ) => ArtTraders.normal( side )[ 1 ];
    sides.sort( ( a , b ) => down( a ) - down( b ) );
    if ( sides.length === 0 ) return [ null , null ];
    if ( sides.length === 1 ) return [ null , sides[ 0 ] ];
    return [ sides[ 0 ] , sides[ sides.length - 1 ] ];
  },

  // A bridge, laid like a road but wider.
  drawBridge( board , edge , color ) {
    const [ ax , ay ] = this.vertexPoint( board , edge.a );
    const [ bx , by ] = this.vertexPoint( board , edge.b );
    const full = Math.hypot( bx - ax , by - ay );
    const along = [ ( bx - ax ) / full , ( by - ay ) / full ];
    const from = ArtTraders.bridgeStart( along , this.cornerSize( board , edge.a ) );
    const to = full - ArtTraders.bridgeStart( along , this.cornerSize( board , edge.b ) );
    const middle = ( from + to ) / 2;
    let angle = Math.atan2( along[ 1 ] , along[ 0 ] ) * 180 / Math.PI;
    if ( angle > 90 ) angle -= 180;
    if ( angle <= -90 ) angle += 180;
    const group = this.place( ArtTraders.bridge( to - from , color ) , ax + along[ 0 ] * middle , ay + along[ 1 ] * middle , { class: "road bridge" } , ` rotate(${angle.toFixed( 2 )})` );
    return this.titled( group , I18n.get( "game.pieces.bridge" ) );
  },

  // Caravan Trails: each wagon beside its side, its front toward the front of
  // its trail, and a faint mark on each start side no trail has used.
  drawTrains( board , trains , layer ) {
    const used = new Set();
    trains.trains.forEach( ( train ) => {
      used.add( train.start );
      train.edges.forEach( ( edge ) => used.add( edge ) );
      // From the front back to the oasis: each wagon points from its back
      // corner to its front one.
      let front = train.front;
      train.edges.slice().reverse().forEach( ( index ) => {
        const edge = board.edges[ index ];
        const back = edge.a === front ? edge.b : edge.a;
        layer.appendChild( this.drawWagon( board , back , front ) );
        front = back;
      } );
    } );
    trains.starts.forEach( ( index ) => {
      if ( used.has( index ) ) return;
      const line = this.node( "line" , Object.assign( { class: "trail-start" } , this.roadEnds( board , board.edges[ index ] ) ) );
      layer.appendChild( this.titled( line , I18n.get( "game.pieces.trail_start" ) ) );
    } );
  },

  // A wagon on the side from corner back to corner front, a little to one
  // side of it so a road there still shows.
  drawWagon( board , back , front ) {
    const [ ax , ay ] = this.vertexPoint( board , back );
    const [ bx , by ] = this.vertexPoint( board , front );
    const angle = Math.atan2( by - ay , bx - ax ) * 180 / Math.PI;
    const group = this.place( ArtTraders.caravan() , ( ax + bx ) / 2 , ( ay + by ) / 2 , { class: "wagon" } ,
      ` rotate(${angle.toFixed( 2 )}) translate(0 ${ArtTraders.caravanY.toFixed( 2 )}) scale(1.4)` );
    return this.titled( group , I18n.get( "game.pieces.wagon" ) );
  },

  // Where a fishing ground is drawn: its middle, its turn toward the coast and
  // how far it is stretched, so that its end posts stand on the first and last
  // corner it touches.
  groundSpot( board , ground ) {
    const corners = ground.vertices.map( ( index ) => this.vertexPoint( board , index ) );
    const [ ax , ay ] = corners[ 0 ];
    const [ bx , by ] = corners[ corners.length - 1 ];
    const posts = ArtTraders.fishingPosts;
    const width = posts[ posts.length - 1 ][ 0 ] - posts[ 0 ][ 0 ];
    // Three corners: from the middle of the frame hex toward the middle one.
    // Two: toward the side between them.
    const [ mx , my ] = corners.length === 3 ? corners[ 1 ] : [ ( ax + bx ) / 2 , ( ay + by ) / 2 ];
    const cx = this.px( ground.x );
    const cy = this.py( ground.y );
    const toward = Math.hypot( mx - cx , my - cy );
    const [ ux , uy ] = [ ( mx - cx ) / toward , ( my - cy ) / toward ];
    // One side of a hex is too short for the drawing: there it keeps a size
    // that can be read, and lies clear of the land.
    const short = corners.length === 2;
    const stretch = short ? 0.62 : Math.hypot( bx - ax , by - ay ) / width;
    // The posts sit fishingPosts[ 0 ][ 1 ] below the middle of the drawing:
    // put them where the ends of the coast are, on average.
    const reach = ( ( ax + bx ) / 2 - cx ) * ux + ( ( ay + by ) / 2 - cy ) * uy;
    const back = reach - ( short ? 25 : posts[ 0 ][ 1 ] * stretch );
    return { x: cx + ux * back , y: cy + uy * back , angle: Math.atan2( uy , ux ) * 180 / Math.PI - 90 , stretch: stretch };
  },

  // A fishing ground (Fishing Grounds) off the coast, its posts toward the
  // corners it touches; the number is drawn upright on its plaque.
  drawGround( board , ground ) {
    const { x , y , angle , stretch } = this.groundSpot( board , ground );
    const group = this.node( "g" , { class: "fishing-ground" } );
    group.appendChild( this.place( ArtTraders.fishingGround( null ) , x , y , {} , ` rotate(${angle.toFixed( 2 )}) scale(${stretch.toFixed( 3 )})` ) );
    const hot = ground.number === 6 || ground.number === 8;
    group.appendChild( this.place( Art.number( ground.number , 0 , 0 , 11 , hot ? Art.red : Art.ink ) , x , y , {} ) );
    return this.titled( group , Table.fill( "game.board.fishing_ground" , { n: ground.number } ) );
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
    if ( [ board.villages , board.strongholds ].some( ( list ) => ( list || [] ).some( ( one ) => one.vertex === index && one.lairs !== 0 ) ) ) return Art.cityHalf;
    if ( vertex.knight ) return Art.cityHalf;
    if ( vertex.port ) return Art.cityHalf;
    if ( vertex.neutral ) return Art.settlementHalf;
    if ( vertex.owner < 0 ) return 0;
    return vertex.city ? Art.cityHalf : Art.settlementHalf;
  },

  // A road fills the side it is on; its ends run under whatever stands at its
  // two corners, which the buildings layer draws on top.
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
    const piece = edge.damaged ? ArtTraders.damagedRoad( to - from , color ) : Art.road( to - from , color );
    return this.place( piece , ax + along[ 0 ] * middle , ay + along[ 1 ] * middle , { class: "road" } , ` rotate(${angle.toFixed( 2 )})` );
  },

  // Centered on its corner.
  drawBuilding( board , index , city , color ) {
    const [ x , y ] = this.vertexPoint( board , index );
    const { wall , metropolis , port } = board.vertices[ index ];
    // Landfall: a harbor settlement.
    if ( port ) return this.titled( this.place( ArtExplorers.harborSettlement( color ) , x , y , { class: "building" } ) , I18n.get( "game.explorers.harbor_settlement" ) );
    const group = this.place( ( city ? Art.city( color ) : Art.settlement( color ) ) + ( wall ? ArtKnights.wall( color ) : "" ) + ( metropolis ? ArtKnights.metropolis( metropolis ) : "" ) , x , y , { class: "building" } );
    return metropolis ? this.titled( group , Table.fill( "game.cities.metropolis_of" , { track: Cities.trackName( metropolis ) } ) ) : group;
  },

  // A knight's seat past the players is a duel's neutral color.
  knightColor( view , seat ) {
    const player = view.players[ seat ];
    return player ? player.color : Duel.color( view , seat - view.players.length + 1 );
  },

  drawKnight( board , index , color ) {
    const [ x , y ] = this.vertexPoint( board , index );
    const knight = board.vertices[ index ].knight;
    return this.titled( this.place( ArtKnights.knight( color , knight.level , knight.active ) , x , y , { class: "building" } ) ,
      Table.fill( knight.active ? "game.cities.knight_awake" : "game.cities.knight_asleep" , { level: I18n.get( "game.cities.knights." + knight.level ) , name: Table.nameOf( knight.seat ) } ) );
  },

  // Below the number, where the bandit is above it.
  drawMerchant( hex ) {
    const spot = ArtKnights.merchantBox;
    return this.titled( this.place( ArtKnights.merchant() , this.px( hex.x ) + spot.x , this.py( hex.y ) + spot.y , { class: "robber" } ) , I18n.get( "game.pieces.merchant" ) );
  },

  // ---- sea maps ------------------------------------------------------------

  isSea( board , index ) { return board.hexes[ index ].terrain === "sea"; },

  // Where a ship sits: in the middle of its side like a road, between what
  // stands at the ends, and on a coast a little off the land.
  shipPoint( board , edge ) {
    const [ ax , ay ] = this.vertexPoint( board , edge.a );
    const [ bx , by ] = this.vertexPoint( board , edge.b );
    const full = Math.hypot( bx - ax , by - ay );
    const along = [ ( bx - ax ) / full , ( by - ay ) / full ];
    const middle = ( Art.clearStart( along , this.cornerSize( board , edge.a ) ) + full - Art.clearStart( along , this.cornerSize( board , edge.b ) ) ) / 2;
    const point = [ ax + along[ 0 ] * middle , ay + along[ 1 ] * middle ];
    const water = edge.hexes.filter( ( index ) => this.isSea( board , index ) );
    if ( water.length !== 1 || edge.hexes.length !== 2 ) return point;
    const hex = board.hexes[ water[ 0 ] ];
    const away = [ this.px( hex.x ) - ( ax + bx ) / 2 , this.py( hex.y ) - ( ay + by ) / 2 ];
    const far = Math.hypot( away[ 0 ] , away[ 1 ] );
    return [ point[ 0 ] + away[ 0 ] / far * 4 , point[ 1 ] + away[ 1 ] / far * 4 ];
  },

  drawShip( board , edge , color ) {
    const [ x , y ] = this.shipPoint( board , edge );
    const group = this.place( edge.war ? ArtSea.warship( color ) : ArtSea.ship( color ) , x , y , { class: "ship" } );
    return this.titled( group , I18n.get( edge.war ? "game.pieces.warship" : "game.pieces.ship" ) );
  },

  // The pirate sits in the middle of its hex, or away from a harbor's ship
  // there. own is whether it is the pirate and not the corsair fleet.
  drawPirate( board , own ) {
    const hex = board.hexes[ board.pirate ];
    let x = this.px( hex.x );
    let y = this.py( hex.y );
    const harbor = board.harbors.find( ( one ) => Math.hypot( this.px( one.x ) - x , this.py( one.y ) - y ) < this.size * 0.5 );
    if ( harbor ) {
      const away = [ x - this.px( harbor.x ) , y - this.py( harbor.y ) ];
      const far = Math.hypot( away[ 0 ] , away[ 1 ] ) || 1;
      x += away[ 0 ] / far * 24;
      y += away[ 1 ] / far * 24;
    }
    return this.titled( this.place( ArtSea.pirate() , x , y , { class: "robber" } ) , I18n.get( own ? "game.pieces.pirate" : "game.pieces.fleet" ) );
  },

  // What a map's own rules put on it: the fleet's course, marks, villages,
  // strongholds, finds and the points paid for new islands.
  drawSea( view , layers ) {
    const board = view.board;
    const mark = ( markup , x , y , label ) => layers.marks.appendChild( this.titled( this.place( markup , x , y , { class: "board-mark" } ) , label ) );
    if ( board.loop && board.loop.length ) {
      layers.course.appendChild( this.node( "polygon" , { class: "fleet-course" , points: this.points( board.loop.map( ( index ) => [ this.px( board.hexes[ index ].x ) , this.py( board.hexes[ index ].y ) ] ) ) } ) );
      if ( board.haven >= 0 ) {
        const hex = board.hexes[ board.haven ];
        layers.course.appendChild( this.titled( this.node( "circle" , { class: "fleet-haven" , cx: this.px( hex.x ) , cy: this.py( hex.y ) , r: 24 } ) , I18n.get( "game.sea.haven" ) ) );
      }
    }
    board.vertices.forEach( ( vertex , index ) => {
      const [ x , y ] = this.vertexPoint( board , index );
      if ( vertex.mark && vertex.owner < 0 ) mark( ArtSea.mark( vertex.mark ) , x , y , I18n.get( "game.sea.marks." + vertex.mark ) );
      if ( vertex.bonus ) {
        const half = this.cornerSize( board , index );
        layers.buildings.appendChild( this.titled( this.place( ArtSea.bonus( vertex.bonus ) , x + half , y - half , { class: "board-mark" } ) , Table.fill( "game.sea.bonus" , { n: vertex.bonus } ) ) );
      }
    } );
    ( board.gifts || [] ).forEach( ( gift ) => {
      const edge = board.edges[ gift.edge ];
      const [ ax , ay ] = this.vertexPoint( board , edge.a );
      const [ bx , by ] = this.vertexPoint( board , edge.b );
      const name = gift.resource < 0 ? "" : Table.resourceName( gift.resource );
      const label = gift.kind === "harbor" ? Table.harborName( name || "any" ) : I18n.get( "game.sea.gifts." + gift.kind + ( gift.kind === "card" && view.cities ? "_cities" : "" ) );
      mark( ArtSea.gift( gift.kind , name ) , ( ax + bx ) / 2 , ( ay + by ) / 2 , label );
    } );
    ( board.villages || [] ).forEach( ( village ) => {
      const [ x , y ] = this.vertexPoint( board , village.vertex );
      mark( ArtSea.village( village.number , village.cloth ) , x , y , Table.fill( "game.sea.village" , { number: village.number , cloth: village.cloth } ) );
    } );
    ( board.strongholds || [] ).forEach( ( hold ) => {
      if ( hold.lairs === 0 ) return;
      const color = view.players[ hold.seat ].color;
      const [ x , y ] = this.vertexPoint( board , hold.vertex );
      mark( ArtSea.stronghold( color , hold.lairs ) , x , y , Table.fill( "game.sea.stronghold" , { name: Table.nameOf( hold.seat ) , n: hold.lairs } ) );
      if ( board.vertices[ hold.landing ].owner >= 0 ) return;
      const [ lx , ly ] = this.vertexPoint( board , hold.landing );
      mark( ArtSea.landing( color ) , lx , ly , Table.fill( "game.sea.landing" , { name: Table.nameOf( hold.seat ) } ) );
    } );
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
        element = this.node( "circle" , { class: "pick pick-vertex pick-" + picks.act , cx: x , cy: y , r: this.size * 0.17 } );
        label = I18n.get( "game.board.vertex" ).replace( "{n}" , String( index ) );
      } else if ( picks.kind === "edge" ) {
        element = this.node( "line" , Object.assign( { class: "pick pick-edge pick-" + picks.act } , this.roadEnds( board , board.edges[ index ] ) ) );
        label = I18n.get( "game.board.edge" ).replace( "{n}" , String( index ) );
      } else if ( picks.kind === "ground" ) {
        const ground = board.grounds[ index - 1 ];
        const spot = this.groundSpot( board , ground );
        element = this.node( "ellipse" , { class: "pick pick-hex pick-" + picks.act , rx: 48 * spot.stretch , ry: 19 * spot.stretch , transform: `translate(${spot.x.toFixed( 1 )} ${spot.y.toFixed( 1 )}) rotate(${spot.angle.toFixed( 2 )})` } );
        label = Table.fill( "game.board.fishing_ground" , { n: ground.number } );
      } else if ( picks.kind === "raider" ) {
        const [ x , y ] = this.raiderPoint( board , Table.view , index );
        element = this.node( "circle" , { class: "pick pick-vertex pick-" + picks.act , cx: x , cy: y , r: this.size * 0.2 } );
        label = I18n.get( "game.board.edge" ).replace( "{n}" , String( index ) );
      } else {
        const hex = board.hexes[ index ];
        element = this.node( "polygon" , { class: "pick pick-hex pick-" + picks.act , points: this.points( this.hexCorners( board , hex , 0.9 ) ) } );
        label = this.hexLabel( hex );
      }
      if ( picks.title ) this.titled( element , picks.title );
      if ( picks.tint ) element.classList.add( "pick-tinted" , picks.tint );
      element.setAttribute( "tabindex" , "0" );
      element.setAttribute( "role" , "button" );
      element.setAttribute( "aria-label" , label );
      const choose = () => this.onPick( picks.act , index );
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
