package sonarr

import (
	"context"
	"fmt"
	"strconv"
)

// QualityProfileService handles communication with the /qualityprofile endpoints.
type QualityProfileService service

// QualityProfileQualityItem is a single quality (or group of qualities) within a
// QualityProfile's allowed/cutoff list. Groups nest their member qualities in Items.
type QualityProfileQualityItem struct {
	ID      int                         `json:"id,omitempty"`
	Name    string                      `json:"name,omitempty"`
	Quality *Quality                    `json:"quality,omitempty"`
	Items   []QualityProfileQualityItem `json:"items,omitempty"`
	Allowed bool                        `json:"allowed"`
}

// ProfileFormatItem scores a CustomFormat within a QualityProfile.
type ProfileFormatItem struct {
	ID     int    `json:"id,omitempty"`
	Format int    `json:"format"`
	Name   string `json:"name,omitempty"`
	Score  int    `json:"score"`
}

// QualityProfile controls which qualities Sonarr will grab/upgrade to for a series.
type QualityProfile struct {
	ID                    int                         `json:"id,omitempty"`
	Name                  string                      `json:"name,omitempty"`
	UpgradeAllowed        bool                        `json:"upgradeAllowed"`
	Cutoff                int                         `json:"cutoff"`
	Items                 []QualityProfileQualityItem `json:"items,omitempty"`
	MinFormatScore        int                         `json:"minFormatScore"`
	CutoffFormatScore     int                         `json:"cutoffFormatScore"`
	MinUpgradeFormatScore int                         `json:"minUpgradeFormatScore"`
	FormatItems           []ProfileFormatItem         `json:"formatItems,omitempty"`
}

// List returns all quality profiles.
func (s *QualityProfileService) List(ctx context.Context) ([]QualityProfile, error) {
	var result []QualityProfile

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&result).
		Get("/api/v3/qualityprofile")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list quality profiles: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list quality profiles: %w", err)
	}

	return result, nil
}

// Get returns a single quality profile by ID.
func (s *QualityProfileService) Get(ctx context.Context, id int) (*QualityProfile, error) {
	result := &QualityProfile{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Get("/api/v3/qualityprofile/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get quality profile %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get quality profile %d: %w", id, err)
	}

	return result, nil
}

// Create adds a new quality profile.
func (s *QualityProfileService) Create(ctx context.Context, body QualityProfile) (*QualityProfile, error) {
	result := &QualityProfile{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		Post("/api/v3/qualityprofile")
	if err != nil {
		return nil, fmt.Errorf("sonarr: create quality profile: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: create quality profile: %w", err)
	}

	return result, nil
}

// Update replaces an existing quality profile.
func (s *QualityProfileService) Update(ctx context.Context, id int, body QualityProfile) (*QualityProfile, error) {
	result := &QualityProfile{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Put("/api/v3/qualityprofile/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: update quality profile %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: update quality profile %d: %w", id, err)
	}

	return result, nil
}

// Delete removes a quality profile by ID.
func (s *QualityProfileService) Delete(ctx context.Context, id int) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetPathParam("id", strconv.Itoa(id)).
		Delete("/api/v3/qualityprofile/{id}")
	if err != nil {
		return fmt.Errorf("sonarr: delete quality profile %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: delete quality profile %d: %w", id, err)
	}

	return nil
}

// Schema returns a default QualityProfile template used as a starting point for Create.
func (s *QualityProfileService) Schema(ctx context.Context) (*QualityProfile, error) {
	result := &QualityProfile{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		Get("/api/v3/qualityprofile/schema")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get quality profile schema: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get quality profile schema: %w", err)
	}

	return result, nil
}
