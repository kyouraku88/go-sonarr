package sonarr

import (
	"context"
	"fmt"
	"iter"
	"strconv"

	"github.com/go-resty/resty/v2"
)

// LogService handles communication with the /log endpoints.
type LogService service

// LogRecord is a single application log entry.
type LogRecord struct {
	ID            int    `json:"id"`
	Time          string `json:"time"`
	Exception     string `json:"exception,omitempty"`
	ExceptionType string `json:"exceptionType,omitempty"`
	Level         string `json:"level,omitempty"`
	Logger        string `json:"logger,omitempty"`
	Message       string `json:"message,omitempty"`
	Method        string `json:"method,omitempty"`
}

// LogFile describes a log file available for download.
type LogFile struct {
	ID            int    `json:"id"`
	Filename      string `json:"filename,omitempty"`
	LastWriteTime string `json:"lastWriteTime"`
	ContentsURL   string `json:"contentsUrl,omitempty"`
	DownloadURL   string `json:"downloadUrl,omitempty"`
}

// ListLogOption configures LogService.List and LogService.ListWithPagination.
type ListLogOption func(*resty.Request)

// WithLogPage sets the requested page number.
func WithLogPage(page int) ListLogOption {
	return func(r *resty.Request) {
		r.SetQueryParam("page", strconv.Itoa(page))
	}
}

// WithLogPageSize sets the number of records per page.
func WithLogPageSize(n int) ListLogOption {
	return func(r *resty.Request) {
		r.SetQueryParam("pageSize", strconv.Itoa(n))
	}
}

// WithLogSortKey sets the field to sort log records by.
func WithLogSortKey(key string) ListLogOption {
	return func(r *resty.Request) {
		r.SetQueryParam("sortKey", key)
	}
}

// WithLogSortDirection sets the sort direction ("ascending" or "descending").
func WithLogSortDirection(direction string) ListLogOption {
	return func(r *resty.Request) {
		r.SetQueryParam("sortDirection", direction)
	}
}

// WithLogLevel filters log records to the given level.
func WithLogLevel(level string) ListLogOption {
	return func(r *resty.Request) {
		r.SetQueryParam("level", level)
	}
}

// List returns a single page of application log records.
func (s *LogService) List(ctx context.Context, opts ...ListLogOption) (*PagedResult[LogRecord], error) {
	result := &PagedResult[LogRecord]{}

	req := s.client.R().SetContext(ctx).SetResult(result)
	for _, o := range opts {
		o(req)
	}

	resp, err := req.Get("/api/v3/log")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list log: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list log: %w", err)
	}

	return result, nil
}

// ListWithPagination returns an iterator that walks every page of application log records.
func (s *LogService) ListWithPagination(ctx context.Context, opts ...ListLogOption) iter.Seq2[PagedResult[LogRecord], error] {
	return paginate(ctx, s.List, opts...)
}

// ListFiles returns the list of available application log files.
func (s *LogService) ListFiles(ctx context.Context) ([]LogFile, error) {
	var result []LogFile

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&result).
		Get("/api/v3/log/file")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list log files: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list log files: %w", err)
	}

	return result, nil
}

// GetFile returns the raw contents of the named application log file.
func (s *LogService) GetFile(ctx context.Context, filename string) (string, error) {
	resp, err := s.client.R().
		SetContext(ctx).
		SetPathParam("filename", filename).
		Get("/api/v3/log/file/{filename}")
	if err != nil {
		return "", fmt.Errorf("sonarr: get log file %s: %w", filename, err)
	}

	if err := checkResponse(resp); err != nil {
		return "", fmt.Errorf("sonarr: get log file %s: %w", filename, err)
	}

	return resp.String(), nil
}

// ListUpdateFiles returns the list of available update log files.
func (s *LogService) ListUpdateFiles(ctx context.Context) ([]LogFile, error) {
	var result []LogFile

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(&result).
		Get("/api/v3/log/file/update")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list update log files: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list update log files: %w", err)
	}

	return result, nil
}

// GetUpdateFile returns the raw contents of the named update log file.
func (s *LogService) GetUpdateFile(ctx context.Context, filename string) (string, error) {
	resp, err := s.client.R().
		SetContext(ctx).
		SetPathParam("filename", filename).
		Get("/api/v3/log/file/update/{filename}")
	if err != nil {
		return "", fmt.Errorf("sonarr: get update log file %s: %w", filename, err)
	}

	if err := checkResponse(resp); err != nil {
		return "", fmt.Errorf("sonarr: get update log file %s: %w", filename, err)
	}

	return resp.String(), nil
}
