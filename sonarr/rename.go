package sonarr

import (
	"context"
	"fmt"
	"strconv"

	"github.com/go-resty/resty/v2"
)

// RenameService handles communication with the /rename endpoint.
type RenameService service

// RenamePreview describes the rename Sonarr would perform for a single episode file.
type RenamePreview struct {
	ID             int    `json:"id"`
	SeriesID       int    `json:"seriesId"`
	SeasonNumber   int    `json:"seasonNumber"`
	EpisodeNumbers []int  `json:"episodeNumbers,omitempty"`
	EpisodeFileID  int    `json:"episodeFileId"`
	ExistingPath   string `json:"existingPath,omitempty"`
	NewPath        string `json:"newPath,omitempty"`
}

// ListRenameOption configures RenameService.List.
type ListRenameOption func(*resty.Request)

// WithRenameSeriesID filters the rename preview to a single series.
func WithRenameSeriesID(id int) ListRenameOption {
	return func(r *resty.Request) {
		r.SetQueryParam("seriesId", strconv.Itoa(id))
	}
}

// WithRenameSeasonNumber filters the rename preview to a single season.
func WithRenameSeasonNumber(n int) ListRenameOption {
	return func(r *resty.Request) {
		r.SetQueryParam("seasonNumber", strconv.Itoa(n))
	}
}

// List returns a preview of the episode file renames Sonarr would perform.
func (s *RenameService) List(ctx context.Context, opts ...ListRenameOption) ([]RenamePreview, error) {
	var result []RenamePreview

	req := s.client.R().SetContext(ctx).SetResult(&result)
	for _, o := range opts {
		o(req)
	}

	resp, err := req.Get("/api/v3/rename")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list rename previews: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list rename previews: %w", err)
	}

	return result, nil
}
