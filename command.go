package dnd5eengine

// CommandKind labels caller intent.
type CommandKind string

const (
	CommandKindRegisterActor     CommandKind = "register_actor"
	CommandKindStartEncounter    CommandKind = "start_encounter"
	CommandKindAdvanceTurn       CommandKind = "advance_turn"
	CommandKindOverrideHitPoints CommandKind = "override_hit_points"
)

// Command is a typed intent accepted by a ruleset.
type Command interface {
	Kind() CommandKind
}

// RegisterActorCommand inserts a new actor into the game state.
type RegisterActorCommand struct {
	Actor ActorState
}

func (RegisterActorCommand) Kind() CommandKind { return CommandKindRegisterActor }

// InitiativeInput optionally provides an explicit initiative score.
type InitiativeInput struct {
	ActorID ActorID
	Score   *int
}

// StartEncounterCommand activates encounter state for the listed actors.
type StartEncounterCommand struct {
	Participants []InitiativeInput
}

func (StartEncounterCommand) Kind() CommandKind { return CommandKindStartEncounter }

// AdvanceTurnCommand moves the encounter to the next turn.
type AdvanceTurnCommand struct{}

func (AdvanceTurnCommand) Kind() CommandKind { return CommandKindAdvanceTurn }

// OverrideHitPointsCommand provides an explicit, auditable override path.
type OverrideHitPointsCommand struct {
	ActorID ActorID
	Value   int
	Reason  string
}

func (OverrideHitPointsCommand) Kind() CommandKind { return CommandKindOverrideHitPoints }

// EventKind labels what happened during resolution.
type EventKind string

const (
	EventKindActorRegistered     EventKind = "actor_registered"
	EventKindEncounterStarted    EventKind = "encounter_started"
	EventKindTurnAdvanced        EventKind = "turn_advanced"
	EventKindHitPointsOverridden EventKind = "hit_points_overridden"
)

// Event is an append-only description of a state transition.
type Event struct {
	Kind    EventKind         `json:"kind"`
	ActorID ActorID           `json:"actor_id,omitempty"`
	Round   int               `json:"round,omitempty"`
	Turn    int               `json:"turn,omitempty"`
	Detail  map[string]string `json:"detail,omitempty"`
}

// Result contains the next state and emitted events.
type Result struct {
	State  GameState `json:"state"`
	Events []Event   `json:"events"`
}
