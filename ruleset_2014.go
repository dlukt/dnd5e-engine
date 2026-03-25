package dnd5eengine

import (
	"fmt"
	"sort"
	"strconv"

	"github.com/dlukt/dnd5e"
)

// Ruleset2014 is the initial 2014 SRD ruleset bootstrap.
type Ruleset2014 struct{}

// NewRuleset2014 returns the initial ruleset implementation.
func NewRuleset2014() Ruleset2014 {
	return Ruleset2014{}
}

// ID returns the ruleset identifier.
func (Ruleset2014) ID() string { return "srd-2014" }

// Version returns the SRD version handled by the ruleset.
func (Ruleset2014) Version() dnd5e.Version { return dnd5e.Version2014 }

// Apply resolves initial foundation commands.
func (r Ruleset2014) Apply(state GameState, command Command, deps Dependencies) (Result, error) {
	if command == nil {
		return Result{}, fmt.Errorf("command is required")
	}
	if err := deps.validate(r.Version()); err != nil {
		return Result{}, err
	}
	if state.Version != "" && state.Version != r.Version() {
		return Result{}, fmt.Errorf("state version %q does not match ruleset version %q", state.Version, r.Version())
	}
	if state.RulesetID != "" && state.RulesetID != r.ID() {
		return Result{}, fmt.Errorf("state ruleset %q does not match ruleset %q", state.RulesetID, r.ID())
	}

	next := state.Clone()
	if next.Version == "" {
		next.Version = r.Version()
	}
	if next.RulesetID == "" {
		next.RulesetID = r.ID()
	}
	if next.Actors == nil {
		next.Actors = map[ActorID]ActorState{}
	}
	if next.Encounter.Phase == "" {
		next.Encounter.Phase = EncounterPhaseIdle
	}

	switch cmd := command.(type) {
	case RegisterActorCommand:
		return r.applyRegisterActor(next, cmd, deps.Content)
	case StartEncounterCommand:
		return r.applyStartEncounter(next, cmd, deps)
	case AdvanceTurnCommand:
		return r.applyAdvanceTurn(next)
	case OverrideHitPointsCommand:
		return r.applyOverrideHitPoints(next, cmd)
	case EquipItemCommand:
		return r.applyEquipItem(next, cmd, deps.Content)
	case ShortRestCommand:
		return r.applyShortRest(next, cmd)
	case LongRestCommand:
		return r.applyLongRest(next, cmd)
	default:
		return Result{}, fmt.Errorf("unsupported command kind %q", command.Kind())
	}
}

func (r Ruleset2014) applyRegisterActor(state GameState, command RegisterActorCommand, content ContentProvider) (Result, error) {
	actor := command.Actor.clone()
	if actor.ID == "" {
		return Result{}, fmt.Errorf("actor id is required")
	}
	if actor.Name == "" {
		return Result{}, fmt.Errorf("actor name is required")
	}
	if actor.Kind == "" {
		return Result{}, fmt.Errorf("actor kind is required")
	}
	if actor.HitPoints < 0 || actor.MaxHitPoints < 0 {
		return Result{}, fmt.Errorf("hit points cannot be negative")
	}
	if actor.MaxHitPoints > 0 && actor.HitPoints > actor.MaxHitPoints {
		return Result{}, fmt.Errorf("hit points %d exceed max hit points %d", actor.HitPoints, actor.MaxHitPoints)
	}
	if actor.ArmorClass < 0 {
		return Result{}, fmt.Errorf("armor class cannot be negative")
	}
	if _, exists := state.Actors[actor.ID]; exists {
		return Result{}, fmt.Errorf("actor %q already exists", actor.ID)
	}

	if actor.Character != nil {
		if actor.Kind != ActorKindCharacter {
			return Result{}, fmt.Errorf("only character actors can include character state")
		}
		derived, err := r.deriveCharacterActor(actor, content, true, command.ExplicitArmorClass)
		if err != nil {
			return Result{}, err
		}
		actor = derived
	}

	state.Actors[actor.ID] = actor
	return Result{
		State: state,
		Events: []Event{{
			Kind:    EventKindActorRegistered,
			ActorID: actor.ID,
			Detail: map[string]string{
				"name": string(actor.Name),
				"kind": string(actor.Kind),
			},
		}},
	}, nil
}

func (Ruleset2014) applyStartEncounter(state GameState, command StartEncounterCommand, deps Dependencies) (Result, error) {
	if state.Encounter.Phase == EncounterPhaseActive {
		return Result{}, fmt.Errorf("encounter already active")
	}
	if len(command.Participants) == 0 {
		return Result{}, fmt.Errorf("at least one participant is required")
	}

	entries := make([]InitiativeEntry, 0, len(command.Participants))
	for order, participant := range command.Participants {
		actor, ok := state.Actors[participant.ActorID]
		if !ok {
			return Result{}, fmt.Errorf("unknown actor %q", participant.ActorID)
		}
		score := 0
		if participant.Score != nil {
			score = *participant.Score
		} else {
			score = deps.Roller.D20() + actor.InitiativeModifier
		}
		entries = append(entries, InitiativeEntry{
			ActorID:            participant.ActorID,
			Score:              score,
			InitiativeModifier: actor.InitiativeModifier,
			Order:              order,
		})
	}

	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].Score != entries[j].Score {
			return entries[i].Score > entries[j].Score
		}
		if entries[i].InitiativeModifier != entries[j].InitiativeModifier {
			return entries[i].InitiativeModifier > entries[j].InitiativeModifier
		}
		return entries[i].Order < entries[j].Order
	})

	state.Encounter = EncounterState{
		Phase:      EncounterPhaseActive,
		Round:      1,
		TurnIndex:  0,
		Initiative: entries,
	}

	detail := map[string]string{"participants": strconv.Itoa(len(entries))}
	if len(entries) > 0 {
		detail["current_actor_id"] = string(entries[0].ActorID)
	}
	return Result{
		State: state,
		Events: []Event{{
			Kind:   EventKindEncounterStarted,
			Round:  state.Encounter.Round,
			Turn:   state.Encounter.TurnIndex,
			Detail: detail,
		}},
	}, nil
}

func (Ruleset2014) applyAdvanceTurn(state GameState) (Result, error) {
	if state.Encounter.Phase != EncounterPhaseActive {
		return Result{}, fmt.Errorf("encounter is not active")
	}
	if len(state.Encounter.Initiative) == 0 {
		return Result{}, fmt.Errorf("encounter has no initiative order")
	}

	state.Encounter.TurnIndex++
	if state.Encounter.TurnIndex >= len(state.Encounter.Initiative) {
		state.Encounter.TurnIndex = 0
		state.Encounter.Round++
	}
	current := state.Encounter.Initiative[state.Encounter.TurnIndex]
	return Result{
		State: state,
		Events: []Event{{
			Kind:    EventKindTurnAdvanced,
			ActorID: current.ActorID,
			Round:   state.Encounter.Round,
			Turn:    state.Encounter.TurnIndex,
			Detail: map[string]string{
				"current_actor_id": string(current.ActorID),
			},
		}},
	}, nil
}

func (Ruleset2014) applyOverrideHitPoints(state GameState, command OverrideHitPointsCommand) (Result, error) {
	if command.ActorID == "" {
		return Result{}, fmt.Errorf("actor id is required")
	}
	actor, ok := state.Actors[command.ActorID]
	if !ok {
		return Result{}, fmt.Errorf("unknown actor %q", command.ActorID)
	}
	if command.Value < 0 {
		return Result{}, fmt.Errorf("hit points cannot be negative")
	}
	if actor.MaxHitPoints > 0 && command.Value > actor.MaxHitPoints {
		return Result{}, fmt.Errorf("hit points %d exceed max hit points %d", command.Value, actor.MaxHitPoints)
	}
	actor.HitPoints = command.Value
	state.Actors[command.ActorID] = actor
	return Result{
		State: state,
		Events: []Event{{
			Kind:    EventKindHitPointsOverridden,
			ActorID: command.ActorID,
			Detail: map[string]string{
				"value":  strconv.Itoa(command.Value),
				"reason": command.Reason,
			},
		}},
	}, nil
}
