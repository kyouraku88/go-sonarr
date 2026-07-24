package sonarr_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/kyouraku88/go-sonarr/sonarr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRootFolderService_List(t *testing.T) {
	t.Parallel()

	freeSpace := int64(500_000_000_000)
	want := []sonarr.RootFolder{
		{ID: 1, Path: "/mnt/media", Accessible: true, FreeSpace: &freeSpace},
		{ID: 2, Path: "/mnt/backup", Accessible: false},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/rootfolder", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.RootFolder.List(t.Context())
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, "/mnt/media", got[0].Path)
	assert.True(t, got[0].Accessible)
	require.NotNil(t, got[0].FreeSpace)
	assert.Equal(t, int64(500_000_000_000), *got[0].FreeSpace)
	assert.False(t, got[1].Accessible)
}

func TestRootFolderService_Get(t *testing.T) {
	t.Parallel()

	want := sonarr.RootFolder{
		ID:         3,
		Path:       "/data",
		Accessible: true,
		UnmappedFolders: []sonarr.UnmappedFolder{
			{Name: "orphan", Path: "/data/orphan"},
		},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/rootfolder/3", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.RootFolder.Get(t.Context(), 3)
	require.NoError(t, err)
	assert.Equal(t, 3, got.ID)
	require.Len(t, got.UnmappedFolders, 1)
	assert.Equal(t, "orphan", got.UnmappedFolders[0].Name)
}

func TestRootFolderService_Create(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v3/rootfolder", func(w http.ResponseWriter, r *http.Request) {
		var body sonarr.RootFolder
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, "/new/path", body.Path)
		body.ID = 5
		writeJSON(w, http.StatusCreated, body)
	})

	c := newTestClient(t, mux)
	got, err := c.RootFolder.Create(t.Context(), sonarr.RootFolder{Path: "/new/path"})
	require.NoError(t, err)
	assert.Equal(t, 5, got.ID)
}

func TestRootFolderService_Delete(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /api/v3/rootfolder/4", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.RootFolder.Delete(t.Context(), 4)
	require.NoError(t, err)
}

func TestRootFolderService_Get_Error(t *testing.T) {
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
			mux.HandleFunc("GET /api/v3/rootfolder/1", func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, tt.statusCode, errorBody("some error"))
			})

			c := newTestClient(t, mux)
			_, err := c.RootFolder.Get(t.Context(), 1)
			require.Error(t, err)

			var apiErr *sonarr.APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, tt.statusCode, apiErr.StatusCode)
		})
	}
}
