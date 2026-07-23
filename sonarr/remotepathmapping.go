package sonarr

import (
	"context"
	"fmt"
	"strconv"
)

// RemotePathMappingService handles communication with the /remotepathmapping endpoints.
type RemotePathMappingService service

// RemotePathMapping maps a remote download client's path to a local path Sonarr can access.
type RemotePathMapping struct {
	ID         int    `json:"id,omitempty"`
	Host       string `json:"host,omitempty"`
	RemotePath string `json:"remotePath,omitempty"`
	LocalPath  string `json:"localPath,omitempty"`
}

// List returns all remote path mappings.
func (s *RemotePathMappingService) List(ctx context.Context) ([]RemotePathMapping, error) {
	var result []RemotePathMapping

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&result).
		Get("/api/v3/remotepathmapping")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list remote path mappings: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list remote path mappings: %w", err)
	}

	return result, nil
}

// Get returns a single remote path mapping by ID.
func (s *RemotePathMappingService) Get(ctx context.Context, id int) (*RemotePathMapping, error) {
	result := &RemotePathMapping{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Get("/api/v3/remotepathmapping/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get remote path mapping %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get remote path mapping %d: %w", id, err)
	}

	return result, nil
}

// Create adds a new remote path mapping.
func (s *RemotePathMappingService) Create(ctx context.Context, body RemotePathMapping) (*RemotePathMapping, error) {
	result := &RemotePathMapping{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		Post("/api/v3/remotepathmapping")
	if err != nil {
		return nil, fmt.Errorf("sonarr: create remote path mapping: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: create remote path mapping: %w", err)
	}

	return result, nil
}

// Update replaces an existing remote path mapping.
func (s *RemotePathMappingService) Update(ctx context.Context, id int, body RemotePathMapping) (*RemotePathMapping, error) {
	result := &RemotePathMapping{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Put("/api/v3/remotepathmapping/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: update remote path mapping %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: update remote path mapping %d: %w", id, err)
	}

	return result, nil
}

// Delete removes a remote path mapping by ID.
func (s *RemotePathMappingService) Delete(ctx context.Context, id int) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetPathParam("id", strconv.Itoa(id)).
		Delete("/api/v3/remotepathmapping/{id}")
	if err != nil {
		return fmt.Errorf("sonarr: delete remote path mapping %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: delete remote path mapping %d: %w", id, err)
	}

	return nil
}
