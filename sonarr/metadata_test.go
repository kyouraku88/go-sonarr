package sonarr_test

import (
	"net/http"
	"testing"

	"github.com/kyouraku88/go-sonarr/sonarr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMetadataService_List(t *testing.T) {
	t.Parallel()

	want := []sonarr.Metadata{
		{ID: 1, Name: "Kodi (XBMC) / Emby", Enable: true},
		{ID: 2, Name: "Roksbox", Enable: false},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/metadata", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Metadata.List(t.Context())
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, "Kodi (XBMC) / Emby", got[0].Name)
	assert.True(t, got[0].Enable)
}

func TestMetadataService_Get(t *testing.T) {
	t.Parallel()

	want := sonarr.Metadata{ID: 3, Name: "MediaBrowser", Enable: false}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/metadata/3", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Metadata.Get(t.Context(), 3)
	require.NoError(t, err)
	assert.Equal(t, 3, got.ID)
}

func TestMetadataService_Schema(t *testing.T) {
	t.Parallel()

	want := []sonarr.Metadata{{Name: "KodiMetadata"}}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/metadata/schema", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Metadata.Schema(t.Context())
	require.NoError(t, err)
	require.Len(t, got, 1)
}

func TestMetadataService_Create(t *testing.T) {
	t.Parallel()

	body := sonarr.Metadata{Name: "New Agent", Enable: true}
	want := sonarr.Metadata{ID: 4, Name: "New Agent", Enable: true}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v3/metadata", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusCreated, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Metadata.Create(t.Context(), body)
	require.NoError(t, err)
	assert.Equal(t, 4, got.ID)
}

func TestMetadataService_Update(t *testing.T) {
	t.Parallel()

	body := sonarr.Metadata{ID: 4, Name: "Updated Agent", Enable: false}
	want := body

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/metadata/4", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Metadata.Update(t.Context(), 4, body)
	require.NoError(t, err)
	assert.Equal(t, 4, got.ID)
	assert.False(t, got.Enable)
}

func TestMetadataService_Update_ForceSave(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/metadata/7", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "true", r.URL.Query().Get("forceSave"))
		writeJSON(w, http.StatusOK, sonarr.Metadata{ID: 7})
	})

	c := newTestClient(t, mux)
	_, err := c.Metadata.Update(t.Context(), 7, sonarr.Metadata{ID: 7}, sonarr.WithMetadataForceSave(true))
	require.NoError(t, err)
}

func TestMetadataService_Delete(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /api/v3/metadata/5", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.Metadata.Delete(t.Context(), 5)
	require.NoError(t, err)
}

func TestMetadataService_Test(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v3/metadata/test", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.Metadata.Test(t.Context(), sonarr.Metadata{Name: "Kodi"})
	require.NoError(t, err)
}

func TestMetadataService_TestAll(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v3/metadata/testall", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.Metadata.TestAll(t.Context())
	require.NoError(t, err)
}

func TestMetadataService_Action(t *testing.T) {
	t.Parallel()

	want := sonarr.Metadata{Name: "Kodi"}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v3/metadata/action/exportNfo", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Metadata.Action(t.Context(), "exportNfo", sonarr.Metadata{Name: "Kodi"})
	require.NoError(t, err)
	assert.Equal(t, "Kodi", got.Name)
}

func TestMetadataService_Get_Error(t *testing.T) {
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
			mux.HandleFunc("GET /api/v3/metadata/1", func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, tt.statusCode, errorBody("some error"))
			})

			c := newTestClient(t, mux)
			_, err := c.Metadata.Get(t.Context(), 1)
			require.Error(t, err)

			var apiErr *sonarr.APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, tt.wantCode, apiErr.StatusCode)
		})
	}
}
