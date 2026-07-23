package sonarr

import (
	"context"
	"fmt"
	"strconv"

	"github.com/go-resty/resty/v2"
)

// EpisodeFileService handles communication with the /episodefile endpoints.
type EpisodeFileService service

// ListEpisodeFileOption configures EpisodeFileService.List.
type ListEpisodeFileOption func(*resty.Request)

// WithEpisodeFileSeriesID filters the episode file list to a single series.
func WithEpisodeFileSeriesID(id int) ListEpisodeFileOption {
	return func(r *resty.Request) {
		r.SetQueryParam("seriesId", strconv.Itoa(id))
	}
}

// WithEpisodeFileIDs filters the episode file list to the given IDs.
func WithEpisodeFileIDs(ids ...int) ListEpisodeFileOption {
	return func(r *resty.Request) {
		for _, id := range ids {
			r.QueryParam.Add("episodeFileIds", strconv.Itoa(id))
		}
	}
}

// List returns episode files, optionally filtered by series or IDs.
func (s *EpisodeFileService) List(ctx context.Context, opts ...ListEpisodeFileOption) ([]EpisodeFile, error) {
	var result []EpisodeFile

	req := s.client.R().SetContext(ctx).SetResult(&result)
	for _, o := range opts {
		o(req)
	}

	resp, err := req.Get("/api/v3/episodefile")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list episode files: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list episode files: %w", err)
	}

	return result, nil
}

// Get returns a single episode file by ID.
func (s *EpisodeFileService) Get(ctx context.Context, id int) (*EpisodeFile, error) {
	result := &EpisodeFile{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Get("/api/v3/episodefile/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get episode file %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get episode file %d: %w", id, err)
	}

	return result, nil
}

// Update replaces an existing episode file.
func (s *EpisodeFileService) Update(ctx context.Context, id int, body EpisodeFile) (*EpisodeFile, error) {
	result := &EpisodeFile{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Put("/api/v3/episodefile/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: update episode file %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: update episode file %d: %w", id, err)
	}

	return result, nil
}

// Delete removes an episode file by ID.
func (s *EpisodeFileService) Delete(ctx context.Context, id int) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetPathParam("id", strconv.Itoa(id)).
		Delete("/api/v3/episodefile/{id}")
	if err != nil {
		return fmt.Errorf("sonarr: delete episode file %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: delete episode file %d: %w", id, err)
	}

	return nil
}

// EpisodeFileEdit describes a bulk edit or delete applied to a set of episode files.
type EpisodeFileEdit struct {
	EpisodeFileIDs []int         `json:"episodeFileIds"`
	Languages      []Language    `json:"languages,omitempty"`
	Quality        *QualityModel `json:"quality,omitempty"`
	SceneName      string        `json:"sceneName,omitempty"`
	ReleaseGroup   string        `json:"releaseGroup,omitempty"`
}

// Editor bulk-edits the language/quality/scene metadata of a set of episode files.
func (s *EpisodeFileService) Editor(ctx context.Context, body EpisodeFileEdit) ([]EpisodeFile, error) {
	var result []EpisodeFile

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(&result).
		Put("/api/v3/episodefile/editor")
	if err != nil {
		return nil, fmt.Errorf("sonarr: edit episode files: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: edit episode files: %w", err)
	}

	return result, nil
}

// UpdateBulk replaces multiple episode files in a single request.
func (s *EpisodeFileService) UpdateBulk(ctx context.Context, body []EpisodeFile) ([]EpisodeFile, error) {
	var result []EpisodeFile

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(&result).
		Put("/api/v3/episodefile/bulk")
	if err != nil {
		return nil, fmt.Errorf("sonarr: update episode files bulk: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: update episode files bulk: %w", err)
	}

	return result, nil
}

// DeleteBulk removes multiple episode files in a single request.
func (s *EpisodeFileService) DeleteBulk(ctx context.Context, body EpisodeFileEdit) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		Delete("/api/v3/episodefile/bulk")
	if err != nil {
		return fmt.Errorf("sonarr: delete episode files bulk: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: delete episode files bulk: %w", err)
	}

	return nil
}
