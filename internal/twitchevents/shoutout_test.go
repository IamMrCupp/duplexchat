package twitchevents

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// Shoutouts received and charity donations (#110 step 9):
// channel.shoutout.receive and channel.charity_campaign.donate, v1.

const (
	shoutoutScope = "moderator:read:shoutouts"
	charityScope  = "channel:read:charity"
)

func shoutoutMsg(id string, viewers int) string {
	return notification(id, "channel.shoutout.receive", ts, fmt.Sprintf(`{"broadcaster_user_id":"123","broadcaster_user_login":"iammrcupp","broadcaster_user_name":"IamMrCupp","from_broadcaster_user_id":"55","from_broadcaster_user_login":"friendly","from_broadcaster_user_name":"Friendly","viewer_count":%d,"started_at":"2026-12-06T19:59:40Z"}`, viewers))
}

func charityMsg(id string, value, places int, currency, charity string) string {
	return notification(id, "channel.charity_campaign.donate", ts, fmt.Sprintf(`{"id":"d-%s","campaign_id":"c1","broadcaster_user_id":"123","broadcaster_user_login":"iammrcupp","broadcaster_user_name":"IamMrCupp","user_id":"77","user_login":"viewer","user_name":"Viewer","charity_name":%q,"charity_description":"Clean water","charity_logo":"https://example.org/logo.png","charity_website":"https://example.org","amount":{"value":%d,"decimal_places":%d,"currency":%q}}`, id, charity, value, places, currency))
}

// Both ticked with their scopes: shoutouts subscribe with the moderator in
// the condition, charity on the broadcaster alone, and each line has its
// typed event; charity's carries the money.
func TestShoutoutsAndCharitySubscribeAndShow(t *testing.T) {
	srv := newServer(t)
	s := newSetup(t, srv.URL)
	s.kinds.Store([]string{"follow", "shoutout", "charity"})
	s.tok.scopes = append(allScopes(), shoutoutScope, charityScope)
	s.start(t)
	conn := srv.next(t)
	conn.WriteText(welcome("s1", 30))
	eventually(t, "live", func() bool { return s.rec.lastStatus() == "live:" })
	if got := strings.Join(s.helix.types(), " "); got != "channel.follow@s1 channel.shoutout.receive@s1 channel.charity_campaign.donate@s1" {
		t.Fatalf("subscriptions = %s", got)
	}
	s.helix.mu.Lock()
	so, ch := s.helix.calls[1], s.helix.calls[2]
	s.helix.mu.Unlock()
	if got := fmt.Sprintf("%v %v", so["version"], so["condition"]); got != "1 map[broadcaster_user_id:123 moderator_user_id:123]" {
		t.Errorf("shoutout request = %s", got)
	}
	if got := fmt.Sprintf("%v %v", ch["version"], ch["condition"]); got != "1 map[broadcaster_user_id:123]" {
		t.Errorf("charity request = %s", got)
	}

	conn.WriteText(shoutoutMsg("m1", 1234))
	conn.WriteText(charityMsg("m2", 500, 2, "USD", "Water.org"))
	eventually(t, "two lines", func() bool { return len(s.rec.get(&s.rec.lines)) == 2 })
	time.Sleep(50 * time.Millisecond)
	l := s.rec.get(&s.rec.lines)
	want := []string{
		`{"id":"tw:es:m1","kind":"system","author":{"name":"Friendly","color":null,"roles":[],"key":"friendly"},"parts":[],"system":"Shoutout from Friendly to 1234 viewers!","event":{"platform_id":"m1","at":"2026-12-06T19:59:40Z","platform":"twitch","kind":"shoutout","user":{"id":"55","login":"friendly","display":"Friendly"}}}`,
		`{"id":"tw:es:m2","kind":"system","author":{"name":"Viewer","color":null,"roles":[],"key":"viewer"},"parts":[],"system":"Viewer donated 5.00 USD to Water.org","event":{"platform_id":"m2","at":"2026-12-06T20:00:00Z","platform":"twitch","kind":"charity","user":{"id":"77","login":"viewer","display":"Viewer"},"amount":{"micros":5000000,"currency":"USD"},"usd_cents":500}}`,
	}
	if len(l) != 2 {
		t.Fatalf("lines = %v", l)
	}
	for i := range want {
		if l[i] != want[i] {
			t.Errorf("line %d\n got %s\nwant %s", i, l[i], want[i])
		}
	}
	if lg := s.rec.get(&s.rec.logs); len(lg) != 0 {
		t.Errorf("logs = %v", lg)
	}
}

// Amounts in other currencies and with other decimal places; ones that
// can't be held exactly show the line without an amount; no viewer count.
func TestShoutoutAndCharityLines(t *testing.T) {
	for _, c := range []struct {
		msg, text, amount string // amount: "" = none in the event
	}{
		{shoutoutMsg("a", 0), "Shoutout from Friendly!", ""},
		{shoutoutMsg("b", 1), "Shoutout from Friendly to 1 viewer!", ""},
		{charityMsg("c", 1050, 2, "eur", "Water.org"), "Viewer donated 10.50 EUR to Water.org", `"amount":{"micros":10500000,"currency":"EUR"}`},
		{charityMsg("d", 1000, 0, "JPY", "Water.org"), "Viewer donated 1000 JPY to Water.org", `"amount":{"micros":1000000000,"currency":"JPY"}`},
		{charityMsg("e", 1234, 3, "KWD", "Water.org"), "Viewer donated 1.234 KWD to Water.org", `"amount":{"micros":1234000,"currency":"KWD"}`},
		{charityMsg("f", 5, 2, "USD", ""), "Viewer donated 0.05 USD", `"usd_cents":5`},
		{charityMsg("g", -5, 2, "USD", "Water.org"), "Viewer donated to Water.org", ""},
		{charityMsg("h", 5, 9, "USD", "Water.org"), "Viewer donated to Water.org", ""},
		{charityMsg("i", 5, 2, "", "Water.org"), "Viewer donated to Water.org", ""},
	} {
		s := newSetup(t, "")
		s.c.init()
		live := map[string]bool{"channel.shoutout.receive": true, "channel.charity_campaign.donate": true}
		s.c.handle(want{h: s.rec.handlers()}, []byte(c.msg), live)
		l := s.rec.get(&s.rec.lines)
		if len(l) != 1 || !strings.Contains(l[0], `"system":"`+c.text+`"`) {
			t.Errorf("want %q, lines = %v", c.text, l)
			continue
		}
		if c.amount == "" && strings.Contains(l[0], `"amount"`) || c.amount != "" && !strings.Contains(l[0], c.amount) {
			t.Errorf("%q: amount in %s, want %q", c.text, l[0], c.amount)
		}
		if !strings.Contains(l[0], `"event":`) {
			t.Errorf("%q: no event object", c.text)
		}
	}
	s := newSetup(t, "")
	s.c.init()
	live := map[string]bool{"channel.shoutout.receive": true, "channel.charity_campaign.donate": true}
	s.c.handle(want{h: s.rec.handlers()}, []byte(notification("j1", "channel.shoutout.receive", ts, `{"viewer_count":"x"}`)), live)
	s.c.handle(want{h: s.rec.handlers()}, []byte(notification("j2", "channel.charity_campaign.donate", ts, `{"amount":[]}`)), live)
	if lg := s.rec.get(&s.rec.logs); len(s.rec.get(&s.rec.lines)) != 0 || len(lg) != 2 || !strings.HasPrefix(lg[0], "shoutout event: ") || !strings.HasPrefix(lg[1], "charity event: ") {
		t.Errorf("junk: logs = %v", lg)
	}
}

// Off unless ticked; one ticked without its scope says so, the other runs.
func TestShoutoutsAndCharityGating(t *testing.T) {
	srv := newServer(t)
	s := newSetup(t, srv.URL)
	s.tok.scopes = append(allScopes(), shoutoutScope, charityScope)
	s.start(t)
	srv.next(t).WriteText(welcome("s1", 30))
	eventually(t, "live", func() bool { return s.rec.lastStatus() == "live:" })
	if got := strings.Join(s.helix.types(), " "); strings.Contains(got, "shoutout") || strings.Contains(got, "charity") {
		t.Errorf("kinds off, subscriptions = %s", got)
	}

	srv2 := newServer(t)
	s2 := newSetup(t, srv2.URL)
	s2.kinds.Store([]string{"shoutout", "charity"})
	s2.tok.scopes = []string{charityScope}
	s2.start(t)
	conn := srv2.next(t)
	conn.WriteText(welcome("s2", 30))
	eventually(t, "live", func() bool { return strings.HasPrefix(s2.rec.lastStatus(), "live:") })
	if got := s2.rec.lastStatus(); got != "live:shoutouts: needs permission on /setup" {
		t.Errorf("status = %s", got)
	}
	conn.WriteText(shoutoutMsg("m1", 5)) // not subscribed
	conn.WriteText(charityMsg("m2", 500, 2, "USD", "Water.org"))
	eventually(t, "the donation", func() bool { return len(s2.rec.get(&s2.rec.lines)) == 1 })
	if l := s2.rec.get(&s2.rec.lines); !strings.Contains(l[0], `"kind":"charity"`) {
		t.Errorf("lines = %v", l)
	}
}
