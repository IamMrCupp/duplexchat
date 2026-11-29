package youtube

// multichat test/youtube-owner.test.js at 29a9d2c, case for case: whose
// broadcast a watch page is, the one thing read off the page to notice a
// reply sign-in that landed on a different channel.

import (
	"fmt"
	"strings"
	"testing"
)

const owner = "UCfakefakefakefakefakefa"

func ownerPage(details string) string {
	return `<html><script>var ytInitialPlayerResponse = {"responseContext":{},"videoDetails":` + details + `,"microformat":{}};</script>` +
		`<script>var ytInitialData = {"contents":[{"channelId":"UCrecommendedrecommended"}]};</script></html>`
}

func TestOwnerChannelPastALongTitleAndKeywords(t *testing.T) {
	keywords := make([]string, 60)
	for i := range keywords {
		keywords[i] = fmt.Sprintf(`"keyword %d"`, i)
	}
	details := `{"videoId":"FAKEvideo01","title":"` + strings.Repeat("Fixing an example board ", 4) +
		`","lengthSeconds":"0","keywords":[` + strings.Join(keywords, ",") + `],"channelId":"` + owner + `","isOwnerViewing":false}`
	if got := ownerChannelID(ownerPage(details)); got != owner {
		t.Errorf("got %q, want %q", got, owner)
	}
}

func TestOwnerChannelNotSomeOtherChannelMentionedEarlierOrLater(t *testing.T) {
	html := `<script>{"channelId":"UCearlierearlierearlier1"}</script>` + ownerPage(`{"videoId":"FAKEvideo01","title":"t","channelId":"`+owner+`"}`)
	if got := ownerChannelID(html); got != owner {
		t.Errorf("got %q, want %q", got, owner)
	}
}

// The source's null and "" are both "" here: Go has no null string.
func TestOwnerChannelAPageThatDoesNotSayIsEmptyNotAGuess(t *testing.T) {
	for _, html := range []string{
		"",
		"<html>consent wall</html>",
		`{"channelId":"UCnotinsidevideodetails1"}`,
		ownerPage(`{"videoId":"FAKEvideo01","title":"t","channelId":"not-a-channel-id"}`),
	} {
		if got := ownerChannelID(html); got != "" {
			t.Errorf("%.60q: got %q, want nothing", html, got)
		}
	}
}
