package sonarr

import (
	"context"
	"fmt"
	"strconv"
)

// LanguageProfileService handles communication with the /languageprofile endpoints.
//
// Deprecated: language profiles were removed from Sonarr's UI in favor of
// per-series language selection; the endpoints remain for backwards compatibility.
type LanguageProfileService service

// LanguageProfileItem is a single language's allow state within a LanguageProfile.
type LanguageProfileItem struct {
	ID       int      `json:"id"`
	Language Language `json:"language"`
	Allowed  bool     `json:"allowed"`
}

// LanguageProfile is a named set of allowed languages with an upgrade cutoff.
type LanguageProfile struct {
	ID             int                   `json:"id,omitempty"`
	Name           string                `json:"name"`
	UpgradeAllowed bool                  `json:"upgradeAllowed"`
	Cutoff         Language              `json:"cutoff"`
	Languages      []LanguageProfileItem `json:"languages,omitempty"`
}

// List returns all language profiles.
func (s *LanguageProfileService) List(ctx context.Context) ([]LanguageProfile, error) {
	var result []LanguageProfile

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&result).
		Get("/api/v3/languageprofile")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list language profiles: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list language profiles: %w", err)
	}

	return result, nil
}

// Get returns a single language profile by ID.
func (s *LanguageProfileService) Get(ctx context.Context, id int) (*LanguageProfile, error) {
	result := &LanguageProfile{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Get("/api/v3/languageprofile/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get language profile %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get language profile %d: %w", id, err)
	}

	return result, nil
}

// Create adds a new language profile.
func (s *LanguageProfileService) Create(ctx context.Context, body LanguageProfile) (*LanguageProfile, error) {
	result := &LanguageProfile{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		Post("/api/v3/languageprofile")
	if err != nil {
		return nil, fmt.Errorf("sonarr: create language profile: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: create language profile: %w", err)
	}

	return result, nil
}

// Update replaces an existing language profile.
func (s *LanguageProfileService) Update(ctx context.Context, id int, body LanguageProfile) (*LanguageProfile, error) {
	result := &LanguageProfile{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Put("/api/v3/languageprofile/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: update language profile %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: update language profile %d: %w", id, err)
	}

	return result, nil
}

// Delete removes a language profile by ID.
func (s *LanguageProfileService) Delete(ctx context.Context, id int) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetPathParam("id", strconv.Itoa(id)).
		Delete("/api/v3/languageprofile/{id}")
	if err != nil {
		return fmt.Errorf("sonarr: delete language profile %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: delete language profile %d: %w", id, err)
	}

	return nil
}
