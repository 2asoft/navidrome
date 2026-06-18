package scanner

import (
	"context"
	"errors"

	"github.com/navidrome/navidrome/plugins"
	"github.com/navidrome/navidrome/plugins/capabilities"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type fakePluginVirtualProvider struct {
	name string
	resp capabilities.DiscoverVirtualTracksResponse
	err  error
	req  *capabilities.DiscoverVirtualTracksRequest
}

func (f *fakePluginVirtualProvider) Name() string { return f.name }
func (f *fakePluginVirtualProvider) DiscoverVirtualTracks(_ context.Context, req capabilities.DiscoverVirtualTracksRequest) (capabilities.DiscoverVirtualTracksResponse, error) {
	f.req = &req
	return f.resp, f.err
}

type fakePluginLoader struct {
	names     []string
	providers map[string]plugins.VirtualTrackProvider
}

func (f fakePluginLoader) PluginNames(capability string) []string {
	if capability == string(plugins.CapabilityVirtualTrackProvider) {
		return f.names
	}
	return nil
}

func (f fakePluginLoader) LoadVirtualTrackProvider(name string) (plugins.VirtualTrackProvider, bool) {
	p, ok := f.providers[name]
	return p, ok
}

var _ = Describe("pluginVirtualTrackProvider", func() {
	It("loads providers from plugin loader", func() {
		provider := &fakePluginVirtualProvider{name: "plugin-cue"}
		providers := loadPluginVirtualTrackProviders(fakePluginLoader{names: []string{"plugin-cue"}, providers: map[string]plugins.VirtualTrackProvider{"plugin-cue": provider}})
		Expect(providers).To(HaveLen(1))
		Expect(providers[0].Name()).To(Equal("plugin-cue"))
	})

	It("converts plugin virtual tracks and dependencies", func() {
		provider := pluginVirtualTrackProvider{name: "plugin-cue", provider: &fakePluginVirtualProvider{resp: capabilities.DiscoverVirtualTracksResponse{
			Tracks:       []capabilities.VirtualTrackInfo{{ProviderKey: "plugin:1", SourcePath: "album.flac", Tags: map[string]string{"title": "Virtual"}, Start: 1.5, End: 5, HideSourceTrack: true}},
			Dependencies: []capabilities.SegmentDependency{{ProviderKey: "plugin:1", Path: "album.flac", Kind: "audio"}},
		}}}

		resp, err := provider.Discover(context.Background(), DiscoverRequest{})

		Expect(err).ToNot(HaveOccurred())
		Expect(resp.Warnings).To(BeEmpty())
		Expect(resp.Tracks).To(HaveLen(1))
		Expect(resp.Tracks[0].ProviderKey).To(Equal("plugin:1"))
		Expect(resp.Tracks[0].Tags["title"]).To(Equal([]string{"Virtual"}))
		Expect(resp.Tracks[0].Start.Seconds()).To(Equal(1.5))
		Expect(resp.Tracks[0].HideSourceTrack).To(BeTrue())
		Expect(resp.Dependencies).To(HaveLen(1))
		Expect(resp.Dependencies[0].ProviderName).To(Equal("plugin-cue"))
	})

	It("rejects invalid plugin output with warnings", func() {
		provider := pluginVirtualTrackProvider{name: "bad-plugin", provider: &fakePluginVirtualProvider{resp: capabilities.DiscoverVirtualTracksResponse{
			Tracks:       []capabilities.VirtualTrackInfo{{ProviderKey: "bad", SourcePath: "album.flac", Start: 10, End: 1}},
			Dependencies: []capabilities.SegmentDependency{{ProviderKey: "bad", Path: "album.flac", Kind: "unknown"}},
		}}}

		resp, err := provider.Discover(context.Background(), DiscoverRequest{})

		Expect(err).ToNot(HaveOccurred())
		Expect(resp.Tracks).To(BeEmpty())
		Expect(resp.Dependencies).To(BeEmpty())
		Expect(resp.Warnings).To(ContainElements(
			ContainSubstring("unknown dependency kind"),
			ContainSubstring("invalid segment bounds"),
		))
	})

	It("returns plugin call errors", func() {
		provider := pluginVirtualTrackProvider{name: "broken", provider: &fakePluginVirtualProvider{err: errors.New("boom")}}

		_, err := provider.Discover(context.Background(), DiscoverRequest{})

		Expect(err).To(MatchError("boom"))
	})
})
