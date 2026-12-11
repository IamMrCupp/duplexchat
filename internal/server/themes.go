package server

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"strings"

	"github.com/castwright/duplexchat/internal/config"
	"github.com/castwright/duplexchat/internal/themes"
)

// Themes is the saved theme choice per page (#171).
type Themes interface {
	Themes() config.Object
	SetTheme(kind, name string) config.Object
}

const themesPath = "/api/themes"

// ThemeKind is one page's entry in GET /api/themes.
type ThemeKind struct {
	Theme   string          `json:"theme"`   // the saved choice
	Missing bool            `json:"missing"` // saved, but no such theme any more: the page shows the built-in look
	Themes  []themes.Choice `json:"themes"`  // what can be picked, "default" first
}

// catalog is where themes come from: the presets under the pages' themes/,
// and the user's folder.
func (s *Server) catalog() themes.Catalog {
	c := themes.Catalog{Dir: s.opts.ThemesDir}
	if s.opts.Pages != nil {
		if sub, err := fs.Sub(s.opts.Pages, "themes"); err == nil {
			c.Builtin = sub
		}
	}
	return c
}

// themeState is GET /api/themes' body, from the saved choices.
func (s *Server) themeState(saved config.Object) map[string]ThemeKind {
	c := s.catalog()
	out := map[string]ThemeKind{}
	for _, kind := range config.ThemeKinds {
		name := saved.Theme(kind)
		out[kind] = ThemeKind{Theme: name, Missing: !c.Has(kind, name), Themes: c.List(kind)}
	}
	return out
}

// themeRoutes answers the theme routes; false means none matched.
//
//	GET  /api/themes                each page's saved theme and the list to pick from
//	POST /api/themes                {"kind": "overlay", "name": "minimal"}, gated like the panel
//	GET  /themes/<kind>/<name>.css  one theme, for ?theme=name
//	GET  /theme/<kind>.css          the saved theme for that page, empty for the default
func (s *Server) themeRoutes(w http.ResponseWriter, r *http.Request) bool {
	p := r.URL.Path
	switch {
	case p == themesPath && s.opts.Themes != nil:
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, s.themeState(s.opts.Themes.Themes()))
		case http.MethodPost:
			s.setTheme(w, r)
		default:
			return false
		}
	case r.Method == http.MethodGet && strings.HasPrefix(p, "/themes/"):
		s.serveTheme(w, r)
	case r.Method == http.MethodGet && strings.HasPrefix(p, "/theme/") && strings.HasSuffix(p, ".css"):
		kind := strings.TrimSuffix(strings.TrimPrefix(p, "/theme/"), ".css")
		if !themes.ValidKind(kind) {
			return false
		}
		name := config.DefaultTheme
		if s.opts.Themes != nil {
			name = s.opts.Themes.Themes().Theme(kind)
		}
		css, ok := s.catalog().Read(kind, name)
		if !ok {
			css = []byte{} // a saved theme whose file is gone: the built-in look
		}
		writeCSS(w, css)
	default:
		return false
	}
	return true
}

// setTheme is POST /api/themes.
func (s *Server) setTheme(w http.ResponseWriter, r *http.Request) {
	if !s.guard(w, r, "") {
		return
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			writeJSON(w, http.StatusBadRequest, errBody{"body too large"})
			return
		}
		panic(err)
	}
	var body struct {
		Kind string `json:"kind"`
		Name string `json:"name"`
	}
	if json.Unmarshal(raw, &body) != nil || !themes.ValidKind(body.Kind) || !themes.ValidName(body.Name) {
		writeJSON(w, http.StatusBadRequest, errBody{`want {"kind": "overlay" or "dock", "name": "<theme>"}`})
		return
	}
	if !s.catalog().Has(body.Kind, body.Name) {
		writeJSON(w, http.StatusNotFound, errBody{"no " + body.Kind + " theme called " + body.Name})
		return
	}
	writeJSON(w, http.StatusOK, s.themeState(s.opts.Themes.SetTheme(body.Kind, body.Name)))
}

// serveTheme is GET /themes/<kind>/<name>.css: the user's file, else the
// preset, by name only — nothing with a path in it.
func (s *Server) serveTheme(w http.ResponseWriter, r *http.Request) {
	rest, err := url.PathUnescape(strings.TrimPrefix(r.URL.EscapedPath(), "/themes/"))
	kind, file, ok := strings.Cut(rest, "/")
	if err != nil || !ok || !strings.HasSuffix(file, ".css") {
		notFound(w)
		return
	}
	css, found := s.catalog().Read(kind, strings.TrimSuffix(file, ".css"))
	if !found {
		notFound(w)
		return
	}
	writeCSS(w, css)
}

func writeCSS(w http.ResponseWriter, css []byte) {
	w.Header().Set("Content-Type", contentType(".css"))
	w.Header().Set("Cache-Control", "no-cache")
	w.Write(css)
}
