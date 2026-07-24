package sonarr_test

import (
	"net/http"
	"testing"

	"github.com/kyouraku88/go-sonarr/sonarr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const notificationNameSlack = "Slack"

func TestNotificationService_List(t *testing.T) {
	t.Parallel()

	want := []sonarr.Notification{
		{ID: 1, Name: notificationNameSlack, OnGrab: true, OnDownload: true},
		{ID: 2, Name: "Discord", OnGrab: false, OnDownload: true},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/notification", func(w http.ResponseWriter, r *http.Request) {
		assertAPIKey(t, r)
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Notification.List(t.Context())
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, notificationNameSlack, got[0].Name)
	assert.True(t, got[0].OnGrab)
}

func TestNotificationService_Get(t *testing.T) {
	t.Parallel()

	want := sonarr.Notification{ID: 3, Name: "Pushover", OnGrab: true}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/notification/3", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Notification.Get(t.Context(), 3)
	require.NoError(t, err)
	assert.Equal(t, 3, got.ID)
}

func TestNotificationService_Schema(t *testing.T) {
	t.Parallel()

	want := []sonarr.Notification{{Name: notificationNameSlack}}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v3/notification/schema", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Notification.Schema(t.Context())
	require.NoError(t, err)
	require.Len(t, got, 1)
}

func TestNotificationService_Create(t *testing.T) {
	t.Parallel()

	body := sonarr.Notification{Name: "Email", OnGrab: true}
	want := sonarr.Notification{ID: 4, Name: "Email", OnGrab: true}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v3/notification", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusCreated, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Notification.Create(t.Context(), body)
	require.NoError(t, err)
	assert.Equal(t, 4, got.ID)
}

func TestNotificationService_Update(t *testing.T) {
	t.Parallel()

	body := sonarr.Notification{ID: 4, Name: "Email", OnGrab: false}
	want := body

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/notification/4", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Notification.Update(t.Context(), 4, body)
	require.NoError(t, err)
	assert.Equal(t, 4, got.ID)
	assert.False(t, got.OnGrab)
}

func TestNotificationService_Update_ForceSave(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v3/notification/7", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "true", r.URL.Query().Get("forceSave"))
		writeJSON(w, http.StatusOK, sonarr.Notification{ID: 7})
	})

	c := newTestClient(t, mux)
	_, err := c.Notification.Update(t.Context(), 7, sonarr.Notification{ID: 7}, sonarr.WithNotificationForceSave(true))
	require.NoError(t, err)
}

func TestNotificationService_Delete(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /api/v3/notification/5", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.Notification.Delete(t.Context(), 5)
	require.NoError(t, err)
}

func TestNotificationService_Test(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v3/notification/test", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.Notification.Test(t.Context(), sonarr.Notification{Name: notificationNameSlack})
	require.NoError(t, err)
}

func TestNotificationService_TestAll(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v3/notification/testall", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.Notification.TestAll(t.Context())
	require.NoError(t, err)
}

func TestNotificationService_Action(t *testing.T) {
	t.Parallel()

	want := sonarr.Notification{Name: notificationNameSlack}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v3/notification/action/sendTest", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, want)
	})

	c := newTestClient(t, mux)
	got, err := c.Notification.Action(t.Context(), "sendTest", sonarr.Notification{Name: notificationNameSlack})
	require.NoError(t, err)
	assert.Equal(t, notificationNameSlack, got.Name)
}

func TestNotificationService_Get_Error(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		statusCode int
		wantCode   int
	}{
		{tcNotFound, http.StatusNotFound, http.StatusNotFound},
		{tcServerError, http.StatusInternalServerError, http.StatusInternalServerError},
		{tcUnauthorized, http.StatusUnauthorized, http.StatusUnauthorized},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mux := http.NewServeMux()
			mux.HandleFunc("GET /api/v3/notification/1", func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, tt.statusCode, errorBody("some error"))
			})

			c := newTestClient(t, mux)
			_, err := c.Notification.Get(t.Context(), 1)
			require.Error(t, err)

			var apiErr *sonarr.APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, tt.wantCode, apiErr.StatusCode)
		})
	}
}
