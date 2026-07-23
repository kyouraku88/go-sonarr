package sonarr

import (
	"context"
	"fmt"
	"strconv"
)

// ConfigService handles communication with Sonarr's singleton configuration
// endpoints: host, ui, naming, mediamanagement, downloadclient, importlist,
// and indexer.
type ConfigService service

// Host-related enums.
//
// AuthenticationType and UpdateMechanism are also referenced by SystemService
// (see system.go); they're defined here since they originate from
// HostConfigResource, which this file owns.

// AuthenticationType is the authentication method used by Sonarr's web UI/API.
type AuthenticationType string

// AuthenticationType values.
const (
	AuthenticationTypeNone     AuthenticationType = "none"
	AuthenticationTypeBasic    AuthenticationType = "basic"
	AuthenticationTypeForms    AuthenticationType = "forms"
	AuthenticationTypeExternal AuthenticationType = "external"
)

// UpdateMechanism is how Sonarr applies application updates.
type UpdateMechanism string

// UpdateMechanism values.
const (
	UpdateMechanismBuiltIn  UpdateMechanism = "builtIn"
	UpdateMechanismScript   UpdateMechanism = "script"
	UpdateMechanismExternal UpdateMechanism = "external"
	UpdateMechanismApt      UpdateMechanism = "apt"
	UpdateMechanismDocker   UpdateMechanism = "docker"
)

// AuthenticationRequiredType controls when authentication is enforced.
type AuthenticationRequiredType string

// AuthenticationRequiredType values.
const (
	AuthenticationRequiredEnabled                   AuthenticationRequiredType = "enabled"
	AuthenticationRequiredDisabledForLocalAddresses AuthenticationRequiredType = "disabledForLocalAddresses"
)

// ProxyType is the type of proxy Sonarr connects through.
type ProxyType string

// ProxyType values.
const (
	ProxyTypeHTTP   ProxyType = "http"
	ProxyTypeSocks4 ProxyType = "socks4"
	ProxyTypeSocks5 ProxyType = "socks5"
)

// CertificateValidationType controls how strictly Sonarr validates SSL certificates.
type CertificateValidationType string

// CertificateValidationType values.
const (
	CertificateValidationEnabled                   CertificateValidationType = "enabled"
	CertificateValidationDisabledForLocalAddresses CertificateValidationType = "disabledForLocalAddresses"
	CertificateValidationDisabled                  CertificateValidationType = "disabled"
)

// HostConfig is Sonarr's host/server configuration (port, SSL, auth, proxy,
// logging, backups).
type HostConfig struct {
	ID                        int                        `json:"id,omitempty"`
	BindAddress               string                     `json:"bindAddress,omitempty"`
	Port                      int                        `json:"port"`
	SSLPort                   int                        `json:"sslPort"`
	EnableSSL                 bool                       `json:"enableSsl"`
	LaunchBrowser             bool                       `json:"launchBrowser"`
	AuthenticationMethod      AuthenticationType         `json:"authenticationMethod"`
	AuthenticationRequired    AuthenticationRequiredType `json:"authenticationRequired"`
	AnalyticsEnabled          bool                       `json:"analyticsEnabled"`
	Username                  string                     `json:"username,omitempty"`
	Password                  string                     `json:"password,omitempty"`
	PasswordConfirmation      string                     `json:"passwordConfirmation,omitempty"`
	LogLevel                  string                     `json:"logLevel,omitempty"`
	LogSizeLimit              int                        `json:"logSizeLimit"`
	ConsoleLogLevel           string                     `json:"consoleLogLevel,omitempty"`
	Branch                    string                     `json:"branch,omitempty"`
	APIKey                    string                     `json:"apiKey,omitempty"`
	SSLCertPath               string                     `json:"sslCertPath,omitempty"`
	SSLCertPassword           string                     `json:"sslCertPassword,omitempty"`
	URLBase                   string                     `json:"urlBase,omitempty"`
	InstanceName              string                     `json:"instanceName,omitempty"`
	ApplicationURL            string                     `json:"applicationUrl,omitempty"`
	UpdateAutomatically       bool                       `json:"updateAutomatically"`
	UpdateMechanism           UpdateMechanism            `json:"updateMechanism"`
	UpdateScriptPath          string                     `json:"updateScriptPath,omitempty"`
	ProxyEnabled              bool                       `json:"proxyEnabled"`
	ProxyType                 ProxyType                  `json:"proxyType"`
	ProxyHostname             string                     `json:"proxyHostname,omitempty"`
	ProxyPort                 int                        `json:"proxyPort"`
	ProxyUsername             string                     `json:"proxyUsername,omitempty"`
	ProxyPassword             string                     `json:"proxyPassword,omitempty"`
	ProxyBypassFilter         string                     `json:"proxyBypassFilter,omitempty"`
	ProxyBypassLocalAddresses bool                       `json:"proxyBypassLocalAddresses"`
	CertificateValidation     CertificateValidationType  `json:"certificateValidation"`
	BackupFolder              string                     `json:"backupFolder,omitempty"`
	BackupInterval            int                        `json:"backupInterval"`
	BackupRetention           int                        `json:"backupRetention"`
	TrustCgnatIPAddresses     bool                       `json:"trustCgnatIpAddresses"`
}

// Host returns the current host/server configuration.
func (s *ConfigService) Host(ctx context.Context) (*HostConfig, error) {
	result := &HostConfig{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		Get("/api/v3/config/host")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get host config: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get host config: %w", err)
	}

	return result, nil
}

// UpdateHost replaces the host/server configuration.
func (s *ConfigService) UpdateHost(ctx context.Context, id int, body HostConfig) (*HostConfig, error) {
	result := &HostConfig{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Put("/api/v3/config/host/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: update host config %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: update host config %d: %w", id, err)
	}

	return result, nil
}

// UIConfig is Sonarr's web UI configuration (dates, theme, calendar).
type UIConfig struct {
	ID                       int    `json:"id,omitempty"`
	FirstDayOfWeek           int    `json:"firstDayOfWeek"`
	CalendarWeekColumnHeader string `json:"calendarWeekColumnHeader,omitempty"`
	ShortDateFormat          string `json:"shortDateFormat,omitempty"`
	LongDateFormat           string `json:"longDateFormat,omitempty"`
	TimeFormat               string `json:"timeFormat,omitempty"`
	ShowRelativeDates        bool   `json:"showRelativeDates"`
	EnableColorImpairedMode  bool   `json:"enableColorImpairedMode"`
	Theme                    string `json:"theme,omitempty"`
	UILanguage               int    `json:"uiLanguage"`
}

// UI returns the current web UI configuration.
func (s *ConfigService) UI(ctx context.Context) (*UIConfig, error) {
	result := &UIConfig{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		Get("/api/v3/config/ui")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get ui config: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get ui config: %w", err)
	}

	return result, nil
}

// UpdateUI replaces the web UI configuration.
func (s *ConfigService) UpdateUI(ctx context.Context, id int, body UIConfig) (*UIConfig, error) {
	result := &UIConfig{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Put("/api/v3/config/ui/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: update ui config %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: update ui config %d: %w", id, err)
	}

	return result, nil
}

// NamingConfig is Sonarr's file/folder naming configuration.
type NamingConfig struct {
	ID                           int    `json:"id,omitempty"`
	RenameEpisodes               bool   `json:"renameEpisodes"`
	ReplaceIllegalCharacters     bool   `json:"replaceIllegalCharacters"`
	ColonReplacementFormat       int    `json:"colonReplacementFormat"`
	CustomColonReplacementFormat string `json:"customColonReplacementFormat,omitempty"`
	MultiEpisodeStyle            int    `json:"multiEpisodeStyle"`
	StandardEpisodeFormat        string `json:"standardEpisodeFormat,omitempty"`
	DailyEpisodeFormat           string `json:"dailyEpisodeFormat,omitempty"`
	AnimeEpisodeFormat           string `json:"animeEpisodeFormat,omitempty"`
	SeriesFolderFormat           string `json:"seriesFolderFormat,omitempty"`
	SeasonFolderFormat           string `json:"seasonFolderFormat,omitempty"`
	SpecialsFolderFormat         string `json:"specialsFolderFormat,omitempty"`
}

// NamingExamples holds example filenames Sonarr would produce for a given
// NamingConfig, as returned by ConfigService.NamingExamples.
type NamingExamples struct {
	SingleEpisodeExample     string `json:"singleEpisodeExample,omitempty"`
	MultiEpisodeExample      string `json:"multiEpisodeExample,omitempty"`
	DailyEpisodeExample      string `json:"dailyEpisodeExample,omitempty"`
	AnimeEpisodeExample      string `json:"animeEpisodeExample,omitempty"`
	AnimeMultiEpisodeExample string `json:"animeMultiEpisodeExample,omitempty"`
	SeriesFolderExample      string `json:"seriesFolderExample,omitempty"`
	SeasonFolderExample      string `json:"seasonFolderExample,omitempty"`
	SpecialsFolderExample    string `json:"specialsFolderExample,omitempty"`
}

// Naming returns the current file/folder naming configuration.
func (s *ConfigService) Naming(ctx context.Context) (*NamingConfig, error) {
	result := &NamingConfig{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		Get("/api/v3/config/naming")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get naming config: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get naming config: %w", err)
	}

	return result, nil
}

// UpdateNaming replaces the file/folder naming configuration.
func (s *ConfigService) UpdateNaming(ctx context.Context, id int, body NamingConfig) (*NamingConfig, error) {
	result := &NamingConfig{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Put("/api/v3/config/naming/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: update naming config %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: update naming config %d: %w", id, err)
	}

	return result, nil
}

// NamingExamples previews the filenames Sonarr would produce for the given
// naming configuration, without persisting it.
func (s *ConfigService) NamingExamples(ctx context.Context, cfg NamingConfig) (*NamingExamples, error) {
	result := &NamingExamples{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		SetQueryParam("renameEpisodes", strconv.FormatBool(cfg.RenameEpisodes)).
		SetQueryParam("replaceIllegalCharacters", strconv.FormatBool(cfg.ReplaceIllegalCharacters)).
		SetQueryParam("colonReplacementFormat", strconv.Itoa(cfg.ColonReplacementFormat)).
		SetQueryParam("customColonReplacementFormat", cfg.CustomColonReplacementFormat).
		SetQueryParam("multiEpisodeStyle", strconv.Itoa(cfg.MultiEpisodeStyle)).
		SetQueryParam("standardEpisodeFormat", cfg.StandardEpisodeFormat).
		SetQueryParam("dailyEpisodeFormat", cfg.DailyEpisodeFormat).
		SetQueryParam("animeEpisodeFormat", cfg.AnimeEpisodeFormat).
		SetQueryParam("seriesFolderFormat", cfg.SeriesFolderFormat).
		SetQueryParam("seasonFolderFormat", cfg.SeasonFolderFormat).
		SetQueryParam("specialsFolderFormat", cfg.SpecialsFolderFormat).
		SetQueryParam("id", strconv.Itoa(cfg.ID)).
		Get("/api/v3/config/naming/examples")
	if err != nil {
		return nil, fmt.Errorf("sonarr: naming config examples: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: naming config examples: %w", err)
	}

	return result, nil
}

// MediaManagement-related enums.

// ProperDownloadTypes controls whether Proper/Repack releases are preferred.
type ProperDownloadTypes string

// ProperDownloadTypes values.
const (
	ProperDownloadPreferAndUpgrade ProperDownloadTypes = "preferAndUpgrade"
	ProperDownloadDoNotUpgrade     ProperDownloadTypes = "doNotUpgrade"
	ProperDownloadDoNotPrefer      ProperDownloadTypes = "doNotPrefer"
)

// FileDateType controls how Sonarr sets file modification dates on import.
type FileDateType string

// FileDateType values.
const (
	FileDateNone         FileDateType = "none"
	FileDateLocalAirDate FileDateType = "localAirDate"
	FileDateUTCAirDate   FileDateType = "utcAirDate"
)

// RescanAfterRefreshType controls when Sonarr rescans a series folder after refresh.
type RescanAfterRefreshType string

// RescanAfterRefreshType values.
const (
	RescanAfterRefreshAlways      RescanAfterRefreshType = "always"
	RescanAfterRefreshAfterManual RescanAfterRefreshType = "afterManual"
	RescanAfterRefreshNever       RescanAfterRefreshType = "never"
)

// EpisodeTitleRequiredType controls when an episode title is required before importing.
type EpisodeTitleRequiredType string

// EpisodeTitleRequiredType values.
const (
	EpisodeTitleRequiredAlways             EpisodeTitleRequiredType = "always"
	EpisodeTitleRequiredBulkSeasonReleases EpisodeTitleRequiredType = "bulkSeasonReleases"
	EpisodeTitleRequiredNever              EpisodeTitleRequiredType = "never"
)

// MediaManagementConfig is Sonarr's media management configuration (import
// behavior, permissions, recycle bin, media info).
type MediaManagementConfig struct {
	ID                                        int                      `json:"id,omitempty"`
	AutoUnmonitorPreviouslyDownloadedEpisodes bool                     `json:"autoUnmonitorPreviouslyDownloadedEpisodes"`
	RecycleBin                                string                   `json:"recycleBin,omitempty"`
	RecycleBinCleanupDays                     int                      `json:"recycleBinCleanupDays"`
	DownloadPropersAndRepacks                 ProperDownloadTypes      `json:"downloadPropersAndRepacks"`
	CreateEmptySeriesFolders                  bool                     `json:"createEmptySeriesFolders"`
	DeleteEmptyFolders                        bool                     `json:"deleteEmptyFolders"`
	FileDate                                  FileDateType             `json:"fileDate"`
	RescanAfterRefresh                        RescanAfterRefreshType   `json:"rescanAfterRefresh"`
	SetPermissionsLinux                       bool                     `json:"setPermissionsLinux"`
	ChmodFolder                               string                   `json:"chmodFolder,omitempty"`
	ChownGroup                                string                   `json:"chownGroup,omitempty"`
	EpisodeTitleRequired                      EpisodeTitleRequiredType `json:"episodeTitleRequired"`
	SkipFreeSpaceCheckWhenImporting           bool                     `json:"skipFreeSpaceCheckWhenImporting"`
	MinimumFreeSpaceWhenImporting             int                      `json:"minimumFreeSpaceWhenImporting"`
	CopyUsingHardlinks                        bool                     `json:"copyUsingHardlinks"`
	UseScriptImport                           bool                     `json:"useScriptImport"`
	ScriptImportPath                          string                   `json:"scriptImportPath,omitempty"`
	ImportExtraFiles                          bool                     `json:"importExtraFiles"`
	ExtraFileExtensions                       string                   `json:"extraFileExtensions,omitempty"`
	EnableMediaInfo                           bool                     `json:"enableMediaInfo"`
}

// MediaManagement returns the current media management configuration.
func (s *ConfigService) MediaManagement(ctx context.Context) (*MediaManagementConfig, error) {
	result := &MediaManagementConfig{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		Get("/api/v3/config/mediamanagement")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get media management config: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get media management config: %w", err)
	}

	return result, nil
}

// UpdateMediaManagement replaces the media management configuration.
func (s *ConfigService) UpdateMediaManagement(ctx context.Context, id int, body MediaManagementConfig) (*MediaManagementConfig, error) {
	result := &MediaManagementConfig{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Put("/api/v3/config/mediamanagement/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: update media management config %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: update media management config %d: %w", id, err)
	}

	return result, nil
}

// DownloadClientConfig is Sonarr's global download client configuration.
type DownloadClientConfig struct {
	ID                                        int    `json:"id,omitempty"`
	DownloadClientWorkingFolders              string `json:"downloadClientWorkingFolders,omitempty"`
	EnableCompletedDownloadHandling           bool   `json:"enableCompletedDownloadHandling"`
	AutoRedownloadFailed                      bool   `json:"autoRedownloadFailed"`
	AutoRedownloadFailedFromInteractiveSearch bool   `json:"autoRedownloadFailedFromInteractiveSearch"`
}

// DownloadClientConfig returns the current global download client configuration.
func (s *ConfigService) DownloadClientConfig(ctx context.Context) (*DownloadClientConfig, error) {
	result := &DownloadClientConfig{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		Get("/api/v3/config/downloadclient")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get download client config: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get download client config: %w", err)
	}

	return result, nil
}

// UpdateDownloadClientConfig replaces the global download client configuration.
func (s *ConfigService) UpdateDownloadClientConfig(ctx context.Context, id int, body DownloadClientConfig) (*DownloadClientConfig, error) {
	result := &DownloadClientConfig{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Put("/api/v3/config/downloadclient/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: update download client config %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: update download client config %d: %w", id, err)
	}

	return result, nil
}

// ListSyncLevelType controls how import lists reconcile removed items.
type ListSyncLevelType string

// ListSyncLevelType values.
const (
	ListSyncLevelDisabled         ListSyncLevelType = "disabled"
	ListSyncLevelLogOnly          ListSyncLevelType = "logOnly"
	ListSyncLevelKeepAndUnmonitor ListSyncLevelType = "keepAndUnmonitor"
	ListSyncLevelKeepAndTag       ListSyncLevelType = "keepAndTag"
)

// ImportListConfig is Sonarr's global import list configuration.
type ImportListConfig struct {
	ID            int               `json:"id,omitempty"`
	ListSyncLevel ListSyncLevelType `json:"listSyncLevel"`
	ListSyncTag   int               `json:"listSyncTag"`
}

// ImportListConfig returns the current global import list configuration.
func (s *ConfigService) ImportListConfig(ctx context.Context) (*ImportListConfig, error) {
	result := &ImportListConfig{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		Get("/api/v3/config/importlist")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get import list config: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get import list config: %w", err)
	}

	return result, nil
}

// UpdateImportListConfig replaces the global import list configuration.
func (s *ConfigService) UpdateImportListConfig(ctx context.Context, id int, body ImportListConfig) (*ImportListConfig, error) {
	result := &ImportListConfig{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Put("/api/v3/config/importlist/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: update import list config %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: update import list config %d: %w", id, err)
	}

	return result, nil
}

// IndexerConfig is Sonarr's global indexer configuration (age/size/retention
// limits, RSS sync interval).
type IndexerConfig struct {
	ID              int `json:"id,omitempty"`
	MinimumAge      int `json:"minimumAge"`
	Retention       int `json:"retention"`
	MaximumSize     int `json:"maximumSize"`
	RssSyncInterval int `json:"rssSyncInterval"`
}

// IndexerConfig returns the current global indexer configuration.
func (s *ConfigService) IndexerConfig(ctx context.Context) (*IndexerConfig, error) {
	result := &IndexerConfig{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		Get("/api/v3/config/indexer")
	if err != nil {
		return nil, fmt.Errorf("sonarr: get indexer config: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: get indexer config: %w", err)
	}

	return result, nil
}

// UpdateIndexerConfig replaces the global indexer configuration.
func (s *ConfigService) UpdateIndexerConfig(ctx context.Context, id int, body IndexerConfig) (*IndexerConfig, error) {
	result := &IndexerConfig{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		SetPathParam("id", strconv.Itoa(id)).
		Put("/api/v3/config/indexer/{id}")
	if err != nil {
		return nil, fmt.Errorf("sonarr: update indexer config %d: %w", id, err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: update indexer config %d: %w", id, err)
	}

	return result, nil
}
