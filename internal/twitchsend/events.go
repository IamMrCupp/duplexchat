package twitchsend

// Twitch events (EventSub, #110) use the same sign-in as sending. They need
// three more scopes, one per kind of event shown:
//
//	channel.follow v2                                    moderator:read:followers
//	channel.channel_points_custom_reward_redemption.add  channel:read:redemptions
//	channel.channel_points_automatic_reward_redemption.add v2  (the same scope)
//	channel.hype_train.begin / .end v2                   channel:read:hype_train
//	  https://dev.twitch.tv/docs/eventsub/eventsub-subscription-types/
//
// As with stream info, an ordinary sign-in doesn't ask for them. They are
// asked for when the events toggle starts a sign-in (body.events), and kept
// by every later sign-in once any of them is granted, so signing in again
// from /setup doesn't quietly take them away.
//
// The EventSub client lives in its own package and never reads secrets.json:
// it gets the token through Authorized and Self below.

import (
	"context"
	"errors"
	"strings"

	"github.com/castwright/duplexchat/internal/jsjson"
	"github.com/castwright/duplexchat/internal/oauth"
)

// EventsScopes is what Twitch events need, space-separated like Scopes.
const EventsScopes = "moderator:read:followers channel:read:redemptions channel:read:hype_train"

// eventsScopes is EventsScopes as a list.
var eventsScopes = strings.Fields(EventsScopes)

func (s *Sender) hasScope(want string) bool {
	for _, v := range s.scopes() {
		if v == want {
			return true
		}
	}
	return false
}

// MissingEventsScopes is the events scopes the sign-in doesn't hold, in
// EventsScopes order. Signed out: all of them.
func (s *Sender) MissingEventsScopes() []string {
	var out []string
	for _, sc := range eventsScopes {
		if !s.hasScope(sc) {
			out = append(out, sc)
		}
	}
	return out
}

// hasEventsScopes is every events scope granted.
func (s *Sender) hasEventsScopes() bool { return len(s.MissingEventsScopes()) == 0 }

// hasAnyEventsScope is at least one granted: a later sign-in asks for all
// of them again.
func (s *Sender) hasAnyEventsScope() bool { return len(s.MissingEventsScopes()) < len(eventsScopes) }

// eventsWanted is whether the events toggle is on.
func (s *Sender) eventsWanted() bool {
	if s.o.EventsWanted == nil {
		return false
	}
	defer func() { recover() }()
	return s.o.EventsWanted()
}

// Self is the signed-in user, for packages that act on their own channel.
// scopes is what Twitch granted. ok is false when nobody is signed in.
func (s *Sender) Self() (userID, login string, scopes []string, ok bool) {
	if !s.Status().SignedIn {
		return "", "", nil, false
	}
	t := s.o.Store.Get(section)
	for _, v := range s.scopes() {
		scopes = append(scopes, jsjson.ToString(v))
	}
	return str(t, "userId", ""), str(t, "login", ""), scopes, true
}

// Authorized runs one Twitch API call with the sign-in's access token,
// refreshing it first when it's about to run out, and once more with a
// fresh one if Twitch answers 401.
//
// A 401 that's still there after that is a dead sign-in: it's marked
// expired (sending, stream info and /setup all say so) and the error is
// oauth.ErrSignedOut. The one exception is a 401 that names a scope, which
// Twitch also sends to a live token missing a permission; that response
// comes back as it is. Signed out, it's oauth.ErrSignedOut without calling.
func (s *Sender) Authorized(ctx context.Context, call func(accessToken, clientID string) (oauth.Response, error)) (oauth.Response, error) {
	if !s.Status().SignedIn {
		return oauth.Response{}, oauth.ErrSignedOut
	}
	r, err := s.session.Authorized(ctx, func(t *jsjson.Object) (oauth.Response, error) {
		access, _ := t.Get("accessToken")
		return call(jsjson.ToString(access), s.o.ClientID())
	})
	if err != nil {
		return r, err
	}
	if r.Status == 401 && !hasScopeWord(str(r.JSON, "message", "")) {
		if err := s.session.Expire(); err != nil {
			return r, errors.Join(oauth.ErrSignedOut, err)
		}
		return r, oauth.ErrSignedOut
	}
	return r, nil
}
