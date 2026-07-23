package sonarr

import (
	"context"
	"fmt"
)

// SeriesEditorService handles communication with the /series/editor endpoint,
// used for bulk-editing and bulk-deleting series.
type SeriesEditorService service

// SeriesEdit describes a bulk edit/delete applied to a set of series.
type SeriesEdit struct {
	SeriesIDs              []int              `json:"seriesIds"`
	Monitored              *bool              `json:"monitored,omitempty"`
	MonitorNewItems        NewItemMonitorType `json:"monitorNewItems,omitempty"`
	QualityProfileID       *int               `json:"qualityProfileId,omitempty"`
	SeriesType             SeriesType         `json:"seriesType,omitempty"`
	SeasonFolder           *bool              `json:"seasonFolder,omitempty"`
	RootFolderPath         string             `json:"rootFolderPath,omitempty"`
	Tags                   []int              `json:"tags,omitempty"`
	ApplyTags              ApplyTags          `json:"applyTags,omitempty"`
	MoveFiles              bool               `json:"moveFiles,omitempty"`
	DeleteFiles            bool               `json:"deleteFiles,omitempty"`
	AddImportListExclusion bool               `json:"addImportListExclusion,omitempty"`
}

// Edit bulk-updates the series identified by body.SeriesIDs.
func (s *SeriesEditorService) Edit(ctx context.Context, body SeriesEdit) ([]Series, error) {
	var result []Series

	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(&result).
		Put("/api/v3/series/editor")
	if err != nil {
		return nil, fmt.Errorf("sonarr: edit series: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: edit series: %w", err)
	}

	return result, nil
}

// DeleteBulk bulk-deletes the series identified by body.SeriesIDs.
func (s *SeriesEditorService) DeleteBulk(ctx context.Context, body SeriesEdit) error {
	resp, err := s.client.R().
		SetContext(ctx).
		SetBody(body).
		Delete("/api/v3/series/editor")
	if err != nil {
		return fmt.Errorf("sonarr: delete series bulk: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return fmt.Errorf("sonarr: delete series bulk: %w", err)
	}

	return nil
}
