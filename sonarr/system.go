package sonarr

import (
	"context"
	"fmt"
	"strconv"
)

// SystemService handles communication with the /system, /health, /diskspace,
// and /update endpoints.
type SystemService service

// RuntimeMode is the process mode Sonarr is running under.
type RuntimeMode string

// RuntimeMode values.
const (
	RuntimeModeConsole RuntimeMode = "console"
	RuntimeModeService RuntimeMode = "service"
	RuntimeModeTray    RuntimeMode = "tray"
)

// AuthenticationType and UpdateMechanism are shared with ConfigService (see config.go).

// DatabaseType is the backing database engine Sonarr is using.
type DatabaseType string

// DatabaseType values.
const (
	DatabaseTypeSQLite     DatabaseType = "sqLite"
	DatabaseTypePostgreSQL DatabaseType = "postgreSQL"
)

// BackupType is how a backup was triggered.
type BackupType string

// BackupType values.
const (
	BackupTypeScheduled BackupType = "scheduled"
	BackupTypeManual    BackupType = "manual"
	BackupTypeUpdate    BackupType = "update"
)

// HealthCheckResult is the severity of a health check result.
type HealthCheckResult string

// HealthCheckResult values.
const (
	HealthCheckResultOK      HealthCheckResult = "ok"
	HealthCheckResultNotice  HealthCheckResult = "notice"
	HealthCheckResultWarning HealthCheckResult = "warning"
	HealthCheckResultError   HealthCheckResult = "error"
)

// SystemStatus describes the running Sonarr instance.
type SystemStatus struct {
	AppName                       string             `json:"appName,omitempty"`
	InstanceName                  string             `json:"instanceName,omitempty"`
	Version                       string             `json:"version,omitempty"`
	BuildTime                     string             `json:"buildTime"`
	IsDebug                       bool               `json:"isDebug"`
	IsProduction                  bool               `json:"isProduction"`
	IsAdmin                       bool               `json:"isAdmin"`
	IsUserInteractive             bool               `json:"isUserInteractive"`
	StartupPath                   string             `json:"startupPath,omitempty"`
	AppData                       string             `json:"appData,omitempty"`
	OsName                        string             `json:"osName,omitempty"`
	OsVersion                     string             `json:"osVersion,omitempty"`
	IsNetCore                     bool               `json:"isNetCore"`
	IsLinux                       bool               `json:"isLinux"`
	IsOsx                         bool               `json:"isOsx"`
	IsWindows                     bool               `json:"isWindows"`
	IsDocker                      bool               `json:"isDocker"`
	Mode                          RuntimeMode        `json:"mode"`
	Branch                        string             `json:"branch,omitempty"`
	Authentication                AuthenticationType `json:"authentication"`
	SqliteVersion                 string             `json:"sqliteVersion,omitempty"`
	MigrationVersion              int                `json:"migrationVersion"`
	URLBase                       string             `json:"urlBase,omitempty"`
	RuntimeVersion                string             `json:"runtimeVersion,omitempty"`
	RuntimeName                   string             `json:"runtimeName,omitempty"`
	StartTime                     string             `json:"startTime"`
	PackageVersion                string             `json:"packageVersion,omitempty"`
	PackageAuthor                 string             `json:"packageAuthor,omitempty"`
	PackageUpdateMechanism        UpdateMechanism    `json:"packageUpdateMechanism"`
	PackageUpdateMechanismMessage string             `json:"packageUpdateMechanismMessage,omitempty"`
	DatabaseVersion               string             `json:"databaseVersion,omitempty"`
	DatabaseType                  DatabaseType       `json:"databaseType"`
}

// HealthCheck is a single system health check result.
type HealthCheck struct {
	ID      int               `json:"id"`
	Source  string            `json:"source,omitempty"`
	Type    HealthCheckResult `json:"type"`
	Message string            `json:"message,omitempty"`
	WikiURL string            `json:"wikiUrl,omitempty"`
}

// DiskSpace describes free/total space on a disk Sonarr can see.
type DiskSpace struct {
	ID         int    `json:"id"`
	Path       string `json:"path,omitempty"`
	Label      string `json:"label,omitempty"`
	FreeSpace  int64  `json:"freeSpace"`
	TotalSpace int64  `json:"totalSpace"`
}

// UpdateChanges summarizes what changed in an Update.
type UpdateChanges struct {
	New   []string `json:"new,omitempty"`
	Fixed []string `json:"fixed,omitempty"`
}

// Update describes an available or installed Sonarr release.
type Update struct {
	ID          int            `json:"id"`
	Version     string         `json:"version,omitempty"`
	Branch      string         `json:"branch,omitempty"`
	ReleaseDate string         `json:"releaseDate"`
	FileName    string         `json:"fileName,omitempty"`
	URL         string         `json:"url,omitempty"`
	Installed   bool           `json:"installed"`
	InstalledOn string         `json:"installedOn,omitempty"`
	Installable bool           `json:"installable"`
	Latest      bool           `json:"latest"`
	Changes     *UpdateChanges `json:"changes,omitempty"`
	Hash        string         `json:"hash,omitempty"`
}

// Task is a schedulable background job.
type Task struct {
	ID            int    `json:"id"`
	Name          string `json:"name,omitempty"`
	TaskName      string `json:"taskName,omitempty"`
	Interval      int    `json:"interval"`
	LastExecution string `json:"lastExecution"`
	LastStartTime string `json:"lastStartTime"`
	NextExecution string `json:"nextExecution"`
	LastDuration  string `json:"lastDuration,omitempty"`
}

// Backup is a database/config backup Sonarr has stored.
type Backup struct {
	ID   int        `json:"id"`
	Name string     `json:"name,omitempty"`
	Path string     `json:"path,omitempty"`
	Type BackupType `json:"type"`
	Size int64      `json:"size"`
	Time string     `json:"time"`
}

// Status returns information about the running Sonarr instance.
func (s *SystemService) Status(ctx context.Context) (*SystemStatus, error) {
	result := &SystemStatus{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		Get("/api/v3/system/status")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get system status: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get system status: %w", err)
	}

	return result, nil
}

// Restart restarts the Sonarr application.
func (s *SystemService) Restart(ctx context.Context) error {
	resp, err := s.client.R().
		SetContext(ctx).
		Post("/api/v3/system/restart")
	if err != nil {
		return fmt.Errorf("sonarr: restart system: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: restart system: %w", err)
	}

	return nil
}

// Shutdown shuts down the Sonarr application.
func (s *SystemService) Shutdown(ctx context.Context) error {
	resp, err := s.client.R().
		SetContext(ctx).
		Post("/api/v3/system/shutdown")
	if err != nil {
		return fmt.Errorf("sonarr: shutdown system: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: shutdown system: %w", err)
	}

	return nil
}

// Health returns the current system health checks.
func (s *SystemService) Health(ctx context.Context) ([]HealthCheck, error) {
	var result []HealthCheck

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&result).
		Get("/api/v3/health")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get health: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get health: %w", err)
	}

	return result, nil
}

// DiskSpace returns free/total space for each disk Sonarr can see.
func (s *SystemService) DiskSpace(ctx context.Context) ([]DiskSpace, error) {
	var result []DiskSpace

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&result).
		Get("/api/v3/diskspace")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get disk space: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get disk space: %w", err)
	}

	return result, nil
}

// Updates returns the list of available/installed Sonarr updates.
func (s *SystemService) Updates(ctx context.Context) ([]Update, error) {
	var result []Update

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&result).
		Get("/api/v3/update")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list updates: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list updates: %w", err)
	}

	return result, nil
}

// ListTasks returns all scheduled background tasks.
func (s *SystemService) ListTasks(ctx context.Context) ([]Task, error) {
	var result []Task

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&result).
		Get("/api/v3/system/task")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list tasks: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list tasks: %w", err)
	}

	return result, nil
}

// GetTask returns a single scheduled background task by ID.
func (s *SystemService) GetTask(ctx context.Context, id int) (*Task, error) {
	result := &Task{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Get("/api/v3/system/task/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get task %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get task %d: %w", id, err)
	}

	return result, nil
}

// ListBackups returns all stored backups.
func (s *SystemService) ListBackups(ctx context.Context) ([]Backup, error) {
	var result []Backup

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&result).
		Get("/api/v3/system/backup")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list backups: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list backups: %w", err)
	}

	return result, nil
}

// DeleteBackup removes a stored backup by ID.
func (s *SystemService) DeleteBackup(ctx context.Context, id int) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetPathParam("id", strconv.Itoa(id)).
		Delete("/api/v3/system/backup/{id}")
	if err != nil {
		return fmt.Errorf("sonarr: delete backup %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: delete backup %d: %w", id, err)
	}

	return nil
}

// RestoreBackup restores Sonarr from a stored backup by ID.
func (s *SystemService) RestoreBackup(ctx context.Context, id int) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetPathParam("id", strconv.Itoa(id)).
		Post("/api/v3/system/backup/restore/{id}")
	if err != nil {
		return fmt.Errorf("sonarr: restore backup %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: restore backup %d: %w", id, err)
	}

	return nil
}
