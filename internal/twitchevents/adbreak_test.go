package twitchevents

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// Ad breaks (#110 step 9): channel.ad_break.begin v1.

const adScope = "channel:read:ads"

func adBreakMsg(id string, sec int, automatic bool) string {
	return notification(id, "channel.ad_break.begin", ts, fmt.Sprintf(`{"duration_seconds":%d,"started_at":"2026-12-06T19:59:50Z","is_automatic":%t,"broadcaster_user_id":"123","broadcaster_user_login":"iammrcupp","broadcaster_user_name":"IamMrCupp","requester_user_id":"123","requester_user_login":"iammrcupp","requester_user_name":"IamMrCupp"}`, sec, automatic))
}

// Ticked with its scope: subscribed v1 on the broadcaster alone, and one
// line with a typed event.
func TestAdBreakSubscribesAndShows(t *testing.T) {
	srv := newServer(t)
	s := newSetup(t, srv.URL)
	s.kinds.Store([]string{"follow", "ad_break"})
	s.tok.scopes = append(allScopes(), adScope)
	s.start(t)
	conn := srv.next(t)
	conn.WriteText(welcome("s1", 30))
	eventually(t, "live", func() bool { return s.rec.lastStatus() == "live:" })
	if got := strings.Join(s.helix.types(), " "); got != "channel.follow@s1 channel.ad_break.begin@s1" {
		t.Fatalf("subscriptions = %s", got)
	}
	s.helix.mu.Lock()
	r := s.helix.calls[1]
	s.helix.mu.Unlock()
	if got := fmt.Sprintf("%v %v", r["version"], r["condition"]); got != "1 map[broadcaster_user_id:123]" {
		t.Errorf("request = %s", got)
	}
	conn.WriteText(adBreakMsg("a1", 90, false))
	eventually(t, "the line", func() bool { return len(s.rec.get(&s.rec.lines)) == 1 })
	time.Sleep(50 * time.Millisecond)
	want := `{"id":"tw:es:a1","kind":"system","author":{"name":"Ad break","color":null,"roles":[],"key":null},"parts":[],"system":"Ad break: 1 min 30 s","event":{"platform_id":"a1","at":"2026-12-06T19:59:50Z","platform":"twitch","kind":"ad_break","user":{"display":""}}}`
	if l := s.rec.get(&s.rec.lines); len(l) != 1 || l[0] != want {
		t.Errorf("lines\n got %v\nwant %s", l, want)
	}
}

func TestAdBreakLines(t *testing.T) {
	for _, c := range []struct {
		sec  int
		auto bool
		want string
	}{
		{30, false, "Ad break: 30 s"},
		{60, false, "Ad break: 1 min"},
		{180, true, "Scheduled ad break: 3 min"},
		{95, true, "Scheduled ad break: 1 min 35 s"},
		{0, false, "Ad break: starting"},
		{-5, false, "Ad break: starting"},
	} {
		s := newSetup(t, "")
		s.c.init()
		s.c.handle(want{h: s.rec.handlers()}, []byte(adBreakMsg(fmt.Sprint("a", c.sec, c.auto), c.sec, c.auto)), map[string]bool{"channel.ad_break.begin": true})
		if l := s.rec.get(&s.rec.lines); len(l) != 1 || !strings.Contains(l[0], `"system":"`+c.want+`"`) {
			t.Errorf("%d s auto=%t: lines = %v", c.sec, c.auto, l)
		}
	}
	s := newSetup(t, "")
	s.c.init()
	s.c.handle(want{h: s.rec.handlers()}, []byte(notification("j", "channel.ad_break.begin", ts, `{"duration_seconds":"x"}`)), map[string]bool{"channel.ad_break.begin": true})
	if lg := s.rec.get(&s.rec.logs); len(s.rec.get(&s.rec.lines)) != 0 || len(lg) != 1 || !strings.HasPrefix(lg[0], "ad break event: ") {
		t.Errorf("junk: logs = %v", lg)
	}
}

// Off unless ticked; ticked without the scope, it says so and the rest
// carries on.
func TestAdBreakGating(t *testing.T) {
	srv := newServer(t)
	s := newSetup(t, srv.URL)
	s.tok.scopes = append(allScopes(), adScope)
	s.start(t)
	srv.next(t).WriteText(welcome("s1", 30))
	eventually(t, "live", func() bool { return s.rec.lastStatus() == "live:" })
	if got := strings.Join(s.helix.types(), " "); strings.Contains(got, "ad_break") {
		t.Errorf("kind off, subscriptions = %s", got)
	}

	srv2 := newServer(t)
	s2 := newSetup(t, srv2.URL)
	s2.kinds.Store([]string{"follow", "ad_break"})
	s2.start(t)
	srv2.next(t).WriteText(welcome("s2", 30))
	eventually(t, "live", func() bool { return strings.HasPrefix(s2.rec.lastStatus(), "live:") })
	if got := s2.rec.lastStatus(); got != "live:ad breaks: needs permission on /setup" {
		t.Errorf("status = %s", got)
	}
}
