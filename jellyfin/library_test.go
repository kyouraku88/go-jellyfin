package jellyfin_test

import (
	"io"
	"net/http"
	"strconv"
	"testing"

	"github.com/kyouraku88/go-jellyfin/jellyfin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLibraryService_GetItems(t *testing.T) {
	t.Parallel()

	want := jellyfin.QueryResult[jellyfin.BaseItem]{
		Items:            []jellyfin.BaseItem{{ID: "1", Name: new("Fight Club")}},
		TotalRecordCount: 1,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /Items", func(w http.ResponseWriter, r *http.Request) {
		assertAuthHeader(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Library.GetItems(t.Context())
	require.NoError(t, err)
	require.Len(t, got.Items, 1)
	assert.Equal(t, "Fight Club", *got.Items[0].Name)
	assert.Equal(t, 1, got.TotalRecordCount)
}

func TestLibraryService_GetItems_Options(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /Items", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		assert.Equal(t, []string{"Movie"}, q["includeItemTypes"])
		assert.Equal(t, "true", q.Get("recursive"))
		assert.Equal(t, "fight club", q.Get("searchTerm"))
		assert.Equal(t, "10", q.Get("startIndex"))
		assert.Equal(t, "50", q.Get("limit"))
		assert.Equal(t, "SortName", q.Get("sortBy"))
		assert.Equal(t, "Ascending", q.Get("sortOrder"))
		writeJSON(w, http.StatusOK, jellyfin.QueryResult[jellyfin.BaseItem]{})
	})

	c := newTestClient(t, mux)
	_, err := c.Library.GetItems(t.Context(),
		jellyfin.WithIncludeItemTypes("Movie"),
		jellyfin.WithRecursive(true),
		jellyfin.WithSearchTerm("fight club"),
		jellyfin.WithStartIndex(10),
		jellyfin.WithLimit(50),
		jellyfin.WithSortBy("SortName"),
		jellyfin.WithSortOrder("Ascending"),
	)
	require.NoError(t, err)
}

func TestLibraryService_GetItemsWithPagination(t *testing.T) {
	t.Parallel()

	all := []jellyfin.BaseItem{{ID: "1"}, {ID: "2"}, {ID: "3"}, {ID: "4"}, {ID: "5"}}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /Items", func(w http.ResponseWriter, r *http.Request) {
		start, _ := strconv.Atoi(r.URL.Query().Get("startIndex"))

		end := min(start+2, len(all))

		writeJSON(w, http.StatusOK, jellyfin.QueryResult[jellyfin.BaseItem]{
			Items:            all[start:end],
			TotalRecordCount: len(all),
			StartIndex:       start,
		})
	})

	c := newTestClient(t, mux)

	var gotIDs []string

	for page, err := range c.Library.GetItemsWithPagination(t.Context(), jellyfin.WithLimit(2)) {
		require.NoError(t, err)

		for _, item := range page.Items {
			gotIDs = append(gotIDs, item.ID)
		}
	}

	assert.Equal(t, []string{"1", "2", "3", "4", "5"}, gotIDs)
}

func TestLibraryService_GetItem(t *testing.T) {
	t.Parallel()

	want := jellyfin.BaseItem{ID: "42", Name: new("Fight Club")}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /Items/42", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Library.GetItem(t.Context(), "42")
	require.NoError(t, err)
	assert.Equal(t, "42", got.ID)
}

func TestLibraryService_GetItem_ProviderIDsUserDataMediaSources(t *testing.T) {
	t.Parallel()

	want := jellyfin.BaseItem{
		ID:             "42",
		Name:           new("Fight Club"),
		ProviderIDs:    map[string]string{"Tmdb": "550", "Imdb": "tt0137523"},
		UserData:       &jellyfin.UserItemDataDto{Played: new(true)},
		MediaSources:   []jellyfin.MediaSourceInfo{{Size: new(int64(1234567))}},
		ProductionYear: new(1999),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /Items/42", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Library.GetItem(t.Context(), "42")
	require.NoError(t, err)

	assert.Equal(t, "550", got.ProviderIDs["Tmdb"])
	assert.Equal(t, "tt0137523", got.ProviderIDs["Imdb"])
	require.NotNil(t, got.UserData)
	assert.True(t, *got.UserData.Played)
	require.Len(t, got.MediaSources, 1)
	assert.Equal(t, int64(1234567), *got.MediaSources[0].Size)
	require.NotNil(t, got.ProductionYear)
	assert.Equal(t, 1999, *got.ProductionYear)
}

func TestLibraryService_GetItem_WithUserID(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /Items/42", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "user-1", r.URL.Query().Get("userId"))
		writeJSON(w, http.StatusOK, jellyfin.BaseItem{ID: "42"})
	})

	c := newTestClient(t, mux)
	_, err := c.Library.GetItem(t.Context(), "42", jellyfin.WithUserID("user-1"))
	require.NoError(t, err)
}

func TestLibraryService_DeleteItem(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /Items/42", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	c := newTestClient(t, mux)
	err := c.Library.DeleteItem(t.Context(), "42")
	require.NoError(t, err)
}

func TestLibraryService_GetItemCounts(t *testing.T) {
	t.Parallel()

	want := jellyfin.ItemCounts{MovieCount: 10, SeriesCount: 2}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /Items/Counts", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Library.GetItemCounts(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 10, got.MovieCount)
}

func TestLibraryService_GetResumeItems(t *testing.T) {
	t.Parallel()

	want := jellyfin.QueryResult[jellyfin.BaseItem]{Items: []jellyfin.BaseItem{{ID: "1"}}, TotalRecordCount: 1}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /UserItems/Resume", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Library.GetResumeItems(t.Context())
	require.NoError(t, err)
	require.Len(t, got.Items, 1)
}

func TestLibraryService_GetLatestMedia(t *testing.T) {
	t.Parallel()

	want := []jellyfin.BaseItem{{ID: "1"}, {ID: "2"}}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /Items/Latest", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Library.GetLatestMedia(t.Context())
	require.NoError(t, err)
	require.Len(t, got, 2)
}

func TestLibraryService_GetRootFolder(t *testing.T) {
	t.Parallel()

	want := jellyfin.BaseItem{ID: "root", Name: new("Media")}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /Items/Root", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Library.GetRootFolder(t.Context())
	require.NoError(t, err)
	assert.Equal(t, "root", got.ID)
}

func TestLibraryService_Download(t *testing.T) {
	t.Parallel()

	want := []byte("fake movie bytes")

	mux := http.NewServeMux()
	mux.HandleFunc("GET /Items/item-1/Download", func(w http.ResponseWriter, r *http.Request) {
		assertAuthHeader(t, r)
		w.Header().Set("Content-Type", "video/mp4")
		w.Header().Set("Content-Length", strconv.Itoa(len(want)))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(want)
	})

	c := newTestClient(t, mux)
	body, header, err := c.Library.Download(t.Context(), "item-1")
	require.NoError(t, err)

	defer func() { _ = body.Close() }()

	got, err := io.ReadAll(body)
	require.NoError(t, err)
	assert.Equal(t, want, got)
	assert.Equal(t, "video/mp4", header.Get("Content-Type"))
}

func TestLibraryService_Download_Error(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /Items/item-1/Download", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte("item not found"))
	})

	c := newTestClient(t, mux)
	body, _, err := c.Library.Download(t.Context(), "item-1")
	require.Error(t, err)
	assert.Nil(t, body)

	var apiErr *jellyfin.APIError
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, http.StatusNotFound, apiErr.StatusCode)
	assert.Equal(t, "item not found", apiErr.Message)
}

func TestLibraryService_GetMediaFolders(t *testing.T) {
	t.Parallel()

	want := jellyfin.QueryResult[jellyfin.BaseItem]{Items: []jellyfin.BaseItem{{ID: "1", Name: new("Movies")}}, TotalRecordCount: 1}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /Library/MediaFolders", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Library.GetMediaFolders(t.Context())
	require.NoError(t, err)
	require.Len(t, got.Items, 1)
	assert.Equal(t, "Movies", *got.Items[0].Name)
}
