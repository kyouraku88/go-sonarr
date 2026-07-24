package sonarr_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/kyouraku88/go-sonarr/sonarr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCustomFilterService_List(t *testing.T) {
	t.Parallel()

	want := []sonarr.CustomFilter{{ID: 1, Label: "Monitored"}, {ID: 2, Label: "Missing"}}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/customfilter", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.CustomFilter.List(t.Context())
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, "Monitored", got[0].Label)
	assert.Equal(t, "Missing", got[1].Label)
}

func TestCustomFilterService_Create(t *testing.T) {
	t.Parallel()

	input := sonarr.CustomFilter{
		Type:  "series",
		Label: "Monitored",
		Filters: []sonarr.CustomFilterClause{
			{"key": "monitored", "value": "true", "type": "equal"},
		},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v3/customfilter", func(w http.ResponseWriter, r *http.Request) {
		var body sonarr.CustomFilter
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, "series", body.Type)
		assert.Equal(t, "Monitored", body.Label)

		if assert.Len(t, body.Filters, 1) {
			assert.Equal(t, "monitored", body.Filters[0]["key"])
		}

		body.ID = 7
		writeJSON(w, http.StatusCreated, body)
	})

	c := newTestClient(t, mux)
	got, err := c.CustomFilter.Create(t.Context(), input)
	require.NoError(t, err)
	assert.Equal(t, 7, got.ID)
	assert.Equal(t, "Monitored", got.Label)
}

func TestCustomFilterService_Get(t *testing.T) {
	t.Parallel()

	want := sonarr.CustomFilter{ID: 3, Type: "series", Label: "Missing"}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/customfilter/3", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.CustomFilter.Get(t.Context(), 3)
	require.NoError(t, err)
	assert.Equal(t, 3, got.ID)
	assert.Equal(t, "Missing", got.Label)
}

const wantUpdatedLabel = "Updated"

func TestCustomFilterService_Update(t *testing.T) {
	t.Parallel()

	input := sonarr.CustomFilter{ID: 4, Label: wantUpdatedLabel}

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/customfilter/4", func(w http.ResponseWriter, r *http.Request) {
		var body sonarr.CustomFilter
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, wantUpdatedLabel, body.Label)
		writeJSON(w, http.StatusOK, body)
	})

	c := newTestClient(t, mux)
	got, err := c.CustomFilter.Update(t.Context(), 4, input)
	require.NoError(t, err)
	assert.Equal(t, wantUpdatedLabel, got.Label)
}

func TestCustomFilterService_Delete(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /api/v3/customfilter/6", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.CustomFilter.Delete(t.Context(), 6)
	require.NoError(t, err)
}

func TestCustomFilterService_Get_Error(t *testing.T) {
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
			mux.HandleFunc("GET /api/v3/customfilter/1", func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, tt.statusCode, errorBody("some error"))
			})

			c := newTestClient(t, mux)
			_, err := c.CustomFilter.Get(t.Context(), 1)
			require.Error(t, err)

			var apiErr *sonarr.APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, tt.statusCode, apiErr.StatusCode)
		})
	}
}
