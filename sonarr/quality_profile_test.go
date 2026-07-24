package sonarr_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/kyouraku88/go-sonarr/sonarr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestQualityProfileService_List(t *testing.T) {
	t.Parallel()

	want := []sonarr.QualityProfile{
		{ID: 1, Name: "HD-1080p", UpgradeAllowed: true, Cutoff: 7},
		{ID: 2, Name: "Ultra-HD", UpgradeAllowed: false, Cutoff: 19},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/qualityprofile", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.QualityProfile.List(t.Context())
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, "HD-1080p", got[0].Name)
	assert.True(t, got[0].UpgradeAllowed)
	assert.False(t, got[1].UpgradeAllowed)
}

func TestQualityProfileService_Get(t *testing.T) {
	t.Parallel()

	want := sonarr.QualityProfile{
		ID:             3,
		Name:           "Any",
		MinFormatScore: 10,
		Items: []sonarr.QualityProfileQualityItem{
			{
				ID:      1,
				Name:    "WEB Tier",
				Allowed: true,
				Items: []sonarr.QualityProfileQualityItem{
					{ID: 10, Quality: &sonarr.Quality{ID: 3, Name: "WEBDL-720p"}, Allowed: true},
					{ID: 11, Quality: &sonarr.Quality{ID: 4, Name: "WEBDL-1080p"}, Allowed: true},
				},
			},
		},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/qualityprofile/3", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.QualityProfile.Get(t.Context(), 3)
	require.NoError(t, err)
	assert.Equal(t, 3, got.ID)
	assert.Equal(t, 10, got.MinFormatScore)
	require.Len(t, got.Items, 1)
	assert.Equal(t, "WEB Tier", got.Items[0].Name)
	require.Len(t, got.Items[0].Items, 2)
	require.NotNil(t, got.Items[0].Items[0].Quality)
	assert.Equal(t, "WEBDL-720p", got.Items[0].Items[0].Quality.Name)
}

func TestQualityProfileService_Create(t *testing.T) {
	t.Parallel()

	input := sonarr.QualityProfile{
		Name:           "Custom",
		UpgradeAllowed: true,
		Cutoff:         5,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v3/qualityprofile", func(w http.ResponseWriter, r *http.Request) {
		var body sonarr.QualityProfile
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, "Custom", body.Name)
		assert.True(t, body.UpgradeAllowed)
		body.ID = 99
		writeJSON(w, http.StatusCreated, body)
	})

	c := newTestClient(t, mux)
	got, err := c.QualityProfile.Create(t.Context(), input)
	require.NoError(t, err)
	assert.Equal(t, 99, got.ID)
}

func TestQualityProfileService_Update(t *testing.T) {
	t.Parallel()

	input := sonarr.QualityProfile{ID: 4, Name: "Updated Profile", Cutoff: 8}

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/qualityprofile/4", func(w http.ResponseWriter, r *http.Request) {
		var body sonarr.QualityProfile
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, 4, body.ID)
		writeJSON(w, http.StatusOK, body)
	})

	c := newTestClient(t, mux)
	got, err := c.QualityProfile.Update(t.Context(), 4, input)
	require.NoError(t, err)
	assert.Equal(t, 4, got.ID)
}

func TestQualityProfileService_Delete(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /api/v3/qualityprofile/6", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.QualityProfile.Delete(t.Context(), 6)
	require.NoError(t, err)
}

func TestQualityProfileService_Schema(t *testing.T) {
	t.Parallel()

	want := sonarr.QualityProfile{Name: "", Cutoff: 1}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/qualityprofile/schema", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.QualityProfile.Schema(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 1, got.Cutoff)
}

func TestQualityProfileService_Get_Error(t *testing.T) {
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
			mux.HandleFunc("GET /api/v3/qualityprofile/1", func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, tt.statusCode, errorBody("some error"))
			})

			c := newTestClient(t, mux)
			_, err := c.QualityProfile.Get(t.Context(), 1)
			require.Error(t, err)

			var apiErr *sonarr.APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, tt.statusCode, apiErr.StatusCode)
		})
	}
}
