# Product Requirements Document

## Title
D&D 5e Engine for Go

## Summary
`dnd5e-engine` is a reusable, headless Go package for running D&D 5e gameplay as authoritative domain logic. It is intended for developers building games, simulators, and backend services that need structured game state, deterministic rules resolution, and clean extension points.

The package depends on `github.com/dlukt/dnd5e` for SRD-backed content. The engine does not bundle raw SRD JSON or infrastructure concerns such as HTTP, persistence, or UI.

## Problem
The existing Go data package already exposes SRD data and small mechanics helpers, but it does not provide the runtime model needed to build a full game backend:
- no canonical game state
- no authoritative action validation or resolution pipeline
- no encounter lifecycle model
- no event log or replay-oriented flow
- no consistent seams for homebrew, overrides, or custom content

Developers currently have to invent these pieces per project, which creates duplication and inconsistent behavior.

## Users
Primary users:
- Go developers building backend services for D&D 5e games
- Go developers building local simulations or automation tools
- OSS contributors extending rulesets and gameplay features

Secondary users:
- service developers who need deterministic validation and replayable outcomes
- tool builders who want a consistent domain model without adopting a full framework

## Product Goals
- Provide a reusable, headless gameplay core with explicit state transitions.
- Make rules resolution deterministic, testable, and replay-friendly.
- Support authoritative gameplay by default, with explicit override paths.
- Remain transport-agnostic and persistence-agnostic.
- Support SRD-backed content first, with extension hooks for homebrew and house rules.
- Keep the engine edition-aware, with 2014-first coverage and 2024-ready architecture.

## Non-Goals
- Building a web framework, HTTP API, or service scaffold.
- Bundling persistence implementations or storage schemas as core engine requirements.
- Providing UI, maps, networking, matchmaking, or campaign management.
- Shipping full 2024 parity in the first milestone.
- Bundling non-SRD official content.

## Product Principles
- Correctness and extensibility take priority over convenience shortcuts.
- Rules legality is enforced by default.
- Override actions must be explicit and auditable.
- Game state must be serializable and suitable for replay.
- Core behavior must not depend on wall-clock time or hidden randomness.

## V1 Scope
The first serious release targets the gameplay core needed for backend-authoritative play.

Included in v1:
- actor and character state
- resources, hit points, and derived combat stats
- encounter state, initiative, round and turn order
- actions, validations, and deterministic results
- attacks, checks, saves, damage, and healing
- conditions and ongoing effects
- spells and spellcasting lifecycle
- rests and resource recovery
- monster and SRD-backed actor participation
- homebrew hooks and explicit override commands

Deferred beyond v1:
- broad campaign systems such as travel, downtime, economy, and social subsystems
- 2024 parity
- infrastructure adapters beyond minimal examples

## Success Criteria
The engine is successful when it can:
- run complete encounter flows with deterministic state transitions
- expose stable domain APIs for integrators
- replay a command log with the same seed and produce the same outcomes
- allow controlled homebrew extensions without forking the core
- keep the core package independent from transport and storage concerns

## Acceptance Scenarios
- A backend creates actors, starts an encounter, advances turns, and records events.
- A combat flow resolves legal actions and rejects illegal ones.
- A seeded test replays the same encounter and gets identical state and events.
- An integrator injects SRD content from `github.com/dlukt/dnd5e` without custom glue code.
- A DM or service admin applies an explicit override and the engine records it as a first-class event.

## Release Posture
The near-term target is a production-minded alpha:
- coherent architecture
- stable terminology
- real automated tests
- usable core for early adopters
- phased feature growth before a stable 1.0
