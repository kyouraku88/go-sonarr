package sonarr_test

import (
	"encoding/json"
	"net/http"
	"sync/atomic"
	"testing"

	"github.com/kyouraku88/go-sonarr/sonarr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBlocklistService_List(t *testing.T) {
	t.Parallel()

	want := sonarr.PagedResult[sonarr.BlocklistRecord]{
		Page:         1,
		PageSize:     10,
		TotalRecords: 2,
		Records:      []sonarr.BlocklistRecord{{ID: 1}, {ID: 2}},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/blocklist", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Blocklist.List(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 2, got.TotalRecords)
	require.Len(t, got.Records, 2)
	assert.Equal(t, 1, got.Records[0].ID)
}

func TestBlocklistService_List_Options(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/blocklist", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		assert.Equal(t, "2", q.Get("page"))
		assert.Equal(t, "50", q.Get("pageSize"))
		assert.Equal(t, "date", q.Get("sortKey"))
		assert.Equal(t, "descending", q.Get("sortDirection"))
		assert.Equal(t, []string{"10", "11"}, q["seriesIds"])
		assert.Equal(t, []string{"usenet", "torrent"}, q["protocols"])
		writeJSON(w, http.StatusOK, sonarr.PagedResult[sonarr.BlocklistRecord]{})
	})

	c := newTestClient(t, mux)
	_, err := c.Blocklist.List(t.Context(),
		sonarr.WithBlocklistPage(2),
		sonarr.WithBlocklistPageSize(50),
		sonarr.WithBlocklistSortKey("date"),
		sonarr.WithBlocklistSortDirection(sonarr.SortDirectionDescending),
		sonarr.WithBlocklistSeriesIDs(10, 11),
		sonarr.WithBlocklistProtocols(sonarr.DownloadProtocolUsenet, sonarr.DownloadProtocolTorrent),
	)
	require.NoError(t, err)
}

func TestBlocklistService_ListWithPagination_MultiPage(t *testing.T) { //nolint:dupl // same pagination-walk shape as sibling PagedResult services; distinct record type/endpoint per test
	t.Parallel()

	pages := []sonarr.PagedResult[sonarr.BlocklistRecord]{
		{Page: 1, PageSize: 2, TotalRecords: 5, Records: []sonarr.BlocklistRecord{{ID: 1}, {ID: 2}}},
		{Page: 2, PageSize: 2, TotalRecords: 5, Records: []sonarr.BlocklistRecord{{ID: 3}, {ID: 4}}},
		{Page: 3, PageSize: 2, TotalRecords: 5, Records: []sonarr.BlocklistRecord{{ID: 5}}},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/blocklist", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("page") {
		case "", "1":
			writeJSON(w, http.StatusOK, pages[0])
		case "2":
			writeJSON(w, http.StatusOK, pages[1])
		case "3":
			writeJSON(w, http.StatusOK, pages[2])
		}
	})

	c := newTestClient(t, mux)

	var allIDs []int

	for page, err := range c.Blocklist.ListWithPagination(t.Context(), sonarr.WithBlocklistPageSize(2)) {
		require.NoError(t, err)

		for _, r := range page.Records {
			allIDs = append(allIDs, r.ID)
		}
	}

	assert.Equal(t, []int{1, 2, 3, 4, 5}, allIDs)
}

func TestBlocklistService_ListWithPagination_ErrorOnPage(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/blocklist", func(w http.ResponseWriter, _ *http.Request) {
		n := calls.Add(1)
		if n == 1 {
			writeJSON(w, http.StatusOK, sonarr.PagedResult[sonarr.BlocklistRecord]{
				Page: 1, PageSize: 2, TotalRecords: 4,
				Records: []sonarr.BlocklistRecord{{ID: 1}, {ID: 2}},
			})
		} else {
			writeJSON(w, http.StatusInternalServerError, errorBody("db error"))
		}
	})

	c := newTestClient(t, mux)

	var gotErr error

	for _, err := range c.Blocklist.ListWithPagination(t.Context(), sonarr.WithBlocklistPageSize(2)) {
		if err != nil {
			gotErr = err
			break
		}
	}

	require.Error(t, gotErr)

	var apiErr *sonarr.APIError
	require.ErrorAs(t, gotErr, &apiErr)
	assert.Equal(t, http.StatusInternalServerError, apiErr.StatusCode)
}

func TestBlocklistService_ListWithPagination_EarlyStop(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/blocklist", func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		writeJSON(w, http.StatusOK, sonarr.PagedResult[sonarr.BlocklistRecord]{
			Page: 1, PageSize: 2, TotalRecords: 100,
			Records: []sonarr.BlocklistRecord{{ID: 1}, {ID: 2}},
		})
	})

	c := newTestClient(t, mux)

	for _, err := range c.Blocklist.ListWithPagination(t.Context(), sonarr.WithBlocklistPageSize(2)) {
		require.NoError(t, err)

		break // stop after first page
	}

	// should only have called the server once
	assert.Equal(t, int32(1), calls.Load())
}

func TestBlocklistService_Delete(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /api/v3/blocklist/9", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.Blocklist.Delete(t.Context(), 9)
	require.NoError(t, err)
}

func TestBlocklistService_DeleteBulk(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /api/v3/blocklist/bulk", func(w http.ResponseWriter, r *http.Request) {
		var body sonarr.BlocklistBulkDelete
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, []int{4, 5, 6}, body.IDs)
		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.Blocklist.DeleteBulk(t.Context(), sonarr.BlocklistBulkDelete{IDs: []int{4, 5, 6}})
	require.NoError(t, err)
}

func TestBlocklistService_List_Error(t *testing.T) {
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
			mux.HandleFunc("GET /api/v3/blocklist", func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, tt.statusCode, errorBody("some error"))
			})

			c := newTestClient(t, mux)
			_, err := c.Blocklist.List(t.Context())
			require.Error(t, err)

			var apiErr *sonarr.APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, tt.statusCode, apiErr.StatusCode)
		})
	}
}
