package sonarr

import (
	"context"
	"fmt"
	"strconv"

	"github.com/go-resty/resty/v2"
)

// MetadataService handles communication with the /metadata endpoints.
type MetadataService service

// Metadata is a configured metadata writer (e.g. Kodi/XBMC, Roksbox).
type Metadata struct {
	ID                 int              `json:"id,omitempty"`
	Name               string           `json:"name,omitempty"`
	Fields             []Field          `json:"fields,omitempty"`
	ImplementationName string           `json:"implementationName,omitempty"`
	Implementation     string           `json:"implementation,omitempty"`
	ConfigContract     string           `json:"configContract,omitempty"`
	InfoLink           string           `json:"infoLink,omitempty"`
	Message            *ProviderMessage `json:"message,omitempty"`
	Tags               []int            `json:"tags,omitempty"`
	Presets            []Metadata       `json:"presets,omitempty"`
	Enable             bool             `json:"enable"`
}

// List returns all configured metadata consumers.
func (s *MetadataService) List(ctx context.Context) ([]Metadata, error) {
	var result []Metadata

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&result).
		Get("/api/v3/metadata")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list metadata: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list metadata: %w", err)
	}

	return result, nil
}

// Get returns a single metadata consumer by ID.
func (s *MetadataService) Get(ctx context.Context, id int) (*Metadata, error) {
	result := &Metadata{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Get("/api/v3/metadata/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get metadata %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get metadata %d: %w", id, err)
	}

	return result, nil
}

// Create adds a new metadata consumer.
func (s *MetadataService) Create(ctx context.Context, body Metadata) (*Metadata, error) {
	result := &Metadata{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		Post("/api/v3/metadata")
	if err != nil {
		return nil, fmt.Errorf("sonarr: create metadata: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: create metadata: %w", err)
	}

	return result, nil
}

// UpdateMetadataOption configures MetadataService.Update.
type UpdateMetadataOption func(*resty.Request)

// WithMetadataForceSave saves the metadata consumer even if the test connection fails.
func WithMetadataForceSave(v bool) UpdateMetadataOption {
	return func(r *resty.Request) {
		r.SetQueryParam("forceSave", strconv.FormatBool(v))
	}
}

// Update replaces an existing metadata consumer.
func (s *MetadataService) Update(ctx context.Context, id int, body Metadata, opts ...UpdateMetadataOption) (*Metadata, error) {
	result := &Metadata{}

	req := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id))
	for _, o := range opts {
		o(req)
	}

	resp, err := req.Put("/api/v3/metadata/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: update metadata %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: update metadata %d: %w", id, err)
	}

	return result, nil
}

// Delete removes a metadata consumer by ID.
func (s *MetadataService) Delete(ctx context.Context, id int) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetPathParam("id", strconv.Itoa(id)).
		Delete("/api/v3/metadata/{id}")
	if err != nil {
		return fmt.Errorf("sonarr: delete metadata %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: delete metadata %d: %w", id, err)
	}

	return nil
}

// Schema returns the available metadata templates (one per implementation).
func (s *MetadataService) Schema(ctx context.Context) ([]Metadata, error) {
	var result []Metadata

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&result).
		Get("/api/v3/metadata/schema")
	if err != nil {
		return nil, fmt.Errorf("sonarr: metadata schema: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: metadata schema: %w", err)
	}

	return result, nil
}

// Test validates the given metadata consumer configuration without saving it.
func (s *MetadataService) Test(ctx context.Context, body Metadata) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		Post("/api/v3/metadata/test")
	if err != nil {
		return fmt.Errorf("sonarr: test metadata: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: test metadata: %w", err)
	}

	return nil
}

// TestAll validates all configured metadata consumers.
func (s *MetadataService) TestAll(ctx context.Context) error {
	resp, err := s.client.R().
		SetContext(ctx).
		Post("/api/v3/metadata/testall")
	if err != nil {
		return fmt.Errorf("sonarr: test all metadata: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: test all metadata: %w", err)
	}

	return nil
}

// Action invokes a dynamic provider action (e.g. a form field's dependent options)
// for the given metadata consumer configuration.
func (s *MetadataService) Action(ctx context.Context, name string, body Metadata) (*Metadata, error) {
	result := &Metadata{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		SetPathParam("name", name).
		Post("/api/v3/metadata/action/{name}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: metadata action %s: %w", name, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: metadata action %s: %w", name, err)
	}

	return result, nil
}
