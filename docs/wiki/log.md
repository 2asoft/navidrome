# Wiki maintenance log

## [2026-06-18] restructure | create CUE virtual tracks wiki

Changed:

- Converted top-level `plan.md` into a wiki entry point and commandment page.
- Added wiki operating rules in `docs/wiki/README.md`.
- Added index, evidence, architecture, API plan, workitems, open decisions, and verification pages for CUE virtual tracks.

Sources:

- User prompt on 2026-06-18 requesting plan breakdown and wiki persistence.
- Existing `plan.md` content from prior CUE architecture research.
- Repo files cited in [evidence](cue-virtual-tracks/evidence.md).

Pages touched:

- [plan.md](../../plan.md)
- [README](README.md)
- [index](index.md)
- [overview](cue-virtual-tracks/overview.md)
- [evidence](cue-virtual-tracks/evidence.md)
- [architecture](cue-virtual-tracks/architecture.md)
- [API plan](cue-virtual-tracks/api-plan.md)
- [workitems](cue-virtual-tracks/workitems.md)
- [open decisions](cue-virtual-tracks/open-decisions.md)
- [verification](cue-virtual-tracks/verification.md)

Unresolved:

- No implementation started.
- Open decisions remain in [open decisions](cue-virtual-tracks/open-decisions.md).

## [2026-06-18] ingest | expand CUE virtual tracks into executable workitems

Changed:

- Replaced top-level `plan.md` duplicate content with links to canonical wiki pages and the plan commandment.
- Filled CUE initiative pages with RFC-style overview, evidence inventory, architecture, API plan, workitems, open decisions, and verification plan.
- Broke implementation into workitems down to repo APIs to add, remove, or modify.

Sources:

- User prompt on 2026-06-18 requesting detailed workitems and API-level task planning.
- Existing `plan.md` research summary.
- Repo files cited in [evidence](cue-virtual-tracks/evidence.md).

Pages touched:

- [plan.md](../../plan.md)
- [overview](cue-virtual-tracks/overview.md)
- [evidence](cue-virtual-tracks/evidence.md)
- [architecture](cue-virtual-tracks/architecture.md)
- [API plan](cue-virtual-tracks/api-plan.md)
- [workitems](cue-virtual-tracks/workitems.md)
- [open decisions](cue-virtual-tracks/open-decisions.md)
- [verification](cue-virtual-tracks/verification.md)

Unresolved:

- No implementation started.
- Open decisions block implementation workitems as listed in [open decisions](cue-virtual-tracks/open-decisions.md).

## [2026-06-18] decision | accept CUE virtual tracks implementation gate

Changed:

- Recorded user acceptance of recommended blocking decisions.
- Marked WI-001 done and WI-010 ready to implement.
- Updated architecture and API plan to use accepted decisions instead of recommendations.

Sources:

- User prompt on 2026-06-18: "recommendations accepted".

Pages touched:

- [overview](cue-virtual-tracks/overview.md)
- [architecture](cue-virtual-tracks/architecture.md)
- [API plan](cue-virtual-tracks/api-plan.md)
- [workitems](cue-virtual-tracks/workitems.md)
- [open decisions](cue-virtual-tracks/open-decisions.md)
- [index](index.md)

Accepted decisions:

- Separate `media_segment` table.
- `core/media.MediaLocator`.
- Hide backing source track by default.
- Assign `INDEX 00` pregap to previous track.
- Mark virtual rows missing first, with GC later where existing semantics fit.
- Store nanoseconds plus optional CUE frame75 metadata.
- No backwards-compatibility shims for superseded internal Go APIs.

Unresolved:

- OD-005, OD-006, and OD-008 remain open for later workitems and do not block WI-010.

## [2026-06-18] implementation | start WI-010 data model and migrations

Changed:

- Marked WI-010 in progress before modifying code.

Sources:

- User prompt on 2026-06-18: "implement the entire plan".

Pages touched:

- [workitems](cue-virtual-tracks/workitems.md)

Unresolved:

- Implementation begins with WI-010 only. Later workitems remain todo until WI-010 is verified and committed.

## [2026-06-18] implementation | complete WI-010 data model and migrations

Changed:

- Marked WI-010 done after implementation and verification.
- Marked WI-020 ready to implement.

Sources:

- Implementation files for WI-010.
- Verification: `go test -tags netgo,sqlite_fts5 ./...` passed.

Pages touched:

- [workitems](cue-virtual-tracks/workitems.md)

Unresolved:

- WI-020 is next.
- OD-005, OD-006, and OD-008 remain open for later protocol/provider work.

## [2026-06-18] implementation | start WI-020 stream source locator

Changed:

- Marked WI-020 in progress before locator code changes.

Sources:

- Verified WI-010 commit `fdf3a289`.

Pages touched:

- [workitems](cue-virtual-tracks/workitems.md)

Unresolved:

- Locator API details will be implemented from [API plan](cue-virtual-tracks/api-plan.md#stream-locator-api).

## [2026-06-18] implementation | complete WI-020 stream source locator

Changed:

- Marked WI-020 done after implementation and verification.
- Marked WI-030 ready to implement.

Sources:

- Implementation files for WI-020.
- Verification: `go test -tags netgo,sqlite_fts5 ./...` passed.

Pages touched:

- [workitems](cue-virtual-tracks/workitems.md)

Unresolved:

- Segment streams still need FFmpeg bounded slicing in WI-030.
- OD-005 and OD-006 remain open for protocol/export path behavior.

## [2026-06-18] implementation | start WI-030 FFmpeg segment slicing

Changed:

- Marked WI-030 in progress before FFmpeg and stream request changes.

Sources:

- Verified WI-020 commit `280533cb`.

Pages touched:

- [workitems](cue-virtual-tracks/workitems.md)

Unresolved:

- Need replace internal `Request.Offset`/`TranscodeOptions.Offset` with duration-based seek/start/end handling.

## [2026-06-18] implementation | complete WI-030 FFmpeg segment slicing

Changed:

- Marked WI-030 done after implementation and verification.
- Marked WI-040 ready to implement.

Sources:

- Implementation files for WI-030.
- Verification: `go test -tags netgo,sqlite_fts5 ./...` passed.

Pages touched:

- [workitems](cue-virtual-tracks/workitems.md)

Unresolved:

- WI-040 still needs external API boundary cleanup around second-based `timeOffset` parameters and token method signatures.

## [2026-06-18] implementation | start WI-040 API boundary seek conversion

Changed:

- Marked WI-040 in progress before changing stream/token signatures.

Sources:

- Verified WI-030 commit `6b4b4294`.

Pages touched:

- [workitems](cue-virtual-tracks/workitems.md)

Unresolved:

- Convert `timeOffset` seconds at HTTP boundary and carry `time.Duration` internally.

## [2026-06-18] implementation | complete WI-040 API boundary seek conversion

Changed:

- Marked WI-040 done after implementation and verification.
- Marked WI-050 ready to implement.

Sources:

- Implementation files for WI-040.
- Verification: `go test -tags netgo,sqlite_fts5 ./...` passed.

Pages touched:

- [workitems](cue-virtual-tracks/workitems.md)

Unresolved:

- WI-050 scanner dependency substrate is next.

## [2026-06-18] implementation | start WI-050 scanner dependency substrate

Changed:

- Marked WI-050 in progress before scanner changes.

Sources:

- Verified WI-040 commit `185c9ef7`.

Pages touched:

- [workitems](cue-virtual-tracks/workitems.md)

Unresolved:

- Need add scanner representation for provider dependency files before CUE parsing/provider work.

## [2026-06-18] implementation | partial WI-050 scanner dependency substrate

Changed:

- Added scanner/provider virtual track interface types.
- Added provider dependency file classification for `.cue` sidecars.
- Added provider dependency files and provider-declared dependencies to folder hash inputs.
- Marked completed WI-050 subtasks; WI-050 remains in progress.

Sources:

- Implementation files for WI-050 dependency substrate.
- Verification: `go test -tags netgo,sqlite_fts5 ./...` passed.

Pages touched:

- [workitems](cue-virtual-tracks/workitems.md)

Unresolved:

- Provider manager, fake provider scan flow, virtual row conversion/persistence, stale marking, and source hiding remain in WI-050.

## [2026-06-18] implementation | complete WI-050 scanner dependency substrate

Changed:

- Completed WI-050 provider flow tasks.
- Added fake provider test coverage for warnings, virtual track conversion, stale key detection, dependency capture, and source hiding.
- Added repository API for marking stale provider keys.
- Marked WI-060 ready to implement.

Sources:

- Implementation files for WI-050 provider flow.
- Verification: `go test -tags netgo,sqlite_fts5 ./...` passed.

Pages touched:

- [workitems](cue-virtual-tracks/workitems.md)

Unresolved:

- WI-060 raw embedded tag input is next.

## [2026-06-18] implementation | start WI-060 embedded raw tag provider input

Changed:

- Marked WI-060 in progress before metadata raw tag changes.

Sources:

- Verified WI-050 commit `80030fe9`.

Pages touched:

- [workitems](cue-virtual-tracks/workitems.md)

Unresolved:

- Need preserve provider-declared raw tags for embedded CUE input without storing them as normal mapped tags.

## [2026-06-18] implementation | complete WI-060 embedded raw tag provider input

Changed:

- Added raw tag side-channel to metadata.
- Passed metadata, including raw tags, into scanner virtual provider discovery requests.
- Marked WI-070 ready to implement.

Sources:

- Implementation files for WI-060.
- Verification: `go test -tags netgo,sqlite_fts5 ./...` passed.

Pages touched:

- [workitems](cue-virtual-tracks/workitems.md)

Unresolved:

- WI-070 plugin capability path remains optional for initial in-tree CUE provider but is next in the current plan sequence.

## [2026-06-18] implementation | start WI-070 plugin virtual-track-provider capability

Changed:

- Marked WI-070 in progress before plugin capability changes.

Sources:

- Verified WI-060 commit `f673d993`.

Pages touched:

- [workitems](cue-virtual-tracks/workitems.md)

Unresolved:

- Need follow existing plugin capability shape and avoid generated PDK work unless repository pattern requires it.

## [2026-06-18] plan change | defer WI-070 plugin capability until after in-tree CUE provider

Changed:

- Deferred WI-070 because WI-080 explicitly allows in-tree provider first and OD-008 remains open.
- Marked WI-080 ready to implement.

Sources:

- Workitems: WI-080 depends on WI-050/WI-060; WI-070 optional if implemented as plugin first.
- Open decision OD-008 remains unresolved.

Pages touched:

- [workitems](cue-virtual-tracks/workitems.md)

Unresolved:

- WI-070 remains todo after in-tree CUE support unless OD-008 is resolved to never implement plugin capability.

## [2026-06-18] implementation | complete WI-080 in-tree CUE parser/provider

Changed:

- Added in-tree CUE provider registered with scanner phase.
- Added sidecar `.cue` text loading and embedded `cuesheet` raw tag discovery.
- Added parser/provider tests for sidecar, embedded, malformed, and missing-duration cases.
- Marked WI-090 ready to implement.

Sources:

- Implementation files for WI-080.
- Verification: `go test -tags netgo,sqlite_fts5 ./...` passed.

Pages touched:

- [workitems](cue-virtual-tracks/workitems.md)

Unresolved:

- Search/control-flow proving work remains in WI-090.
- WI-070 plugin capability remains deferred.

## [2026-06-18] implementation | complete WI-090 virtual row control-flow proof

Changed:

- Added virtual row search/bookmark assertions.
- Marked WI-090 done because virtual rows persist as normal media rows and existing media-ID flows remain covered by full suite.
- Marked WI-100 ready to implement.

Sources:

- Implementation files for WI-090.
- Verification: `go test -tags netgo,sqlite_fts5 ./...` passed.

Pages touched:

- [workitems](cue-virtual-tracks/workitems.md)

Unresolved:

- WI-100 content-serving integration is next.

## [2026-06-18] implementation | complete WI-100 content-serving integration

Changed:

- Routed raw virtual segment requests through bounded FFmpeg instead of direct source open.
- Added mpv jukebox segment start/end arguments for virtual tracks.
- Marked WI-110 ready to implement.

Sources:

- Implementation files for WI-100.
- Verification: `go test -tags netgo,sqlite_fts5 ./...` passed.

Pages touched:

- [workitems](cue-virtual-tracks/workitems.md)

Unresolved:

- WI-110 cleanup is next.

## [2026-06-18] implementation | complete WI-110 cleanup

Changed:

- Documented `MediaFile.AbsolutePath()` as a non-content helper; content-serving must use `MediaLocator`.
- Verified `stream.Request.Offset` and `ffmpeg.TranscodeOptions.Offset` are gone.
- Marked WI-120 ready to implement.

Sources:

- Implementation files for WI-110.
- Verification: `go test -tags netgo,sqlite_fts5 ./...` passed.

Pages touched:

- [workitems](cue-virtual-tracks/workitems.md)

Unresolved:

- WI-120 operator docs/release notes remain.

## [2026-06-18] implementation | complete WI-120 operator docs

Changed:

- Added CUE virtual tracks operator guide and release-note draft.
- Updated CUE overview and wiki index to current implementation status.
- Marked WI-120 done.

Sources:

- Documentation files for WI-120.
- Verification: docs grep/index check plus prior full suite.

Pages touched:

- [operator guide](cue-virtual-tracks/operator-guide.md)
- [overview](cue-virtual-tracks/overview.md)
- [workitems](cue-virtual-tracks/workitems.md)
- [wiki index](index.md)

Unresolved:

- WI-070 plugin capability remains deferred.
- OD-005 Subsonic real path and OD-006 M3U export paths remain open product decisions.

## [2026-06-18] implementation | complete WI-070 plugin virtual-track-provider capability

Changed:

- Added plugin virtual-track-provider capability, export function, schema, and generated Go/Rust PDK wrappers.
- Added scanner adapter from plugin JSON request/response to virtual track provider model.
- Added validation/warning behavior for invalid plugin virtual tracks and dependencies.
- Updated plugin capability documentation.
- Accepted OD-008 as in-tree provider first followed by plugin adapter.
- Marked WI-070 done.

Sources:

- Implementation files for WI-070.
- Verification: `go test -tags netgo,sqlite_fts5 ./cmd ./scanner ./plugins`, `(cd plugins/pdk/go && go test ./...)`, `(cd plugins/pdk/rust/nd-pdk-capabilities && cargo check)` passed; Rust generated existing warnings only.

Pages touched:

- [workitems](cue-virtual-tracks/workitems.md)
- [operator guide](cue-virtual-tracks/operator-guide.md)
- [open decisions](cue-virtual-tracks/open-decisions.md)

Unresolved:

- OD-005 Subsonic real path and OD-006 M3U export paths remain open product decisions.

## [2026-06-18] verification | local CUE fixture functional pass

Changed:

- Verified local `just up` scan against `music/sample.flac`, `music/sample.cue`, and `music/sample-embedded.flac`.
- Fixed scanner marking current virtual rows missing when they are absent from the physical filesystem.
- Fixed CUE album artist mapping so per-track `PERFORMER` does not split one CUE album into multiple album artists.
- Fixed virtual segment persistence to update media-file participant join rows, keeping album/track artists browsable after stats refresh.
- Fixed virtual track-number mapping from provider tags.
- Added [verification retrospective](cue-virtual-tracks/verification-retrospective.md) to capture issue class and future checklist.

Verification:

- Local API verification passed for scan, DB state, search, album browse, artist browse, `getSong`, stream, seek, download, playlist, bookmark, star, rating, and scrobble.
- `go test -tags netgo,sqlite_fts5 ./...` passed.

Pages touched:

- [log](log.md)
- [verification retrospective](cue-virtual-tracks/verification-retrospective.md)
- [wiki index](index.md)

Unresolved:

- OD-005 Subsonic real path and OD-006 M3U export paths remain open product decisions.

## [2026-06-18] verification | clarify remaining user-visible support gaps

Changed:

- Documented HTTP Range/browser scrub seeking as not supported for virtual tracks; request-time offsets remain supported.
- Added explicit remaining user-facing limitations to the verification retrospective.
- Updated operator guide known limitations for seek, artwork, and lyrics path behavior.

Pages touched:

- [operator guide](cue-virtual-tracks/operator-guide.md)
- [verification retrospective](cue-virtual-tracks/verification-retrospective.md)

Unresolved:

- OD-005 Subsonic real path and OD-006 M3U export paths remain open product decisions.

## [2026-06-18] planning | add follow-up workitems for user-visible gaps

Changed:

- Added WI-130 through WI-190 for seekability, external paths/playlists, parser completeness, embedded format matrix, artwork/lyrics, source-row references, and local acceptance suite.
- Added OD-010 through OD-013 for seek, duplicate policy, artwork/lyrics resolution, and source-row reference behavior.
- Updated API and verification plans with future API surfaces and acceptance evidence.
- Linked verification retrospective from top-level plan.

Pages touched:

- [workitems](cue-virtual-tracks/workitems.md)
- [open decisions](cue-virtual-tracks/open-decisions.md)
- [API plan](cue-virtual-tracks/api-plan.md)
- [verification](cue-virtual-tracks/verification.md)
- [plan entry point](../../plan.md)

Unresolved:

- WI-130 through WI-190 remain todo/blocked as listed.

## [2026-06-18] planning+implementation | accept follow-up decisions and deduplicate equivalent CUE sheets

Accepted:

- OD-010: virtual tracks should support browser/player scrub seek by materializing bounded output where feasible.
- OD-011: equivalent sidecar+embedded CUE sheets deduplicate; distinct sheets both emit.
- OD-012: virtual artwork uses album/folder and source embedded artwork; lyrics must be track-specific.
- OD-013: migrate backing-source references to emitted virtual track spans where safe; otherwise missing; no original direct-ID playback.

Implemented now:

- CUE provider deduplicates equivalent sidecar+embedded outputs by normalized CUE text checksum plus resolved source path set.
- Added tests for equivalent dedup and distinct-sheet coexistence.
- Documented embedded CUE support matrix baseline.

Deferred as separate work:

- Seekable bounded-output materialization/cache design and implementation.
- Source-reference migration service across playlists, bookmarks, shares, play queues, annotations, and scrobbles.
- Source-aware media-file artwork and track-specific lyric resolution.

## [2026-06-18] implementation | make virtual track Range seekable through cache materialization

Changed:

- Added `stream.Request.RequireSeekable`.
- Subsonic/public stream handlers set `RequireSeekable` for HTTP `Range` requests.
- Virtual segment transcodes with `RequireSeekable` drain bounded FFmpeg output into the existing transcode cache, then reopen the completed cache entry as a seekable stream for `http.ServeContent`.
- Added core stream regression covering `206 Partial Content` for a virtual segment Range request.
- Updated WI-130/API/operator/verification docs.

Remaining:

- Browser/manual UI acceptance still needs local verification against the actual web player.

## [2026-06-18] debugging | fix UI seek snapback for virtual tracks

Observed:

- The UI loaded virtual tracks through `getTranscodeStream` as an initial non-seekable audio resource.
- Setting `audio.currentTime` by dragging the slider snapped back because the media element did not have a usable seekable range.

Changed:

- Browser-facing stream endpoints now request seekable output up front, not only after a `Range` header appears.
- `getTranscodeStream`, Subsonic `stream`, and public share stream pass `RequireSeekable` for playback paths so virtual segments materialize into cache before serving to `<audio>`.
- Added e2e assertions that stream requests set `RequireSeekable`.

Verified:

- Local UI at `http://localhost:4533` with CUE fixture playback.
- `getTranscodeStream` response: `206`, `Accept-Ranges: bytes`, `Content-Range` present.
- Programmatic equivalent of slider seek while playing moved `audio.currentTime` to target and continued from there.
- Paused seek followed by resume kept the target position.

## [2026-06-18] debugging | Firefox virtual FLAC seek behavior

Observed:

- Chrome can seek cache-materialized bounded FLAC virtual tracks once the stream is served as `206` with byte ranges.
- Firefox still fails UI seek with generated/bounded FLAC even though it reports FLAC playback support.

Changed:

- Virtual segments are no longer considered direct-playable by the transcode decision path. They must go through a transcode profile because the user-facing track is a bounded segment, not the source file.
- Firefox UI browser profile keeps physical FLAC direct play available, but excludes FLAC as a transcode target. Virtual CUE FLAC therefore uses Opus when available, otherwise MP3, avoiding Firefox's generated-FLAC seek problem.

Verification:

- Added backend decider regression: virtual segment with matching FLAC direct-play profile still transcodes.
- Added UI browser-profile regressions for Firefox: FLAC remains direct-play-capable but is excluded from transcoding profiles.

## [2026-06-18] maintenance | cleanup after seek fixes

Changed:

- Deleted local rewrite backup branches after autosquash cleanup.
- Marked WI-130 done now that browser-facing seek is implemented, tested, and documented.
- Clarified Firefox behavior: avoid generated bounded FLAC for virtual tracks by excluding FLAC as a Firefox transcode target while preserving physical FLAC direct play.

Remaining work continues in WI-140, WI-150, WI-160, WI-170, WI-180, and WI-190.

## [2026-06-26] planning | add source-claim suppression workitem

Changed:

- Added WI-200 for source-claim suppression after human verification found embedded CUE parsing can still leave both physical source album and CUE album visible.
- Clarified OD-003: valid provider output claims a source and suppresses physical import in the final current track set; marking existing rows missing is lifecycle/reference behavior only.
- Updated architecture, API plan, operator guide, verification plan, and retrospective with candidate/final track-set semantics.

Sources:

- Human prompt on 2026-06-26: CUE parsing works, but FLAC source and parsed CUE produce two album entries; desired behavior is one logical item whose user-visible output is parsed CUE when valid CUE exists.
- Code inspection: `scanner/phase_1_folders.go` builds physical rows before provider discovery and currently relies on later missing marking for source hiding.

Pages touched:

- [overview](cue-virtual-tracks/overview.md)
- [architecture](cue-virtual-tracks/architecture.md)
- [API plan](cue-virtual-tracks/api-plan.md)
- [workitems](cue-virtual-tracks/workitems.md)
- [open decisions](cue-virtual-tracks/open-decisions.md)
- [verification](cue-virtual-tracks/verification.md)
- [operator guide](cue-virtual-tracks/operator-guide.md)
- [verification retrospective](cue-virtual-tracks/verification-retrospective.md)

Unresolved:

- WI-200 implementation not started.
- Source-row reference migration remains WI-180.

## [2026-06-26] implementation | complete WI-200 source-claim suppression

Changed:

- Implemented source-claim suppression in scanner phase 1 by keeping physical rows as candidates until virtual provider discovery completes.
- Added embedded, sidecar, add-CUE, remove-CUE, edit-CUE, and malformed-CUE scanner integration coverage.
- Ensured claimed sources do not create new physical rows on first CUE import, existing physical rows become missing when CUE output appears, and physical import returns when CUE output disappears.
- Updated album refresh behavior so touched albums with no media files are marked missing instead of remaining visible.
- Marked WI-200 done.

Sources:

- Implementation in `scanner/phase_1_folders.go`, `scanner/folder_entry.go`, and `scanner/phase_3_refresh_albums.go`.
- Regression coverage in `scanner/scanner_test.go` and `scanner/phase_3_refresh_albums_test.go`.

Verification:

- `go test -tags netgo,sqlite_fts5 ./scanner` passed.
- `go test -tags netgo,sqlite_fts5 ./scanner ./persistence ./server/subsonic` passed.
- `go test -tags netgo,sqlite_fts5 ./...` passed.

Pages touched:

- [overview](cue-virtual-tracks/overview.md)
- [workitems](cue-virtual-tracks/workitems.md)
- [verification retrospective](cue-virtual-tracks/verification-retrospective.md)

Remaining:

- Previously blocked/open work remains WI-140, WI-150, WI-160, WI-170, WI-180, and WI-190.

## [2026-06-26] planning | add virtual artist identity unification workitem

Changed:

- Added WI-210 for artist identity unification across physical and virtual provider-origin tracks.
- Updated overview, architecture, API plan, verification plan, and retrospective to require source-agnostic artist identity.
- Extended WI-190 acceptance-suite scope to include physical/virtual artist identity merging.

Sources:

- Human prompt on 2026-06-26 reporting duplicate artist rows in `./music/` for sidecar CUE, embedded CUE, and standalone FLAC fixtures even when artist names are textually equal.
- Screenshot `/tmp/pi-clipboard-1d521d67-35bd-46e2-8b9e-b5204b4e00df.png` showing duplicate `Fixture Album Artist` rows.
- Code inspection: physical rows use `model/metadata.mapParticipants()` and `artistID()` through the persistent-ID pipeline; virtual rows in `scanner/phase_1_folders.go` construct artist IDs ad hoc with `id.NewHash("artist", strings.ToLower(name))`.

Pages touched:

- [overview](cue-virtual-tracks/overview.md)
- [architecture](cue-virtual-tracks/architecture.md)
- [API plan](cue-virtual-tracks/api-plan.md)
- [workitems](cue-virtual-tracks/workitems.md)
- [verification](cue-virtual-tracks/verification.md)
- [operator guide](cue-virtual-tracks/operator-guide.md)
- [verification retrospective](cue-virtual-tracks/verification-retrospective.md)

Unresolved:

- WI-210 implementation not started.
- Previously blocked/open work remains WI-140, WI-150, WI-160, WI-170, WI-180, and WI-190.

