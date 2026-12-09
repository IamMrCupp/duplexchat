package youtube

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/castwright/duplexchat/internal/app"
	"github.com/castwright/duplexchat/internal/golden"
)

// fakeChannel is a channel whose /live link can be pointed at a scheduled
// broadcast (UUUUUUUUUUU, chat open but not started) or a live one
// (LLLLLLLLLLL).
type fakeChannel struct {
	mu       sync.Mutex
	live     string // what /live points at
	started  bool   // whether UUUUUUUUUUU has started
	liveHits int
	srv      *httptest.Server
}

func newFakeChannel(t *testing.T) *fakeChannel {
	t.Helper()
	watch, err := os.ReadFile(golden.Path("youtube", "pages", "watch-live.html"))
	if err != nil {
		t.Fatal(err)
	}
	chat, _ := os.ReadFile(golden.Path("youtube", "pages", "live-chat.html"))
	upcoming := strings.Replace(string(watch), `"playabilityStatus":{"status":"OK"`, `"playabilityStatus":{"status":"LIVE_STREAM_OFFLINE"`, 1)
	if upcoming == string(watch) {
		t.Fatal("watch-live.html has no playabilityStatus to change")
	}
	c := &fakeChannel{live: "UUUUUUUUUUU"}
	c.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.mu.Lock()
		defer c.mu.Unlock()
		switch {
		case r.URL.Path == "/@example/live":
			c.liveHits++
			page := string(watch)
			if c.live == "UUUUUUUUUUU" && !c.started {
				page = upcoming
			}
			w.Write([]byte(`<link rel="canonical" href="https://www.youtube.com/watch?v=` + c.live + `">` + page))
		case r.URL.Path == "/watch":
			if r.URL.Query().Get("v") == "UUUUUUUUUUU" && !c.started {
				w.Write([]byte(upcoming))
			} else {
				w.Write(watch)
			}
		case r.URL.Path == "/live_chat":
			w.Write(chat)
		case strings.HasPrefix(r.URL.Path, "/youtubei/v1/live_chat/get_live_chat"):
			w.Write([]byte(`{"continuationContents":{"liveChatContinuation":{"continuations":[{"timedContinuationData":{"continuation":"N","timeoutMs":1000}}]}}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(c.srv.Close)
	return c
}

func (c *fakeChannel) set(f func()) { c.mu.Lock(); f(); c.mu.Unlock() }

func (c *fakeChannel) hits() int { c.mu.Lock(); defer c.mu.Unlock(); return c.liveHits }

func followReader(c *fakeChannel, link string, now *time.Time, status *[]string) *Reader {
	return &Reader{
		URL: link, Origin: c.srv.URL,
		Now: func() time.Time { return *now },
		H: app.Handlers{
			Message: func([]app.Field) {}, Meta: func(string) {},
			Status: func(s, d string) { *status = append(*status, s+":"+d) },
			Remove: func(string) {}, RemoveAuthor: func(string) {}, Clear: func() {},
		},
	}
}

func stepTo(t *testing.T, r *Reader, name, want string) {
	t.Helper()
	if got, _ := r.Step(context.Background(), name); got != want {
		t.Fatalf("%s → %q, want %q", name, got, want)
	}
}

// Started from a channel link while /live pointed at a scheduled broadcast,
// the reader looks at /live again once a minute and moves to the broadcast
// the channel actually went live on.
func TestFollowsLiveOffAScheduledBroadcast(t *testing.T) {
	c := newFakeChannel(t)
	now := time.Unix(1_700_000_000, 0)
	var status []string
	r := followReader(c, "https://www.youtube.com/@example", &now, &status)

	stepTo(t, r, "resolve", "initChat")
	stepTo(t, r, "initChat", "poll")
	if r.VideoID != "UUUUUUUUUUU" || !r.upcoming {
		t.Fatalf("video %q upcoming %v", r.VideoID, r.upcoming)
	}
	hits := c.hits()
	stepTo(t, r, "poll", "poll")
	if c.hits() != hits {
		t.Fatal("looked at /live again before a minute had passed")
	}

	c.set(func() { c.live = "LLLLLLLLLLL" })
	now = now.Add(followEvery)
	stepTo(t, r, "poll", "initChat")
	if r.VideoID != "LLLLLLLLLLL" {
		t.Fatalf("video = %q, want the live broadcast", r.VideoID)
	}
	if last := status[len(status)-1]; last != "connecting:the channel went live on another broadcast, switching…" {
		t.Errorf("status = %q", last)
	}
	stepTo(t, r, "initChat", "poll")
	if r.upcoming {
		t.Error("the live broadcast is still marked as not started")
	}
	hits = c.hits()
	now = now.Add(10 * followEvery)
	stepTo(t, r, "poll", "poll")
	if c.hits() != hits {
		t.Error("kept looking at /live after reaching a live broadcast")
	}
}

// When the scheduled broadcast itself goes live, the reader stays on it and
// stops looking.
func TestFollowStopsWhenTheScheduledBroadcastStarts(t *testing.T) {
	c := newFakeChannel(t)
	now := time.Unix(1_700_000_000, 0)
	var status []string
	r := followReader(c, "https://www.youtube.com/@example", &now, &status)
	stepTo(t, r, "resolve", "initChat")
	stepTo(t, r, "initChat", "poll")

	now = now.Add(followEvery)
	stepTo(t, r, "poll", "poll") // still scheduled: same video, keep looking
	if !r.upcoming {
		t.Fatal("stopped looking while the broadcast still hadn't started")
	}
	c.set(func() { c.started = true })
	now = now.Add(followEvery)
	stepTo(t, r, "poll", "poll")
	if r.VideoID != "UUUUUUUUUUU" || r.upcoming {
		t.Fatalf("video %q upcoming %v", r.VideoID, r.upcoming)
	}
}

// A link to one video means that video: the reader never swaps it.
func TestVideoLinkIsNeverFollowed(t *testing.T) {
	c := newFakeChannel(t)
	c.set(func() { c.live = "LLLLLLLLLLL" })
	now := time.Unix(1_700_000_000, 0)
	var status []string
	r := followReader(c, "https://www.youtube.com/watch?v=UUUUUUUUUUU", &now, &status)
	stepTo(t, r, "resolve", "initChat")
	stepTo(t, r, "initChat", "poll")
	if r.upcoming {
		t.Fatal("a video link is marked to follow")
	}
	now = now.Add(10 * followEvery)
	stepTo(t, r, "poll", "poll")
	if c.hits() != 0 || r.VideoID != "UUUUUUUUUUU" {
		t.Errorf("/live hits %d, video %q", c.hits(), r.VideoID)
	}
}
