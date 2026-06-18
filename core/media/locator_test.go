package media

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/tests"
)

type fakeSegmentRepo struct {
	segment *model.MediaSegment
	err     error
}

func (r fakeSegmentRepo) Put(*model.MediaSegment) error           { return nil }
func (r fakeSegmentRepo) PutMany([]model.MediaSegment) error      { return nil }
func (r fakeSegmentRepo) Get(string) (*model.MediaSegment, error) { return r.segment, r.err }
func (r fakeSegmentRepo) GetByMediaFileIDs([]string) (map[string]model.MediaSegment, error) {
	return nil, nil
}
func (r fakeSegmentRepo) FindByProvider(string, int, []string) ([]model.MediaSegment, error) {
	return nil, nil
}
func (r fakeSegmentRepo) Delete(string) error                              { return nil }
func (r fakeSegmentRepo) DeleteByProviderKeys(string, int, []string) error { return nil }
func (r fakeSegmentRepo) MarkMissingProviderKeys(string, int, []string) error {
	return nil
}
func (r fakeSegmentRepo) MarkMissingExceptProviderKeys(string, int, []string) error { return nil }

func TestLocatorLocatesPhysicalMedia(t *testing.T) {
	tmp := t.TempDir()
	filePath := filepath.Join(tmp, "album", "track.flac")
	writeFile(t, filePath)

	mf := &model.MediaFile{ID: "track", LibraryID: 1, LibraryPath: tmp, Path: "album/track.flac", MediaKind: model.MediaKindPhysical, Duration: 10}
	source, err := NewMediaLocator(&tests.MockDataStore{}).Locate(context.Background(), mf)
	if err != nil {
		t.Fatalf("Locate() error = %v", err)
	}
	if source.FilePath != filePath {
		t.Fatalf("FilePath = %q, want %q", source.FilePath, filePath)
	}
	if source.IsSegment() {
		t.Fatal("physical source must not be segment")
	}
	if !source.DirectPlayAllowed {
		t.Fatal("physical source must allow direct play")
	}
	if source.Duration() != 10*time.Second {
		t.Fatalf("Duration() = %s, want 10s", source.Duration())
	}
}

func TestLocatorLocatesVirtualSegment(t *testing.T) {
	tmp := t.TempDir()
	filePath := filepath.Join(tmp, "album", "source.flac")
	writeFile(t, filePath)

	segment := &model.MediaSegment{
		MediaFileID:  "virtual-track",
		LibraryID:    1,
		SourcePath:   "album/source.flac",
		StartNS:      int64((12 * time.Second).Nanoseconds()),
		EndNS:        int64((42 * time.Second).Nanoseconds()),
		ProviderName: "cue",
		ProviderKey:  "cue:key",
	}
	ds := &tests.MockDataStore{MockedMediaSegment: fakeSegmentRepo{segment: segment}}
	mf := &model.MediaFile{ID: "virtual-track", LibraryID: 1, LibraryPath: tmp, Path: "album/source.flac#cue/01", MediaKind: model.MediaKindVirtualSegment}
	source, err := NewMediaLocator(ds).Locate(context.Background(), mf)
	if err != nil {
		t.Fatalf("Locate() error = %v", err)
	}
	if source.FilePath != filePath {
		t.Fatalf("FilePath = %q, want %q", source.FilePath, filePath)
	}
	if !source.IsSegment() {
		t.Fatal("virtual source must be segment")
	}
	if source.DirectPlayAllowed {
		t.Fatal("virtual source must not allow direct play before segment slicing")
	}
	if source.Duration() != 30*time.Second {
		t.Fatalf("Duration() = %s, want 30s", source.Duration())
	}
	seeked, err := source.ApplySeek(5 * time.Second)
	if err != nil {
		t.Fatalf("ApplySeek() error = %v", err)
	}
	if seeked.Start != 17*time.Second {
		t.Fatalf("seeked Start = %s, want 17s", seeked.Start)
	}
}

func writeFile(t *testing.T, filePath string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(filePath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filePath, []byte("audio"), 0o644); err != nil {
		t.Fatal(err)
	}
}
