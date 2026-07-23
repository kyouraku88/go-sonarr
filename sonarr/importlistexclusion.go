package sonarr

import (
	"context"
	"fmt"
	"iter"
	"strconv"

	"github.com/go-resty/resty/v2"
)

// ImportListExclusionService handles communication with the
// /importlistexclusion endpoints.
type ImportListExclusionService service

// ImportListExclusion is a series excluded from being re-added by import lists.
type ImportListExclusion struct {
	ID     int    `json:"id,omitempty"`
	TvdbID int    `json:"tvdbId"`
	Title  string `json:"title,omitempty"`
}

// ImportListExclusionBulkResource carries IDs for a bulk delete operation.
type ImportListExclusionBulkResource struct {
	IDs []int `json:"ids,omitempty"`
}

// List returns all import list exclusions.
//
// Deprecated: Sonarr's OpenAPI spec marks the unpaged GET
// /importlistexclusion endpoint as deprecated in favor of ListPaged.
func (s *ImportListExclusionService) List(ctx context.Context) ([]ImportListExclusion, error) {
	var result []ImportListExclusion

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&result).
		Get("/api/v3/importlistexclusion")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list import list exclusions: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list import list exclusions: %w", err)
	}

	return result, nil
}

// Get returns a single import list exclusion by ID.
func (s *ImportListExclusionService) Get(ctx context.Context, id int) (*ImportListExclusion, error) {
	result := &ImportListExclusion{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Get("/api/v3/importlistexclusion/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get import list exclusion %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get import list exclusion %d: %w", id, err)
	}

	return result, nil
}

// Create adds a new import list exclusion.
func (s *ImportListExclusionService) Create(ctx context.Context, body ImportListExclusion) (*ImportListExclusion, error) {
	result := &ImportListExclusion{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		Post("/api/v3/importlistexclusion")
	if err != nil {
		return nil, fmt.Errorf("sonarr: create import list exclusion: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: create import list exclusion: %w", err)
	}

	return result, nil
}

// Update replaces an existing import list exclusion.
func (s *ImportListExclusionService) Update(ctx context.Context, id int, body ImportListExclusion) (*ImportListExclusion, error) {
	result := &ImportListExclusion{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Put("/api/v3/importlistexclusion/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: update import list exclusion %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: update import list exclusion %d: %w", id, err)
	}

	return result, nil
}

// Delete removes a single import list exclusion by ID.
func (s *ImportListExclusionService) Delete(ctx context.Context, id int) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetPathParam("id", strconv.Itoa(id)).
		Delete("/api/v3/importlistexclusion/{id}")
	if err != nil {
		return fmt.Errorf("sonarr: delete import list exclusion %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: delete import list exclusion %d: %w", id, err)
	}

	return nil
}

// DeleteBulk removes multiple import list exclusions in a single request.
func (s *ImportListExclusionService) DeleteBulk(ctx context.Context, body ImportListExclusionBulkResource) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		Delete("/api/v3/importlistexclusion/bulk")
	if err != nil {
		return fmt.Errorf("sonarr: delete import list exclusions bulk: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: delete import list exclusions bulk: %w", err)
	}

	return nil
}

// ListPagedImportListExclusionOption configures ImportListExclusionService.ListPaged.
type ListPagedImportListExclusionOption func(*resty.Request)

// WithImportListExclusionPage requests a specific page number.
func WithImportListExclusionPage(page int) ListPagedImportListExclusionOption {
	return func(r *resty.Request) {
		r.SetQueryParam("page", strconv.Itoa(page))
	}
}

// WithImportListExclusionPageSize sets the number of records per page.
func WithImportListExclusionPageSize(n int) ListPagedImportListExclusionOption {
	return func(r *resty.Request) {
		r.SetQueryParam("pageSize", strconv.Itoa(n))
	}
}

// WithImportListExclusionSortKey sets the field used to sort results.
func WithImportListExclusionSortKey(key string) ListPagedImportListExclusionOption {
	return func(r *resty.Request) {
		r.SetQueryParam("sortKey", key)
	}
}

// WithImportListExclusionSortDirection sets the sort order.
func WithImportListExclusionSortDirection(dir HistorySortDirection) ListPagedImportListExclusionOption {
	return func(r *resty.Request) {
		r.SetQueryParam("sortDirection", string(dir))
	}
}

// ListPaged returns a single page of import list exclusions.
func (s *ImportListExclusionService) ListPaged(ctx context.Context, opts ...ListPagedImportListExclusionOption) (*PagedResult[ImportListExclusion], error) {
	result := &PagedResult[ImportListExclusion]{}

	req := s.client.R().SetContext(ctx).SetResult(result)
	for _, o := range opts {
		o(req)
	}

	resp, err := req.Get("/api/v3/importlistexclusion/paged")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list import list exclusions paged: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list import list exclusions paged: %w", err)
	}

	return result, nil
}

// ListPagedWithPagination iterates over all import list exclusion pages automatically.
func (s *ImportListExclusionService) ListPagedWithPagination(ctx context.Context, opts ...ListPagedImportListExclusionOption) iter.Seq2[PagedResult[ImportListExclusion], error] {
	return paginate(ctx, s.ListPaged, opts...)
}
