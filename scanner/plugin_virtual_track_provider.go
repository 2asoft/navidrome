package scanner

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/plugins"
	"github.com/navidrome/navidrome/plugins/capabilities"
)

const pluginProviderVersion = "plugin-v1"

type virtualTrackPluginLoader interface {
	PluginNames(capability string) []string
	LoadVirtualTrackProvider(name string) (plugins.VirtualTrackProvider, bool)
}

func loadPluginVirtualTrackProviders(loader virtualTrackPluginLoader) []VirtualTrackProvider {
	if loader == nil {
		return nil
	}
	names := loader.PluginNames(string(plugins.CapabilityVirtualTrackProvider))
	providers := make([]VirtualTrackProvider, 0, len(names))
	for _, name := range names {
		provider, ok := loader.LoadVirtualTrackProvider(name)
		if !ok {
			continue
		}
		providers = append(providers, pluginVirtualTrackProvider{name: name, provider: provider})
	}
	return providers
}

type pluginVirtualTrackProvider struct {
	name     string
	provider plugins.VirtualTrackProvider
}

func (p pluginVirtualTrackProvider) Name() string             { return p.name }
func (p pluginVirtualTrackProvider) Version() string          { return pluginProviderVersion }
func (p pluginVirtualTrackProvider) FileExtensions() []string { return nil }
func (p pluginVirtualTrackProvider) RawTagNames() []model.TagName {
	return nil
}

func (p pluginVirtualTrackProvider) Discover(ctx context.Context, req DiscoverRequest) (*DiscoverResponse, error) {
	resp, err := p.provider.DiscoverVirtualTracks(ctx, pluginDiscoverRequest(req))
	if err != nil {
		return nil, err
	}
	return pluginDiscoverResponse(req, p.name, resp)
}

func pluginDiscoverRequest(req DiscoverRequest) capabilities.DiscoverVirtualTracksRequest {
	files := make([]capabilities.FolderFileInfo, 0, len(req.Files))
	for _, f := range req.Files {
		files = append(files, capabilities.FolderFileInfo{Path: f.Path, Name: f.Name, Ext: f.Ext, Size: f.Size, ModTime: f.ModTime.Format(time.RFC3339Nano), Kind: string(f.Kind), Text: f.Text})
	}
	audio := make([]capabilities.AudioMetadata, 0, len(req.Audio))
	for path, md := range req.Audio {
		audio = append(audio, capabilities.AudioMetadata{Path: path, Duration: md.AudioProperties().Duration.Seconds(), Tags: tagsToStrings(md.All()), RawTags: rawTagsToStrings(md.Raw())})
	}
	return capabilities.DiscoverVirtualTracksRequest{
		Library: capabilities.LibraryInfo{ID: int32(req.Library.ID), Name: req.Library.Name, Path: req.Library.Path},
		Folder:  capabilities.FolderInfo{ID: req.Folder.ID, Path: req.Folder.Path},
		Files:   files,
		Audio:   audio,
	}
}

func tagsToStrings(tags model.Tags) map[string]string {
	out := make(map[string]string, len(tags))
	for k, v := range tags {
		if len(v) > 0 {
			out[string(k)] = v[0]
		}
	}
	return out
}

func rawTagsToStrings(tags model.RawTags) map[string]string {
	out := make(map[string]string, len(tags))
	for k, v := range tags {
		if len(v) > 0 {
			out[k] = v[0]
		}
	}
	return out
}

func pluginDiscoverResponse(req DiscoverRequest, providerName string, resp capabilities.DiscoverVirtualTracksResponse) (*DiscoverResponse, error) {
	out := &DiscoverResponse{Warnings: resp.Warnings}
	for _, dep := range resp.Dependencies {
		kind, err := pluginDependencyKind(dep.Kind)
		if err != nil {
			out.Warnings = append(out.Warnings, fmt.Sprintf("plugin %s dependency %s rejected: %s", providerName, dep.Path, err))
			continue
		}
		out.Dependencies = append(out.Dependencies, model.MediaSegmentDependency{ProviderName: providerName, ProviderKey: dep.ProviderKey, LibraryID: req.Library.ID, Path: dep.Path, Kind: kind})
	}
	for _, track := range resp.Tracks {
		vt, warnings, ok := pluginVirtualTrack(track, providerName)
		out.Warnings = append(out.Warnings, warnings...)
		if ok {
			out.Tracks = append(out.Tracks, vt)
		}
	}
	return out, nil
}

func pluginDependencyKind(kind string) (model.MediaSegmentDependencyKind, error) {
	switch kind {
	case string(model.MediaSegmentDependencyAudio):
		return model.MediaSegmentDependencyAudio, nil
	case string(model.MediaSegmentDependencySidecar):
		return model.MediaSegmentDependencySidecar, nil
	case string(model.MediaSegmentDependencyTag):
		return model.MediaSegmentDependencyTag, nil
	default:
		return "", fmt.Errorf("unknown dependency kind %q", kind)
	}
}

func pluginVirtualTrack(track capabilities.VirtualTrackInfo, providerName string) (VirtualTrack, []string, bool) {
	var warnings []string
	if track.ProviderKey == "" {
		return VirtualTrack{}, []string{fmt.Sprintf("plugin %s emitted virtual track without providerKey", providerName)}, false
	}
	if track.SourcePath == "" {
		return VirtualTrack{}, []string{fmt.Sprintf("plugin %s emitted virtual track %s without sourcePath", providerName, track.ProviderKey)}, false
	}
	start := secondsDuration(track.Start)
	end := secondsDuration(track.End)
	if end <= start {
		return VirtualTrack{}, []string{fmt.Sprintf("plugin %s emitted virtual track %s with invalid segment bounds", providerName, track.ProviderKey)}, false
	}
	providerData, err := json.Marshal(track.ProviderData)
	if err != nil {
		warnings = append(warnings, fmt.Sprintf("plugin %s virtual track %s providerData rejected: %s", providerName, track.ProviderKey, err))
	}
	return VirtualTrack{ProviderKey: track.ProviderKey, SourcePath: track.SourcePath, Tags: stringsToTags(track.Tags), Start: start, End: end, StartFrame75: track.StartFrame75, EndFrame75: track.EndFrame75, ProviderData: providerData, HideSourceTrack: track.HideSourceTrack}, warnings, true
}

func secondsDuration(seconds float64) time.Duration {
	return time.Duration(seconds * float64(time.Second))
}

func stringsToTags(tags map[string]string) model.RawTags {
	out := make(model.RawTags, len(tags))
	for k, v := range tags {
		out[k] = []string{v}
	}
	return out
}

var _ VirtualTrackProvider = (*pluginVirtualTrackProvider)(nil)
