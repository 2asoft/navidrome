package model

import "time"

type MediaSegmentDependencyKind string

const (
	MediaSegmentDependencyAudio   MediaSegmentDependencyKind = "audio"
	MediaSegmentDependencySidecar MediaSegmentDependencyKind = "sidecar"
	MediaSegmentDependencyTag     MediaSegmentDependencyKind = "tag"
)

type MediaSegmentDependency struct {
	ProviderName string                     `structs:"provider_name" json:"providerName"`
	ProviderKey  string                     `structs:"provider_key" json:"providerKey"`
	LibraryID    int                        `structs:"library_id" json:"libraryId"`
	Path         string                     `structs:"path" json:"path"`
	Kind         MediaSegmentDependencyKind `structs:"kind" json:"kind"`
	Size         int64                      `structs:"size" json:"size"`
	ModTime      time.Time                  `structs:"mod_time" json:"modTime"`
	ContentHash  string                     `structs:"content_hash" json:"contentHash,omitempty"`
}

type MediaSegmentDependencyRepository interface {
	PutMany([]MediaSegmentDependency) error
	FindByFolder(libraryID int, folderPath string) ([]MediaSegmentDependency, error)
	FindByProviderKey(providerName string, libraryID int, providerKey string) ([]MediaSegmentDependency, error)
	DeleteByProviderKeys(providerName string, libraryID int, providerKeys []string) error
}
