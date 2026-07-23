package sonarr

import (
	"context"
	"fmt"
	"strconv"

	"github.com/go-resty/resty/v2"
)

// EpisodeService handles communication with the /episode endpoints.
type EpisodeService service

// ListEpisodeOption configures EpisodeService.List.
type ListEpisodeOption func(*resty.Request)

// WithSeriesID filters the episode list to a single series.
func WithSeriesID(id int) ListEpisodeOption {
	return func(r *resty.Request) {
		r.SetQueryParam("seriesId", strconv.Itoa(id))
	}
}

// WithSeasonNumber filters the episode list to a single season.
func WithSeasonNumber(n int) ListEpisodeOption {
	return func(r *resty.Request) {
		r.SetQueryParam("seasonNumber", strconv.Itoa(n))
	}
}

// WithEpisodeIDs filters the episode list to the given episode IDs.
func WithEpisodeIDs(ids ...int) ListEpisodeOption {
	return func(r *resty.Request) {
		for _, id := range ids {
			r.QueryParam.Add("episodeIds", strconv.Itoa(id))
		}
	}
}

// WithEpisodeFileID filters the episode list to episodes on the given episode file.
func WithEpisodeFileID(id int) ListEpisodeOption {
	return func(r *resty.Request) {
		r.SetQueryParam("episodeFileId", strconv.Itoa(id))
	}
}

// WithIncludeSeries embeds the parent series in each episode.
func WithIncludeSeries(v bool) ListEpisodeOption {
	return func(r *resty.Request) {
		r.SetQueryParam("includeSeries", strconv.FormatBool(v))
	}
}

// WithIncludeEpisodeFile embeds the episode file in each episode.
func WithIncludeEpisodeFile(v bool) ListEpisodeOption {
	return func(r *resty.Request) {
		r.SetQueryParam("includeEpisodeFile", strconv.FormatBool(v))
	}
}

// WithIncludeImages includes images in the response.
func WithIncludeImages(v bool) ListEpisodeOption {
	return func(r *resty.Request) {
		r.SetQueryParam("includeImages", strconv.FormatBool(v))
	}
}

// List returns episodes, optionally filtered by series, season, or episode file.
func (s *EpisodeService) List(ctx context.Context, opts ...ListEpisodeOption) ([]Episode, error) {
	var result []Episode

	req := s.client.R().SetContext(ctx).SetResult(&result)
	for _, o := range opts {
		o(req)
	}

	resp, err := req.Get("/api/v3/episode")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list episodes: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list episodes: %w", err)
	}

	return result, nil
}

// Get returns a single episode by ID.
func (s *EpisodeService) Get(ctx context.Context, id int) (*Episode, error) {
	result := &Episode{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Get("/api/v3/episode/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get episode %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get episode %d: %w", id, err)
	}

	return result, nil
}

// Update replaces an existing episode, primarily to change its monitored state.
func (s *EpisodeService) Update(ctx context.Context, id int, body Episode) (*Episode, error) {
	result := &Episode{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Put("/api/v3/episode/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: update episode %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: update episode %d: %w", id, err)
	}

	return result, nil
}

// EpisodesMonitored sets the monitored state for a batch of episodes.
type EpisodesMonitored struct {
	EpisodeIDs []int `json:"episodeIds"`
	Monitored  bool  `json:"monitored"`
}

// MonitorEpisodes bulk-updates the monitored state of the given episodes.
func (s *EpisodeService) MonitorEpisodes(ctx context.Context, body EpisodesMonitored) ([]Episode, error) {
	var result []Episode

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(&result).
		Put("/api/v3/episode/monitor")
	if err != nil {
		return nil, fmt.Errorf("sonarr: monitor episodes: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: monitor episodes: %w", err)
	}

	return result, nil
}
