package sonarr_test

import (
	"net/http"
	"testing"

	"github.com/kyouraku88/go-sonarr/sonarr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFilesystemService_Browse(t *testing.T) {
	t.Parallel()

	want := sonarr.FilesystemResult{
		Parent: "/media",
		Directories: []sonarr.FilesystemItem{
			{Name: "tv", Path: "/media/tv", Type: "folder"},
		},
		Files: []sonarr.FilesystemItem{},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/filesystem", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		assert.Equal(t, "/media", r.URL.Query().Get("path"))
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Filesystem.Browse(t.Context(), sonarr.WithFilesystemPath("/media"))
	require.NoError(t, err)
	assert.Equal(t, "/media", got.Parent)
	require.Len(t, got.Directories, 1)
	assert.Equal(t, "tv", got.Directories[0].Name)
}

func TestFilesystemService_Browse_Options(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/filesystem", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		assert.Equal(t, "true", q.Get("includeFiles"))
		assert.Equal(t, "true", q.Get("allowFoldersWithoutTrailingSlashes"))
		writeJSON(w, http.StatusOK, sonarr.FilesystemResult{})
	})

	c := newTestClient(t, mux)
	_, err := c.Filesystem.Browse(t.Context(),
		sonarr.WithFilesystemIncludeFiles(true),
		sonarr.WithFilesystemAllowFoldersWithoutTrailingSlashes(true),
	)
	require.NoError(t, err)
}

func TestFilesystemService_Type(t *testing.T) {
	t.Parallel()

	want := sonarr.FilesystemType{Type: "folder"}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/filesystem/type", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		assert.Equal(t, "/media/tv", r.URL.Query().Get("path"))
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Filesystem.Type(t.Context(), "/media/tv")
	require.NoError(t, err)
	assert.Equal(t, "folder", got.Type)
}

func TestFilesystemService_MediaFiles(t *testing.T) {
	t.Parallel()

	want := sonarr.FilesystemResult{
		Files: []sonarr.FilesystemItem{
			{Name: "Breaking.Bad.S01E01.mkv", Path: "/media/tv/Breaking.Bad.S01E01.mkv"},
		},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/filesystem/mediafiles", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		assert.Equal(t, "/media/tv", r.URL.Query().Get("path"))
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Filesystem.MediaFiles(t.Context(), "/media/tv")
	require.NoError(t, err)
	require.Len(t, got.Files, 1)
	assert.Equal(t, "Breaking.Bad.S01E01.mkv", got.Files[0].Name)
}

func TestFilesystemService_Browse_Error(t *testing.T) {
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
			mux.HandleFunc("GET /api/v3/filesystem", func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, tt.statusCode, errorBody("some error"))
			})

			c := newTestClient(t, mux)
			_, err := c.Filesystem.Browse(t.Context())
			require.Error(t, err)

			var apiErr *sonarr.APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, tt.statusCode, apiErr.StatusCode)
		})
	}
}
