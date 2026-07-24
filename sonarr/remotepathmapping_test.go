package sonarr_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/kyouraku88/go-sonarr/sonarr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRemotePathMappingService_List(t *testing.T) {
	t.Parallel()

	want := []sonarr.RemotePathMapping{
		{ID: 1, Host: "qbittorrent", RemotePath: "/downloads", LocalPath: "/media/downloads"},
		{ID: 2, Host: "sabnzbd", RemotePath: "/complete", LocalPath: "/media/complete"},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/remotepathmapping", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.RemotePathMapping.List(t.Context())
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, "qbittorrent", got[0].Host)
	assert.Equal(t, "/media/downloads", got[0].LocalPath)
}

func TestRemotePathMappingService_Get(t *testing.T) {
	t.Parallel()

	want := sonarr.RemotePathMapping{ID: 3, Host: "rtorrent", RemotePath: "/torrent", LocalPath: "/media/torrent"}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/remotepathmapping/3", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.RemotePathMapping.Get(t.Context(), 3)
	require.NoError(t, err)
	assert.Equal(t, 3, got.ID)
}

func TestRemotePathMappingService_Create(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v3/remotepathmapping", func(w http.ResponseWriter, r *http.Request) {
		var body sonarr.RemotePathMapping
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, "deluge", body.Host)
		body.ID = 4
		writeJSON(w, http.StatusCreated, body)
	})

	c := newTestClient(t, mux)
	got, err := c.RemotePathMapping.Create(t.Context(), sonarr.RemotePathMapping{Host: "deluge", RemotePath: "/done", LocalPath: "/media/done"})
	require.NoError(t, err)
	assert.Equal(t, 4, got.ID)
}

func TestRemotePathMappingService_Update(t *testing.T) {
	t.Parallel()

	body := sonarr.RemotePathMapping{ID: 4, Host: "deluge", RemotePath: "/done", LocalPath: "/media/updated"}
	want := body

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/remotepathmapping/4", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.RemotePathMapping.Update(t.Context(), 4, body)
	require.NoError(t, err)
	assert.Equal(t, 4, got.ID)
	assert.Equal(t, "/media/updated", got.LocalPath)
}

func TestRemotePathMappingService_Delete(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /api/v3/remotepathmapping/5", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.RemotePathMapping.Delete(t.Context(), 5)
	require.NoError(t, err)
}

func TestRemotePathMappingService_Get_Error(t *testing.T) {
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
			mux.HandleFunc("GET /api/v3/remotepathmapping/1", func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, tt.statusCode, errorBody("some error"))
			})

			c := newTestClient(t, mux)
			_, err := c.RemotePathMapping.Get(t.Context(), 1)
			require.Error(t, err)

			var apiErr *sonarr.APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, tt.statusCode, apiErr.StatusCode)
		})
	}
}
