package sonarr_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/kyouraku88/go-sonarr/sonarr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReleaseProfileService_List(t *testing.T) {
	t.Parallel()

	want := []sonarr.ReleaseProfile{
		{ID: 1, Name: "Preferred Terms", Enabled: true, IndexerID: 0},
		{ID: 2, Name: "Ignored Terms", Enabled: false, IndexerID: 1},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/releaseprofile", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.ReleaseProfile.List(t.Context())
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, "Preferred Terms", got[0].Name)
	assert.True(t, got[0].Enabled)
}

func TestReleaseProfileService_Get(t *testing.T) {
	t.Parallel()

	want := sonarr.ReleaseProfile{ID: 3, Name: "Custom Profile", Enabled: true}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/releaseprofile/3", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.ReleaseProfile.Get(t.Context(), 3)
	require.NoError(t, err)
	assert.Equal(t, 3, got.ID)
}

func TestReleaseProfileService_Create(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v3/releaseprofile", func(w http.ResponseWriter, r *http.Request) {
		var body sonarr.ReleaseProfile
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, "New Profile", body.Name)
		body.ID = 4
		writeJSON(w, http.StatusCreated, body)
	})

	c := newTestClient(t, mux)
	got, err := c.ReleaseProfile.Create(t.Context(), sonarr.ReleaseProfile{Name: "New Profile", Enabled: true})
	require.NoError(t, err)
	assert.Equal(t, 4, got.ID)
}

func TestReleaseProfileService_Update(t *testing.T) {
	t.Parallel()

	body := sonarr.ReleaseProfile{ID: 4, Name: "Updated Profile", Enabled: false}
	want := body

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/releaseprofile/4", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.ReleaseProfile.Update(t.Context(), 4, body)
	require.NoError(t, err)
	assert.Equal(t, 4, got.ID)
	assert.False(t, got.Enabled)
}

func TestReleaseProfileService_Delete(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /api/v3/releaseprofile/5", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.ReleaseProfile.Delete(t.Context(), 5)
	require.NoError(t, err)
}

func TestReleaseProfileService_Get_Error(t *testing.T) {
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
			mux.HandleFunc("GET /api/v3/releaseprofile/1", func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, tt.statusCode, errorBody("some error"))
			})

			c := newTestClient(t, mux)
			_, err := c.ReleaseProfile.Get(t.Context(), 1)
			require.Error(t, err)

			var apiErr *sonarr.APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, tt.statusCode, apiErr.StatusCode)
		})
	}
}
