package sonarr

import (
	"context"
	"fmt"
	"strconv"
)

// ReleaseProfileService handles communication with the /releaseprofile endpoints.
type ReleaseProfileService service

// ReleaseProfile controls which release terms are required/ignored when
// grabbing episodes, optionally scoped to a single indexer.
type ReleaseProfile struct {
	ID        int      `json:"id,omitempty"`
	Name      string   `json:"name,omitempty"`
	Enabled   bool     `json:"enabled"`
	Required  []string `json:"required,omitempty"`
	Ignored   []string `json:"ignored,omitempty"`
	IndexerID int      `json:"indexerId"`
	Tags      []int    `json:"tags,omitempty"`
}

// List returns all release profiles.
func (s *ReleaseProfileService) List(ctx context.Context) ([]ReleaseProfile, error) {
	var result []ReleaseProfile

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&result).
		Get("/api/v3/releaseprofile")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list release profiles: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list release profiles: %w", err)
	}

	return result, nil
}

// Get returns a single release profile by ID.
func (s *ReleaseProfileService) Get(ctx context.Context, id int) (*ReleaseProfile, error) {
	result := &ReleaseProfile{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Get("/api/v3/releaseprofile/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get release profile %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get release profile %d: %w", id, err)
	}

	return result, nil
}

// Create adds a new release profile.
func (s *ReleaseProfileService) Create(ctx context.Context, body ReleaseProfile) (*ReleaseProfile, error) {
	result := &ReleaseProfile{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		Post("/api/v3/releaseprofile")
	if err != nil {
		return nil, fmt.Errorf("sonarr: create release profile: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: create release profile: %w", err)
	}

	return result, nil
}

// Update replaces an existing release profile.
func (s *ReleaseProfileService) Update(ctx context.Context, id int, body ReleaseProfile) (*ReleaseProfile, error) {
	result := &ReleaseProfile{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Put("/api/v3/releaseprofile/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: update release profile %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: update release profile %d: %w", id, err)
	}

	return result, nil
}

// Delete removes a release profile by ID.
func (s *ReleaseProfileService) Delete(ctx context.Context, id int) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetPathParam("id", strconv.Itoa(id)).
		Delete("/api/v3/releaseprofile/{id}")
	if err != nil {
		return fmt.Errorf("sonarr: delete release profile %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: delete release profile %d: %w", id, err)
	}

	return nil
}
