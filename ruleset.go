package dnd5eengine

import (
	"fmt"

	"github.com/dlukt/dnd5e"
)

// Ruleset resolves commands for a specific edition and rule surface.
type Ruleset interface {
	ID() string
	Version() dnd5e.Version
	Apply(state GameState, command Command, deps Dependencies) (Result, error)
}

// Dependencies are explicit engine inputs that would otherwise hide state.
type Dependencies struct {
	Content ContentProvider
	Roller  dnd5e.Roller
}

func (d Dependencies) validate(version dnd5e.Version) error {
	if d.Content == nil {
		return fmt.Errorf("content provider is required")
	}
	if d.Roller == nil {
		return fmt.Errorf("roller is required")
	}
	if d.Content.Version() != version {
		return fmt.Errorf("content version %q does not match ruleset version %q", d.Content.Version(), version)
	}
	return nil
}
