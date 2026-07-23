package sonarr

import (
	"context"
	"fmt"
	"iter"
	"strconv"

	"github.com/go-resty/resty/v2"
)

// WantedService handles communication with the /wanted/cutoff and /wanted/missing endpoints.
type WantedService service

// ListWantedOption configures WantedService.Cutoff and WantedService.Missing.
type ListWantedOption func(*resty.Request)

// WithWantedPage sets the page number to fetch.
func WithWantedPage(page int) ListWantedOption {
	return func(r *resty.Request) {
		r.SetQueryParam("page", strconv.Itoa(page))
	}
}

// WithWantedPageSize sets the number of records per page.
func WithWantedPageSize(n int) ListWantedOption {
	return func(r *resty.Request) {
		r.SetQueryParam("pageSize", strconv.Itoa(n))
	}
}

// WithWantedSortKey sets the field to sort by.
func WithWantedSortKey(key string) ListWantedOption {
	return func(r *resty.Request) {
		r.SetQueryParam("sortKey", key)
	}
}

// WithWantedSortDirection sets the sort direction.
func WithWantedSortDirection(dir SortDirection) ListWantedOption {
	return func(r *resty.Request) {
		r.SetQueryParam("sortDirection", string(dir))
	}
}

// WithWantedIncludeSeries embeds the parent series in each episode.
func WithWantedIncludeSeries(v bool) ListWantedOption {
	return func(r *resty.Request) {
		r.SetQueryParam("includeSeries", strconv.FormatBool(v))
	}
}

// WithWantedIncludeEpisodeFile embeds the episode file in each episode. Only
// meaningful for WantedService.Cutoff.
func WithWantedIncludeEpisodeFile(v bool) ListWantedOption {
	return func(r *resty.Request) {
		r.SetQueryParam("includeEpisodeFile", strconv.FormatBool(v))
	}
}

// WithWantedIncludeImages includes images in the response.
func WithWantedIncludeImages(v bool) ListWantedOption {
	return func(r *resty.Request) {
		r.SetQueryParam("includeImages", strconv.FormatBool(v))
	}
}

// WithWantedMonitored filters to monitored (or unmonitored) episodes.
func WithWantedMonitored(v bool) ListWantedOption {
	return func(r *resty.Request) {
		r.SetQueryParam("monitored", strconv.FormatBool(v))
	}
}

// Cutoff returns a single page of episodes that have a file which doesn't yet
// meet the quality cutoff.
func (s *WantedService) Cutoff(ctx context.Context, opts ...ListWantedOption) (*PagedResult[Episode], error) {
	result := &PagedResult[Episode]{}

	req := s.client.R().SetContext(ctx).SetResult(result)
	for _, o := range opts {
		o(req)
	}

	resp, err := req.Get("/api/v3/wanted/cutoff")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list cutoff unmet episodes: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list cutoff unmet episodes: %w", err)
	}

	return result, nil
}

// CutoffWithPagination walks every page of WantedService.Cutoff.
func (s *WantedService) CutoffWithPagination(ctx context.Context, opts ...ListWantedOption) iter.Seq2[PagedResult[Episode], error] {
	return paginate(ctx, s.Cutoff, opts...)
}

// GetCutoff returns a single cutoff-unmet episode by ID.
func (s *WantedService) GetCutoff(ctx context.Context, id int) (*Episode, error) {
	result := &Episode{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Get("/api/v3/wanted/cutoff/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get cutoff unmet episode %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get cutoff unmet episode %d: %w", id, err)
	}

	return result, nil
}

// Missing returns a single page of monitored episodes that don't have a file.
func (s *WantedService) Missing(ctx context.Context, opts ...ListWantedOption) (*PagedResult[Episode], error) {
	result := &PagedResult[Episode]{}

	req := s.client.R().SetContext(ctx).SetResult(result)
	for _, o := range opts {
		o(req)
	}

	resp, err := req.Get("/api/v3/wanted/missing")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list missing episodes: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list missing episodes: %w", err)
	}

	return result, nil
}

// MissingWithPagination walks every page of WantedService.Missing.
func (s *WantedService) MissingWithPagination(ctx context.Context, opts ...ListWantedOption) iter.Seq2[PagedResult[Episode], error] {
	return paginate(ctx, s.Missing, opts...)
}

// GetMissing returns a single missing episode by ID.
func (s *WantedService) GetMissing(ctx context.Context, id int) (*Episode, error) {
	result := &Episode{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Get("/api/v3/wanted/missing/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get missing episode %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get missing episode %d: %w", id, err)
	}

	return result, nil
}
