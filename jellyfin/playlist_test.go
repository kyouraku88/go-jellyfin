package jellyfin_test

import (
	"net/http"
	"testing"

	"github.com/kyouraku88/go-jellyfin/jellyfin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPlaylistService_Create(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /Playlists", func(w http.ResponseWriter, r *http.Request) {
		assertAuthHeader(t, r)
		writeJSON(w, http.StatusOK, jellyfin.PlaylistCreationResult{ID: new("pl-1")})
	})

	c := newTestClient(t, mux)
	got, err := c.Playlist.Create(t.Context(), jellyfin.CreatePlaylistDto{Name: new("Favorites")})
	require.NoError(t, err)
	require.NotNil(t, got.ID)
	assert.Equal(t, "pl-1", *got.ID)
}

func TestPlaylistService_Get(t *testing.T) {
	t.Parallel()

	want := jellyfin.PlaylistDto{ID: new("pl-1"), Name: new("Favorites"), ItemIDs: []string{"1", "2"}}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /Playlists/pl-1", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Playlist.Get(t.Context(), "pl-1")
	require.NoError(t, err)
	assert.Equal(t, "Favorites", *got.Name)
	assert.Equal(t, []string{"1", "2"}, got.ItemIDs)
}

func TestPlaylistService_GetItems(t *testing.T) {
	t.Parallel()

	want := jellyfin.QueryResult[jellyfin.BaseItem]{Items: []jellyfin.BaseItem{{ID: "1"}}, TotalRecordCount: 1}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /Playlists/pl-1/Items", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Playlist.GetItems(t.Context(), "pl-1")
	require.NoError(t, err)
	require.Len(t, got.Items, 1)
}

func TestPlaylistService_AddItem(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /Playlists/pl-1/Items", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "item-9", r.URL.Query().Get("ids"))
		w.WriteHeader(http.StatusNoContent)
	})

	c := newTestClient(t, mux)
	err := c.Playlist.AddItem(t.Context(), "pl-1", "item-9")
	require.NoError(t, err)
}

func TestPlaylistService_RemoveItem(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /Playlists/pl-1/Items", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "entry-1", r.URL.Query().Get("entryIds"))
		w.WriteHeader(http.StatusNoContent)
	})

	c := newTestClient(t, mux)
	err := c.Playlist.RemoveItem(t.Context(), "pl-1", "entry-1")
	require.NoError(t, err)
}
