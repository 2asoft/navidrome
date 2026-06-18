package scanner

import (
	"context"
	"encoding/json"
	"io/fs"
	"path"
	"strings"
	"time"

	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/model/metadata"
)

type ProviderDependencyFile struct {
	Path string
	Name string
	Ext  string
	Info fs.FileInfo
}

type VirtualTrackProvider interface {
	Name() string
	Version() string
	FileExtensions() []string
	RawTagNames() []model.TagName
	Discover(context.Context, DiscoverRequest) (*DiscoverResponse, error)
}

type DiscoverRequest struct {
	Library model.Library
	Folder  model.Folder
	Files   []FolderFile
	Audio   map[string]metadata.Metadata
}

type FolderFileKind string

const (
	FolderFileAudio              FolderFileKind = "audio"
	FolderFileImage              FolderFileKind = "image"
	FolderFileProviderDependency FolderFileKind = "provider_dependency"
)

type FolderFile struct {
	Path    string
	Name    string
	Ext     string
	Size    int64
	ModTime time.Time
	Kind    FolderFileKind
	Text    string
}

type DiscoverResponse struct {
	Tracks       []VirtualTrack
	Dependencies []model.MediaSegmentDependency
	Warnings     []string
}

type VirtualTrack struct {
	ProviderKey     string
	SourcePath      string
	Tags            model.RawTags
	Start           time.Duration
	End             time.Duration
	StartFrame75    *int64
	EndFrame75      *int64
	ProviderData    json.RawMessage
	HideSourceTrack bool
}

func isProviderDependencyFile(name string) bool {
	switch strings.ToLower(path.Ext(name)) {
	case ".cue":
		return true
	default:
		return false
	}
}
