package sonarr_test

import (
	"net/http"
	"sync/atomic"
	"testing"

	"github.com/kyouraku88/go-sonarr/sonarr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLogService_List(t *testing.T) {
	t.Parallel()

	want := sonarr.PagedResult[sonarr.LogRecord]{
		Page: 1, PageSize: 10, TotalRecords: 2,
		Records: []sonarr.LogRecord{
			{ID: 1, Level: "info", Message: "Task completed"},
			{ID: 2, Level: "warn", Message: "Disk low"},
		},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/log", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Log.List(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 2, got.TotalRecords)
	require.Len(t, got.Records, 2)
	assert.Equal(t, "info", got.Records[0].Level)
}

func TestLogService_List_Options(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/log", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		assert.Equal(t, "1", q.Get("page"))
		assert.Equal(t, "50", q.Get("pageSize"))
		assert.Equal(t, "time", q.Get("sortKey"))
		assert.Equal(t, "descending", q.Get("sortDirection"))
		assert.Equal(t, "error", q.Get("level"))
		writeJSON(w, http.StatusOK, sonarr.PagedResult[sonarr.LogRecord]{})
	})

	c := newTestClient(t, mux)
	_, err := c.Log.List(t.Context(),
		sonarr.WithLogPage(1),
		sonarr.WithLogPageSize(50),
		sonarr.WithLogSortKey("time"),
		sonarr.WithLogSortDirection("descending"),
		sonarr.WithLogLevel("error"),
	)
	require.NoError(t, err)
}

func TestLogService_ListWithPagination_MultiPage(t *testing.T) { //nolint:dupl // same pagination-walk shape as sibling PagedResult services; distinct record type/endpoint per test
	t.Parallel()

	pages := []sonarr.PagedResult[sonarr.LogRecord]{
		{Page: 1, PageSize: 2, TotalRecords: 5, Records: []sonarr.LogRecord{{ID: 1}, {ID: 2}}},
		{Page: 2, PageSize: 2, TotalRecords: 5, Records: []sonarr.LogRecord{{ID: 3}, {ID: 4}}},
		{Page: 3, PageSize: 2, TotalRecords: 5, Records: []sonarr.LogRecord{{ID: 5}}},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/log", func(w http.ResponseWriter, r *http.Request) {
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

	for page, err := range c.Log.ListWithPagination(t.Context(), sonarr.WithLogPageSize(2)) {
		require.NoError(t, err)

		for _, r := range page.Records {
			allIDs = append(allIDs, r.ID)
		}
	}

	assert.Equal(t, []int{1, 2, 3, 4, 5}, allIDs)
}

func TestLogService_ListWithPagination_ErrorOnPage(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/log", func(w http.ResponseWriter, _ *http.Request) {
		n := calls.Add(1)
		if n == 1 {
			writeJSON(w, http.StatusOK, sonarr.PagedResult[sonarr.LogRecord]{
				Page: 1, PageSize: 2, TotalRecords: 4,
				Records: []sonarr.LogRecord{{ID: 1}, {ID: 2}},
			})
		} else {
			writeJSON(w, http.StatusInternalServerError, errorBody("db error"))
		}
	})

	c := newTestClient(t, mux)

	var gotErr error

	for _, err := range c.Log.ListWithPagination(t.Context(), sonarr.WithLogPageSize(2)) {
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

func TestLogService_ListWithPagination_EarlyStop(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/log", func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		writeJSON(w, http.StatusOK, sonarr.PagedResult[sonarr.LogRecord]{
			Page: 1, PageSize: 2, TotalRecords: 100,
			Records: []sonarr.LogRecord{{ID: 1}, {ID: 2}},
		})
	})

	c := newTestClient(t, mux)

	for _, err := range c.Log.ListWithPagination(t.Context(), sonarr.WithLogPageSize(2)) {
		require.NoError(t, err)

		break // stop after first page
	}

	// should only have called the server once
	assert.Equal(t, int32(1), calls.Load())
}

func TestLogService_ListFiles(t *testing.T) {
	t.Parallel()

	want := []sonarr.LogFile{
		{ID: 1, Filename: "sonarr.txt"},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/log/file", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Log.ListFiles(t.Context())
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "sonarr.txt", got[0].Filename)
}

func TestLogService_GetFile(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/log/file/sonarr.txt", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("log content here"))
	})

	c := newTestClient(t, mux)
	got, err := c.Log.GetFile(t.Context(), "sonarr.txt")
	require.NoError(t, err)
	assert.Equal(t, "log content here", got)
}

func TestLogService_ListUpdateFiles(t *testing.T) {
	t.Parallel()

	want := []sonarr.LogFile{
		{ID: 1, Filename: "update.txt"},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/log/file/update", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Log.ListUpdateFiles(t.Context())
	require.NoError(t, err)
	require.Len(t, got, 1)
}

func TestLogService_GetUpdateFile(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/log/file/update/update.txt", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("update log content"))
	})

	c := newTestClient(t, mux)
	got, err := c.Log.GetUpdateFile(t.Context(), "update.txt")
	require.NoError(t, err)
	assert.Equal(t, "update log content", got)
}

func TestLogService_List_Error(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		statusCode int
	}{
		{tcBadRequest, http.StatusBadRequest},
		{tcServerError, http.StatusInternalServerError},
		{tcUnauthorized, http.StatusUnauthorized},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mux := http.NewServeMux()
			mux.HandleFunc("GET /api/v3/log", func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, tt.statusCode, errorBody("some error"))
			})

			c := newTestClient(t, mux)
			_, err := c.Log.List(t.Context())
			require.Error(t, err)

			var apiErr *sonarr.APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, tt.statusCode, apiErr.StatusCode)
		})
	}
}
