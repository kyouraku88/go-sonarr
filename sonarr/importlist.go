package sonarr

import (
	"context"
	"fmt"
	"strconv"

	"github.com/go-resty/resty/v2"
)

// ImportListService handles communication with the /importlist endpoints.
type ImportListService service

// ImportListType describes the category of an import list implementation.
type ImportListType string

// ImportListType values.
const (
	ImportListTypeProgram  ImportListType = "program"
	ImportListTypePlex     ImportListType = "plex"
	ImportListTypeTrakt    ImportListType = "trakt"
	ImportListTypeSimkl    ImportListType = "simkl"
	ImportListTypeOther    ImportListType = "other"
	ImportListTypeAdvanced ImportListType = "advanced"
)

// ImportList is a configured external list Sonarr can import series from.
type ImportList struct {
	ID                       int                `json:"id,omitempty"`
	Name                     string             `json:"name,omitempty"`
	Fields                   []Field            `json:"fields,omitempty"`
	ImplementationName       string             `json:"implementationName,omitempty"`
	Implementation           string             `json:"implementation,omitempty"`
	ConfigContract           string             `json:"configContract,omitempty"`
	InfoLink                 string             `json:"infoLink,omitempty"`
	Message                  *ProviderMessage   `json:"message,omitempty"`
	Tags                     []int              `json:"tags,omitempty"`
	Presets                  []ImportList       `json:"presets,omitempty"`
	EnableAutomaticAdd       bool               `json:"enableAutomaticAdd"`
	SearchForMissingEpisodes bool               `json:"searchForMissingEpisodes"`
	ShouldMonitor            MonitorType        `json:"shouldMonitor"`
	MonitorNewItems          NewItemMonitorType `json:"monitorNewItems"`
	RootFolderPath           string             `json:"rootFolderPath,omitempty"`
	QualityProfileID         int                `json:"qualityProfileId"`
	SeriesType               SeriesType         `json:"seriesType"`
	SeasonFolder             bool               `json:"seasonFolder"`
	ListType                 ImportListType     `json:"listType"`
	ListOrder                int                `json:"listOrder"`
	MinRefreshInterval       string             `json:"minRefreshInterval,omitempty"`
}

// ImportListEdit is the request body for ImportListService.Edit and
// ImportListService.DeleteBulk.
type ImportListEdit struct {
	IDs                []int     `json:"ids,omitempty"`
	Tags               []int     `json:"tags,omitempty"`
	ApplyTags          ApplyTags `json:"applyTags,omitempty"`
	EnableAutomaticAdd *bool     `json:"enableAutomaticAdd,omitempty"`
	RootFolderPath     string    `json:"rootFolderPath,omitempty"`
	QualityProfileID   *int      `json:"qualityProfileId,omitempty"`
}

// List returns all configured import lists.
func (s *ImportListService) List(ctx context.Context) ([]ImportList, error) {
	var result []ImportList

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&result).
		Get("/api/v3/importlist")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list import lists: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list import lists: %w", err)
	}

	return result, nil
}

// Get returns a single import list by ID.
func (s *ImportListService) Get(ctx context.Context, id int) (*ImportList, error) {
	result := &ImportList{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Get("/api/v3/importlist/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get import list %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get import list %d: %w", id, err)
	}

	return result, nil
}

// Create adds a new import list.
func (s *ImportListService) Create(ctx context.Context, body ImportList) (*ImportList, error) {
	result := &ImportList{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		Post("/api/v3/importlist")
	if err != nil {
		return nil, fmt.Errorf("sonarr: create import list: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: create import list: %w", err)
	}

	return result, nil
}

// UpdateImportListOption configures ImportListService.Update.
type UpdateImportListOption func(*resty.Request)

// WithImportListForceSave saves the import list even if the test connection fails.
func WithImportListForceSave(v bool) UpdateImportListOption {
	return func(r *resty.Request) {
		r.SetQueryParam("forceSave", strconv.FormatBool(v))
	}
}

// Update replaces an existing import list.
func (s *ImportListService) Update(ctx context.Context, id int, body ImportList, opts ...UpdateImportListOption) (*ImportList, error) {
	result := &ImportList{}

	req := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id))
	for _, o := range opts {
		o(req)
	}

	resp, err := req.Put("/api/v3/importlist/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: update import list %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: update import list %d: %w", id, err)
	}

	return result, nil
}

// Delete removes an import list by ID.
func (s *ImportListService) Delete(ctx context.Context, id int) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetPathParam("id", strconv.Itoa(id)).
		Delete("/api/v3/importlist/{id}")
	if err != nil {
		return fmt.Errorf("sonarr: delete import list %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: delete import list %d: %w", id, err)
	}

	return nil
}

// Schema returns the available import list templates (one per implementation).
func (s *ImportListService) Schema(ctx context.Context) ([]ImportList, error) {
	var result []ImportList

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&result).
		Get("/api/v3/importlist/schema")
	if err != nil {
		return nil, fmt.Errorf("sonarr: import list schema: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: import list schema: %w", err)
	}

	return result, nil
}

// Test validates the given import list configuration without saving it.
func (s *ImportListService) Test(ctx context.Context, body ImportList) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		Post("/api/v3/importlist/test")
	if err != nil {
		return fmt.Errorf("sonarr: test import list: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: test import list: %w", err)
	}

	return nil
}

// TestAll validates all configured import lists.
func (s *ImportListService) TestAll(ctx context.Context) error {
	resp, err := s.client.R().
		SetContext(ctx).
		Post("/api/v3/importlist/testall")
	if err != nil {
		return fmt.Errorf("sonarr: test all import lists: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: test all import lists: %w", err)
	}

	return nil
}

// Action invokes a dynamic provider action (e.g. a form field's dependent options)
// for the given import list configuration.
func (s *ImportListService) Action(ctx context.Context, name string, body ImportList) (*ImportList, error) {
	result := &ImportList{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		SetPathParam("name", name).
		Post("/api/v3/importlist/action/{name}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: import list action %s: %w", name, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: import list action %s: %w", name, err)
	}

	return result, nil
}

// Edit bulk-updates the given import lists.
func (s *ImportListService) Edit(ctx context.Context, body ImportListEdit) (*ImportList, error) {
	result := &ImportList{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		Put("/api/v3/importlist/bulk")
	if err != nil {
		return nil, fmt.Errorf("sonarr: bulk edit import lists: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: bulk edit import lists: %w", err)
	}

	return result, nil
}

// DeleteBulk removes multiple import lists in a single request.
func (s *ImportListService) DeleteBulk(ctx context.Context, body ImportListEdit) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		Delete("/api/v3/importlist/bulk")
	if err != nil {
		return fmt.Errorf("sonarr: bulk delete import lists: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: bulk delete import lists: %w", err)
	}

	return nil
}
