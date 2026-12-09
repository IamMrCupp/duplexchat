package server

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/castwright/duplexchat/internal/app"
)

// TwitchEvents is the panel's Twitch events card (duplexchat only; multichat
// has no such route, so /api/state stays as it was).
type TwitchEvents interface {
	TwitchEvents() app.TwitchEventsState
	SetTwitchEvents(on bool) app.TwitchEventsState
}

const twitchEventsPath = "/api/twitch-events"

// twitchEvents answers GET (anyone who can read /api/state) and POST
// {"on": bool} (gated like the panel's other buttons). False means the path
// isn't this route.
func (s *Server) twitchEvents(w http.ResponseWriter, r *http.Request) bool {
	if r.URL.Path != twitchEventsPath || s.opts.TwitchEvents == nil {
		return false
	}
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, s.opts.TwitchEvents.TwitchEvents())
	case http.MethodPost:
		if !s.guard(w, r, "") {
			return true
		}
		raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
		if err != nil {
			var tooBig *http.MaxBytesError
			if errors.As(err, &tooBig) {
				writeJSON(w, http.StatusBadRequest, errBody{"body too large"})
				return true
			}
			panic(err)
		}
		var body struct {
			On *bool `json:"on"`
		}
		if json.Unmarshal(raw, &body) != nil || body.On == nil {
			writeJSON(w, http.StatusBadRequest, errBody{`want {"on": true} or {"on": false}`})
			return true
		}
		writeJSON(w, http.StatusOK, s.opts.TwitchEvents.SetTwitchEvents(*body.On))
	default:
		return false
	}
	return true
}
