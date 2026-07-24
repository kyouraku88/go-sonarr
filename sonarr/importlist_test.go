package sonarr_test //nolint:dupl // mirrors indexer_test.go: same provider-service test shape (list/get/crud/schema/test/action) applied to a distinct type

import (
	"net/http"
	"testing"

	"github.com/kyouraku88/go-sonarr/sonarr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const importListNameTraktWatchlist = "Trakt Watchlist"

func TestImportListService_List(t *testing.T) {
	t.Parallel()

	want := []sonarr.ImportList{
		{ID: 1, Name: importListNameTraktWatchlist, EnableAutomaticAdd: true, ListType: sonarr.ImportListTypeTrakt},
		{ID: 2, Name: "Plex Watchlist", EnableAutomaticAdd: false, ListType: sonarr.ImportListTypePlex},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/importlist", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.ImportList.List(t.Context())
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, importListNameTraktWatchlist, got[0].Name)
	assert.True(t, got[0].EnableAutomaticAdd)
}

func TestImportListService_Get(t *testing.T) {
	t.Parallel()

	want := sonarr.ImportList{ID: 3, Name: "Simkl", ListType: sonarr.ImportListTypeSimkl}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/importlist/3", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.ImportList.Get(t.Context(), 3)
	require.NoError(t, err)
	assert.Equal(t, 3, got.ID)
	assert.Equal(t, sonarr.ImportListTypeSimkl, got.ListType)
}

func TestImportListService_Schema(t *testing.T) {
	t.Parallel()

	want := []sonarr.ImportList{{Name: "Trakt List"}}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/importlist/schema", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.ImportList.Schema(t.Context())
	require.NoError(t, err)
	require.Len(t, got, 1)
}

func TestImportListService_Create(t *testing.T) {
	t.Parallel()

	body := sonarr.ImportList{Name: "New List", QualityProfileID: 1}
	want := sonarr.ImportList{ID: 4, Name: "New List", QualityProfileID: 1}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v3/importlist", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusCreated, want)
	})

	c := newTestClient(t, mux)
	got, err := c.ImportList.Create(t.Context(), body)
	require.NoError(t, err)
	assert.Equal(t, 4, got.ID)
}

func TestImportListService_Update(t *testing.T) {
	t.Parallel()

	body := sonarr.ImportList{ID: 4, Name: "Updated List", EnableAutomaticAdd: false}
	want := body

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/importlist/4", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.ImportList.Update(t.Context(), 4, body)
	require.NoError(t, err)
	assert.Equal(t, 4, got.ID)
	assert.False(t, got.EnableAutomaticAdd)
}

func TestImportListService_Update_ForceSave(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/importlist/7", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "true", r.URL.Query().Get("forceSave"))
		writeJSON(w, http.StatusOK, sonarr.ImportList{ID: 7})
	})

	c := newTestClient(t, mux)
	_, err := c.ImportList.Update(t.Context(), 7, sonarr.ImportList{ID: 7}, sonarr.WithImportListForceSave(true))
	require.NoError(t, err)
}

func TestImportListService_Delete(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /api/v3/importlist/5", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.ImportList.Delete(t.Context(), 5)
	require.NoError(t, err)
}

func TestImportListService_Test(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v3/importlist/test", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.ImportList.Test(t.Context(), sonarr.ImportList{Name: importListNameTraktWatchlist})
	require.NoError(t, err)
}

func TestImportListService_TestAll(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v3/importlist/testall", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.ImportList.TestAll(t.Context())
	require.NoError(t, err)
}

func TestImportListService_Action(t *testing.T) {
	t.Parallel()

	want := sonarr.ImportList{Name: importListNameTraktWatchlist}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v3/importlist/action/getUserLists", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.ImportList.Action(t.Context(), "getUserLists", sonarr.ImportList{Name: importListNameTraktWatchlist})
	require.NoError(t, err)
	assert.Equal(t, importListNameTraktWatchlist, got.Name)
}

func TestImportListService_Edit(t *testing.T) {
	t.Parallel()

	body := sonarr.ImportListEdit{IDs: []int{1, 2}, EnableAutomaticAdd: new(true)}
	want := sonarr.ImportList{ID: 1, EnableAutomaticAdd: true}

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/importlist/bulk", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.ImportList.Edit(t.Context(), body)
	require.NoError(t, err)
	assert.True(t, got.EnableAutomaticAdd)
}

func TestImportListService_DeleteBulk(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /api/v3/importlist/bulk", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.ImportList.DeleteBulk(t.Context(), sonarr.ImportListEdit{IDs: []int{1, 2}})
	require.NoError(t, err)
}

func TestImportListService_Get_Error(t *testing.T) {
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
			mux.HandleFunc("GET /api/v3/importlist/1", func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, tt.statusCode, errorBody("some error"))
			})

			c := newTestClient(t, mux)
			_, err := c.ImportList.Get(t.Context(), 1)
			require.Error(t, err)

			var apiErr *sonarr.APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, tt.wantCode, apiErr.StatusCode)
		})
	}
}
