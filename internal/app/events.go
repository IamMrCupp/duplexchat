package app

// TwitchEventsState is the panel's Twitch events card: whether they're on,
// which kinds, and the events reader's own status line, kept apart from the
// Twitch chat source's so an events problem never turns chat red.
type TwitchEventsState struct {
	On     bool     `json:"on"`
	Kinds  []string `json:"kinds"`
	State  string   `json:"state"`  // off, connecting, live, offline, error
	Detail string   `json:"detail"` // why, in a few words; "" when there's nothing to add
}

// TwitchEvents is the card as it stands: off, or on with the last status
// the events reader reported (offline and "not running" before it has).
func (a *App) TwitchEvents() TwitchEventsState {
	kinds := a.Store.TwitchEvents()
	if len(kinds) == 0 {
		return TwitchEventsState{Kinds: []string{}, State: "off"}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	st := TwitchEventsState{On: true, Kinds: kinds, State: a.evState, Detail: a.evDetail}
	if st.State == "" {
		st.State, st.Detail = "offline", "not running"
	}
	return st
}

// SetTwitchEvents is the panel's switch: it saves config.json, forgets the
// old status and tells TwitchEventsChanged, which starts or stops the
// events reader.
func (a *App) SetTwitchEvents(on bool) TwitchEventsState {
	kinds := a.Store.SetTwitchEvents(on)
	a.mu.Lock()
	a.evState, a.evDetail = "", ""
	changed := a.TwitchEventsChanged
	a.mu.Unlock()
	if changed != nil {
		changed(kinds)
	}
	return a.TwitchEvents()
}

// SetTwitchEventKinds is the panel's per-kind switches: the same as
// SetTwitchEvents, with the kinds named. None is off.
func (a *App) SetTwitchEventKinds(kinds []string) TwitchEventsState {
	saved := a.Store.SetTwitchEventKinds(kinds)
	a.mu.Lock()
	a.evState, a.evDetail = "", ""
	changed := a.TwitchEventsChanged
	a.mu.Unlock()
	if changed != nil {
		changed(saved)
	}
	return a.TwitchEvents()
}

// SetTwitchEventsStatus is the events reader's status line. While events
// are off it's kept but not shown.
func (a *App) SetTwitchEventsStatus(state, detail string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.evState, a.evDetail = state, detail
}
