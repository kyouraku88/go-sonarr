package sonarr_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/kyouraku88/go-sonarr/sonarr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestManualImportService_List(t *testing.T) {
	t.Parallel()

	want := []sonarr.ManualImportItem{
		{ID: 1, Path: "/downloads/Show.S01E01.mkv", Name: "Show.S01E01", Size: 1000000000},
		{ID: 2, Path: "/downloads/Show.S01E02.mkv", Name: "Show.S01E02", Size: 2000000000},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/manualimport", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.ManualImport.List(t.Context())
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, "/downloads/Show.S01E01.mkv", got[0].Path)
	assert.Equal(t, int64(2000000000), got[1].Size)
}

func TestManualImportService_List_Options(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/manualimport", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		assert.Equal(t, "/downloads", q.Get("folder"))
		assert.Equal(t, "abc123", q.Get("downloadId"))
		assert.Equal(t, "10", q.Get("seriesId"))
		assert.Equal(t, "1", q.Get("seasonNumber"))
		assert.Equal(t, "true", q.Get("filterExistingFiles"))
		writeJSON(w, http.StatusOK, []sonarr.ManualImportItem{})
	})

	c := newTestClient(t, mux)
	_, err := c.ManualImport.List(t.Context(),
		sonarr.WithManualImportFolder("/downloads"),
		sonarr.WithManualImportDownloadID("abc123"),
		sonarr.WithManualImportSeriesID(10),
		sonarr.WithManualImportSeasonNumber(1),
		sonarr.WithManualImportFilterExistingFiles(true),
	)
	require.NoError(t, err)
}

func TestManualImportService_Reprocess(t *testing.T) {
	t.Parallel()

	body := []sonarr.ManualImportReprocess{
		{ID: 1, SeriesID: 42, Path: "/downloads/Show.S01E01.mkv"},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v3/manualimport", func(w http.ResponseWriter, r *http.Request) {
		var got []sonarr.ManualImportReprocess
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&got))

		if assert.Len(t, got, 1) {
			assert.Equal(t, 42, got[0].SeriesID)
		}

		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.ManualImport.Reprocess(t.Context(), body)
	require.NoError(t, err)
}

func TestManualImportService_List_Error(t *testing.T) {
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
			mux.HandleFunc("GET /api/v3/manualimport", func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, tt.statusCode, errorBody("some error"))
			})

			c := newTestClient(t, mux)
			_, err := c.ManualImport.List(t.Context())
			require.Error(t, err)

			var apiErr *sonarr.APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, tt.statusCode, apiErr.StatusCode)
		})
	}
}
