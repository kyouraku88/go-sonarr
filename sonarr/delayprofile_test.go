package sonarr_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/kyouraku88/go-sonarr/sonarr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDelayProfileService_List(t *testing.T) {
	t.Parallel()

	want := []sonarr.DelayProfile{{ID: 1, Order: 0}, {ID: 2, Order: 1}}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/delayprofile", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.DelayProfile.List(t.Context())
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, 1, got[0].ID)
	assert.Equal(t, 1, got[1].Order)
}

func TestDelayProfileService_Create(t *testing.T) {
	t.Parallel()

	input := sonarr.DelayProfile{
		EnableUsenet:      true,
		EnableTorrent:     true,
		PreferredProtocol: sonarr.DownloadProtocolUsenet,
		UsenetDelay:       30,
		TorrentDelay:      60,
		Tags:              []int{1, 2},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v3/delayprofile", func(w http.ResponseWriter, r *http.Request) {
		var body sonarr.DelayProfile
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.True(t, body.EnableUsenet)
		assert.Equal(t, 30, body.UsenetDelay)
		assert.Equal(t, sonarr.DownloadProtocolUsenet, body.PreferredProtocol)
		body.ID = 9
		writeJSON(w, http.StatusCreated, body)
	})

	c := newTestClient(t, mux)
	got, err := c.DelayProfile.Create(t.Context(), input)
	require.NoError(t, err)
	assert.Equal(t, 9, got.ID)
	assert.Equal(t, 30, got.UsenetDelay)
}

func TestDelayProfileService_Get(t *testing.T) {
	t.Parallel()

	want := sonarr.DelayProfile{ID: 3, TorrentDelay: 15}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/delayprofile/3", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.DelayProfile.Get(t.Context(), 3)
	require.NoError(t, err)
	assert.Equal(t, 3, got.ID)
	assert.Equal(t, 15, got.TorrentDelay)
}

func TestDelayProfileService_Update(t *testing.T) {
	t.Parallel()

	input := sonarr.DelayProfile{ID: 4, UsenetDelay: 45}

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/delayprofile/4", func(w http.ResponseWriter, r *http.Request) {
		var body sonarr.DelayProfile
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, 45, body.UsenetDelay)
		writeJSON(w, http.StatusOK, body)
	})

	c := newTestClient(t, mux)
	got, err := c.DelayProfile.Update(t.Context(), 4, input)
	require.NoError(t, err)
	assert.Equal(t, 45, got.UsenetDelay)
}

func TestDelayProfileService_Delete(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /api/v3/delayprofile/6", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.DelayProfile.Delete(t.Context(), 6)
	require.NoError(t, err)
}

func TestDelayProfileService_Reorder(t *testing.T) {
	t.Parallel()

	want := []sonarr.DelayProfile{{ID: 1, Order: 0}, {ID: 2, Order: 1}}

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/delayprofile/reorder/2", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.DelayProfile.Reorder(t.Context(), 2)
	require.NoError(t, err)
	require.Len(t, got, 2)
}

func TestDelayProfileService_Reorder_Options(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/delayprofile/reorder/2", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "1", r.URL.Query().Get("after"))
		writeJSON(w, http.StatusOK, []sonarr.DelayProfile{})
	})

	c := newTestClient(t, mux)
	_, err := c.DelayProfile.Reorder(t.Context(), 2, sonarr.WithDelayProfileAfter(1))
	require.NoError(t, err)
}

func TestDelayProfileService_Get_Error(t *testing.T) {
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
			mux.HandleFunc("GET /api/v3/delayprofile/1", func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, tt.statusCode, errorBody("some error"))
			})

			c := newTestClient(t, mux)
			_, err := c.DelayProfile.Get(t.Context(), 1)
			require.Error(t, err)

			var apiErr *sonarr.APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, tt.statusCode, apiErr.StatusCode)
		})
	}
}
