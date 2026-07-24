package sonarr_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/kyouraku88/go-sonarr/sonarr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const seriesTitleBreakingBad = "Breaking Bad"

func TestSeriesService_List(t *testing.T) {
	t.Parallel()

	want := []sonarr.Series{{ID: 1, TvdbID: 100}, {ID: 2, TvdbID: 200}}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/series", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Series.List(t.Context())
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, want[0].ID, got[0].ID)
	assert.Equal(t, want[1].TvdbID, got[1].TvdbID)
}

func TestSeriesService_List_Options(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/series", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		assert.Equal(t, "12345", q.Get("tvdbId"))
		assert.Equal(t, "true", q.Get("includeSeasonImages"))
		writeJSON(w, http.StatusOK, []sonarr.Series{})
	})

	c := newTestClient(t, mux)
	_, err := c.Series.List(t.Context(),
		sonarr.WithTvdbID(12345),
		sonarr.WithIncludeSeasonImages(true),
	)
	require.NoError(t, err)
}

func TestSeriesService_Get(t *testing.T) {
	t.Parallel()

	want := sonarr.Series{ID: 42, TvdbID: 81189, Title: seriesTitleBreakingBad}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/series/42", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Series.Get(t.Context(), 42)
	require.NoError(t, err)
	assert.Equal(t, 42, got.ID)
	assert.Equal(t, 81189, got.TvdbID)
	assert.Equal(t, seriesTitleBreakingBad, got.Title)
}

func TestSeriesService_Create(t *testing.T) {
	t.Parallel()

	input := sonarr.Series{TvdbID: 81189, QualityProfileID: 1}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v3/series", func(w http.ResponseWriter, r *http.Request) {
		var body sonarr.Series
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, 81189, body.TvdbID)
		assert.Equal(t, 1, body.QualityProfileID)
		body.ID = 10
		writeJSON(w, http.StatusCreated, body)
	})

	c := newTestClient(t, mux)
	got, err := c.Series.Create(t.Context(), input)
	require.NoError(t, err)
	assert.Equal(t, 10, got.ID)
	assert.Equal(t, 81189, got.TvdbID)
}

func TestSeriesService_Update(t *testing.T) {
	t.Parallel()

	input := sonarr.Series{ID: 5, TvdbID: 81189, Monitored: true}

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/series/5", func(w http.ResponseWriter, r *http.Request) {
		var body sonarr.Series
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, 5, body.ID)
		assert.True(t, body.Monitored)
		writeJSON(w, http.StatusOK, body)
	})

	c := newTestClient(t, mux)
	got, err := c.Series.Update(t.Context(), 5, input)
	require.NoError(t, err)
	assert.Equal(t, 5, got.ID)
}

func TestSeriesService_Update_MoveFiles(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/series/7", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "true", r.URL.Query().Get("moveFiles"))
		writeJSON(w, http.StatusOK, sonarr.Series{ID: 7})
	})

	c := newTestClient(t, mux)
	_, err := c.Series.Update(t.Context(), 7, sonarr.Series{ID: 7}, sonarr.WithMoveFiles(true))
	require.NoError(t, err)
}

func TestSeriesService_Delete(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /api/v3/series/3", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.Series.Delete(t.Context(), 3)
	require.NoError(t, err)
}

func TestSeriesService_Delete_Options(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /api/v3/series/3", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		assert.Equal(t, "true", q.Get("deleteFiles"))
		assert.Equal(t, "true", q.Get("addImportListExclusion"))
		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.Series.Delete(t.Context(), 3,
		sonarr.WithDeleteFiles(true),
		sonarr.WithAddImportListExclusion(true),
	)
	require.NoError(t, err)
}

func TestSeriesService_Lookup(t *testing.T) {
	t.Parallel()

	want := []sonarr.Series{{TvdbID: 81189, Title: seriesTitleBreakingBad}}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/series/lookup", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		assert.Equal(t, "breaking bad", r.URL.Query().Get("term"))
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Series.Lookup(t.Context(), sonarr.WithTerm("breaking bad"))
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, seriesTitleBreakingBad, got[0].Title)
}

func TestSeriesService_Import(t *testing.T) {
	t.Parallel()

	body := []sonarr.Series{
		{TvdbID: 81189, QualityProfileID: 1, Title: seriesTitleBreakingBad},
		{TvdbID: 121361, QualityProfileID: 1, Title: "Game of Thrones"},
	}
	want := []sonarr.Series{
		{ID: 10, TvdbID: 81189, Title: seriesTitleBreakingBad},
		{ID: 11, TvdbID: 121361, Title: "Game of Thrones"},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v3/series/import", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Series.Import(t.Context(), body)
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, 10, got[0].ID)
	assert.Equal(t, 11, got[1].ID)
}

func TestSeriesService_GetFolder(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/series/42/folder", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, seriesTitleBreakingBad)
	})

	c := newTestClient(t, mux)
	got, err := c.Series.GetFolder(t.Context(), 42)
	require.NoError(t, err)
	assert.Equal(t, seriesTitleBreakingBad, got)
}

func TestSeriesService_Get_Error(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		statusCode int
		wantCode   int
	}{
		{tcNotFound, http.StatusNotFound, http.StatusNotFound},
		{tcServerError, http.StatusInternalServerError, http.StatusInternalServerError},
		{tcUnauthorized, http.StatusUnauthorized, http.StatusUnauthorized},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mux := http.NewServeMux()
			mux.HandleFunc("GET /api/v3/series/1", func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, tt.statusCode, errorBody("some error"))
			})

			c := newTestClient(t, mux)
			_, err := c.Series.Get(t.Context(), 1)
			require.Error(t, err)

			var apiErr *sonarr.APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, tt.wantCode, apiErr.StatusCode)
		})
	}
}
