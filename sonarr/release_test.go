package sonarr_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/kyouraku88/go-sonarr/sonarr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReleaseService_List(t *testing.T) {
	t.Parallel()

	want := []sonarr.Release{
		{ID: 1, GUID: "guid-1", Title: "Series.S01E01.1080p.WEB-DL", Size: 1000000000, Approved: true},
		{ID: 2, GUID: "guid-2", Title: "Series.S01E01.720p.WEB-DL", Size: 500000000, Approved: false},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/release", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Release.List(t.Context())
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, "guid-1", got[0].GUID)
	assert.True(t, got[0].Approved)
	assert.False(t, got[1].Approved)
}

func TestReleaseService_List_Options(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/release", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		assert.Equal(t, "42", q.Get("seriesId"))
		assert.Equal(t, "99", q.Get("episodeId"))
		assert.Equal(t, "1", q.Get("seasonNumber"))
		writeJSON(w, http.StatusOK, []sonarr.Release{})
	})

	c := newTestClient(t, mux)
	_, err := c.Release.List(t.Context(),
		sonarr.WithReleaseSeriesID(42),
		sonarr.WithReleaseEpisodeID(99),
		sonarr.WithReleaseSeasonNumber(1),
	)
	require.NoError(t, err)
}

func TestReleaseService_Grab(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v3/release", func(w http.ResponseWriter, r *http.Request) {
		var body sonarr.Release
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, "guid-123", body.GUID)
		assert.Equal(t, 5, body.IndexerID)
		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.Release.Grab(t.Context(), sonarr.Release{GUID: "guid-123", IndexerID: 5})
	require.NoError(t, err)
}

func TestReleaseService_Push(t *testing.T) {
	t.Parallel()

	body := sonarr.Release{Title: "Series.S01E01.1080p", DownloadURL: "http://example.com/release.nzb"}
	want := []sonarr.Release{
		{ID: 1, Title: "Series.S01E01.1080p", Approved: true},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v3/release/push", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Release.Push(t.Context(), body)
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.True(t, got[0].Approved)
}

func TestReleaseService_List_Error(t *testing.T) {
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
			mux.HandleFunc("GET /api/v3/release", func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, tt.statusCode, errorBody("some error"))
			})

			c := newTestClient(t, mux)
			_, err := c.Release.List(t.Context())
			require.Error(t, err)

			var apiErr *sonarr.APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, tt.statusCode, apiErr.StatusCode)
		})
	}
}
