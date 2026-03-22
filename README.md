# dnd5e-engine

A headless Go engine for running D&D 5e gameplay with deterministic state transitions.

The engine is intentionally separate from `github.com/dlukt/dnd5e`:
- `dnd5e` provides SRD-backed reference data and lightweight helpers.
- `dnd5e-engine` provides canonical runtime state, ruleset orchestration, commands, and events.

Current foundation:
- Edition-aware ruleset abstraction
- 2014 SRD ruleset bootstrap
- SRD content adapter
- Canonical game and encounter state
- Deterministic command -> result -> event flow
- Initial encounter lifecycle commands

See `docs/` for the PRD, technical spec, and implementation plan.
