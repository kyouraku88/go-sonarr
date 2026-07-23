package sonarr

import (
	"context"
	"fmt"
	"strconv"

	"github.com/go-resty/resty/v2"
)

// ManualImportService handles communication with the /manualimport endpoints.
type ManualImportService service

// RejectionType describes whether an import rejection is permanent or temporary.
type RejectionType string

// RejectionType values.
const (
	RejectionTypePermanent RejectionType = "permanent"
	RejectionTypeTemporary RejectionType = "temporary"
)

// ImportRejection is a single reason a manual import candidate was rejected.
type ImportRejection struct {
	Reason string        `json:"reason,omitempty"`
	Type   RejectionType `json:"type"`
}

// ManualImportItem is a single file candidate discovered by a manual import scan.
type ManualImportItem struct {
	ID                int               `json:"id"`
	Path              string            `json:"path,omitempty"`
	RelativePath      string            `json:"relativePath,omitempty"`
	FolderName        string            `json:"folderName,omitempty"`
	Name              string            `json:"name,omitempty"`
	Size              int64             `json:"size"`
	Series            *Series           `json:"series,omitempty"`
	SeasonNumber      *int              `json:"seasonNumber,omitempty"`
	Episodes          []Episode         `json:"episodes,omitempty"`
	EpisodeFileID     *int              `json:"episodeFileId,omitempty"`
	ReleaseGroup      string            `json:"releaseGroup,omitempty"`
	Quality           QualityModel      `json:"quality"`
	Languages         []Language        `json:"languages,omitempty"`
	QualityWeight     int               `json:"qualityWeight"`
	DownloadID        string            `json:"downloadId,omitempty"`
	CustomFormats     []CustomFormat    `json:"customFormats,omitempty"`
	CustomFormatScore int               `json:"customFormatScore"`
	IndexerFlags      int               `json:"indexerFlags"`
	ReleaseType       ReleaseType       `json:"releaseType"`
	Rejections        []ImportRejection `json:"rejections,omitempty"`
}

// ManualImportReprocess requests Sonarr re-evaluate a manual import candidate with
// the given series/episode/quality/language assignment.
type ManualImportReprocess struct {
	ID                int               `json:"id"`
	Path              string            `json:"path,omitempty"`
	SeriesID          int               `json:"seriesId"`
	SeasonNumber      *int              `json:"seasonNumber,omitempty"`
	Episodes          []Episode         `json:"episodes,omitempty"`
	EpisodeIDs        []int             `json:"episodeIds,omitempty"`
	Quality           QualityModel      `json:"quality"`
	Languages         []Language        `json:"languages,omitempty"`
	ReleaseGroup      string            `json:"releaseGroup,omitempty"`
	DownloadID        string            `json:"downloadId,omitempty"`
	CustomFormats     []CustomFormat    `json:"customFormats,omitempty"`
	CustomFormatScore int               `json:"customFormatScore"`
	IndexerFlags      int               `json:"indexerFlags"`
	ReleaseType       ReleaseType       `json:"releaseType"`
	Rejections        []ImportRejection `json:"rejections,omitempty"`
}

// ListManualImportOption configures ManualImportService.List.
type ListManualImportOption func(*resty.Request)

// WithManualImportFolder filters to files found under the given folder.
func WithManualImportFolder(folder string) ListManualImportOption {
	return func(r *resty.Request) {
		r.SetQueryParam("folder", folder)
	}
}

// WithManualImportDownloadID filters to files belonging to the given download client item.
func WithManualImportDownloadID(id string) ListManualImportOption {
	return func(r *resty.Request) {
		r.SetQueryParam("downloadId", id)
	}
}

// WithManualImportSeriesID filters to files matched to the given series.
func WithManualImportSeriesID(id int) ListManualImportOption {
	return func(r *resty.Request) {
		r.SetQueryParam("seriesId", strconv.Itoa(id))
	}
}

// WithManualImportSeasonNumber filters to files matched to the given season.
func WithManualImportSeasonNumber(n int) ListManualImportOption {
	return func(r *resty.Request) {
		r.SetQueryParam("seasonNumber", strconv.Itoa(n))
	}
}

// WithManualImportFilterExistingFiles controls whether files already imported are excluded.
func WithManualImportFilterExistingFiles(v bool) ListManualImportOption {
	return func(r *resty.Request) {
		r.SetQueryParam("filterExistingFiles", strconv.FormatBool(v))
	}
}

// List returns manual import candidates for a folder or download client item.
func (s *ManualImportService) List(ctx context.Context, opts ...ListManualImportOption) ([]ManualImportItem, error) {
	var result []ManualImportItem

	req := s.client.R().SetContext(ctx).SetResult(&result)
	for _, o := range opts {
		o(req)
	}

	resp, err := req.Get("/api/v3/manualimport")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list manual import: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list manual import: %w", err)
	}

	return result, nil
}

// Reprocess re-evaluates manual import candidates with the given assignments.
func (s *ManualImportService) Reprocess(ctx context.Context, body []ManualImportReprocess) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		Post("/api/v3/manualimport")
	if err != nil {
		return fmt.Errorf("sonarr: reprocess manual import: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: reprocess manual import: %w", err)
	}

	return nil
}
