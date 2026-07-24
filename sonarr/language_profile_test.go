package sonarr_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/kyouraku88/go-sonarr/sonarr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLanguageProfileService_List(t *testing.T) {
	t.Parallel()

	want := []sonarr.LanguageProfile{{ID: 1, Name: "English"}, {ID: 2, Name: "French"}}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/languageprofile", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.LanguageProfile.List(t.Context())
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, "English", got[0].Name)
}

func TestLanguageProfileService_Get(t *testing.T) {
	t.Parallel()

	want := sonarr.LanguageProfile{ID: 1, Name: "English", UpgradeAllowed: true}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/languageprofile/1", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.LanguageProfile.Get(t.Context(), 1)
	require.NoError(t, err)
	assert.Equal(t, "English", got.Name)
	assert.True(t, got.UpgradeAllowed)
}

func TestLanguageProfileService_Create(t *testing.T) {
	t.Parallel()

	input := sonarr.LanguageProfile{Name: "Custom", UpgradeAllowed: true}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v3/languageprofile", func(w http.ResponseWriter, r *http.Request) {
		var body sonarr.LanguageProfile
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, "Custom", body.Name)
		body.ID = 5
		writeJSON(w, http.StatusCreated, body)
	})

	c := newTestClient(t, mux)
	got, err := c.LanguageProfile.Create(t.Context(), input)
	require.NoError(t, err)
	assert.Equal(t, 5, got.ID)
}

func TestLanguageProfileService_Update(t *testing.T) {
	t.Parallel()

	input := sonarr.LanguageProfile{ID: 5, Name: "Renamed"}

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/languageprofile/5", func(w http.ResponseWriter, r *http.Request) {
		var body sonarr.LanguageProfile
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, "Renamed", body.Name)
		writeJSON(w, http.StatusOK, body)
	})

	c := newTestClient(t, mux)
	got, err := c.LanguageProfile.Update(t.Context(), 5, input)
	require.NoError(t, err)
	assert.Equal(t, "Renamed", got.Name)
}

func TestLanguageProfileService_Delete(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /api/v3/languageprofile/5", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.LanguageProfile.Delete(t.Context(), 5)
	require.NoError(t, err)
}

func TestLanguageProfileService_Get_Error(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/languageprofile/1", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusNotFound, errorBody("language profile not found"))
	})

	c := newTestClient(t, mux)
	_, err := c.LanguageProfile.Get(t.Context(), 1)
	require.Error(t, err)

	var apiErr *sonarr.APIError
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, http.StatusNotFound, apiErr.StatusCode)
}
