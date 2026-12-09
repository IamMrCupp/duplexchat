package twitchevents

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// Hype trains (#110 step 8): channel.hype_train.begin and .end v2.

const hypeScope = "channel:read:hype_train"

func hypeSetup(t *testing.T, url string) *setup {
	s := newSetup(t, url)
	s.kinds.Store([]string{"follow", "redemption", "hype_train"})
	s.tok.scopes = append(allScopes(), hypeScope)
	return s
}

// Shaped like Twitch's v2 examples, trimmed of nothing the client reads.
func hypeBegin(id, typ string, shared bool) string {
	return notification(id, "channel.hype_train.begin", ts, fmt.Sprintf(`{"id":"train1","broadcaster_user_id":"123","broadcaster_user_login":"iammrcupp","broadcaster_user_name":"IamMrCupp","total":137,"progress":137,"goal":500,"top_contributions":[{"user_id":"77","user_login":"viewer","user_name":"Viewer","type":"bits","total":50}],"level":1,"all_time_high_level":4,"all_time_high_total":2845,"shared_train_participants":null,"started_at":"2026-12-06T19:59:30.123Z","expires_at":"2026-12-06T20:04:30.123Z","type":%q,"is_shared_train":%t}`, typ, shared))
}

func hypeEnd(id, typ string, shared bool) string {
	return notification(id, "channel.hype_train.end", ts, fmt.Sprintf(`{"id":"train1","broadcaster_user_id":"123","broadcaster_user_login":"iammrcupp","broadcaster_user_name":"IamMrCupp","level":3,"total":1800,"top_contributions":[{"user_id":"77","user_login":"viewer","user_name":"Viewer","type":"subscription","total":1000}],"shared_train_participants":null,"started_at":"2026-12-06T19:59:30.123Z","ended_at":"2026-12-06T19:59:55Z","cooldown_ends_at":"2026-12-06T20:59:55Z","type":%q,"is_shared_train":%t}`, typ, shared))
}

// The hype_train kind with its scope subscribes to begin and end v2 on the
// broadcaster alone; each shows one line with a typed event, and a
// redelivered message id shows once.
func TestHypeTrainSubscribesAndShows(t *testing.T) {
	srv := newServer(t)
	s := hypeSetup(t, srv.URL)
	s.start(t)
	conn := srv.next(t)
	conn.WriteText(welcome("s1", 30))
	eventually(t, "live", func() bool { return s.rec.lastStatus() == "live:" })
	if got := strings.Join(s.helix.types(), " "); got != "channel.follow@s1 channel.channel_points_custom_reward_redemption.add@s1 channel.channel_points_automatic_reward_redemption.add@s1 channel.hype_train.begin@s1 channel.hype_train.end@s1" {
		t.Fatalf("subscriptions = %s", got)
	}
	s.helix.mu.Lock()
	b, e := s.helix.calls[3], s.helix.calls[4]
	s.helix.mu.Unlock()
	for _, r := range []map[string]any{b, e} {
		if got := fmt.Sprintf("%v %v %v", r["version"], r["condition"], r["transport"]); got != "2 map[broadcaster_user_id:123] map[method:websocket session_id:s1]" {
			t.Errorf("%v request = %s", r["type"], got)
		}
	}

	conn.WriteText(hypeBegin("h1", "regular", false))
	conn.WriteText(hypeBegin("h1", "regular", false)) // redelivered
	conn.WriteText(hypeEnd("h2", "regular", false))
	eventually(t, "two lines", func() bool { return len(s.rec.get(&s.rec.lines)) == 2 })
	time.Sleep(50 * time.Millisecond)
	lines := s.rec.get(&s.rec.lines)
	if len(lines) != 2 {
		t.Fatalf("lines = %v", lines)
	}
	want := `{"id":"tw:es:h1","kind":"system","author":{"name":"Hype Train","color":null,"roles":[],"key":null},"parts":[],"system":"Hype Train level 1!","event":{"platform_id":"h1","at":"2026-12-06T19:59:30.123Z","platform":"twitch","kind":"hype_train","user":{"display":""},"amount":{"level":1,"total":137,"goal":500}}}`
	if lines[0] != want {
		t.Errorf("begin line\n got %s\nwant %s", lines[0], want)
	}
	want = `{"id":"tw:es:h2","kind":"system","author":{"name":"Hype Train","color":null,"roles":[],"key":null},"parts":[],"system":"Hype Train ended at level 3!","event":{"platform_id":"h2","at":"2026-12-06T19:59:55Z","platform":"twitch","kind":"hype_train","user":{"display":""},"amount":{"level":3,"total":1800,"ended":true}}}`
	if lines[1] != want {
		t.Errorf("end line\n got %s\nwant %s", lines[1], want)
	}
	if l := s.rec.get(&s.rec.logs); len(l) != 0 {
		t.Errorf("logs = %v", l)
	}
}

// Golden Kappa and Treasure trains, and shared ones, say so; mythic and
// types Twitch adds later read as a plain Hype Train.
func TestHypeTrainNames(t *testing.T) {
	for _, c := range []struct {
		typ    string
		shared bool
		begin  string
		end    string
	}{
		{"regular", false, "Hype Train level 1!", "Hype Train ended at level 3!"},
		{"golden_kappa", false, "Golden Kappa Train level 1!", "Golden Kappa Train ended at level 3!"},
		{"treasure", false, "Treasure Train level 1!", "Treasure Train ended at level 3!"},
		{"mythic", false, "Hype Train level 1!", "Hype Train ended at level 3!"},
		{"something_new", false, "Hype Train level 1!", "Hype Train ended at level 3!"},
		{"regular", true, "Shared Hype Train level 1!", "Shared Hype Train ended at level 3!"},
		{"golden_kappa", true, "Shared Golden Kappa Train level 1!", "Shared Golden Kappa Train ended at level 3!"},
	} {
		s := newSetup(t, "")
		s.c.init()
		w := want{h: s.rec.handlers()}
		live := map[string]bool{"channel.hype_train.begin": true, "channel.hype_train.end": true}
		s.c.handle(w, []byte(hypeBegin("b-"+c.typ, c.typ, c.shared)), live)
		s.c.handle(w, []byte(hypeEnd("e-"+c.typ, c.typ, c.shared)), live)
		l := s.rec.get(&s.rec.lines)
		if len(l) != 2 || !strings.Contains(l[0], `"system":"`+c.begin+`"`) || !strings.Contains(l[1], `"system":"`+c.end+`"`) {
			t.Errorf("%s shared=%t: lines = %v", c.typ, c.shared, l)
		}
		for _, line := range l {
			if !strings.Contains(line, `"kind":"hype_train"`) {
				t.Errorf("%s: no typed event in %s", c.typ, line)
			}
		}
	}
}

// Odd numbers from Twitch still make a line Castwright accepts: no goal
// when there's none, nothing negative.
func TestHypeTrainOddPayload(t *testing.T) {
	s := newSetup(t, "")
	s.c.init()
	w := want{h: s.rec.handlers()}
	live := map[string]bool{"channel.hype_train.begin": true}
	s.c.handle(w, []byte(notification("h9", "channel.hype_train.begin", ts, `{"level":-1,"total":-5,"goal":0,"started_at":"nope"}`)), live)
	s.c.handle(w, []byte(notification("h10", "channel.hype_train.begin", ts, `{"level":"x"}`)), live)
	l := s.rec.get(&s.rec.lines)
	want := `{"id":"tw:es:h9","kind":"system","author":{"name":"Hype Train","color":null,"roles":[],"key":null},"parts":[],"system":"Hype Train level 0!","event":{"platform_id":"h9","at":"2026-12-06T20:00:00Z","platform":"twitch","kind":"hype_train","user":{"display":""},"amount":{"level":0,"total":0}}}`
	if len(l) != 1 || l[0] != want {
		t.Errorf("lines\n got %v\nwant %s", l, want)
	}
	if lg := s.rec.get(&s.rec.logs); len(lg) != 1 || !strings.HasPrefix(lg[0], "hype train event: ") {
		t.Errorf("logs = %v", lg)
	}
}

// Turned on without the scope: not asked for, and the card says so once
// for both types. Turned off with the scope granted: not asked for either.
// Only hype trains wanted and no scope: no connection at all.
func TestHypeTrainGating(t *testing.T) {
	srv := newServer(t)
	s := newSetup(t, srv.URL)
	s.kinds.Store([]string{"follow", "redemption", "hype_train"})
	s.start(t)
	conn := srv.next(t)
	conn.WriteText(welcome("s1", 30))
	eventually(t, "live", func() bool { return strings.HasPrefix(s.rec.lastStatus(), "live:") })
	if got := s.rec.lastStatus(); got != "live:hype trains: needs permission on /setup" {
		t.Errorf("status = %s", got)
	}
	if got := strings.Join(s.helix.types(), " "); strings.Contains(got, "hype") {
		t.Errorf("subscriptions = %s", got)
	}
	conn.WriteText(hypeBegin("h1", "regular", false)) // not subscribed: not shown
	conn.WriteText(redemption("r1"))
	eventually(t, "the redemption", func() bool { return len(s.rec.get(&s.rec.lines)) == 1 })
	if l := s.rec.get(&s.rec.lines); !strings.Contains(l[0], "redeemed") {
		t.Errorf("lines = %v", l)
	}

	srv2 := newServer(t)
	s2 := newSetup(t, srv2.URL) // follow + redemption only
	s2.tok.scopes = append(allScopes(), hypeScope)
	s2.start(t)
	srv2.next(t).WriteText(welcome("s2", 30))
	eventually(t, "live", func() bool { return s2.rec.lastStatus() == "live:" })
	if got := strings.Join(s2.helix.types(), " "); strings.Contains(got, "hype") {
		t.Errorf("kind off, subscriptions = %s", got)
	}

	s3 := newSetup(t, "ws://127.0.0.1:1/ws")
	s3.kinds.Store([]string{"hype_train"})
	s3.start(t)
	eventually(t, "no scope", func() bool {
		return s3.rec.lastStatus() == "error:Twitch events need permissions; grant them on /setup"
	})
	if n := s3.dials.Load(); n != 0 {
		t.Errorf("dialled %d times without the scope", n)
	}
}

// A 403 on one of the two types leaves the other showing.
func TestHypeTrainHalfRefused(t *testing.T) {
	srv := newServer(t)
	s := hypeSetup(t, srv.URL)
	s.helix.status["channel.hype_train.begin"] = []int{403}
	s.start(t)
	conn := srv.next(t)
	conn.WriteText(welcome("s1", 30))
	eventually(t, "live", func() bool { return strings.HasPrefix(s.rec.lastStatus(), "live:") })
	if got := s.rec.lastStatus(); got != "live:hype train starts: needs permission on /setup" {
		t.Errorf("status = %s", got)
	}
	conn.WriteText(hypeBegin("h1", "regular", false))
	conn.WriteText(hypeEnd("h2", "regular", false))
	eventually(t, "the end line", func() bool { return len(s.rec.get(&s.rec.lines)) == 1 })
	if l := s.rec.get(&s.rec.lines); !strings.Contains(l[0], "ended at level 3") {
		t.Errorf("lines = %v", l)
	}
}

// Revoking one type turns off that type only and names it; revoking both
// names the kind once.
func TestHypeTrainRevocation(t *testing.T) {
	srv := newServer(t)
	s := hypeSetup(t, srv.URL)
	s.start(t)
	conn := srv.next(t)
	conn.WriteText(welcome("s1", 30))
	eventually(t, "live", func() bool { return s.rec.lastStatus() == "live:" })
	conn.WriteText(revocation("channel.hype_train.begin", "authorization_revoked"))
	eventually(t, "begin off", func() bool {
		return s.rec.lastStatus() == "live:hype train starts: Twitch permission was removed; sign in again on /setup"
	})
	conn.WriteText(hypeBegin("h1", "regular", false))
	conn.WriteText(hypeEnd("h2", "regular", false))
	eventually(t, "the end line", func() bool { return len(s.rec.get(&s.rec.lines)) == 1 })
	if l := s.rec.get(&s.rec.lines); !strings.Contains(l[0], `"tw:es:h2"`) {
		t.Errorf("lines = %v", l)
	}
	n := len(s.rec.get(&s.rec.status))
	conn.WriteText(revocation("channel.hype_train.end", "authorization_revoked"))
	eventually(t, "end off", func() bool { return len(s.rec.get(&s.rec.status)) > n })
	if got := s.rec.lastStatus(); got != "live:hype trains: Twitch permission was removed; sign in again on /setup" {
		t.Errorf("status = %s", got)
	}
}

func TestHypeTrainOffDetail(t *testing.T) {
	got := offDetail(map[string]string{
		"channel.hype_train.begin": "needs permission on /setup",
		"channel.hype_train.end":   "Twitch refused it (400)",
		"channel.follow":           "needs permission on /setup",
	})
	if got != "follows: needs permission on /setup; hype train starts: needs permission on /setup; hype train ends: Twitch refused it (400)" {
		t.Errorf("offDetail = %s", got)
	}
}
