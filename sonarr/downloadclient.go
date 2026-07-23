package sonarr

import (
	"context"
	"fmt"
	"strconv"

	"github.com/go-resty/resty/v2"
)

// DownloadClientService handles communication with the /downloadclient endpoints.
type DownloadClientService service

// ProviderMessageType is the severity of a ProviderMessage.
type ProviderMessageType string

// ProviderMessageType values.
const (
	ProviderMessageInfo    ProviderMessageType = "info"
	ProviderMessageWarning ProviderMessageType = "warning"
	ProviderMessageError   ProviderMessageType = "error"
)

// ProviderMessage is an informational/warning/error message attached to a provider
// (download client, import list, indexer, metadata, or notification) configuration.
type ProviderMessage struct {
	Message string              `json:"message,omitempty"`
	Type    ProviderMessageType `json:"type,omitempty"`
}

// DownloadClient is a configured download client (e.g. qBittorrent, SABnzbd).
type DownloadClient struct {
	ID                       int              `json:"id,omitempty"`
	Name                     string           `json:"name,omitempty"`
	Fields                   []Field          `json:"fields,omitempty"`
	ImplementationName       string           `json:"implementationName,omitempty"`
	Implementation           string           `json:"implementation,omitempty"`
	ConfigContract           string           `json:"configContract,omitempty"`
	InfoLink                 string           `json:"infoLink,omitempty"`
	Message                  *ProviderMessage `json:"message,omitempty"`
	Tags                     []int            `json:"tags,omitempty"`
	Presets                  []DownloadClient `json:"presets,omitempty"`
	Enable                   bool             `json:"enable"`
	Protocol                 DownloadProtocol `json:"protocol"`
	Priority                 int              `json:"priority"`
	RemoveCompletedDownloads bool             `json:"removeCompletedDownloads"`
	RemoveFailedDownloads    bool             `json:"removeFailedDownloads"`
}

// DownloadClientEdit is the request body for DownloadClientService.Edit and
// DownloadClientService.DeleteBulk.
type DownloadClientEdit struct {
	IDs                      []int     `json:"ids,omitempty"`
	Tags                     []int     `json:"tags,omitempty"`
	ApplyTags                ApplyTags `json:"applyTags,omitempty"`
	Enable                   *bool     `json:"enable,omitempty"`
	Priority                 *int      `json:"priority,omitempty"`
	RemoveCompletedDownloads *bool     `json:"removeCompletedDownloads,omitempty"`
	RemoveFailedDownloads    *bool     `json:"removeFailedDownloads,omitempty"`
}

// List returns all configured download clients.
func (s *DownloadClientService) List(ctx context.Context) ([]DownloadClient, error) {
	var result []DownloadClient

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&result).
		Get("/api/v3/downloadclient")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list download clients: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list download clients: %w", err)
	}

	return result, nil
}

// Get returns a single download client by ID.
func (s *DownloadClientService) Get(ctx context.Context, id int) (*DownloadClient, error) {
	result := &DownloadClient{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Get("/api/v3/downloadclient/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get download client %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get download client %d: %w", id, err)
	}

	return result, nil
}

// Create adds a new download client.
func (s *DownloadClientService) Create(ctx context.Context, body DownloadClient) (*DownloadClient, error) {
	result := &DownloadClient{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		Post("/api/v3/downloadclient")
	if err != nil {
		return nil, fmt.Errorf("sonarr: create download client: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: create download client: %w", err)
	}

	return result, nil
}

// UpdateDownloadClientOption configures DownloadClientService.Update.
type UpdateDownloadClientOption func(*resty.Request)

// WithDownloadClientForceSave saves the download client even if the test connection fails.
func WithDownloadClientForceSave(v bool) UpdateDownloadClientOption {
	return func(r *resty.Request) {
		r.SetQueryParam("forceSave", strconv.FormatBool(v))
	}
}

// Update replaces an existing download client.
func (s *DownloadClientService) Update(ctx context.Context, id int, body DownloadClient, opts ...UpdateDownloadClientOption) (*DownloadClient, error) {
	result := &DownloadClient{}

	req := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id))
	for _, o := range opts {
		o(req)
	}

	resp, err := req.Put("/api/v3/downloadclient/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: update download client %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: update download client %d: %w", id, err)
	}

	return result, nil
}

// Delete removes a download client by ID.
func (s *DownloadClientService) Delete(ctx context.Context, id int) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetPathParam("id", strconv.Itoa(id)).
		Delete("/api/v3/downloadclient/{id}")
	if err != nil {
		return fmt.Errorf("sonarr: delete download client %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: delete download client %d: %w", id, err)
	}

	return nil
}

// Schema returns the available download client templates (one per implementation).
func (s *DownloadClientService) Schema(ctx context.Context) ([]DownloadClient, error) {
	var result []DownloadClient

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&result).
		Get("/api/v3/downloadclient/schema")
	if err != nil {
		return nil, fmt.Errorf("sonarr: download client schema: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: download client schema: %w", err)
	}

	return result, nil
}

// Test validates the given download client configuration without saving it.
func (s *DownloadClientService) Test(ctx context.Context, body DownloadClient) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		Post("/api/v3/downloadclient/test")
	if err != nil {
		return fmt.Errorf("sonarr: test download client: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: test download client: %w", err)
	}

	return nil
}

// TestAll validates all configured download clients.
func (s *DownloadClientService) TestAll(ctx context.Context) error {
	resp, err := s.client.R().
		SetContext(ctx).
		Post("/api/v3/downloadclient/testall")
	if err != nil {
		return fmt.Errorf("sonarr: test all download clients: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: test all download clients: %w", err)
	}

	return nil
}

// Action invokes a dynamic provider action (e.g. a form field's dependent options)
// for the given download client configuration.
func (s *DownloadClientService) Action(ctx context.Context, name string, body DownloadClient) (*DownloadClient, error) {
	result := &DownloadClient{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		SetPathParam("name", name).
		Post("/api/v3/downloadclient/action/{name}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: download client action %s: %w", name, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: download client action %s: %w", name, err)
	}

	return result, nil
}

// Edit bulk-updates the given download clients.
func (s *DownloadClientService) Edit(ctx context.Context, body DownloadClientEdit) (*DownloadClient, error) {
	result := &DownloadClient{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		Put("/api/v3/downloadclient/bulk")
	if err != nil {
		return nil, fmt.Errorf("sonarr: bulk edit download clients: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: bulk edit download clients: %w", err)
	}

	return result, nil
}

// DeleteBulk removes multiple download clients in a single request.
func (s *DownloadClientService) DeleteBulk(ctx context.Context, body DownloadClientEdit) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		Delete("/api/v3/downloadclient/bulk")
	if err != nil {
		return fmt.Errorf("sonarr: bulk delete download clients: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: bulk delete download clients: %w", err)
	}

	return nil
}
