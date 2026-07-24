package sonarr_test

import (
	"net/http"
	"testing"

	"github.com/kyouraku88/go-sonarr/sonarr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRenameService_List(t *testing.T) {
	t.Parallel()

	want := []sonarr.RenamePreview{
		{ID: 1, SeriesID: 10, SeasonNumber: 1, EpisodeFileID: 100, ExistingPath: "/tv/Show/Show.S01E01.mkv", NewPath: "/tv/Show/Season 01/Show - S01E01.mkv"},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/rename", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Rename.List(t.Context())
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, 10, got[0].SeriesID)
	assert.Equal(t, "/tv/Show/Show.S01E01.mkv", got[0].ExistingPath)
}

func TestRenameService_List_Options(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/rename", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		assert.Equal(t, "10", q.Get("seriesId"))
		assert.Equal(t, "1", q.Get("seasonNumber"))
		writeJSON(w, http.StatusOK, []sonarr.RenamePreview{})
	})

	c := newTestClient(t, mux)
	_, err := c.Rename.List(t.Context(),
		sonarr.WithRenameSeriesID(10),
		sonarr.WithRenameSeasonNumber(1),
	)
	require.NoError(t, err)
}

func TestRenameService_List_Error(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		statusCode int
	}{
		{tcNotFound, http.StatusNotFound},
		{tcServerError, http.StatusInternalServerError},
		{tcUnauthorized, http.StatusUnauthorized},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mux := http.NewServeMux()
			mux.HandleFunc("GET /api/v3/rename", func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, tt.statusCode, errorBody("some error"))
			})

			c := newTestClient(t, mux)
			_, err := c.Rename.List(t.Context())
			require.Error(t, err)

			var apiErr *sonarr.APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, tt.statusCode, apiErr.StatusCode)
		})
	}
}
