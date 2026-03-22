# Implementation Plan

## Summary
The work is split into milestones that keep the engine usable at each step. Milestone 0 establishes the product and technical contracts. Milestone 1 creates the reusable runtime foundation. Later milestones build combat, spellcasting, and extensibility on top.

## Milestone 0: Product And Technical Docs
Exit criteria:
- PRD written and aligned with the product boundary
- technical spec written with core interfaces and invariants
- implementation plan written with tasks and milestone exits

Tasks:
- write `docs/prd.md`
- write `docs/spec.md`
- write `docs/implementation-plan.md`

## Milestone 1: Engine Foundation
Exit criteria:
- Go module builds and tests pass
- ruleset abstraction exists
- SRD content adapter exists
- canonical game and encounter state exists
- deterministic command and event flow exists
- basic encounter lifecycle tests pass

Tasks:
- initialize module and package docs
- add `ContentProvider` and SRD adapter
- add `Ruleset` and `Engine`
- add `GameState`, `ActorState`, and `EncounterState`
- add initial commands and events
- add deterministic tests and fixtures

## Milestone 2: Character Lifecycle
Exit criteria:
- character-centric state can express resources and derived stats
- equipment and rest state transitions are represented cleanly
- public APIs remain ruleset-aware and deterministic

Tasks:
- add character resource models
- add derived combat and spellcasting stats
- add equipment application and validation
- add rest and recovery commands
- expand actor validation rules

## Milestone 3: Encounter And Combat
Exit criteria:
- encounters can resolve legal turn flow
- attacks, saves, checks, damage, and healing are modeled as commands and events
- conditions and death-related flows are supported

Tasks:
- add combat action commands
- add target validation
- add damage and healing resolution
- add conditions and duration handling
- add death save and recovery flows

## Milestone 4: Spellcasting And Effects
Exit criteria:
- spellcasting has a coherent command model
- concentration and ongoing effects are deterministic
- spell outcomes can be replayed and audited

Tasks:
- add spellcasting commands
- add spell slot and usage tracking
- add save and attack resolution for spells
- add concentration lifecycle
- add ongoing effect processing

## Milestone 5: Extensibility And Hardening
Exit criteria:
- extension seams are documented and tested
- override paths are explicit and auditable
- public APIs are stable enough for an alpha release

Tasks:
- add homebrew registration flow
- broaden override commands and audit events
- add replay and snapshot helpers
- add examples and integration notes
- add benchmarks and API review

## Cross-Cutting Tasks
- keep state serializable
- keep randomness injectable
- keep ruleset boundaries explicit
- prevent transport or storage concerns from leaking into the core
- add tests with scenario-level assertions instead of only unit-level helpers
