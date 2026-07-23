package sonarr

import (
	"context"
	"fmt"
	"strconv"

	"github.com/go-resty/resty/v2"
)

// CalendarService handles communication with the /calendar endpoints.
type CalendarService service

// ListCalendarOption configures CalendarService.List.
type ListCalendarOption func(*resty.Request)

// WithCalendarStart filters the calendar to episodes airing on or after the given
// RFC3339 date-time.
func WithCalendarStart(start string) ListCalendarOption {
	return func(r *resty.Request) {
		r.SetQueryParam("start", start)
	}
}

// WithCalendarEnd filters the calendar to episodes airing on or before the given
// RFC3339 date-time.
func WithCalendarEnd(end string) ListCalendarOption {
	return func(r *resty.Request) {
		r.SetQueryParam("end", end)
	}
}

// WithCalendarUnmonitored includes unmonitored episodes in the response.
func WithCalendarUnmonitored(v bool) ListCalendarOption {
	return func(r *resty.Request) {
		r.SetQueryParam("unmonitored", strconv.FormatBool(v))
	}
}

// WithCalendarIncludeSeries embeds the parent series in each episode.
func WithCalendarIncludeSeries(v bool) ListCalendarOption {
	return func(r *resty.Request) {
		r.SetQueryParam("includeSeries", strconv.FormatBool(v))
	}
}

// WithCalendarIncludeEpisodeFile embeds the episode file in each episode.
func WithCalendarIncludeEpisodeFile(v bool) ListCalendarOption {
	return func(r *resty.Request) {
		r.SetQueryParam("includeEpisodeFile", strconv.FormatBool(v))
	}
}

// WithCalendarIncludeEpisodeImages includes episode images in the response.
func WithCalendarIncludeEpisodeImages(v bool) ListCalendarOption {
	return func(r *resty.Request) {
		r.SetQueryParam("includeEpisodeImages", strconv.FormatBool(v))
	}
}

// WithCalendarTags filters the calendar to series with any of the given tags,
// as a comma-separated list of tag IDs.
func WithCalendarTags(tags string) ListCalendarOption {
	return func(r *resty.Request) {
		r.SetQueryParam("tags", tags)
	}
}

// List returns episodes airing within the given window.
func (s *CalendarService) List(ctx context.Context, opts ...ListCalendarOption) ([]Episode, error) {
	var result []Episode

	req := s.client.R().SetContext(ctx).SetResult(&result)
	for _, o := range opts {
		o(req)
	}

	resp, err := req.Get("/api/v3/calendar")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list calendar: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list calendar: %w", err)
	}

	return result, nil
}

// Get returns a single calendar episode by ID.
func (s *CalendarService) Get(ctx context.Context, id int) (*Episode, error) {
	result := &Episode{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Get("/api/v3/calendar/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get calendar episode %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get calendar episode %d: %w", id, err)
	}

	return result, nil
}
