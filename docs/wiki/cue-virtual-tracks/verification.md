# Verification plan: CUE virtual tracks

Status: draft
Last updated: 2026-06-18

This page defines evidence required before declaring workitems complete. Update it when APIs or workitems change.

## Global verification rules

- Do not claim done without fresh test/build evidence.
- Prefer focused failing tests before behavior changes where expected output is known.
- After API removals, grep for old API names.
- For documentation-only changes, verify links/paths and git diff.
- For scanner/playback behavior, use unit tests plus at least one e2e or integration test path.

## Documentation verification

Applies to WI-000, WI-001, WI-120.

Commands:

```bash
find docs/wiki -type f -name '*.md' -print | sort
rg -n '\]\([^)]*\)' docs/wiki plan.md
```

Required evidence:

- Index links all pages.
- Log entry exists for material wiki changes.
- No referenced wiki page is missing.
- Workitem statuses match current implementation state.

## WI-010 data model verification

Tests to add/run:

- Model validation tests for `MediaSegment.Validate`.
- Repository tests for:
  - physical row upsert
  - virtual row upsert by provider key
  - duplicate provider key rejection/update
  - segment fetch by media id
  - dependency fetch by folder/path
  - stale provider keys marked missing according to OD-007
- Migration/schema test or lightweight DB creation test.

Likely commands:

```bash
go test ./model ./persistence ./db/migrations
```

Acceptance:

- Existing physical media tests pass.
- Virtual rows do not depend on unique physical source path.

## WI-020 locator verification

Tests to add/run:

- Physical locator returns source file path with no segment.
- Virtual locator returns source file path with segment start/end.
- Missing source returns typed error.
- Invalid segment returns typed error.
- Direct play policy differs for virtual rows.
- `core/archiver.go`, `core/playback/mpv/track.go`, and stream paths use locator/fakes in tests.

Search checks:

```bash
rg -n 'AbsolutePath\(|os\.Open\(.*mf|mf\.AbsolutePath' core server model scanner
```

Acceptance:

- No content-serving caller opens `mf.AbsolutePath()` directly.
- Any remaining `AbsolutePath` use is documented display-only or removed.

## WI-030 ffmpeg verification

Tests to add/run:

- Dynamic command for physical seek includes start offset.
- Dynamic command for virtual segment includes start and end.
- Request seek is relative to segment start.
- Seek past segment end returns error before ffmpeg starts.
- Cache key changes when segment start/end changes.
- Template-command behavior is explicitly tested or rejected.

Likely commands:

```bash
go test ./core/ffmpeg ./core/stream
rg -n 'Offset\s+int|\.Offset|TranscodeOptions\{[^}]*Offset' core server model tests
```

Acceptance:

- Old internal `Offset` API is gone.
- Segment commands are deterministic and tested.

## WI-040 API boundary verification

Tests to add/run:

- Subsonic `/stream?timeOffset=30` maps to `Request.Seek == 30s`.
- Transcode token resolve path preserves seek.
- Existing OpenSubsonic `transcodeOffset` advertised behavior remains correct at boundary.

Likely commands:

```bash
go test ./server/subsonic ./server/e2e
```

Acceptance:

- External parameters parse correctly.
- Internal offset seconds are not exposed beyond boundary.

## WI-050 scanner substrate verification

Tests to add/run:

- Folder hash changes when provider sidecar changes size or modtime.
- Fake provider emits two virtual tracks for one source file.
- Scanner persists two `media_file` rows plus two `media_segment` rows.
- Provider warnings appear in scanner warning channel/log path.
- Stale provider outputs are marked missing according to OD-007.
- Physical-only scan remains unchanged.

Likely commands:

```bash
go test ./scanner ./core/storage/...
```

Acceptance:

- Dependency edits trigger rescan.
- Virtual rows participate in album/tag/artist creation.

## WI-060 raw tag verification

Tests to add/run:

- Raw `cuesheet` tag is available to provider.
- Raw `cuesheet` tag is not stored in normal `MediaFile.Tags` unless explicitly mapped.
- Oversized raw tag behavior produces warning or accepted result according to implementation limit.

Likely commands:

```bash
go test ./model/metadata ./scanner
```

Acceptance:

- Embedded CUE input reaches provider without polluting normal metadata.

## WI-070 plugin capability verification

Tests to add/run:

- Capability detection recognizes virtual track provider exports.
- Manifest validation covers any new permission requirements.
- Adapter passes discover request and parses response.
- Invalid plugin output path outside library is rejected.
- Invalid segment start/end is rejected.
- Plugin panic/error becomes scanner warning/error, not process panic.

Likely commands:

```bash
go test ./plugins/...
```

Acceptance:

- Fake plugin provider can drive scanner provider interface.
- Security validation blocks path escape.

## WI-080 CUE provider verification

Fixtures required:

- Embedded CUE in audio tags.
- Sidecar `.cue` plus single FLAC source.
- Sidecar `.cue` plus WAV source.
- MP3 plus CUE.
- Multiple `FILE` entries.
- Missing referenced source file.
- Malformed quote case that previously could panic in PR #2201.
- Invalid/12/13/14 digit CATALOG cases.
- `INDEX 00` pregap.
- Duplicate or out-of-order tracks.

Tests to add/run:

- Parser unit tests for every fixture.
- Provider unit tests for stable provider keys.
- Scanner integration tests for embedded and sidecar CUE.
- Warning tests for malformed/missing inputs.

Likely commands:

```bash
go test ./scanner/providers/cue ./scanner
```

Acceptance:

- No malformed fixture panics.
- Every emitted virtual track has stable provider key and explicit start/end.

## WI-090 search/control verification

Tests to add/run:

- Media search returns virtual track by title/artist/album.
- FTS and legacy/LIKE search paths behave as expected where configured.
- Smart playlist criteria can select virtual tracks.
- Album browsing orders virtual tracks by disc/track.
- Playlist tracks persist virtual `media_file_id`.
- Play queue stores virtual IDs.
- Bookmark positions apply relative to virtual track duration.
- Annotations/loved/rating attach to virtual IDs.
- Scrobbles store virtual media ID.
- Shares load and stream virtual media ID.

Likely commands:

```bash
go test ./persistence ./server/subsonic ./server/nativeapi ./core/scrobbler ./core/playback
```

Acceptance:

- No control-flow code needs CUE-specific branching.

## WI-100 content-serving verification

Tests to add/run:

- Subsonic stream virtual track does not include bytes before segment start.
- Subsonic download virtual track does not return full source file.
- Archive zip entry for virtual track contains segment audio.
- Public share stream for virtual track uses segment.
- Jukebox/mpv starts/stops at segment boundaries or uses approved alternative.

Likely commands:

```bash
go test ./core/stream ./core/archiver ./server/subsonic ./server/public ./core/playback/...
```

Acceptance:

- Full source content does not leak through virtual track requests.

## WI-110 cleanup verification

Required grep checks:

```bash
rg -n 'AbsolutePath\(' model core server scanner plugins
rg -n 'Offset\s+int|\.Offset|TranscodeOptions\{[^}]*Offset' core server model tests
rg -n 'SubTrack|CUEFile|CUESheetSupport|TagCUE' model core scanner server persistence plugins
```

Acceptance:

- Old APIs are removed or intentional survivors are documented in [API plan](api-plan.md).
- No CUE-specific fields exist on `MediaFile`.

## Final integration verification

Before declaring feature ready:

```bash
go test ./...
```

Manual or e2e fixture scenario:

1. Library contains `Album.flac` with embedded CUE.
2. Library contains `Disc.cue` + `Disc.flac` sidecar pair.
3. Scan imports virtual tracks.
4. Search finds a virtual track.
5. Subsonic stream plays only selected segment.
6. Playlist stores virtual track and survives rescan after title edit.
7. Source FLAC/sidecar audio file does not appear as a second physical album while valid CUE output exists.
8. Physical FLAC tracks and sidecar/embedded CUE virtual tracks with the same artist names appear under one artist row, not duplicate rows.
9. Malformed cue logs warning and does not abort scan; physical fallback behavior matches WI-200.

## WI-130 seekable playback verification

Tests/evidence required:

- Request-time `timeOffset`/`offset` seek still returns bounded segment audio from `segmentStart + offset`.
- HTTP `Range` behavior is explicitly tested for virtual tracks.
- If Range seek remains unsupported for a fallback path, response headers and UI behavior must not imply it is supported.
- Seekable cache/materialization is implemented for virtual segment Range requests; verify `Accept-Ranges`, `206 Partial Content`, duration, and no audio outside segment bounds.

Likely commands:

```bash
go test ./core/stream ./server/subsonic ./server/e2e
```

## WI-140 external path and playlist verification

Tests/evidence required:

- Subsonic `ReportRealPath` virtual-track behavior matches OD-005.
- M3U export virtual-track representation matches OD-006.
- Re-import behavior is covered if exported representation is intended to be importable.
- Source physical path is not reported as the virtual track unless explicitly accepted.

## WI-150 parser completeness and duplicate-policy verification

Fixtures/evidence required:

- Sidecar-only, embedded-only, and sidecar+embedded for same source.
- One fixture for each newly supported CUE construct.
- One warning/ignore assertion for each explicitly unsupported CUE construct.
- Duplicate/precedence behavior matches OD-011.

## WI-160 embedded format matrix verification

Fixtures/evidence required:

- FLAC Vorbis-comment `CUESHEET` baseline.
- MP4 freeform atom, ID3 TXXX, ASF attribute, APEv2, Ogg/Opus Vorbis comment, WAV/AIFF ID3 chunk: each marked supported by fixture or explicitly unsupported/unverified.
- Unsupported formats produce absence of virtual tracks, not scanner failure.

## WI-170 artwork and lyrics verification

Tests/evidence required:

- Album/folder artwork for virtual tracks.
- Media-file embedded artwork behavior according to OD-012.
- Embedded lyrics behavior for virtual tracks.
- External `.lrc`/`.txt` behavior for virtual tracks.
- Plugin lyrics behavior for virtual tracks.

## WI-180 source-row reference verification

Tests/evidence required:

- Existing playlist/bookmark/share/play queue/annotation pointing to source physical row before CUE discovery.
- Behavior after source row is suppressed by virtual provider output.
- Any migration/hidden-source-playback behavior matches OD-013.

## WI-190 local acceptance suite verification

Required evidence:

- One documented command/script verifies the end-to-end virtual media contract.
- Suite covers scanner, DB state, search, browse, stream, seek modes, download, playlist, bookmark, star/rating, and scrobble.
- Suite includes changed/removed/malformed provider inputs, source-claim transitions, and physical/virtual artist identity merging.

## WI-200 source-claim suppression verification

Tests/evidence required:

- Embedded CUE source with conflicting physical album tags imports only CUE virtual tracks as non-missing current media.
- Sidecar CUE source with conflicting physical album tags imports only CUE virtual tracks as non-missing current media.
- Equivalent embedded+sidecar CUE deduplicates virtual output and still suppresses the physical source.
- Distinct embedded+sidecar CUE may emit distinct virtual outputs, but still suppresses the physical source.
- No CUE/provider output imports the physical source normally.
- Malformed/no-valid CUE output warns and imports physical source normally unless a later decision changes fallback policy.
- Add CUE after a physical scan marks the existing source row missing and creates visible virtual rows only.
- Remove CUE after a virtual scan marks stale virtual rows missing and restores the physical row as current.
- Edit CUE after a virtual scan marks stale provider keys missing and exposes only new virtual rows, not the source physical album.
- Album browse, search, smart playlists, media-file counts, FTS, artist stats, and API `getAlbum`/`getSong` derive from final current rows only.

Likely commands:

```bash
go test ./scanner ./persistence ./server/subsonic
```

Acceptance:

- Valid provider output and its source file are one logical library item: provider virtual tracks are the user-visible result, and the backing source physical row does not create duplicate albums/search results.

## WI-210 artist identity unification verification

Implemented evidence:

- `scanner/phase_1_virtual_provider_test.go`: virtual provider conversion produces the same artist IDs, participant IDs, order names, and album IDs as physical metadata mapping for equal names.
- `scanner/scanner_test.go`: mixed physical FLAC plus sidecar CUE virtual tracks produce one non-missing artist row and aggregated song count.
- `model/participants_test.go`: duplicate same-ID participants preserve non-empty artist metadata when one source lacks it.

Tests/evidence required:

- Physical files and sidecar CUE virtual tracks with identical album artist names share one `artist.id` and one visible artist row.
- Physical files and embedded CUE virtual tracks with identical album artist names share one `artist.id` and one visible artist row.
- Track artist names from CUE and physical metadata share one `artist.id` when normalized names are equal.
- Album artist, track artist, and participant join tables use the same IDs across physical and virtual origins.
- Artist browse, artist search, album browse, smart playlists by artist, annotations, and stats aggregate physical and virtual rows for the same artist.
- Case/article/punctuation normalization follows existing physical metadata behavior; virtual conversion must not invent a second normalization rule.
- If physical metadata has MBIDs and CUE does not, same-name fallback behavior is explicitly tested and documented.

Likely commands:

```bash
go test ./model/metadata ./scanner ./persistence ./server/subsonic
```

Acceptance:

- Provider origin is not part of artist identity. Equal normalized artist names resolve to the same artist rows and aggregate stats across physical and virtual tracks.
