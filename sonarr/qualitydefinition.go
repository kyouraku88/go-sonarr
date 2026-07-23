package sonarr

import (
	"context"
	"fmt"
	"strconv"
)

// QualityDefinitionService handles communication with the /qualitydefinition endpoints.
type QualityDefinitionService service

// QualityDefinition is the size/weight configuration for a single Quality level.
type QualityDefinition struct {
	ID            int      `json:"id"`
	Quality       Quality  `json:"quality"`
	Title         string   `json:"title,omitempty"`
	Weight        int      `json:"weight"`
	MinSize       *float64 `json:"minSize,omitempty"`
	MaxSize       *float64 `json:"maxSize,omitempty"`
	PreferredSize *float64 `json:"preferredSize,omitempty"`
}

// QualityDefinitionLimits describes the allowed min/max size range for quality definitions.
type QualityDefinitionLimits struct {
	Min int `json:"min"`
	Max int `json:"max"`
}

// List returns all quality definitions.
func (s *QualityDefinitionService) List(ctx context.Context) ([]QualityDefinition, error) {
	var result []QualityDefinition

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&result).
		Get("/api/v3/qualitydefinition")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list quality definitions: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list quality definitions: %w", err)
	}

	return result, nil
}

// Get returns a single quality definition by ID.
func (s *QualityDefinitionService) Get(ctx context.Context, id int) (*QualityDefinition, error) {
	result := &QualityDefinition{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Get("/api/v3/qualitydefinition/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get quality definition %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get quality definition %d: %w", id, err)
	}

	return result, nil
}

// Update replaces a single quality definition.
func (s *QualityDefinitionService) Update(ctx context.Context, id int, body QualityDefinition) (*QualityDefinition, error) {
	result := &QualityDefinition{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Put("/api/v3/qualitydefinition/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: update quality definition %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: update quality definition %d: %w", id, err)
	}

	return result, nil
}

// UpdateBulk replaces multiple quality definitions in a single request.
func (s *QualityDefinitionService) UpdateBulk(ctx context.Context, body []QualityDefinition) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		Put("/api/v3/qualitydefinition/update")
	if err != nil {
		return fmt.Errorf("sonarr: update quality definitions: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: update quality definitions: %w", err)
	}

	return nil
}

// Limits returns the allowed min/max size range for quality definitions.
func (s *QualityDefinitionService) Limits(ctx context.Context) (*QualityDefinitionLimits, error) {
	result := &QualityDefinitionLimits{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		Get("/api/v3/qualitydefinition/limits")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get quality definition limits: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get quality definition limits: %w", err)
	}

	return result, nil
}
