package jellyfin_test

import (
	"net/http"
	"testing"

	"github.com/kyouraku88/go-jellyfin/jellyfin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestShowService_GetEpisodes(t *testing.T) {
	t.Parallel()

	want := jellyfin.QueryResult[jellyfin.BaseItem]{Items: []jellyfin.BaseItem{{ID: "e1", Name: new("Pilot")}}, TotalRecordCount: 1}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /Shows/100/Episodes", func(w http.ResponseWriter, r *http.Request) {
		assertAuthHeader(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Show.GetEpisodes(t.Context(), "100")
	require.NoError(t, err)
	require.Len(t, got.Items, 1)
	assert.Equal(t, "Pilot", *got.Items[0].Name)
}

func TestShowService_GetEpisodes_Options(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /Shows/100/Episodes", func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		assert.Equal(t, "u1", query.Get("userId"))
		assert.Equal(t, "MediaSources", query.Get("fields"))
		assert.Equal(t, "false", query.Get("isMissing"))

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"Items":[{"Id":"e2","IndexNumber":2,"IndexNumberEnd":3,"ParentIndexNumber":1}]}`))
	})

	c := newTestClient(t, mux)
	got, err := c.Show.GetEpisodes(t.Context(), "100",
		jellyfin.WithEpisodesUserID("u1"), jellyfin.WithEpisodesFields("MediaSources"), jellyfin.WithEpisodesIsMissing(false))
	require.NoError(t, err)
	require.Len(t, got.Items, 1)
	assert.Equal(t, new(2), got.Items[0].IndexNumber)
	assert.Equal(t, new(3), got.Items[0].IndexNumberEnd)
	assert.Equal(t, new(1), got.Items[0].ParentIndexNumber)
}

func TestShowService_GetSeasons(t *testing.T) {
	t.Parallel()

	want := jellyfin.QueryResult[jellyfin.BaseItem]{Items: []jellyfin.BaseItem{{ID: "s1", Name: new("Season 1")}}, TotalRecordCount: 1}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /Shows/100/Seasons", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Show.GetSeasons(t.Context(), "100")
	require.NoError(t, err)
	require.Len(t, got.Items, 1)
}

func TestShowService_GetNextUp(t *testing.T) {
	t.Parallel()

	want := jellyfin.QueryResult[jellyfin.BaseItem]{Items: []jellyfin.BaseItem{{ID: "e2"}}, TotalRecordCount: 1}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /Shows/NextUp", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Show.GetNextUp(t.Context())
	require.NoError(t, err)
	require.Len(t, got.Items, 1)
}

func TestShowService_GetUpcoming(t *testing.T) {
	t.Parallel()

	want := jellyfin.QueryResult[jellyfin.BaseItem]{Items: []jellyfin.BaseItem{{ID: "e3"}}, TotalRecordCount: 1}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /Shows/Upcoming", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Show.GetUpcoming(t.Context())
	require.NoError(t, err)
	require.Len(t, got.Items, 1)
}
