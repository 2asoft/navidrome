# Architecture: virtual media segments

Status: current for WI-010 implementation
Last updated: 2026-06-18

Sources: [evidence](evidence.md), [overview](overview.md)

## Canonical concepts

- Track row: `model.MediaFile` row visible to users and clients.
- Physical track: track row whose content is the whole file at `media_file.path`.
- Virtual segment track: track row whose content is `[start,end)` inside another source file.
- Source file: library-relative file that contains audio bytes.
- Segment: explicit media interval with start and end positions.
- Provider: scanner extension that emits virtual track descriptions.
- Dependency: file or tag input that controls whether provider output is current.
- Locator: core service that converts a track row into content path plus segment boundaries.

## Invariants

1. Every playable item exposed through normal Navidrome APIs is a `media_file` row.
2. Content paths are resolved by locator; callers do not open `MediaFile.AbsolutePath()` for playable content.
3. Virtual segment rows have durable identity independent of title/artist metadata.
4. Segment start and end are stored explicitly.
5. Segment data references library-relative source paths; absolute paths are resolved at stream time.
6. Provider output is declarative; plugins do not stream media bytes.
7. Scanner dependency hashes include every file whose content changes provider output.
8. Malformed provider input creates warnings and skipped virtual rows, not panics.
9. Internal API compatibility is not preserved; all repo callers migrate when APIs change.

## Data model

Accepted model:

- Keep `media_file` as user-visible track table.
- Add media kind on `media_file`.
- Add a separate `media_segment` table keyed by `media_file_id` for virtual rows.
- Add provider/dependency metadata enough to rescan, mark missing, remove, and trace virtual rows.

Conceptual schema:

```sql
alter table media_file add column media_kind varchar default 'physical' not null;

create table media_segment (
  media_file_id varchar primary key references media_file(id) on delete cascade,
  library_id integer not null references library(id) on delete cascade,
  source_path varchar not null,
  source_media_file_id varchar default '' not null,
  start_ns integer not null,
  end_ns integer not null,
  start_frame75 integer,
  end_frame75 integer,
  provider_name varchar not null,
  provider_key varchar not null,
  provider_version varchar default '' not null,
  provider_data jsonb default '{}' not null,
  created_at datetime default (datetime(current_timestamp, 'localtime')) not null,
  updated_at datetime default (datetime(current_timestamp, 'localtime')) not null,
  unique(library_id, provider_name, provider_key)
);

create table media_segment_dependency (
  provider_name varchar not null,
  provider_key varchar not null,
  library_id integer not null references library(id) on delete cascade,
  path varchar not null,
  kind varchar not null,
  size integer default 0 not null,
  mod_time datetime default '0000-00-00 00:00:00' not null,
  content_hash varchar default '' not null,
  primary key(provider_name, provider_key, library_id, path)
);
```

Segment storage shape is accepted in [OD-001](open-decisions.md#od-001-segment-storage-shape): use the separate `media_segment` table.

## Identity

Provider key must be stable under metadata edits.

CUE provider key shape:

```text
cue:<library_id>:<cue_path_or_embedded_source_path>:<source_file_path>:<track_number>:<index01_frame>
```

Rules:

- Do not include title, artist, album, or duration in provider key.
- For embedded CUE, cue path is source file path with `embedded` marker.
- For sidecar CUE, cue path is sidecar path.
- If CUE track numbers repeat in malformed input, provider must warn and skip ambiguous duplicates or include a deterministic occurrence index.

## Scanner workflow

Current scanner remains owner of persistence.

Target flow:

1. Walk folder and classify files.
2. Build folder entry with audio files, image files, playlists, and provider dependency candidates.
3. Read audio tags for import candidates.
4. Build physical media rows from metadata.
5. Invoke virtual track provider manager with:
   - library and folder identity
   - folder file inventory
   - audio metadata for candidate source files
   - selected sidecar file contents or handles according to provider declarations
6. Provider returns virtual track descriptions, dependencies, and warnings.
7. Scanner converts provider output to `model.MediaFile` + `model.MediaSegment` rows.
8. Scanner persists physical rows, virtual rows, segment rows, dependencies, albums, artists, tags.
9. Scanner marks missing/stale virtual rows for provider keys no longer emitted; deletion/GC follows existing missing-media semantics where possible.

## Streaming workflow

Target stream flow:

1. API resolves request id to `MediaFile`.
2. Transcode decision receives `MediaFile` plus source details from locator or defers probing through locator.
3. Streamer asks locator for `StreamSource`.
4. Raw path:
   - physical: open source directly if direct play allowed.
   - virtual: do not raw-open whole source unless product decision explicitly permits range-safe segment direct play.
5. Transcode path:
   - pass source file and segment boundaries to ffmpeg.
   - apply request seek offset relative to segment start.
   - clamp request seek to segment end.
6. Cache key includes media id, source version, segment start/end, format, bitrate, sample rate, bit depth, channels, and request seek.

## Direct file-open migration

All content-serving uses of `MediaFile.AbsolutePath()` must move to locator:

- `core/stream/media_streamer.go`
- `core/stream/decider.go` probing
- `core/archiver.go`
- `core/playback/mpv/track.go`
- `server/nativeapi/inspect.go`
- any download/public/share path that opens media content

Non-content uses such as displaying/reporting paths must be explicitly reviewed.

## Provider/plugin boundary

Core provider interface is not necessarily WASM-specific. A plugin adapter can implement it.

Provider responsibilities:

- Parse source manifests/tags.
- Emit track metadata and segment boundaries.
- Emit dependencies and warnings.
- Avoid panics; return structured errors/warnings.

Core responsibilities:

- Read files subject to permissions/config.
- Validate provider output.
- Generate IDs.
- Persist rows/dependencies.
- Stream bytes.
- Enforce user/library access.

## CUE provider behavior

Embedded CUE:

- Read raw `CUESHEET`/`cuesheet` tag before tag cleanup drops it.
- Source path is the audio file path.
- Dependency is source audio file metadata/tag version.

Sidecar CUE:

- Recognize `.cue` as provider sidecar candidate.
- Include `.cue` in folder dependency hash.
- Resolve `FILE` entries relative to cue file folder.
- Support multiple CUE files per folder and multiple source files per CUE.
- Missing referenced source file produces warning and skips affected tracks.

Accepted product behavior:

- Hide backing source row when one or more valid virtual tracks are emitted for the same source.
- Track pregap handling follows common player behavior: `INDEX 00` belongs to previous track.

Later API-facing decisions remain tracked in [open decisions](open-decisions.md).

## Alternatives

### A. Generic virtual media substrate plus CUE provider

Recommended. More upfront core work, but keeps CUE-specific logic at the edge and supports future virtual media features.

### B. Direct core CUE support

Faster but repeats PR #2201 risks: CUE-specific model fields, ad hoc scanner changes, incomplete playback/download coverage, and hard-coded behavior.

### C. Pre-split files on disk

Requires no Navidrome core work but changes user libraries and duplicates/generated files. Not real CUE support.

### D. Plugin-only virtual stream endpoint

Cannot integrate with search, smart playlists, album pages, scrobbles, bookmarks, Subsonic browsing, or playlist IDs. Insufficient.
