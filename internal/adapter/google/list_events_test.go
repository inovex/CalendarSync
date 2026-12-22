package google

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/ratelimit"
	"google.golang.org/api/calendar/v3"
	"google.golang.org/api/option"
)

// A paginated list must return every event exactly once. Returning the first
// page twice made the sync create a new first-page event twice.
func TestListEventsReturnsEachEventOnce(t *testing.T) {
	pages := map[string]struct {
		ids  []string
		next string
	}{
		"":   {[]string{"a", "b"}, "p2"},
		"p2": {[]string{"c", "d"}, "p3"},
		"p3": {[]string{"e"}, ""},
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page := pages[r.URL.Query().Get("pageToken")]
		items := []map[string]any{}
		for _, id := range page.ids {
			items = append(items, map[string]any{
				"id":        id,
				"summary":   "event " + id,
				"reminders": map[string]any{"useDefault": true},
				"start":     map[string]string{"dateTime": "2026-11-05T16:00:00Z"},
				"end":       map[string]string{"dateTime": "2026-11-05T17:00:00Z"},
			})
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"items": items, "nextPageToken": page.next})
	}))
	defer srv.Close()

	svc, err := calendar.NewService(context.Background(),
		option.WithEndpoint(srv.URL), option.WithHTTPClient(srv.Client()))
	require.NoError(t, err)
	g := &GCalClient{Client: svc, CalendarId: "cal", RateLimiter: ratelimit.NewUnlimited()}

	events, err := g.ListEvents(context.Background(), time.Now(), time.Now().Add(time.Hour))
	require.NoError(t, err)

	var titles []string
	for _, e := range events {
		titles = append(titles, e.Title)
	}
	assert.Equal(t, []string{"event a", "event b", "event c", "event d", "event e"}, titles)
}
