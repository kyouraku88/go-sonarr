package sonarr

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"strconv"
)

// CommandService handles communication with the /command endpoints.
type CommandService service

// CommandStatus is the lifecycle state of a queued/running command.
type CommandStatus string

// CommandStatus values.
const (
	CommandStatusQueued    CommandStatus = "queued"
	CommandStatusStarted   CommandStatus = "started"
	CommandStatusCompleted CommandStatus = "completed"
	CommandStatusFailed    CommandStatus = "failed"
	CommandStatusAborted   CommandStatus = "aborted"
	CommandStatusCancelled CommandStatus = "cancelled"
	CommandStatusOrphaned  CommandStatus = "orphaned"
)

// CommandPriority is the scheduling priority of a command.
type CommandPriority string

// CommandPriority values.
const (
	CommandPriorityNormal CommandPriority = "normal"
	CommandPriorityHigh   CommandPriority = "high"
	CommandPriorityLow    CommandPriority = "low"
)

// CommandTrigger describes what caused a command to run.
type CommandTrigger string

// CommandTrigger values.
const (
	CommandTriggerUnspecified CommandTrigger = "unspecified"
	CommandTriggerManual      CommandTrigger = "manual"
	CommandTriggerScheduled   CommandTrigger = "scheduled"
)

// CommandResult is the outcome of a completed command.
type CommandResult string

// CommandResult values.
const (
	CommandResultUnknown      CommandResult = "unknown"
	CommandResultSuccessful   CommandResult = "successful"
	CommandResultUnsuccessful CommandResult = "unsuccessful"
)

// Command is a request to run a named Sonarr command, e.g. "RefreshSeries" or
// "SeriesSearch". Body carries any command-specific parameters (e.g. "seriesId")
// and is flattened alongside "name" when marshaled, matching Sonarr's API shape.
type Command struct {
	Name string
	Body map[string]any
}

// MarshalJSON flattens Body's keys alongside "name" into a single JSON object.
func (c Command) MarshalJSON() ([]byte, error) {
	merged := make(map[string]any, len(c.Body)+1)
	maps.Copy(merged, c.Body)
	merged["name"] = c.Name

	return json.Marshal(merged)
}

// CommandRecord is the queued/running/completed state of a command, as returned by
// the Sonarr API.
type CommandRecord struct {
	ID                  int             `json:"id"`
	Name                string          `json:"name,omitempty"`
	CommandName         string          `json:"commandName,omitempty"`
	Message             string          `json:"message,omitempty"`
	Priority            CommandPriority `json:"priority"`
	Status              CommandStatus   `json:"status"`
	Result              CommandResult   `json:"result,omitempty"`
	Queued              string          `json:"queued"`
	Started             string          `json:"started,omitempty"`
	Ended               string          `json:"ended,omitempty"`
	Duration            string          `json:"duration,omitempty"`
	Exception           string          `json:"exception,omitempty"`
	Trigger             CommandTrigger  `json:"trigger"`
	ClientUserAgent     string          `json:"clientUserAgent,omitempty"`
	StateChangeTime     string          `json:"stateChangeTime,omitempty"`
	SendUpdatesToClient bool            `json:"sendUpdatesToClient"`
	UpdateScheduledTask bool            `json:"updateScheduledTask"`
	LastExecutionTime   string          `json:"lastExecutionTime,omitempty"`
}

// List returns all currently tracked commands.
func (s *CommandService) List(ctx context.Context) ([]CommandRecord, error) {
	var result []CommandRecord

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&result).
		Get("/api/v3/command")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list commands: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list commands: %w", err)
	}

	return result, nil
}

// Get returns a single command by ID.
func (s *CommandService) Get(ctx context.Context, id int) (*CommandRecord, error) {
	result := &CommandRecord{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Get("/api/v3/command/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get command %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get command %d: %w", id, err)
	}

	return result, nil
}

// Create queues a new command for execution.
func (s *CommandService) Create(ctx context.Context, body Command) (*CommandRecord, error) {
	result := &CommandRecord{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		Post("/api/v3/command")
	if err != nil {
		return nil, fmt.Errorf("sonarr: create command: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: create command: %w", err)
	}

	return result, nil
}

// Delete cancels/removes a tracked command by ID.
func (s *CommandService) Delete(ctx context.Context, id int) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetPathParam("id", strconv.Itoa(id)).
		Delete("/api/v3/command/{id}")
	if err != nil {
		return fmt.Errorf("sonarr: delete command %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: delete command %d: %w", id, err)
	}

	return nil
}
