package dnd5eengine

// CommandKind labels caller intent.
type CommandKind string

const (
	CommandKindRegisterActor     CommandKind = "register_actor"
	CommandKindStartEncounter    CommandKind = "start_encounter"
	CommandKindAdvanceTurn       CommandKind = "advance_turn"
	CommandKindOverrideHitPoints CommandKind = "override_hit_points"
	CommandKindEquipItem         CommandKind = "equip_item"
	CommandKindShortRest         CommandKind = "short_rest"
	CommandKindLongRest          CommandKind = "long_rest"
)

// Command is a typed intent accepted by a ruleset.
type Command interface {
	Kind() CommandKind
}

// RegisterActorCommand inserts a new actor into the game state.
type RegisterActorCommand struct {
	Actor ActorState
	// ExplicitArmorClass preserves Actor.ArmorClass as an explicit total,
	// including a total of 0, when registering character actors.
	ExplicitArmorClass bool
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

// EquipItemCommand updates a character's equipped item in a specific slot.
type EquipItemCommand struct {
	ActorID   ActorID
	ItemIndex string
	Slot      EquipmentSlot
}

func (EquipItemCommand) Kind() CommandKind { return CommandKindEquipItem }

// ShortRestCommand applies short-rest recovery to a character.
type ShortRestCommand struct {
	ActorID ActorID
}

func (ShortRestCommand) Kind() CommandKind { return CommandKindShortRest }

// LongRestCommand applies long-rest recovery to a character.
type LongRestCommand struct {
	ActorID ActorID
}

func (LongRestCommand) Kind() CommandKind { return CommandKindLongRest }

// EventKind labels what happened during resolution.
type EventKind string

const (
	EventKindActorRegistered     EventKind = "actor_registered"
	EventKindEncounterStarted    EventKind = "encounter_started"
	EventKindTurnAdvanced        EventKind = "turn_advanced"
	EventKindHitPointsOverridden EventKind = "hit_points_overridden"
	EventKindItemEquipped        EventKind = "item_equipped"
	EventKindShortRestCompleted  EventKind = "short_rest_completed"
	EventKindLongRestCompleted   EventKind = "long_rest_completed"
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
