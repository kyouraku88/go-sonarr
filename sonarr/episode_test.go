package sonarr_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/kyouraku88/go-sonarr/sonarr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEpisodeService_List(t *testing.T) {
	t.Parallel()

	want := []sonarr.Episode{{ID: 1, SeriesID: 42}, {ID: 2, SeriesID: 42}}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/episode", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Episode.List(t.Context())
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, 42, got[0].SeriesID)
}

func TestEpisodeService_List_Options(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/episode", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		assert.Equal(t, "42", q.Get("seriesId"))
		assert.Equal(t, "1", q.Get("seasonNumber"))
		assert.Equal(t, []string{"5", "6"}, q["episodeIds"])
		assert.Equal(t, "9", q.Get("episodeFileId"))
		assert.Equal(t, "true", q.Get("includeSeries"))
		assert.Equal(t, "true", q.Get("includeEpisodeFile"))
		assert.Equal(t, "true", q.Get("includeImages"))
		writeJSON(w, http.StatusOK, []sonarr.Episode{})
	})

	c := newTestClient(t, mux)
	_, err := c.Episode.List(t.Context(),
		sonarr.WithSeriesID(42),
		sonarr.WithSeasonNumber(1),
		sonarr.WithEpisodeIDs(5, 6),
		sonarr.WithEpisodeFileID(9),
		sonarr.WithIncludeSeries(true),
		sonarr.WithIncludeEpisodeFile(true),
		sonarr.WithIncludeImages(true),
	)
	require.NoError(t, err)
}

func TestEpisodeService_Get(t *testing.T) {
	t.Parallel()

	want := sonarr.Episode{ID: 7, SeriesID: 42, SeasonNumber: 1, EpisodeNumber: 3}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/episode/7", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Episode.Get(t.Context(), 7)
	require.NoError(t, err)
	assert.Equal(t, 7, got.ID)
	assert.Equal(t, 3, got.EpisodeNumber)
}

func TestEpisodeService_Update(t *testing.T) {
	t.Parallel()

	input := sonarr.Episode{ID: 7, Monitored: true}

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/episode/7", func(w http.ResponseWriter, r *http.Request) {
		var body sonarr.Episode
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.True(t, body.Monitored)
		writeJSON(w, http.StatusOK, body)
	})

	c := newTestClient(t, mux)
	got, err := c.Episode.Update(t.Context(), 7, input)
	require.NoError(t, err)
	assert.Equal(t, 7, got.ID)
}

func TestEpisodeService_MonitorEpisodes(t *testing.T) {
	t.Parallel()

	input := sonarr.EpisodesMonitored{EpisodeIDs: []int{1, 2, 3}, Monitored: true}
	want := []sonarr.Episode{{ID: 1, Monitored: true}, {ID: 2, Monitored: true}, {ID: 3, Monitored: true}}

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/episode/monitor", func(w http.ResponseWriter, r *http.Request) {
		var body sonarr.EpisodesMonitored
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, []int{1, 2, 3}, body.EpisodeIDs)
		assert.True(t, body.Monitored)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Episode.MonitorEpisodes(t.Context(), input)
	require.NoError(t, err)
	require.Len(t, got, 3)
}

func TestEpisodeService_Get_Error(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		statusCode int
	}{
		{tcNotFound, http.StatusNotFound},
		{tcServerError, http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mux := http.NewServeMux()
			mux.HandleFunc("GET /api/v3/episode/1", func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, tt.statusCode, errorBody("some error"))
			})

			c := newTestClient(t, mux)
			_, err := c.Episode.Get(t.Context(), 1)
			require.Error(t, err)

			var apiErr *sonarr.APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, tt.statusCode, apiErr.StatusCode)
		})
	}
}
