// The avatar card on the Account screen: pick an icon, an emoji or a picture,
// see it drawn live, then save it. Icon and emoji go to the server as they
// are; a picture is scaled down in the browser first so the upload stays small.
const AvatarPicker = {
  me: null,
  // What is being edited: { kind, icon, emoji, color, image }. kind is "icon",
  // "emoji" or "image".
  draft: null,
  // The picture chosen from disk and not saved yet, or null.
  file: null,
  // A preview address for that file, kept so it can be released.
  fileUrl: null,

  init( me ) {
    this.me = me;
    this.draft = this.draftFrom( me.avatar );
    this.file = null;

    this.buildIcons();
    this.buildEmojis();
    this.buildColors();

    Dom.all( "#avatar-panel [data-kind]" ).forEach( ( button ) => {
      Dom.onPress( button , () => this.setKind( button.getAttribute( "data-kind" ) ) );
    } );
    Dom.get( "avatar-emoji-input" ).addEventListener( "input" , this.onEmojiTyped.bind( this ) );
    Dom.get( "avatar-file" ).addEventListener( "change" , this.onFileChosen.bind( this ) );
    Dom.onPress( Dom.get( "avatar-save-button" ) , this.onSave.bind( this ) );
    Dom.onPress( Dom.get( "avatar-remove-button" ) , this.onRemove.bind( this ) );

    this.render();
  },

  // A working copy of the saved avatar, or a starting point when there is none.
  draftFrom( avatar ) {
    const color = avatar ? avatar.color : ( Number( this.me.id ) || 0 ) % Avatar.colors;
    return {
      kind: avatar ? avatar.kind : "icon",
      icon: avatar && avatar.icon ? avatar.icon : Avatar.icons[ 0 ],
      emoji: avatar && avatar.emoji ? avatar.emoji : "",
      color: color,
      image: avatar && avatar.image ? avatar.image : 0,
    };
  },

  buildIcons() {
    const grid = Dom.get( "avatar-icon-grid" );
    Dom.clear( grid );
    Avatar.icons.forEach( ( name ) => {
      grid.appendChild( Dom.el( "button" , {
        class: "btn btn-outline-secondary" ,
        attrs: { type: "button" , "data-icon": name , "aria-pressed": "false" , "aria-label": I18n.get( "avatar.icon_option" ).replace( "{name}" , name.replace( /-/g , " " ) ) } ,
        children: [ Dom.el( "i" , { class: "bi bi-" + name , attrs: { "aria-hidden": "true" } } ) ] ,
        on: { click: () => this.pickIcon( name ) } ,
      } ) );
    } );
  },

  buildEmojis() {
    const grid = Dom.get( "avatar-emoji-grid" );
    Dom.clear( grid );
    Avatar.emojis.forEach( ( emoji ) => {
      grid.appendChild( Dom.el( "button" , {
        class: "btn btn-outline-secondary" ,
        text: emoji ,
        attrs: { type: "button" , "data-emoji": emoji , "aria-pressed": "false" , "aria-label": emoji } ,
        on: { click: () => this.pickEmoji( emoji ) } ,
      } ) );
    } );
  },

  buildColors() {
    const row = Dom.get( "avatar-color-row" );
    Dom.clear( row );
    for ( let color = 0; color < Avatar.colors; color += 1 ) {
      row.appendChild( Dom.el( "button" , {
        class: "avatar-picker-swatch avatar-color-" + color ,
        attrs: { type: "button" , "data-color": String( color ) , "aria-pressed": "false" , "aria-label": I18n.get( "avatar.color_option" ).replace( "{n}" , String( color + 1 ) ) } ,
        on: { click: () => this.pickColor( color ) } ,
      } ) );
    }
  },

  setKind( kind ) {
    this.draft.kind = kind;
    this.render();
  },

  pickIcon( name ) {
    this.draft.kind = "icon";
    this.draft.icon = name;
    this.render();
  },

  pickEmoji( emoji ) {
    this.draft.kind = "emoji";
    this.draft.emoji = emoji;
    Dom.get( "avatar-emoji-input" ).value = emoji;
    this.render();
  },

  pickColor( color ) {
    this.draft.color = color;
    this.render();
  },

  onEmojiTyped( event ) {
    this.draft.emoji = event.target.value.trim();
    this.render();
  },

  onFileChosen( event ) {
    const file = event.target.files && event.target.files[ 0 ];
    this.releaseFile();
    if ( !file ) {
      this.render();
      return;
    }
    // Refuse anything that is not a picture before it goes anywhere.
    if ( !file.type || !file.type.startsWith( "image/" ) ) {
      event.target.value = "";
      Dom.toast( I18n.get( "avatar.not_image" ) , "error" );
      this.render();
      return;
    }
    this.file = file;
    this.draft.kind = "image";
    this.render();
    // The page's content security policy allows data: pictures but not blob:
    // ones, so the preview is the file read as a data URL.
    const reader = new FileReader();
    reader.onload = () => {
      if ( this.file !== file ) return;
      this.fileUrl = String( reader.result );
      this.render();
    };
    reader.readAsDataURL( file );
  },

  releaseFile() {
    this.file = null;
    this.fileUrl = null;
  },

  // Redraws everything that depends on the draft: the preview, which tab is
  // showing, and which buttons are selected.
  render() {
    const draft = this.draft;
    const preview = Dom.get( "avatar-preview" );
    Dom.swap( preview , this.previewNode() );

    [ "icon" , "emoji" , "image" ].forEach( ( kind ) => {
      Dom.get( "avatar-tab-" + kind ).setAttribute( "aria-pressed" , String( draft.kind === kind ) );
      Dom.get( "avatar-tab-" + kind ).classList.toggle( "active" , draft.kind === kind );
    } );
    Dom.show( Dom.get( "avatar-icon-section" ) , draft.kind === "icon" );
    Dom.show( Dom.get( "avatar-emoji-section" ) , draft.kind === "emoji" );
    Dom.show( Dom.get( "avatar-color-section" ) , draft.kind !== "image" );
    Dom.show( Dom.get( "avatar-image-section" ) , draft.kind === "image" );

    Dom.all( "#avatar-icon-grid button" ).forEach( ( button ) => {
      button.setAttribute( "aria-pressed" , String( button.getAttribute( "data-icon" ) === draft.icon ) );
    } );
    Dom.all( "#avatar-emoji-grid button" ).forEach( ( button ) => {
      button.setAttribute( "aria-pressed" , String( button.getAttribute( "data-emoji" ) === draft.emoji ) );
    } );
    Dom.all( "#avatar-color-row button" ).forEach( ( button ) => {
      button.setAttribute( "aria-pressed" , String( Number( button.getAttribute( "data-color" ) ) === draft.color ) );
    } );
  },

  // The large avatar for the current draft. A picture picked but not saved yet
  // is shown straight from the file.
  previewNode() {
    const draft = this.draft;
    if ( draft.kind === "image" && this.fileUrl ) {
      return Dom.el( "span" , { class: "avatar avatar-lg avatar-image" , attrs: { "aria-hidden": "true" } , children: [
        Dom.el( "img" , { attrs: { src: this.fileUrl , alt: "" } } ) ,
      ] } );
    }
    let avatar = null;
    if ( draft.kind === "icon" ) {
      avatar = { kind: "icon" , icon: draft.icon , emoji: "" , color: draft.color , image: 0 };
    } else if ( draft.kind === "emoji" && draft.emoji ) {
      avatar = { kind: "emoji" , icon: "" , emoji: draft.emoji , color: draft.color , image: 0 };
    } else if ( draft.kind === "image" && draft.image ) {
      avatar = { kind: "image" , icon: "" , emoji: "" , color: draft.color , image: draft.image };
    }
    return Avatar.el( { id: this.me.id , display_name: this.me.display_name , avatar: avatar } , "lg" );
  },

  async onSave() {
    const draft = this.draft;
    try {
      let reply;
      if ( draft.kind === "image" ) {
        if ( !this.file ) {
          Dom.toast( I18n.get( "avatar.need_file" ) , "error" );
          return;
        }
        const blob = await this.scale( this.file );
        reply = await Api.uploadAvatar( blob );
        this.releaseFile();
        Dom.get( "avatar-file" ).value = "";
      } else if ( draft.kind === "emoji" ) {
        if ( !draft.emoji ) {
          Dom.toast( I18n.get( "avatar.need_emoji" ) , "error" );
          return;
        }
        reply = await Api.setAvatar( { kind: "emoji" , emoji: draft.emoji , color: draft.color } );
      } else {
        reply = await Api.setAvatar( { kind: "icon" , icon: draft.icon , color: draft.color } );
      }
      this.saved( reply , "avatar.saved_toast" );
    } catch ( error ) {
      this.fail( error );
    }
  },

  async onRemove() {
    if ( !( await Dom.confirm( I18n.get( "avatar.remove_confirm" ) ) ) ) return;
    try {
      const reply = await Api.clearAvatar();
      this.releaseFile();
      Dom.get( "avatar-file" ).value = "";
      Dom.get( "avatar-emoji-input" ).value = "";
      this.saved( reply , "avatar.removed_toast" );
    } catch ( error ) {
      this.fail( error );
    }
  },

  // The server answered with the updated person: tell the rest of the page.
  saved( reply , toast ) {
    Avatar.remember( reply.person );
    this.me.avatar = reply.person.avatar || null;
    this.draft = this.draftFrom( this.me.avatar );
    window.dispatchEvent( new CustomEvent( "people-changed" ) );
    this.render();
    Dom.toast( I18n.get( toast ) , "ok" );
  },

  fail( error ) {
    const message = error && error.message ? error.message : "";
    if ( message === "avatar_bad_image" ) {
      Dom.toast( I18n.get( "avatar.bad_image" ) , "error" );
    } else if ( message === "avatar_too_large" ) {
      Dom.toast( I18n.get( "avatar.too_large" ) , "error" );
    } else {
      App.showError( message );
    }
  },

  // Draws the file onto a canvas, centered and cropped square, at most
  // 512 by 512, and answers it as a PNG (or a JPEG when the PNG is big).
  // createImageBitmap reads the file without an address, which the page's
  // content security policy would refuse for a blob: one.
  async scale( file ) {
    let image;
    try {
      image = await createImageBitmap( file );
    } catch ( error ) {
      throw new Error( I18n.get( "avatar.read_failed" ) );
    }
    const side = Math.min( image.width , image.height );
    if ( !side ) throw new Error( I18n.get( "avatar.read_failed" ) );
    const target = Math.min( side , 512 );
    const canvas = document.createElement( "canvas" );
    canvas.width = target;
    canvas.height = target;
    const left = ( image.width - side ) / 2;
    const top = ( image.height - side ) / 2;
    canvas.getContext( "2d" ).drawImage( image , left , top , side , side , 0 , 0 , target , target );
    if ( image.close ) image.close();
    let blob = await this.toBlob( canvas , "image/png" );
    if ( blob && blob.size > 900 * 1024 ) blob = await this.toBlob( canvas , "image/jpeg" , 0.9 );
    if ( !blob ) throw new Error( I18n.get( "avatar.read_failed" ) );
    return blob;
  },

  toBlob( canvas , type , quality ) {
    return new Promise( ( resolve ) => canvas.toBlob( resolve , type , quality ) );
  },
};
