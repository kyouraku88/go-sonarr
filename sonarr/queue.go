package sonarr

import (
	"context"
	"fmt"
	"iter"
	"strconv"

	"github.com/go-resty/resty/v2"
)

// QueueService handles communication with the /queue endpoints.
type QueueService service

// QueueItemStatus is the current processing status of a queue item.
type QueueItemStatus string

// QueueItemStatus values.
const (
	QueueItemStatusUnknown                   QueueItemStatus = "unknown"
	QueueItemStatusQueued                    QueueItemStatus = "queued"
	QueueItemStatusPaused                    QueueItemStatus = "paused"
	QueueItemStatusDownloading               QueueItemStatus = "downloading"
	QueueItemStatusCompleted                 QueueItemStatus = "completed"
	QueueItemStatusFailed                    QueueItemStatus = "failed"
	QueueItemStatusWarning                   QueueItemStatus = "warning"
	QueueItemStatusDelay                     QueueItemStatus = "delay"
	QueueItemStatusDownloadClientUnavailable QueueItemStatus = "downloadClientUnavailable"
	QueueItemStatusFallback                  QueueItemStatus = "fallback"
)

// TrackedDownloadStatus is the health of a tracked download (ok/warning/error).
type TrackedDownloadStatus string

// TrackedDownloadStatus values.
const (
	TrackedDownloadStatusOK      TrackedDownloadStatus = "ok"
	TrackedDownloadStatusWarning TrackedDownloadStatus = "warning"
	TrackedDownloadStatusError   TrackedDownloadStatus = "error"
)

// TrackedDownloadState is the stage of a tracked download's import pipeline.
type TrackedDownloadState string

// TrackedDownloadState values.
const (
	TrackedDownloadStateDownloading   TrackedDownloadState = "downloading"
	TrackedDownloadStateImportBlocked TrackedDownloadState = "importBlocked"
	TrackedDownloadStateImportPending TrackedDownloadState = "importPending"
	TrackedDownloadStateImporting     TrackedDownloadState = "importing"
	TrackedDownloadStateImported      TrackedDownloadState = "imported"
	TrackedDownloadStateFailedPending TrackedDownloadState = "failedPending"
	TrackedDownloadStateFailed        TrackedDownloadState = "failed"
	TrackedDownloadStateIgnored       TrackedDownloadState = "ignored"
)

// TrackedDownloadStatusMessage is a single status/warning message attached to a queue item.
type TrackedDownloadStatusMessage struct {
	Title    string   `json:"title,omitempty"`
	Messages []string `json:"messages,omitempty"`
}

// QueueRecord is a single item in the download queue.
type QueueRecord struct {
	ID                                  int                            `json:"id"`
	SeriesID                            *int                           `json:"seriesId,omitempty"`
	EpisodeID                           *int                           `json:"episodeId,omitempty"`
	SeasonNumber                        *int                           `json:"seasonNumber,omitempty"`
	Series                              *Series                        `json:"series,omitempty"`
	Episode                             *Episode                       `json:"episode,omitempty"`
	Languages                           []Language                     `json:"languages,omitempty"`
	Quality                             QualityModel                   `json:"quality"`
	CustomFormats                       []CustomFormat                 `json:"customFormats,omitempty"`
	CustomFormatScore                   int                            `json:"customFormatScore"`
	Size                                float64                        `json:"size"`
	Title                               string                         `json:"title,omitempty"`
	EstimatedCompletionTime             string                         `json:"estimatedCompletionTime,omitempty"`
	Added                               string                         `json:"added,omitempty"`
	Status                              QueueItemStatus                `json:"status"`
	TrackedDownloadStatus               TrackedDownloadStatus          `json:"trackedDownloadStatus,omitempty"`
	TrackedDownloadState                TrackedDownloadState           `json:"trackedDownloadState,omitempty"`
	StatusMessages                      []TrackedDownloadStatusMessage `json:"statusMessages,omitempty"`
	ErrorMessage                        string                         `json:"errorMessage,omitempty"`
	DownloadID                          string                         `json:"downloadId,omitempty"`
	Protocol                            DownloadProtocol               `json:"protocol"`
	DownloadClient                      string                         `json:"downloadClient,omitempty"`
	DownloadClientHasPostImportCategory bool                           `json:"downloadClientHasPostImportCategory"`
	Indexer                             string                         `json:"indexer,omitempty"`
	OutputPath                          string                         `json:"outputPath,omitempty"`
	EpisodeHasFile                      bool                           `json:"episodeHasFile"`
	// SizeLeft and TimeLeft are deprecated by Sonarr in favor of computing progress
	// from Size/EstimatedCompletionTime, but are still present on the wire.
	SizeLeft float64 `json:"sizeleft"`
	TimeLeft string  `json:"timeleft,omitempty"`
}

// QueueStatus summarizes the overall state of the download queue.
type QueueStatus struct {
	ID              int  `json:"id"`
	TotalCount      int  `json:"totalCount"`
	Count           int  `json:"count"`
	UnknownCount    int  `json:"unknownCount"`
	Errors          bool `json:"errors"`
	Warnings        bool `json:"warnings"`
	UnknownErrors   bool `json:"unknownErrors"`
	UnknownWarnings bool `json:"unknownWarnings"`
}

// QueueBulkRequest identifies a batch of queue items by ID.
type QueueBulkRequest struct {
	IDs []int `json:"ids"`
}

// ListQueueOption configures QueueService.List and QueueService.ListWithPagination.
type ListQueueOption func(*resty.Request)

// WithQueuePage sets the requested page number.
func WithQueuePage(page int) ListQueueOption {
	return func(r *resty.Request) {
		r.SetQueryParam("page", strconv.Itoa(page))
	}
}

// WithQueuePageSize sets the number of records per page.
func WithQueuePageSize(n int) ListQueueOption {
	return func(r *resty.Request) {
		r.SetQueryParam("pageSize", strconv.Itoa(n))
	}
}

// WithQueueSortKey sets the field to sort queue records by.
func WithQueueSortKey(key string) ListQueueOption {
	return func(r *resty.Request) {
		r.SetQueryParam("sortKey", key)
	}
}

// WithQueueSortDirection sets the sort direction ("ascending" or "descending").
func WithQueueSortDirection(direction string) ListQueueOption {
	return func(r *resty.Request) {
		r.SetQueryParam("sortDirection", direction)
	}
}

// WithQueueIncludeUnknownSeriesItems includes queue items not matched to a known series.
func WithQueueIncludeUnknownSeriesItems(v bool) ListQueueOption {
	return func(r *resty.Request) {
		r.SetQueryParam("includeUnknownSeriesItems", strconv.FormatBool(v))
	}
}

// WithQueueIncludeSeries embeds the parent series in each queue record.
func WithQueueIncludeSeries(v bool) ListQueueOption {
	return func(r *resty.Request) {
		r.SetQueryParam("includeSeries", strconv.FormatBool(v))
	}
}

// WithQueueIncludeEpisode embeds the episode in each queue record.
func WithQueueIncludeEpisode(v bool) ListQueueOption {
	return func(r *resty.Request) {
		r.SetQueryParam("includeEpisode", strconv.FormatBool(v))
	}
}

// WithQueueSeriesIDs filters the queue to the given series IDs.
func WithQueueSeriesIDs(ids ...int) ListQueueOption {
	return func(r *resty.Request) {
		for _, id := range ids {
			r.QueryParam.Add("seriesIds", strconv.Itoa(id))
		}
	}
}

// WithQueueProtocol filters the queue to the given download protocol.
func WithQueueProtocol(protocol DownloadProtocol) ListQueueOption {
	return func(r *resty.Request) {
		r.SetQueryParam("protocol", string(protocol))
	}
}

// WithQueueLanguages filters the queue to the given language IDs.
func WithQueueLanguages(ids ...int) ListQueueOption {
	return func(r *resty.Request) {
		for _, id := range ids {
			r.QueryParam.Add("languages", strconv.Itoa(id))
		}
	}
}

// WithQueueQuality filters the queue to the given quality IDs.
func WithQueueQuality(ids ...int) ListQueueOption {
	return func(r *resty.Request) {
		for _, id := range ids {
			r.QueryParam.Add("quality", strconv.Itoa(id))
		}
	}
}

// WithQueueItemStatus filters the queue to the given item statuses.
func WithQueueItemStatus(statuses ...QueueItemStatus) ListQueueOption {
	return func(r *resty.Request) {
		for _, st := range statuses {
			r.QueryParam.Add("status", string(st))
		}
	}
}

// List returns a single page of the download queue.
func (s *QueueService) List(ctx context.Context, opts ...ListQueueOption) (*PagedResult[QueueRecord], error) {
	result := &PagedResult[QueueRecord]{}

	req := s.client.R().SetContext(ctx).SetResult(result)
	for _, o := range opts {
		o(req)
	}

	resp, err := req.Get("/api/v3/queue")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list queue: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list queue: %w", err)
	}

	return result, nil
}

// ListWithPagination returns an iterator that walks every page of the download queue.
func (s *QueueService) ListWithPagination(ctx context.Context, opts ...ListQueueOption) iter.Seq2[PagedResult[QueueRecord], error] {
	return paginate(ctx, s.List, opts...)
}

// DeleteQueueOption configures QueueService.Delete and QueueService.DeleteBulk.
type DeleteQueueOption func(*resty.Request)

// WithQueueRemoveFromClient also removes the item from the download client.
func WithQueueRemoveFromClient(v bool) DeleteQueueOption {
	return func(r *resty.Request) {
		r.SetQueryParam("removeFromClient", strconv.FormatBool(v))
	}
}

// WithQueueBlocklist blocklists the release so it won't be grabbed again.
func WithQueueBlocklist(v bool) DeleteQueueOption {
	return func(r *resty.Request) {
		r.SetQueryParam("blocklist", strconv.FormatBool(v))
	}
}

// WithQueueSkipRedownload prevents Sonarr from immediately searching for a replacement.
func WithQueueSkipRedownload(v bool) DeleteQueueOption {
	return func(r *resty.Request) {
		r.SetQueryParam("skipRedownload", strconv.FormatBool(v))
	}
}

// WithQueueChangeCategory changes the download client category before removal.
func WithQueueChangeCategory(v bool) DeleteQueueOption {
	return func(r *resty.Request) {
		r.SetQueryParam("changeCategory", strconv.FormatBool(v))
	}
}

// Delete removes a single item from the queue.
func (s *QueueService) Delete(ctx context.Context, id int, opts ...DeleteQueueOption) error {
	req := s.client.R().
		SetContext(ctx).
		SetPathParam("id", strconv.Itoa(id))
	for _, o := range opts {
		o(req)
	}

	resp, err := req.Delete("/api/v3/queue/{id}")
	if err != nil {
		return fmt.Errorf("sonarr: delete queue item %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: delete queue item %d: %w", id, err)
	}

	return nil
}

// DeleteBulk removes multiple items from the queue in a single request.
func (s *QueueService) DeleteBulk(ctx context.Context, body QueueBulkRequest, opts ...DeleteQueueOption) error {
	req := s.client.R().
		SetContext(ctx).
		SetBody(body)
	for _, o := range opts {
		o(req)
	}

	resp, err := req.Delete("/api/v3/queue/bulk")
	if err != nil {
		return fmt.Errorf("sonarr: delete queue items: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: delete queue items: %w", err)
	}

	return nil
}

// ListQueueDetailsOption configures QueueService.ListDetails.
type ListQueueDetailsOption func(*resty.Request)

// WithQueueDetailsSeriesID filters the queue details to a single series.
func WithQueueDetailsSeriesID(id int) ListQueueDetailsOption {
	return func(r *resty.Request) {
		r.SetQueryParam("seriesId", strconv.Itoa(id))
	}
}

// WithQueueDetailsEpisodeIDs filters the queue details to the given episode IDs.
func WithQueueDetailsEpisodeIDs(ids ...int) ListQueueDetailsOption {
	return func(r *resty.Request) {
		for _, id := range ids {
			r.QueryParam.Add("episodeIds", strconv.Itoa(id))
		}
	}
}

// WithQueueDetailsIncludeSeries embeds the parent series in each queue record.
func WithQueueDetailsIncludeSeries(v bool) ListQueueDetailsOption {
	return func(r *resty.Request) {
		r.SetQueryParam("includeSeries", strconv.FormatBool(v))
	}
}

// WithQueueDetailsIncludeEpisode embeds the episode in each queue record.
func WithQueueDetailsIncludeEpisode(v bool) ListQueueDetailsOption {
	return func(r *resty.Request) {
		r.SetQueryParam("includeEpisode", strconv.FormatBool(v))
	}
}

// ListDetails returns the full (unpaginated) queue, optionally filtered by series/episode.
func (s *QueueService) ListDetails(ctx context.Context, opts ...ListQueueDetailsOption) ([]QueueRecord, error) {
	var result []QueueRecord

	req := s.client.R().SetContext(ctx).SetResult(&result)
	for _, o := range opts {
		o(req)
	}

	resp, err := req.Get("/api/v3/queue/details")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list queue details: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list queue details: %w", err)
	}

	return result, nil
}

// Grab forces immediate import/grab of a single queued item.
func (s *QueueService) Grab(ctx context.Context, id int) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetPathParam("id", strconv.Itoa(id)).
		Post("/api/v3/queue/grab/{id}")
	if err != nil {
		return fmt.Errorf("sonarr: grab queue item %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: grab queue item %d: %w", id, err)
	}

	return nil
}

// GrabBulk forces immediate import/grab of multiple queued items.
func (s *QueueService) GrabBulk(ctx context.Context, body QueueBulkRequest) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		Post("/api/v3/queue/grab/bulk")
	if err != nil {
		return fmt.Errorf("sonarr: grab queue items: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: grab queue items: %w", err)
	}

	return nil
}

// Status returns a summary of the overall queue state.
func (s *QueueService) Status(ctx context.Context) (*QueueStatus, error) {
	result := &QueueStatus{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		Get("/api/v3/queue/status")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get queue status: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get queue status: %w", err)
	}

	return result, nil
}
