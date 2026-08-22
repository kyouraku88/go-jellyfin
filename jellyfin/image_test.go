package jellyfin_test

import (
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestImageService_GetItemImage(t *testing.T) {
	t.Parallel()

	want := []byte{0xFF, 0xD8, 0xFF} // JPEG magic bytes

	mux := http.NewServeMux()
	mux.HandleFunc("GET /Items/item-1/Images/Primary", func(w http.ResponseWriter, r *http.Request) {
		assertAuthHeader(t, r)
		w.Header().Set("Content-Type", "image/jpeg")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(want)
	})

	c := newTestClient(t, mux)
	data, contentType, err := c.Image.GetItemImage(t.Context(), "item-1", "Primary")
	require.NoError(t, err)
	assert.Equal(t, want, data)
	assert.Equal(t, "image/jpeg", contentType)
}

func TestImageService_SetItemImage(t *testing.T) {
	t.Parallel()

	data := []byte{0xFF, 0xD8, 0xFF}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /Items/item-1/Images/Primary", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "image/jpeg", r.Header.Get("Content-Type"))

		body, err := io.ReadAll(r.Body)
		assert.NoError(t, err)
		assert.Equal(t, data, body)
		w.WriteHeader(http.StatusNoContent)
	})

	c := newTestClient(t, mux)
	err := c.Image.SetItemImage(t.Context(), "item-1", "Primary", data, "image/jpeg")
	require.NoError(t, err)
}

func TestImageService_DeleteItemImage(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /Items/item-1/Images/Primary", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	c := newTestClient(t, mux)
	err := c.Image.DeleteItemImage(t.Context(), "item-1", "Primary")
	require.NoError(t, err)
}

func TestImageService_GetUserImage(t *testing.T) {
	t.Parallel()

	want := []byte{0x89, 0x50, 0x4E, 0x47} // PNG magic bytes

	mux := http.NewServeMux()
	mux.HandleFunc("GET /UserImage", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "user-1", r.URL.Query().Get("userId"))
		w.Header().Set("Content-Type", "image/png")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(want)
	})

	c := newTestClient(t, mux)
	data, contentType, err := c.Image.GetUserImage(t.Context(), "user-1")
	require.NoError(t, err)
	assert.Equal(t, want, data)
	assert.Equal(t, "image/png", contentType)
}

func TestImageService_SetUserImage(t *testing.T) {
	t.Parallel()

	data := []byte{0x89, 0x50, 0x4E, 0x47}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /UserImage", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "user-1", r.URL.Query().Get("userId"))
		assert.Equal(t, "image/png", r.Header.Get("Content-Type"))
		w.WriteHeader(http.StatusNoContent)
	})

	c := newTestClient(t, mux)
	err := c.Image.SetUserImage(t.Context(), "user-1", data, "image/png")
	require.NoError(t, err)
}

func TestImageService_GetItemImage_Error(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /Items/item-1/Images/Primary", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})

	c := newTestClient(t, mux)
	_, _, err := c.Image.GetItemImage(t.Context(), "item-1", "Primary")
	require.Error(t, err)
}
