package jellyfin_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kyouraku88/go-jellyfin/jellyfin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// Shared helpers
// ---------------------------------------------------------------------------

// newTestClient starts an httptest.Server backed by mux and returns a
// Jellyfin client pointed at it. The server is closed automatically when t
// ends.
func newTestClient(t *testing.T, mux *http.ServeMux) *jellyfin.Jellyfin {
	t.Helper()

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	c, err := jellyfin.New(jellyfin.WithBaseURL(srv.URL), jellyfin.WithAPIKey("test-key"))
	require.NoError(t, err)

	return c
}

// writeJSON encodes v as JSON and writes it with the given status code.
func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// assertAuthHeader verifies the Authorization header carries the default
// identity fields and the test API key as its Token.
func assertAuthHeader(t *testing.T, r *http.Request) {
	t.Helper()

	got := r.Header.Get("Authorization")
	assert.True(t, strings.HasPrefix(got, "MediaBrowser "), "Authorization header %q missing MediaBrowser scheme", got)
	assert.Contains(t, got, `Token="test-key"`)
}

// ---------------------------------------------------------------------------
// TestNew — client construction validation
// ---------------------------------------------------------------------------

func TestNew(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		opts    []jellyfin.ClientOption
		wantErr string
	}{
		{
			name:    "missing base URL",
			opts:    []jellyfin.ClientOption{jellyfin.WithAPIKey("key")},
			wantErr: "base URL is required",
		},
		{
			name:    "missing API key",
			opts:    []jellyfin.ClientOption{jellyfin.WithBaseURL("http://localhost")},
			wantErr: "API key is required",
		},
		{
			name: "valid",
			opts: []jellyfin.ClientOption{
				jellyfin.WithBaseURL("http://localhost:8096"),
				jellyfin.WithAPIKey("abc123"),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			c, err := jellyfin.New(tt.opts...)
			if tt.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
				assert.Nil(t, c)

				return
			}

			require.NoError(t, err)
			assert.NotNil(t, c)
		})
	}
}

// ---------------------------------------------------------------------------
// TestNew — Authorization header identity fields
// ---------------------------------------------------------------------------

func TestNew_AuthHeaderDefaults(t *testing.T) {
	t.Parallel()

	var gotHeader string

	mux := http.NewServeMux()
	mux.HandleFunc("GET /System/Info/Public", func(w http.ResponseWriter, r *http.Request) {
		gotHeader = r.Header.Get("Authorization")

		writeJSON(w, http.StatusOK, jellyfin.PublicSystemInfo{})
	})

	c := newTestClient(t, mux)
	_, err := c.System.GetPublicInfo(t.Context())
	require.NoError(t, err)

	assert.Contains(t, gotHeader, `Client="go-jellyfin"`)
	assert.Contains(t, gotHeader, `Device="go-jellyfin"`)
	assert.Contains(t, gotHeader, `DeviceId="go-jellyfin"`)
	assert.Contains(t, gotHeader, `Token="test-key"`)
}

func TestNew_AuthHeaderOverrides(t *testing.T) {
	t.Parallel()

	var gotHeader string

	mux := http.NewServeMux()
	mux.HandleFunc("GET /System/Info/Public", func(w http.ResponseWriter, r *http.Request) {
		gotHeader = r.Header.Get("Authorization")

		writeJSON(w, http.StatusOK, jellyfin.PublicSystemInfo{})
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	c, err := jellyfin.New(
		jellyfin.WithBaseURL(srv.URL),
		jellyfin.WithAPIKey("test-key"),
		jellyfin.WithClientName("myapp"),
		jellyfin.WithDeviceName("mydevice"),
		jellyfin.WithDeviceID("device-123"),
		jellyfin.WithVersion("1.2.3"),
	)
	require.NoError(t, err)

	_, err = c.System.GetPublicInfo(t.Context())
	require.NoError(t, err)

	assert.Contains(t, gotHeader, `Client="myapp"`)
	assert.Contains(t, gotHeader, `Device="mydevice"`)
	assert.Contains(t, gotHeader, `DeviceId="device-123"`)
	assert.Contains(t, gotHeader, `Version="1.2.3"`)
}
