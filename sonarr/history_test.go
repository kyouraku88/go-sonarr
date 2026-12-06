package sonarr_test

import (
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kyouraku88/go-sonarr/sonarr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHistoryService_List(t *testing.T) {
	t.Parallel()

	want := sonarr.PagedResult[sonarr.HistoryRecord]{
		Page:         1,
		PageSize:     10,
		TotalRecords: 1,
		Records: []sonarr.HistoryRecord{
			{ID: 1, SeriesID: 42, EpisodeID: 100, EventType: sonarr.HistoryEventTypeGrabbed},
		},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/history", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.History.List(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 1, got.TotalRecords)
	require.Len(t, got.Records, 1)
	assert.Equal(t, sonarr.HistoryEventTypeGrabbed, got.Records[0].EventType)
	assert.Equal(t, 42, got.Records[0].SeriesID)
	assert.Equal(t, 100, got.Records[0].EpisodeID)
}

func TestHistoryService_List_Options(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/history", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		assert.Equal(t, "3", q.Get("page"))
		assert.Equal(t, "25", q.Get("pageSize"))
		assert.Equal(t, "date", q.Get("sortKey"))
		assert.Equal(t, "ascending", q.Get("sortDirection"))
		assert.Equal(t, "true", q.Get("includeSeries"))
		assert.Equal(t, "true", q.Get("includeEpisode"))
		assert.Equal(t, []string{"1", "3"}, q["eventType"])
		assert.Equal(t, "55", q.Get("episodeId"))
		assert.Equal(t, "abc123", q.Get("downloadId"))
		assert.Equal(t, []string{"10", "20"}, q["seriesIds"])
		assert.Equal(t, []string{"1", "2"}, q["languages"])
		assert.Equal(t, []string{"4", "5"}, q["quality"])
		writeJSON(w, http.StatusOK, sonarr.PagedResult[sonarr.HistoryRecord]{})
	})

	c := newTestClient(t, mux)
	_, err := c.History.List(t.Context(),
		sonarr.WithHistoryPage(3),
		sonarr.WithHistoryPageSize(25),
		sonarr.WithHistorySortKey("date"),
		sonarr.WithHistorySortDirection(sonarr.HistorySortDirectionAscending),
		sonarr.WithHistoryIncludeSeries(true),
		sonarr.WithHistoryIncludeEpisode(true),
		sonarr.WithHistoryEventTypeIDs(1, 3),
		sonarr.WithHistoryEpisodeID(55),
		sonarr.WithHistoryDownloadID("abc123"),
		sonarr.WithHistorySeriesIDs(10, 20),
		sonarr.WithHistoryLanguageIDs(1, 2),
		sonarr.WithHistoryQualityIDs(4, 5),
	)
	require.NoError(t, err)
}

func TestHistoryService_ListWithPagination_MultiPage(t *testing.T) { //nolint:dupl // same pagination-walk shape as sibling PagedResult services; distinct record type/endpoint per test
	t.Parallel()

	pages := []sonarr.PagedResult[sonarr.HistoryRecord]{
		{Page: 1, PageSize: 2, TotalRecords: 5, Records: []sonarr.HistoryRecord{{ID: 1}, {ID: 2}}},
		{Page: 2, PageSize: 2, TotalRecords: 5, Records: []sonarr.HistoryRecord{{ID: 3}, {ID: 4}}},
		{Page: 3, PageSize: 2, TotalRecords: 5, Records: []sonarr.HistoryRecord{{ID: 5}}},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/history", func(w http.ResponseWriter, r *http.Request) {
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

	for page, err := range c.History.ListWithPagination(t.Context(), sonarr.WithHistoryPageSize(2)) {
		require.NoError(t, err)

		for _, r := range page.Records {
			allIDs = append(allIDs, r.ID)
		}
	}

	assert.Equal(t, []int{1, 2, 3, 4, 5}, allIDs)
}

func TestHistoryService_ListWithPagination_ErrorOnPage(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/history", func(w http.ResponseWriter, _ *http.Request) {
		n := calls.Add(1)
		if n == 1 {
			writeJSON(w, http.StatusOK, sonarr.PagedResult[sonarr.HistoryRecord]{
				Page: 1, PageSize: 2, TotalRecords: 4,
				Records: []sonarr.HistoryRecord{{ID: 1}, {ID: 2}},
			})
		} else {
			writeJSON(w, http.StatusInternalServerError, errorBody("db error"))
		}
	})

	c := newTestClient(t, mux)

	var gotErr error

	for _, err := range c.History.ListWithPagination(t.Context(), sonarr.WithHistoryPageSize(2)) {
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

func TestHistoryService_ListWithPagination_EarlyStop(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/history", func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		writeJSON(w, http.StatusOK, sonarr.PagedResult[sonarr.HistoryRecord]{
			Page: 1, PageSize: 2, TotalRecords: 100,
			Records: []sonarr.HistoryRecord{{ID: 1}, {ID: 2}},
		})
	})

	c := newTestClient(t, mux)

	for _, err := range c.History.ListWithPagination(t.Context(), sonarr.WithHistoryPageSize(2)) {
		require.NoError(t, err)

		break // stop after first page
	}

	// should only have called the server once
	assert.Equal(t, int32(1), calls.Load())
}

func TestHistoryService_Since(t *testing.T) {
	t.Parallel()

	since := time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/history/since", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		assert.Equal(t, "2024-06-01T00:00:00Z", r.URL.Query().Get("date"))
		assert.Equal(t, string(sonarr.HistoryEventTypeGrabbed), r.URL.Query().Get("eventType"))
		assert.Equal(t, "true", r.URL.Query().Get("includeSeries"))
		writeJSON(w, http.StatusOK, []sonarr.HistoryRecord{{ID: 3}})
	})

	c := newTestClient(t, mux)
	got, err := c.History.Since(t.Context(), since,
		sonarr.WithSinceHistoryEventType(sonarr.HistoryEventTypeGrabbed),
		sonarr.WithSinceHistoryIncludeSeries(true),
	)
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, 3, got[0].ID)
}

func TestHistoryService_ListBySeries(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/history/series", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		q := r.URL.Query()
		assert.Equal(t, "42", q.Get("seriesId"))
		assert.Equal(t, "1", q.Get("seasonNumber"))
		assert.Equal(t, string(sonarr.HistoryEventTypeDownloadFolderImported), q.Get("eventType"))
		assert.Equal(t, "true", q.Get("includeEpisode"))
		writeJSON(w, http.StatusOK, []sonarr.HistoryRecord{{ID: 9, SeriesID: 42}})
	})

	c := newTestClient(t, mux)
	got, err := c.History.ListBySeries(t.Context(),
		sonarr.WithListBySeriesSeriesID(42),
		sonarr.WithListBySeriesSeasonNumber(1),
		sonarr.WithListBySeriesEventType(sonarr.HistoryEventTypeDownloadFolderImported),
		sonarr.WithListBySeriesIncludeEpisode(true),
	)
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, 9, got[0].ID)
	assert.Equal(t, 42, got[0].SeriesID)
}

func TestHistoryService_Failed(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v3/history/failed/12", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.History.Failed(t.Context(), 12)
	require.NoError(t, err)
}

func TestHistoryService_List_Error(t *testing.T) {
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
			mux.HandleFunc("GET /api/v3/history", func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, tt.statusCode, errorBody("some error"))
			})

			c := newTestClient(t, mux)
			_, err := c.History.List(t.Context())
			require.Error(t, err)

			var apiErr *sonarr.APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, tt.statusCode, apiErr.StatusCode)
		})
	}
}
