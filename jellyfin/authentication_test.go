package jellyfin_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/kyouraku88/go-jellyfin/jellyfin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAuthenticationService_AuthenticateByName(t *testing.T) {
	t.Parallel()

	want := jellyfin.AuthenticationResult{
		AccessToken: new("new-session-token"),
		ServerID:    new("srv-1"),
		User:        &jellyfin.UserDto{ID: new("user-1"), Name: new("admin")},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /Users/AuthenticateByName", func(w http.ResponseWriter, r *http.Request) {
		var body jellyfin.AuthenticateUserByNameRequest
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, "admin", body.Username)
		assert.Equal(t, "hunter2", body.Pw)

		// No token exists yet at this point in the flow — the Authorization
		// header should carry client identity fields but no Token.
		auth := r.Header.Get("Authorization")
		assert.Contains(t, auth, `Client="go-jellyfin"`)
		assert.NotContains(t, auth, "Token=")

		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Authentication.AuthenticateByName(t.Context(), jellyfin.AuthenticateUserByNameRequest{
		Username: "admin",
		Pw:       "hunter2",
	})
	require.NoError(t, err)
	require.NotNil(t, got.AccessToken)
	assert.Equal(t, "new-session-token", *got.AccessToken)
	require.NotNil(t, got.User)
	assert.Equal(t, "admin", *got.User.Name)
}
