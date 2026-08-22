package jellyfin_test

import (
	"net/http"
	"testing"

	"github.com/kyouraku88/go-jellyfin/jellyfin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSystemService_GetPublicInfo(t *testing.T) {
	t.Parallel()

	want := jellyfin.PublicSystemInfo{ServerName: new("My Server"), Version: new("10.9.0"), ID: new("srv-1")}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /System/Info/Public", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.System.GetPublicInfo(t.Context())
	require.NoError(t, err)
	require.NotNil(t, got.ServerName)
	assert.Equal(t, "My Server", *got.ServerName)
	require.NotNil(t, got.Version)
	assert.Equal(t, "10.9.0", *got.Version)
}

func TestSystemService_GetInfo(t *testing.T) {
	t.Parallel()

	want := jellyfin.SystemInfo{ServerName: new("My Server"), Version: new("10.9.0")}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /System/Info", func(w http.ResponseWriter, r *http.Request) {
		assertAuthHeader(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.System.GetInfo(t.Context())
	require.NoError(t, err)
	require.NotNil(t, got.ServerName)
	assert.Equal(t, "My Server", *got.ServerName)
}

func TestSystemService_Ping(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /System/Ping", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, "Jellyfin Server")
	})

	c := newTestClient(t, mux)
	got, err := c.System.Ping(t.Context())
	require.NoError(t, err)
	assert.Equal(t, "Jellyfin Server", got)
}

func TestSystemService_GetInfo_Error(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /System/Info", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	})

	c := newTestClient(t, mux)
	_, err := c.System.GetInfo(t.Context())
	require.Error(t, err)

	var apiErr *jellyfin.APIError
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, http.StatusUnauthorized, apiErr.StatusCode)
}
