package sonarr_test

import (
	"net/http"
	"testing"

	"github.com/kyouraku88/go-sonarr/sonarr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const localizationStringAdd = "Add"

func TestLocalizationService_Get(t *testing.T) {
	t.Parallel()

	want := sonarr.Localization{
		ID: 1,
		Strings: map[string]string{
			localizationStringAdd: localizationStringAdd,
			"Cancel":              "Cancel",
		},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/localization", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Localization.Get(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 1, got.ID)
	assert.Equal(t, localizationStringAdd, got.Strings[localizationStringAdd])
	assert.Equal(t, "Cancel", got.Strings["Cancel"])
}

func TestLocalizationService_GetByID(t *testing.T) {
	t.Parallel()

	want := sonarr.Localization{ID: 5, Strings: map[string]string{localizationStringAdd: localizationStringAdd}}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/localization/5", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Localization.GetByID(t.Context(), 5)
	require.NoError(t, err)
	assert.Equal(t, 5, got.ID)
	assert.Equal(t, localizationStringAdd, got.Strings[localizationStringAdd])
}

func TestLocalizationService_Language(t *testing.T) {
	t.Parallel()

	want := sonarr.LocalizationLanguage{Identifier: "en"}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/localization/language", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Localization.Language(t.Context())
	require.NoError(t, err)
	assert.Equal(t, "en", got.Identifier)
}

func TestLocalizationService_Get_Error(t *testing.T) {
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
			mux.HandleFunc("GET /api/v3/localization", func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, tt.statusCode, errorBody("some error"))
			})

			c := newTestClient(t, mux)
			_, err := c.Localization.Get(t.Context())
			require.Error(t, err)

			var apiErr *sonarr.APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, tt.statusCode, apiErr.StatusCode)
		})
	}
}
