package sonarr

import (
	"context"
	"fmt"
	"strconv"

	"github.com/go-resty/resty/v2"
)

// NotificationService handles communication with the /notification endpoints.
type NotificationService service

// Notification is a configured notification connection (e.g. Discord, Slack, email).
type Notification struct {
	ID                                    int              `json:"id,omitempty"`
	Name                                  string           `json:"name,omitempty"`
	Fields                                []Field          `json:"fields,omitempty"`
	ImplementationName                    string           `json:"implementationName,omitempty"`
	Implementation                        string           `json:"implementation,omitempty"`
	ConfigContract                        string           `json:"configContract,omitempty"`
	InfoLink                              string           `json:"infoLink,omitempty"`
	Message                               *ProviderMessage `json:"message,omitempty"`
	Tags                                  []int            `json:"tags,omitempty"`
	Presets                               []Notification   `json:"presets,omitempty"`
	Link                                  string           `json:"link,omitempty"`
	OnGrab                                bool             `json:"onGrab"`
	OnDownload                            bool             `json:"onDownload"`
	OnUpgrade                             bool             `json:"onUpgrade"`
	OnImportComplete                      bool             `json:"onImportComplete"`
	OnRename                              bool             `json:"onRename"`
	OnSeriesAdd                           bool             `json:"onSeriesAdd"`
	OnSeriesDelete                        bool             `json:"onSeriesDelete"`
	OnEpisodeFileDelete                   bool             `json:"onEpisodeFileDelete"`
	OnEpisodeFileDeleteForUpgrade         bool             `json:"onEpisodeFileDeleteForUpgrade"`
	OnHealthIssue                         bool             `json:"onHealthIssue"`
	IncludeHealthWarnings                 bool             `json:"includeHealthWarnings"`
	OnHealthRestored                      bool             `json:"onHealthRestored"`
	OnApplicationUpdate                   bool             `json:"onApplicationUpdate"`
	OnManualInteractionRequired           bool             `json:"onManualInteractionRequired"`
	SupportsOnGrab                        bool             `json:"supportsOnGrab"`
	SupportsOnDownload                    bool             `json:"supportsOnDownload"`
	SupportsOnUpgrade                     bool             `json:"supportsOnUpgrade"`
	SupportsOnImportComplete              bool             `json:"supportsOnImportComplete"`
	SupportsOnRename                      bool             `json:"supportsOnRename"`
	SupportsOnSeriesAdd                   bool             `json:"supportsOnSeriesAdd"`
	SupportsOnSeriesDelete                bool             `json:"supportsOnSeriesDelete"`
	SupportsOnEpisodeFileDelete           bool             `json:"supportsOnEpisodeFileDelete"`
	SupportsOnEpisodeFileDeleteForUpgrade bool             `json:"supportsOnEpisodeFileDeleteForUpgrade"`
	SupportsOnHealthIssue                 bool             `json:"supportsOnHealthIssue"`
	SupportsOnHealthRestored              bool             `json:"supportsOnHealthRestored"`
	SupportsOnApplicationUpdate           bool             `json:"supportsOnApplicationUpdate"`
	SupportsOnManualInteractionRequired   bool             `json:"supportsOnManualInteractionRequired"`
	TestCommand                           string           `json:"testCommand,omitempty"`
}

// List returns all configured notifications.
func (s *NotificationService) List(ctx context.Context) ([]Notification, error) {
	var result []Notification

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&result).
		Get("/api/v3/notification")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list notifications: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list notifications: %w", err)
	}

	return result, nil
}

// Get returns a single notification by ID.
func (s *NotificationService) Get(ctx context.Context, id int) (*Notification, error) {
	result := &Notification{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Get("/api/v3/notification/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get notification %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get notification %d: %w", id, err)
	}

	return result, nil
}

// Create adds a new notification.
func (s *NotificationService) Create(ctx context.Context, body Notification) (*Notification, error) {
	result := &Notification{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		Post("/api/v3/notification")
	if err != nil {
		return nil, fmt.Errorf("sonarr: create notification: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: create notification: %w", err)
	}

	return result, nil
}

// UpdateNotificationOption configures NotificationService.Update.
type UpdateNotificationOption func(*resty.Request)

// WithNotificationForceSave saves the notification even if the test connection fails.
func WithNotificationForceSave(v bool) UpdateNotificationOption {
	return func(r *resty.Request) {
		r.SetQueryParam("forceSave", strconv.FormatBool(v))
	}
}

// Update replaces an existing notification.
func (s *NotificationService) Update(ctx context.Context, id int, body Notification, opts ...UpdateNotificationOption) (*Notification, error) {
	result := &Notification{}

	req := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id))
	for _, o := range opts {
		o(req)
	}

	resp, err := req.Put("/api/v3/notification/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: update notification %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: update notification %d: %w", id, err)
	}

	return result, nil
}

// Delete removes a notification by ID.
func (s *NotificationService) Delete(ctx context.Context, id int) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetPathParam("id", strconv.Itoa(id)).
		Delete("/api/v3/notification/{id}")
	if err != nil {
		return fmt.Errorf("sonarr: delete notification %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: delete notification %d: %w", id, err)
	}

	return nil
}

// Schema returns the available notification templates (one per implementation).
func (s *NotificationService) Schema(ctx context.Context) ([]Notification, error) {
	var result []Notification

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&result).
		Get("/api/v3/notification/schema")
	if err != nil {
		return nil, fmt.Errorf("sonarr: notification schema: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: notification schema: %w", err)
	}

	return result, nil
}

// Test validates the given notification configuration without saving it.
func (s *NotificationService) Test(ctx context.Context, body Notification) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		Post("/api/v3/notification/test")
	if err != nil {
		return fmt.Errorf("sonarr: test notification: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: test notification: %w", err)
	}

	return nil
}

// TestAll validates all configured notifications.
func (s *NotificationService) TestAll(ctx context.Context) error {
	resp, err := s.client.R().
		SetContext(ctx).
		Post("/api/v3/notification/testall")
	if err != nil {
		return fmt.Errorf("sonarr: test all notifications: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: test all notifications: %w", err)
	}

	return nil
}

// Action invokes a dynamic provider action (e.g. a form field's dependent options)
// for the given notification configuration.
func (s *NotificationService) Action(ctx context.Context, name string, body Notification) (*Notification, error) {
	result := &Notification{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		SetPathParam("name", name).
		Post("/api/v3/notification/action/{name}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: notification action %s: %w", name, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: notification action %s: %w", name, err)
	}

	return result, nil
}
