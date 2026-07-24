package sonarr_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/kyouraku88/go-sonarr/sonarr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAutoTaggingService_List(t *testing.T) {
	t.Parallel()

	want := []sonarr.AutoTagging{{ID: 1, Name: "Anime"}, {ID: 2, Name: "HD"}}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/autotagging", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.AutoTagging.List(t.Context())
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, "Anime", got[0].Name)
	assert.Equal(t, "HD", got[1].Name)
}

func TestAutoTaggingService_Create(t *testing.T) {
	t.Parallel()

	input := sonarr.AutoTagging{
		Name: "Anime",
		Tags: []int{1, 2},
		Specifications: []sonarr.AutoTaggingSpecification{
			{Name: "Genre", Implementation: "GenreSpecification", Required: true},
		},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v3/autotagging", func(w http.ResponseWriter, r *http.Request) {
		var body sonarr.AutoTagging
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, "Anime", body.Name)
		assert.Equal(t, []int{1, 2}, body.Tags)

		if assert.Len(t, body.Specifications, 1) {
			assert.Equal(t, "GenreSpecification", body.Specifications[0].Implementation)
		}

		body.ID = 5
		writeJSON(w, http.StatusCreated, body)
	})

	c := newTestClient(t, mux)
	got, err := c.AutoTagging.Create(t.Context(), input)
	require.NoError(t, err)
	assert.Equal(t, 5, got.ID)
	assert.Equal(t, "Anime", got.Name)
}

func TestAutoTaggingService_Get(t *testing.T) {
	t.Parallel()

	want := sonarr.AutoTagging{ID: 3, Name: "HD", RemoveTagsAutomatically: true}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/autotagging/3", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.AutoTagging.Get(t.Context(), 3)
	require.NoError(t, err)
	assert.Equal(t, 3, got.ID)
	assert.Equal(t, "HD", got.Name)
	assert.True(t, got.RemoveTagsAutomatically)
}

const wantUpdatedName = "Updated"

func TestAutoTaggingService_Update(t *testing.T) {
	t.Parallel()

	input := sonarr.AutoTagging{ID: 4, Name: wantUpdatedName}

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/autotagging/4", func(w http.ResponseWriter, r *http.Request) {
		var body sonarr.AutoTagging
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, wantUpdatedName, body.Name)
		writeJSON(w, http.StatusOK, body)
	})

	c := newTestClient(t, mux)
	got, err := c.AutoTagging.Update(t.Context(), 4, input)
	require.NoError(t, err)
	assert.Equal(t, wantUpdatedName, got.Name)
}

func TestAutoTaggingService_Delete(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /api/v3/autotagging/6", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.AutoTagging.Delete(t.Context(), 6)
	require.NoError(t, err)
}

func TestAutoTaggingService_Schema(t *testing.T) {
	t.Parallel()

	want := []sonarr.AutoTaggingSpecification{
		{Implementation: "GenreSpecification", ImplementationName: "Genre"},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/autotagging/schema", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.AutoTagging.Schema(t.Context())
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "GenreSpecification", got[0].Implementation)
}

func TestAutoTaggingService_Get_Error(t *testing.T) {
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
			mux.HandleFunc("GET /api/v3/autotagging/1", func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, tt.statusCode, errorBody("some error"))
			})

			c := newTestClient(t, mux)
			_, err := c.AutoTagging.Get(t.Context(), 1)
			require.Error(t, err)

			var apiErr *sonarr.APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, tt.statusCode, apiErr.StatusCode)
		})
	}
}
