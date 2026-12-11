'use strict';
// The fonts folder as @font-face rules: every *.ttf/otf/woff/woff2 there,
// named after its file without the extension, so ?font=Name or a theme's
// --font can use it. Shared by the overlay, the dock and the theme editor.
// Not in multichat.
(function (root, factory) {
  if (typeof module === 'object' && module.exports) module.exports = factory();
  else root.FontFaces = factory();
})(typeof self !== 'undefined' ? self : this, function () {
  // family is the font-family name a file in the fonts folder goes by.
  function family(file) { return file.replace(/\.[^.]+$/, ''); }

  // css is the @font-face rules for the fonts folder's files.
  function css(files) {
    return files.map(f =>
      `@font-face{font-family:${JSON.stringify(family(f))};src:url(${JSON.stringify('/fonts/' + encodeURIComponent(f))});font-display:swap;}`
    ).join('\n');
  }

  // register adds the rules to doc and resolves to the family names.
  function register(doc) {
    return fetch('/api/fonts').then(r => r.json()).then(files => {
      const rules = css(files);
      if (rules) {
        const st = doc.createElement('style');
        st.textContent = rules;
        doc.head.appendChild(st);
      }
      return files.map(family);
    }).catch(() => []);
  }

  return { family, css, register };
});
