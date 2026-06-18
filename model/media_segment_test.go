package model_test

import (
	"time"

	. "github.com/navidrome/navidrome/model"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("MediaSegment", func() {
	It("defaults zero media kind to physical", func() {
		mf := MediaFile{}
		Expect(mf.IsPhysical()).To(BeTrue())
		Expect(mf.IsVirtualSegment()).To(BeFalse())
	})

	It("identifies virtual segment media files", func() {
		mf := MediaFile{MediaKind: MediaKindVirtualSegment}
		Expect(mf.IsPhysical()).To(BeFalse())
		Expect(mf.IsVirtualSegment()).To(BeTrue())
	})

	Describe("MediaSegment validation", func() {
		valid := func() MediaSegment {
			return MediaSegment{
				MediaFileID:     "mf-1",
				LibraryID:       1,
				SourcePath:      "album/source.flac",
				StartNS:         int64((2 * time.Second).Nanoseconds()),
				EndNS:           int64((5 * time.Second).Nanoseconds()),
				ProviderName:    "cue",
				ProviderKey:     "cue:1:album/source.cue:album/source.flac:1:0",
				ProviderVersion: "test",
			}
		}

		It("accepts a valid segment", func() {
			seg := valid()
			Expect(seg.Validate()).To(Succeed())
			Expect(seg.Start()).To(Equal(2 * time.Second))
			Expect(seg.End()).To(Equal(5 * time.Second))
			Expect(seg.Duration()).To(Equal(3 * time.Second))
		})

		DescribeTable("rejects invalid segments",
			func(mut func(*MediaSegment)) {
				seg := valid()
				mut(&seg)
				Expect(seg.Validate()).To(HaveOccurred())
			},
			Entry("missing media file id", func(s *MediaSegment) { s.MediaFileID = "" }),
			Entry("missing library id", func(s *MediaSegment) { s.LibraryID = 0 }),
			Entry("missing source path", func(s *MediaSegment) { s.SourcePath = "" }),
			Entry("absolute source path", func(s *MediaSegment) { s.SourcePath = "/album/source.flac" }),
			Entry("parent escaping source path", func(s *MediaSegment) { s.SourcePath = "../source.flac" }),
			Entry("negative start", func(s *MediaSegment) { s.StartNS = -1 }),
			Entry("end equal to start", func(s *MediaSegment) { s.EndNS = s.StartNS }),
			Entry("end before start", func(s *MediaSegment) { s.EndNS = s.StartNS - 1 }),
			Entry("missing provider name", func(s *MediaSegment) { s.ProviderName = "" }),
			Entry("missing provider key", func(s *MediaSegment) { s.ProviderKey = "" }),
		)
	})
})
