package sonarr_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/kyouraku88/go-sonarr/sonarr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const commandNameSeriesSearch = "SeriesSearch"

func TestCommandService_List(t *testing.T) {
	t.Parallel()

	want := []sonarr.CommandRecord{
		{ID: 1, Name: "RefreshSeries", Status: sonarr.CommandStatusCompleted},
		{ID: 2, Name: commandNameSeriesSearch, Status: sonarr.CommandStatusQueued},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/command", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Command.List(t.Context())
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, "RefreshSeries", got[0].Name)
	assert.Equal(t, sonarr.CommandStatusQueued, got[1].Status)
}

func TestCommandService_Get(t *testing.T) {
	t.Parallel()

	want := sonarr.CommandRecord{ID: 5, Name: commandNameSeriesSearch, Status: sonarr.CommandStatusStarted}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/command/5", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Command.Get(t.Context(), 5)
	require.NoError(t, err)
	assert.Equal(t, 5, got.ID)
	assert.Equal(t, sonarr.CommandStatusStarted, got.Status)
}

func TestCommandService_Create(t *testing.T) {
	t.Parallel()

	input := sonarr.Command{
		Name: commandNameSeriesSearch,
		Body: map[string]any{"seriesId": float64(42)},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v3/command", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, commandNameSeriesSearch, body["name"])
		assert.InDelta(t, float64(42), body["seriesId"], 0)
		writeJSON(w, http.StatusCreated, sonarr.CommandRecord{ID: 9, Name: commandNameSeriesSearch, Status: sonarr.CommandStatusQueued})
	})

	c := newTestClient(t, mux)
	got, err := c.Command.Create(t.Context(), input)
	require.NoError(t, err)
	assert.Equal(t, 9, got.ID)
	assert.Equal(t, sonarr.CommandStatusQueued, got.Status)
}

func TestCommand_MarshalJSON(t *testing.T) {
	t.Parallel()

	cmd := sonarr.Command{
		Name: "RefreshSeries",
		Body: map[string]any{"seriesId": 42},
	}

	data, err := cmd.MarshalJSON()
	require.NoError(t, err)

	var decoded map[string]any
	require.NoError(t, json.Unmarshal(data, &decoded))
	assert.Equal(t, "RefreshSeries", decoded["name"])
	assert.InDelta(t, float64(42), decoded["seriesId"], 0)
}

func TestCommandService_Delete(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /api/v3/command/3", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.Command.Delete(t.Context(), 3)
	require.NoError(t, err)
}

func TestCommandService_Get_Error(t *testing.T) {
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
			mux.HandleFunc("GET /api/v3/command/1", func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, tt.statusCode, errorBody("some error"))
			})

			c := newTestClient(t, mux)
			_, err := c.Command.Get(t.Context(), 1)
			require.Error(t, err)

			var apiErr *sonarr.APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, tt.statusCode, apiErr.StatusCode)
		})
	}
}
