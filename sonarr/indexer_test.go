package sonarr_test //nolint:dupl // mirrors importlist_test.go: same provider-service test shape (list/get/crud/schema/test/action) applied to a distinct type

import (
	"net/http"
	"testing"

	"github.com/kyouraku88/go-sonarr/sonarr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const indexerNameNZBgeek = "NZBgeek"

func TestIndexerService_List(t *testing.T) {
	t.Parallel()

	want := []sonarr.Indexer{
		{ID: 1, Name: indexerNameNZBgeek, EnableRss: true, Protocol: sonarr.DownloadProtocolUsenet},
		{ID: 2, Name: "IPTorrents", EnableRss: false, Protocol: sonarr.DownloadProtocolTorrent},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/indexer", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Indexer.List(t.Context())
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, indexerNameNZBgeek, got[0].Name)
	assert.True(t, got[0].EnableRss)
}

func TestIndexerService_Get(t *testing.T) {
	t.Parallel()

	want := sonarr.Indexer{ID: 3, Name: "Torznab", Protocol: sonarr.DownloadProtocolTorrent}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/indexer/3", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Indexer.Get(t.Context(), 3)
	require.NoError(t, err)
	assert.Equal(t, 3, got.ID)
	assert.Equal(t, sonarr.DownloadProtocolTorrent, got.Protocol)
}

func TestIndexerService_Schema(t *testing.T) {
	t.Parallel()

	want := []sonarr.Indexer{{Name: "Newznab"}}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/indexer/schema", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Indexer.Schema(t.Context())
	require.NoError(t, err)
	require.Len(t, got, 1)
}

func TestIndexerService_Create(t *testing.T) {
	t.Parallel()

	body := sonarr.Indexer{Name: "New Indexer", Priority: 25}
	want := sonarr.Indexer{ID: 4, Name: "New Indexer", Priority: 25}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v3/indexer", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusCreated, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Indexer.Create(t.Context(), body)
	require.NoError(t, err)
	assert.Equal(t, 4, got.ID)
}

func TestIndexerService_Update(t *testing.T) {
	t.Parallel()

	body := sonarr.Indexer{ID: 4, Name: "Updated Indexer", EnableRss: false}
	want := body

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/indexer/4", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Indexer.Update(t.Context(), 4, body)
	require.NoError(t, err)
	assert.Equal(t, 4, got.ID)
	assert.False(t, got.EnableRss)
}

func TestIndexerService_Update_ForceSave(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/indexer/7", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "true", r.URL.Query().Get("forceSave"))
		writeJSON(w, http.StatusOK, sonarr.Indexer{ID: 7})
	})

	c := newTestClient(t, mux)
	_, err := c.Indexer.Update(t.Context(), 7, sonarr.Indexer{ID: 7}, sonarr.WithIndexerForceSave(true))
	require.NoError(t, err)
}

func TestIndexerService_Delete(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /api/v3/indexer/5", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.Indexer.Delete(t.Context(), 5)
	require.NoError(t, err)
}

func TestIndexerService_Test(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v3/indexer/test", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.Indexer.Test(t.Context(), sonarr.Indexer{Name: indexerNameNZBgeek})
	require.NoError(t, err)
}

func TestIndexerService_TestAll(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v3/indexer/testall", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.Indexer.TestAll(t.Context())
	require.NoError(t, err)
}

func TestIndexerService_Action(t *testing.T) {
	t.Parallel()

	want := sonarr.Indexer{Name: indexerNameNZBgeek}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v3/indexer/action/getCategories", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Indexer.Action(t.Context(), "getCategories", sonarr.Indexer{Name: indexerNameNZBgeek})
	require.NoError(t, err)
	assert.Equal(t, indexerNameNZBgeek, got.Name)
}

func TestIndexerService_Edit(t *testing.T) {
	t.Parallel()

	body := sonarr.IndexerEdit{IDs: []int{1, 2}, EnableRss: new(true)}
	want := sonarr.Indexer{ID: 1, EnableRss: true}

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/indexer/bulk", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Indexer.Edit(t.Context(), body)
	require.NoError(t, err)
	assert.True(t, got.EnableRss)
}

func TestIndexerService_DeleteBulk(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /api/v3/indexer/bulk", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.Indexer.DeleteBulk(t.Context(), sonarr.IndexerEdit{IDs: []int{1, 2}})
	require.NoError(t, err)
}

func TestIndexerService_Get_Error(t *testing.T) {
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
			mux.HandleFunc("GET /api/v3/indexer/1", func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, tt.statusCode, errorBody("some error"))
			})

			c := newTestClient(t, mux)
			_, err := c.Indexer.Get(t.Context(), 1)
			require.Error(t, err)

			var apiErr *sonarr.APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, tt.wantCode, apiErr.StatusCode)
		})
	}
}
