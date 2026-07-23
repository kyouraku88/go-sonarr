package sonarr

import (
	"context"
	"fmt"
	"strconv"
)

// RootFolderService handles communication with the /rootfolder endpoints.
type RootFolderService service

// UnmappedFolder is a folder on disk under a root folder that isn't yet
// associated with a series.
type UnmappedFolder struct {
	Name         string `json:"name,omitempty"`
	Path         string `json:"path,omitempty"`
	RelativePath string `json:"relativePath,omitempty"`
}

// RootFolder is a base directory Sonarr can add/import series into.
type RootFolder struct {
	ID              int              `json:"id,omitempty"`
	Path            string           `json:"path,omitempty"`
	Accessible      bool             `json:"accessible"`
	FreeSpace       *int64           `json:"freeSpace,omitempty"`
	UnmappedFolders []UnmappedFolder `json:"unmappedFolders,omitempty"`
}

// List returns all root folders.
func (s *RootFolderService) List(ctx context.Context) ([]RootFolder, error) {
	var result []RootFolder

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&result).
		Get("/api/v3/rootfolder")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list root folders: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list root folders: %w", err)
	}

	return result, nil
}

// Get returns a single root folder by ID.
func (s *RootFolderService) Get(ctx context.Context, id int) (*RootFolder, error) {
	result := &RootFolder{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Get("/api/v3/rootfolder/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get root folder %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get root folder %d: %w", id, err)
	}

	return result, nil
}

// Create adds a new root folder.
func (s *RootFolderService) Create(ctx context.Context, body RootFolder) (*RootFolder, error) {
	result := &RootFolder{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		Post("/api/v3/rootfolder")
	if err != nil {
		return nil, fmt.Errorf("sonarr: create root folder: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: create root folder: %w", err)
	}

	return result, nil
}

// Delete removes a root folder by ID.
func (s *RootFolderService) Delete(ctx context.Context, id int) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetPathParam("id", strconv.Itoa(id)).
		Delete("/api/v3/rootfolder/{id}")
	if err != nil {
		return fmt.Errorf("sonarr: delete root folder %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: delete root folder %d: %w", id, err)
	}

	return nil
}
