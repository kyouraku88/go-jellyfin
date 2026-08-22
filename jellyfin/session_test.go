package jellyfin_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/kyouraku88/go-jellyfin/jellyfin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSessionService_GetSessions(t *testing.T) {
	t.Parallel()

	want := []jellyfin.SessionInfoDto{{ID: new("sess-1"), UserName: new("admin")}}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /Sessions", func(w http.ResponseWriter, r *http.Request) {
		assertAuthHeader(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Session.GetSessions(t.Context())
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "admin", *got[0].UserName)
}

func TestSessionService_ReportPlaybackStart(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /Sessions/Playing", func(w http.ResponseWriter, r *http.Request) {
		var body jellyfin.PlaybackStartInfo
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, "item-1", body.ItemID)
		w.WriteHeader(http.StatusNoContent)
	})

	c := newTestClient(t, mux)
	err := c.Session.ReportPlaybackStart(t.Context(), jellyfin.PlaybackStartInfo{ItemID: "item-1"})
	require.NoError(t, err)
}

func TestSessionService_ReportPlaybackProgress(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /Sessions/Playing/Progress", func(w http.ResponseWriter, r *http.Request) {
		var body jellyfin.PlaybackProgressInfo
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, "item-1", body.ItemID)

		if assert.NotNil(t, body.PositionTicks) {
			assert.Equal(t, int64(5000), *body.PositionTicks)
		}

		w.WriteHeader(http.StatusNoContent)
	})

	c := newTestClient(t, mux)
	pos := int64(5000)
	err := c.Session.ReportPlaybackProgress(t.Context(), jellyfin.PlaybackProgressInfo{ItemID: "item-1", PositionTicks: &pos})
	require.NoError(t, err)
}

func TestSessionService_ReportPlaybackStopped(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /Sessions/Playing/Stopped", func(w http.ResponseWriter, r *http.Request) {
		var body jellyfin.PlaybackStopInfo
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, "item-1", body.ItemID)
		w.WriteHeader(http.StatusNoContent)
	})

	c := newTestClient(t, mux)
	err := c.Session.ReportPlaybackStopped(t.Context(), jellyfin.PlaybackStopInfo{ItemID: "item-1"})
	require.NoError(t, err)
}
