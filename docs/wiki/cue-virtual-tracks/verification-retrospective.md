# Verification retrospective: CUE virtual tracks

Status: current

## Issues found during local fixture verification

Local verification with `music/sample.flac`, `music/sample.cue`, and `music/sample-embedded.flac` found issues not caught by earlier unit tests:

- Current virtual rows were marked missing because scanner missing detection compared DB paths only to physical filesystem paths.
- Track-level CUE `PERFORMER` was mapped to album artist, splitting one CUE album into multiple albums.
- CUE track numbers were parsed into tags but not copied to virtual `media_file.track_number`.
- Virtual segment persistence skipped media-file participant join-table updates, causing artist browse/stats refresh to mark virtual-only artists missing.

## Generalized issue class

The failures were lifecycle/derived-state drift: a new primary entity path (`media_file.media_kind = virtual_segment`) was added, but existing scanner reconciliation, denormalized join tables, aggregate refresh, and API projections still encoded assumptions from the old physical-file-only model.

This class of bug appears when code answers one of these questions with stale assumptions:

- Is this row current? Old answer: if a filesystem path exists. New answer: if the provider currently emits it.
- Is this row browsable/searchable? Old answer: if `media_file` exists. Real answer: derived tables and refresh jobs must also include it.
- What does this metadata mean? Old answer: generic tag copy. Real answer: domain-specific mapping (`PERFORMER` means album artist at sheet scope and track artist at track scope).
- Can callers use `Path` as content? Old answer: often yes. New answer: use locator/source semantics for content and fake/display paths for protocols.

## Planning gaps

The original workitems underweighted these dimensions:

- Scanner lifecycle: virtual rows do not exist in the filesystem and must be reconciled by current provider output/provider key.
- Derived data: `media_file` rows are only one part of Navidrome identity; album, artist, participant join tables, FTS, and library stats must be verified too.
- CUE semantic mapping: sheet `PERFORMER` and track `PERFORMER` have different Navidrome destinations.
- API acceptance: repository tests are not enough; Subsonic browse/search/playback/control-flow paths must be exercised with real virtual rows.
- Real fixtures: synthetic provider tests did not prove real sidecar and embedded extractor behavior.

## Similar-code inventory

Reviewed similar patterns in repo after local verification:

- Persistence participant joins: `mediaFileRepository.PutPhysical` and `albumRepository.Put` already call `updateParticipants`; `PutVirtualSegment` was the only media-file persistence path that skipped it and has been fixed.
- Scanner missing reconciliation: `phase_1_folders` still uses physical path presence for physical files; virtual rows now remove current provider outputs from `missingTracks` before missing marking.
- Artist missing/stats refresh: `artistRepository.markMissing` and `RefreshStats` depend on `album_artists`, `media_file_artists`, and `library_artist`; virtual rows now feed these join tables through normal participant persistence.
- Subsonic path projection: `childFromMediaFile` still returns `mf.AbsolutePath()` for clients with `ReportRealPath`; this remains OD-005 because virtual tracks have no real single-file path. Normal clients get fake/display paths and passed local verification.
- Playlist import/export paths: M3U path semantics for virtual tracks remain OD-006; physical-path playlist import cannot discover a virtual segment unless a future export/import encoding is accepted.
- Artwork/lyrics path consumers: media-file artwork and external lyrics still derive paths from `MediaFile.Path`/`AbsolutePath`; for virtual rows this may not locate source-file sidecars. This is metadata-adjacent, not content-serving, and should be covered by a future virtual-artwork/lyrics decision if required.

## User-visible gaps still not fully supported

These are not regressions from local verification; they are remaining user-facing limitations or product decisions:

- Interactive seek / browser scrub: HTTP Range requests over virtual tracks are supported when the transcode cache can materialize the bounded segment output and reopen it as a seekable cache file. Local Chrome verification confirmed the UI audio slider can seek while playing and after paused/resume. Firefox cannot reliably seek generated bounded FLAC, so the UI excludes FLAC as a Firefox transcode target while keeping physical FLAC direct play; virtual FLAC CUE tracks use Opus/MP3 there. Request-time `timeOffset`/`offset` continues to work by changing FFmpeg start time.
- Gapless playback: segment boundaries are stored, but no sample-accurate/gapless playback guarantee exists across all codecs/clients.
- Subsonic real path: clients configured for `ReportRealPath` need an explicit product decision for virtual tracks (OD-005). Reporting the source file as if it were the track would be misleading.
- M3U export/import: no accepted path/URL representation exists for virtual tracks outside Navidrome context (OD-006).
- CUE parser completeness: unsupported/ignored CUE constructs include `CATALOG`, `CDTEXTFILE`, `FLAGS`, `PREGAP`, `POSTGAP`, `SONGWRITER`, arbitrary `REM` keys, and full multi-file semantics beyond resolving per-track `FILE` source paths.
- Embedded CUE format matrix: FLAC Vorbis-comment `CUESHEET` is fixture-verified; other tag/container mechanisms (MP4 freeform atom, ID3 TXXX, ASF attribute, APEv2) are not fixture-verified.
- Artwork for virtual tracks: album/folder artwork works through album fallback, but media-file embedded artwork extraction uses virtual `MediaFile.Path` and may not read source-file embedded art until routed through a source-aware lookup. Accepted future behavior is both album/folder and source embedded artwork, with fixed documented precedence.
- External lyrics for virtual tracks: sidecar lyric lookup derives from virtual `MediaFile.AbsolutePath()`, so source-adjacent `.lrc`/`.txt` files are not resolved as physical tracks are. Accepted future behavior is to use lyrics only when resolvable for the specific virtual track, never whole-source lyrics applied to every segment.
- Source-row references: backing source rows are hidden by marking missing; existing bookmarks/playlists/shares to the source row can behave as missing while virtual rows remain valid. Accepted future behavior is safe migration from one source reference to the ordered virtual track span; otherwise missing. Original direct-ID playback must not remain enabled.
- Duplicate policy: equivalent sidecar and embedded CUE sheets are deduplicated; distinct sheets are both emitted because users may intentionally keep embedded and custom sidecar sheets.

## Future checklist

Before marking virtual-media features complete, verify:

- Add -> quick scan -> full scan -> changed provider output -> removed provider output.
- Sidecar and embedded fixtures through real extractor/scanner paths.
- `media_file`, `media_segment`, `media_segment_dependency`, `media_file_artists`, `album_artists`, `library_artist`, FTS/search.
- CUE mapping: album title, album artist, track title, track artist, genre, date, ISRC, track number, `INDEX 00`, `INDEX 01`, final duration.
- API behavior: search, getAlbum, getArtist, getSong, stream, seek, download, playlist, bookmark, star/rate/scrobble.
- Hidden-source behavior: physical backing rows missing/hidden while virtual rows remain non-missing and playable.
