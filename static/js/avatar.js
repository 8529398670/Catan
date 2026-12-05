// Avatars: how a person (or, later, a table's bot) is drawn beside their name
// at a table and in chat. One of:
//
//   icon    a Bootstrap icon (models.AvatarIcons) on a palette color
//   emoji   one emoji on a palette color
//   image   their picture, /api/people/<id>/avatar.png?v=<version>
//   none    their initials on a color picked from their id
//
// People holds everyone from /api/people, so any screen can draw anyone by id.
// It is read once and again whenever the chat stream says someone changed
// ("people-changed" goes out after).
const Avatar = {
  people: new Map(),
  colors: 12,
  // The same list, in the same order, as models.AvatarIcons.
  icons: [
    "person-fill" , "emoji-smile-fill" , "star-fill" , "heart-fill" , "lightning-fill" , "fire" ,
    "tree-fill" , "flower1" , "flower2" , "sun-fill" , "moon-stars-fill" , "cloud-fill" ,
    "droplet-fill" , "snow" , "gem" , "trophy-fill" , "shield-fill" , "rocket-takeoff-fill" ,
    "compass-fill" , "hexagon-fill" , "house-fill" , "bank2" , "balloon-fill" , "bug-fill" ,
    "cup-hot-fill" , "feather" , "egg-fried" , "music-note-beamed" , "palette-fill" , "puzzle-fill" ,
    "robot" , "flag-fill" , "key-fill" , "hammer" , "tools" , "bicycle" ,
    "airplane-fill" , "car-front-fill" , "globe-americas" , "award-fill" , "dice-5-fill" , "controller" ,
    "suit-spade-fill" , "suit-heart-fill" , "suit-club-fill" , "suit-diamond-fill" ,
  ],
  // A few to pick from; any single emoji can be typed instead.
  emojis: [
    "🐑" , "🌾" , "🧱" , "🪵" , "⛰️" , "🏝️" , "🏰" , "⛵" , "🎲" , "🏆" , "🦊" , "🐻" ,
    "🐸" , "🦉" , "🐙" , "🦄" , "🐝" , "🐢" , "🌻" , "🍄" , "🍀" , "🌙" , "⭐" , "🔥" ,
    "🧙" , "🧝" , "🤠" , "🥷" , "👑" , "🤖" , "👻" , "💎" ,
  ],

  async init( me ) {
    this.remember( { id: me.id , display_name: me.display_name , avatar: me.avatar || null } );
    window.addEventListener( "person-changed" , () => this.load() );
    await this.load();
  },

  async load() {
    try {
      const fresh = new Map();
      let offset = 0;
      for ( let pages = 0; pages < 20 && offset !== null; pages += 1 ) {
        const reply = await Api.request( "/api/people" + Api.query( { offset: offset , limit: 1000 } ) );
        reply.people.forEach( ( person ) => fresh.set( person.id , person ) );
        offset = reply.next;
      }
      this.people = fresh;
    } catch ( error ) {
      // Drawn with initials until the next try; nothing else depends on it.
      return;
    }
    window.dispatchEvent( new CustomEvent( "people-changed" ) );
  },

  remember( person ) {
    this.people.set( person.id , person );
  },

  // The person with this id, or one made from what the caller knows (a seat's
  // or a message's name) when they are not in the list.
  person( id , fallbackName ) {
    return this.people.get( id ) || { id: id , display_name: fallbackName || "?" , avatar: null };
  },

  name( id , fallbackName ) {
    return this.person( id , fallbackName ).display_name;
  },

  initials( name ) {
    const words = String( name || "?" ).trim().split( /\s+/ ).filter( Boolean );
    const letters = words.length > 1 ? [ words[ 0 ] , words[ words.length - 1 ] ] : [ words[ 0 ] || "?" ];
    return letters.map( ( word ) => Array.from( word )[ 0 ] ).join( "" ).toUpperCase();
  },

  // An avatar element. size is "sm", "md" or "lg". title is the name, for a
  // pointer; to a screen reader the name beside it already says who.
  el( person , size ) {
    const avatar = person && person.avatar;
    const classes = "avatar avatar-" + ( size || "md" );
    const attrs = { "aria-hidden": "true" , title: person ? person.display_name : "" };
    if ( avatar && avatar.kind === "image" && avatar.image ) {
      return Dom.el( "span" , { class: classes + " avatar-image" , attrs: attrs , children: [
        Dom.el( "img" , { attrs: { src: "/api/people/" + person.id + "/avatar.png?v=" + avatar.image , alt: "" , loading: "lazy" , decoding: "async" } } ),
      ] } );
    }
    const color = avatar ? avatar.color : ( Number( person && person.id ) || 0 ) % this.colors;
    const tone = classes + " avatar-color-" + color;
    if ( avatar && avatar.kind === "icon" && this.icons.includes( avatar.icon ) ) {
      return Dom.el( "span" , { class: tone , attrs: attrs , children: [ Dom.el( "i" , { class: "bi bi-" + avatar.icon } ) ] } );
    }
    if ( avatar && avatar.kind === "emoji" && avatar.emoji ) {
      return Dom.el( "span" , { class: tone + " avatar-emoji" , text: avatar.emoji , attrs: attrs } );
    }
    return Dom.el( "span" , { class: tone + " avatar-initials" , text: this.initials( person ? person.display_name : "?" ) , attrs: attrs } );
  },

  // By id, for a seat or a message.
  of( id , fallbackName , size ) {
    return this.el( this.person( id , fallbackName ) , size );
  },
};
