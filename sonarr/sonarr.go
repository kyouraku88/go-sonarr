// Package sonarr provides a client for the Sonarr v3 API.
package sonarr

import (
	"context"
	"errors"
	"iter"
	"net/http"
	"slices"
	"strconv"

	"github.com/go-resty/resty/v2"
)

// Sonarr is a client for the Sonarr v3 API.
type Sonarr struct {
	common service

	AutoTagging         *AutoTaggingService
	Blocklist           *BlocklistService
	Calendar            *CalendarService
	Command             *CommandService
	Config              *ConfigService
	CustomFilter        *CustomFilterService
	CustomFormat        *CustomFormatService
	DelayProfile        *DelayProfileService
	DownloadClient      *DownloadClientService
	Episode             *EpisodeService
	EpisodeFile         *EpisodeFileService
	Filesystem          *FilesystemService
	History             *HistoryService
	ImportList          *ImportListService
	ImportListExclusion *ImportListExclusionService
	Indexer             *IndexerService
	IndexerFlag         *IndexerFlagService
	Language            *LanguageService
	LanguageProfile     *LanguageProfileService
	Localization        *LocalizationService
	Log                 *LogService
	ManualImport        *ManualImportService
	Metadata            *MetadataService
	Notification        *NotificationService
	Parse               *ParseService
	QualityDefinition   *QualityDefinitionService
	QualityProfile      *QualityProfileService
	Queue               *QueueService
	Release             *ReleaseService
	ReleaseProfile      *ReleaseProfileService
	RemotePathMapping   *RemotePathMappingService
	Rename              *RenameService
	RootFolder          *RootFolderService
	SeasonPass          *SeasonPassService
	Series              *SeriesService
	SeriesEditor        *SeriesEditorService
	System              *SystemService
	Tag                 *TagService
	Wanted              *WantedService
}

type service struct {
	client *resty.Client
}

// ClientOption configures the Sonarr client.
type ClientOption func(*clientConfig) error

type clientConfig struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

// WithBaseURL sets the base URL of the Sonarr instance, e.g. "http://localhost:8989".
func WithBaseURL(url string) ClientOption {
	return func(c *clientConfig) error {
		c.baseURL = url
		return nil
	}
}

// WithAPIKey sets the API key used to authenticate against the Sonarr instance.
func WithAPIKey(key string) ClientOption {
	return func(c *clientConfig) error {
		c.apiKey = key
		return nil
	}
}

// WithHTTPClient sets a custom *http.Client used to perform requests.
func WithHTTPClient(hc *http.Client) ClientOption {
	return func(c *clientConfig) error {
		c.httpClient = hc
		return nil
	}
}

// New creates a new Sonarr API client.
func New(opts ...ClientOption) (*Sonarr, error) {
	cfg := &clientConfig{}
	for _, o := range opts {
		if err := o(cfg); err != nil {
			return nil, err
		}
	}

	if cfg.baseURL == "" {
		return nil, errors.New("sonarr: base URL is required")
	}

	if cfg.apiKey == "" {
		return nil, errors.New("sonarr: API key is required")
	}

	rc := resty.New().
		SetBaseURL(cfg.baseURL).
		SetHeader("X-Api-Key", cfg.apiKey)
	if cfg.httpClient != nil {
		rc.SetTransport(cfg.httpClient.Transport)
	}

	r := &Sonarr{}
	r.common.client = rc

	r.AutoTagging = (*AutoTaggingService)(&r.common)
	r.Blocklist = (*BlocklistService)(&r.common)
	r.Calendar = (*CalendarService)(&r.common)
	r.Command = (*CommandService)(&r.common)
	r.Config = (*ConfigService)(&r.common)
	r.CustomFilter = (*CustomFilterService)(&r.common)
	r.CustomFormat = (*CustomFormatService)(&r.common)
	r.DelayProfile = (*DelayProfileService)(&r.common)
	r.DownloadClient = (*DownloadClientService)(&r.common)
	r.Episode = (*EpisodeService)(&r.common)
	r.EpisodeFile = (*EpisodeFileService)(&r.common)
	r.Filesystem = (*FilesystemService)(&r.common)
	r.History = (*HistoryService)(&r.common)
	r.ImportList = (*ImportListService)(&r.common)
	r.ImportListExclusion = (*ImportListExclusionService)(&r.common)
	r.Indexer = (*IndexerService)(&r.common)
	r.IndexerFlag = (*IndexerFlagService)(&r.common)
	r.Language = (*LanguageService)(&r.common)
	r.LanguageProfile = (*LanguageProfileService)(&r.common)
	r.Localization = (*LocalizationService)(&r.common)
	r.Log = (*LogService)(&r.common)
	r.ManualImport = (*ManualImportService)(&r.common)
	r.Metadata = (*MetadataService)(&r.common)
	r.Notification = (*NotificationService)(&r.common)
	r.Parse = (*ParseService)(&r.common)
	r.QualityDefinition = (*QualityDefinitionService)(&r.common)
	r.QualityProfile = (*QualityProfileService)(&r.common)
	r.Queue = (*QueueService)(&r.common)
	r.Release = (*ReleaseService)(&r.common)
	r.ReleaseProfile = (*ReleaseProfileService)(&r.common)
	r.RemotePathMapping = (*RemotePathMappingService)(&r.common)
	r.Rename = (*RenameService)(&r.common)
	r.RootFolder = (*RootFolderService)(&r.common)
	r.SeasonPass = (*SeasonPassService)(&r.common)
	r.Series = (*SeriesService)(&r.common)
	r.SeriesEditor = (*SeriesEditorService)(&r.common)
	r.System = (*SystemService)(&r.common)
	r.Tag = (*TagService)(&r.common)
	r.Wanted = (*WantedService)(&r.common)

	return r, nil
}

// PagedResult is the body-based pagination envelope used by Sonarr v3's list endpoints.
type PagedResult[T any] struct {
	Page         int `json:"page"`
	PageSize     int `json:"pageSize"`
	TotalRecords int `json:"totalRecords"`
	Records      []T `json:"records"`
}

// paginate turns a single-page list method into an iter.Seq2 that walks every page.
func paginate[T any, O ~func(*resty.Request)](
	ctx context.Context,
	getPage func(context.Context, ...O) (*PagedResult[T], error),
	opts ...O,
) iter.Seq2[PagedResult[T], error] {
	return func(yield func(PagedResult[T], error) bool) {
		page := 1
		for {
			p := page
			pageOpt := O(func(r *resty.Request) {
				r.SetQueryParam("page", strconv.Itoa(p))
			})

			result, err := getPage(ctx, append(slices.Clone(opts), pageOpt)...)
			if err != nil {
				yield(PagedResult[T]{}, err)
				return
			}

			if !yield(*result, nil) {
				return
			}

			if result.PageSize == 0 || page*result.PageSize >= result.TotalRecords {
				return
			}

			page++
		}
	}
}

// Series-related enums.

// SeriesStatusType is the airing status of a series.
type SeriesStatusType string

// SeriesStatusType values.
const (
	SeriesStatusContinuing SeriesStatusType = "continuing"
	SeriesStatusEnded      SeriesStatusType = "ended"
	SeriesStatusUpcoming   SeriesStatusType = "upcoming"
	SeriesStatusDeleted    SeriesStatusType = "deleted"
)

// SeriesType describes how a series is numbered/scheduled.
type SeriesType string

// SeriesType values.
const (
	SeriesTypeStandard SeriesType = "standard"
	SeriesTypeDaily    SeriesType = "daily"
	SeriesTypeAnime    SeriesType = "anime"
)

// NewItemMonitorType controls whether newly added seasons/episodes are monitored.
type NewItemMonitorType string

// NewItemMonitorType values.
const (
	NewItemMonitorAll  NewItemMonitorType = "all"
	NewItemMonitorNone NewItemMonitorType = "none"
)

// MonitorType controls which episodes get monitored when a series is added.
type MonitorType string

// MonitorType values.
const (
	MonitorUnknown           MonitorType = "unknown"
	MonitorAll               MonitorType = "all"
	MonitorFuture            MonitorType = "future"
	MonitorMissing           MonitorType = "missing"
	MonitorExisting          MonitorType = "existing"
	MonitorFirstSeason       MonitorType = "firstSeason"
	MonitorLastSeason        MonitorType = "lastSeason"
	MonitorLatestSeason      MonitorType = "latestSeason"
	MonitorPilot             MonitorType = "pilot"
	MonitorRecent            MonitorType = "recent"
	MonitorSpecials          MonitorType = "monitorSpecials"
	MonitorUnmonitorSpecials MonitorType = "unmonitorSpecials"
	MonitorNone              MonitorType = "none"
	MonitorSkip              MonitorType = "skip"
)

// MediaCoverType is the kind of image a MediaCover represents.
type MediaCoverType string

// MediaCoverType values.
const (
	MediaCoverUnknown    MediaCoverType = "unknown"
	MediaCoverPoster     MediaCoverType = "poster"
	MediaCoverBanner     MediaCoverType = "banner"
	MediaCoverFanart     MediaCoverType = "fanart"
	MediaCoverScreenshot MediaCoverType = "screenshot"
	MediaCoverHeadshot   MediaCoverType = "headshot"
	MediaCoverClearLogo  MediaCoverType = "clearlogo"
)

// QualitySource is the origin/source of a release's quality.
type QualitySource string

// QualitySource values.
const (
	QualitySourceUnknown       QualitySource = "unknown"
	QualitySourceTelevision    QualitySource = "television"
	QualitySourceTelevisionRaw QualitySource = "televisionRaw"
	QualitySourceWeb           QualitySource = "web"
	QualitySourceWebRip        QualitySource = "webRip"
	QualitySourceDVD           QualitySource = "dvd"
	QualitySourceBluray        QualitySource = "bluray"
	QualitySourceBlurayRaw     QualitySource = "blurayRaw"
)

// ReleaseType describes the scope of a release (single episode, multi-episode, season pack).
type ReleaseType string

// ReleaseType values.
const (
	ReleaseTypeUnknown       ReleaseType = "unknown"
	ReleaseTypeSingleEpisode ReleaseType = "singleEpisode"
	ReleaseTypeMultiEpisode  ReleaseType = "multiEpisode"
	ReleaseTypeSeasonPack    ReleaseType = "seasonPack"
)

// ApplyTags controls how a bulk edit's Tags field is applied to existing tags.
type ApplyTags string

// ApplyTags values.
const (
	ApplyTagsAdd     ApplyTags = "add"
	ApplyTagsRemove  ApplyTags = "remove"
	ApplyTagsReplace ApplyTags = "replace"
)

// DownloadProtocol is the transport protocol used by a download client, indexer,
// or release (usenet vs torrent). Referenced by DownloadClient, Indexer, ImportList,
// Queue, Release, History, and Blocklist.
type DownloadProtocol string

// DownloadProtocol values.
const (
	DownloadProtocolUnknown DownloadProtocol = "unknown"
	DownloadProtocolUsenet  DownloadProtocol = "usenet"
	DownloadProtocolTorrent DownloadProtocol = "torrent"
)

// Shared DTOs.

// MediaCover is an image associated with a series or episode.
type MediaCover struct {
	CoverType MediaCoverType `json:"coverType"`
	URL       string         `json:"url"`
	RemoteURL string         `json:"remoteUrl"`
}

// Language identifies a spoken/subtitle language.
type Language struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// Ratings is an aggregate external rating.
type Ratings struct {
	Votes int     `json:"votes"`
	Value float64 `json:"value"`
}

// AlternateTitle is an alternate/scene title for a series.
type AlternateTitle struct {
	Title             string `json:"title"`
	SeasonNumber      *int   `json:"seasonNumber,omitempty"`
	SceneSeasonNumber *int   `json:"sceneSeasonNumber,omitempty"`
	SceneOrigin       string `json:"sceneOrigin,omitempty"`
	Comment           string `json:"comment,omitempty"`
}

// AddSeriesOptions controls episode monitoring/searching behavior when adding a series.
type AddSeriesOptions struct {
	IgnoreEpisodesWithFiles      bool        `json:"ignoreEpisodesWithFiles"`
	IgnoreEpisodesWithoutFiles   bool        `json:"ignoreEpisodesWithoutFiles"`
	Monitor                      MonitorType `json:"monitor"`
	SearchForMissingEpisodes     bool        `json:"searchForMissingEpisodes"`
	SearchForCutoffUnmetEpisodes bool        `json:"searchForCutoffUnmetEpisodes"`
}

// Quality identifies a quality level (resolution/source).
type Quality struct {
	ID         int           `json:"id"`
	Name       string        `json:"name"`
	Source     QualitySource `json:"source"`
	Resolution int           `json:"resolution"`
}

// Revision distinguishes proper/repack releases of the same quality.
type Revision struct {
	Version  int  `json:"version"`
	Real     int  `json:"real"`
	IsRepack bool `json:"isRepack"`
}

// QualityModel pairs a Quality with its Revision.
type QualityModel struct {
	Quality  Quality  `json:"quality"`
	Revision Revision `json:"revision"`
}

// MediaInfo is the media analysis (codecs, streams) of an episode file.
type MediaInfo struct {
	ID                    int     `json:"id"`
	AudioBitrate          int64   `json:"audioBitrate"`
	AudioChannels         float64 `json:"audioChannels"`
	AudioCodec            string  `json:"audioCodec"`
	AudioLanguages        string  `json:"audioLanguages"`
	AudioStreamCount      int     `json:"audioStreamCount"`
	VideoBitDepth         int     `json:"videoBitDepth"`
	VideoBitrate          int64   `json:"videoBitrate"`
	VideoCodec            string  `json:"videoCodec"`
	VideoFps              float64 `json:"videoFps"`
	VideoDynamicRange     string  `json:"videoDynamicRange"`
	VideoDynamicRangeType string  `json:"videoDynamicRangeType"`
	Resolution            string  `json:"resolution"`
	RunTime               string  `json:"runTime"`
	ScanType              string  `json:"scanType"`
	Subtitles             string  `json:"subtitles"`
}

// PrivacyLevel controls how a Field's value is masked in the UI/API.
type PrivacyLevel string

// PrivacyLevel values.
const (
	PrivacyLevelNormal   PrivacyLevel = "normal"
	PrivacyLevelPassword PrivacyLevel = "password"
	PrivacyLevelAPIKey   PrivacyLevel = "apiKey"
	PrivacyLevelUserName PrivacyLevel = "userName"
)

// SelectOption is one choice in a Field's select list.
type SelectOption struct {
	Value int    `json:"value"`
	Name  string `json:"name"`
	Order int    `json:"order"`
	Hint  string `json:"hint,omitempty"`
}

// Field is a single configurable option on a provider (indexer, download client,
// import list, notification, metadata, or custom format specification).
type Field struct {
	Order                       int            `json:"order"`
	Name                        string         `json:"name"`
	Label                       string         `json:"label,omitempty"`
	Unit                        string         `json:"unit,omitempty"`
	HelpText                    string         `json:"helpText,omitempty"`
	HelpTextWarning             string         `json:"helpTextWarning,omitempty"`
	HelpLink                    string         `json:"helpLink,omitempty"`
	Value                       any            `json:"value,omitempty"`
	Type                        string         `json:"type,omitempty"`
	Advanced                    bool           `json:"advanced"`
	SelectOptions               []SelectOption `json:"selectOptions,omitempty"`
	SelectOptionsProviderAction string         `json:"selectOptionsProviderAction,omitempty"`
	Section                     string         `json:"section,omitempty"`
	Hidden                      string         `json:"hidden,omitempty"`
	Privacy                     PrivacyLevel   `json:"privacy,omitempty"`
	Placeholder                 string         `json:"placeholder,omitempty"`
	IsFloat                     bool           `json:"isFloat"`
}

// CustomFormatSpecification is a single condition within a CustomFormat.
type CustomFormatSpecification struct {
	ID                 int                         `json:"id,omitempty"`
	Name               string                      `json:"name"`
	Implementation     string                      `json:"implementation"`
	ImplementationName string                      `json:"implementationName,omitempty"`
	InfoLink           string                      `json:"infoLink,omitempty"`
	Negate             bool                        `json:"negate"`
	Required           bool                        `json:"required"`
	Fields             []Field                     `json:"fields,omitempty"`
	Presets            []CustomFormatSpecification `json:"presets,omitempty"`
}

// CustomFormat is a named set of matching rules used to score releases.
type CustomFormat struct {
	ID                              int                         `json:"id,omitempty"`
	Name                            string                      `json:"name"`
	IncludeCustomFormatWhenRenaming *bool                       `json:"includeCustomFormatWhenRenaming,omitempty"`
	Specifications                  []CustomFormatSpecification `json:"specifications,omitempty"`
}

// EpisodeFile is a file on disk associated with an Episode.
type EpisodeFile struct {
	ID                  int            `json:"id"`
	SeriesID            int            `json:"seriesId"`
	SeasonNumber        int            `json:"seasonNumber"`
	RelativePath        string         `json:"relativePath"`
	Path                string         `json:"path"`
	Size                int64          `json:"size"`
	DateAdded           string         `json:"dateAdded"`
	SceneName           string         `json:"sceneName,omitempty"`
	ReleaseGroup        string         `json:"releaseGroup,omitempty"`
	Languages           []Language     `json:"languages,omitempty"`
	Quality             QualityModel   `json:"quality"`
	CustomFormats       []CustomFormat `json:"customFormats,omitempty"`
	CustomFormatScore   int            `json:"customFormatScore"`
	IndexerFlags        int            `json:"indexerFlags"`
	ReleaseType         ReleaseType    `json:"releaseType"`
	MediaInfo           *MediaInfo     `json:"mediaInfo,omitempty"`
	QualityCutoffNotMet bool           `json:"qualityCutoffNotMet"`
}

// SeasonStatistics summarizes on-disk/aired counts for a single season.
type SeasonStatistics struct {
	NextAiring        string   `json:"nextAiring,omitempty"`
	PreviousAiring    string   `json:"previousAiring,omitempty"`
	EpisodeFileCount  int      `json:"episodeFileCount"`
	EpisodeCount      int      `json:"episodeCount"`
	TotalEpisodeCount int      `json:"totalEpisodeCount"`
	SizeOnDisk        int64    `json:"sizeOnDisk"`
	ReleaseGroups     []string `json:"releaseGroups,omitempty"`
	PercentOfEpisodes float64  `json:"percentOfEpisodes"`
}

// Season is a single season of a Series.
type Season struct {
	SeasonNumber int               `json:"seasonNumber"`
	Monitored    bool              `json:"monitored"`
	Statistics   *SeasonStatistics `json:"statistics,omitempty"`
	Images       []MediaCover      `json:"images,omitempty"`
}

// SeriesStatistics summarizes on-disk/aired counts across a Series.
type SeriesStatistics struct {
	SeasonCount       int      `json:"seasonCount"`
	EpisodeFileCount  int      `json:"episodeFileCount"`
	EpisodeCount      int      `json:"episodeCount"`
	TotalEpisodeCount int      `json:"totalEpisodeCount"`
	SizeOnDisk        int64    `json:"sizeOnDisk"`
	ReleaseGroups     []string `json:"releaseGroups,omitempty"`
	PercentOfEpisodes float64  `json:"percentOfEpisodes"`
}

// Series is a TV series tracked by Sonarr.
type Series struct {
	ID                int                `json:"id"`
	Title             string             `json:"title"`
	AlternateTitles   []AlternateTitle   `json:"alternateTitles,omitempty"`
	SortTitle         string             `json:"sortTitle,omitempty"`
	Status            SeriesStatusType   `json:"status"`
	Ended             bool               `json:"ended"`
	ProfileName       string             `json:"profileName,omitempty"`
	Overview          string             `json:"overview,omitempty"`
	NextAiring        string             `json:"nextAiring,omitempty"`
	PreviousAiring    string             `json:"previousAiring,omitempty"`
	Network           string             `json:"network,omitempty"`
	AirTime           string             `json:"airTime,omitempty"`
	Images            []MediaCover       `json:"images,omitempty"`
	OriginalLanguage  Language           `json:"originalLanguage"`
	RemotePoster      string             `json:"remotePoster,omitempty"`
	Seasons           []Season           `json:"seasons,omitempty"`
	Year              int                `json:"year"`
	Path              string             `json:"path,omitempty"`
	QualityProfileID  int                `json:"qualityProfileId"`
	SeasonFolder      bool               `json:"seasonFolder"`
	Monitored         bool               `json:"monitored"`
	MonitorNewItems   NewItemMonitorType `json:"monitorNewItems"`
	UseSceneNumbering bool               `json:"useSceneNumbering"`
	Runtime           int                `json:"runtime"`
	TvdbID            int                `json:"tvdbId"`
	TvRageID          int                `json:"tvRageId"`
	TvMazeID          int                `json:"tvMazeId"`
	TmdbID            int                `json:"tmdbId"`
	FirstAired        string             `json:"firstAired,omitempty"`
	LastAired         string             `json:"lastAired,omitempty"`
	SeriesType        SeriesType         `json:"seriesType"`
	CleanTitle        string             `json:"cleanTitle,omitempty"`
	ImdbID            string             `json:"imdbId,omitempty"`
	TitleSlug         string             `json:"titleSlug,omitempty"`
	RootFolderPath    string             `json:"rootFolderPath,omitempty"`
	Folder            string             `json:"folder,omitempty"`
	Certification     string             `json:"certification,omitempty"`
	Genres            []string           `json:"genres,omitempty"`
	Tags              []int              `json:"tags,omitempty"`
	Added             string             `json:"added,omitempty"`
	AddOptions        *AddSeriesOptions  `json:"addOptions,omitempty"`
	Ratings           Ratings            `json:"ratings"`
	Statistics        *SeriesStatistics  `json:"statistics,omitempty"`
}

// Episode is a single episode of a Series.
type Episode struct {
	ID                         int          `json:"id"`
	SeriesID                   int          `json:"seriesId"`
	TvdbID                     int          `json:"tvdbId"`
	EpisodeFileID              int          `json:"episodeFileId"`
	SeasonNumber               int          `json:"seasonNumber"`
	EpisodeNumber              int          `json:"episodeNumber"`
	Title                      string       `json:"title,omitempty"`
	AirDate                    string       `json:"airDate,omitempty"`
	AirDateUtc                 string       `json:"airDateUtc,omitempty"`
	LastSearchTime             string       `json:"lastSearchTime,omitempty"`
	Runtime                    int          `json:"runtime"`
	FinaleType                 string       `json:"finaleType,omitempty"`
	Overview                   string       `json:"overview,omitempty"`
	EpisodeFile                *EpisodeFile `json:"episodeFile,omitempty"`
	HasFile                    bool         `json:"hasFile"`
	Monitored                  bool         `json:"monitored"`
	AbsoluteEpisodeNumber      *int         `json:"absoluteEpisodeNumber,omitempty"`
	SceneAbsoluteEpisodeNumber *int         `json:"sceneAbsoluteEpisodeNumber,omitempty"`
	SceneEpisodeNumber         *int         `json:"sceneEpisodeNumber,omitempty"`
	SceneSeasonNumber          *int         `json:"sceneSeasonNumber,omitempty"`
	UnverifiedSceneNumbering   bool         `json:"unverifiedSceneNumbering"`
	EndTime                    string       `json:"endTime,omitempty"`
	GrabDate                   string       `json:"grabDate,omitempty"`
	Series                     *Series      `json:"series,omitempty"`
	Images                     []MediaCover `json:"images,omitempty"`
}
