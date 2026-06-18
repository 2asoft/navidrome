package media

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/navidrome/navidrome/model"
)

var ErrSegmentSeekOutOfRange = errors.New("segment seek out of range")

type MediaLocator interface {
	Locate(ctx context.Context, mf *model.MediaFile) (*StreamSource, error)
}

type StreamSource struct {
	MediaFile         *model.MediaFile
	LibraryID         int
	FilePath          string
	SourcePath        string
	Segment           *model.MediaSegment
	Start             time.Duration
	End               time.Duration
	SourceUpdatedAt   time.Time
	SourceSize        int64
	DirectPlayAllowed bool
}

func (s StreamSource) IsSegment() bool {
	return s.Segment != nil
}

func (s StreamSource) Duration() time.Duration {
	if s.IsSegment() {
		return s.End - s.Start
	}
	return time.Duration(float64(time.Second) * float64(s.MediaFile.Duration))
}

func (s StreamSource) ApplySeek(seek time.Duration) (StreamSource, error) {
	if seek < 0 {
		return StreamSource{}, ErrSegmentSeekOutOfRange
	}
	out := s
	if !s.IsSegment() {
		out.Start = seek
		return out, nil
	}
	out.Start = s.Start + seek
	if out.Start >= s.End {
		return StreamSource{}, ErrSegmentSeekOutOfRange
	}
	return out, nil
}

type locator struct {
	ds model.DataStore
}

func NewMediaLocator(ds model.DataStore) MediaLocator {
	return &locator{ds: ds}
}

func (l *locator) Locate(ctx context.Context, mf *model.MediaFile) (*StreamSource, error) {
	if mf == nil {
		return nil, model.ErrNotFound
	}
	if mf.Missing {
		return nil, model.ErrNotFound
	}
	if mf.IsVirtualSegment() {
		return l.locateSegment(ctx, mf)
	}
	return locatePhysical(mf, mf.Path, mf.AbsolutePath(), true)
}

func (l *locator) locateSegment(ctx context.Context, mf *model.MediaFile) (*StreamSource, error) {
	segment, err := l.ds.MediaSegment(ctx).Get(mf.ID)
	if err != nil {
		return nil, err
	}
	if err := segment.Validate(); err != nil {
		return nil, err
	}
	sourcePath := filepath.Join(mf.LibraryPath, segment.SourcePath)
	source, err := locatePhysical(mf, segment.SourcePath, sourcePath, false)
	if err != nil {
		return nil, err
	}
	source.Segment = segment
	source.Start = segment.Start()
	source.End = segment.End()
	return source, nil
}

func locatePhysical(mf *model.MediaFile, sourcePath string, filePath string, directPlay bool) (*StreamSource, error) {
	info, err := os.Stat(filePath)
	if err != nil {
		return nil, fmt.Errorf("locating media source %s: %w", mf.ID, err)
	}
	if info.IsDir() {
		return nil, fmt.Errorf("locating media source %s: %s is a directory", mf.ID, filePath)
	}
	return &StreamSource{
		MediaFile:         mf,
		LibraryID:         mf.LibraryID,
		FilePath:          filePath,
		SourcePath:        sourcePath,
		SourceUpdatedAt:   info.ModTime(),
		SourceSize:        info.Size(),
		DirectPlayAllowed: directPlay,
	}, nil
}
