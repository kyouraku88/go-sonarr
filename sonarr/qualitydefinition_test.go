package sonarr_test

import (
	"net/http"
	"testing"

	"github.com/kyouraku88/go-sonarr/sonarr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestQualityDefinitionService_List(t *testing.T) {
	t.Parallel()

	min1 := 0.0
	max1 := 100.0
	want := []sonarr.QualityDefinition{
		{ID: 1, Title: "SDTV", Weight: 1, MinSize: &min1, MaxSize: &max1},
		{ID: 2, Title: "WEBDL-720p", Weight: 2},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/qualitydefinition", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.QualityDefinition.List(t.Context())
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, "SDTV", got[0].Title)
	require.NotNil(t, got[0].MinSize)
	assert.InDelta(t, 0.0, *got[0].MinSize, 0.001)
}

func TestQualityDefinitionService_Get(t *testing.T) {
	t.Parallel()

	want := sonarr.QualityDefinition{ID: 3, Title: "WEBDL-1080p", Weight: 3}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/qualitydefinition/3", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.QualityDefinition.Get(t.Context(), 3)
	require.NoError(t, err)
	assert.Equal(t, 3, got.ID)
	assert.Equal(t, "WEBDL-1080p", got.Title)
}

func TestQualityDefinitionService_Update(t *testing.T) {
	t.Parallel()

	maxSize := 200.0
	body := sonarr.QualityDefinition{ID: 3, Title: "WEBDL-1080p", Weight: 3, MaxSize: &maxSize}
	want := body

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/qualitydefinition/3", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.QualityDefinition.Update(t.Context(), 3, body)
	require.NoError(t, err)
	assert.Equal(t, 3, got.ID)
	require.NotNil(t, got.MaxSize)
	assert.InDelta(t, 200.0, *got.MaxSize, 0.001)
}

func TestQualityDefinitionService_UpdateBulk(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/qualitydefinition/update", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.QualityDefinition.UpdateBulk(t.Context(), []sonarr.QualityDefinition{
		{ID: 1, Title: "SDTV", Weight: 1},
		{ID: 2, Title: "WEBDL-720p", Weight: 2},
	})
	require.NoError(t, err)
}

func TestQualityDefinitionService_Limits(t *testing.T) {
	t.Parallel()

	want := sonarr.QualityDefinitionLimits{Min: 0, Max: 1200}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/qualitydefinition/limits", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.QualityDefinition.Limits(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 0, got.Min)
	assert.Equal(t, 1200, got.Max)
}

func TestQualityDefinitionService_Get_Error(t *testing.T) {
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
			mux.HandleFunc("GET /api/v3/qualitydefinition/1", func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, tt.statusCode, errorBody("some error"))
			})

			c := newTestClient(t, mux)
			_, err := c.QualityDefinition.Get(t.Context(), 1)
			require.Error(t, err)

			var apiErr *sonarr.APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, tt.statusCode, apiErr.StatusCode)
		})
	}
}
