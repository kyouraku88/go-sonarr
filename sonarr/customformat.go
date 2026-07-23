package sonarr

import (
	"context"
	"fmt"
	"strconv"
)

// CustomFormatService handles communication with the /customformat endpoints.
type CustomFormatService service

// CustomFormatBulkEdit identifies a set of custom formats to bulk-edit or bulk-delete.
type CustomFormatBulkEdit struct {
	IDs                             []int `json:"ids"`
	IncludeCustomFormatWhenRenaming *bool `json:"includeCustomFormatWhenRenaming,omitempty"`
}

// List returns all custom formats.
func (s *CustomFormatService) List(ctx context.Context) ([]CustomFormat, error) {
	var result []CustomFormat

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&result).
		Get("/api/v3/customformat")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list custom formats: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list custom formats: %w", err)
	}

	return result, nil
}

// Create adds a new custom format.
func (s *CustomFormatService) Create(ctx context.Context, body CustomFormat) (*CustomFormat, error) {
	result := &CustomFormat{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		Post("/api/v3/customformat")
	if err != nil {
		return nil, fmt.Errorf("sonarr: create custom format: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: create custom format: %w", err)
	}

	return result, nil
}

// Get returns a single custom format by ID.
func (s *CustomFormatService) Get(ctx context.Context, id int) (*CustomFormat, error) {
	result := &CustomFormat{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Get("/api/v3/customformat/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get custom format %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get custom format %d: %w", id, err)
	}

	return result, nil
}

// Update replaces an existing custom format.
func (s *CustomFormatService) Update(ctx context.Context, id int, body CustomFormat) (*CustomFormat, error) {
	result := &CustomFormat{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Put("/api/v3/customformat/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: update custom format %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: update custom format %d: %w", id, err)
	}

	return result, nil
}

// Delete removes a custom format by ID.
func (s *CustomFormatService) Delete(ctx context.Context, id int) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetPathParam("id", strconv.Itoa(id)).
		Delete("/api/v3/customformat/{id}")
	if err != nil {
		return fmt.Errorf("sonarr: delete custom format %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: delete custom format %d: %w", id, err)
	}

	return nil
}

// Schema returns the available custom format specification implementations and their fields.
func (s *CustomFormatService) Schema(ctx context.Context) ([]CustomFormatSpecification, error) {
	var result []CustomFormatSpecification

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&result).
		Get("/api/v3/customformat/schema")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get custom format schema: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get custom format schema: %w", err)
	}

	return result, nil
}

// Edit bulk-updates the includeCustomFormatWhenRenaming flag on the given custom formats.
func (s *CustomFormatService) Edit(ctx context.Context, body CustomFormatBulkEdit) (*CustomFormat, error) {
	result := &CustomFormat{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		Put("/api/v3/customformat/bulk")
	if err != nil {
		return nil, fmt.Errorf("sonarr: edit custom formats bulk: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: edit custom formats bulk: %w", err)
	}

	return result, nil
}

// DeleteBulk removes multiple custom formats in a single request.
func (s *CustomFormatService) DeleteBulk(ctx context.Context, body CustomFormatBulkEdit) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		Delete("/api/v3/customformat/bulk")
	if err != nil {
		return fmt.Errorf("sonarr: delete custom formats bulk: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: delete custom formats bulk: %w", err)
	}

	return nil
}
