package sonarr

import (
	"context"
	"fmt"
	"strconv"
)

// LocalizationService handles communication with the /localization endpoints.
type LocalizationService service

// Localization holds the translation strings for the currently configured UI language.
type Localization struct {
	ID      int               `json:"id"`
	Strings map[string]string `json:"strings,omitempty"`
}

// LocalizationLanguage identifies the current localization language.
type LocalizationLanguage struct {
	Identifier string `json:"identifier,omitempty"`
}

// Get returns the current localization strings.
func (s *LocalizationService) Get(ctx context.Context) (*Localization, error) {
	result := &Localization{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		Get("/api/v3/localization")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get localization: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get localization: %w", err)
	}

	return result, nil
}

// GetByID returns the localization strings for the given resource ID.
func (s *LocalizationService) GetByID(ctx context.Context, id int) (*Localization, error) {
	result := &Localization{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Get("/api/v3/localization/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get localization %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get localization %d: %w", id, err)
	}

	return result, nil
}

// Language returns the identifier of the currently configured localization language.
func (s *LocalizationService) Language(ctx context.Context) (*LocalizationLanguage, error) {
	result := &LocalizationLanguage{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		Get("/api/v3/localization/language")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get localization language: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get localization language: %w", err)
	}

	return result, nil
}
