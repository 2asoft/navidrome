package model

import (
	"encoding/json"
	"errors"
	"path"
	"path/filepath"
	"strings"
	"time"
)

type MediaKind string

const (
	MediaKindPhysical       MediaKind = "physical"
	MediaKindVirtualSegment MediaKind = "virtual_segment"
)

type MediaSegment struct {
	MediaFileID       string          `structs:"media_file_id" json:"mediaFileId"`
	LibraryID         int             `structs:"library_id" json:"libraryId"`
	SourcePath        string          `structs:"source_path" json:"sourcePath"`
	SourceMediaFileID string          `structs:"source_media_file_id" json:"sourceMediaFileId,omitempty"`
	StartNS           int64           `structs:"start_ns" json:"startNs"`
	EndNS             int64           `structs:"end_ns" json:"endNs"`
	StartFrame75      *int64          `structs:"start_frame75" json:"startFrame75,omitempty"`
	EndFrame75        *int64          `structs:"end_frame75" json:"endFrame75,omitempty"`
	ProviderName      string          `structs:"provider_name" json:"providerName"`
	ProviderKey       string          `structs:"provider_key" json:"providerKey"`
	ProviderVersion   string          `structs:"provider_version" json:"providerVersion"`
	ProviderData      json.RawMessage `structs:"provider_data" json:"providerData"`
	CreatedAt         time.Time       `structs:"created_at" json:"createdAt"`
	UpdatedAt         time.Time       `structs:"updated_at" json:"updatedAt"`
}

func (s MediaSegment) Start() time.Duration {
	return time.Duration(s.StartNS)
}

func (s MediaSegment) End() time.Duration {
	return time.Duration(s.EndNS)
}

func (s MediaSegment) Duration() time.Duration {
	return s.End() - s.Start()
}

func (s MediaSegment) Validate() error {
	switch {
	case s.MediaFileID == "":
		return errors.New("media file id is required")
	case s.LibraryID <= 0:
		return errors.New("library id must be positive")
	case !isLibraryRelativePath(s.SourcePath):
		return errors.New("source path must be library-relative")
	case s.StartNS < 0:
		return errors.New("segment start cannot be negative")
	case s.EndNS <= s.StartNS:
		return errors.New("segment end must be after start")
	case s.ProviderName == "":
		return errors.New("provider name is required")
	case s.ProviderKey == "":
		return errors.New("provider key is required")
	}
	return nil
}

type MediaSegmentRepository interface {
	Put(*MediaSegment) error
	PutMany([]MediaSegment) error
	Get(mediaFileID string) (*MediaSegment, error)
	GetByMediaFileIDs(ids []string) (map[string]MediaSegment, error)
	FindByProvider(providerName string, libraryID int, providerKeys []string) ([]MediaSegment, error)
	Delete(mediaFileID string) error
	DeleteByProviderKeys(providerName string, libraryID int, providerKeys []string) error
	MarkMissingProviderKeys(providerName string, libraryID int, providerKeys []string) error
	MarkMissingExceptProviderKeys(providerName string, libraryID int, keepProviderKeys []string) error
}

func isLibraryRelativePath(p string) bool {
	if p == "" || path.IsAbs(p) || filepath.IsAbs(p) {
		return false
	}
	clean := path.Clean(strings.ReplaceAll(p, `\`, "/"))
	return clean != "." && clean != ".." && !strings.HasPrefix(clean, "../")
}
