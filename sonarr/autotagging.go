package sonarr

import (
	"context"
	"fmt"
	"strconv"
)

// AutoTaggingService handles communication with the /autotagging endpoints.
type AutoTaggingService service

// AutoTaggingSpecification is a single condition within an AutoTagging rule.
type AutoTaggingSpecification struct {
	ID                 int     `json:"id,omitempty"`
	Name               string  `json:"name,omitempty"`
	Implementation     string  `json:"implementation,omitempty"`
	ImplementationName string  `json:"implementationName,omitempty"`
	Negate             bool    `json:"negate"`
	Required           bool    `json:"required"`
	Fields             []Field `json:"fields,omitempty"`
}

// AutoTagging is a rule that automatically applies tags to series matching its specifications.
type AutoTagging struct {
	ID                      int                        `json:"id,omitempty"`
	Name                    string                     `json:"name,omitempty"`
	RemoveTagsAutomatically bool                       `json:"removeTagsAutomatically"`
	Tags                    []int                      `json:"tags,omitempty"`
	Specifications          []AutoTaggingSpecification `json:"specifications,omitempty"`
}

// List returns all auto-tagging rules.
func (s *AutoTaggingService) List(ctx context.Context) ([]AutoTagging, error) {
	var result []AutoTagging

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&result).
		Get("/api/v3/autotagging")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list auto-tagging rules: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list auto-tagging rules: %w", err)
	}

	return result, nil
}

// Create adds a new auto-tagging rule.
func (s *AutoTaggingService) Create(ctx context.Context, body AutoTagging) (*AutoTagging, error) {
	result := &AutoTagging{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		Post("/api/v3/autotagging")
	if err != nil {
		return nil, fmt.Errorf("sonarr: create auto-tagging rule: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: create auto-tagging rule: %w", err)
	}

	return result, nil
}

// Get returns a single auto-tagging rule by ID.
func (s *AutoTaggingService) Get(ctx context.Context, id int) (*AutoTagging, error) {
	result := &AutoTagging{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Get("/api/v3/autotagging/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get auto-tagging rule %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get auto-tagging rule %d: %w", id, err)
	}

	return result, nil
}

// Update replaces an existing auto-tagging rule.
func (s *AutoTaggingService) Update(ctx context.Context, id int, body AutoTagging) (*AutoTagging, error) {
	result := &AutoTagging{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Put("/api/v3/autotagging/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: update auto-tagging rule %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: update auto-tagging rule %d: %w", id, err)
	}

	return result, nil
}

// Delete removes an auto-tagging rule by ID.
func (s *AutoTaggingService) Delete(ctx context.Context, id int) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetPathParam("id", strconv.Itoa(id)).
		Delete("/api/v3/autotagging/{id}")
	if err != nil {
		return fmt.Errorf("sonarr: delete auto-tagging rule %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: delete auto-tagging rule %d: %w", id, err)
	}

	return nil
}

// Schema returns the available auto-tagging specification implementations and their fields.
func (s *AutoTaggingService) Schema(ctx context.Context) ([]AutoTaggingSpecification, error) {
	var result []AutoTaggingSpecification

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&result).
		Get("/api/v3/autotagging/schema")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get auto-tagging schema: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get auto-tagging schema: %w", err)
	}

	return result, nil
}
