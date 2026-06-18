package plugins

import (
	"context"

	"github.com/navidrome/navidrome/plugins/capabilities"
)

// CapabilityVirtualTrackProvider indicates the plugin can discover virtual tracks
// backed by media file segments.
const CapabilityVirtualTrackProvider Capability = "VirtualTrackProvider"

const FuncVirtualTracksDiscover = "nd_virtual_tracks_discover"

func init() {
	registerCapability(CapabilityVirtualTrackProvider, FuncVirtualTracksDiscover)
}

type VirtualTrackProvider interface {
	Name() string
	DiscoverVirtualTracks(context.Context, capabilities.DiscoverVirtualTracksRequest) (capabilities.DiscoverVirtualTracksResponse, error)
}

func newVirtualTrackProvider(p *plugin) *VirtualTrackPlugin {
	return &VirtualTrackPlugin{name: p.name, plugin: p}
}

type VirtualTrackPlugin struct {
	name   string
	plugin *plugin
}

func (p *VirtualTrackPlugin) Name() string { return p.name }

func (p *VirtualTrackPlugin) DiscoverVirtualTracks(ctx context.Context, req capabilities.DiscoverVirtualTracksRequest) (capabilities.DiscoverVirtualTracksResponse, error) {
	return callPluginFunction[capabilities.DiscoverVirtualTracksRequest, capabilities.DiscoverVirtualTracksResponse](ctx, p.plugin, FuncVirtualTracksDiscover, req)
}
