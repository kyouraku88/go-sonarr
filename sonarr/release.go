package sonarr

import (
	"context"
	"fmt"
	"strconv"

	"github.com/go-resty/resty/v2"
)

// ReleaseService handles communication with the /release endpoints.
type ReleaseService service

// ReleaseEpisode is per-episode metadata mapped onto a Release when Sonarr
// resolves scene numbering against the local series.
type ReleaseEpisode struct {
	ID                    int    `json:"id"`
	SeasonNumber          int    `json:"seasonNumber"`
	EpisodeNumber         int    `json:"episodeNumber"`
	AbsoluteEpisodeNumber *int   `json:"absoluteEpisodeNumber,omitempty"`
	Title                 string `json:"title,omitempty"`
}

// Release is a single search result returned by an indexer.
type Release struct {
	ID                           int              `json:"id,omitempty"`
	GUID                         string           `json:"guid,omitempty"`
	Quality                      QualityModel     `json:"quality"`
	QualityWeight                int              `json:"qualityWeight"`
	Age                          int              `json:"age"`
	AgeHours                     float64          `json:"ageHours"`
	AgeMinutes                   float64          `json:"ageMinutes"`
	Size                         int64            `json:"size"`
	IndexerID                    int              `json:"indexerId"`
	Indexer                      string           `json:"indexer,omitempty"`
	ReleaseGroup                 string           `json:"releaseGroup,omitempty"`
	SubGroup                     string           `json:"subGroup,omitempty"`
	ReleaseHash                  string           `json:"releaseHash,omitempty"`
	Title                        string           `json:"title,omitempty"`
	FullSeason                   bool             `json:"fullSeason"`
	SceneSource                  bool             `json:"sceneSource"`
	SeasonNumber                 int              `json:"seasonNumber"`
	Languages                    []Language       `json:"languages,omitempty"`
	LanguageWeight               int              `json:"languageWeight"`
	AirDate                      string           `json:"airDate,omitempty"`
	SeriesTitle                  string           `json:"seriesTitle,omitempty"`
	EpisodeNumbers               []int            `json:"episodeNumbers,omitempty"`
	AbsoluteEpisodeNumbers       []int            `json:"absoluteEpisodeNumbers,omitempty"`
	MappedSeasonNumber           *int             `json:"mappedSeasonNumber,omitempty"`
	MappedEpisodeNumbers         []int            `json:"mappedEpisodeNumbers,omitempty"`
	MappedAbsoluteEpisodeNumbers []int            `json:"mappedAbsoluteEpisodeNumbers,omitempty"`
	MappedSeriesID               *int             `json:"mappedSeriesId,omitempty"`
	MappedEpisodeInfo            []ReleaseEpisode `json:"mappedEpisodeInfo,omitempty"`
	Approved                     bool             `json:"approved"`
	TemporarilyRejected          bool             `json:"temporarilyRejected"`
	Rejected                     bool             `json:"rejected"`
	TvdbID                       int              `json:"tvdbId"`
	TvRageID                     int              `json:"tvRageId"`
	ImdbID                       string           `json:"imdbId,omitempty"`
	Rejections                   []string         `json:"rejections,omitempty"`
	PublishDate                  string           `json:"publishDate"`
	CommentURL                   string           `json:"commentUrl,omitempty"`
	DownloadURL                  string           `json:"downloadUrl,omitempty"`
	InfoURL                      string           `json:"infoUrl,omitempty"`
	EpisodeRequested             bool             `json:"episodeRequested"`
	DownloadAllowed              bool             `json:"downloadAllowed"`
	ReleaseWeight                int              `json:"releaseWeight"`
	CustomFormats                []CustomFormat   `json:"customFormats,omitempty"`
	CustomFormatScore            int              `json:"customFormatScore"`
	SceneMapping                 *AlternateTitle  `json:"sceneMapping,omitempty"`
	MagnetURL                    string           `json:"magnetUrl,omitempty"`
	InfoHash                     string           `json:"infoHash,omitempty"`
	Seeders                      *int             `json:"seeders,omitempty"`
	Leechers                     *int             `json:"leechers,omitempty"`
	Protocol                     DownloadProtocol `json:"protocol"`
	IndexerFlags                 int              `json:"indexerFlags"`
	IsDaily                      bool             `json:"isDaily"`
	IsAbsoluteNumbering          bool             `json:"isAbsoluteNumbering"`
	IsPossibleSpecialEpisode     bool             `json:"isPossibleSpecialEpisode"`
	Special                      bool             `json:"special"`
	SeriesID                     *int             `json:"seriesId,omitempty"`
	EpisodeID                    *int             `json:"episodeId,omitempty"`
	EpisodeIDs                   []int            `json:"episodeIds,omitempty"`
	DownloadClientID             *int             `json:"downloadClientId,omitempty"`
	DownloadClient               string           `json:"downloadClient,omitempty"`
	ShouldOverride               *bool            `json:"shouldOverride,omitempty"`
}

// ListReleaseOption configures ReleaseService.List.
type ListReleaseOption func(*resty.Request)

// WithReleaseSeriesID filters the release search to a single series.
func WithReleaseSeriesID(id int) ListReleaseOption {
	return func(r *resty.Request) {
		r.SetQueryParam("seriesId", strconv.Itoa(id))
	}
}

// WithReleaseEpisodeID filters the release search to a single episode.
func WithReleaseEpisodeID(id int) ListReleaseOption {
	return func(r *resty.Request) {
		r.SetQueryParam("episodeId", strconv.Itoa(id))
	}
}

// WithReleaseSeasonNumber filters the release search to a single season.
func WithReleaseSeasonNumber(n int) ListReleaseOption {
	return func(r *resty.Request) {
		r.SetQueryParam("seasonNumber", strconv.Itoa(n))
	}
}

// List searches indexers for releases, optionally filtered by series, episode, or season.
func (s *ReleaseService) List(ctx context.Context, opts ...ListReleaseOption) ([]Release, error) {
	var result []Release

	req := s.client.R().SetContext(ctx).SetResult(&result)
	for _, o := range opts {
		o(req)
	}

	resp, err := req.Get("/api/v3/release")
	if err != nil {
		return nil, fmt.Errorf("sonarr: list releases: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: list releases: %w", err)
	}

	return result, nil
}

// Grab downloads a previously searched release, identified by its GUID and IndexerID.
func (s *ReleaseService) Grab(ctx context.Context, body Release) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		Post("/api/v3/release")
	if err != nil {
		return fmt.Errorf("sonarr: grab release: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: grab release: %w", err)
	}

	return nil
}

// Push submits a raw release (e.g. from a browser extension or RSS reader) for
// Sonarr to evaluate and grab as if it had appeared in a normal search.
func (s *ReleaseService) Push(ctx context.Context, body Release) ([]Release, error) {
	var result []Release

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(&result).
		Post("/api/v3/release/push")
	if err != nil {
		return nil, fmt.Errorf("sonarr: push release: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: push release: %w", err)
	}

	return result, nil
}
