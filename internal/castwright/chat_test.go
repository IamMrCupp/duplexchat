package castwright

import (
	"encoding/json"
	"strings"
	"testing"
)

func mapOne(t *testing.T, m *chatMapper, frame string) (string, string, bool) {
	t.Helper()
	p, platform, ok := m.mapFrame([]byte(frame))
	if !ok {
		return "", "", false
	}
	b, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b), platform, true
}

func TestMapMessages(t *testing.T) {
	cases := []struct {
		name, frame, want string
	}{
		{"a YouTube Super Chat is a highlight, its amount first",
			`{"type":"msg","id":"LCC.1","kind":"super","author":{"name":"Flux Pen","color":null,"roles":["member"],"key":"UCx9"},"parts":[{"t":"text","v":"for the flux budget"}],"amount":"$5.00","colors":{"header":"#ffb300"},"source":"yt1","platform":"youtube","channel":"UCq3","ts":1796674563000}`,
			`{"event":"chat.message","data":{"id":"LCC.1","at":"2026-12-07T20:16:03.000Z","platform":"youtube","channel":"UCq3","user":{"id":"UCx9","display":"Flux Pen","roles":["member"]},"parts":[{"type":"text","text":"$5.00 for the flux budget"}],"kind":"highlight"}}`},
		{"a Super Sticker has no words: the amount stands alone",
			`{"type":"msg","id":"LCC.2","kind":"super","author":{"name":"A","roles":[],"key":"UCa"},"parts":[],"amount":"£2.00","source":"yt1","platform":"youtube","channel":"UCq3","ts":1796674563000}`,
			`{"event":"chat.message","data":{"id":"LCC.2","at":"2026-12-07T20:16:03.000Z","platform":"youtube","channel":"UCq3","user":{"id":"UCa","display":"A"},"parts":[{"type":"text","text":"£2.00"}],"kind":"highlight"}}`},
		{"a system line's text is its part",
			`{"type":"msg","id":"tw-sub","kind":"system","author":{"name":"ExampleSub","roles":[],"key":"examplesub"},"parts":[],"system":"ExampleSub subscribed with Prime.","source":"tw1","platform":"twitch","channel":"iammrcupp","ts":1796674563000}`,
			`{"event":"chat.message","data":{"id":"tw-sub","at":"2026-12-07T20:16:03.000Z","platform":"twitch","channel":"iammrcupp","user":{"id":"examplesub","login":"examplesub","display":"ExampleSub"},"parts":[{"type":"text","text":"ExampleSub subscribed with Prime."}],"kind":"system"}}`},
		{"a resub with words: the system line, then the words",
			`{"type":"msg","id":"tw-re","kind":"system","author":{"name":"X","roles":["sub"],"key":"x"},"parts":[{"t":"text","v":"hi"}],"system":"X resubscribed.","source":"tw1","platform":"twitch","channel":"c","ts":1796674563000}`,
			`{"event":"chat.message","data":{"id":"tw-re","at":"2026-12-07T20:16:03.000Z","platform":"twitch","channel":"c","user":{"id":"x","login":"x","display":"X","roles":["subscriber"]},"parts":[{"type":"text","text":"X resubscribed. — hi"}],"kind":"system"}}`},
		{"roles map to the engine's names, unknown ones and a bad colour are left out",
			`{"type":"msg","id":"m","kind":"chat","author":{"name":"O","color":"red","roles":["owner","mod","vip","sub","founder-ish"],"key":"o"},"parts":[{"t":"text","v":"x"}],"source":"tw1","platform":"twitch","channel":"c","ts":1796674563000}`,
			`{"event":"chat.message","data":{"id":"m","at":"2026-12-07T20:16:03.000Z","platform":"twitch","channel":"c","user":{"id":"o","login":"o","display":"O","roles":["broadcaster","moderator","vip","subscriber"]},"parts":[{"type":"text","text":"x"}],"kind":"chat"}}`},
		{"an emote that isn't https becomes its text, and text parts join",
			`{"type":"msg","id":"m","kind":"chat","author":{"name":"O","roles":[],"key":"o"},"parts":[{"t":"text","v":"a "},{"t":"emote","url":"http://x/e.png","alt":"LUL"},{"t":"text","v":" b"}],"source":"tw1","platform":"twitch","channel":"c","ts":1796674563000}`,
			`{"event":"chat.message","data":{"id":"m","at":"2026-12-07T20:16:03.000Z","platform":"twitch","channel":"c","user":{"id":"o","login":"o","display":"O"},"parts":[{"type":"text","text":"a LUL b"}],"kind":"chat"}}`},
		{"no channel: the platform stands in",
			`{"type":"msg","id":"m","kind":"chat","author":{"name":"O","roles":[],"key":"o"},"parts":[{"t":"text","v":"x"}],"source":"test","platform":"youtube","channel":"","ts":1796674563000}`,
			`{"event":"chat.message","data":{"id":"m","at":"2026-12-07T20:16:03.000Z","platform":"youtube","channel":"youtube","user":{"id":"o","display":"O"},"parts":[{"type":"text","text":"x"}],"kind":"chat"}}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, _, ok := mapOne(t, newChatMapper(nil), c.frame)
			if !ok {
				t.Fatal("not mapped")
			}
			if got != c.want {
				t.Errorf("got  %s\nwant %s", got, c.want)
			}
		})
	}
}

func TestMapSkips(t *testing.T) {
	for name, frame := range map[string]string{
		"not JSON":                               `{`,
		"a heartbeat-ish":                        `{"type":"viewers","viewers":{}}`,
		"no id":                                  `{"type":"msg","kind":"chat","author":{"name":"a","key":"a"},"parts":[{"t":"text","v":"x"}],"platform":"twitch"}`,
		"unknown platform":                       `{"type":"msg","id":"m","kind":"chat","author":{"name":"a","key":"a"},"parts":[{"t":"text","v":"x"}],"platform":"kick"}`,
		"no author":                              `{"type":"msg","id":"m","kind":"chat","parts":[{"t":"text","v":"x"}],"platform":"twitch"}`,
		"nothing to show":                        `{"type":"msg","id":"m","kind":"chat","author":{"name":"a","key":"a"},"parts":[],"platform":"twitch"}`,
		"a remove for a message never published": `{"type":"remove","id":"zzz"}`,
		"a removeAuthor from an unknown source":  `{"type":"removeAuthor","source":"nope","key":"k"}`,
	} {
		if got, _, ok := mapOne(t, newChatMapper(nil), frame); ok {
			t.Errorf("%s: mapped to %s", name, got)
		}
	}
}

// The engine's limits: 2048 bytes of text across the parts, 200 parts.
func TestMapLimits(t *testing.T) {
	long := strings.Repeat("é", 3000) // 6000 bytes
	frame := `{"type":"msg","id":"m","kind":"chat","author":{"name":"a","key":"a"},"parts":[{"t":"text","v":"` + long + `"}],"platform":"twitch","channel":"c","ts":0}`
	p, _, ok := newChatMapper(nil).mapFrame([]byte(frame))
	if !ok {
		t.Fatal("not mapped")
	}
	msg := p.Data.(ChatMessage)
	if n := len(msg.Parts[0].Text); n > maxTextBytes || n < maxTextBytes-1 {
		t.Errorf("text is %d bytes", n)
	}
	if !strings.HasSuffix(msg.Parts[0].Text, "é") {
		t.Error("a character was split")
	}

	var parts []string
	for i := 0; i < 300; i++ {
		parts = append(parts, `{"t":"emote","url":"https://e/1.png","alt":"E"}`)
	}
	frame = `{"type":"msg","id":"m","kind":"chat","author":{"name":"a","key":"a"},"parts":[` + strings.Join(parts, ",") + `],"platform":"twitch","channel":"c","ts":0}`
	p, _, _ = newChatMapper(nil).mapFrame([]byte(frame))
	if n := len(p.Data.(ChatMessage).Parts); n != maxParts {
		t.Errorf("%d parts", n)
	}
}

// A delete names the platform the message came from; a removeAuthor or a
// clear of one source, that source's platform, learned from the feed or
// asked of the panel.
func TestMapEditsFindTheirPlatform(t *testing.T) {
	m := newChatMapper(func(id string) string {
		if id == "yt-panel" {
			return "youtube"
		}
		return ""
	})
	mapOne(t, m, `{"type":"status","sources":[{"id":"tw-status","platform":"twitch"}]}`)
	mapOne(t, m, `{"type":"msg","id":"y1","kind":"chat","author":{"name":"a","key":"a"},"parts":[{"t":"text","v":"x"}],"source":"yt-feed","platform":"youtube","channel":"c","ts":0}`)
	for frame, want := range map[string]string{
		`{"type":"remove","id":"y1"}`:                               `{"event":"chat.delete","data":{"platform":"youtube","id":"y1"}}`,
		`{"type":"removeAuthor","source":"tw-status","key":"bob"}`:  `{"event":"chat.delete-user","data":{"platform":"twitch","user":{"id":"bob","login":"bob"}}}`,
		`{"type":"removeAuthor","source":"yt-panel","key":"UCbob"}`: `{"event":"chat.delete-user","data":{"platform":"youtube","user":{"id":"UCbob"}}}`,
		`{"type":"clear","source":"yt-feed"}`:                       `{"event":"chat.clear","data":{"platform":"youtube"}}`,
		`{"type":"clear"}`:                                          `{"event":"chat.clear","data":{}}`,
	} {
		got, _, ok := mapOne(t, m, frame)
		if !ok || got != want {
			t.Errorf("%s → %s (%v), want %s", frame, got, ok, want)
		}
	}
}

// The ids kept for deletes are capped.
func TestMapRecentCapped(t *testing.T) {
	m := newChatMapper(nil)
	for i := 0; i < recentCap+50; i++ {
		m.remember(strings.Repeat("x", 1)+string(rune('a'+i%26))+strings.Repeat("y", i), "twitch")
	}
	if len(m.recent) != recentCap || len(m.order) != recentCap {
		t.Errorf("kept %d / %d", len(m.recent), len(m.order))
	}
}
