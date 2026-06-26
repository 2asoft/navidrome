# Open decisions: CUE virtual tracks

Status: current
Last updated: 2026-06-18

Decisions here block or steer [workitems](workitems.md). Update this page before changing implementation direction.

Accepted by user on 2026-06-18:

- OD-001: use separate `media_segment` table.
- OD-002: use `core/media.MediaLocator`.
- OD-003: provider output claims and suppresses source track by default.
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
Blocks: none; unblocks WI-050/WI-080 source visibility work and WI-200 source-claim suppression
Owner: product/maintainer decision
Deadline: before source hiding implementation

Question: when valid virtual tracks are emitted for a source file, should the backing physical track remain visible or be imported as a current track?

Options:

1. Provider output claims and suppresses the backing source by default.
   - Pros: avoids duplicate album rows/tracks in the same scan and keeps one user-visible representation.
   - Cons: users cannot play whole album as one track through normal browse.
2. Show both.
   - Pros: preserves full-file play fallback.
   - Cons: duplicates albums/search results and confuses scrobbles/playlists.
3. Provider setting.
   - Pros: flexible.
   - Cons: more config and test matrix.

Accepted decision: valid provider output claims the backing source by default. Scanner must suppress physical import for claimed source paths in the final current track set. Existing physical DB rows for claimed sources are marked missing for lifecycle/reference preservation; absent physical rows are not created.

Rationale: avoids duplicate album/search results during the same scan and keeps virtual tracks as the user-visible representation. Marking existing rows missing is only lifecycle/reference behavior, not a permission to include the physical source in derived album/artist/search state.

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

## OD-010 - HTTP Range and browser scrub seek for virtual tracks

Status: accepted
Blocks: none; unblocks WI-130
Owner: playback/streaming implementer
Deadline: before claiming interactive seek support

Question: how should virtual tracks support user-initiated scrub/seek beyond request-time `timeOffset`/`offset`?

Options:

1. Materialize bounded segment output into a seekable cache file and serve with `http.ServeContent`.
   - Pros: normal HTTP Range behavior; works with browser/player scrubbing.
   - Cons: disk/cache cost and first-request latency.
2. UI/protocol reload with offset parameter.
   - Pros: avoids byte-range complexity.
   - Cons: client-specific and less seamless; not generic HTTP Range.
3. Leave virtual tracks non-seekable for Range clients and advertise no ranges.
   - Pros: simple and honest.
   - Cons: poor user scrub experience.

Accepted decision: browser/player scrub seek should work for virtual tracks. Implement seekable HTTP Range behavior by generating/materializing bounded virtual-track output where feasible; if a specific format/client path cannot support seekable output, keep honest non-seekable headers for that path until supported.

Rationale: interactive seek is core user-visible playback behavior. Request-time offsets alone are insufficient.

## OD-011 - Sidecar vs embedded CUE precedence and deduplication

Status: accepted
Blocks: none; unblocks WI-150
Owner: scanner/CUE implementer
Deadline: before sidecar+embedded behavior is documented as final

Question: when one source has both sidecar `.cue` and embedded `CUESHEET`, should Navidrome emit both, prefer one, or deduplicate equivalent outputs?

Options:

1. Sidecar takes precedence over embedded.
   - Pros: user-editable files override embedded metadata.
   - Cons: embedded-only fixes hidden when stale sidecar exists.
2. Embedded takes precedence over sidecar.
   - Pros: source file is self-contained.
   - Cons: sidecar edits ignored.
3. Emit both.
   - Pros: transparent current behavior.
   - Cons: duplicate albums/tracks are surprising.
4. Deduplicate equivalent sheets and warn on conflicts.
   - Pros: avoids duplicates while surfacing ambiguity.
   - Cons: requires equivalence/conflict logic.

Accepted decision: deduplicate equivalent sidecar and embedded CUE sheets by a simple normalized checksum/equivalent mechanism. If sheets differ, emit both outputs even if that creates duplicate-looking tracks.

Rationale: duplicate identical sheets are noise, but distinct sidecar and embedded sheets can intentionally represent different human-authored views of the same source.

## OD-012 - Artwork and lyrics resolution for virtual tracks

Status: accepted
Blocks: none; unblocks WI-170
Owner: artwork/lyrics implementer
Deadline: before claiming artwork/lyrics parity for virtual tracks

Question: should virtual tracks resolve artwork and lyrics from virtual paths, source paths, album folders, CUE metadata, plugins, or a combination?

Options:

1. Album/folder fallback only; no media-file/source-specific virtual behavior.
   - Pros: simple and mostly works for album art.
   - Cons: embedded source art and source-adjacent lyrics may be missed.
2. Resolve source-file embedded artwork/lyrics through `MediaLocator`.
   - Pros: matches backing audio file metadata.
   - Cons: may show source-wide art/lyrics for each virtual track.
3. Provider-supplied per-virtual-track artwork/lyrics metadata.
   - Pros: precise and extensible.
   - Cons: new provider/API surface.
4. Hybrid: album fallback plus source embedded metadata, external sidecars only by explicit accepted rule.
   - Pros: pragmatic.
   - Cons: more behavior to document.

Accepted decision: support both album/folder artwork and source embedded artwork for virtual tracks, with a clear fixed precedence and brief code comment at the precedence point. Support both normal lyrics paths and source-aware lyrics only when lyrics can be resolved for the specific virtual track; do not apply whole-source lyrics to every virtual track.

Rationale: artwork is often source-wide and safe to inherit; lyrics must remain track-specific.

## OD-013 - Existing source-row references after source hiding

Status: accepted
Blocks: none; unblocks WI-180
Owner: product/scanner implementer
Deadline: before source hiding is considered complete UX

Question: what should happen to user references that point to a physical source row later hidden because CUE virtual tracks are emitted?

Options:

1. Leave source row references missing.
   - Pros: simple and preserves historical identity.
   - Cons: bookmarks/playlists/shares can appear broken.
2. Keep hidden source playable through direct references but omit from browse/search.
   - Pros: old references keep working.
   - Cons: missing flag no longer means unavailable; more policy complexity.
3. Migrate source references to first virtual track or all virtual tracks.
   - Pros: references remain user-visible.
   - Cons: ambiguous and potentially wrong.
4. Notify/user-action migration.
   - Pros: avoids silent choices.
   - Cons: requires UI/product work.

Accepted decision: migrate existing references to virtual tracks where possible by replacing one backing-source reference with all virtual tracks emitted for that source at the same list position/order. If a reference type cannot be migrated safely, let it become missing. Do not keep hidden source rows playable by original direct ID.

Rationale: after CUE virtualization the original source track no longer exists as a user-facing track; direct playback by old source ID is misleading.
