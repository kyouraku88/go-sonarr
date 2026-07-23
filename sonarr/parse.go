package sonarr

import (
	"context"
	"fmt"

	"github.com/go-resty/resty/v2"
)

// ParseService handles communication with the /parse endpoint.
type ParseService service

// SeriesTitleInfo is the series title as extracted from a parsed release title.
type SeriesTitleInfo struct {
	Title            string   `json:"title,omitempty"`
	TitleWithoutYear string   `json:"titleWithoutYear,omitempty"`
	Year             int      `json:"year"`
	AllTitles        []string `json:"allTitles,omitempty"`
}

// ParsedEpisodeInfo is the structured information extracted from a release title.
type ParsedEpisodeInfo struct {
	ReleaseTitle                  string           `json:"releaseTitle,omitempty"`
	SeriesTitle                   string           `json:"seriesTitle,omitempty"`
	SeriesTitleInfo               *SeriesTitleInfo `json:"seriesTitleInfo,omitempty"`
	Quality                       QualityModel     `json:"quality"`
	SeasonNumber                  int              `json:"seasonNumber"`
	EpisodeNumbers                []int            `json:"episodeNumbers,omitempty"`
	AbsoluteEpisodeNumbers        []int            `json:"absoluteEpisodeNumbers,omitempty"`
	SpecialAbsoluteEpisodeNumbers []float64        `json:"specialAbsoluteEpisodeNumbers,omitempty"`
	AirDate                       string           `json:"airDate,omitempty"`
	Languages                     []Language       `json:"languages,omitempty"`
	FullSeason                    bool             `json:"fullSeason"`
	IsPartialSeason               bool             `json:"isPartialSeason"`
	IsMultiSeason                 bool             `json:"isMultiSeason"`
	IsSeasonExtra                 bool             `json:"isSeasonExtra"`
	IsSplitEpisode                bool             `json:"isSplitEpisode"`
	IsMiniSeries                  bool             `json:"isMiniSeries"`
	Special                       bool             `json:"special"`
	ReleaseGroup                  string           `json:"releaseGroup,omitempty"`
	ReleaseHash                   string           `json:"releaseHash,omitempty"`
	SeasonPart                    int              `json:"seasonPart"`
	ReleaseTokens                 string           `json:"releaseTokens,omitempty"`
	DailyPart                     *int             `json:"dailyPart,omitempty"`
	IsDaily                       bool             `json:"isDaily,omitempty"`
	IsAbsoluteNumbering           bool             `json:"isAbsoluteNumbering,omitempty"`
	IsPossibleSpecialEpisode      bool             `json:"isPossibleSpecialEpisode,omitempty"`
	IsPossibleSceneSeasonSpecial  bool             `json:"isPossibleSceneSeasonSpecial,omitempty"`
	ReleaseType                   ReleaseType      `json:"releaseType"`
}

// ParseResult is the outcome of parsing a release title (and optionally a path).
type ParseResult struct {
	ID                int                `json:"id"`
	Title             string             `json:"title,omitempty"`
	ParsedEpisodeInfo *ParsedEpisodeInfo `json:"parsedEpisodeInfo,omitempty"`
	Series            *Series            `json:"series,omitempty"`
	Episodes          []Episode          `json:"episodes,omitempty"`
	Languages         []Language         `json:"languages,omitempty"`
	CustomFormats     []CustomFormat     `json:"customFormats,omitempty"`
	CustomFormatScore int                `json:"customFormatScore"`
}

// ParseOption configures ParseService.Parse.
type ParseOption func(*resty.Request)

// WithParseTitle sets the release title to parse.
func WithParseTitle(title string) ParseOption {
	return func(r *resty.Request) {
		r.SetQueryParam("title", title)
	}
}

// WithParsePath sets the file path to parse.
func WithParsePath(path string) ParseOption {
	return func(r *resty.Request) {
		r.SetQueryParam("path", path)
	}
}

// Parse parses a release title (and/or path) into structured episode information.
func (s *ParseService) Parse(ctx context.Context, opts ...ParseOption) (*ParseResult, error) {
	result := &ParseResult{}

	req := s.client.R().SetContext(ctx).SetResult(result)
	for _, o := range opts {
		o(req)
	}

	resp, err := req.Get("/api/v3/parse")
	if err != nil {
		return nil, fmt.Errorf("sonarr: parse: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: parse: %w", err)
	}

	return result, nil
}
