# Proposal: CUE virtual tracks via generic media segments

- Proposal Name: cue-virtual-tracks
- Start Date: 2026-06-18
- Status: Current implementation includes source-claim suppression and virtual/physical artist identity unification; remaining work tracked in active workitems
- Owners: agent-maintained plan; implementation owner TBD
- Reviewers: Navidrome maintainers, scanner/storage maintainers, streaming/transcoding maintainers, plugin-system maintainers
- Related Work: [evidence](evidence.md), [architecture](architecture.md), [API plan](api-plan.md), [workitems](workitems.md), [open decisions](open-decisions.md), [verification](verification.md), [operator guide](operator-guide.md)

## Summary

Adopt a generic virtual media segment substrate so optional providers can create searchable/playable Navidrome tracks from portions of physical audio files; CUE support becomes the first provider, handling embedded and sidecar `.cue` without hard-coding CUE logic into all scanner/playback flows.

## Problem and motivation

Users with archival collections often store one physical album file plus a CUE sheet. Current Navidrome imports one physical audio file as one `model.MediaFile`, so those users cannot search, queue, playlist, scrobble, bookmark, or stream individual tracks described by CUE.

Evidence summary:

- Current scanner maps one metadata result to one `MediaFile`; see [evidence - scanner](evidence.md#scanner-and-metadata).
- `.cue` files are not scanner inputs or folder hash dependencies; see [evidence - sidecar CUE](evidence.md#sidecar-cue-gaps).
- Stream/download/archive/jukebox paths assume `MediaFile.AbsolutePath()` points at directly playable content; see [evidence - playback](evidence.md#playback-and-streaming).
- GitHub prior work (#2201) showed direct CUE patching causes cross-cutting issues: FLAC/transcoding behavior, missing end offsets, CUE parser robustness, and scanner/DB refactor conflicts; see [evidence - GitHub](evidence.md#github-sources).

## Goals and non-goals

Goals:

- Persist each virtual CUE track as a normal `media_file` row so search, smart playlists, album pages, play queues, playlists, bookmarks, annotations, scrobbles, shares, and APIs use existing track identity flows.
- Add a generic source/segment model that can represent CUE and future virtual media sources.
- Add a scanner provider interface that can emit virtual tracks and dependency metadata.
- Add a stream-source resolver used by all content-serving paths.
- Support embedded `CUESHEET` tags and sidecar `.cue` files.
- Store explicit segment start and end offsets.
- Fail malformed CUE inputs as scanner warnings, never panics or full scan aborts.
- Keep wiki plan and workitem state current before execution strategy changes.

Non-goals:

- Do not implement a plugin-only stream endpoint that bypasses Navidrome DB/search/control flows.
- Do not require pre-splitting source files on disk.
- Do not preserve superseded internal Go APIs for compatibility; all repo callers must migrate with each API change.
- Do not solve arbitrary external metadata formats beyond the provider substrate needed for virtual tracks.
- Do not guarantee perfect gapless playback for all clients in the first usable slice; store the data needed to improve it.

## Guide-level explanation

A physical file and a track row become separate concepts.

- A physical track row still represents one audio file.
- A virtual segment track row represents one playable interval inside a source audio file.
- The source resolver answers: which file should be opened, where should playback start, where should it stop, and whether direct raw streaming is allowed.
- Scanner providers describe virtual tracks; core owns persistence, IDs, search indexing, playback, and access control.

Normal physical files continue to appear as normal songs. When a provider discovers a CUE sheet for `Album.flac`, it emits rows like:

- `Album.flac#cue:01` -> source `Album.flac`, start `00:00:00.000`, end `00:04:12.400`
- `Album.flac#cue:02` -> source `Album.flac`, start `00:04:12.400`, end `00:08:09.200`

Users then see tracks, not implementation details. When valid provider output exists, the backing source file is claimed as content input and must not also appear as a current physical track or duplicate album. Subsonic clients receive normal child/song IDs. Search returns normal songs. Playlist entries store normal `media_file_id` values.

## Reference-level explanation

Canonical technical design is in [architecture](architecture.md). Canonical API inventory is in [API plan](api-plan.md). Canonical implementation sequence is in [workitems](workitems.md).

Design invariants:

- Track identity is stable across metadata-only edits.
- Track content location is resolved, not inferred from `MediaFile.Path` by callers.
- Segment end is stored explicitly.
- Provider output is descriptive metadata only; core streams audio bytes.
- Scanner dependency state includes sidecar source files and backing audio files.
- Valid provider output claims backing source files and suppresses physical import before album/artist/search derivation.
- Virtual rows and physical rows that name the same artist must resolve to the same artist identity; provider origin must not create duplicate artist rows.
- Invalid provider input degrades to warnings and skipped virtual rows; if no valid output exists, physical import remains the fallback.

## Implementation and rollout plan

Use the staged workitems in [workitems](workitems.md):

1. Accept RFC/ADR and open decisions required for implementation.
2. Add data model and repositories.
3. Add stream-source resolver and route all content open paths through it.
4. Add ffmpeg segment boundaries.
5. Add scanner provider/dependency substrate.
6. Add plugin capability and CUE provider.
7. Add integration tests across scanner, search, playback, and control flows.
8. Remove obsolete internal APIs after all callers migrate.

Stop/go gates and verification commands are in [verification](verification.md).

## Compatibility, migration, and operations

Internal Go API compatibility is explicitly not preserved. Replace APIs and migrate callers in coherent workitems.

External protocols require product decisions:

- Subsonic IDs should remain normal song IDs for virtual tracks.
- Subsonic `path` behavior for real-path reporting must be decided in [open decisions](open-decisions.md#od-005-subsonic-real-path-for-virtual-tracks).
- Downloads and archives must output segment audio, not the whole backing file, unless a product decision says otherwise.

Database migration is required to add media kind/segment tables or columns. Downgrade behavior is not a goal unless maintainers require it.

## Drawbacks and risks

- Adds core abstraction complexity even before CUE provider exists.
- Touches high-risk paths: scanner, DB migrations, ffmpeg, streaming, downloads, archive, jukebox.
- Gapless/sample-accurate slicing may remain imperfect depending on codec and ffmpeg behavior.
- Provider/plugin API may become too specific to CUE if not constrained by generic segment concepts.
- Hiding backing physical files can surprise users who expect full-album files to remain visible.

## Rationale and alternatives

Chosen design: generic virtual media substrate plus CUE provider.

Alternatives are tracked in [architecture - alternatives](architecture.md#alternatives).

Rejected for now:

- Direct core CUE patch: faster but makes CUE-specific complexity permanent core behavior.
- Pre-split files on disk: works today but violates user goal to keep archival files intact.
- Plugin-only endpoint: cannot integrate with search/playlists/scrobbles/Subsonic browsing.

## Prior art and precedents

- PR #2201 demonstrates core fields and ffmpeg slicing are insufficient without source/end/dependency design.
- Maintainer comments in #497 state proper support should slice on demand and clients should not need to know.
- Maintainer comments in #5106 state playlist-provider style plugins cannot create virtual music unless rows exist in Navidrome DB.

See [evidence](evidence.md#github-sources).

## Verification and success criteria

Success requires passing workitem tests in [verification](verification.md), including:

- scanner emits virtual tracks for embedded and sidecar CUE
- valid CUE output suppresses the backing physical source as a current visible track/album
- CUE edits trigger rescan
- CUE removal removes or marks virtual tracks according to decision and restores physical import
- search and smart playlists find virtual tracks
- artist browse merges physical and virtual rows by the same normalized artist identity
- stream/download/archive serve segment audio
- playlists/queues/bookmarks/scrobbles use stable virtual IDs
- malformed CUE warns without panic

## Unresolved questions

Accepted decisions needed for the first implementation slice are recorded in [open decisions](open-decisions.md): separate segment table, `core/media.MediaLocator`, provider output claims/suppresses source tracks by default, previous-track pregap assignment, mark-missing lifecycle, nanosecond plus frame75 precision, and no internal API compatibility shims.

Remaining open decisions do not block the implemented substrate. Do not implement external path export behavior blocked by unresolved decisions unless the workitem explicitly states safe assumptions.

## Future possibilities

- Chapter support for podcasts/audiobooks.
- DJ mix tracklists.
- Archive/container media providers.
- External metadata providers that create virtual tracks from non-CUE manifests.
