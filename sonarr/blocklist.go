package sonarr

import (
	"context"
	"fmt"
	"iter"
	"strconv"

	"github.com/go-resty/resty/v2"
)

// BlocklistService handles communication with the /blocklist endpoints.
type BlocklistService service

// SortDirection controls the sort order of a list endpoint that supports sorting.
type SortDirection string

// SortDirection values.
const (
	SortDirectionDefault    SortDirection = "default"
	SortDirectionAscending  SortDirection = "ascending"
	SortDirectionDescending SortDirection = "descending"
)

// BlocklistRecord is a single blocklisted release.
type BlocklistRecord struct {
	ID            int              `json:"id"`
	SeriesID      int              `json:"seriesId"`
	EpisodeIDs    []int            `json:"episodeIds,omitempty"`
	SourceTitle   string           `json:"sourceTitle,omitempty"`
	Languages     []Language       `json:"languages,omitempty"`
	Quality       QualityModel     `json:"quality"`
	CustomFormats []CustomFormat   `json:"customFormats,omitempty"`
	Date          string           `json:"date"`
	Protocol      DownloadProtocol `json:"protocol"`
	Indexer       string           `json:"indexer,omitempty"`
	Message       string           `json:"message,omitempty"`
	Series        *Series          `json:"series,omitempty"`
}

// ListBlocklistOption configures BlocklistService.List.
type ListBlocklistOption func(*resty.Request)

// WithBlocklistPage sets the page number to fetch.
func WithBlocklistPage(page int) ListBlocklistOption {
	return func(r *resty.Request) {
		r.SetQueryParam("page", strconv.Itoa(page))
	}
}

// WithBlocklistPageSize sets the number of records per page.
func WithBlocklistPageSize(n int) ListBlocklistOption {
	return func(r *resty.Request) {
		r.SetQueryParam("pageSize", strconv.Itoa(n))
	}
}

// WithBlocklistSortKey sets the field to sort by.
func WithBlocklistSortKey(key string) ListBlocklistOption {
	return func(r *resty.Request) {
		r.SetQueryParam("sortKey", key)
	}
}

// WithBlocklistSortDirection sets the sort direction.
func WithBlocklistSortDirection(dir SortDirection) ListBlocklistOption {
	return func(r *resty.Request) {
		r.SetQueryParam("sortDirection", string(dir))
	}
}

// WithBlocklistSeriesIDs filters the blocklist to the given series IDs.
func WithBlocklistSeriesIDs(ids ...int) ListBlocklistOption {
	return func(r *resty.Request) {
		for _, id := range ids {
			r.QueryParam.Add("seriesIds", strconv.Itoa(id))
		}
	}
}

// WithBlocklistProtocols filters the blocklist to the given download protocols.
func WithBlocklistProtocols(protocols ...DownloadProtocol) ListBlocklistOption {
	return func(r *resty.Request) {
		for _, p := range protocols {
			r.QueryParam.Add("protocols", string(p))
		}
	}
}

// List returns a single page of the blocklist.
func (s *BlocklistService) List(ctx context.Context, opts ...ListBlocklistOption) (*PagedResult[BlocklistRecord], error) {
	result := &PagedResult[BlocklistRecord]{}

	req := s.client.R().SetContext(ctx).SetResult(result)
	for _, o := range opts {
		o(req)
	}

	resp, err := req.Get("/api/v3/blocklist")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list blocklist: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list blocklist: %w", err)
	}

	return result, nil
}

// ListWithPagination iterates over every page of the blocklist.
func (s *BlocklistService) ListWithPagination(ctx context.Context, opts ...ListBlocklistOption) iter.Seq2[PagedResult[BlocklistRecord], error] {
	return paginate(ctx, s.List, opts...)
}

// Delete removes a single blocklist entry by ID.
func (s *BlocklistService) Delete(ctx context.Context, id int) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetPathParam("id", strconv.Itoa(id)).
		Delete("/api/v3/blocklist/{id}")
	if err != nil {
		return fmt.Errorf("sonarr: delete blocklist entry %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: delete blocklist entry %d: %w", id, err)
	}

	return nil
}

// BlocklistBulkDelete identifies a set of blocklist entries to remove in a single request.
type BlocklistBulkDelete struct {
	IDs []int `json:"ids"`
}

// DeleteBulk removes multiple blocklist entries in a single request.
func (s *BlocklistService) DeleteBulk(ctx context.Context, body BlocklistBulkDelete) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		Delete("/api/v3/blocklist/bulk")
	if err != nil {
		return fmt.Errorf("sonarr: delete blocklist entries bulk: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: delete blocklist entries bulk: %w", err)
	}

	return nil
}
