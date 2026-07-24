package sonarr_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/kyouraku88/go-sonarr/sonarr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSeriesEditorService_Edit(t *testing.T) {
	t.Parallel()

	input := sonarr.SeriesEdit{
		SeriesIDs: []int{1, 2, 3},
		Monitored: new(true),
		Tags:      []int{10, 20},
		ApplyTags: sonarr.ApplyTagsAdd,
	}
	want := []sonarr.Series{{ID: 1}, {ID: 2}, {ID: 3}}

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/series/editor", func(w http.ResponseWriter, r *http.Request) {
		var body sonarr.SeriesEdit
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, []int{1, 2, 3}, body.SeriesIDs)

		if assert.NotNil(t, body.Monitored) {
			assert.True(t, *body.Monitored)
		}

		assert.Equal(t, sonarr.ApplyTagsAdd, body.ApplyTags)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.SeriesEditor.Edit(t.Context(), input)
	require.NoError(t, err)
	require.Len(t, got, 3)
}

func TestSeriesEditorService_DeleteBulk(t *testing.T) {
	t.Parallel()

	input := sonarr.SeriesEdit{
		SeriesIDs:   []int{4, 5},
		DeleteFiles: true,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /api/v3/series/editor", func(w http.ResponseWriter, r *http.Request) {
		var body sonarr.SeriesEdit
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, []int{4, 5}, body.SeriesIDs)
		assert.True(t, body.DeleteFiles)
		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.SeriesEditor.DeleteBulk(t.Context(), input)
	require.NoError(t, err)
}

func TestSeriesEditorService_Edit_Error(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/series/editor", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusBadRequest, errorBody("invalid series ids"))
	})

	c := newTestClient(t, mux)
	_, err := c.SeriesEditor.Edit(t.Context(), sonarr.SeriesEdit{SeriesIDs: []int{1}})
	require.Error(t, err)

	var apiErr *sonarr.APIError
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, http.StatusBadRequest, apiErr.StatusCode)
}
