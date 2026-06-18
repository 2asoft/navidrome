# CUE virtual tracks plan

Status: draft
Last updated: 2026-06-18

This file is the entry point only. Canonical, current plan state lives in [docs/wiki](docs/wiki/index.md).

## Commandment

Plans are executable wiki state, not prose. Before using new evidence to change work order, architecture, API shape, risk posture, or stop/go criteria, update the affected wiki pages first.

No backwards-compatibility mandate applies to superseded internal repo APIs during this work. Keep the codebase current by replacing internal APIs cleanly and migrating all callers in the same coherent workitem. External protocol behavior is tracked as an explicit product decision in the wiki, not as internal compatibility debt.

## Canonical pages

- [Wiki rules](docs/wiki/README.md)
- [CUE overview / RFC](docs/wiki/cue-virtual-tracks/overview.md)
- [Evidence inventory](docs/wiki/cue-virtual-tracks/evidence.md)
- [Architecture](docs/wiki/cue-virtual-tracks/architecture.md)
- [API plan](docs/wiki/cue-virtual-tracks/api-plan.md)
- [Workitems](docs/wiki/cue-virtual-tracks/workitems.md)
- [Open decisions](docs/wiki/cue-virtual-tracks/open-decisions.md)
- [Verification](docs/wiki/cue-virtual-tracks/verification.md)
- [Verification retrospective](docs/wiki/cue-virtual-tracks/verification-retrospective.md)
