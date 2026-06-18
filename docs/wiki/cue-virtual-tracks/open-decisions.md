# Open decisions: CUE virtual tracks

Status: current
Last updated: 2026-06-18

Decisions here block or steer [workitems](workitems.md). Update this page before changing implementation direction.

Accepted by user on 2026-06-18:

- OD-001: use separate `media_segment` table.
- OD-002: use `core/media.MediaLocator`.
- OD-003: hide source track by default.
- OD-004: attach `INDEX 00` pregap to previous track.
- OD-007: mark virtual rows missing first, then use GC semantics where possible.
- OD-009: store nanoseconds plus optional CUE 75fps frame fields.
- Internal Go APIs do not keep backwards-compatibility shims; migrate all callers in coherent workitems.

## OD-001 - Segment storage shape

Status: accepted
Blocks: none; unblocks WI-010
Owner: architecture/DB implementer
Deadline: before WI-010 implementation

Question: should segment data live in a separate `media_segment` table or be flattened into `media_file` columns?

Options:

1. Separate table keyed by `media_file_id`.
   - Pros: keeps physical rows smaller and separates optional segment fields.
   - Cons: requires joins/locator repository lookup.
2. Flatten into `media_file`.
   - Pros: fewer joins.
   - Cons: many nullable/zero fields on all rows; CUE/provider concerns leak into main model.

Accepted decision: separate table keyed by `media_file_id`.

Rationale: keeps optional segment data out of every physical row and prevents CUE/provider concerns from leaking into the main media table.

## OD-002 - Locator package and naming

Status: accepted
Blocks: none; unblocks WI-020
Owner: streaming implementer
Deadline: before WI-020 implementation

Question: should locator live in `core/stream`, `core/media`, or another package?

Options:

1. `core/stream.MediaLocator`
   - Pros: near main consumer.
   - Cons: archive/jukebox/native inspect are not streaming-only.
2. `core/media.MediaLocator`
   - Pros: describes content location generally.
   - Cons: new package boundary.

Accepted decision: `core/media.MediaLocator`.

Rationale: locating playable content is used by streaming, archive, jukebox, and native inspect paths; it is not streaming-only.

## OD-003 - Hide source track default

Status: accepted
Blocks: none; unblocks WI-050/WI-080 source visibility work
Owner: product/maintainer decision
Deadline: before source hiding implementation

Question: when valid virtual tracks are emitted for a source file, should the backing physical track remain visible?

Options:

1. Hide backing source by default.
   - Pros: avoids duplicate album rows/tracks.
   - Cons: users cannot play whole album as one track through normal browse.
2. Show both.
   - Pros: preserves full-file play fallback.
   - Cons: duplicates albums/search results and confuses scrobbles/playlists.
3. Provider setting.
   - Pros: flexible.
   - Cons: more config and test matrix.

Accepted decision: hide backing source by default when valid virtual tracks are emitted.

Rationale: avoids duplicate album/search results and keeps virtual tracks as the user-visible representation.

## OD-004 - Pregap policy

Status: accepted
Blocks: none; unblocks WI-080 pregap fixture expectations
Owner: CUE provider implementer
Deadline: before CUE fixture tests finalized

Question: how should `INDEX 00` pregap be assigned?

Options:

1. Attach pregap to previous track.
   - Pros: common player/software behavior.
   - Cons: first-track pregap or unusual index structures need careful handling.
2. Attach pregap to following track.
   - Pros: simpler if treating all indexes in track scope.
   - Cons: may differ from user expectations.
3. Configurable.
   - Pros: covers edge cases.
   - Cons: more complexity.

Accepted decision: attach `INDEX 00` pregap to previous track; warn for unsupported exotic indexes.

Rationale: matches common player/software behavior and keeps adjacent segment boundaries consistent.

## OD-005 - Subsonic real path for virtual tracks

Status: open
Blocks: WI-090, WI-120
Owner: API/product decision
Deadline: before Subsonic response tests for virtual tracks

Question: what should `child.path` contain for virtual tracks when player has `ReportRealPath`?

Options:

1. Synthetic virtual path.
   - Pros: does not leak misleading source path.
   - Cons: not a real filesystem path.
2. Source physical path.
   - Pros: real file path.
   - Cons: client may think full source equals track.
3. Empty or fake path regardless of `ReportRealPath`.
   - Pros: avoids misinformation.
   - Cons: changes real-path behavior for this item type.

Current recommendation: synthetic virtual path or fake path; do not report source path as if it were the track.

## OD-006 - M3U export paths for virtual tracks

Status: open
Blocks: WI-020, WI-090
Owner: playlist/export implementer
Deadline: before modifying `MediaFiles.ToM3U8`

Question: how should M3U exports represent virtual tracks?

Options:

1. Navidrome stream URLs.
   - Pros: playable through Navidrome with correct segment.
   - Cons: requires auth/token context.
2. Synthetic paths.
   - Pros: stable internal representation.
   - Cons: external players cannot open them.
3. Source physical paths.
   - Pros: external players can open file.
   - Cons: loses segment semantics.

Current recommendation: stream URLs when context supports it; otherwise synthetic path with clear limitation.

## OD-007 - Virtual row deletion vs missing marking

Status: accepted
Blocks: none; unblocks WI-010/WI-050 stale virtual row handling
Owner: scanner/data model implementer
Deadline: before stale provider output handling

Question: when provider output disappears, should virtual rows be deleted or marked missing?

Options:

1. Mark missing.
   - Pros: preserves annotations/playlists/scrobbles if CUE returns.
   - Cons: stale rows may clutter DB.
2. Delete.
   - Pros: simpler visible state.
   - Cons: loses row ID and references.
3. Mark missing during scan, garbage collect later.
   - Pros: aligns with existing missing-file behavior.
   - Cons: more lifecycle complexity.

Accepted decision: mark virtual rows missing first; use existing GC semantics where possible.

Rationale: preserves playlist, annotation, bookmark, and scrobble references if provider output returns.

## OD-008 - In-tree CUE provider first or plugin first

Status: accepted
Blocks: none; resolved WI-070/WI-080 sequencing
Owner: implementation owner
Deadline: resolved during implementation

Question: should CUE provider be implemented in-tree against provider interface first, or as WASM plugin first?

Options:

1. In-tree provider first.
   - Pros: easier debugging, parser tests, and scanner integration.
   - Cons: CUE code enters core repo, even if isolated.
2. Plugin first.
   - Pros: validates plugin architecture immediately.
   - Cons: harder initial debugging and generated PDK/API churn.
3. Both: in-tree reference provider, later externalize.
   - Pros: fastest validation plus plugin path.
   - Cons: duplicate packaging concern.

Accepted decision: both, sequenced as in-tree provider first and plugin adapter after interface stabilization.

Rationale: in-tree CUE provider enabled parser/scanner validation quickly; plugin virtual-track-provider capability was added after the substrate stabilized, preserving external provider extensibility without blocking first usable CUE support.

## OD-009 - Segment precision unit

Status: accepted
Blocks: none; unblocks WI-010/WI-030/WI-080 segment precision choices
Owner: streaming/CUE implementer
Deadline: before schema migration

Question: what precision should segment boundaries store?

Options:

1. Nanoseconds plus optional CUE 75-fps frame fields.
   - Pros: Go-native duration and preserves CUE origin metadata.
   - Cons: ffmpeg/sample precision still codec-dependent.
2. Milliseconds only.
   - Pros: simpler.
   - Cons: repeats PR #2201 precision concern.
3. Sample/frame numbers only.
   - Pros: precise for decoded PCM when known.
   - Cons: format-dependent and expensive to calculate.

Accepted decision: nanoseconds plus optional CUE frame75 metadata.

Rationale: gives Go-native durations while retaining CUE source precision metadata for future gapless/sample-accuracy improvements.
