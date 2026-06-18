package persistence

import (
	"context"
	"time"

	"github.com/navidrome/navidrome/db"
	"github.com/navidrome/navidrome/log"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/model/request"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("MediaSegmentRepository", func() {
	var (
		ctx     context.Context
		mfRepo  model.MediaFileRepository
		segRepo model.MediaSegmentRepository
		depRepo model.MediaSegmentDependencyRepository
	)

	BeforeEach(func() {
		ctx = request.WithUser(log.NewContext(context.TODO()), adminUser)
		store := New(db.Db())
		mfRepo = store.MediaFile(ctx)
		segRepo = store.MediaSegment(ctx)
		depRepo = store.MediaSegmentDependency(ctx)
	})

	AfterEach(func() {
		_ = mfRepo.Delete("virtual-track-1")
		_ = mfRepo.Delete("virtual-track-2")
		_ = mfRepo.Delete("virtual-track-3")
	})

	funcValidTrack := func(id, title string) model.MediaFile {
		track := mf(model.MediaFile{
			ID:        id,
			Title:     title,
			AlbumID:   "virtual-album",
			Album:     "Virtual Album",
			ArtistID:  "virtual-artist",
			Artist:    "Virtual Artist",
			Path:      "album/source.flac#cue/01",
			MediaKind: model.MediaKindVirtualSegment,
			Duration:  30,
		})
		track.Participants = model.Participants{
			model.RoleArtist:      {{Artist: model.Artist{ID: "virtual-artist", Name: "Virtual Artist"}}},
			model.RoleAlbumArtist: {{Artist: model.Artist{ID: "virtual-album-artist", Name: "Virtual Album Artist"}}},
		}
		return track
	}

	funcValidSegment := func(mediaFileID, providerKey string) model.MediaSegment {
		return model.MediaSegment{
			MediaFileID:       mediaFileID,
			LibraryID:         1,
			SourcePath:        "album/source.flac",
			SourceMediaFileID: "source-track",
			StartNS:           int64((10 * time.Second).Nanoseconds()),
			EndNS:             int64((40 * time.Second).Nanoseconds()),
			ProviderName:      "cue",
			ProviderKey:       providerKey,
			ProviderVersion:   "test-version",
			ProviderData:      []byte(`{"cueFile":"album/source.cue"}`),
		}
	}

	funcValidDependencies := func(providerKey string) []model.MediaSegmentDependency {
		return []model.MediaSegmentDependency{
			{ProviderName: "cue", ProviderKey: providerKey, LibraryID: 1, Path: "album/source.cue", Kind: model.MediaSegmentDependencySidecar, Size: 100, ModTime: time.Unix(100, 0).UTC()},
			{ProviderName: "cue", ProviderKey: providerKey, LibraryID: 1, Path: "album/source.flac", Kind: model.MediaSegmentDependencyAudio, Size: 1000, ModTime: time.Unix(101, 0).UTC()},
		}
	}

	It("persists and fetches a virtual media segment with dependencies", func() {
		track := funcValidTrack("virtual-track-1", "Virtual Track 1")
		segment := funcValidSegment(track.ID, "cue:1:album/source.cue:album/source.flac:1:750")
		deps := funcValidDependencies(segment.ProviderKey)
		artistRepo := New(db.Db()).Artist(ctx)
		Expect(artistRepo.Put(&model.Artist{ID: "virtual-artist", Name: "Virtual Artist"})).To(Succeed())
		Expect(artistRepo.Put(&model.Artist{ID: "virtual-album-artist", Name: "Virtual Album Artist"})).To(Succeed())

		Expect(mfRepo.PutVirtualSegment(&track, &segment, deps)).To(Succeed())

		gotTrack, err := mfRepo.Get(track.ID)
		Expect(err).ToNot(HaveOccurred())
		Expect(gotTrack.MediaKind).To(Equal(model.MediaKindVirtualSegment))
		var participantRows int
		Expect(db.Db().QueryRow("select count(*) from media_file_artists where media_file_id = ?", track.ID).Scan(&participantRows)).To(Succeed())
		Expect(participantRows).To(Equal(2))

		gotSegment, err := segRepo.Get(track.ID)
		Expect(err).ToNot(HaveOccurred())
		gotSegment.CreatedAt = time.Time{}
		gotSegment.UpdatedAt = time.Time{}
		segment.CreatedAt = time.Time{}
		segment.UpdatedAt = time.Time{}
		Expect(*gotSegment).To(Equal(segment))

		gotDeps, err := depRepo.FindByProviderKey("cue", 1, segment.ProviderKey)
		Expect(err).ToNot(HaveOccurred())
		Expect(gotDeps).To(ConsistOf(deps))
	})

	It("updates an existing virtual segment by provider key without changing media id", func() {
		providerKey := "cue:1:album/source.cue:album/source.flac:1:750"
		firstTrack := funcValidTrack("virtual-track-2", "Old Title")
		firstSegment := funcValidSegment(firstTrack.ID, providerKey)
		Expect(mfRepo.PutVirtualSegment(&firstTrack, &firstSegment, funcValidDependencies(providerKey))).To(Succeed())

		updatedTrack := funcValidTrack("ignored-new-id", "New Title")
		updatedSegment := funcValidSegment(updatedTrack.ID, providerKey)
		updatedSegment.StartNS = int64((12 * time.Second).Nanoseconds())
		updatedSegment.EndNS = int64((42 * time.Second).Nanoseconds())
		Expect(mfRepo.PutVirtualSegment(&updatedTrack, &updatedSegment, funcValidDependencies(providerKey))).To(Succeed())

		Expect(updatedTrack.ID).To(Equal(firstTrack.ID))
		gotTrack, err := mfRepo.Get(firstTrack.ID)
		Expect(err).ToNot(HaveOccurred())
		Expect(gotTrack.Title).To(Equal("New Title"))

		gotSegment, err := segRepo.Get(firstTrack.ID)
		Expect(err).ToNot(HaveOccurred())
		Expect(gotSegment.StartNS).To(Equal(updatedSegment.StartNS))
		Expect(gotSegment.EndNS).To(Equal(updatedSegment.EndNS))
	})

	It("indexes virtual media rows for search and bookmarks", func() {
		track := funcValidTrack("virtual-track-1", "Searchable Virtual Track")
		segment := funcValidSegment(track.ID, "cue:searchable")
		Expect(mfRepo.PutVirtualSegment(&track, &segment, funcValidDependencies(segment.ProviderKey))).To(Succeed())

		results, err := mfRepo.Search("Searchable Virtual", model.QueryOptions{Max: 10})
		Expect(err).ToNot(HaveOccurred())
		Expect(results).To(ContainElement(HaveField("ID", track.ID)))

		Expect(mfRepo.AddBookmark(track.ID, "virtual bookmark", 12)).To(Succeed())
		bookmarks, err := mfRepo.GetBookmarks()
		Expect(err).ToNot(HaveOccurred())
		Expect(bookmarks).To(ContainElement(HaveField("Item.ID", track.ID)))
	})

	It("marks virtual rows missing when provider keys are not kept", func() {
		keepTrack := funcValidTrack("virtual-track-2", "Keep")
		keepSegment := funcValidSegment(keepTrack.ID, "cue:keep")
		missingTrack := funcValidTrack("virtual-track-3", "Missing")
		missingSegment := funcValidSegment(missingTrack.ID, "cue:missing")
		Expect(mfRepo.PutVirtualSegment(&keepTrack, &keepSegment, funcValidDependencies(keepSegment.ProviderKey))).To(Succeed())
		Expect(mfRepo.PutVirtualSegment(&missingTrack, &missingSegment, funcValidDependencies(missingSegment.ProviderKey))).To(Succeed())

		Expect(segRepo.MarkMissingExceptProviderKeys("cue", 1, []string{keepSegment.ProviderKey})).To(Succeed())

		kept, err := mfRepo.Get(keepTrack.ID)
		Expect(err).ToNot(HaveOccurred())
		Expect(kept.Missing).To(BeFalse())
		marked, err := mfRepo.Get(missingTrack.ID)
		Expect(err).ToNot(HaveOccurred())
		Expect(marked.Missing).To(BeTrue())
	})
})
