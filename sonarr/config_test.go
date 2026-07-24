package sonarr_test

import (
	"net/http"
	"testing"

	"github.com/kyouraku88/go-sonarr/sonarr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfigService_Host(t *testing.T) {
	t.Parallel()

	want := sonarr.HostConfig{ID: 1, Port: 8989, EnableSSL: false, AnalyticsEnabled: true}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/config/host", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Config.Host(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 1, got.ID)
	assert.Equal(t, 8989, got.Port)
	assert.False(t, got.EnableSSL)
}

func TestConfigService_UpdateHost(t *testing.T) {
	t.Parallel()

	body := sonarr.HostConfig{ID: 1, Port: 8989, EnableSSL: true}
	want := body

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/config/host/1", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Config.UpdateHost(t.Context(), 1, body)
	require.NoError(t, err)
	assert.Equal(t, 1, got.ID)
	assert.True(t, got.EnableSSL)
}

func TestConfigService_UI(t *testing.T) {
	t.Parallel()

	want := sonarr.UIConfig{ID: 1, CalendarWeekColumnHeader: "ddd M/D"}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/config/ui", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Config.UI(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 1, got.ID)
	assert.Equal(t, "ddd M/D", got.CalendarWeekColumnHeader)
}

func TestConfigService_UpdateUI(t *testing.T) {
	t.Parallel()

	body := sonarr.UIConfig{ID: 1, CalendarWeekColumnHeader: "ddd D/M"}
	want := body

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/config/ui/1", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Config.UpdateUI(t.Context(), 1, body)
	require.NoError(t, err)
	assert.Equal(t, "ddd D/M", got.CalendarWeekColumnHeader)
}

func TestConfigService_Naming(t *testing.T) {
	t.Parallel()

	want := sonarr.NamingConfig{ID: 1, RenameEpisodes: true, ReplaceIllegalCharacters: true}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/config/naming", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Config.Naming(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 1, got.ID)
	assert.True(t, got.RenameEpisodes)
}

func TestConfigService_UpdateNaming(t *testing.T) {
	t.Parallel()

	body := sonarr.NamingConfig{ID: 1, RenameEpisodes: false}
	want := body

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/config/naming/1", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Config.UpdateNaming(t.Context(), 1, body)
	require.NoError(t, err)
	assert.False(t, got.RenameEpisodes)
}

func TestConfigService_NamingExamples(t *testing.T) {
	t.Parallel()

	cfg := sonarr.NamingConfig{
		ID:                     7,
		RenameEpisodes:         true,
		StandardEpisodeFormat:  "{Series Title} - S{season:00}E{episode:00}",
		SeriesFolderFormat:     "{Series Title}",
		MultiEpisodeStyle:      1,
		ColonReplacementFormat: 2,
	}
	want := sonarr.NamingExamples{SingleEpisodeExample: "Breaking Bad - S01E01.mkv"}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/config/naming/examples", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		q := r.URL.Query()
		assert.Equal(t, "true", q.Get("renameEpisodes"))
		assert.Equal(t, "{Series Title} - S{season:00}E{episode:00}", q.Get("standardEpisodeFormat"))
		assert.Equal(t, "{Series Title}", q.Get("seriesFolderFormat"))
		assert.Equal(t, "1", q.Get("multiEpisodeStyle"))
		assert.Equal(t, "2", q.Get("colonReplacementFormat"))
		assert.Equal(t, "7", q.Get("id"))
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Config.NamingExamples(t.Context(), cfg)
	require.NoError(t, err)
	assert.Equal(t, "Breaking Bad - S01E01.mkv", got.SingleEpisodeExample)
}

func TestConfigService_MediaManagement(t *testing.T) {
	t.Parallel()

	want := sonarr.MediaManagementConfig{ID: 1, CreateEmptySeriesFolders: true, DeleteEmptyFolders: false}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/config/mediamanagement", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Config.MediaManagement(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 1, got.ID)
	assert.True(t, got.CreateEmptySeriesFolders)
}

func TestConfigService_UpdateMediaManagement(t *testing.T) {
	t.Parallel()

	body := sonarr.MediaManagementConfig{ID: 1, DeleteEmptyFolders: true}
	want := body

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/config/mediamanagement/1", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Config.UpdateMediaManagement(t.Context(), 1, body)
	require.NoError(t, err)
	assert.True(t, got.DeleteEmptyFolders)
}

func TestConfigService_DownloadClientConfig(t *testing.T) {
	t.Parallel()

	want := sonarr.DownloadClientConfig{ID: 1, DownloadClientWorkingFolders: "_UNPACK_,_FAILED_"}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/config/downloadclient", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Config.DownloadClientConfig(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 1, got.ID)
	assert.Equal(t, "_UNPACK_,_FAILED_", got.DownloadClientWorkingFolders)
}

func TestConfigService_UpdateDownloadClientConfig(t *testing.T) {
	t.Parallel()

	body := sonarr.DownloadClientConfig{ID: 1, EnableCompletedDownloadHandling: true}
	want := body

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/config/downloadclient/1", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Config.UpdateDownloadClientConfig(t.Context(), 1, body)
	require.NoError(t, err)
	assert.True(t, got.EnableCompletedDownloadHandling)
}

func TestConfigService_ImportListConfig(t *testing.T) {
	t.Parallel()

	want := sonarr.ImportListConfig{ID: 1, ListSyncLevel: sonarr.ListSyncLevelKeepAndUnmonitor, ListSyncTag: 3}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/config/importlist", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Config.ImportListConfig(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 1, got.ID)
	assert.Equal(t, sonarr.ListSyncLevelKeepAndUnmonitor, got.ListSyncLevel)
}

func TestConfigService_UpdateImportListConfig(t *testing.T) {
	t.Parallel()

	body := sonarr.ImportListConfig{ID: 1, ListSyncLevel: sonarr.ListSyncLevelLogOnly}
	want := body

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/config/importlist/1", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Config.UpdateImportListConfig(t.Context(), 1, body)
	require.NoError(t, err)
	assert.Equal(t, sonarr.ListSyncLevelLogOnly, got.ListSyncLevel)
}

func TestConfigService_IndexerConfig(t *testing.T) {
	t.Parallel()

	want := sonarr.IndexerConfig{ID: 1, MinimumAge: 0, Retention: 0, MaximumSize: 0, RssSyncInterval: 60}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/config/indexer", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Config.IndexerConfig(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 1, got.ID)
	assert.Equal(t, 60, got.RssSyncInterval)
}

func TestConfigService_UpdateIndexerConfig(t *testing.T) {
	t.Parallel()

	body := sonarr.IndexerConfig{ID: 1, RssSyncInterval: 30}
	want := body

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/config/indexer/1", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Config.UpdateIndexerConfig(t.Context(), 1, body)
	require.NoError(t, err)
	assert.Equal(t, 30, got.RssSyncInterval)
}

func TestConfigService_Host_Error(t *testing.T) {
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
			mux.HandleFunc("GET /api/v3/config/host", func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, tt.statusCode, errorBody("some error"))
			})

			c := newTestClient(t, mux)
			_, err := c.Config.Host(t.Context())
			require.Error(t, err)

			var apiErr *sonarr.APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, tt.statusCode, apiErr.StatusCode)
		})
	}
}
