# Evidence inventory

Status: current
Last updated: 2026-06-18

This page is source inventory and current factual grounding. Architecture and tasks link here instead of copying evidence.

## GitHub sources

- Discussion #5367: https://github.com/navidrome/navidrome/discussions/5367
  - Frames CUE support as a future plugin target.
  - No comments observed at research time.
- Issue #2136: https://github.com/navidrome/navidrome/issues/2136
  - Original request for cue+wav/tta/etc support.
  - Closed/stale.
- Issue #497: https://github.com/navidrome/navidrome/issues/497
  - External metadata discussion.
  - Maintainer suggested scanner metadata extraction as possible direction and mentioned CUE as a standard format.
  - Later maintainer comment states proper `.cue` support should slice the single file on demand; clients would not know the difference.
  - Subsonic has no alternate-version model for falling back to full source file.
- PR #2201: https://github.com/navidrome/navidrome/pull/2201
  - Prior CUE implementation attempt.
  - Added fields equivalent to offset/subtrack/cuefile, CUE parser, scanner changes, and ffmpeg slicing.
  - Blocked by scanner/DB refactor #2709.
  - Review discussion identified concerns: end offsets, gap handling, FLAC/transcoding behavior, parser robustness, malformed CUE panic, and CATALOG validation.
- Issue #1417: https://github.com/navidrome/navidrome/issues/1417
  - Smart playlists rely on DB/searchable media rows.
- PR #2709: https://github.com/navidrome/navidrome/pull/2709
  - New scanner and DB refactor merged.
  - Any CUE implementation must target current scanner, not PR #2201 architecture directly.
- Issue #5106: https://github.com/navidrome/navidrome/issues/5106
  - Maintainer comment: some non-core features may become plugins, but existing playlist-provider style work cannot create virtual music; songs returned must exist in Navidrome DB.

Search result:

- GitHub issue/PR/code searches for additional Navidrome CUE/cuesheet/subtrack work found no other current core CUE support or active CUE PR at research time.

## Scanner and metadata

Current code paths:

- `scanner/walk_dir_tree.go`
  - Classifies files with `model.IsAudioFile`, `model.IsValidPlaylist`, and `model.IsImageFile`.
  - `.cue` is not classified.
- `model/file_types.go`
  - `IsAudioFile` uses MIME type starting with `audio/` and excludes playlist MIME types.
  - `IsValidPlaylist` accepts `.m3u`, `.m3u8`, `.nsp` only.
- `scanner/folder_entry.go`
  - Folder hash includes folder mod time, playlist count, subfolder count, image update time, audio files, and image files.
  - No sidecar dependency map exists.
- `scanner/phase_1_folders.go`
  - `loadTagsFromFiles` calls `entry.job.fs.ReadTags(chunk...)`.
  - Each returned `metadata.Info` becomes exactly one `model.MediaFile` via `metadata.New(...).ToMediaFile(...)`.
- `core/storage/interface.go`
  - `MusicFS` exposes `fs.FS` plus `ReadTags(path ...string)`.
- `core/storage/local/local.go`
  - Local `ReadTags` delegates to configured extractor.
- `model/metadata/metadata.go`
  - `clean` keeps only mapped tags.
  - No CUE/cuesheet mapping exists in current `resources/mappings.yaml`.

Implication: embedded CUE needs raw `CUESHEET` tag preservation/parsing. Sidecar CUE needs scanner dependency classification and a multi-track emission path.

## Data model and identity

Current code paths:

- `model/mediafile.go`
  - `MediaFile` is central song/track model.
  - `AbsolutePath()` joins `LibraryPath` and `Path`.
  - `MediaFileRepository` methods operate on `MediaFile` rows.
- `persistence/mediafile_repository.go`
  - `Put` matches by `path` + `library_id`.
  - Search full text is populated from `MediaFile` fields and participants.
- `model/metadata/persistent_ids.go`
  - Persistent ID fields include title/album/folder/tag-derived values depending on config.

Implication: virtual tracks cannot share one physical `path` unless persistence identity changes. Stable provider identity is needed.

## Search and control flows

Current code paths:

- `persistence/sql_search.go`
- `persistence/sql_search_fts.go`
- `persistence/mediafile_repository.go`
- `model/playlist.go`
- `model/playqueue.go`
- `model/bookmark.go`
- `model/scrobble.go`
- `model/share.go`

Implication: virtual tracks must be persisted as media rows to participate in search, smart playlists, playlist tracks, play queues, bookmarks, annotations, scrobbles, and shares.

## Playback and streaming

Current code paths:

- `server/subsonic/stream.go`
  - Resolves id to `MediaFile`, asks transcode decider, calls `streamer.NewStream`.
- `core/stream/media_streamer.go`
  - Raw stream opens `mf.AbsolutePath()` directly.
  - Transcode path passes `FilePath: mf.AbsolutePath()` and `Offset` to ffmpeg.
- `core/ffmpeg/ffmpeg.go`
  - `TranscodeOptions.Offset` is seconds only.
  - No segment end field exists.
- `core/archiver.go`
  - Raw archive path opens `mf.AbsolutePath()` directly.
  - Transcoded archive path calls streamer.
- `server/public/handle_streams.go`
  - Public share streaming calls `streamer.NewStream`.
- `core/playback/mpv/track.go`
  - MPV jukebox path opens `mf.AbsolutePath()` directly.
- `server/nativeapi/inspect.go`
  - Inspect path calls `file.AbsolutePath()`.

Implication: content opening must be routed through a resolver. `MediaFile.Path` cannot be assumed to be the playable file path.

## Plugin system

Current code paths:

- `plugins/capabilities.go`
  - Capabilities are detected by exported functions.
- `plugins/capabilities/metadata_agent.go`
  - Metadata agents enrich existing artist/album/song metadata.
- `plugins/capabilities/lyrics.go`
  - Lyrics providers operate on existing tracks.
- `plugins/capabilities/scrobbler.go`
  - Scrobblers receive existing track info.
- `plugins/host_library.go`
  - Library host service can reveal library path/mount point when filesystem permission is granted.
- `plugins/README.md`
  - Plugin system supports metadata agents, lyrics, scrobblers, sonic similarity, lifecycle, scheduler, websocket, task worker, and host services.

Implication: no current plugin capability can emit virtual tracks into scanner or intercept core streaming. A new provider capability and core adapter are required.
