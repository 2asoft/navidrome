package stream_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"time"

	"github.com/navidrome/navidrome/conf"
	"github.com/navidrome/navidrome/conf/configtest"
	"github.com/navidrome/navidrome/core/media"
	"github.com/navidrome/navidrome/core/stream"
	"github.com/navidrome/navidrome/log"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/model/request"
	"github.com/navidrome/navidrome/tests"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("MediaStreamer", func() {
	var streamer stream.MediaStreamer
	var ds model.DataStore
	ffmpeg := tests.NewMockFFmpeg("fake data")
	ctx := log.NewContext(context.TODO())

	BeforeEach(func() {
		DeferCleanup(configtest.SetupConfig())
		cacheDir, _ := os.MkdirTemp("", "file_caches")
		conf.Server.CacheFolder = conf.NewDir(cacheDir)
		conf.Server.TranscodingCacheSize = "100MB"
		ds = &tests.MockDataStore{MockedTranscoding: &tests.MockTranscodingRepo{}}
		ds.MediaFile(ctx).(*tests.MockMediaFileRepo).SetData(model.MediaFiles{
			{ID: "123", Path: "tests/fixtures/test.mp3", Suffix: "mp3", BitRate: 128, Duration: 257.0},
		})
		testCache := stream.NewTranscodingCache()
		Eventually(func() bool { return testCache.Available(context.TODO()) }).Should(BeTrue())
		streamer = stream.NewMediaStreamer(ds, nil, ffmpeg, testCache)
	})
	AfterEach(func() {
		_ = os.RemoveAll(conf.Server.CacheFolder.String())
	})

	Context("NewStream", func() {
		var mf *model.MediaFile
		BeforeEach(func() {
			var err error
			mf, err = ds.MediaFile(ctx).Get("123")
			Expect(err).ToNot(HaveOccurred())
		})
		It("returns a seekable stream if format is 'raw'", func() {
			s, err := streamer.NewStream(ctx, mf, stream.Request{Format: "raw"})
			Expect(err).ToNot(HaveOccurred())
			Expect(s.Seekable()).To(BeTrue())
		})
		It("returns a seekable stream if no format is specified (direct play)", func() {
			s, err := streamer.NewStream(ctx, mf, stream.Request{})
			Expect(err).ToNot(HaveOccurred())
			Expect(s.Seekable()).To(BeTrue())
		})
		It("returns a NON seekable stream if transcode is required", func() {
			s, err := streamer.NewStream(ctx, mf, stream.Request{Format: "mp3", BitRate: 64})
			Expect(err).To(BeNil())
			Expect(s.Seekable()).To(BeFalse())
			Expect(s.Duration()).To(Equal(float32(257.0)))
		})

		It("passes physical seek to ffmpeg start", func() {
			s, err := streamer.NewStream(ctx, mf, stream.Request{Format: "mp3", BitRate: 64, Seek: 30 * time.Second})
			Expect(err).To(BeNil())
			defer s.Close()
			Expect(ffmpeg.LastTranscodeOptions.Start).To(Equal(30 * time.Second))
			Expect(ffmpeg.LastTranscodeOptions.End).To(BeNil())
		})

		It("transcodes raw virtual segment requests with segment bounds", func() {
			mf.Suffix = "mp3"
			segment := &model.MediaSegment{StartNS: int64((10 * time.Second).Nanoseconds()), EndNS: int64((40 * time.Second).Nanoseconds())}
			locator := fakeLocator{source: &media.StreamSource{MediaFile: mf, FilePath: mf.AbsolutePath(), Segment: segment, Start: 10 * time.Second, End: 40 * time.Second, SourceUpdatedAt: time.Now(), SourceSize: 1}}
			segmentCache := stream.NewTranscodingCache()
			Eventually(func() bool { return segmentCache.Available(context.TODO()) }).Should(BeTrue())
			segmentStreamer := stream.NewMediaStreamer(ds, locator, ffmpeg, segmentCache)

			s, err := segmentStreamer.NewStream(ctx, mf, stream.Request{Format: "raw"})
			Expect(err).To(BeNil())
			defer s.Close()
			Expect(s.Seekable()).To(BeFalse())
			Expect(ffmpeg.LastTranscodeOptions.Format).To(Equal("mp3"))
			Expect(ffmpeg.LastTranscodeOptions.Start).To(Equal(10 * time.Second))
			Expect(*ffmpeg.LastTranscodeOptions.End).To(Equal(40 * time.Second))
		})

		It("materializes virtual segment streams when HTTP Range seekability is required", func() {
			segmentFFmpeg := tests.NewMockFFmpeg("0123456789")
			segment := &model.MediaSegment{StartNS: int64((10 * time.Second).Nanoseconds()), EndNS: int64((40 * time.Second).Nanoseconds())}
			locator := fakeLocator{source: &media.StreamSource{MediaFile: mf, FilePath: mf.AbsolutePath(), Segment: segment, Start: 10 * time.Second, End: 40 * time.Second, SourceUpdatedAt: time.Now(), SourceSize: 1}}
			segmentCache := stream.NewTranscodingCache()
			Eventually(func() bool { return segmentCache.Available(context.TODO()) }).Should(BeTrue())
			segmentStreamer := stream.NewMediaStreamer(ds, locator, segmentFFmpeg, segmentCache)

			s, err := segmentStreamer.NewStream(ctx, mf, stream.Request{Format: "mp3", BitRate: 64, RequireSeekable: true})
			Expect(err).To(BeNil())
			defer s.Close()
			Expect(s.Seekable()).To(BeTrue())

			req := httptest.NewRequest(http.MethodGet, "/stream", nil)
			req.Header.Set("Range", "bytes=2-5")
			w := httptest.NewRecorder()
			_, err = s.Serve(ctx, w, req)
			Expect(err).To(BeNil())
			Expect(w.Code).To(Equal(http.StatusPartialContent))
			Expect(w.Body.String()).To(Equal("2345"))
		})

		It("passes virtual segment bounds to ffmpeg", func() {
			segment := &model.MediaSegment{StartNS: int64((10 * time.Second).Nanoseconds()), EndNS: int64((40 * time.Second).Nanoseconds())}
			locator := fakeLocator{source: &media.StreamSource{MediaFile: mf, FilePath: mf.AbsolutePath(), Segment: segment, Start: 10 * time.Second, End: 40 * time.Second, SourceUpdatedAt: time.Now(), SourceSize: 1}}
			segmentCache := stream.NewTranscodingCache()
			Eventually(func() bool { return segmentCache.Available(context.TODO()) }).Should(BeTrue())
			segmentStreamer := stream.NewMediaStreamer(ds, locator, ffmpeg, segmentCache)

			s, err := segmentStreamer.NewStream(ctx, mf, stream.Request{Format: "mp3", BitRate: 64, Seek: 5 * time.Second})
			Expect(err).To(BeNil())
			defer s.Close()
			Expect(ffmpeg.LastTranscodeOptions.Start).To(Equal(15 * time.Second))
			Expect(*ffmpeg.LastTranscodeOptions.End).To(Equal(40 * time.Second))
		})

		It("rejects virtual segment seek past the end", func() {
			segment := &model.MediaSegment{StartNS: int64((10 * time.Second).Nanoseconds()), EndNS: int64((40 * time.Second).Nanoseconds())}
			locator := fakeLocator{source: &media.StreamSource{MediaFile: mf, FilePath: mf.AbsolutePath(), Segment: segment, Start: 10 * time.Second, End: 40 * time.Second, SourceUpdatedAt: time.Now(), SourceSize: 1}}
			segmentCache := stream.NewTranscodingCache()
			Eventually(func() bool { return segmentCache.Available(context.TODO()) }).Should(BeTrue())
			segmentStreamer := stream.NewMediaStreamer(ds, locator, ffmpeg, segmentCache)

			_, err := segmentStreamer.NewStream(ctx, mf, stream.Request{Format: "mp3", BitRate: 64, Seek: 30 * time.Second})
			Expect(err).To(MatchError(media.ErrSegmentSeekOutOfRange))
		})
		It("rejects transcode requests beyond MaxConcurrent with ErrTooManyTranscodes", func() {
			// Use an ffmpeg whose Read blocks indefinitely so the cache's
			// background copy can't drain the source and release the slot —
			// keeping the single transcode slot pinned for this test.
			pr, pw := io.Pipe()
			DeferCleanup(func() { _ = pw.Close() })
			blockingFFmpeg := tests.NewMockFFmpeg("")
			blockingFFmpeg.Reader = pr

			conf.Server.Transcoding.MaxConcurrent = 1
			conf.Server.Transcoding.MaxConcurrentPerUser = 0
			tightCache := stream.NewTranscodingCache()
			Eventually(func() bool { return tightCache.Available(context.TODO()) }).Should(BeTrue())
			tightStreamer := stream.NewMediaStreamer(ds, nil, blockingFFmpeg, tightCache)

			userCtx := request.WithUsername(ctx, "alice")
			s1, err := tightStreamer.NewStream(userCtx, mf, stream.Request{Format: "mp3", BitRate: 64})
			Expect(err).ToNot(HaveOccurred())
			defer s1.Close()

			// Different cache key so it doesn't dedupe with the first request.
			_, err = tightStreamer.NewStream(userCtx, mf, stream.Request{Format: "mp3", BitRate: 96})
			Expect(errors.Is(err, stream.ErrTooManyTranscodes)).To(BeTrue())
		})

		It("releases the slot once the stream is closed", func() {
			conf.Server.Transcoding.MaxConcurrent = 1
			conf.Server.Transcoding.MaxConcurrentPerUser = 0
			tightCache := stream.NewTranscodingCache()
			Eventually(func() bool { return tightCache.Available(context.TODO()) }).Should(BeTrue())
			tightStreamer := stream.NewMediaStreamer(ds, nil, ffmpeg, tightCache)

			userCtx := request.WithUsername(ctx, "alice")
			s1, err := tightStreamer.NewStream(userCtx, mf, stream.Request{Format: "mp3", BitRate: 64})
			Expect(err).ToNot(HaveOccurred())
			_, _ = io.ReadAll(s1)
			_ = s1.Close()
			Eventually(func() bool { return ffmpeg.IsClosed() }, "3s").Should(BeTrue())

			// Slot should now be free for a different transcode.
			s2, err := tightStreamer.NewStream(userCtx, mf, stream.Request{Format: "mp3", BitRate: 96})
			Expect(err).ToNot(HaveOccurred())
			defer s2.Close()
		})

		It("does not consume a slot for raw streams", func() {
			conf.Server.Transcoding.MaxConcurrent = 1
			conf.Server.Transcoding.MaxConcurrentPerUser = 0
			tightCache := stream.NewTranscodingCache()
			Eventually(func() bool { return tightCache.Available(context.TODO()) }).Should(BeTrue())
			tightStreamer := stream.NewMediaStreamer(ds, nil, ffmpeg, tightCache)

			userCtx := request.WithUsername(ctx, "alice")
			// First, saturate the single transcode slot.
			s1, err := tightStreamer.NewStream(userCtx, mf, stream.Request{Format: "mp3", BitRate: 64})
			Expect(err).ToNot(HaveOccurred())
			defer s1.Close()

			// Raw stream must still succeed.
			s2, err := tightStreamer.NewStream(userCtx, mf, stream.Request{Format: "raw"})
			Expect(err).ToNot(HaveOccurred())
			defer s2.Close()
		})

		It("returns a seekable stream if the file is complete in the cache", func() {
			s, err := streamer.NewStream(ctx, mf, stream.Request{Format: "mp3", BitRate: 32})
			Expect(err).To(BeNil())
			_, _ = io.ReadAll(s)
			_ = s.Close()
			Eventually(func() bool { return ffmpeg.IsClosed() }, "3s").Should(BeTrue())

			s, err = streamer.NewStream(ctx, mf, stream.Request{Format: "mp3", BitRate: 32})
			Expect(err).To(BeNil())
			Expect(s.Seekable()).To(BeTrue())
		})
	})
})

type fakeLocator struct {
	source *media.StreamSource
	err    error
}

func (f fakeLocator) Locate(context.Context, *model.MediaFile) (*media.StreamSource, error) {
	return f.source, f.err
}
