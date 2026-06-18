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

## Source hiding

When a CUE provider emits virtual tracks for a source audio file, the backing physical source track is hidden by marking the physical row missing. The source file is still used by `MediaLocator` for virtual playback.

Operational effect:

- Users see virtual CUE tracks by default, not the long backing album file.
- Existing references to the backing source row may behave as missing.

## CUE parsing notes

The in-tree parser supports:

- `FILE` entries.
- `TRACK` entries.
- `TITLE`, `PERFORMER`, `ISRC`.
- `REM GENRE`, `REM DATE`.
- `INDEX 00`/`INDEX 01` frame-75 times.

Track starts use `INDEX 01`. Pregap (`INDEX 00`) remains assigned to the previous track by ending the previous track at the next `INDEX 01`.

The final track in a file needs source audio duration from metadata. If duration is unavailable, the provider warns and skips the track because bounded playback requires explicit end time.

## Known limitations

- Plugin virtual-track-provider capability is available for external providers; the in-tree CUE provider remains the default first provider.
- CUE parser is intentionally small and may not cover every nonstandard CUE extension.
- Perfect gapless playback is not guaranteed for every client. Segment start/end data is stored so playback can improve without DB redesign.
- External path behavior for Subsonic real path and M3U export remains an open product decision.

## Troubleshooting

If CUE tracks do not appear:

1. Confirm `.cue` file is inside the scanned library and not ignored by `.ndignore`.
2. Confirm source audio file path in `FILE` is relative to the CUE file folder and does not escape the library.
3. Run a rescan of the containing folder or full library.
4. Check scanner warnings for malformed CUE, missing source, or missing source duration.
5. For embedded CUE, confirm the tag is named `CUESHEET`/`cuesheet` and the audio file metadata extractor returns it as a raw tag.

## Release-note draft

Added CUE virtual tracks backed by a generic media segment model. Navidrome can discover sidecar `.cue` files and embedded `CUESHEET` tags, persist each CUE track as a normal searchable/playable song, and stream only the selected source-file segment through existing stream/download/share/archive paths.
