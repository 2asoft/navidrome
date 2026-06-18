# Open decisions: CUE virtual tracks

Status: draft
Last updated: 2026-06-18

Decisions here block or steer [workitems](workitems.md). Update this page before changing implementation direction.

## OD-001 - Segment storage shape

Status: open
Blocks: WI-010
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

Current recommendation: separate table.

Evidence needed: query/performance impact and migration complexity.

## OD-002 - Locator package and naming

Status: open
Blocks: WI-020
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

Current recommendation: `core/media` if accepted by repo conventions; otherwise `core/stream` with no streaming-specific types in interface names.

## OD-003 - Hide source track default

Status: open
Blocks: WI-050, WI-080, WI-120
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

Current recommendation: hide by default with provider setting to show both later if needed.

## OD-004 - Pregap policy

Status: open
Blocks: WI-080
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

Current recommendation: attach `INDEX 00` to previous track, warn for unsupported exotic indexes.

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

Status: open
Blocks: WI-010, WI-050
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

Current recommendation: mark missing, use existing GC semantics where possible.

## OD-008 - In-tree CUE provider first or plugin first

Status: open
Blocks: WI-070, WI-080 sequencing
Owner: implementation owner
Deadline: before CUE provider implementation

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

Current recommendation: in-tree provider implementing the same provider interface first; plugin adapter after interface stabilizes.

## OD-009 - Segment precision unit

Status: open
Blocks: WI-010, WI-030, WI-080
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

Current recommendation: nanoseconds plus optional CUE frame75 metadata.
