package jellyfin_test

import (
	"net/http"
	"testing"

	"github.com/kyouraku88/go-jellyfin/jellyfin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUserService_GetUsers(t *testing.T) {
	t.Parallel()

	want := []jellyfin.UserDto{{ID: new("1"), Name: new("admin")}, {ID: new("2"), Name: new("bob")}}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /Users", func(w http.ResponseWriter, r *http.Request) {
		assertAuthHeader(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.User.GetUsers(t.Context())
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, "admin", *got[0].Name)
}

func TestUserService_GetPublicUsers(t *testing.T) {
	t.Parallel()

	want := []jellyfin.UserDto{{ID: new("1"), Name: new("admin")}}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /Users/Public", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.User.GetPublicUsers(t.Context())
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "admin", *got[0].Name)
}

func TestUserService_GetCurrentUser(t *testing.T) {
	t.Parallel()

	want := jellyfin.UserDto{ID: new("1"), Name: new("admin")}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /Users/Me", func(w http.ResponseWriter, r *http.Request) {
		assertAuthHeader(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.User.GetCurrentUser(t.Context())
	require.NoError(t, err)
	assert.Equal(t, "admin", *got.Name)
}

func TestUserService_GetByID(t *testing.T) {
	t.Parallel()

	want := jellyfin.UserDto{ID: new("42"), Name: new("bob")}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /Users/42", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.User.GetByID(t.Context(), "42")
	require.NoError(t, err)
	assert.Equal(t, "bob", *got.Name)
}

func TestUserService_Delete(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /Users/42", func(w http.ResponseWriter, r *http.Request) {
		assertAuthHeader(t, r)
		w.WriteHeader(http.StatusNoContent)
	})

	c := newTestClient(t, mux)
	err := c.User.Delete(t.Context(), "42")
	require.NoError(t, err)
}

func TestUserService_GetByID_Error(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /Users/99", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})

	c := newTestClient(t, mux)
	_, err := c.User.GetByID(t.Context(), "99")
	require.Error(t, err)

	var apiErr *jellyfin.APIError
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, http.StatusNotFound, apiErr.StatusCode)
}
