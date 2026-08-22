package jellyfin_test

import (
	"net/http"
	"testing"

	"github.com/kyouraku88/go-jellyfin/jellyfin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMovieService_GetRecommendations(t *testing.T) {
	t.Parallel()

	want := []jellyfin.RecommendationDto{
		{BaselineItemName: new("Fight Club"), Items: []jellyfin.BaseItem{{ID: "1", Name: new("Se7en")}}},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /Movies/Recommendations", func(w http.ResponseWriter, r *http.Request) {
		assertAuthHeader(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Movie.GetRecommendations(t.Context())
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "Fight Club", *got[0].BaselineItemName)
	require.Len(t, got[0].Items, 1)
	assert.Equal(t, "Se7en", *got[0].Items[0].Name)
}
