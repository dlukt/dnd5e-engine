package dnd5eengine

import "github.com/dlukt/dnd5e"

// ActorID uniquely identifies an actor in game state.
type ActorID string

// ActorKind describes the broad runtime category of an actor.
type ActorKind string

const (
	ActorKindCharacter ActorKind = "character"
	ActorKindMonster   ActorKind = "monster"
	ActorKindNPC       ActorKind = "npc"
)

// EncounterPhase tracks high-level encounter lifecycle.
type EncounterPhase string

const (
	EncounterPhaseIdle     EncounterPhase = "idle"
	EncounterPhaseActive   EncounterPhase = "active"
	EncounterPhaseComplete EncounterPhase = "complete"
)

// ActorState is the canonical runtime state for a participant.
type ActorState struct {
	ID                 ActorID           `json:"id"`
	Name               string            `json:"name"`
	Kind               ActorKind         `json:"kind"`
	HitPoints          int               `json:"hit_points"`
	MaxHitPoints       int               `json:"max_hit_points"`
	ArmorClass         int               `json:"armor_class"`
	InitiativeModifier int               `json:"initiative_modifier"`
	Conditions         []string          `json:"conditions,omitempty"`
	Metadata           map[string]string `json:"metadata,omitempty"`
	Character          *CharacterState   `json:"character,omitempty"`
}

// InitiativeEntry defines turn order for an encounter.
type InitiativeEntry struct {
	ActorID            ActorID `json:"actor_id"`
	Score              int     `json:"score"`
	InitiativeModifier int     `json:"initiative_modifier"`
	Order              int     `json:"order"`
}

// EncounterState tracks encounter lifecycle and current turn ordering.
type EncounterState struct {
	Phase      EncounterPhase    `json:"phase"`
	Round      int               `json:"round"`
	TurnIndex  int               `json:"turn_index"`
	Initiative []InitiativeEntry `json:"initiative,omitempty"`
}

// GameState is the root runtime state for an engine session.
type GameState struct {
	Version   dnd5e.Version          `json:"version"`
	RulesetID string                 `json:"ruleset_id"`
	Actors    map[ActorID]ActorState `json:"actors"`
	Encounter EncounterState         `json:"encounter"`
}

func (a ActorState) clone() ActorState {
	clone := a
	if a.Conditions != nil {
		clone.Conditions = append([]string(nil), a.Conditions...)
	}
	if a.Metadata != nil {
		clone.Metadata = make(map[string]string, len(a.Metadata))
		for key, value := range a.Metadata {
			clone.Metadata[key] = value
		}
	}
	if a.Character != nil {
		clone.Character = a.Character.clone()
	}
	return clone
}

// Clone returns a deep-enough copy for deterministic state transitions.
func (s GameState) Clone() GameState {
	clone := s
	clone.Actors = make(map[ActorID]ActorState, len(s.Actors))
	for id, actor := range s.Actors {
		clone.Actors[id] = actor.clone()
	}
	clone.Encounter.Initiative = append([]InitiativeEntry(nil), s.Encounter.Initiative...)
	return clone
}
