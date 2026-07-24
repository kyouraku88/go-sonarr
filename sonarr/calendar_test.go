package sonarr_test

import (
	"net/http"
	"testing"

	"github.com/kyouraku88/go-sonarr/sonarr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCalendarService_List(t *testing.T) {
	t.Parallel()

	want := []sonarr.Episode{{ID: 1, SeriesID: 10}, {ID: 2, SeriesID: 11}}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/calendar", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Calendar.List(t.Context())
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, 1, got[0].ID)
	assert.Equal(t, 11, got[1].SeriesID)
}

func TestCalendarService_List_Options(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/calendar", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		assert.Equal(t, "2026-07-01T00:00:00Z", q.Get("start"))
		assert.Equal(t, "2026-07-31T00:00:00Z", q.Get("end"))
		assert.Equal(t, "true", q.Get("unmonitored"))
		assert.Equal(t, "true", q.Get("includeSeries"))
		assert.Equal(t, "true", q.Get("includeEpisodeFile"))
		assert.Equal(t, "true", q.Get("includeEpisodeImages"))
		assert.Equal(t, "1,2,3", q.Get("tags"))
		writeJSON(w, http.StatusOK, []sonarr.Episode{})
	})

	c := newTestClient(t, mux)
	_, err := c.Calendar.List(t.Context(),
		sonarr.WithCalendarStart("2026-07-01T00:00:00Z"),
		sonarr.WithCalendarEnd("2026-07-31T00:00:00Z"),
		sonarr.WithCalendarUnmonitored(true),
		sonarr.WithCalendarIncludeSeries(true),
		sonarr.WithCalendarIncludeEpisodeFile(true),
		sonarr.WithCalendarIncludeEpisodeImages(true),
		sonarr.WithCalendarTags("1,2,3"),
	)
	require.NoError(t, err)
}

func TestCalendarService_Get(t *testing.T) {
	t.Parallel()

	want := sonarr.Episode{ID: 42, SeriesID: 7, Title: "Pilot"}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/calendar/42", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Calendar.Get(t.Context(), 42)
	require.NoError(t, err)
	assert.Equal(t, 42, got.ID)
	assert.Equal(t, "Pilot", got.Title)
}

func TestCalendarService_Get_Error(t *testing.T) {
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
			mux.HandleFunc("GET /api/v3/calendar/1", func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, tt.statusCode, errorBody("some error"))
			})

			c := newTestClient(t, mux)
			_, err := c.Calendar.Get(t.Context(), 1)
			require.Error(t, err)

			var apiErr *sonarr.APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, tt.statusCode, apiErr.StatusCode)
		})
	}
}
