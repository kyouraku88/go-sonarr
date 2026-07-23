package sonarr

import (
	"context"
	"fmt"
	"strconv"
)

// TagService handles communication with the /tag and /tag/detail endpoints.
type TagService service

// Tag is a label that can be attached to series, indexers, download clients, etc.
type Tag struct {
	ID    int    `json:"id,omitempty"`
	Label string `json:"label,omitempty"`
}

// TagDetails is a Tag along with the IDs of every resource referencing it.
type TagDetails struct {
	ID                int    `json:"id,omitempty"`
	Label             string `json:"label,omitempty"`
	DelayProfileIDs   []int  `json:"delayProfileIds,omitempty"`
	ImportListIDs     []int  `json:"importListIds,omitempty"`
	NotificationIDs   []int  `json:"notificationIds,omitempty"`
	RestrictionIDs    []int  `json:"restrictionIds,omitempty"`
	IndexerIDs        []int  `json:"indexerIds,omitempty"`
	DownloadClientIDs []int  `json:"downloadClientIds,omitempty"`
	AutoTagIDs        []int  `json:"autoTagIds,omitempty"`
	SeriesIDs         []int  `json:"seriesIds,omitempty"`
}

// List returns all tags.
func (s *TagService) List(ctx context.Context) ([]Tag, error) {
	var result []Tag

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&result).
		Get("/api/v3/tag")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list tags: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list tags: %w", err)
	}

	return result, nil
}

// Get returns a single tag by ID.
func (s *TagService) Get(ctx context.Context, id int) (*Tag, error) {
	result := &Tag{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Get("/api/v3/tag/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get tag %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get tag %d: %w", id, err)
	}

	return result, nil
}

// Create adds a new tag.
func (s *TagService) Create(ctx context.Context, body Tag) (*Tag, error) {
	result := &Tag{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		Post("/api/v3/tag")
	if err != nil {
		return nil, fmt.Errorf("sonarr: create tag: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: create tag: %w", err)
	}

	return result, nil
}

// Update replaces an existing tag.
func (s *TagService) Update(ctx context.Context, id int, body Tag) (*Tag, error) {
	result := &Tag{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Put("/api/v3/tag/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: update tag %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: update tag %d: %w", id, err)
	}

	return result, nil
}

// Delete removes a tag by ID.
func (s *TagService) Delete(ctx context.Context, id int) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetPathParam("id", strconv.Itoa(id)).
		Delete("/api/v3/tag/{id}")
	if err != nil {
		return fmt.Errorf("sonarr: delete tag %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: delete tag %d: %w", id, err)
	}

	return nil
}

// ListDetails returns all tags along with the IDs of every resource referencing them.
func (s *TagService) ListDetails(ctx context.Context) ([]TagDetails, error) {
	var result []TagDetails

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&result).
		Get("/api/v3/tag/detail")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list tag details: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list tag details: %w", err)
	}

	return result, nil
}

// GetDetails returns a single tag, along with the IDs of every resource referencing it, by ID.
func (s *TagService) GetDetails(ctx context.Context, id int) (*TagDetails, error) {
	result := &TagDetails{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Get("/api/v3/tag/detail/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get tag details %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get tag details %d: %w", id, err)
	}

	return result, nil
}
