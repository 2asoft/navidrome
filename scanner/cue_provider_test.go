package scanner

import (
	"context"
	"os"
	"time"

	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/model/metadata"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("cueProvider", func() {
	provider := newCUEProvider()
	lib := model.Library{ID: 1, Path: "/music", Name: "Music"}

	It("parses sidecar CUE into virtual tracks", func() {
		cueText := `REM GENRE Rock
REM DATE 1999
PERFORMER "Album Artist"
TITLE "Album Title"
FILE "album.flac" WAVE
  TRACK 01 AUDIO
    TITLE "One"
    INDEX 01 00:00:00
  TRACK 02 AUDIO
    TITLE "Two"
    PERFORMER "Track Artist"
    INDEX 00 04:59:00
    INDEX 01 05:00:00
`
		resp, err := provider.Discover(context.Background(), DiscoverRequest{
			Library: lib,
			Files: []FolderFile{
				{Path: "Artist/Album/album.cue", Name: "album.cue", Ext: ".cue", Kind: FolderFileProviderDependency, Text: cueText},
			},
			Audio: map[string]metadata.Metadata{
				"Artist/Album/album.flac": metadata.New("Artist/Album/album.flac", metadata.Info{FileInfo: &rawTagFileInfo{fakeFileInfo: fakeFileInfo{name: "album.flac"}}, AudioProperties: metadata.AudioProperties{Duration: 10 * time.Minute}}),
			},
		})

		Expect(err).ToNot(HaveOccurred())
		Expect(resp.Warnings).To(BeEmpty())
		Expect(resp.Tracks).To(HaveLen(2))
		Expect(resp.Tracks[0].SourcePath).To(Equal("Artist/Album/album.flac"))
		Expect(resp.Tracks[0].Start).To(Equal(0 * time.Second))
		Expect(resp.Tracks[0].End).To(Equal(5 * time.Minute))
		Expect(resp.Tracks[0].Tags[string(model.TagTitle)]).To(Equal([]string{"One"}))
		Expect(resp.Tracks[1].Start).To(Equal(5 * time.Minute))
		Expect(resp.Tracks[1].End).To(Equal(10 * time.Minute))
		Expect(resp.Tracks[1].Tags[string(model.TagTrackArtist)]).To(Equal([]string{"Track Artist"}))
		Expect(resp.Tracks[1].Tags[string(model.TagAlbumArtist)]).To(Equal([]string{"Album Artist"}))
		Expect(resp.Dependencies).To(HaveLen(4))
		Expect(resp.Tracks[0].ProviderKey).To(ContainSubstring("Artist/Album/album.cue"))
	})

	It("parses embedded CUE from raw audio tags", func() {
		cueText := `TITLE "Embedded Album"
PERFORMER "Embedded Artist"
FILE "ignored.flac" WAVE
  TRACK 01 AUDIO
    TITLE "Embedded One"
    INDEX 01 00:00:00
`
		resp, err := provider.Discover(context.Background(), DiscoverRequest{
			Library: lib,
			Audio: map[string]metadata.Metadata{
				"Embedded/source.flac": metadata.New("Embedded/source.flac", metadata.Info{FileInfo: &rawTagFileInfo{fakeFileInfo: fakeFileInfo{name: "source.flac"}}, Tags: model.RawTags{"CUESHEET": {cueText}}, AudioProperties: metadata.AudioProperties{Duration: 2 * time.Minute}}),
			},
		})

		Expect(err).ToNot(HaveOccurred())
		Expect(resp.Warnings).To(BeEmpty())
		Expect(resp.Tracks).To(HaveLen(1))
		Expect(resp.Tracks[0].SourcePath).To(Equal("Embedded/source.flac"))
		Expect(resp.Tracks[0].Tags[string(model.TagTitle)]).To(Equal([]string{"Embedded One"}))
	})

	It("parses the real sidecar fixture", func() {
		cueText, err := os.ReadFile("tests/fixtures/cue/sample.cue")
		Expect(err).ToNot(HaveOccurred())

		resp, err := provider.Discover(context.Background(), DiscoverRequest{
			Library: lib,
			Files: []FolderFile{
				{Path: "cue/sample.cue", Name: "sample.cue", Ext: ".cue", Kind: FolderFileProviderDependency, Text: string(cueText)},
			},
			Audio: map[string]metadata.Metadata{
				"cue/sample.flac": metadata.New("cue/sample.flac", metadata.Info{FileInfo: &rawTagFileInfo{fakeFileInfo: fakeFileInfo{name: "sample.flac"}}, AudioProperties: metadata.AudioProperties{Duration: 24009002 * time.Microsecond}}),
			},
		})

		Expect(err).ToNot(HaveOccurred())
		Expect(resp.Warnings).To(BeEmpty())
		Expect(resp.Tracks).To(HaveLen(3))
		Expect(resp.Tracks[0].Tags[string(model.TagTitle)]).To(Equal([]string{"Opening Segment"}))
		Expect(resp.Tracks[0].Tags[string(model.TagTrackArtist)]).To(Equal([]string{"Fixture Track Artist 1"}))
		Expect(resp.Tracks[0].Tags[string(model.TagGenre)]).To(Equal([]string{"Jazz Fusion"}))
		Expect(resp.Tracks[0].Tags[string(model.TagRecordingDate)]).To(Equal([]string{"2024"}))
		Expect(resp.Tracks[1].Start).To(Equal(8 * time.Second))
		Expect(resp.Tracks[1].StartFrame75).ToNot(BeNil())
		Expect(*resp.Tracks[1].StartFrame75).To(Equal(int64(600)))
		Expect(resp.Tracks[1].Tags[string(model.TagISRC)]).To(Equal([]string{"USABC2400002"}))
		Expect(resp.Tracks[2].Start).To(Equal(16 * time.Second))
		Expect(resp.Tracks[2].End).To(Equal(24009002 * time.Microsecond))
		Expect(resp.Tracks[2].Tags[string(model.TagTrackArtist)]).To(Equal([]string{"Fixture Album Artist"}))
	})

	It("deduplicates equivalent sidecar and embedded CUE sheets for the same source", func() {
		cueText := `TITLE "Duplicate Album"
PERFORMER "Duplicate Artist"
FILE "source.flac" WAVE
  TRACK 01 AUDIO
    TITLE "Only Track"
    INDEX 01 00:00:00
`
		resp, err := provider.Discover(context.Background(), DiscoverRequest{
			Library: lib,
			Files: []FolderFile{
				{Path: "Duplicate/source.cue", Name: "source.cue", Ext: ".cue", Kind: FolderFileProviderDependency, Text: cueText},
			},
			Audio: map[string]metadata.Metadata{
				"Duplicate/source.flac": metadata.New("Duplicate/source.flac", metadata.Info{FileInfo: &rawTagFileInfo{fakeFileInfo: fakeFileInfo{name: "source.flac"}}, Tags: model.RawTags{"CUESHEET": {cueText}}, AudioProperties: metadata.AudioProperties{Duration: 2 * time.Minute}}),
			},
		})

		Expect(err).ToNot(HaveOccurred())
		Expect(resp.Warnings).To(BeEmpty())
		Expect(resp.Tracks).To(HaveLen(1))
		Expect(resp.Tracks[0].Tags[string(model.TagTitle)]).To(Equal([]string{"Only Track"}))
	})

	It("keeps distinct sidecar and embedded CUE sheets for the same source", func() {
		sidecarCue := `TITLE "Sidecar Album"
PERFORMER "Sidecar Artist"
FILE "source.flac" WAVE
  TRACK 01 AUDIO
    TITLE "Sidecar Track"
    INDEX 01 00:00:00
`
		embeddedCue := `TITLE "Embedded Album"
PERFORMER "Embedded Artist"
FILE "source.flac" WAVE
  TRACK 01 AUDIO
    TITLE "Embedded Track"
    INDEX 01 00:00:00
`
		resp, err := provider.Discover(context.Background(), DiscoverRequest{
			Library: lib,
			Files: []FolderFile{
				{Path: "Distinct/source.cue", Name: "source.cue", Ext: ".cue", Kind: FolderFileProviderDependency, Text: sidecarCue},
			},
			Audio: map[string]metadata.Metadata{
				"Distinct/source.flac": metadata.New("Distinct/source.flac", metadata.Info{FileInfo: &rawTagFileInfo{fakeFileInfo: fakeFileInfo{name: "source.flac"}}, Tags: model.RawTags{"CUESHEET": {embeddedCue}}, AudioProperties: metadata.AudioProperties{Duration: 2 * time.Minute}}),
			},
		})

		Expect(err).ToNot(HaveOccurred())
		Expect(resp.Warnings).To(BeEmpty())
		Expect(resp.Tracks).To(HaveLen(2))
		Expect(resp.Tracks[0].Tags[string(model.TagTitle)]).To(Equal([]string{"Sidecar Track"}))
		Expect(resp.Tracks[1].Tags[string(model.TagTitle)]).To(Equal([]string{"Embedded Track"}))
	})

	It("returns warnings for malformed CUE", func() {
		resp, err := provider.Discover(context.Background(), DiscoverRequest{
			Library: lib,
			Files:   []FolderFile{{Path: "bad.cue", Name: "bad.cue", Ext: ".cue", Kind: FolderFileProviderDependency, Text: `TITLE "unterminated`}},
		})

		Expect(err).ToNot(HaveOccurred())
		Expect(resp.Tracks).To(BeEmpty())
		Expect(resp.Warnings).To(HaveLen(1))
		Expect(resp.Warnings[0]).To(ContainSubstring("malformed CUE"))
	})

	It("warns when source duration is missing", func() {
		cueText := `FILE "missing.flac" WAVE
  TRACK 01 AUDIO
    INDEX 01 00:00:00
`
		resp, err := provider.Discover(context.Background(), DiscoverRequest{
			Library: lib,
			Files:   []FolderFile{{Path: "album.cue", Name: "album.cue", Ext: ".cue", Kind: FolderFileProviderDependency, Text: cueText}},
		})

		Expect(err).ToNot(HaveOccurred())
		Expect(resp.Tracks).To(BeEmpty())
		Expect(resp.Warnings).To(ContainElement(ContainSubstring("no valid end")))
	})
})
