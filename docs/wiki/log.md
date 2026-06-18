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
