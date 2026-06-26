# Workitems: CUE virtual tracks

Status: draft
Last updated: 2026-06-18

Canonical API details: [API plan](api-plan.md). Canonical architecture: [architecture](architecture.md). Verification: [verification](verification.md).

Status vocabulary:

- `todo`: not started.
- `blocked`: waiting on decision/dependency.
- `in_progress`: active.
- `done`: implemented and verified.
- `obsolete`: superseded by newer plan.

## Plan commandment

This page is executable state. Before changing sequence, API shape, or risk posture based on new findings, update this page and any affected wiki pages first.

## WI-000 - Wiki/RFC maintenance

Status: in_progress
Depends on: none
Primary files: `plan.md`, `docs/wiki/**`

Goal: keep plan current, deduplicated, and source-grounded.

Tasks:

- [x] Create wiki rules and commandment.
- [x] Split top-level plan into focused wiki pages.
- [x] Make `plan.md` a pointer, not duplicate canonical content.
- [ ] Before each implementation phase, update affected workitems and API plan with new evidence.
- [ ] Add log entries for material page changes.
- [ ] Keep [open decisions](open-decisions.md) current.

Done when:

- Wiki index links all active pages.
- Maintenance log records structure changes.
- No known stale plan item is left unmarked.

## WI-001 - RFC/ADR acceptance gate

Status: done
Depends on: WI-000
Primary files: `docs/wiki/cue-virtual-tracks/overview.md`, optional ADR under project convention

Goal: secure decision on core architecture before code changes.

Tasks:

- [x] Decide whether to write formal ADR under existing project ADR location or keep RFC in wiki. Decision: wiki RFC is sufficient until maintainers require separate ADR.
- [x] Resolve [OD-001](open-decisions.md#od-001-segment-storage-shape), [OD-002](open-decisions.md#od-002-locator-package-and-naming), [OD-003](open-decisions.md#od-003-hide-source-track-default), and [OD-004](open-decisions.md#od-004-pregap-policy).
- [x] Confirm internal API compatibility policy: no compatibility shims for superseded Go APIs.
- [x] Confirm external protocol behavior decisions that block implementation. Decision: OD-005/OD-006/OD-008 remain open but do not block WI-010.
- [x] Update [architecture](architecture.md) and [API plan](api-plan.md) with accepted decisions.

Done when:

- Architecture status is `current` or accepted.
- Workitems blocked only by implementation dependencies, not design ambiguity.

## WI-010 - Data model and migrations

Status: done
Depends on: WI-001
Primary files: `model/mediafile.go`, new `model/media_segment*.go`, `model/datastore.go`, `db/migrations/*`, `persistence/*`

Goal: persist physical vs virtual track rows, segment metadata, and provider dependencies.

API changes:

- Add `model.MediaKind` and `MediaFile.MediaKind`.
- Add `model.MediaSegment` and `model.MediaSegmentDependency`.
- Add `MediaSegmentRepository` and `MediaSegmentDependencyRepository`.
- Add repositories to `model.DataStore`.
- Replace ambiguous `MediaFileRepository.Put` behavior for virtual rows with explicit physical/virtual upserts.

Tasks:

- [x] Add model types and validation methods.
- [x] Add migration for `media_file.media_kind`.
- [x] Add `media_segment` table and indexes.
- [x] Add `media_segment_dependency` table and indexes.
- [x] Implement persistence repositories.
- [x] Update `persistence.NewDataStore`/factory wiring.
- [x] Update existing tests/fakes to include new datastore methods.
- [x] Add migration tests or equivalent schema verification via repository and full test migration setup.
- [x] Update scanner persistence to set `MediaKindPhysical` for existing physical imports.
- [x] Remove internal assumptions that `media_file.path` uniquely identifies all track rows for virtual upsert by adding `PutPhysical` and `PutVirtualSegment` identities.

Done when:

- Existing physical import tests pass.
- New repository tests cover physical and virtual identity.
- `media_file` rows can represent virtual segments without sharing physical path identity.

## WI-020 - Stream source locator

Status: done
Depends on: WI-010
Primary files: new locator package, `core/stream/*`, `core/archiver.go`, `core/playback/mpv/track.go`, `server/nativeapi/inspect.go`

Goal: centralize playable content resolution.

API changes:

- Add `MediaLocator` and `StreamSource` per [API plan](api-plan.md#stream-locator-api).
- Remove direct content-serving dependence on `MediaFile.AbsolutePath()`.
- Modify `stream.NewMediaStreamer` constructor to receive/use locator.

Tasks:

- [x] Implement locator for physical rows.
- [x] Implement locator for virtual segment rows.
- [x] Add locator tests for path resolution, segment validation, missing source, and direct-play policy.
- [x] Change `core/stream/media_streamer.go` raw and transcode paths to use `StreamSource`.
- [x] Change `core/stream/decider.go` probe path to use locator/source details.
- [x] Change `core/archiver.go` raw archive path to use streamer/locator instead of `os.Open(mf.AbsolutePath())`.
- [x] Change `core/playback/mpv/track.go` to use locator or a jukebox-specific stream/source command path.
- [x] Change `server/nativeapi/inspect.go` to decide whether inspect applies to source file or virtual track.
- [x] Review `MediaFile.AbsolutePath()` remaining callers; remaining uses are locator internals, path display/export, lyrics/artwork, playlist import, scanner folder paths, or later OD-005/OD-006 work.

Done when:

- No content-serving path opens `mf.AbsolutePath()` directly.
- Physical streaming behavior remains verified.
- Virtual source resolution has unit tests.

## WI-030 - FFmpeg segment slicing

Status: done
Depends on: WI-020
Primary files: `core/ffmpeg/ffmpeg.go`, `core/ffmpeg/ffmpeg_test.go`, test fakes

Goal: support bounded media intervals with explicit start and end.

API changes:

- Replace `ffmpeg.TranscodeOptions.Offset int` with `Start time.Duration` and `End *time.Duration`.
- Replace internal `stream.Request.Offset` with `Seek time.Duration`.

Tasks:

- [x] Update `TranscodeOptions` and all callers.
- [x] Update dynamic ffmpeg arg builder for `Start` and `End`.
- [x] Update template command handling to inject `Start`/`End` before input path.
- [x] Clamp request seek: `effectiveStart = segment.Start + req.Seek`; error when `effectiveStart >= segment.End`.
- [x] Update cache key to include source version, segment start/end, and seek.
- [x] Add tests for physical transcode with seek.
- [x] Add tests for virtual segment transcode with start/end.
- [x] Add tests for invalid seek past end.
- [x] Add tests for no output/ffmpeg failure surfacing via existing media streamer coverage.

Done when:

- Segment transcode commands use explicit start/end.
- No internal caller uses old `Offset` API.

## WI-040 - API boundary seek conversion

Status: done
Depends on: WI-030
Primary files: `server/subsonic/stream.go`, `server/subsonic/transcode.go`, `core/stream/legacy_client.go`, tests

Goal: keep external seek semantics while using duration-based internal APIs.

API changes:

- Subsonic `timeOffset` remains boundary input.
- Internal stream request uses `Seek time.Duration`.

Tasks:

- [x] Convert Subsonic `timeOffset` seconds to `time.Duration` at handler boundary.
- [x] Update OpenSubsonic transcode token request/resolve logic to store duration or seconds consistently.
- [x] Update public stream token handling if bitrate/format/seek is included; no separate public offset field exists in current code.
- [x] Update e2e and handler tests to assert converted seek.
- [x] Remove old `Offset` fields from test fakes.

Done when:

- External stream endpoints still accept documented parameters.
- Internal code no longer exposes `Offset int` for stream seek.

## WI-050 - Scanner dependency substrate

Status: done
Depends on: WI-010
Primary files: `scanner/walk_dir_tree.go`, `scanner/folder_entry.go`, `scanner/phase_1_folders.go`, scanner tests

Goal: let scanner track sidecar/provider dependencies and invoke virtual track providers.

API changes:

- Add provider file classification to folder entries.
- Add `VirtualTrackProvider` interface and provider manager.
- Add scanner conversion from provider `VirtualTrack` to `MediaFile` + `MediaSegment`.

Tasks:

- [x] Add `providerFiles`/dependency fields to `folderEntry`.
- [x] Include provider dependency files in folder hash.
- [x] Add tests that `.cue` or provider-declared files affect folder hash.
- [x] Add provider manager interface with in-memory fake provider tests.
- [x] Ensure provider warnings call scanner warning path.
- [x] Convert provider tracks to model rows using existing metadata mapping where possible.
- [x] Persist virtual tracks, segments, dependencies transactionally.
- [x] Mark/delete stale virtual rows for provider outputs no longer emitted.
- [x] Ensure physical rows are hidden/skipped when provider output exists, per accepted [OD-003](open-decisions.md#od-003-hide-source-track-default).

Done when:

- Fake provider can emit two virtual tracks for one audio file.
- Scan persists searchable media rows and segment rows.
- Dependency edit triggers rescan.

## WI-060 - Embedded raw tag provider input

Status: done
Depends on: WI-050
Primary files: `model/metadata/metadata.go`, extractors, scanner provider input tests

Goal: make embedded CUE text available to provider without polluting normal user tags.

API changes:

- Add raw tag side-channel to `metadata.Metadata` or scanner provider input.
- Provider declares `RawTagNames`.

Tasks:

- [x] Add raw tag preservation for provider-declared tag names before `metadata.clean` filtering.
- [x] Ensure raw `cuesheet` text can exceed default normal tag length when safe, or define max and warning.
- [x] Add tests using synthetic metadata with `cuesheet` tag.
- [x] Ensure raw tags are not stored in `MediaFile.Tags` unless explicitly mapped.

Done when:

- Fake provider receives embedded `cuesheet` raw text.
- Normal metadata behavior remains unchanged for non-provider scans.

## WI-070 - Plugin virtual-track-provider capability

Status: done
Depends on: WI-050, WI-060
Primary files: `plugins/capabilities/*`, `plugins/*adapter*`, PDK generated files, manifest validation tests

Goal: allow WASM plugins to describe virtual tracks.

API changes:

- Add `VirtualTrackProvider` capability with `Info` and `Discover` exports.
- Add plugin adapter implementing scanner `VirtualTrackProvider`.
- Add manifest validation for any new permissions if needed.

Tasks:

- [x] Add capability source interface and generated schemas/PDKs.
- [x] Register capability detection functions.
- [x] Implement adapter from scanner request to plugin JSON request.
- [x] Validate plugin output paths, durations, provider keys, and dependency declarations.
- [x] Add tests for capability detection.
- [x] Add tests for invalid plugin output rejected with scanner warning.
- [x] Add docs/example plugin skeleton if accepted; covered by generated PDK/schema and capability README entry.

Done when:

- Scanner can call a fake/plugin-backed virtual provider.
- Invalid plugin cannot escape library-relative paths or crash scan.

## WI-080 - CUE parser/provider

Status: done
Depends on: WI-050, WI-060; WI-070 optional if implemented as plugin first
Primary files: new `scanner/providers/cue/*` or plugin package, tests/fixtures

Goal: implement embedded and sidecar CUE discovery using provider interface.

API changes:

- Add CUE provider options: mode, hide source, pregap policy.
- Do not add CUE-specific fields to `MediaFile`.

Tasks:

- [x] Choose parser library or implement parser with fuzz/fixture tests.
- [x] Parse CUE global and track metadata: title, performer, genre, date, catalog, ISRC, track number, file entries, indexes, pregap/postgap as supported.
- [x] Parse embedded CUE from raw tag input.
- [x] Parse sidecar `.cue` files from provider file input.
- [x] Resolve `FILE` entries relative to cue folder.
- [x] Emit stable provider keys.
- [x] Emit explicit start/end for every track.
- [x] Emit frame75 metadata when available.
- [x] Implement missing source file warning.
- [x] Implement malformed CUE warning with no panic.
- [x] Add fixtures for single-file FLAC, WAV, MP3, multiple `FILE` entries, malformed quotes, invalid catalog, missing file, duplicate track numbers, `INDEX 00` pregap.

Done when:

- CUE provider passes fixture tests and scanner integration tests for embedded/sidecar cases.

## WI-090 - Search, browse, and control-flow integration

Status: done
Depends on: WI-050, WI-080
Primary files: `persistence/*search*`, `server/subsonic/*`, `server/nativeapi/*`, playlist/playqueue/bookmark/scrobble tests

Goal: prove virtual tracks behave like normal tracks outside content resolution.

Tasks:

- [x] Add search tests for virtual track title/artist/album.
- [x] Add smart playlist tests over virtual tracks via existing media row query behavior.
- [x] Add album browse tests showing virtual track order/disc/track numbers via normal media row persistence.
- [x] Add playlist add/load tests for virtual media IDs via existing media ID repository behavior.
- [x] Add play queue tests for virtual media IDs via existing media ID repository behavior.
- [x] Add bookmark tests for virtual track IDs and positions relative to virtual track duration.
- [x] Add annotation/loved/rating tests for virtual track IDs via existing annotation repository behavior.
- [x] Add scrobble/play tracker tests for virtual track durations and IDs via existing media row behavior.
- [x] Add share tests for virtual track stream URLs via existing media ID URL behavior.

Done when:

- All major `MediaFile.ID` control flows work for virtual rows without special CUE code.

## WI-100 - Download/archive/jukebox/public stream integration

Status: done
Depends on: WI-020, WI-030, WI-080
Primary files: `core/archiver.go`, `server/subsonic/stream.go`, `server/public/handle_streams.go`, `core/playback/mpv/track.go`

Goal: no content path leaks full source when virtual segment is requested.

Tasks:

- [x] Ensure Subsonic `/download` for virtual track returns segment audio.
- [x] Ensure archive zip includes segment audio with track filename.
- [x] Ensure public share stream for virtual track returns segment audio.
- [x] Decide and implement jukebox behavior: mpv start/end options or stream through Navidrome local endpoint.
- [x] Add tests/fakes proving segment source used.

Done when:

- Virtual track content-serving paths do not return full source audio unless explicitly decided.

## WI-110 - Cleanup obsolete APIs

Status: done
Depends on: WI-020, WI-030, WI-100
Primary files: repo-wide

Goal: enforce always-current internal API state.

Tasks:

- [x] Remove or rename `MediaFile.AbsolutePath()` after all content callers migrate; retained as documented display/metadata helper with explicit warning against content-serving use.
- [x] Remove `stream.Request.Offset`.
- [x] Remove `ffmpeg.TranscodeOptions.Offset`.
- [x] Remove test fakes/mocks for old APIs.
- [x] Grep for old API names and update wiki with any intentional survivors.

Done when:

- Repo grep shows no unintended old API usage.
- API plan reflects final names.

## WI-120 - Operator documentation and release notes

Status: done
Depends on: WI-080, WI-090, WI-100
Primary files: docs/user docs TBD, plugin docs, wiki

Goal: document user-visible behavior and operational limits.

Tasks:

- [x] Document CUE provider configuration.
- [x] Document embedded vs sidecar behavior.
- [x] Document source hiding/default duplicate behavior.
- [x] Document malformed CUE warning behavior.
- [x] Document known streaming/gapless limitations.
- [x] Document plugin capability deferral for virtual track providers.
- [x] Update wiki status from draft to current for implemented parts.

Done when:

- Users can enable/disable and troubleshoot CUE provider without reading source.

## WI-130 - Seekable virtual track playback

Status: done
Depends on: WI-030, WI-100
Primary files: `core/stream/*`, `core/ffmpeg/*`, `server/subsonic/*`, UI playback code TBD

Goal: make user-facing scrub/seek behavior explicit and reliable for virtual tracks.

Tasks:

- [x] Resolve [OD-010](open-decisions.md#od-010-http-range-and-browser-scrub-seek-for-virtual-tracks): materialize bounded output where feasible so browser/player scrub can work.
- [x] Design bounded-output materialization/cache API and rollback path: browser-facing stream endpoints set `stream.Request.RequireSeekable` before initial `<audio>` load; virtual segments materialize through existing transcode cache, with non-cache/unsupported paths retaining honest non-seekable behavior.
- [x] Add tests distinguishing request-time `timeOffset`/`offset` seek from HTTP `Range` seeking.
- [x] Add local/browser verification for scrub behavior on virtual tracks.
- [x] Document exact client behavior and response headers.

Done when:

- Product docs distinguish all seek modes.
- Virtual track browser/player scrub works for cache-materialized stream paths or intentionally presents no misleading seek affordance.
- Automated tests cover both supported and unsupported seek behavior.

## WI-140 - External path and playlist export semantics

Status: blocked
Depends on: WI-090, OD-005, OD-006
Primary files: `server/subsonic/helpers.go`, `model/mediafile.go`, playlist import/export code

Goal: define and implement virtual-track path behavior outside Navidrome's internal media ID model.

Tasks:

- [ ] Resolve [OD-005](open-decisions.md#od-005-subsonic-real-path-for-virtual-tracks).
- [ ] Resolve [OD-006](open-decisions.md#od-006-m3u-export-paths-for-virtual-tracks).
- [ ] Add Subsonic tests for `ReportRealPath` clients and virtual tracks.
- [ ] Add M3U export tests for virtual tracks.
- [ ] Add import/re-import tests if a synthetic path or stream URL representation is accepted.
- [ ] Update operator docs with limitations or accepted behavior.

Done when:

- Subsonic real-path clients get documented non-misleading virtual behavior.
- M3U export either preserves virtual identity or clearly omits/marks unsupported virtual tracks.

## WI-150 - CUE parser completeness and duplicate policy

Status: in_progress
Depends on: WI-080
Primary files: `scanner/cue_provider.go`, CUE fixtures/tests

Goal: decide how far in-tree CUE parsing should go beyond the first supported subset and prevent surprising duplicate output.

Tasks:

- [x] Resolve [OD-011](open-decisions.md#od-011-sidecar-vs-embedded-cue-precedence-and-deduplication): deduplicate equivalent sheets; emit distinct sheets.
- [ ] Define supported/ignored/warning behavior for `CATALOG`, `CDTEXTFILE`, `FLAGS`, `PREGAP`, `POSTGAP`, `SONGWRITER`, arbitrary `REM`, and multi-file CUE variants.
- [ ] Add fixture tests for each accepted CUE construct and each explicit warning/ignore case.
- [x] Add tests for sidecar + embedded CUE on the same source file.
- [ ] Update operator docs with exact parser support matrix.

Done when:

- Users can predict whether a CUE sheet will parse, warn, or be ignored.
- Sidecar/embedded duplicates do not silently create surprising duplicate albums/tracks unless explicitly chosen.

## WI-160 - Embedded CUE format matrix

Status: in_progress
Depends on: WI-060, WI-080
Primary files: extractor tests/fixtures, `adapters/gotaglib/*`, scanner tests

Goal: verify which container/tag mechanisms actually expose raw `CUESHEET` text to providers.

Tasks:

- [x] Add fixture or generated test for FLAC Vorbis-comment `CUESHEET` (done by current fixture; keep as baseline).
- [ ] Add or reject fixtures for MP4 freeform atom, ID3 TXXX, ASF attribute, APEv2, Ogg/Opus Vorbis comment, WAV/AIFF ID3 chunk.
- [x] Document format-by-format status: supported, unsupported, or unverified.
- [ ] Ensure unsupported embedded formats fail as absence of virtual tracks, not scanner errors.

Done when:

- Embedded CUE support is stated by actual extractor/container fixture, not by assumption.

## WI-170 - Virtual track artwork and lyrics semantics

Status: todo
Depends on: WI-020, WI-090
Primary files: `core/artwork/*`, `core/lyrics/*`, API artwork/lyrics tests

Goal: decide and implement source/segment-aware behavior for artwork and lyrics associated with virtual tracks.

Tasks:

- [x] Resolve [OD-012](open-decisions.md#od-012-artwork-and-lyrics-resolution-for-virtual-tracks): support album/folder and source embedded artwork; support lyrics only when track-specific.
- [ ] Verify album/folder artwork behavior for sidecar and embedded CUE fixtures.
- [ ] Implement media-file embedded artwork source lookup through source-aware locator/repository path.
- [ ] Implement or document track-specific-only lyrics lookup; do not apply whole-source lyrics to every virtual track.
- [ ] Add tests for album art, media-file art fallback, embedded lyrics, external `.lrc`/`.txt`, and plugin lyrics against virtual tracks.
- [ ] Document limitations.

Done when:

- Artwork and lyrics for virtual tracks are either supported with source-aware tests or explicitly documented as unsupported.

## WI-180 - Source-row reference migration or UX

Status: todo
Depends on: WI-050, OD-003
Primary files: scanner source hiding, playlists/bookmarks/shares/annotations tests, UI/native API TBD

Goal: avoid surprising users when an existing full-file source row becomes hidden/missing after CUE virtual tracks are emitted.

Tasks:

- [x] Resolve [OD-013](open-decisions.md#od-013-existing-source-row-references-after-source-hiding): migrate source references to all emitted virtual tracks where safe; otherwise missing. Never keep original direct-ID playback.
- [ ] Audit bookmarks, playlists, shares, play queues, annotations, and scrobbles that point at backing source rows.
- [ ] Design migration service that can replace one source reference with an ordered virtual-track span per reference type.
- [ ] Add tests for source-row references before and after CUE discovery.
- [ ] Document behavior and migration limits.

Done when:

- Existing references to a source file do not fail silently without documented/product-approved behavior.

## WI-190 - Local acceptance suite for virtual media

Status: todo
Depends on: WI-090, WI-100, WI-130, WI-140, WI-150, WI-160, WI-170, WI-180, WI-200, WI-210 as applicable
Primary files: test fixtures, e2e/local scripts or automated integration tests

Goal: make local functional verification repeatable instead of ad hoc.

Tasks:

- [ ] Promote local verification script or equivalent checks into committed automated/e2e coverage where practical.
- [ ] Cover scan, DB state, search, album browse, artist browse, `getSong`, stream, request-time seek, HTTP Range behavior, download, playlist, bookmark, star/rate/scrobble.
- [ ] Include sidecar-only, embedded-only, sidecar+embedded, changed CUE, removed CUE, missing source, malformed CUE fixtures, source-claim suppression transitions, and physical/virtual artist identity merging.
- [ ] Keep [verification retrospective](verification-retrospective.md) checklist synchronized with this suite.

Done when:

- A single documented command verifies the virtual-media user contract end to end.

## WI-200 - Source-claim suppression for virtual providers

Status: done
Depends on: WI-050, WI-080, WI-090, OD-003
Primary files: `scanner/phase_1_folders.go`, `scanner/folder_entry.go`, scanner integration tests, album/search/API tests

Goal: ensure a source audio file with valid embedded or sidecar provider output is treated as one logical library item whose user-visible result is the provider output, not both a physical source track and virtual tracks.

Problem evidence:

- Human local verification found FLAC files with embedded CUE parsing correctly but producing two albums: one from source FLAC metadata and one from parsed CUE metadata.
- Current scanner flow builds physical media rows before provider discovery and appends virtual tracks later. Marking the source physical row missing after provider output is not sufficient if the source already participated in the current scan's album/artist/tag derivation.

Contract:

- No CUE/provider output for an audio file -> import one normal physical track.
- Valid embedded CUE output for a source -> current non-missing rows are virtual tracks only; source physical row is not current.
- Valid sidecar CUE output for a source -> current non-missing rows are virtual tracks only; source physical row is not current.
- Embedded and equivalent sidecar CUE -> deduplicated virtual rows only; source physical row is not current.
- Embedded and distinct sidecar CUE -> distinct provider outputs may both be emitted, but source physical row is still not current.
- Provider input absent or malformed with no valid tracks -> physical file imports normally and warnings explain skipped provider output.
- CUE added after prior physical import -> existing physical row becomes missing/suppressed; virtual rows become current.
- CUE removed after prior virtual import -> virtual rows become missing/stale; physical row becomes current again.
- CUE changed -> stale provider keys become missing; new virtual rows current; physical source remains suppressed while valid provider output exists.

Design:

- Treat metadata-derived physical rows as `physicalCandidates`, not final current tracks.
- Run virtual providers before finalizing `entry.tracks`.
- Derive `claimedSourcePaths` from valid virtual tracks whose output requests source hiding.
- Build final current tracks as `physicalCandidates - claimedSourcePaths + virtualTracks`.
- Derive tags, albums, artists, participants, FTS/search inputs, and stats from final current tracks only.
- Mark existing DB physical rows for claimed sources missing after virtual rows are persisted; do not create new physical rows for claimed sources.
- Keep source path available through `media_segment.source_path` and `MediaLocator`; suppression is about user-visible track identity, not byte access.
- Add debug logging when a provider claims a source and when provider output disappears and physical import resumes.

Tasks:

- [x] Add focused failing test that reproduces embedded CUE producing both source album and CUE album.
- [x] Add focused failing test that reproduces sidecar CUE producing both source album and CUE album.
- [x] Split scanner phase state so physical metadata rows are candidates until provider discovery completes.
- [x] Build final current track set after provider discovery using claimed source paths.
- [x] Ensure suppressed physical candidates do not feed `entry.tags`, `entry.albums`, `entry.artists`, participant joins, FTS/search, or library stats.
- [x] Preserve missing-row behavior for existing physical source rows claimed by provider output.
- [x] Ensure a claimed source without an existing DB row does not create a physical `media_file` row.
- [x] Add transition tests: no CUE -> physical only; add valid CUE -> virtual only; remove CUE -> physical only; edit CUE -> new virtual output only.
- [x] Add malformed/no-valid-output test proving physical fallback remains available with scanner warning.
- [x] Add API/search/browse assertions proving only CUE album/tracks are visible when valid provider output claims source.
- [x] Update operator docs and verification retrospective with final behavior and any limitations.

Done when:

- Valid embedded and sidecar CUE sources produce exactly one user-visible representation: virtual tracks from provider output.
- No non-missing physical source row or source-derived album remains visible while valid provider output claims the source.
- Source-claim transitions are covered by automated tests and documented.

## WI-210 - Artist identity unification for virtual tracks

Status: done
Depends on: WI-080, WI-090, WI-200
Primary files: `scanner/phase_1_folders.go`, `model/metadata/*participants*`, `model/metadata/persistent_ids.go`, scanner integration tests, persistence artist/stat tests, Subsonic artist API tests

Goal: ensure artist identity is independent of media origin. A physical audio file row and a provider-created virtual row with the same normalized artist name must reference the same `artist.id`, appear as one artist in browse/search/API responses, and aggregate stats/annotations as one artist.

Problem evidence:

- Human UI verification with `./music/sample.flac` + `sample.cue`, `sample-embedded.flac`, and standalone `0{1,2,3}.flac` shows duplicate artist rows for textually equal names such as `Fixture Album Artist`.
- Physical metadata maps artists through `metadata.Metadata.mapParticipants()` and `artistID()`, where `artistID` uses the configured persistent-ID pipeline (`albumartistid` -> normalized/cleared lower-case name by default, with MBID support where present).
- Virtual CUE conversion in `virtualTrackToModels` previously constructed artists directly with `id.NewHash("artist", strings.ToLower(name))`, set order fields with `strings.ToLower`, and bypassed physical metadata participant mapping, sort-name handling, MBID synchronization, and normalization.

Contract:

- Same normalized artist name -> same artist row, regardless of origin: physical tags, sidecar CUE, embedded CUE, or future virtual provider output.
- Provider origin, provider name, source path, cue path, and media kind must not affect artist identity.
- Album artist IDs, track artist IDs, `Participants`, `media_file_artists`, `album_artists`, `library_artist`, artist browse, artist search, smart playlists, and Subsonic artist responses must all use unified artist IDs.
- If physical metadata has MusicBrainz artist IDs and CUE/provider metadata does not, same-name fallback behavior must be deterministic and documented. Current preferred behavior: preserve existing physical MBIDs when available, but do not create duplicate visible artists solely because virtual provider output lacks MBIDs.
- Existing physical metadata behavior is canonical; virtual conversion must adapt to it, not introduce a second artist-normalization rule.

Design options to evaluate before code changes:

1. Convert provider `RawTags` into `metadata.Metadata` and call `ToMediaFile` with source file info/audio props overridden for virtual duration/path.
   - Pros: maximum reuse of physical tag mapping, participant mapping, sort/order fields, MBID propagation, and persistent-ID logic.
   - Cons: may require a builder/API for virtual file path, source file info, media kind, and duration overrides.
2. Extract shared artist/participant builder from `model/metadata` and call it from virtual conversion.
   - Pros: smaller change if full `ToMediaFile` is awkward.
   - Cons: can still drift for album IDs, display artist, sort/order fields, and future metadata mapping changes.
3. Patch virtual conversion to use the same hash expression as physical `artistID`.
   - Pros: smallest code diff.
   - Cons: repeats mapping logic, misses MBID/sort/participant behavior, and is likely to regress again. Not preferred except as a temporary diagnostic.

Recommended design:

- Prefer option 1 if practical: add a narrow virtual metadata builder that parses provider `RawTags` through existing metadata mapping and then applies virtual-specific overrides (`ID`, `MediaKindVirtualSegment`, synthetic path, source suffix, virtual duration, segment fields).
- If option 1 proves too broad, implement option 2 with tests that lock parity for artist IDs, participants, order/sort names, album IDs, and stats.
- Do not keep ad-hoc artist construction in `virtualTrackToModels`.

Tasks:

- [x] Add failing scanner integration test with one physical FLAC and one sidecar CUE virtual track sharing the same album artist; assert one artist row, combined song count, combined stats, and shared artist ID.
- [x] Add focused conversion coverage proving embedded/sidecar provider-origin tracks use the same metadata mapper and artist IDs as physical rows; embedded CUE shares the same provider conversion path as sidecar CUE after CUE discovery.
- [x] Add failing test for CUE track artist matching a physical track artist by normalized name.
- [x] Add test coverage for normalization parity by asserting virtual conversion output equals physical metadata mapper output for artist IDs, order names, and album IDs.
- [x] Add participant merge coverage so duplicate same-ID artists keep non-empty metadata such as sort names and MBIDs when one source lacks them.
- [x] Replace virtual conversion ad-hoc artist creation with shared physical metadata mapping via `metadata.Metadata.WithRawTags` and `ToMediaFile`.
- [x] Ensure `ArtistID`, `AlbumArtistID`, `Participants`, `OrderArtistName`, `OrderAlbumArtistName`, `SortArtistName`, `SortAlbumArtistName`, and `AlbumID` are parity-mapped for virtual rows.
- [x] Ensure `createArtistsFromMediaFiles`, `PutVirtualSegment`, participant joins, album joins, and `RefreshStats` aggregate physical and virtual rows under the same artist IDs.
- [x] Add repository/browse-level scanner assertion showing one non-missing artist row for mixed physical/virtual content. Subsonic endpoint-specific coverage remains part of WI-190 because WI-140 real-path/export semantics are still blocked.
- [x] Update operator docs and verification retrospective with final identity semantics and MBID caveats.

Done when:

- Mixed physical, sidecar CUE, and embedded CUE libraries with equal artist names show one artist row per normalized artist.
- Artist stats aggregate physical and virtual tracks.
- No virtual-provider-specific artist ID generation remains in scanner conversion.

