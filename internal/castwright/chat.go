package castwright

import (
	"encoding/json"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// The feed's frames as the pages get them (hub, app.BuildMsg), mapped onto
// the engine's chat stream (plugin API §8: ChatMessage, chat.delete,
// chat.delete-user, chat.clear). Everything the engine's schema would refuse
// is mended or left out here, so a publish is never a 400.

// Engine limits (§8, chat-message.schema.json).
const (
	maxTextBytes = 2048 // text across a message's parts
	maxParts     = 200
	maxID        = 200
	maxName      = 100
	maxRoles     = 16
	maxEmoteURL  = 500
)

// feedFrame is one frame of the feed: a message, or one of its edits.
type feedFrame struct {
	Type     string          `json:"type"`
	ID       string          `json:"id"`
	Source   string          `json:"source"`
	Key      string          `json:"key"`
	Platform string          `json:"platform"`
	Channel  string          `json:"channel"`
	TS       *float64        `json:"ts"`
	Kind     string          `json:"kind"`
	Author   *feedAuthor     `json:"author"`
	Parts    []feedPart      `json:"parts"`
	System   string          `json:"system"`
	Amount   string          `json:"amount"`
	Sources  []feedSource    `json:"sources"`
	Event    json.RawMessage `json:"event"`
}

type feedAuthor struct {
	Name  string   `json:"name"`
	Color *string  `json:"color"`
	Roles []string `json:"roles"`
	Key   *string  `json:"key"`
}

type feedPart struct {
	T   string `json:"t"`
	V   string `json:"v"`
	URL string `json:"url"`
	Alt string `json:"alt"`
}

type feedSource struct {
	ID       string `json:"id"`
	Platform string `json:"platform"`
}

// ChatMessage is the engine's ChatMessage, as a provider sends it (the
// engine sets provider).
type ChatMessage struct {
	ID       string     `json:"id"`
	At       string     `json:"at"`
	Platform string     `json:"platform"`
	Channel  string     `json:"channel"`
	User     ChatUser   `json:"user"`
	Parts    []ChatPart `json:"parts"`
	Kind     string     `json:"kind"`
}

// ChatUser is who sent it.
type ChatUser struct {
	ID      string   `json:"id"`
	Login   string   `json:"login,omitempty"`
	Display string   `json:"display"`
	Color   string   `json:"color,omitempty"`
	Roles   []string `json:"roles,omitempty"`
}

// ChatPart is text or an emote.
type ChatPart struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
	URL  string `json:"url,omitempty"`
	Alt  string `json:"alt,omitempty"`
}

// chatEvent is chat.publish's params: the frame clients will hear.
type chatEvent struct {
	Event string `json:"event"`
	Data  any    `json:"data"`
}

type deleteData struct {
	Platform string `json:"platform"`
	ID       string `json:"id"`
}

type deleteUserData struct {
	Platform string        `json:"platform"`
	User     deleteUserRef `json:"user"`
}

type deleteUserRef struct {
	ID    string `json:"id"`
	Login string `json:"login,omitempty"`
}

type clearData struct {
	Platform string `json:"platform,omitempty"`
}

// roles maps the pages' role names to the engine's known ones. Others are
// left out: the engine's list is open, but these are all the pages have.
var roles = map[string]string{
	"owner": "broadcaster", "mod": "moderator", "vip": "vip", "sub": "subscriber",
	"member": "member", "verified": "verified",
}

var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// chatMapper turns feed frames into chat.publish params. It remembers which
// platform each source and recent message belongs to, because the feed's
// edits name a source or a message id and the engine's name a platform.
// It's used by one goroutine.
type chatMapper struct {
	sourcePlatform func(id string) string // the panel's sources; may be nil
	learned        map[string]string      // source id → platform, from the feed
	recent         map[string]string      // message id → platform
	order          []string               // recent's ids, oldest first
}

// recentCap is how many message ids are kept for chat.delete. The pages
// keep 100; a delete for anything older finds nothing there either.
const recentCap = 500

func newChatMapper(sourcePlatform func(string) string) *chatMapper {
	return &chatMapper{sourcePlatform: sourcePlatform, learned: map[string]string{}, recent: map[string]string{}}
}

func knownPlatform(p string) bool { return p == "twitch" || p == "youtube" }

func (m *chatMapper) platformOf(source string) string {
	if p := m.learned[source]; p != "" {
		return p
	}
	if m.sourcePlatform != nil {
		return m.sourcePlatform(source)
	}
	return ""
}

func (m *chatMapper) remember(id, platform string) {
	if _, ok := m.recent[id]; ok {
		return
	}
	m.recent[id] = platform
	m.order = append(m.order, id)
	if len(m.order) > recentCap {
		delete(m.recent, m.order[0])
		m.order = m.order[1:]
	}
}

// mapFrame is what to publish for a feed frame: its chat.publish params and
// the platform it's for ("" for every platform this copy provides), or
// ok=false for a frame the chat stream has no use for.
func (m *chatMapper) mapFrame(raw []byte) (params chatEvent, platform string, ok bool) {
	var f feedFrame
	if err := json.Unmarshal(raw, &f); err != nil {
		return chatEvent{}, "", false
	}
	switch f.Type {
	case "status":
		for _, s := range f.Sources {
			if s.ID != "" && knownPlatform(s.Platform) {
				m.learned[s.ID] = s.Platform
			}
		}
	case "msg":
		if f.Source != "" && knownPlatform(f.Platform) {
			m.learned[f.Source] = f.Platform
		}
		msg, ok := toChatMessage(f)
		if !ok {
			return chatEvent{}, "", false
		}
		m.remember(msg.ID, msg.Platform)
		return chatEvent{"chat.message", msg}, msg.Platform, true
	case "remove":
		p := m.recent[f.ID]
		if p == "" || f.ID == "" {
			return chatEvent{}, "", false
		}
		return chatEvent{"chat.delete", deleteData{p, f.ID}}, p, true
	case "removeAuthor":
		p := m.platformOf(f.Source)
		if !knownPlatform(p) || f.Key == "" || utf8.RuneCountInString(f.Key) > maxName {
			return chatEvent{}, "", false
		}
		ref := deleteUserRef{ID: f.Key}
		if p == "twitch" {
			ref.Login = f.Key
		}
		return chatEvent{"chat.delete-user", deleteUserData{p, ref}}, p, true
	case "clear":
		if f.Source == "" {
			return chatEvent{"chat.clear", clearData{}}, "", true
		}
		// One source's chat. The engine's stream has a platform's, so a
		// clear of one Twitch source clears its Twitch chat.
		p := m.platformOf(f.Source)
		if !knownPlatform(p) {
			return chatEvent{}, "", false
		}
		return chatEvent{"chat.clear", clearData{p}}, p, true
	}
	return chatEvent{}, "", false
}

// toChatMessage maps one feed message. ok=false when it can't be one: no
// id, an unknown platform, nobody who sent it, nothing to show.
func toChatMessage(f feedFrame) (ChatMessage, bool) {
	if f.ID == "" || utf8.RuneCountInString(f.ID) > maxID || !knownPlatform(f.Platform) || f.Author == nil {
		return ChatMessage{}, false
	}
	msg := ChatMessage{ID: f.ID, Platform: f.Platform, Kind: "chat"}

	at := time.Now()
	if f.TS != nil {
		at = time.UnixMilli(int64(*f.TS))
	}
	msg.At = at.UTC().Format("2006-01-02T15:04:05.000Z")

	msg.Channel = clip(f.Channel, maxName)
	if msg.Channel == "" {
		msg.Channel = f.Platform
	}

	u := ChatUser{Display: clip(strings.TrimSpace(f.Author.Name), maxName)}
	if f.Author.Key != nil {
		u.ID = clip(*f.Author.Key, maxName)
	}
	if u.Display == "" {
		u.Display = u.ID
	}
	if u.ID == "" {
		u.ID = u.Display
	}
	if u.ID == "" {
		return ChatMessage{}, false
	}
	if f.Platform == "twitch" {
		u.Login = u.ID // the Twitch reader keys authors by login
	}
	if f.Author.Color != nil && hexColor.MatchString(*f.Author.Color) {
		u.Color = *f.Author.Color
	}
	seen := map[string]bool{}
	for _, r := range f.Author.Roles {
		if r2 := roles[r]; r2 != "" && !seen[r2] && len(u.Roles) < maxRoles {
			seen[r2] = true
			u.Roles = append(u.Roles, r2)
		}
	}
	msg.User = u

	switch f.Kind {
	case "system":
		msg.Kind = "system"
	case "super", "member":
		msg.Kind = "highlight" // paid: a Super Chat, a Super Sticker, a membership
	}

	budget := maxTextBytes
	addText := func(s string) {
		if s == "" || budget <= 0 || len(msg.Parts) >= maxParts {
			return
		}
		s = clipBytes(s, budget)
		budget -= len(s)
		// two text parts in a row read the same as one
		if n := len(msg.Parts); n > 0 && msg.Parts[n-1].Type == "text" {
			msg.Parts[n-1].Text += s
			return
		}
		msg.Parts = append(msg.Parts, ChatPart{Type: "text", Text: s})
	}
	// A system line's text, and a paid message's amount, come first: they're
	// what the pages show above the viewer's own words.
	if f.System != "" {
		addText(f.System)
		if len(f.Parts) > 0 {
			addText(" — ")
		}
	}
	if f.Kind == "super" && f.Amount != "" {
		addText(f.Amount)
		if len(f.Parts) > 0 {
			addText(" ")
		}
	}
	for _, p := range f.Parts {
		switch p.T {
		case "text":
			addText(p.V)
		case "emote":
			alt := clipBytes(p.Alt, 100)
			if strings.HasPrefix(p.URL, "https://") && len(p.URL) <= maxEmoteURL && alt != "" && len(msg.Parts) < maxParts && budget >= len(alt) {
				budget -= len(alt)
				msg.Parts = append(msg.Parts, ChatPart{Type: "emote", URL: p.URL, Alt: alt})
			} else {
				addText(p.Alt)
			}
		}
	}
	if len(msg.Parts) == 0 {
		return ChatMessage{}, false
	}
	return msg, true
}

// clip keeps at most n characters.
func clip(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)
	return string(r[:n])
}

// clipBytes keeps at most n bytes, never splitting a character.
func clipBytes(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}
