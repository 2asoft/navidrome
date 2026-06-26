package scanner

import (
	"context"
	"time"

	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/model/metadata"
	"github.com/navidrome/navidrome/tests"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type rawTagFileInfo struct{ fakeFileInfo }

func (f rawTagFileInfo) BirthTime() time.Time { return f.ModTime() }

type fakeVirtualProvider struct {
	name     string
	version  string
	response *DiscoverResponse
	err      error
	request  *DiscoverRequest
}

func (p fakeVirtualProvider) Name() string                 { return p.name }
func (p fakeVirtualProvider) Version() string              { return p.version }
func (p fakeVirtualProvider) FileExtensions() []string     { return []string{".cue"} }
func (p fakeVirtualProvider) RawTagNames() []model.TagName { return nil }
func (p fakeVirtualProvider) Discover(_ context.Context, req DiscoverRequest) (*DiscoverResponse, error) {
	if p.request != nil {
		*p.request = req
	}
	return p.response, p.err
}

type fakeSegmentDependencyRepo struct {
	deps []model.MediaSegmentDependency
}

func (r fakeSegmentDependencyRepo) PutMany([]model.MediaSegmentDependency) error { return nil }
func (r fakeSegmentDependencyRepo) FindByFolder(int, string) ([]model.MediaSegmentDependency, error) {
	return r.deps, nil
}
func (r fakeSegmentDependencyRepo) FindByProviderKey(string, int, string) ([]model.MediaSegmentDependency, error) {
	return nil, nil
}
func (r fakeSegmentDependencyRepo) DeleteByProviderKeys(string, int, []string) error { return nil }

type fakeSegmentRepo struct {
	markedProvider string
	markedKeys     []string
}

func (r *fakeSegmentRepo) Put(*model.MediaSegment) error           { return nil }
func (r *fakeSegmentRepo) PutMany([]model.MediaSegment) error      { return nil }
func (r *fakeSegmentRepo) Get(string) (*model.MediaSegment, error) { return nil, model.ErrNotFound }
func (r *fakeSegmentRepo) GetByMediaFileIDs([]string) (map[string]model.MediaSegment, error) {
	return nil, nil
}
func (r *fakeSegmentRepo) FindByProvider(string, int, []string) ([]model.MediaSegment, error) {
	return nil, nil
}
func (r *fakeSegmentRepo) Delete(string) error                              { return nil }
func (r *fakeSegmentRepo) DeleteByProviderKeys(string, int, []string) error { return nil }
func (r *fakeSegmentRepo) MarkMissingProviderKeys(providerName string, _ int, providerKeys []string) error {
	r.markedProvider = providerName
	r.markedKeys = providerKeys
	return nil
}
func (r *fakeSegmentRepo) MarkMissingExceptProviderKeys(string, int, []string) error { return nil }

var _ = Describe("virtual track provider discovery", func() {
	It("passes raw audio tags to providers", func() {
		captured := DiscoverRequest{}
		phase := &phaseFolders{ctx: context.Background(), ds: &tests.MockDataStore{MockedMediaSegmentDependency: fakeSegmentDependencyRepo{}}, state: &scanState{}, providers: []VirtualTrackProvider{fakeVirtualProvider{name: "fake", version: "v1", request: &captured, response: &DiscoverResponse{}}}}
		entry := newFolderEntry(&scanJob{lib: model.Library{ID: 1, Path: "/music", Name: "Music"}}, "folder-id", "Album", time.Time{}, "")
		entry.audioMetadata = map[string]metadata.Metadata{
			"Album/source.flac": metadata.New("Album/source.flac", metadata.Info{FileInfo: &rawTagFileInfo{fakeFileInfo: fakeFileInfo{name: "source.flac"}}, Tags: model.RawTags{"CUESHEET": {"cue text"}}}),
		}

		err := phase.discoverVirtualTracks(entry, nil)

		Expect(err).ToNot(HaveOccurred())
		Expect(captured.Audio["Album/source.flac"].RawStrings(model.TagName("cuesheet"))).To(Equal([]string{"cue text"}))
		Expect(captured.Audio["Album/source.flac"].All()).ToNot(HaveKey(model.TagName("cuesheet")))
	})

	It("converts provider output into virtual tracks and marks stale previous output", func() {
		ctx := context.Background()
		warnings := make(chan *ProgressInfo, 4)
		segRepo := &fakeSegmentRepo{}
		ds := &tests.MockDataStore{
			MockedMediaSegment: segRepo,
			MockedMediaSegmentDependency: fakeSegmentDependencyRepo{deps: []model.MediaSegmentDependency{
				{ProviderName: "fake", ProviderKey: "stale-key", LibraryID: 1, Path: "Album/album.cue", Kind: model.MediaSegmentDependencySidecar},
			}},
		}
		phase := &phaseFolders{ctx: ctx, ds: ds, state: &scanState{progress: warnings}, providers: []VirtualTrackProvider{&fakeVirtualProvider{
			name:    "fake",
			version: "v1",
			response: &DiscoverResponse{
				Warnings:     []string{"provider warning"},
				Dependencies: []model.MediaSegmentDependency{{ProviderName: "fake", ProviderKey: "keep-key", LibraryID: 1, Path: "Album/album.cue", Kind: model.MediaSegmentDependencySidecar}},
				Tracks: []VirtualTrack{{
					ProviderKey:     "keep-key",
					SourcePath:      "Album/source.flac",
					Tags:            model.RawTags{string(model.TagTitle): {"Virtual One"}, string(model.TagAlbum): {"Virtual Album"}, string(model.TagTrackArtist): {"Virtual Artist"}, string(model.TagTrackNumber): {"7"}},
					Start:           10 * time.Second,
					End:             40 * time.Second,
					HideSourceTrack: true,
				}},
			},
		}}}
		entry := newFolderEntry(&scanJob{lib: model.Library{ID: 1, Path: "/music", Name: "Music"}}, model.FolderID(model.Library{ID: 1, Path: "/music"}, "Album"), "Album", time.Time{}, "")
		dbSource := &model.MediaFile{ID: "source", LibraryID: 1, Path: "Album/source.flac", MediaKind: model.MediaKindPhysical}

		err := phase.discoverVirtualTracks(entry, map[string]*model.MediaFile{dbSource.Path: dbSource})

		Expect(err).ToNot(HaveOccurred())
		Expect(entry.virtualTracks).To(HaveLen(1))
		Expect(entry.virtualTracks[0].Title).To(Equal("Virtual One"))
		Expect(entry.virtualTracks[0].TrackNumber).To(Equal(7))
		Expect(entry.virtualTracks[0].IsVirtualSegment()).To(BeTrue())
		Expect(entry.segments).To(HaveLen(1))
		Expect(entry.segments[0].ProviderKey).To(Equal("keep-key"))
		Expect(entry.providerDeps).To(HaveLen(1))
		Expect(entry.missingTracks).To(ContainElement(dbSource))
		Expect(entry.staleProviderKeys["fake"]).To(ConsistOf("stale-key"))
		Expect(segRepo.markedProvider).To(BeEmpty())
		Expect(segRepo.markedKeys).To(BeEmpty())
		Expect((<-warnings).Warning).To(Equal("provider warning"))
	})

	It("maps virtual artists with the same identity rules as physical metadata", func() {
		folderID := model.FolderID(model.Library{ID: 1, Path: "/music"}, "Album")
		fileInfo := &rawTagFileInfo{fakeFileInfo: fakeFileInfo{name: "source.flac"}}
		physical := metadata.New("Album/physical.flac", metadata.Info{FileInfo: fileInfo, Tags: model.RawTags{
			string(model.TagTitle):       {"Physical One"},
			string(model.TagAlbum):       {"Shared Album"},
			string(model.TagTrackArtist): {"Fixture Artist"},
			string(model.TagAlbumArtist): {"Fixture Album Artist"},
		}}).ToMediaFile(1, folderID)
		entry := newFolderEntry(&scanJob{lib: model.Library{ID: 1, Path: "/music", Name: "Music"}}, folderID, "Album", time.Time{}, "")
		entry.audioMetadata = map[string]metadata.Metadata{
			"Album/source.flac": metadata.New("Album/source.flac", metadata.Info{FileInfo: fileInfo}),
		}

		virtual, _, err := virtualTrackToModels(entry, fakeVirtualProvider{name: "fake", version: "v1"}, VirtualTrack{
			ProviderKey: "virtual-one",
			SourcePath:  "Album/source.flac",
			Tags: model.RawTags{
				string(model.TagTitle):       {"Virtual One"},
				string(model.TagAlbum):       {"Shared Album"},
				string(model.TagTrackArtist): {"Fixture Artist"},
				string(model.TagAlbumArtist): {"Fixture Album Artist"},
			},
			Start: 0,
			End:   30 * time.Second,
		})

		Expect(err).ToNot(HaveOccurred())
		Expect(virtual.ArtistID).To(Equal(physical.ArtistID))
		Expect(virtual.AlbumArtistID).To(Equal(physical.AlbumArtistID))
		Expect(virtual.Participants.First(model.RoleArtist).ID).To(Equal(physical.Participants.First(model.RoleArtist).ID))
		Expect(virtual.Participants.First(model.RoleAlbumArtist).ID).To(Equal(physical.Participants.First(model.RoleAlbumArtist).ID))
		Expect(virtual.OrderArtistName).To(Equal(physical.OrderArtistName))
		Expect(virtual.OrderAlbumArtistName).To(Equal(physical.OrderAlbumArtistName))
		Expect(virtual.AlbumID).To(Equal(physical.AlbumID))
	})

	It("does not mark current virtual tracks missing when they are absent from the physical filesystem", func() {
		ctx := context.Background()
		phase := &phaseFolders{ctx: ctx, ds: &tests.MockDataStore{MockedMediaSegmentDependency: fakeSegmentDependencyRepo{}}, state: &scanState{}, providers: []VirtualTrackProvider{&fakeVirtualProvider{
			name:    "fake",
			version: "v1",
			response: &DiscoverResponse{Tracks: []VirtualTrack{{
				ProviderKey:     "keep-key",
				SourcePath:      "Album/source.flac",
				Tags:            model.RawTags{string(model.TagTitle): {"Virtual One"}},
				Start:           0,
				End:             30 * time.Second,
				HideSourceTrack: true,
			}}},
		}}}
		entry := newFolderEntry(&scanJob{lib: model.Library{ID: 1, Path: "/music", Name: "Music"}}, model.FolderID(model.Library{ID: 1, Path: "/music"}, "Album"), "Album", time.Time{}, "")
		track, _, err := virtualTrackToModels(entry, phase.providers[0], phase.providers[0].(*fakeVirtualProvider).response.Tracks[0])
		Expect(err).ToNot(HaveOccurred())
		dbVirtual := &model.MediaFile{ID: track.ID, LibraryID: 1, Path: track.Path, MediaKind: model.MediaKindVirtualSegment}
		dbSource := &model.MediaFile{ID: "source", LibraryID: 1, Path: "Album/source.flac", MediaKind: model.MediaKindPhysical}
		entry.missingTracks = []*model.MediaFile{dbVirtual}

		err = phase.discoverVirtualTracks(entry, map[string]*model.MediaFile{dbSource.Path: dbSource, dbVirtual.Path: dbVirtual})

		Expect(err).ToNot(HaveOccurred())
		Expect(entry.missingTracks).To(ContainElement(dbSource))
		Expect(entry.missingTracks).ToNot(ContainElement(dbVirtual))
	})
})
