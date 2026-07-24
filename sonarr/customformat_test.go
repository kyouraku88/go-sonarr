package sonarr_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/kyouraku88/go-sonarr/sonarr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCustomFormatService_List(t *testing.T) {
	t.Parallel()

	want := []sonarr.CustomFormat{{ID: 1, Name: "x264"}, {ID: 2, Name: "HDR"}}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/customformat", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.CustomFormat.List(t.Context())
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, "x264", got[0].Name)
	assert.Equal(t, "HDR", got[1].Name)
}

func TestCustomFormatService_Create(t *testing.T) {
	t.Parallel()

	input := sonarr.CustomFormat{
		Name: "x264",
		Specifications: []sonarr.CustomFormatSpecification{
			{Name: "Source", Implementation: "SourceSpecification", Required: true},
		},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v3/customformat", func(w http.ResponseWriter, r *http.Request) {
		var body sonarr.CustomFormat
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, "x264", body.Name)

		if assert.Len(t, body.Specifications, 1) {
			assert.Equal(t, "SourceSpecification", body.Specifications[0].Implementation)
		}

		body.ID = 8
		writeJSON(w, http.StatusCreated, body)
	})

	c := newTestClient(t, mux)
	got, err := c.CustomFormat.Create(t.Context(), input)
	require.NoError(t, err)
	assert.Equal(t, 8, got.ID)
	assert.Equal(t, "x264", got.Name)
}

func TestCustomFormatService_Get(t *testing.T) {
	t.Parallel()

	want := sonarr.CustomFormat{ID: 3, Name: "HDR", IncludeCustomFormatWhenRenaming: new(true)}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/customformat/3", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.CustomFormat.Get(t.Context(), 3)
	require.NoError(t, err)
	assert.Equal(t, 3, got.ID)
	assert.Equal(t, "HDR", got.Name)
	require.NotNil(t, got.IncludeCustomFormatWhenRenaming)
	assert.True(t, *got.IncludeCustomFormatWhenRenaming)
}

const wantUpdatedFormatName = "Updated"

func TestCustomFormatService_Update(t *testing.T) {
	t.Parallel()

	input := sonarr.CustomFormat{ID: 4, Name: wantUpdatedFormatName}

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/customformat/4", func(w http.ResponseWriter, r *http.Request) {
		var body sonarr.CustomFormat
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, wantUpdatedFormatName, body.Name)
		writeJSON(w, http.StatusOK, body)
	})

	c := newTestClient(t, mux)
	got, err := c.CustomFormat.Update(t.Context(), 4, input)
	require.NoError(t, err)
	assert.Equal(t, wantUpdatedFormatName, got.Name)
}

func TestCustomFormatService_Delete(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /api/v3/customformat/6", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.CustomFormat.Delete(t.Context(), 6)
	require.NoError(t, err)
}

func TestCustomFormatService_Schema(t *testing.T) {
	t.Parallel()

	want := []sonarr.CustomFormatSpecification{
		{Implementation: "SourceSpecification", ImplementationName: "Source"},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/customformat/schema", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.CustomFormat.Schema(t.Context())
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "SourceSpecification", got[0].Implementation)
}

func TestCustomFormatService_Edit(t *testing.T) {
	t.Parallel()

	input := sonarr.CustomFormatBulkEdit{IDs: []int{1, 2}, IncludeCustomFormatWhenRenaming: new(true)}

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/customformat/bulk", func(w http.ResponseWriter, r *http.Request) {
		var body sonarr.CustomFormatBulkEdit
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, []int{1, 2}, body.IDs)

		if assert.NotNil(t, body.IncludeCustomFormatWhenRenaming) {
			assert.True(t, *body.IncludeCustomFormatWhenRenaming)
		}

		writeJSON(w, http.StatusOK, sonarr.CustomFormat{ID: 1, Name: "x264"})
	})

	c := newTestClient(t, mux)
	got, err := c.CustomFormat.Edit(t.Context(), input)
	require.NoError(t, err)
	assert.Equal(t, 1, got.ID)
}

func TestCustomFormatService_DeleteBulk(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /api/v3/customformat/bulk", func(w http.ResponseWriter, r *http.Request) {
		var body sonarr.CustomFormatBulkEdit
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, []int{4, 5, 6}, body.IDs)
		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.CustomFormat.DeleteBulk(t.Context(), sonarr.CustomFormatBulkEdit{IDs: []int{4, 5, 6}})
	require.NoError(t, err)
}

func TestCustomFormatService_Get_Error(t *testing.T) {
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
			mux.HandleFunc("GET /api/v3/customformat/1", func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, tt.statusCode, errorBody("some error"))
			})

			c := newTestClient(t, mux)
			_, err := c.CustomFormat.Get(t.Context(), 1)
			require.Error(t, err)

			var apiErr *sonarr.APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, tt.statusCode, apiErr.StatusCode)
		})
	}
}
