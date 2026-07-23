package sonarr

import (
	"context"
	"fmt"
	"strconv"

	"github.com/go-resty/resty/v2"
)

// FilesystemService handles communication with the /filesystem endpoints,
// used to browse the filesystem of the machine Sonarr runs on (e.g. when
// picking a root folder in the UI).
type FilesystemService service

// FilesystemItem is a single file or directory entry returned by
// FilesystemService.Browse or FilesystemService.MediaFiles.
type FilesystemItem struct {
	Path         string `json:"path"`
	Name         string `json:"name"`
	LastModified string `json:"lastModified,omitempty"`
	Size         int64  `json:"size,omitempty"`
	Type         string `json:"type,omitempty"`
}

// FilesystemResult is the directory listing returned by FilesystemService.Browse
// and FilesystemService.MediaFiles.
type FilesystemResult struct {
	Parent      string           `json:"parent,omitempty"`
	Directories []FilesystemItem `json:"directories,omitempty"`
	Files       []FilesystemItem `json:"files,omitempty"`
}

// FilesystemType describes whether a filesystem path is a file or a folder.
type FilesystemType struct {
	Type string `json:"type"`
}

// BrowseFilesystemOption configures FilesystemService.Browse.
type BrowseFilesystemOption func(*resty.Request)

// WithFilesystemPath sets the path to browse.
func WithFilesystemPath(path string) BrowseFilesystemOption {
	return func(r *resty.Request) {
		r.SetQueryParam("path", path)
	}
}

// WithFilesystemIncludeFiles includes files (not just folders) in the listing.
func WithFilesystemIncludeFiles(v bool) BrowseFilesystemOption {
	return func(r *resty.Request) {
		r.SetQueryParam("includeFiles", strconv.FormatBool(v))
	}
}

// WithFilesystemAllowFoldersWithoutTrailingSlashes allows folder paths that
// don't end in a trailing slash to be returned.
func WithFilesystemAllowFoldersWithoutTrailingSlashes(v bool) BrowseFilesystemOption {
	return func(r *resty.Request) {
		r.SetQueryParam("allowFoldersWithoutTrailingSlashes", strconv.FormatBool(v))
	}
}

// Browse lists the contents of a filesystem path.
func (s *FilesystemService) Browse(ctx context.Context, opts ...BrowseFilesystemOption) (*FilesystemResult, error) {
	result := &FilesystemResult{}

	req := s.client.R().SetContext(ctx).SetResult(result)
	for _, o := range opts {
		o(req)
	}

	resp, err := req.Get("/api/v3/filesystem")
	if err != nil {
		return nil, fmt.Errorf("sonarr: browse filesystem: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: browse filesystem: %w", err)
	}

	return result, nil
}

// Type returns the type ("file" or "folder") of the given filesystem path.
func (s *FilesystemService) Type(ctx context.Context, path string) (*FilesystemType, error) {
	result := &FilesystemType{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		SetQueryParam("path", path).
		Get("/api/v3/filesystem/type")
	if err != nil {
		return nil, fmt.Errorf("sonarr: filesystem type: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: filesystem type: %w", err)
	}

	return result, nil
}

// MediaFiles returns the media files found under the given filesystem path.
func (s *FilesystemService) MediaFiles(ctx context.Context, path string) (*FilesystemResult, error) {
	result := &FilesystemResult{}

	resp, err := s.client.R().
		SetContext(ctx).
		SetResult(result).
		SetQueryParam("path", path).
		Get("/api/v3/filesystem/mediafiles")
	if err != nil {
		return nil, fmt.Errorf("sonarr: filesystem media files: %w", err)
	}

	if err := checkResponse(resp); err != nil {
		return nil, fmt.Errorf("sonarr: filesystem media files: %w", err)
	}

	return result, nil
}
