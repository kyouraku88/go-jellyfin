package jellyfin_test

import (
	"net/http"
	"testing"

	"github.com/kyouraku88/go-jellyfin/jellyfin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAPIError_Error(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  *jellyfin.APIError
		want string
	}{
		{
			name: "with message",
			err:  &jellyfin.APIError{StatusCode: 404, Status: "404 Not Found", Message: "User not found"},
			want: "jellyfin: HTTP 404: User not found",
		},
		{
			name: "without message",
			err:  &jellyfin.APIError{StatusCode: 500, Status: "500 Internal Server Error"},
			want: "jellyfin: HTTP 500 Internal Server Error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, tt.err.Error())
		})
	}
}

func TestAPIError_MessageHeader(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /System/Info/Public", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Message", "Server is starting")
		w.WriteHeader(http.StatusServiceUnavailable)
	})

	c := newTestClient(t, mux)
	_, err := c.System.GetPublicInfo(t.Context())
	require.Error(t, err)

	var apiErr *jellyfin.APIError
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, http.StatusServiceUnavailable, apiErr.StatusCode)
	assert.Equal(t, "Server is starting", apiErr.Message)
}

func TestAPIError_PlainTextBody(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /System/Info/Public", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("internal server error"))
	})

	c := newTestClient(t, mux)
	_, err := c.System.GetPublicInfo(t.Context())
	require.Error(t, err)

	var apiErr *jellyfin.APIError
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, http.StatusInternalServerError, apiErr.StatusCode)
	assert.Equal(t, "internal server error", apiErr.Message)
}

func TestAPIError_EmptyBody(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /System/Info/Public", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	})

	c := newTestClient(t, mux)
	_, err := c.System.GetPublicInfo(t.Context())
	require.Error(t, err)

	var apiErr *jellyfin.APIError
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, http.StatusUnauthorized, apiErr.StatusCode)
	assert.Empty(t, apiErr.Message)
}

func TestAuthenticationService_AuthenticateByName_Error(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /Users/AuthenticateByName", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	})

	c := newTestClient(t, mux)
	_, err := c.Authentication.AuthenticateByName(t.Context(), jellyfin.AuthenticateUserByNameRequest{
		Username: "admin",
		Pw:       "wrong",
	})
	require.Error(t, err)

	var apiErr *jellyfin.APIError
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, http.StatusUnauthorized, apiErr.StatusCode)
}
