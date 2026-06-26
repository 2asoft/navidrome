# Operator guide: CUE virtual tracks

Status: current for in-tree implementation

## What is enabled

Navidrome now has a generic virtual media segment substrate and an in-tree CUE provider. A CUE track is persisted as a normal `media_file` row with segment metadata in `media_segment`.

Supported inputs:

- Sidecar `.cue` files found during library scan.
- Embedded `CUESHEET`/`cuesheet` raw audio tags.

Supported playback paths:

- Subsonic stream and download.
- Public share stream.
- Archive/download zip path through the shared streamer.
- Jukebox/mpv with `--start`/`--end` segment arguments.

## Scanner behavior

Sidecar `.cue` files are provider dependency files. They are not imported as audio files. Their size and modification time are included in the folder hash, so editing a `.cue` file triggers a rescan of that folder.

Embedded CUE text is kept in a raw metadata side-channel for providers. It is not stored in normal mapped `MediaFile.Tags` unless a normal mapping explicitly exists.

Malformed CUE sheets produce scanner warnings and are skipped. They must not panic or abort a full scan.

## Source claiming and physical-track suppression

When a CUE provider emits one or more valid virtual tracks for a source audio file, the source is claimed by provider output. The backing physical source file remains the audio byte source for `MediaLocator`, but it is not imported as a current user-visible track in that scan.

Operational effect:

- Users see virtual CUE tracks by default, not the long backing album file.
- The physical source must not create a second album/search result alongside the CUE album.
- If a physical source row already exists in the DB, it may be marked missing to preserve lifecycle/reference semantics.
- If no physical source row exists, scanner should not create one for a claimed source.
- Existing references to the backing source row may behave as missing until source-reference migration is implemented.
- If no valid embedded or sidecar CUE output exists, the audio file imports as a normal physical track and scanner warnings explain malformed/unsupported CUE input where applicable.

## Embedded CUE support matrix

Fixture-verified:

- FLAC Vorbis-comment `CUESHEET` / `cuesheet`.

Unverified until format-specific fixtures exist:

- MP4 freeform tags.
- ID3 TXXX frames.
- ASF attributes.
- APEv2 tags.
- Ogg/Opus Vorbis comments.
- WAV/AIFF ID3 chunks.

Unverified formats should behave as "no CUE provider input found", not as scanner failure. Add a real extractor fixture before claiming support for any additional embedded CUE container/tag mechanism.

## CUE parsing notes

The in-tree parser supports:

- `FILE` entries.
- `TRACK` entries.
- `TITLE`, `PERFORMER`, `ISRC`.
- `REM GENRE`, `REM DATE`.
- `INDEX 00`/`INDEX 01` frame-75 times.

If the same source file has both sidecar and embedded CUE text, equivalent sheets are deduplicated by normalized CUE text plus resolved source path set. Distinct sheets are both emitted; this lets a user keep the embedded sheet while adding a custom sidecar sheet intentionally.

Track starts use `INDEX 01`. Pregap (`INDEX 00`) remains assigned to the previous track by ending the previous track at the next `INDEX 01`.

The final track in a file needs source audio duration from metadata. If duration is unavailable, the provider warns and skips the track because bounded playback requires explicit end time.

## Known limitations

- Plugin virtual-track-provider capability is available for external providers; the in-tree CUE provider remains the default first provider.
- CUE parser is intentionally small and may not cover every nonstandard CUE extension.
- HTTP Range/browser scrub seeking is supported for virtual tracks when the transcode cache can materialize the bounded segment output. Browser-facing stream endpoints request seekable output before the initial `<audio>` load, then return `206 Partial Content` with `Accept-Ranges: bytes`. Firefox does not reliably seek generated bounded FLAC streams, so the UI avoids FLAC as a Firefox transcode target and uses Opus/MP3 for virtual FLAC tracks. Request-time Subsonic/native offsets still work by starting bounded FFmpeg at `segmentStart + offset`. If cache is disabled or materialization cannot complete, the response remains honestly non-seekable.
- Perfect gapless playback is not guaranteed for every client. Segment start/end data is stored so playback can improve without DB redesign.
- External path behavior for Subsonic real path and M3U export remains an open product decision.
- External lyrics and media-file embedded artwork for virtual tracks may not resolve exactly like physical files yet. Accepted future behavior is source embedded artwork plus album/folder artwork, and lyrics only when they can be resolved for the specific virtual track.
- Existing references to hidden source rows are not migrated yet. Accepted future behavior is to replace a source-row reference with all virtual tracks emitted for that source where safe; otherwise the reference becomes missing.
- Artist identity is shared between physical file metadata and provider-origin CUE metadata. Same normalized artist names resolve to one artist row across physical files, sidecar CUE, embedded CUE, and future provider origins. If one occurrence has sort/MBID metadata and another does not, non-empty artist metadata is preserved when participant metadata is merged.

## Troubleshooting

If CUE tracks do not appear:

1. Confirm `.cue` file is inside the scanned library and not ignored by `.ndignore`.
2. Confirm source audio file path in `FILE` is relative to the CUE file folder and does not escape the library.
3. Run a rescan of the containing folder or full library.
4. Check scanner warnings for malformed CUE, missing source, or missing source duration.
5. For embedded CUE, confirm the tag is named `CUESHEET`/`cuesheet` and the audio file metadata extractor returns it as a raw tag.

## Release-note draft

Added CUE virtual tracks backed by a generic media segment model. Navidrome can discover sidecar `.cue` files and embedded `CUESHEET` tags, persist each CUE track as a normal searchable/playable song, and stream only the selected source-file segment through existing stream/download/share/archive paths.
