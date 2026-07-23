package sonarr

import (
	"context"
	"fmt"
)

// IndexerFlagService handles communication with the /indexerflag endpoint.
//
// This is read-only reference data: Sonarr exposes no create/update/delete
// operations for indexer flags.
type IndexerFlagService service

// IndexerFlag is a flag that indexers can attach to a release (e.g. freeleech).
type IndexerFlag struct {
	ID        int    `json:"id"`
	Name      string `json:"name,omitempty"`
	NameLower string `json:"nameLower,omitempty"`
}

// List returns all indexer flags known to Sonarr.
func (s *IndexerFlagService) List(ctx context.Context) ([]IndexerFlag, error) {
	var result []IndexerFlag

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&result).
		Get("/api/v3/indexerflag")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list indexer flags: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list indexer flags: %w", err)
	}

	return result, nil
}
