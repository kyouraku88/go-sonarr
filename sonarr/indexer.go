package sonarr

import (
	"context"
	"fmt"
	"strconv"

	"github.com/go-resty/resty/v2"
)

// IndexerService handles communication with the /indexer endpoints.
type IndexerService service

// Indexer is a configured indexer (e.g. an NZB or torrent search provider).
type Indexer struct {
	ID                                  int              `json:"id,omitempty"`
	Name                                string           `json:"name,omitempty"`
	Fields                              []Field          `json:"fields,omitempty"`
	ImplementationName                  string           `json:"implementationName,omitempty"`
	Implementation                      string           `json:"implementation,omitempty"`
	ConfigContract                      string           `json:"configContract,omitempty"`
	InfoLink                            string           `json:"infoLink,omitempty"`
	Message                             *ProviderMessage `json:"message,omitempty"`
	Tags                                []int            `json:"tags,omitempty"`
	Presets                             []Indexer        `json:"presets,omitempty"`
	EnableRss                           bool             `json:"enableRss"`
	EnableAutomaticSearch               bool             `json:"enableAutomaticSearch"`
	EnableInteractiveSearch             bool             `json:"enableInteractiveSearch"`
	SupportsRss                         bool             `json:"supportsRss"`
	SupportsSearch                      bool             `json:"supportsSearch"`
	Protocol                            DownloadProtocol `json:"protocol"`
	Priority                            int              `json:"priority"`
	SeasonSearchMaximumSingleEpisodeAge int              `json:"seasonSearchMaximumSingleEpisodeAge"`
	DownloadClientID                    int              `json:"downloadClientId"`
}

// IndexerEdit is the request body for IndexerService.Edit and IndexerService.DeleteBulk.
type IndexerEdit struct {
	IDs                     []int     `json:"ids,omitempty"`
	Tags                    []int     `json:"tags,omitempty"`
	ApplyTags               ApplyTags `json:"applyTags,omitempty"`
	EnableRss               *bool     `json:"enableRss,omitempty"`
	EnableAutomaticSearch   *bool     `json:"enableAutomaticSearch,omitempty"`
	EnableInteractiveSearch *bool     `json:"enableInteractiveSearch,omitempty"`
	Priority                *int      `json:"priority,omitempty"`
}

// List returns all configured indexers.
func (s *IndexerService) List(ctx context.Context) ([]Indexer, error) {
	var result []Indexer

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&result).
		Get("/api/v3/indexer")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list indexers: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list indexers: %w", err)
	}

	return result, nil
}

// Get returns a single indexer by ID.
func (s *IndexerService) Get(ctx context.Context, id int) (*Indexer, error) {
	result := &Indexer{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Get("/api/v3/indexer/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get indexer %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get indexer %d: %w", id, err)
	}

	return result, nil
}

// Create adds a new indexer.
func (s *IndexerService) Create(ctx context.Context, body Indexer) (*Indexer, error) {
	result := &Indexer{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		Post("/api/v3/indexer")
	if err != nil {
		return nil, fmt.Errorf("sonarr: create indexer: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: create indexer: %w", err)
	}

	return result, nil
}

// UpdateIndexerOption configures IndexerService.Update.
type UpdateIndexerOption func(*resty.Request)

// WithIndexerForceSave saves the indexer even if the test connection fails.
func WithIndexerForceSave(v bool) UpdateIndexerOption {
	return func(r *resty.Request) {
		r.SetQueryParam("forceSave", strconv.FormatBool(v))
	}
}

// Update replaces an existing indexer.
func (s *IndexerService) Update(ctx context.Context, id int, body Indexer, opts ...UpdateIndexerOption) (*Indexer, error) {
	result := &Indexer{}

	req := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id))
	for _, o := range opts {
		o(req)
	}

	resp, err := req.Put("/api/v3/indexer/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: update indexer %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: update indexer %d: %w", id, err)
	}

	return result, nil
}

// Delete removes an indexer by ID.
func (s *IndexerService) Delete(ctx context.Context, id int) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetPathParam("id", strconv.Itoa(id)).
		Delete("/api/v3/indexer/{id}")
	if err != nil {
		return fmt.Errorf("sonarr: delete indexer %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: delete indexer %d: %w", id, err)
	}

	return nil
}

// Schema returns the available indexer templates (one per implementation).
func (s *IndexerService) Schema(ctx context.Context) ([]Indexer, error) {
	var result []Indexer

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&result).
		Get("/api/v3/indexer/schema")
	if err != nil {
		return nil, fmt.Errorf("sonarr: indexer schema: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: indexer schema: %w", err)
	}

	return result, nil
}

// Test validates the given indexer configuration without saving it.
func (s *IndexerService) Test(ctx context.Context, body Indexer) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		Post("/api/v3/indexer/test")
	if err != nil {
		return fmt.Errorf("sonarr: test indexer: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: test indexer: %w", err)
	}

	return nil
}

// TestAll validates all configured indexers.
func (s *IndexerService) TestAll(ctx context.Context) error {
	resp, err := s.client.R().
		SetContext(ctx).
		Post("/api/v3/indexer/testall")
	if err != nil {
		return fmt.Errorf("sonarr: test all indexers: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: test all indexers: %w", err)
	}

	return nil
}

// Action invokes a dynamic provider action (e.g. a form field's dependent options)
// for the given indexer configuration.
func (s *IndexerService) Action(ctx context.Context, name string, body Indexer) (*Indexer, error) {
	result := &Indexer{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		SetPathParam("name", name).
		Post("/api/v3/indexer/action/{name}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: indexer action %s: %w", name, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: indexer action %s: %w", name, err)
	}

	return result, nil
}

// Edit bulk-updates the given indexers.
func (s *IndexerService) Edit(ctx context.Context, body IndexerEdit) (*Indexer, error) {
	result := &Indexer{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		Put("/api/v3/indexer/bulk")
	if err != nil {
		return nil, fmt.Errorf("sonarr: bulk edit indexers: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: bulk edit indexers: %w", err)
	}

	return result, nil
}

// DeleteBulk removes multiple indexers in a single request.
func (s *IndexerService) DeleteBulk(ctx context.Context, body IndexerEdit) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		Delete("/api/v3/indexer/bulk")
	if err != nil {
		return fmt.Errorf("sonarr: bulk delete indexers: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: bulk delete indexers: %w", err)
	}

	return nil
}
