package dnd5eengine

import (
	"testing"

	"github.com/dlukt/dnd5e"
)

type overlayEquipmentContent struct {
	base      *SRDContentProvider
	equipment map[string]*dnd5e.Equipment
}

func (c overlayEquipmentContent) Version() dnd5e.Version {
	return c.base.Version()
}

func (c overlayEquipmentContent) GetClass(index string) (*dnd5e.Class, bool) {
	return c.base.GetClass(index)
}

func (c overlayEquipmentContent) GetMonster(index string) (*dnd5e.Monster, bool) {
	return c.base.GetMonster(index)
}

func (c overlayEquipmentContent) GetSpell(index string) (*dnd5e.Spell, bool) {
	return c.base.GetSpell(index)
}

func (c overlayEquipmentContent) GetEquipment(index string) (*dnd5e.Equipment, bool) {
	if item, ok := c.equipment[index]; ok {
		return item, true
	}
	return nil, false
}

func (c overlayEquipmentContent) SRD() *dnd5e.SRD {
	return c.base.SRD()
}

func TestNormalizeHitDicePoolPreservesZeroCurrentWhenMaxInferred(t *testing.T) {
	pool := normalizeHitDicePool(4, 10, ResourcePool{Current: 0})
	if pool.Current != 0 {
		t.Fatalf("expected current hit dice to remain 0, got %d", pool.Current)
	}
	if pool.Max != 4 {
		t.Fatalf("expected inferred max hit dice to be 4, got %d", pool.Max)
	}
	if pool.Recovery != RecoveryHalfLongRest {
		t.Fatalf("expected default hit dice recovery %q, got %q", RecoveryHalfLongRest, pool.Recovery)
	}
	if pool.DieSides != 10 {
		t.Fatalf("expected hit die sides 10, got %d", pool.DieSides)
	}
}

func TestRegisterActorPreservesZeroHitDiceCurrentWhenMaxImplicit(t *testing.T) {
	engine := newTestEngine(t, &testRoller{})
	state := engine.NewGameState()

	state = mustApplyState(t, engine, state, RegisterActorCommand{
		Actor: ActorState{
			ID:           "fighter",
			Name:         "Fighter",
			Kind:         ActorKindCharacter,
			HitPoints:    35,
			MaxHitPoints: 35,
			Character: &CharacterState{
				Class: CharacterClassState{ClassIndex: "fighter", Level: 4},
				Abilities: AbilityScores{
					Strength:     16,
					Dexterity:    12,
					Constitution: 16,
					Intelligence: 10,
					Wisdom:       10,
					Charisma:     8,
				},
				Resources: CharacterResources{
					HitDice: ResourcePool{Current: 0},
				},
			},
		},
	})

	hitDice := state.Actors["fighter"].Character.Resources.HitDice
	if hitDice.Current != 0 {
		t.Fatalf("expected current hit dice to stay 0, got %d", hitDice.Current)
	}
	if hitDice.Max != 4 {
		t.Fatalf("expected hit dice max to be inferred as 4, got %d", hitDice.Max)
	}
}

func TestEquipItemAllowsNonWeaponInMainHand(t *testing.T) {
	engine := newTestEngine(t, &testRoller{})
	state := engine.NewGameState()

	state = mustApplyState(t, engine, state, RegisterActorCommand{
		Actor: ActorState{
			ID:           "wizard",
			Name:         "Wizard",
			Kind:         ActorKindCharacter,
			HitPoints:    8,
			MaxHitPoints: 8,
			Character: &CharacterState{
				Class: CharacterClassState{ClassIndex: "wizard", Level: 1},
				Abilities: AbilityScores{
					Strength:     8,
					Dexterity:    14,
					Constitution: 12,
					Intelligence: 16,
					Wisdom:       10,
					Charisma:     10,
				},
				Inventory: map[string]int{
					"orb": 1,
				},
			},
		},
	})

	state = mustApplyState(t, engine, state, EquipItemCommand{
		ActorID:   "wizard",
		Slot:      EquipmentSlotMainHand,
		ItemIndex: "orb",
	})

	if got := state.Actors["wizard"].Character.Equipment.MainHand; got != "orb" {
		t.Fatalf("expected orb equipped in main hand, got %q", got)
	}
}

func TestLookupEquipmentFallsBackToSRDWhenOverlayMisses(t *testing.T) {
	base, err := LoadSRDContentProvider(dnd5e.Version2014)
	if err != nil {
		t.Fatalf("load content: %v", err)
	}
	content := overlayEquipmentContent{
		base:      base,
		equipment: map[string]*dnd5e.Equipment{},
	}

	item, ok := lookupEquipment(content, "chain-mail")
	if !ok {
		t.Fatal("expected chain-mail lookup to fall back to SRD content")
	}
	if item == nil || item.Index != "chain-mail" {
		t.Fatalf("expected chain-mail equipment, got %+v", item)
	}
}
