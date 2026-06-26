# API plan: virtual media segments

Status: current for WI-010 implementation
Last updated: 2026-06-18

Sources: [evidence](evidence.md), [architecture](architecture.md)

This is the canonical inventory of repo APIs to add, remove, or modify. Internal API compatibility is not required; migrate all callers in the same coherent workitem.

## API change policy

- No compatibility shims for superseded internal Go APIs.
- Prefer one current API per concept.
- Delete direct content-opening use of `MediaFile.AbsolutePath()` instead of wrapping it indefinitely.
- External API behavior changes require explicit product decision in [open decisions](open-decisions.md).

## `model` package

### Add: media kind

File: `model/mediafile.go`

```go
type MediaKind string

const (
    MediaKindPhysical       MediaKind = "physical"
    MediaKindVirtualSegment MediaKind = "virtual_segment"
)
```

Modify `MediaFile`:

```go
MediaKind MediaKind `structs:"media_kind" json:"mediaKind"`
```

Add methods:

```go
func (mf MediaFile) IsPhysical() bool
func (mf MediaFile) IsVirtualSegment() bool
```

Default physical rows must use `MediaKindPhysical`.

### Add: segment model

New file: `model/media_segment.go`

```go
type MediaSegment struct {
    MediaFileID       string          `structs:"media_file_id" json:"mediaFileId"`
    LibraryID         int             `structs:"library_id" json:"libraryId"`
    SourcePath        string          `structs:"source_path" json:"sourcePath"`
    SourceMediaFileID string          `structs:"source_media_file_id" json:"sourceMediaFileId,omitempty"`
    StartNS           int64           `structs:"start_ns" json:"startNs"`
    EndNS             int64           `structs:"end_ns" json:"endNs"`
    StartFrame75      *int64          `structs:"start_frame75" json:"startFrame75,omitempty"`
    EndFrame75        *int64          `structs:"end_frame75" json:"endFrame75,omitempty"`
    ProviderName      string          `structs:"provider_name" json:"providerName"`
    ProviderKey       string          `structs:"provider_key" json:"providerKey"`
    ProviderVersion   string          `structs:"provider_version" json:"providerVersion"`
    ProviderData      json.RawMessage `structs:"provider_data" json:"providerData"`
    CreatedAt         time.Time       `structs:"created_at" json:"createdAt"`
    UpdatedAt         time.Time       `structs:"updated_at" json:"updatedAt"`
}

func (s MediaSegment) Start() time.Duration
func (s MediaSegment) End() time.Duration
func (s MediaSegment) Duration() time.Duration
func (s MediaSegment) Validate() error
```

Validation:

- `MediaFileID` non-empty.
- `LibraryID` positive.
- `SourcePath` non-empty, clean, library-relative.
- `StartNS >= 0`.
- `EndNS > StartNS`.
- `ProviderName` and `ProviderKey` non-empty.

### Add: dependency model

New file: `model/media_segment_dependency.go`

```go
type MediaSegmentDependencyKind string

const (
    MediaSegmentDependencyAudio   MediaSegmentDependencyKind = "audio"
    MediaSegmentDependencySidecar MediaSegmentDependencyKind = "sidecar"
    MediaSegmentDependencyTag     MediaSegmentDependencyKind = "tag"
)

type MediaSegmentDependency struct {
    ProviderName string                     `structs:"provider_name" json:"providerName"`
    ProviderKey  string                     `structs:"provider_key" json:"providerKey"`
    LibraryID    int                        `structs:"library_id" json:"libraryId"`
    Path         string                     `structs:"path" json:"path"`
    Kind         MediaSegmentDependencyKind `structs:"kind" json:"kind"`
    Size         int64                      `structs:"size" json:"size"`
    ModTime      time.Time                  `structs:"mod_time" json:"modTime"`
    ContentHash  string                     `structs:"content_hash" json:"contentHash,omitempty"`
}
```

### Modify/remove: `MediaFile.AbsolutePath`

Current:

```go
func (mf MediaFile) AbsolutePath() string
```

Plan:

- Remove all content-serving use.
- Replace with locator APIs in content paths.
- Either delete method after migration or rename to `PhysicalAbsolutePathForDisplayOnly` if still required for `ReportRealPath` or diagnostics.
- Do not leave it as a general-purpose content API.

### Modify: `MediaFiles.ToM3U8`

Current uses `MediaFile.AbsolutePath()` for absolute path output.

Plan:

```go
func (mfs MediaFiles) ToM3U8(title string, pathMode PlaylistPathMode, resolver MediaLocator) (string, error)
```

Open issue: whether exported M3U for virtual tracks uses synthetic paths, source paths, or stream URLs. Track in [OD-006](open-decisions.md#od-006-m3u-export-paths-for-virtual-tracks).

## Repository interfaces

### Add: `MediaSegmentRepository`

File: `model/media_segment.go` or repository interface file.

```go
type MediaSegmentRepository interface {
    Put(*MediaSegment) error
    PutMany([]MediaSegment) error
    Get(mediaFileID string) (*MediaSegment, error)
    GetByMediaFileIDs(ids []string) (map[string]MediaSegment, error)
    FindByProvider(providerName string, libraryID int, providerKeys []string) ([]MediaSegment, error)
    Delete(mediaFileID string) error
    DeleteByProviderKeys(providerName string, libraryID int, providerKeys []string) error
    MarkMissingExceptProviderKeys(providerName string, libraryID int, keepProviderKeys []string) error
}
```

### Add: `MediaSegmentDependencyRepository`

```go
type MediaSegmentDependencyRepository interface {
    PutMany([]MediaSegmentDependency) error
    FindByFolder(libraryID int, folderPath string) ([]MediaSegmentDependency, error)
    FindByProviderKey(providerName string, libraryID int, providerKey string) ([]MediaSegmentDependency, error)
    DeleteByProviderKeys(providerName string, libraryID int, providerKeys []string) error
}
```

### Modify: `DataStore`

File: `model/datastore.go`

Add:

```go
MediaSegment(ctx context.Context) MediaSegmentRepository
MediaSegmentDependency(ctx context.Context) MediaSegmentDependencyRepository
```

### Modify: `MediaFileRepository.Put`

Current persistence matches by `path` + `library_id`.

Plan:

Replace with explicit APIs:

```go
PutPhysical(m *MediaFile) error
PutVirtualSegment(m *MediaFile, segment *MediaSegment, dependencies []MediaSegmentDependency) error
```

or keep one `Put` with identity encoded by `MediaKind`, but preferred is explicit APIs to avoid accidental path matching for virtual rows.

Required behavior:

- Physical rows match by `library_id,path`.
- Virtual rows match by `library_id,provider_name,provider_key` through `media_segment`.
- Scanner writes track row and segment row transactionally.

### Modify scanner-only repository methods

Affected current methods:

- `MarkMissing`
- `MarkMissingByFolder`
- `GetMissingAndMatching`
- `FindByPaths`

Add provider-aware helpers:

```go
FindVirtualByProvider(providerName string, libraryID int, folderID string) (MediaFiles, error)
MarkVirtualMissingByProvider(providerName string, libraryID int, providerKeys []string) error
DeleteVirtualMissingByProvider(providerName string, libraryID int, providerKeys []string) error
FindBySourcePaths(libraryID int, sourcePaths []string) (MediaFiles, error)
```

Accepted stale-row behavior from [OD-007](open-decisions.md#od-007-virtual-row-deletion-vs-missing-marking): mark virtual rows missing first, then use existing GC semantics where possible.

## Persistence and migrations

### Add migration

New migration file under `db/migrations/`:

- add `media_file.media_kind`
- create `media_segment`
- create `media_segment_dependency`
- add indexes:
  - `media_file(media_kind)`
  - `media_segment(library_id, provider_name, provider_key)` unique
  - `media_segment(library_id, source_path)`
  - `media_segment(source_media_file_id)`
  - `media_segment_dependency(library_id, path)`

### Modify mapping

Update `resources/mappings.yaml` only if embedded CUE is imported as a raw tag through the normal tag mapper. Preferred approach is raw tag side-channel in scanner/provider input so CUE text is not stored as normal user tag.

## Stream locator API

### Add package/API

Accepted package/name from [OD-002](open-decisions.md#od-002-locator-package-and-naming): `core/media.MediaLocator`.

```go
package media

type MediaLocator interface {
    Locate(ctx context.Context, mf *model.MediaFile) (*StreamSource, error)
}

type StreamSource struct {
    MediaFile          *model.MediaFile
    LibraryID          int
    FilePath           string
    SourcePath         string
    Segment            *model.MediaSegment
    Start              time.Duration
    End                time.Duration
    SourceUpdatedAt    time.Time
    SourceSize         int64
    DirectPlayAllowed  bool
}

func (s StreamSource) IsSegment() bool
func (s StreamSource) Duration() time.Duration
func (s StreamSource) ApplySeek(seek time.Duration) (StreamSource, error)
```

Responsibilities:

- Resolve absolute source file path.
- Load segment metadata for virtual rows.
- Validate segment source file exists.
- Return direct-play policy.

## Streamer API

### Modify `core/stream.Request`

Current:

```go
type Request struct { Offset int }
```

Plan:

```go
type Request struct {
    Format          string
    BitRate         int
    SampleRate      int
    BitDepth        int
    Channels        int
    Seek            time.Duration
    RequireSeekable bool
}
```

Remove `Offset` internal API. Subsonic `timeOffset` remains parsed at API boundary and converted to `Seek`.

### Modify `MediaStreamer`

Current:

```go
type MediaStreamer interface {
    NewStream(ctx context.Context, mf *model.MediaFile, req Request) (*Stream, error)
}
```

Accepted constructor shape:

```go
func NewMediaStreamer(ds model.DataStore, locator media.MediaLocator, t ffmpeg.FFmpeg, cache TranscodingCache) MediaStreamer
```

`NewStream` remains same shape initially and calls locator internally. If implementation proves `StreamSource` should be passed directly, replace this API and migrate all callers; do not preserve both forms.

### Modify stream cache key

Current key uses media ID, updated time, bitrate/sample format, target format, offset.

Add:

- source file path
- source updated time or content hash
- segment start
- segment end
- seek relative to segment

### Seekable virtual stream output

Tracked by [WI-130](workitems.md#wi-130---seekable-virtual-track-playback) and [OD-010](open-decisions.md#od-010-http-range-and-browser-scrub-seek-for-virtual-tracks).

Accepted API addition:

```go
type Request struct {
    // existing fields
    RequireSeekable bool
}
```

Browser-facing stream handlers set `RequireSeekable` up front so the initial `<audio>` resource is seekable before the user drags the UI slider. For virtual segments, the streamer drains/materializes bounded FFmpeg output into the existing transcode cache, then reopens the completed cache entry as an `io.ReadSeeker` so `http.ServeContent` can return `206 Partial Content`. Non-browser/download paths can keep live streaming. If cache is disabled or materialization cannot complete, the stream path must keep honest non-seekable behavior instead of advertising byte ranges.

## FFmpeg API

### Modify `ffmpeg.TranscodeOptions`

Current:

```go
type TranscodeOptions struct {
    FilePath string
    Offset int
}
```

Plan:

```go
type TranscodeOptions struct {
    Command    string
    Format     string
    FilePath   string
    BitRate    int
    SampleRate int
    Channels   int
    BitDepth   int
    Start      time.Duration
    End        *time.Duration
}
```

Remove `Offset`.

Behavior:

- `Start` is absolute offset in source file.
- `End` is absolute end offset in source file.
- Use ffmpeg args that cut `[Start,End)`.
- Request seek for virtual track is applied before calling ffmpeg: `Start = segment.Start + req.Seek`; `End = segment.End`.
- If `Start >= End`, return a typed error.

### Modify probe API

Current `ProbeAudioStream(ctx, mf.AbsolutePath())` must probe `StreamSource.FilePath`. For virtual rows, source details should derive from source file probe but duration should be segment duration.

## Scanner APIs

### Add file classification

Do not add CUE as generic audio. Add provider dependency classification.

```go
type ProviderDependencyFile struct {
    Path string
    Name string
    Ext  string
    Info fs.FileInfo
}
```

`folderEntry` additions:

```go
providerFiles map[string]fs.DirEntry
providerDeps  []model.MediaSegmentDependency
physicalCandidates model.MediaFiles
virtualTracks      model.MediaFiles
segments           []model.MediaSegment
claimedSourcePaths map[string]struct{}
```

Folder hash must include provider dependency files and provider-declared dependencies.

### Add provider manager

New package candidate: `scanner/virtual` or `scanner/providers`.

```go
type VirtualTrackProvider interface {
    Name() string
    Version() string
    FileExtensions() []string
    RawTagNames() []model.TagName
    Discover(ctx context.Context, req DiscoverRequest) (*DiscoverResponse, error)
}

type DiscoverRequest struct {
    Library model.Library
    Folder  model.Folder
    Files   []FolderFile
    Audio   map[string]metadata.Metadata
}

type FolderFile struct {
    Path    string
    Name    string
    Ext     string
    Size    int64
    ModTime time.Time
    Kind    FolderFileKind
    Text    string // only for provider-declared small text sidecars
}

type DiscoverResponse struct {
    Tracks       []VirtualTrack
    Dependencies []model.MediaSegmentDependency
    Warnings     []string
}

type VirtualTrack struct {
    ProviderKey     string
    SourcePath      string
    Tags            model.RawTags
    Start           time.Duration
    End             time.Duration
    StartFrame75    *int64
    EndFrame75      *int64
    ProviderData    json.RawMessage
    HideSourceTrack bool
}
```

`HideSourceTrack` is not display-only. For a valid `VirtualTrack`, it means the provider claims `SourcePath` as backing content and scanner must suppress the physical source from the final current track set for that scan. Suppression is path-scoped and requires at least one valid emitted virtual track for that source. Existing physical DB rows for claimed sources are marked missing after virtual rows are persisted; absent physical rows are not created.

Scanner converts `VirtualTrack` to `model.MediaFile` using the same artist identity and participant mapping rules as physical metadata. Do not construct artist IDs ad hoc in provider conversion. Physical metadata currently maps artists through `metadata.Metadata.mapParticipants` and `artistID`; virtual rows must use a shared builder/resolver so equal normalized names produce equal `artist.id`, `album_artist_id`, participants, and order/sort fields regardless of provider origin. If needed, add:

```go
func metadata.FromRawTags(filePath string, fileInfo metadata.FileInfo, audioProps metadata.AudioProperties, tags model.RawTags) Metadata
```

or a specific builder for virtual tracks.

## Plugin capability API

### Add capability: virtual track provider

New files:

- `plugins/capabilities/virtual_track_provider.go`
- generated PDK files
- adapter in `plugins/virtual_track_provider_adapter.go`

WASM exported functions:

```go
//nd:capability name=virtualtrackprovider required=true
type VirtualTrackProvider interface {
    //nd:export name=nd_virtual_track_provider_info
    Info(VirtualTrackProviderInfoRequest) (VirtualTrackProviderInfoResponse, error)

    //nd:export name=nd_virtual_track_discover
    Discover(VirtualTrackDiscoverRequest) (VirtualTrackDiscoverResponse, error)
}
```

Types mirror scanner provider types but must be JSON-stable.

Provider info response:

```go
type VirtualTrackProviderInfoResponse struct {
    Name           string   `json:"name"`
    Version        string   `json:"version"`
    FileExtensions []string `json:"fileExtensions"`
    RawTagNames    []string `json:"rawTagNames"`
    MaxSidecarSize int64    `json:"maxSidecarSize"`
}
```

Security:

- Plugin receives only folder files and sidecar text core chooses to pass.
- Plugin does not receive arbitrary filesystem access unless manifest grants existing library filesystem permission and core explicitly supports it.
- Core validates all returned paths remain library-relative and in request folder/source set.

## CUE provider APIs

Implementation may start in-tree using same `VirtualTrackProvider` interface. Later WASM plugin can reuse capability types.

Add package candidate:

- `scanner/providers/cue`

Public API:

```go
func NewProvider(opts Options) virtual.VirtualTrackProvider

type Options struct {
    Mode CueMode
    HideSource bool
    PregapPolicy PregapPolicy
}

type CueMode string
const (
    CueModeEmbedded CueMode = "embedded"
    CueModeSidecar CueMode = "sidecar"
    CueModePreferSidecar CueMode = "prefer_sidecar"
    CueModePreferEmbedded CueMode = "prefer_embedded"
)
```

No CUE-specific fields should be added to `model.MediaFile`.

Future parser/precedence changes are tracked by [WI-150](workitems.md#wi-150---cue-parser-completeness-and-duplicate-policy) and [OD-011](open-decisions.md#od-011-sidecar-vs-embedded-cue-precedence-and-deduplication). Do not add new parser-visible behavior without a fixture and support-matrix documentation update.

## Future external path APIs

Tracked by [WI-140](workitems.md#wi-140---external-path-and-playlist-export-semantics), [OD-005](open-decisions.md#od-005-subsonic-real-path-for-virtual-tracks), and [OD-006](open-decisions.md#od-006-m3u-export-paths-for-virtual-tracks).

Potential API additions:

```go
type VirtualPathMode string

const (
    VirtualPathSynthetic VirtualPathMode = "synthetic"
    VirtualPathStreamURL  VirtualPathMode = "stream_url"
    VirtualPathEmpty      VirtualPathMode = "empty"
)

type VirtualPathResolver interface {
    SubsonicPath(ctx context.Context, mf model.MediaFile, reportRealPath bool) (string, error)
    PlaylistPath(ctx context.Context, mf model.MediaFile, mode VirtualPathMode) (string, error)
}
```

Do not report source physical paths for virtual tracks unless OD-005 explicitly accepts that misleading behavior.

## Future artwork and lyrics APIs

Tracked by [WI-170](workitems.md#wi-170---virtual-track-artwork-and-lyrics-semantics) and [OD-012](open-decisions.md#od-012-artwork-and-lyrics-resolution-for-virtual-tracks).

Potential API additions:

```go
type MediaMetadataLocator interface {
    ArtworkSource(ctx context.Context, mf model.MediaFile) (*media.StreamSource, error)
    LyricsSource(ctx context.Context, mf model.MediaFile) (*media.StreamSource, error)
}
```

or extend `MediaLocator` if content and metadata source resolution intentionally share policy. Do not silently use virtual `MediaFile.AbsolutePath()` for source-adjacent sidecars unless OD-012 accepts that behavior.

## Callers to migrate

Must update in the same workitems that change APIs:

- `server/subsonic/stream.go`
- `server/subsonic/transcode.go`
- `server/public/handle_streams.go`
- `core/stream/media_streamer.go`
- `core/stream/decider.go`
- `core/ffmpeg/ffmpeg.go`
- `core/archiver.go`
- `core/playback/mpv/track.go`
- `server/nativeapi/inspect.go`
- `model/mediafile.go` M3U export helper
- tests and fakes implementing modified interfaces
