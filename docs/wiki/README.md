# Engineering wiki rules

Status: current
Last updated: 2026-06-18

This directory is the maintained engineering wiki for this repo.

## Commandment

Plans are executable wiki state, not prose. Keep them current before acting on new evidence or changing implementation direction.

Mandatory rules:

- Update affected wiki pages before using a discovery to change work order, architecture, API shape, or risk posture.
- Keep one canonical page for each concept. Link to canonical pages instead of copying content.
- Keep workitem status current in the relevant workitems page.
- Keep API changes current in the relevant API plan page.
- No backwards-compatibility mandate for superseded internal APIs. Replace current repo APIs cleanly and migrate all callers in the same coherent workitem.
- External protocol behavior is tracked as explicit product decision, not as internal compatibility debt.
- Add a [log](log.md) entry whenever pages are added, split, deleted, or materially changed.
- Update [index](index.md) whenever pages are added, renamed, deleted, or repurposed.

## Layout

- [index.md](index.md): content map and status.
- [log.md](log.md): append-only maintenance trail.
- `cue-virtual-tracks/`: CUE support via generic virtual media segment architecture.

## Status values

- `current`: usable source of truth.
- `draft`: likely correct but needs review or validation.
- `blocked`: cannot proceed without decision or dependency.
- `stale`: known stale; do not use for planning until updated.
- `superseded`: preserved for history; linked replacement exists.
