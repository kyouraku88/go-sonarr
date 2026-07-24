package sonarr_test

import (
	"net/http"
	"testing"

	"github.com/kyouraku88/go-sonarr/sonarr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseService_Parse(t *testing.T) {
	t.Parallel()

	want := sonarr.ParseResult{
		ID:    1,
		Title: "Show.S01E01.1080p.WEB.mkv",
		ParsedEpisodeInfo: &sonarr.ParsedEpisodeInfo{
			SeriesTitle: "Show",
			SeriesTitleInfo: &sonarr.SeriesTitleInfo{
				Title: "Show",
				Year:  2020,
			},
			SeasonNumber:   1,
			EpisodeNumbers: []int{1},
		},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/parse", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		assert.Equal(t, "Show.S01E01.1080p.WEB.mkv", r.URL.Query().Get("title"))
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Parse.Parse(t.Context(), sonarr.WithParseTitle("Show.S01E01.1080p.WEB.mkv"))
	require.NoError(t, err)
	assert.Equal(t, "Show.S01E01.1080p.WEB.mkv", got.Title)
	require.NotNil(t, got.ParsedEpisodeInfo)
	assert.Equal(t, "Show", got.ParsedEpisodeInfo.SeriesTitle)
	assert.Equal(t, 1, got.ParsedEpisodeInfo.SeasonNumber)
	require.NotNil(t, got.ParsedEpisodeInfo.SeriesTitleInfo)
	assert.Equal(t, 2020, got.ParsedEpisodeInfo.SeriesTitleInfo.Year)
}

func TestParseService_Parse_PathOption(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/parse", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/downloads/Show.S01E01.mkv", r.URL.Query().Get("path"))
		writeJSON(w, http.StatusOK, sonarr.ParseResult{ID: 2})
	})

	c := newTestClient(t, mux)
	got, err := c.Parse.Parse(t.Context(), sonarr.WithParsePath("/downloads/Show.S01E01.mkv"))
	require.NoError(t, err)
	assert.Equal(t, 2, got.ID)
}

func TestParseService_Parse_NoOptions(t *testing.T) {
	t.Parallel()

	want := sonarr.ParseResult{ID: 3}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/parse", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Parse.Parse(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 3, got.ID)
}

func TestParseService_Parse_Error(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		statusCode int
	}{
		{tcBadRequest, http.StatusBadRequest},
		{tcServerError, http.StatusInternalServerError},
		{tcUnauthorized, http.StatusUnauthorized},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mux := http.NewServeMux()
			mux.HandleFunc("GET /api/v3/parse", func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, tt.statusCode, errorBody("some error"))
			})

			c := newTestClient(t, mux)
			_, err := c.Parse.Parse(t.Context())
			require.Error(t, err)

			var apiErr *sonarr.APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, tt.statusCode, apiErr.StatusCode)
		})
	}
}
