package sonarr_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/kyouraku88/go-sonarr/sonarr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEpisodeFileService_List(t *testing.T) {
	t.Parallel()

	want := []sonarr.EpisodeFile{{ID: 1, SeriesID: 42}, {ID: 2, SeriesID: 42}}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/episodefile", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.EpisodeFile.List(t.Context())
	require.NoError(t, err)
	require.Len(t, got, 2)
}

func TestEpisodeFileService_List_Options(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/episodefile", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		assert.Equal(t, "42", q.Get("seriesId"))
		assert.Equal(t, []string{"1", "2"}, q["episodeFileIds"])
		writeJSON(w, http.StatusOK, []sonarr.EpisodeFile{})
	})

	c := newTestClient(t, mux)
	_, err := c.EpisodeFile.List(t.Context(),
		sonarr.WithEpisodeFileSeriesID(42),
		sonarr.WithEpisodeFileIDs(1, 2),
	)
	require.NoError(t, err)
}

func TestEpisodeFileService_Get(t *testing.T) {
	t.Parallel()

	want := sonarr.EpisodeFile{ID: 5, SeriesID: 42, Size: 1024}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/episodefile/5", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.EpisodeFile.Get(t.Context(), 5)
	require.NoError(t, err)
	assert.Equal(t, int64(1024), got.Size)
}

func TestEpisodeFileService_Update(t *testing.T) {
	t.Parallel()

	input := sonarr.EpisodeFile{ID: 5, ReleaseGroup: "GROUP"}

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/episodefile/5", func(w http.ResponseWriter, r *http.Request) {
		var body sonarr.EpisodeFile
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, "GROUP", body.ReleaseGroup)
		writeJSON(w, http.StatusOK, body)
	})

	c := newTestClient(t, mux)
	got, err := c.EpisodeFile.Update(t.Context(), 5, input)
	require.NoError(t, err)
	assert.Equal(t, 5, got.ID)
}

func TestEpisodeFileService_Delete(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /api/v3/episodefile/5", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.EpisodeFile.Delete(t.Context(), 5)
	require.NoError(t, err)
}

func TestEpisodeFileService_Editor(t *testing.T) {
	t.Parallel()

	input := sonarr.EpisodeFileEdit{EpisodeFileIDs: []int{1, 2}, SceneName: "scene"}
	want := []sonarr.EpisodeFile{{ID: 1}, {ID: 2}}

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/episodefile/editor", func(w http.ResponseWriter, r *http.Request) {
		var body sonarr.EpisodeFileEdit
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, []int{1, 2}, body.EpisodeFileIDs)
		assert.Equal(t, "scene", body.SceneName)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.EpisodeFile.Editor(t.Context(), input)
	require.NoError(t, err)
	require.Len(t, got, 2)
}

func TestEpisodeFileService_UpdateBulk(t *testing.T) {
	t.Parallel()

	input := []sonarr.EpisodeFile{{ID: 1}, {ID: 2}}

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/episodefile/bulk", func(w http.ResponseWriter, r *http.Request) {
		var body []sonarr.EpisodeFile
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Len(t, body, 2)
		writeJSON(w, http.StatusOK, input)
	})

	c := newTestClient(t, mux)
	got, err := c.EpisodeFile.UpdateBulk(t.Context(), input)
	require.NoError(t, err)
	require.Len(t, got, 2)
}

func TestEpisodeFileService_DeleteBulk(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /api/v3/episodefile/bulk", func(w http.ResponseWriter, r *http.Request) {
		var body sonarr.EpisodeFileEdit
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, []int{3, 4}, body.EpisodeFileIDs)
		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.EpisodeFile.DeleteBulk(t.Context(), sonarr.EpisodeFileEdit{EpisodeFileIDs: []int{3, 4}})
	require.NoError(t, err)
}

func TestEpisodeFileService_Get_Error(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/episodefile/1", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusNotFound, errorBody("episode file not found"))
	})

	c := newTestClient(t, mux)
	_, err := c.EpisodeFile.Get(t.Context(), 1)
	require.Error(t, err)

	var apiErr *sonarr.APIError
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, http.StatusNotFound, apiErr.StatusCode)
}
