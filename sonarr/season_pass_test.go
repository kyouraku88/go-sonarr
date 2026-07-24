package sonarr_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/kyouraku88/go-sonarr/sonarr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSeasonPassService_Pass(t *testing.T) {
	t.Parallel()

	input := sonarr.SeasonPass{
		Series: []sonarr.SeasonPassSeries{
			{ID: 1, Monitored: new(true)},
		},
		MonitoringOptions: sonarr.MonitoringOptions{Monitor: sonarr.MonitorAll},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v3/seasonpass", func(w http.ResponseWriter, r *http.Request) {
		var body sonarr.SeasonPass
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))

		if assert.Len(t, body.Series, 1) {
			assert.Equal(t, 1, body.Series[0].ID)

			if assert.NotNil(t, body.Series[0].Monitored) {
				assert.True(t, *body.Series[0].Monitored)
			}
		}

		assert.Equal(t, sonarr.MonitorAll, body.MonitoringOptions.Monitor)
		w.WriteHeader(http.StatusOK)
	})

	c := newTestClient(t, mux)
	err := c.SeasonPass.Pass(t.Context(), input)
	require.NoError(t, err)
}

func TestSeasonPassService_Pass_Error(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v3/seasonpass", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusBadRequest, errorBody("invalid request"))
	})

	c := newTestClient(t, mux)
	err := c.SeasonPass.Pass(t.Context(), sonarr.SeasonPass{})
	require.Error(t, err)

	var apiErr *sonarr.APIError
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, http.StatusBadRequest, apiErr.StatusCode)
}
