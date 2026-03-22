package dnd5eengine

import "fmt"

// Engine coordinates state transitions through a ruleset and explicit dependencies.
type Engine struct {
	ruleset Ruleset
	deps    Dependencies
}

// NewEngine validates the runtime dependencies for the chosen ruleset.
func NewEngine(ruleset Ruleset, deps Dependencies) (*Engine, error) {
	if ruleset == nil {
		return nil, fmt.Errorf("ruleset is required")
	}
	if err := deps.validate(ruleset.Version()); err != nil {
		return nil, err
	}
	return &Engine{ruleset: ruleset, deps: deps}, nil
}

// NewGameState creates an empty game state for the engine ruleset.
func (e *Engine) NewGameState() GameState {
	return GameState{
		Version:   e.ruleset.Version(),
		RulesetID: e.ruleset.ID(),
		Actors:    map[ActorID]ActorState{},
		Encounter: EncounterState{Phase: EncounterPhaseIdle},
	}
}

// Apply resolves a command against a state.
func (e *Engine) Apply(state GameState, command Command) (Result, error) {
	if e == nil {
		return Result{}, fmt.Errorf("engine is nil")
	}
	return e.ruleset.Apply(state, command, e.deps)
}
