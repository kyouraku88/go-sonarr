package sonarr

import (
	"context"
	"fmt"
)

// SeasonPassService handles communication with the /seasonpass endpoint,
// used for bulk-monitoring series and seasons.
type SeasonPassService service

// MonitoringOptions controls episode monitoring/searching behavior.
type MonitoringOptions struct {
	IgnoreEpisodesWithFiles    bool        `json:"ignoreEpisodesWithFiles"`
	IgnoreEpisodesWithoutFiles bool        `json:"ignoreEpisodesWithoutFiles"`
	Monitor                    MonitorType `json:"monitor"`
}

// SeasonPassSeries describes the monitored state to apply to a series and its seasons.
type SeasonPassSeries struct {
	ID        int      `json:"id"`
	Monitored *bool    `json:"monitored,omitempty"`
	Seasons   []Season `json:"seasons,omitempty"`
}

// SeasonPass is the request body for SeasonPassService.Pass.
type SeasonPass struct {
	Series            []SeasonPassSeries `json:"series"`
	MonitoringOptions MonitoringOptions  `json:"monitoringOptions"`
}

// Pass bulk-updates monitoring for the given series and seasons.
func (s *SeasonPassService) Pass(ctx context.Context, body SeasonPass) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		Post("/api/v3/seasonpass")
	if err != nil {
		return fmt.Errorf("sonarr: season pass: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: season pass: %w", err)
	}

	return nil
}
