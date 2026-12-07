package app

import (
	"fmt"
	"testing"
)

func TestTwitchEventsCard(t *testing.T) {
	a := newApp(t, nil)
	if got := fmt.Sprintf("%+v", a.TwitchEvents()); got != "{On:false Kinds:[] State:off Detail:}" {
		t.Fatalf("default = %s", got)
	}
	var heard [][]string
	a.TwitchEventsChanged = func(kinds []string) { heard = append(heard, kinds) }

	st := a.SetTwitchEvents(true)
	if got := fmt.Sprintf("%+v", st); got != "{On:true Kinds:[follow redemption hype_train] State:offline Detail:not running}" {
		t.Fatalf("on = %s", got)
	}
	a.SetTwitchEventsStatus("live", "")
	if got := a.TwitchEvents(); got.State != "live" || got.Detail != "" {
		t.Fatalf("after the reader's status = %+v", got)
	}
	a.SetTwitchEventsStatus("error", "Twitch permission was removed")
	if got := a.TwitchEvents(); got.State != "error" || got.Detail != "Twitch permission was removed" {
		t.Fatalf("error status = %+v", got)
	}

	// off hides the status; on again starts from "not running", not the old error
	if got := a.SetTwitchEvents(false); got.On || got.State != "off" || got.Detail != "" {
		t.Fatalf("off = %+v", got)
	}
	a.SetTwitchEventsStatus("live", "") // a late report from a reader that's stopping
	if got := a.TwitchEvents(); got.State != "off" {
		t.Fatalf("a status shows while off: %+v", got)
	}
	if got := a.SetTwitchEvents(true); got.State != "offline" || got.Detail != "not running" {
		t.Fatalf("on again = %+v", got)
	}
	if got := fmt.Sprint(heard); got != "[[follow redemption hype_train] [] [follow redemption hype_train]]" {
		t.Fatalf("TwitchEventsChanged heard %s", got)
	}
	if heard[1] != nil {
		t.Fatalf("off told %#v, want nil", heard[1])
	}
}
