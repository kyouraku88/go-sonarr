package sonarr

import (
	"context"
	"fmt"
	"iter"
	"strconv"
	"time"

	"github.com/go-resty/resty/v2"
)

// HistoryService handles communication with the /history endpoints.
type HistoryService service

// HistoryEventType classifies a HistoryRecord.
type HistoryEventType string

// HistoryEventType values.
const (
	HistoryEventTypeUnknown                HistoryEventType = "unknown"
	HistoryEventTypeGrabbed                HistoryEventType = "grabbed"
	HistoryEventTypeSeriesFolderImported   HistoryEventType = "seriesFolderImported"
	HistoryEventTypeDownloadFolderImported HistoryEventType = "downloadFolderImported"
	HistoryEventTypeDownloadFailed         HistoryEventType = "downloadFailed"
	HistoryEventTypeEpisodeFileDeleted     HistoryEventType = "episodeFileDeleted"
	HistoryEventTypeEpisodeFileRenamed     HistoryEventType = "episodeFileRenamed"
	HistoryEventTypeDownloadIgnored        HistoryEventType = "downloadIgnored"
)

// HistorySortDirection is the sort order for a History list request.
type HistorySortDirection string

// HistorySortDirection values.
const (
	HistorySortDirectionDefault    HistorySortDirection = "default"
	HistorySortDirectionAscending  HistorySortDirection = "ascending"
	HistorySortDirectionDescending HistorySortDirection = "descending"
)

// HistoryRecord is a single entry in Sonarr's download/import history.
type HistoryRecord struct {
	ID                  int               `json:"id"`
	EpisodeID           int               `json:"episodeId"`
	SeriesID            int               `json:"seriesId"`
	SourceTitle         string            `json:"sourceTitle,omitempty"`
	Languages           []Language        `json:"languages,omitempty"`
	Quality             QualityModel      `json:"quality"`
	CustomFormats       []CustomFormat    `json:"customFormats,omitempty"`
	CustomFormatScore   int               `json:"customFormatScore"`
	QualityCutoffNotMet bool              `json:"qualityCutoffNotMet"`
	Date                string            `json:"date"`
	DownloadID          string            `json:"downloadId,omitempty"`
	EventType           HistoryEventType  `json:"eventType"`
	Data                map[string]string `json:"data,omitempty"`
	Episode             *Episode          `json:"episode,omitempty"`
	Series              *Series           `json:"series,omitempty"`
}

// ListHistoryOption configures HistoryService.List.
type ListHistoryOption func(*resty.Request)

// WithHistoryPage requests a specific page number.
func WithHistoryPage(page int) ListHistoryOption {
	return func(r *resty.Request) {
		r.SetQueryParam("page", strconv.Itoa(page))
	}
}

// WithHistoryPageSize sets the number of records per page.
func WithHistoryPageSize(n int) ListHistoryOption {
	return func(r *resty.Request) {
		r.SetQueryParam("pageSize", strconv.Itoa(n))
	}
}

// WithHistorySortKey sets the field used to sort results.
func WithHistorySortKey(key string) ListHistoryOption {
	return func(r *resty.Request) {
		r.SetQueryParam("sortKey", key)
	}
}

// WithHistorySortDirection sets the sort order.
func WithHistorySortDirection(dir HistorySortDirection) ListHistoryOption {
	return func(r *resty.Request) {
		r.SetQueryParam("sortDirection", string(dir))
	}
}

// WithHistoryIncludeSeries embeds the parent series in each record.
func WithHistoryIncludeSeries(v bool) ListHistoryOption {
	return func(r *resty.Request) {
		r.SetQueryParam("includeSeries", strconv.FormatBool(v))
	}
}

// WithHistoryIncludeEpisode embeds the episode in each record.
func WithHistoryIncludeEpisode(v bool) ListHistoryOption {
	return func(r *resty.Request) {
		r.SetQueryParam("includeEpisode", strconv.FormatBool(v))
	}
}

// WithHistoryEventTypeIDs filters by numeric event type IDs, as accepted by
// the paginated /history endpoint.
func WithHistoryEventTypeIDs(ids ...int) ListHistoryOption {
	return func(r *resty.Request) {
		for _, id := range ids {
			r.QueryParam.Add("eventType", strconv.Itoa(id))
		}
	}
}

// WithHistoryEpisodeID filters records to a single episode.
func WithHistoryEpisodeID(id int) ListHistoryOption {
	return func(r *resty.Request) {
		r.SetQueryParam("episodeId", strconv.Itoa(id))
	}
}

// WithHistoryDownloadID filters records by download client ID.
func WithHistoryDownloadID(id string) ListHistoryOption {
	return func(r *resty.Request) {
		r.SetQueryParam("downloadId", id)
	}
}

// WithHistorySeriesIDs filters records to the given series IDs.
func WithHistorySeriesIDs(ids ...int) ListHistoryOption {
	return func(r *resty.Request) {
		for _, id := range ids {
			r.QueryParam.Add("seriesIds", strconv.Itoa(id))
		}
	}
}

// WithHistoryLanguageIDs filters records by language IDs.
func WithHistoryLanguageIDs(ids ...int) ListHistoryOption {
	return func(r *resty.Request) {
		for _, id := range ids {
			r.QueryParam.Add("languages", strconv.Itoa(id))
		}
	}
}

// WithHistoryQualityIDs filters records by quality IDs.
func WithHistoryQualityIDs(ids ...int) ListHistoryOption {
	return func(r *resty.Request) {
		for _, id := range ids {
			r.QueryParam.Add("quality", strconv.Itoa(id))
		}
	}
}

// List returns a single page of history records.
func (s *HistoryService) List(ctx context.Context, opts ...ListHistoryOption) (*PagedResult[HistoryRecord], error) {
	result := &PagedResult[HistoryRecord]{}

	req := s.client.R().SetContext(ctx).SetResult(result)
	for _, o := range opts {
		o(req)
	}

	resp, err := req.Get("/api/v3/history")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list history: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list history: %w", err)
	}

	return result, nil
}

// ListWithPagination iterates over all history pages automatically.
//
//	for page, err := range client.History.ListWithPagination(ctx, sonarr.WithHistoryPageSize(100)) {
//	    if err != nil { ... }
//	    for _, record := range page.Records { ... }
//	}
func (s *HistoryService) ListWithPagination(ctx context.Context, opts ...ListHistoryOption) iter.Seq2[PagedResult[HistoryRecord], error] {
	return paginate(ctx, s.List, opts...)
}

// SinceHistoryOption configures HistoryService.Since.
type SinceHistoryOption func(*resty.Request)

// WithSinceHistoryEventType filters history to a specific event type.
func WithSinceHistoryEventType(t HistoryEventType) SinceHistoryOption {
	return func(r *resty.Request) {
		r.SetQueryParam("eventType", string(t))
	}
}

// WithSinceHistoryIncludeSeries embeds the parent series in each record.
func WithSinceHistoryIncludeSeries(v bool) SinceHistoryOption {
	return func(r *resty.Request) {
		r.SetQueryParam("includeSeries", strconv.FormatBool(v))
	}
}

// WithSinceHistoryIncludeEpisode embeds the episode in each record.
func WithSinceHistoryIncludeEpisode(v bool) SinceHistoryOption {
	return func(r *resty.Request) {
		r.SetQueryParam("includeEpisode", strconv.FormatBool(v))
	}
}

// Since returns all history records recorded after date. Unlike List, this is
// not paginated.
func (s *HistoryService) Since(ctx context.Context, date time.Time, opts ...SinceHistoryOption) ([]HistoryRecord, error) {
	var result []HistoryRecord

	req := s.client.R().
		SetContext(ctx).
		SetResult(&result).
		SetQueryParam("date", date.UTC().Format(time.RFC3339))
	for _, o := range opts {
		o(req)
	}

	resp, err := req.Get("/api/v3/history/since")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list history since %s: %w", date.Format(time.DateOnly), err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list history since %s: %w", date.Format(time.DateOnly), err)
	}

	return result, nil
}

// ListBySeriesOption configures HistoryService.ListBySeries.
type ListBySeriesOption func(*resty.Request)

// WithListBySeriesSeriesID filters history to a single series.
func WithListBySeriesSeriesID(id int) ListBySeriesOption {
	return func(r *resty.Request) {
		r.SetQueryParam("seriesId", strconv.Itoa(id))
	}
}

// WithListBySeriesSeasonNumber filters history to a single season.
func WithListBySeriesSeasonNumber(n int) ListBySeriesOption {
	return func(r *resty.Request) {
		r.SetQueryParam("seasonNumber", strconv.Itoa(n))
	}
}

// WithListBySeriesEventType filters history to a specific event type.
func WithListBySeriesEventType(t HistoryEventType) ListBySeriesOption {
	return func(r *resty.Request) {
		r.SetQueryParam("eventType", string(t))
	}
}

// WithListBySeriesIncludeSeries embeds the parent series in each record.
func WithListBySeriesIncludeSeries(v bool) ListBySeriesOption {
	return func(r *resty.Request) {
		r.SetQueryParam("includeSeries", strconv.FormatBool(v))
	}
}

// WithListBySeriesIncludeEpisode embeds the episode in each record.
func WithListBySeriesIncludeEpisode(v bool) ListBySeriesOption {
	return func(r *resty.Request) {
		r.SetQueryParam("includeEpisode", strconv.FormatBool(v))
	}
}

// ListBySeries returns history records for a series (optionally scoped to a
// single season). Unlike List, this is not paginated.
func (s *HistoryService) ListBySeries(ctx context.Context, opts ...ListBySeriesOption) ([]HistoryRecord, error) {
	var result []HistoryRecord

	req := s.client.R().SetContext(ctx).SetResult(&result)
	for _, o := range opts {
		o(req)
	}

	resp, err := req.Get("/api/v3/history/series")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list history by series: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list history by series: %w", err)
	}

	return result, nil
}

// Failed marks a history record as failed, triggering Sonarr to search for a
// replacement.
func (s *HistoryService) Failed(ctx context.Context, id int) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetPathParam("id", strconv.Itoa(id)).
		Post("/api/v3/history/failed/{id}")
	if err != nil {
		return fmt.Errorf("sonarr: mark history %d failed: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: mark history %d failed: %w", id, err)
	}

	return nil
}
