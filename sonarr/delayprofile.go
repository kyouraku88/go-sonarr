package sonarr

import (
	"context"
	"fmt"
	"strconv"

	"github.com/go-resty/resty/v2"
)

// DelayProfileService handles communication with the /delayprofile endpoints.
type DelayProfileService service

// DelayProfile controls how long Sonarr waits before grabbing a release, to allow
// better releases a chance to appear first.
type DelayProfile struct {
	ID                             int              `json:"id,omitempty"`
	EnableUsenet                   bool             `json:"enableUsenet"`
	EnableTorrent                  bool             `json:"enableTorrent"`
	PreferredProtocol              DownloadProtocol `json:"preferredProtocol"`
	UsenetDelay                    int              `json:"usenetDelay"`
	TorrentDelay                   int              `json:"torrentDelay"`
	BypassIfHighestQuality         bool             `json:"bypassIfHighestQuality"`
	BypassIfAboveCustomFormatScore bool             `json:"bypassIfAboveCustomFormatScore"`
	MinimumCustomFormatScore       int              `json:"minimumCustomFormatScore"`
	Order                          int              `json:"order"`
	Tags                           []int            `json:"tags,omitempty"`
}

// List returns all delay profiles.
func (s *DelayProfileService) List(ctx context.Context) ([]DelayProfile, error) {
	var result []DelayProfile

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&result).
		Get("/api/v3/delayprofile")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list delay profiles: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list delay profiles: %w", err)
	}

	return result, nil
}

// Create adds a new delay profile.
func (s *DelayProfileService) Create(ctx context.Context, body DelayProfile) (*DelayProfile, error) {
	result := &DelayProfile{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		Post("/api/v3/delayprofile")
	if err != nil {
		return nil, fmt.Errorf("sonarr: create delay profile: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: create delay profile: %w", err)
	}

	return result, nil
}

// Get returns a single delay profile by ID.
func (s *DelayProfileService) Get(ctx context.Context, id int) (*DelayProfile, error) {
	result := &DelayProfile{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Get("/api/v3/delayprofile/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get delay profile %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get delay profile %d: %w", id, err)
	}

	return result, nil
}

// Update replaces an existing delay profile.
func (s *DelayProfileService) Update(ctx context.Context, id int, body DelayProfile) (*DelayProfile, error) {
	result := &DelayProfile{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Put("/api/v3/delayprofile/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: update delay profile %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: update delay profile %d: %w", id, err)
	}

	return result, nil
}

// Delete removes a delay profile by ID.
func (s *DelayProfileService) Delete(ctx context.Context, id int) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetPathParam("id", strconv.Itoa(id)).
		Delete("/api/v3/delayprofile/{id}")
	if err != nil {
		return fmt.Errorf("sonarr: delete delay profile %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: delete delay profile %d: %w", id, err)
	}

	return nil
}

// ReorderDelayProfileOption configures DelayProfileService.Reorder.
type ReorderDelayProfileOption func(*resty.Request)

// WithDelayProfileAfter positions the reordered delay profile after the given
// profile ID.
func WithDelayProfileAfter(afterID int) ReorderDelayProfileOption {
	return func(r *resty.Request) {
		r.SetQueryParam("after", strconv.Itoa(afterID))
	}
}

// Reorder moves a delay profile to a new position, optionally after another
// profile (see WithDelayProfileAfter).
func (s *DelayProfileService) Reorder(ctx context.Context, id int, opts ...ReorderDelayProfileOption) ([]DelayProfile, error) {
	var result []DelayProfile

	req := s.client.R().
		SetContext(ctx).
		SetResult(&result).
		SetPathParam("id", strconv.Itoa(id))
	for _, o := range opts {
		o(req)
	}

	resp, err := req.Put("/api/v3/delayprofile/reorder/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: reorder delay profile %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: reorder delay profile %d: %w", id, err)
	}

	return result, nil
}
