package dnd5eengine

import (
	"testing"

	"github.com/dlukt/dnd5e"
)

type testRoller struct {
	results []int
	index   int
}

func (r *testRoller) D(n int) int {
	if r.index >= len(r.results) {
		return 1
	}
	value := r.results[r.index]
	r.index++
	return value
}

func (r *testRoller) D6() int { return r.D(6) }

func (r *testRoller) D20() int { return r.D(20) }

func (r *testRoller) Roll(d dnd5e.Dice) int {
	total := d.Bonus
	for i := 0; i < d.Count; i++ {
		total += r.D(d.Sides)
	}
	return total
}

func (r *testRoller) RollString(s string) (int, error) {
	d, err := dnd5e.ParseDice(s)
	if err != nil {
		return 0, err
	}
	return r.Roll(d), nil
}

func newTestEngine(t *testing.T, roller dnd5e.Roller) *Engine {
	t.Helper()
	content, err := LoadSRDContentProvider(dnd5e.Version2014)
	if err != nil {
		t.Fatalf("load content: %v", err)
	}
	engine, err := NewEngine(NewRuleset2014(), Dependencies{Content: content, Roller: roller})
	if err != nil {
		t.Fatalf("new engine: %v", err)
	}
	return engine
}

func TestLoadSRDContentProvider(t *testing.T) {
	provider, err := LoadSRDContentProvider(dnd5e.Version2014)
	if err != nil {
		t.Fatalf("load provider: %v", err)
	}
	if provider.Version() != dnd5e.Version2014 {
		t.Fatalf("unexpected version: %s", provider.Version())
	}
	if _, ok := provider.GetClass("fighter"); !ok {
		t.Fatal("expected fighter class")
	}
	if _, ok := provider.GetMonster("aboleth"); !ok {
		t.Fatal("expected aboleth monster")
	}
	if _, ok := provider.GetSpell("fireball"); !ok {
		t.Fatal("expected fireball spell")
	}
}

func TestRegisterActorAndStartEncounterWithExplicitInitiative(t *testing.T) {
	engine := newTestEngine(t, &testRoller{})
	state := engine.NewGameState()

	var err error
	state = mustApplyState(t, engine, state, RegisterActorCommand{Actor: ActorState{
		ID:                 "cleric",
		Name:               "Cleric",
		Kind:               ActorKindCharacter,
		HitPoints:          10,
		MaxHitPoints:       10,
		InitiativeModifier: 1,
	}})
	state = mustApplyState(t, engine, state, RegisterActorCommand{Actor: ActorState{
		ID:                 "goblin",
		Name:               "Goblin",
		Kind:               ActorKindMonster,
		HitPoints:          7,
		MaxHitPoints:       7,
		InitiativeModifier: 2,
	}})

	clericInit := 12
	goblinInit := 17
	result, err := engine.Apply(state, StartEncounterCommand{Participants: []InitiativeInput{
		{ActorID: "cleric", Score: &clericInit},
		{ActorID: "goblin", Score: &goblinInit},
	}})
	if err != nil {
		t.Fatalf("start encounter: %v", err)
	}
	if result.State.Encounter.Phase != EncounterPhaseActive {
		t.Fatalf("expected active encounter, got %s", result.State.Encounter.Phase)
	}
	if result.State.Encounter.Round != 1 {
		t.Fatalf("expected round 1, got %d", result.State.Encounter.Round)
	}
	if got := result.State.Encounter.Initiative[0].ActorID; got != "goblin" {
		t.Fatalf("expected goblin first, got %s", got)
	}
}

func TestStartEncounterRollsInitiativeFromInjectedRoller(t *testing.T) {
	engine := newTestEngine(t, &testRoller{results: []int{7, 15}})
	state := engine.NewGameState()
	state = mustApplyState(t, engine, state, RegisterActorCommand{Actor: ActorState{
		ID:                 "fighter",
		Name:               "Fighter",
		Kind:               ActorKindCharacter,
		HitPoints:          12,
		MaxHitPoints:       12,
		InitiativeModifier: 2,
	}})
	state = mustApplyState(t, engine, state, RegisterActorCommand{Actor: ActorState{
		ID:                 "orc",
		Name:               "Orc",
		Kind:               ActorKindMonster,
		HitPoints:          15,
		MaxHitPoints:       15,
		InitiativeModifier: 1,
	}})

	result, err := engine.Apply(state, StartEncounterCommand{Participants: []InitiativeInput{{ActorID: "fighter"}, {ActorID: "orc"}}})
	if err != nil {
		t.Fatalf("start encounter: %v", err)
	}
	if got := result.State.Encounter.Initiative[0].ActorID; got != "orc" {
		t.Fatalf("expected orc first after rolls, got %s", got)
	}
	if got := result.State.Encounter.Initiative[0].Score; got != 16 {
		t.Fatalf("expected rolled initiative 16, got %d", got)
	}
}

func TestAdvanceTurnWrapsRound(t *testing.T) {
	engine := newTestEngine(t, &testRoller{})
	state := engine.NewGameState()
	state = mustApplyState(t, engine, state, RegisterActorCommand{Actor: ActorState{ID: "a", Name: "A", Kind: ActorKindCharacter, HitPoints: 5, MaxHitPoints: 5}})
	state = mustApplyState(t, engine, state, RegisterActorCommand{Actor: ActorState{ID: "b", Name: "B", Kind: ActorKindMonster, HitPoints: 5, MaxHitPoints: 5}})
	first := 18
	second := 10
	state = mustApplyState(t, engine, state, StartEncounterCommand{Participants: []InitiativeInput{{ActorID: "a", Score: &first}, {ActorID: "b", Score: &second}}})

	state = mustApplyState(t, engine, state, AdvanceTurnCommand{})
	if state.Encounter.Round != 1 || state.Encounter.TurnIndex != 1 {
		t.Fatalf("expected round 1 turn 1, got round %d turn %d", state.Encounter.Round, state.Encounter.TurnIndex)
	}

	state = mustApplyState(t, engine, state, AdvanceTurnCommand{})
	if state.Encounter.Round != 2 || state.Encounter.TurnIndex != 0 {
		t.Fatalf("expected round 2 turn 0, got round %d turn %d", state.Encounter.Round, state.Encounter.TurnIndex)
	}
}

func TestOverrideHitPointsIsAuditable(t *testing.T) {
	engine := newTestEngine(t, &testRoller{})
	state := engine.NewGameState()
	state = mustApplyState(t, engine, state, RegisterActorCommand{Actor: ActorState{ID: "wizard", Name: "Wizard", Kind: ActorKindCharacter, HitPoints: 6, MaxHitPoints: 6}})

	result, err := engine.Apply(state, OverrideHitPointsCommand{ActorID: "wizard", Value: 3, Reason: "gm adjustment"})
	if err != nil {
		t.Fatalf("override hp: %v", err)
	}
	if got := result.State.Actors["wizard"].HitPoints; got != 3 {
		t.Fatalf("expected hit points 3, got %d", got)
	}
	if len(result.Events) != 1 || result.Events[0].Kind != EventKindHitPointsOverridden {
		t.Fatalf("expected hit point override event, got %+v", result.Events)
	}
	if got := result.Events[0].Detail["reason"]; got != "gm adjustment" {
		t.Fatalf("expected reason to be recorded, got %q", got)
	}
}

func TestRejectsStateVersionMismatch(t *testing.T) {
	engine := newTestEngine(t, &testRoller{})
	_, err := engine.Apply(GameState{Version: dnd5e.Version2024, RulesetID: "srd-2024", Actors: map[ActorID]ActorState{}}, AdvanceTurnCommand{})
	if err == nil {
		t.Fatal("expected version mismatch error")
	}
}

func mustApplyState(t *testing.T, engine *Engine, state GameState, command Command) GameState {
	t.Helper()
	result, err := engine.Apply(state, command)
	if err != nil {
		t.Fatalf("apply %s: %v", command.Kind(), err)
	}
	return result.State
}
