package sonarr

import (
	"context"
	"fmt"
	"strconv"
)

// CustomFilterService handles communication with the /customfilter endpoints.
type CustomFilterService service

// CustomFilterClause is a single filter condition within a CustomFilter.
type CustomFilterClause map[string]any

// CustomFilter is a saved filter definition used by the Sonarr UI.
type CustomFilter struct {
	ID      int                  `json:"id,omitempty"`
	Type    string               `json:"type,omitempty"`
	Label   string               `json:"label,omitempty"`
	Filters []CustomFilterClause `json:"filters,omitempty"`
}

// List returns all custom filters.
func (s *CustomFilterService) List(ctx context.Context) ([]CustomFilter, error) {
	var result []CustomFilter

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&result).
		Get("/api/v3/customfilter")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list custom filters: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list custom filters: %w", err)
	}

	return result, nil
}

// Create adds a new custom filter.
func (s *CustomFilterService) Create(ctx context.Context, body CustomFilter) (*CustomFilter, error) {
	result := &CustomFilter{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		Post("/api/v3/customfilter")
	if err != nil {
		return nil, fmt.Errorf("sonarr: create custom filter: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: create custom filter: %w", err)
	}

	return result, nil
}

// Get returns a single custom filter by ID.
func (s *CustomFilterService) Get(ctx context.Context, id int) (*CustomFilter, error) {
	result := &CustomFilter{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Get("/api/v3/customfilter/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get custom filter %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get custom filter %d: %w", id, err)
	}

	return result, nil
}

// Update replaces an existing custom filter.
func (s *CustomFilterService) Update(ctx context.Context, id int, body CustomFilter) (*CustomFilter, error) {
	result := &CustomFilter{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Put("/api/v3/customfilter/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: update custom filter %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: update custom filter %d: %w", id, err)
	}

	return result, nil
}

// Delete removes a custom filter by ID.
func (s *CustomFilterService) Delete(ctx context.Context, id int) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetPathParam("id", strconv.Itoa(id)).
		Delete("/api/v3/customfilter/{id}")
	if err != nil {
		return fmt.Errorf("sonarr: delete custom filter %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: delete custom filter %d: %w", id, err)
	}

	return nil
}
