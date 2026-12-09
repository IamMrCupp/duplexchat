package twitchevents

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// Polls and predictions (#110 step 9): channel.poll.begin/.end and
// channel.prediction.begin/.lock/.end, v1.

const (
	pollScope       = "channel:read:polls"
	predictionScope = "channel:read:predictions"
)

func pollSetup(t *testing.T, url string) *setup {
	s := newSetup(t, url)
	s.kinds.Store([]string{"follow", "poll", "prediction"})
	s.tok.scopes = append(allScopes(), pollScope, predictionScope)
	return s
}

// Shaped like Twitch's v1 examples.
func pollBegin(id string) string {
	return notification(id, "channel.poll.begin", ts, `{"id":"p1","broadcaster_user_id":"123","broadcaster_user_login":"iammrcupp","broadcaster_user_name":"IamMrCupp","title":"Aren't shoes just really hard socks?","choices":[{"id":"c1","title":"Yeah!"},{"id":"c2","title":"No!"},{"id":"c3","title":"Maybe!"}],"bits_voting":{"is_enabled":false,"amount_per_vote":0},"channel_points_voting":{"is_enabled":true,"amount_per_vote":10},"started_at":"2026-12-06T19:59:30.123Z","ends_at":"2026-12-06T20:04:30.123Z"}`)
}

func pollEnd(id, status string, votes ...int) string {
	titles := []string{"Yeah!", "No!", "Maybe!"}
	var ch []string
	for i, v := range votes {
		ch = append(ch, fmt.Sprintf(`{"id":"c%d","title":%q,"bits_votes":0,"channel_points_votes":%d,"votes":%d}`, i+1, titles[i], v/2, v))
	}
	return notification(id, "channel.poll.end", ts, fmt.Sprintf(`{"id":"p1","broadcaster_user_id":"123","broadcaster_user_login":"iammrcupp","broadcaster_user_name":"IamMrCupp","title":"Aren't shoes just really hard socks?","choices":[%s],"bits_voting":{"is_enabled":false,"amount_per_vote":0},"channel_points_voting":{"is_enabled":true,"amount_per_vote":10},"status":%q,"started_at":"2026-12-06T19:59:30.123Z","ended_at":"2026-12-06T19:59:58Z"}`, strings.Join(ch, ","), status))
}

func predictionBegin(id string) string {
	return notification(id, "channel.prediction.begin", ts, `{"id":"pr1","broadcaster_user_id":"123","broadcaster_user_login":"iammrcupp","broadcaster_user_name":"IamMrCupp","title":"Aren't shoes just really hard socks?","outcomes":[{"id":"o1","title":"Yeah!","color":"blue"},{"id":"o2","title":"No!","color":"pink"}],"started_at":"2026-12-06T19:59:30.123Z","locks_at":"2026-12-06T20:01:30.123Z"}`)
}

func predictionLock(id string) string {
	return notification(id, "channel.prediction.lock", ts, `{"id":"pr1","broadcaster_user_id":"123","broadcaster_user_login":"iammrcupp","broadcaster_user_name":"IamMrCupp","title":"Aren't shoes just really hard socks?","outcomes":[{"id":"o1","title":"Yeah!","color":"blue","users":10,"channel_points":15000,"top_predictors":[{"user_name":"Viewer","user_login":"viewer","user_id":"77","channel_points_won":null,"channel_points_used":10000}]},{"id":"o2","title":"No!","color":"pink","users":2,"channel_points":200,"top_predictors":[]}],"started_at":"2026-12-06T19:59:30.123Z","locked_at":"2026-12-06T19:59:45Z"}`)
}

func predictionEnd(id, status, winner string) string {
	return notification(id, "channel.prediction.end", ts, fmt.Sprintf(`{"id":"pr1","broadcaster_user_id":"123","broadcaster_user_login":"iammrcupp","broadcaster_user_name":"IamMrCupp","title":"Aren't shoes just really hard socks?","winning_outcome_id":%q,"outcomes":[{"id":"o1","title":"Yeah!","color":"blue","users":10,"channel_points":15000,"top_predictors":[]},{"id":"o2","title":"No!","color":"pink","users":2,"channel_points":200,"top_predictors":[]}],"status":%q,"started_at":"2026-12-06T19:59:30.123Z","ended_at":"2026-12-06T19:59:58Z"}`, winner, status))
}

// Both kinds with their scopes subscribe to every type, v1, on the
// broadcaster alone, and each line has its typed event.
func TestPollsAndPredictionsSubscribeAndShow(t *testing.T) {
	srv := newServer(t)
	s := pollSetup(t, srv.URL)
	s.start(t)
	conn := srv.next(t)
	conn.WriteText(welcome("s1", 30))
	eventually(t, "live", func() bool { return s.rec.lastStatus() == "live:" })
	if got := strings.Join(s.helix.types(), " "); got != "channel.follow@s1 channel.poll.begin@s1 channel.poll.end@s1 channel.prediction.begin@s1 channel.prediction.lock@s1 channel.prediction.end@s1" {
		t.Fatalf("subscriptions = %s", got)
	}
	s.helix.mu.Lock()
	calls := append([]map[string]any(nil), s.helix.calls[1:]...)
	s.helix.mu.Unlock()
	for _, r := range calls {
		if got := fmt.Sprintf("%v %v %v", r["version"], r["condition"], r["transport"]); got != "1 map[broadcaster_user_id:123] map[method:websocket session_id:s1]" {
			t.Errorf("%v request = %s", r["type"], got)
		}
	}

	conn.WriteText(pollBegin("m1"))
	conn.WriteText(pollEnd("m2", "completed", 3, 7, 1))
	conn.WriteText(pollEnd("m3", "archived", 3, 7, 1))
	conn.WriteText(predictionBegin("m4"))
	conn.WriteText(predictionLock("m5"))
	conn.WriteText(predictionEnd("m6", "resolved", "o2"))
	eventually(t, "five lines", func() bool { return len(s.rec.get(&s.rec.lines)) == 5 })
	time.Sleep(50 * time.Millisecond)
	l := s.rec.get(&s.rec.lines)
	q := `Aren't shoes just really hard socks?`
	want := []string{
		`{"id":"tw:es:m1","kind":"system","author":{"name":"Poll","color":null,"roles":[],"key":null},"parts":[],"system":"Poll: ` + q + ` — Yeah! / No! / Maybe!","event":{"platform_id":"m1","at":"2026-12-06T19:59:30.123Z","platform":"twitch","kind":"poll","user":{"display":""}}}`,
		`{"id":"tw:es:m2","kind":"system","author":{"name":"Poll","color":null,"roles":[],"key":null},"parts":[],"system":"Poll ended: ` + q + ` — No! won with 7 votes","event":{"platform_id":"m2","at":"2026-12-06T19:59:58Z","platform":"twitch","kind":"poll","user":{"display":""}}}`,
		`{"id":"tw:es:m4","kind":"system","author":{"name":"Prediction","color":null,"roles":[],"key":null},"parts":[],"system":"Prediction: ` + q + ` — Yeah! / No!","event":{"platform_id":"m4","at":"2026-12-06T19:59:30.123Z","platform":"twitch","kind":"prediction","user":{"display":""}}}`,
		`{"id":"tw:es:m5","kind":"system","author":{"name":"Prediction","color":null,"roles":[],"key":null},"parts":[],"system":"Prediction locked: ` + q + `","event":{"platform_id":"m5","at":"2026-12-06T19:59:45Z","platform":"twitch","kind":"prediction","user":{"display":""}}}`,
		`{"id":"tw:es:m6","kind":"system","author":{"name":"Prediction","color":null,"roles":[],"key":null},"parts":[],"system":"Prediction ended: ` + q + ` — No! won","event":{"platform_id":"m6","at":"2026-12-06T19:59:58Z","platform":"twitch","kind":"prediction","user":{"display":""}}}`,
	}
	if len(l) != len(want) {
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

// How an ending reads: a winner, a tie, no votes at all, a poll stopped
// early, a canceled prediction, a winner Twitch didn't list.
func TestPollAndPredictionEndings(t *testing.T) {
	q := `Aren't shoes just really hard socks?`
	for _, c := range []struct{ msg, want string }{
		{pollEnd("a", "completed", 1, 0, 0), "Poll ended: " + q + " — Yeah! won with 1 vote"},
		{pollEnd("b", "terminated", 4, 4, 1), "Poll ended: " + q + " — Yeah! and No! tied with 4 votes"},
		{pollEnd("c", "completed", 2, 2, 2), "Poll ended: " + q + " — Yeah!, No! and Maybe! tied with 2 votes"},
		{pollEnd("d", "completed", 0, 0, 0), "Poll ended: " + q + " — no votes"},
		{predictionEnd("e", "canceled", ""), "Prediction canceled: " + q},
		{predictionEnd("f", "resolved", "o1"), "Prediction ended: " + q + " — Yeah! won"},
		{predictionEnd("g", "resolved", "o9"), "Prediction ended: " + q},
	} {
		s := newSetup(t, "")
		s.c.init()
		live := map[string]bool{"channel.poll.end": true, "channel.prediction.end": true}
		s.c.handle(want{h: s.rec.handlers()}, []byte(c.msg), live)
		l := s.rec.get(&s.rec.lines)
		if len(l) != 1 || !strings.Contains(l[0], `"system":"`+c.want+`"`) {
			t.Errorf("want %q, lines = %v", c.want, l)
		}
	}
	// archived (the second end of one poll) and statuses Twitch adds later: nothing
	for _, st := range []string{"archived", "something_new", ""} {
		s := newSetup(t, "")
		s.c.init()
		s.c.handle(want{h: s.rec.handlers()}, []byte(pollEnd("x-"+st, st, 1, 2, 3)), map[string]bool{"channel.poll.end": true})
		if l := s.rec.get(&s.rec.lines); len(l) != 0 {
			t.Errorf("status %q: lines = %v", st, l)
		}
	}
	// junk is logged and dropped
	s := newSetup(t, "")
	s.c.init()
	live := map[string]bool{"channel.poll.begin": true, "channel.prediction.begin": true}
	s.c.handle(want{h: s.rec.handlers()}, []byte(notification("j1", "channel.poll.begin", ts, `{"title":5}`)), live)
	s.c.handle(want{h: s.rec.handlers()}, []byte(notification("j2", "channel.prediction.begin", ts, `{"outcomes":"x"}`)), live)
	if l := s.rec.get(&s.rec.lines); len(l) != 0 {
		t.Errorf("lines = %v", l)
	}
	if lg := s.rec.get(&s.rec.logs); len(lg) != 2 || !strings.HasPrefix(lg[0], "poll event: ") || !strings.HasPrefix(lg[1], "prediction event: ") {
		t.Errorf("logs = %v", lg)
	}
}

// Off unless turned on, even with the scopes; on without a scope, that
// kind says so and the rest carries on.
func TestPollsAndPredictionsGating(t *testing.T) {
	srv := newServer(t)
	s := newSetup(t, srv.URL) // follow + redemption
	s.tok.scopes = append(allScopes(), pollScope, predictionScope)
	s.start(t)
	srv.next(t).WriteText(welcome("s1", 30))
	eventually(t, "live", func() bool { return s.rec.lastStatus() == "live:" })
	if got := strings.Join(s.helix.types(), " "); strings.Contains(got, "poll") || strings.Contains(got, "prediction") {
		t.Errorf("kinds off, subscriptions = %s", got)
	}

	srv2 := newServer(t)
	s2 := pollSetup(t, srv2.URL)
	s2.tok.scopes = append(allScopes(), pollScope)
	s2.start(t)
	conn := srv2.next(t)
	conn.WriteText(welcome("s2", 30))
	eventually(t, "live", func() bool { return strings.HasPrefix(s2.rec.lastStatus(), "live:") })
	if got := s2.rec.lastStatus(); got != "live:predictions: needs permission on /setup" {
		t.Errorf("status = %s", got)
	}
	conn.WriteText(predictionBegin("m1")) // not subscribed
	conn.WriteText(pollBegin("m2"))
	eventually(t, "the poll", func() bool { return len(s2.rec.get(&s2.rec.lines)) == 1 })
	if l := s2.rec.get(&s2.rec.lines); !strings.Contains(l[0], `"kind":"poll"`) {
		t.Errorf("lines = %v", l)
	}
}

// Ticking a kind whose scope isn't granted, while events are running, says
// so on the card; unticking it clears the note. (A kind with no scope
// subscribes to nothing, so only the note changes.)
func TestTickingAKindWithoutItsScopeUpdatesTheNote(t *testing.T) {
	srv := newServer(t)
	s := newSetup(t, srv.URL) // follow + redemption, both granted
	s.start(t)
	srv.next(t).WriteText(welcome("s1", 30))
	eventually(t, "live", func() bool { return s.rec.lastStatus() == "live:" })

	s.kinds.Store([]string{"follow", "redemption", "poll", "prediction"})
	s.c.Kick()
	srv.next(t).WriteText(welcome("s2", 30))
	eventually(t, "the note", func() bool {
		return s.rec.lastStatus() == "live:polls: needs permission on /setup; predictions: needs permission on /setup"
	})
	if got := strings.Join(s.helix.types(), " "); strings.Contains(got, "poll") || strings.Contains(got, "prediction") {
		t.Errorf("subscriptions = %s", got)
	}

	s.kinds.Store([]string{"follow", "redemption"})
	s.c.Kick()
	srv.next(t).WriteText(welcome("s3", 30))
	eventually(t, "no note", func() bool { return s.rec.lastStatus() == "live:" })
}
