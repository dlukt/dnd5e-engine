# Technical Specification

## Summary
The engine is a stateful, deterministic domain library. Callers submit typed commands against a canonical `GameState`. A `Ruleset` validates and resolves each command into a new state and an ordered event list.

The package is separate from `github.com/dlukt/dnd5e`, which remains the content source for SRD-backed data.

## Boundaries
Inside the engine:
- canonical game state
- encounter state and turn order
- command validation
- deterministic resolution
- domain events
- ruleset abstraction
- content adapter abstraction
- extension and override seams

Outside the engine:
- HTTP, gRPC, and transport concerns
- persistence implementations
- authentication and authorization
- UI and presentation
- campaign and product-specific orchestration

## Primary Interfaces
### Content Provider
The engine depends on a `ContentProvider` instead of direct JSON loading.

Responsibilities:
- expose the active SRD version
- provide typed access to classes, monsters, and spells
- allow future alternate content backends

Initial implementation:
- `SRDContentProvider` wrapping `*dnd5e.SRD`

### Ruleset
A `Ruleset` owns version-specific validation and resolution.

Responsibilities:
- declare its identifier and SRD version
- validate state compatibility
- apply commands and return a `Result`

Initial implementation:
- `Ruleset2014`

### Engine
The `Engine` is a thin coordinator around a `Ruleset` and deterministic dependencies.

Responsibilities:
- hold the selected ruleset
- hold injected content and randomness
- apply commands without hidden side effects

### Command Model
Commands are typed intents submitted by callers.

Initial commands:
- `RegisterActorCommand`
- `StartEncounterCommand`
- `AdvanceTurnCommand`
- `OverrideHitPointsCommand`

The command set is intentionally small in the foundation phase. Later milestones will add action, spell, effect, and recovery commands.

### Event Model
Each successful command emits ordered domain events. Events are append-only descriptions of what changed.

Initial events:
- actor registered
- encounter started
- turn advanced
- hit points overridden

## State Model
### GameState
Top-level state contains:
- SRD version
- ruleset identifier
- actor registry
- encounter state

### ActorState
Actor state is intentionally generic so it can represent player characters, monsters, and NPCs.

Foundation fields:
- identifier
- name
- kind
- hit points
- initiative modifier
- conditions
- free-form metadata

### EncounterState
Encounter state contains:
- phase
- current round
- active turn index
- ordered initiative list

## Determinism Requirements
- Resolution must depend only on input state, command, content provider, and injected randomness.
- Randomness must be injectable.
- Callers must be able to use fixed rollers in tests.
- State must remain serializable and free from hidden runtime handles.

## Extension Model
The core supports extension in three ways:
- alternate content providers
- additional command types handled by future rulesets
- explicit override commands for operator or DM intervention

Homebrew is a first-class architectural goal, but the foundation phase only establishes the seams.

## Initial Implementation Scope
Phase 1 code must provide:
- module initialization
- package documentation
- content adapter for `dnd5e`
- 2014 ruleset bootstrap
- canonical state and command types
- minimal encounter lifecycle support
- deterministic tests

## Validation Scenarios
- register actors and start an encounter with explicit initiative values
- start an encounter using rolled initiative values from an injected roller
- advance turns and rounds deterministically
- apply an explicit hit point override and record it as an event
- reject ruleset and version mismatches
