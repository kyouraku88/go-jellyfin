package jellyfin_test

import (
	"net/http"
	"testing"

	"github.com/kyouraku88/go-jellyfin/jellyfin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUserDataService_Get(t *testing.T) {
	t.Parallel()

	want := jellyfin.UserItemDataDto{ItemID: new("item-1"), Played: new(true)}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /UserItems/item-1/UserData", func(w http.ResponseWriter, r *http.Request) {
		assertAuthHeader(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.UserData.Get(t.Context(), "item-1")
	require.NoError(t, err)
	require.NotNil(t, got.Played)
	assert.True(t, *got.Played)
}

func TestUserDataService_Update(t *testing.T) {
	t.Parallel()

	want := jellyfin.UserItemDataDto{ItemID: new("item-1"), Rating: new(9.5)}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /UserItems/item-1/UserData", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.UserData.Update(t.Context(), "item-1", jellyfin.UserItemDataDto{Rating: new(9.5)})
	require.NoError(t, err)
	require.NotNil(t, got.Rating)
	assert.InEpsilon(t, 9.5, *got.Rating, 0.0001)
}

func TestUserDataService_MarkPlayed(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /UserPlayedItems/item-1", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, jellyfin.UserItemDataDto{ItemID: new("item-1"), Played: new(true)})
	})

	c := newTestClient(t, mux)
	err := c.UserData.MarkPlayed(t.Context(), "item-1")
	require.NoError(t, err)
}

func TestUserDataService_MarkPlayed_WithUserID(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /UserPlayedItems/item-1", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "user-1", r.URL.Query().Get("userId"))
		writeJSON(w, http.StatusOK, jellyfin.UserItemDataDto{ItemID: new("item-1"), Played: new(true)})
	})

	c := newTestClient(t, mux)
	err := c.UserData.MarkPlayed(t.Context(), "item-1", jellyfin.WithUserID("user-1"))
	require.NoError(t, err)
}

func TestUserDataService_MarkUnplayed(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /UserPlayedItems/item-1", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, jellyfin.UserItemDataDto{ItemID: new("item-1"), Played: new(false)})
	})

	c := newTestClient(t, mux)
	err := c.UserData.MarkUnplayed(t.Context(), "item-1")
	require.NoError(t, err)
}

func TestUserDataService_MarkUnplayed_WithUserID(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /UserPlayedItems/item-1", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "user-1", r.URL.Query().Get("userId"))
		writeJSON(w, http.StatusOK, jellyfin.UserItemDataDto{ItemID: new("item-1"), Played: new(false)})
	})

	c := newTestClient(t, mux)
	err := c.UserData.MarkUnplayed(t.Context(), "item-1", jellyfin.WithUserID("user-1"))
	require.NoError(t, err)
}

func TestUserDataService_MarkFavorite(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /UserFavoriteItems/item-1", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, jellyfin.UserItemDataDto{ItemID: new("item-1"), IsFavorite: new(true)})
	})

	c := newTestClient(t, mux)
	err := c.UserData.MarkFavorite(t.Context(), "item-1")
	require.NoError(t, err)
}

func TestUserDataService_UnmarkFavorite(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /UserFavoriteItems/item-1", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, jellyfin.UserItemDataDto{ItemID: new("item-1"), IsFavorite: new(false)})
	})

	c := newTestClient(t, mux)
	err := c.UserData.UnmarkFavorite(t.Context(), "item-1")
	require.NoError(t, err)
}
