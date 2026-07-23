package sonarr

import (
	"context"
	"fmt"
	"strconv"

	"github.com/go-resty/resty/v2"
)

// SeriesService handles communication with the /series endpoints.
type SeriesService service

// ListSeriesOption configures SeriesService.List and SeriesService.Get.
type ListSeriesOption func(*resty.Request)

// WithTvdbID filters the series list to a single TVDB ID.
func WithTvdbID(id int) ListSeriesOption {
	return func(r *resty.Request) {
		r.SetQueryParam("tvdbId", strconv.Itoa(id))
	}
}

// WithIncludeSeasonImages includes per-season images in the response.
func WithIncludeSeasonImages(v bool) ListSeriesOption {
	return func(r *resty.Request) {
		r.SetQueryParam("includeSeasonImages", strconv.FormatBool(v))
	}
}

// List returns all series, optionally filtered by TvdbID.
func (s *SeriesService) List(ctx context.Context, opts ...ListSeriesOption) ([]Series, error) {
	var result []Series

	req := s.client.R().SetContext(ctx).SetResult(&result)
	for _, o := range opts {
		o(req)
	}

	resp, err := req.Get("/api/v3/series")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list series: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list series: %w", err)
	}

	return result, nil
}

// Get returns a single series by ID.
func (s *SeriesService) Get(ctx context.Context, id int, opts ...ListSeriesOption) (*Series, error) {
	result := &Series{}

	req := s.client.R().
		SetContext(ctx).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id))
	for _, o := range opts {
		o(req)
	}

	resp, err := req.Get("/api/v3/series/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get series %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get series %d: %w", id, err)
	}

	return result, nil
}

// Create adds a new series.
func (s *SeriesService) Create(ctx context.Context, body Series) (*Series, error) {
	result := &Series{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		Post("/api/v3/series")
	if err != nil {
		return nil, fmt.Errorf("sonarr: create series: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: create series: %w", err)
	}

	return result, nil
}

// UpdateSeriesOption configures SeriesService.Update.
type UpdateSeriesOption func(*resty.Request)

// WithMoveFiles moves series files to the new root folder/path on update.
func WithMoveFiles(v bool) UpdateSeriesOption {
	return func(r *resty.Request) {
		r.SetQueryParam("moveFiles", strconv.FormatBool(v))
	}
}

// Update replaces an existing series.
func (s *SeriesService) Update(ctx context.Context, id int, body Series, opts ...UpdateSeriesOption) (*Series, error) {
	result := &Series{}

	req := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id))
	for _, o := range opts {
		o(req)
	}

	resp, err := req.Put("/api/v3/series/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: update series %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: update series %d: %w", id, err)
	}

	return result, nil
}

// DeleteSeriesOption configures SeriesService.Delete.
type DeleteSeriesOption func(*resty.Request)

// WithDeleteFiles also removes the series' files from disk.
func WithDeleteFiles(v bool) DeleteSeriesOption {
	return func(r *resty.Request) {
		r.SetQueryParam("deleteFiles", strconv.FormatBool(v))
	}
}

// WithAddImportListExclusion prevents the series from being re-added by import lists.
func WithAddImportListExclusion(v bool) DeleteSeriesOption {
	return func(r *resty.Request) {
		r.SetQueryParam("addImportListExclusion", strconv.FormatBool(v))
	}
}

// Delete removes a series by ID.
func (s *SeriesService) Delete(ctx context.Context, id int, opts ...DeleteSeriesOption) error {
	req := s.client.R().
		SetContext(ctx).
		SetPathParam("id", strconv.Itoa(id))
	for _, o := range opts {
		o(req)
	}

	resp, err := req.Delete("/api/v3/series/{id}")
	if err != nil {
		return fmt.Errorf("sonarr: delete series %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: delete series %d: %w", id, err)
	}

	return nil
}

// LookupSeriesOption configures SeriesService.Lookup.
type LookupSeriesOption func(*resty.Request)

// WithTerm sets the search term for SeriesService.Lookup.
func WithTerm(term string) LookupSeriesOption {
	return func(r *resty.Request) {
		r.SetQueryParam("term", term)
	}
}

// Lookup searches external metadata providers for series matching the given term.
func (s *SeriesService) Lookup(ctx context.Context, opts ...LookupSeriesOption) ([]Series, error) {
	var result []Series

	req := s.client.R().SetContext(ctx).SetResult(&result)
	for _, o := range opts {
		o(req)
	}

	resp, err := req.Get("/api/v3/series/lookup")
	if err != nil {
		return nil, fmt.Errorf("sonarr: lookup series: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: lookup series: %w", err)
	}

	return result, nil
}

// Import adds multiple series in a single request.
func (s *SeriesService) Import(ctx context.Context, body []Series) ([]Series, error) {
	var result []Series

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(&result).
		Post("/api/v3/series/import")
	if err != nil {
		return nil, fmt.Errorf("sonarr: import series: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: import series: %w", err)
	}

	return result, nil
}

// GetFolder returns the on-disk folder name Sonarr would use for the given series.
func (s *SeriesService) GetFolder(ctx context.Context, id int) (string, error) {
	var folder string

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&folder).
		SetPathParam("id", strconv.Itoa(id)).
		Get("/api/v3/series/{id}/folder")
	if err != nil {
		return "", fmt.Errorf("sonarr: get series folder %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return "", fmt.Errorf("sonarr: get series folder %d: %w", id, err)
	}

	return folder, nil
}
