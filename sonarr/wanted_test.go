package sonarr_test

import (
	"net/http"
	"testing"

	"github.com/kyouraku88/go-sonarr/sonarr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWantedService_Cutoff(t *testing.T) {
	t.Parallel()

	want := sonarr.PagedResult[sonarr.Episode]{
		Page: 1, PageSize: 10, TotalRecords: 2,
		Records: []sonarr.Episode{
			{ID: 1, SeriesID: 100, Title: "Pilot"},
			{ID: 2, SeriesID: 100, Title: "Second Episode"},
		},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/wanted/cutoff", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Wanted.Cutoff(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 2, got.TotalRecords)
	require.Len(t, got.Records, 2)
	assert.Equal(t, "Pilot", got.Records[0].Title)
}

func TestWantedService_Cutoff_Options(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/wanted/cutoff", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		assert.Equal(t, "2", q.Get("page"))
		assert.Equal(t, "20", q.Get("pageSize"))
		assert.Equal(t, "title", q.Get("sortKey"))
		assert.Equal(t, "descending", q.Get("sortDirection"))
		assert.Equal(t, "true", q.Get("includeSeries"))
		assert.Equal(t, "true", q.Get("includeEpisodeFile"))
		assert.Equal(t, "true", q.Get("includeImages"))
		assert.Equal(t, "true", q.Get("monitored"))
		writeJSON(w, http.StatusOK, sonarr.PagedResult[sonarr.Episode]{})
	})

	c := newTestClient(t, mux)
	_, err := c.Wanted.Cutoff(t.Context(),
		sonarr.WithWantedPage(2),
		sonarr.WithWantedPageSize(20),
		sonarr.WithWantedSortKey("title"),
		sonarr.WithWantedSortDirection(sonarr.SortDirectionDescending),
		sonarr.WithWantedIncludeSeries(true),
		sonarr.WithWantedIncludeEpisodeFile(true),
		sonarr.WithWantedIncludeImages(true),
		sonarr.WithWantedMonitored(true),
	)
	require.NoError(t, err)
}

func TestWantedService_CutoffWithPagination_MultiPage(t *testing.T) { //nolint:dupl // same pagination-walk shape as sibling PagedResult services; distinct record type/endpoint per test
	t.Parallel()

	pages := []sonarr.PagedResult[sonarr.Episode]{
		{Page: 1, PageSize: 2, TotalRecords: 5, Records: []sonarr.Episode{{ID: 1}, {ID: 2}}},
		{Page: 2, PageSize: 2, TotalRecords: 5, Records: []sonarr.Episode{{ID: 3}, {ID: 4}}},
		{Page: 3, PageSize: 2, TotalRecords: 5, Records: []sonarr.Episode{{ID: 5}}},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/wanted/cutoff", func(w http.ResponseWriter, r *http.Request) {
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

	for page, err := range c.Wanted.CutoffWithPagination(t.Context(), sonarr.WithWantedPageSize(2)) {
		require.NoError(t, err)

		for _, e := range page.Records {
			allIDs = append(allIDs, e.ID)
		}
	}

	assert.Equal(t, []int{1, 2, 3, 4, 5}, allIDs)
}

func TestWantedService_GetCutoff(t *testing.T) {
	t.Parallel()

	want := sonarr.Episode{ID: 7, SeriesID: 100, Title: "Cutoff Episode"}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/wanted/cutoff/7", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Wanted.GetCutoff(t.Context(), 7)
	require.NoError(t, err)
	assert.Equal(t, 7, got.ID)
	assert.Equal(t, "Cutoff Episode", got.Title)
}

func TestWantedService_Missing(t *testing.T) {
	t.Parallel()

	want := sonarr.PagedResult[sonarr.Episode]{
		Page: 1, PageSize: 10, TotalRecords: 1,
		Records: []sonarr.Episode{
			{ID: 3, SeriesID: 200, Title: "Missing Episode"},
		},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/wanted/missing", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Wanted.Missing(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 1, got.TotalRecords)
	require.Len(t, got.Records, 1)
	assert.Equal(t, "Missing Episode", got.Records[0].Title)
}

func TestWantedService_Missing_Options(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/wanted/missing", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		assert.Equal(t, "3", q.Get("page"))
		assert.Equal(t, "15", q.Get("pageSize"))
		assert.Equal(t, "airDateUtc", q.Get("sortKey"))
		assert.Equal(t, "ascending", q.Get("sortDirection"))
		assert.Equal(t, "true", q.Get("includeSeries"))
		assert.Equal(t, "true", q.Get("includeImages"))
		assert.Equal(t, "false", q.Get("monitored"))
		writeJSON(w, http.StatusOK, sonarr.PagedResult[sonarr.Episode]{})
	})

	c := newTestClient(t, mux)
	_, err := c.Wanted.Missing(t.Context(),
		sonarr.WithWantedPage(3),
		sonarr.WithWantedPageSize(15),
		sonarr.WithWantedSortKey("airDateUtc"),
		sonarr.WithWantedSortDirection(sonarr.SortDirectionAscending),
		sonarr.WithWantedIncludeSeries(true),
		sonarr.WithWantedIncludeImages(true),
		sonarr.WithWantedMonitored(false),
	)
	require.NoError(t, err)
}

func TestWantedService_MissingWithPagination_MultiPage(t *testing.T) {
	t.Parallel()

	pages := []sonarr.PagedResult[sonarr.Episode]{
		{Page: 1, PageSize: 2, TotalRecords: 3, Records: []sonarr.Episode{{ID: 3}, {ID: 4}}},
		{Page: 2, PageSize: 2, TotalRecords: 3, Records: []sonarr.Episode{{ID: 5}}},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/wanted/missing", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("page") {
		case "", "1":
			writeJSON(w, http.StatusOK, pages[0])
		default:
			writeJSON(w, http.StatusOK, pages[1])
		}
	})

	c := newTestClient(t, mux)

	var allIDs []int

	for page, err := range c.Wanted.MissingWithPagination(t.Context(), sonarr.WithWantedPageSize(2)) {
		require.NoError(t, err)

		for _, e := range page.Records {
			allIDs = append(allIDs, e.ID)
		}
	}

	assert.Equal(t, []int{3, 4, 5}, allIDs)
}

func TestWantedService_GetMissing(t *testing.T) {
	t.Parallel()

	want := sonarr.Episode{ID: 9, SeriesID: 200, Title: "Missing By ID"}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/wanted/missing/9", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Wanted.GetMissing(t.Context(), 9)
	require.NoError(t, err)
	assert.Equal(t, 9, got.ID)
	assert.Equal(t, "Missing By ID", got.Title)
}

func TestWantedService_Cutoff_Error(t *testing.T) {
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
			mux.HandleFunc("GET /api/v3/wanted/cutoff", func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, tt.statusCode, errorBody("some error"))
			})

			c := newTestClient(t, mux)
			_, err := c.Wanted.Cutoff(t.Context())
			require.Error(t, err)

			var apiErr *sonarr.APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, tt.statusCode, apiErr.StatusCode)
		})
	}
}
