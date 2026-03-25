package dnd5eengine

import "github.com/dlukt/dnd5e"

// AbilityScores stores the six core ability scores for a character.
type AbilityScores struct {
	Strength     int `json:"strength"`
	Dexterity    int `json:"dexterity"`
	Constitution int `json:"constitution"`
	Intelligence int `json:"intelligence"`
	Wisdom       int `json:"wisdom"`
	Charisma     int `json:"charisma"`
}

// Score returns the raw ability score for the given ability.
func (a AbilityScores) Score(ability dnd5e.Ability) int {
	switch ability {
	case dnd5e.AbilitySTR:
		return a.Strength
	case dnd5e.AbilityDEX:
		return a.Dexterity
	case dnd5e.AbilityCON:
		return a.Constitution
	case dnd5e.AbilityINT:
		return a.Intelligence
	case dnd5e.AbilityWIS:
		return a.Wisdom
	case dnd5e.AbilityCHA:
		return a.Charisma
	default:
		return 0
	}
}

// Modifier returns the ability modifier for the given ability.
func (a AbilityScores) Modifier(ability dnd5e.Ability) int {
	return dnd5e.Modifier(a.Score(ability))
}

// CharacterClassState represents the current class progression for a character.
type CharacterClassState struct {
	ClassIndex string `json:"class_index"`
	Level      int    `json:"level"`
}

// EquipmentSlot identifies a loadout slot on a character.
type EquipmentSlot string

const (
	EquipmentSlotArmor    EquipmentSlot = "armor"
	EquipmentSlotShield   EquipmentSlot = "shield"
	EquipmentSlotMainHand EquipmentSlot = "main_hand"
	EquipmentSlotOffHand  EquipmentSlot = "off_hand"
)

// EquipmentLoadout tracks currently equipped item indices.
type EquipmentLoadout struct {
	Armor    string `json:"armor,omitempty"`
	Shield   string `json:"shield,omitempty"`
	MainHand string `json:"main_hand,omitempty"`
	OffHand  string `json:"off_hand,omitempty"`
}

// ResourceRecovery describes how a resource recovers during rests.
type ResourceRecovery string

const (
	RecoveryNone         ResourceRecovery = "none"
	RecoveryShortRest    ResourceRecovery = "short_rest"
	RecoveryLongRest     ResourceRecovery = "long_rest"
	RecoveryHalfLongRest ResourceRecovery = "half_long_rest"
)

// ResourcePool is a generic recoverable resource.
type ResourcePool struct {
	Current  int              `json:"current"`
	Max      int              `json:"max"`
	Recovery ResourceRecovery `json:"recovery,omitempty"`
	DieSides int              `json:"die_sides,omitempty"`
}

// CharacterResources stores reusable resource pools for a character.
type CharacterResources struct {
	HitDice ResourcePool            `json:"hit_dice"`
	Pools   map[string]ResourcePool `json:"pools,omitempty"`
}

// SpellcastingState stores spellcasting-specific state.
type SpellcastingState struct {
	Ability    dnd5e.Ability        `json:"ability"`
	SpellSlots map[int]ResourcePool `json:"spell_slots,omitempty"`
}

// CharacterDerivedStats stores calculated combat and spellcasting values.
type CharacterDerivedStats struct {
	ProficiencyBonus  int `json:"proficiency_bonus"`
	ArmorClass        int `json:"armor_class"`
	InitiativeMod     int `json:"initiative_mod"`
	PassivePerception int `json:"passive_perception"`
	SpellAttackBonus  int `json:"spell_attack_bonus,omitempty"`
	SpellSaveDC       int `json:"spell_save_dc,omitempty"`
}

// CharacterState stores player-character-centric runtime state.
type CharacterState struct {
	Class              CharacterClassState   `json:"class"`
	Abilities          AbilityScores         `json:"abilities"`
	ArmorClassBonus    int                   `json:"armor_class_bonus,omitempty"`
	InitiativeBonus    int                   `json:"initiative_bonus,omitempty"`
	Proficiencies      []string              `json:"proficiencies,omitempty"`
	SkillProficiencies []string              `json:"skill_proficiencies,omitempty"`
	Inventory          map[string]int        `json:"inventory,omitempty"`
	Equipment          EquipmentLoadout      `json:"equipment,omitempty"`
	Resources          CharacterResources    `json:"resources"`
	Spellcasting       *SpellcastingState    `json:"spellcasting,omitempty"`
	Derived            CharacterDerivedStats `json:"derived"`
}

func (c *CharacterState) clone() *CharacterState {
	if c == nil {
		return nil
	}
	clone := *c
	if c.Proficiencies != nil {
		clone.Proficiencies = append([]string(nil), c.Proficiencies...)
	}
	if c.SkillProficiencies != nil {
		clone.SkillProficiencies = append([]string(nil), c.SkillProficiencies...)
	}
	if c.Inventory != nil {
		clone.Inventory = make(map[string]int, len(c.Inventory))
		for key, value := range c.Inventory {
			clone.Inventory[key] = value
		}
	}
	if c.Resources.Pools != nil {
		clone.Resources.Pools = make(map[string]ResourcePool, len(c.Resources.Pools))
		for key, value := range c.Resources.Pools {
			clone.Resources.Pools[key] = value
		}
	}
	if c.Spellcasting != nil {
		spellcasting := *c.Spellcasting
		if c.Spellcasting.SpellSlots != nil {
			spellcasting.SpellSlots = make(map[int]ResourcePool, len(c.Spellcasting.SpellSlots))
			for key, value := range c.Spellcasting.SpellSlots {
				spellcasting.SpellSlots[key] = value
			}
		}
		clone.Spellcasting = &spellcasting
	}
	return &clone
}
