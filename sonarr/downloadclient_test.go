package sonarr_test

import (
	"net/http"
	"testing"

	"github.com/kyouraku88/go-sonarr/sonarr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const downloadClientNameQBittorrent = "qBittorrent"

func TestDownloadClientService_List(t *testing.T) {
	t.Parallel()

	want := []sonarr.DownloadClient{
		{ID: 1, Name: downloadClientNameQBittorrent, Enable: true, Priority: 1},
		{ID: 2, Name: "SABnzbd", Enable: false, Priority: 2},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/downloadclient", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.DownloadClient.List(t.Context())
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, downloadClientNameQBittorrent, got[0].Name)
	assert.True(t, got[0].Enable)
}

func TestDownloadClientService_Get(t *testing.T) {
	t.Parallel()

	want := sonarr.DownloadClient{ID: 3, Name: "Transmission", Enable: true, Protocol: sonarr.DownloadProtocolTorrent}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/downloadclient/3", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.DownloadClient.Get(t.Context(), 3)
	require.NoError(t, err)
	assert.Equal(t, 3, got.ID)
	assert.Equal(t, sonarr.DownloadProtocolTorrent, got.Protocol)
}

func TestDownloadClientService_Schema(t *testing.T) {
	t.Parallel()

	want := []sonarr.DownloadClient{{Name: downloadClientNameQBittorrent}}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/downloadclient/schema", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.DownloadClient.Schema(t.Context())
	require.NoError(t, err)
	require.Len(t, got, 1)
}

func TestDownloadClientService_Create(t *testing.T) {
	t.Parallel()

	body := sonarr.DownloadClient{Name: "NZBGet", Enable: true}
	want := sonarr.DownloadClient{ID: 4, Name: "NZBGet", Enable: true}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v3/downloadclient", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusCreated, want)
	})

	c := newTestClient(t, mux)
	got, err := c.DownloadClient.Create(t.Context(), body)
	require.NoError(t, err)
	assert.Equal(t, 4, got.ID)
}

func TestDownloadClientService_Update(t *testing.T) {
	t.Parallel()

	body := sonarr.DownloadClient{ID: 4, Name: "NZBGet", Enable: false}
	want := body

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/downloadclient/4", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.DownloadClient.Update(t.Context(), 4, body)
	require.NoError(t, err)
	assert.Equal(t, 4, got.ID)
	assert.False(t, got.Enable)
}

func TestDownloadClientService_Update_ForceSave(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/downloadclient/7", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "true", r.URL.Query().Get("forceSave"))
		writeJSON(w, http.StatusOK, sonarr.DownloadClient{ID: 7})
	})

	c := newTestClient(t, mux)
	_, err := c.DownloadClient.Update(t.Context(), 7, sonarr.DownloadClient{ID: 7}, sonarr.WithDownloadClientForceSave(true))
	require.NoError(t, err)
}

func TestDownloadClientService_Delete(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /api/v3/downloadclient/5", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.DownloadClient.Delete(t.Context(), 5)
	require.NoError(t, err)
}

func TestDownloadClientService_Test(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v3/downloadclient/test", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.DownloadClient.Test(t.Context(), sonarr.DownloadClient{Name: downloadClientNameQBittorrent})
	require.NoError(t, err)
}

func TestDownloadClientService_TestAll(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v3/downloadclient/testall", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.DownloadClient.TestAll(t.Context())
	require.NoError(t, err)
}

func TestDownloadClientService_Action(t *testing.T) {
	t.Parallel()

	want := sonarr.DownloadClient{Name: downloadClientNameQBittorrent}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v3/downloadclient/action/checkHealth", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.DownloadClient.Action(t.Context(), "checkHealth", sonarr.DownloadClient{Name: downloadClientNameQBittorrent})
	require.NoError(t, err)
	assert.Equal(t, downloadClientNameQBittorrent, got.Name)
}

func TestDownloadClientService_Edit(t *testing.T) {
	t.Parallel()

	body := sonarr.DownloadClientEdit{IDs: []int{1, 2}, Enable: new(true)}
	want := sonarr.DownloadClient{ID: 1, Enable: true}

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/downloadclient/bulk", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.DownloadClient.Edit(t.Context(), body)
	require.NoError(t, err)
	assert.True(t, got.Enable)
}

func TestDownloadClientService_DeleteBulk(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /api/v3/downloadclient/bulk", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.DownloadClient.DeleteBulk(t.Context(), sonarr.DownloadClientEdit{IDs: []int{1, 2}})
	require.NoError(t, err)
}

func TestDownloadClientService_Get_Error(t *testing.T) {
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
			mux.HandleFunc("GET /api/v3/downloadclient/1", func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, tt.statusCode, errorBody("some error"))
			})

			c := newTestClient(t, mux)
			_, err := c.DownloadClient.Get(t.Context(), 1)
			require.Error(t, err)

			var apiErr *sonarr.APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, tt.wantCode, apiErr.StatusCode)
		})
	}
}
