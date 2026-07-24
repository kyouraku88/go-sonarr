package sonarr_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/kyouraku88/go-sonarr/sonarr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestImportListExclusionService_List(t *testing.T) {
	t.Parallel()

	want := []sonarr.ImportListExclusion{
		{ID: 1, TvdbID: 111, Title: "Show A"},
		{ID: 2, TvdbID: 222, Title: "Show B"},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/importlistexclusion", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.ImportListExclusion.List(t.Context())
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, "Show A", got[0].Title)
}

func TestImportListExclusionService_Get(t *testing.T) {
	t.Parallel()

	want := sonarr.ImportListExclusion{ID: 3, TvdbID: 333, Title: "Show C"}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/importlistexclusion/3", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.ImportListExclusion.Get(t.Context(), 3)
	require.NoError(t, err)
	assert.Equal(t, 3, got.ID)
	assert.Equal(t, 333, got.TvdbID)
}

func TestImportListExclusionService_Create(t *testing.T) {
	t.Parallel()

	input := sonarr.ImportListExclusion{TvdbID: 444, Title: "Show D"}
	want := sonarr.ImportListExclusion{ID: 4, TvdbID: 444, Title: "Show D"}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v3/importlistexclusion", func(w http.ResponseWriter, r *http.Request) {
		var body sonarr.ImportListExclusion
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, 444, body.TvdbID)
		writeJSON(w, http.StatusCreated, want)
	})

	c := newTestClient(t, mux)
	got, err := c.ImportListExclusion.Create(t.Context(), input)
	require.NoError(t, err)
	assert.Equal(t, 4, got.ID)
}

func TestImportListExclusionService_Update(t *testing.T) {
	t.Parallel()

	input := sonarr.ImportListExclusion{ID: 5, TvdbID: 555, Title: "Show E Updated"}

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/importlistexclusion/5", func(w http.ResponseWriter, r *http.Request) {
		var body sonarr.ImportListExclusion
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, 5, body.ID)
		writeJSON(w, http.StatusOK, body)
	})

	c := newTestClient(t, mux)
	got, err := c.ImportListExclusion.Update(t.Context(), 5, input)
	require.NoError(t, err)
	assert.Equal(t, "Show E Updated", got.Title)
}

func TestImportListExclusionService_Delete(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /api/v3/importlistexclusion/7", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.ImportListExclusion.Delete(t.Context(), 7)
	require.NoError(t, err)
}

func TestImportListExclusionService_DeleteBulk(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /api/v3/importlistexclusion/bulk", func(w http.ResponseWriter, r *http.Request) {
		var body sonarr.ImportListExclusionBulkResource
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, []int{1, 2, 3}, body.IDs)
		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.ImportListExclusion.DeleteBulk(t.Context(), sonarr.ImportListExclusionBulkResource{IDs: []int{1, 2, 3}})
	require.NoError(t, err)
}

func TestImportListExclusionService_ListPaged(t *testing.T) {
	t.Parallel()

	want := sonarr.PagedResult[sonarr.ImportListExclusion]{
		Page: 1, PageSize: 10, TotalRecords: 1,
		Records: []sonarr.ImportListExclusion{{ID: 1, TvdbID: 111}},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/importlistexclusion/paged", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.ImportListExclusion.ListPaged(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 1, got.TotalRecords)
	require.Len(t, got.Records, 1)
	assert.Equal(t, 111, got.Records[0].TvdbID)
}

func TestImportListExclusionService_ListPaged_Options(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/importlistexclusion/paged", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		assert.Equal(t, "2", q.Get("page"))
		assert.Equal(t, "10", q.Get("pageSize"))
		assert.Equal(t, "tvdbId", q.Get("sortKey"))
		assert.Equal(t, "descending", q.Get("sortDirection"))
		writeJSON(w, http.StatusOK, sonarr.PagedResult[sonarr.ImportListExclusion]{})
	})

	c := newTestClient(t, mux)
	_, err := c.ImportListExclusion.ListPaged(t.Context(),
		sonarr.WithImportListExclusionPage(2),
		sonarr.WithImportListExclusionPageSize(10),
		sonarr.WithImportListExclusionSortKey("tvdbId"),
		sonarr.WithImportListExclusionSortDirection(sonarr.HistorySortDirectionDescending),
	)
	require.NoError(t, err)
}

func TestImportListExclusionService_ListPagedWithPagination(t *testing.T) {
	t.Parallel()

	pages := []sonarr.PagedResult[sonarr.ImportListExclusion]{
		{Page: 1, PageSize: 2, TotalRecords: 4, Records: []sonarr.ImportListExclusion{{ID: 1, TvdbID: 111}, {ID: 2, TvdbID: 222}}},
		{Page: 2, PageSize: 2, TotalRecords: 4, Records: []sonarr.ImportListExclusion{{ID: 3, TvdbID: 333}, {ID: 4, TvdbID: 444}}},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/importlistexclusion/paged", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("page") {
		case "", "1":
			writeJSON(w, http.StatusOK, pages[0])
		default:
			writeJSON(w, http.StatusOK, pages[1])
		}
	})

	c := newTestClient(t, mux)

	var total int

	for page, err := range c.ImportListExclusion.ListPagedWithPagination(t.Context(), sonarr.WithImportListExclusionPageSize(2)) {
		require.NoError(t, err)

		total += len(page.Records)
	}

	assert.Equal(t, 4, total)
}

func TestImportListExclusionService_Get_Error(t *testing.T) {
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
			mux.HandleFunc("GET /api/v3/importlistexclusion/1", func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, tt.statusCode, errorBody("some error"))
			})

			c := newTestClient(t, mux)
			_, err := c.ImportListExclusion.Get(t.Context(), 1)
			require.Error(t, err)

			var apiErr *sonarr.APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, tt.statusCode, apiErr.StatusCode)
		})
	}
}
