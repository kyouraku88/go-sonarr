package sonarr

import (
	"context"
	"fmt"
	"strconv"
)

// LanguageService handles communication with the /language endpoints.
//
// It operates on the shared Language type declared in sonarr.go.
type LanguageService service

// List returns all languages known to Sonarr.
func (s *LanguageService) List(ctx context.Context) ([]Language, error) {
	var result []Language

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&result).
		Get("/api/v3/language")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list languages: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list languages: %w", err)
	}

	return result, nil
}

// Get returns a single language by ID.
func (s *LanguageService) Get(ctx context.Context, id int) (*Language, error) {
	result := &Language{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Get("/api/v3/language/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get language %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get language %d: %w", id, err)
	}

	return result, nil
}
