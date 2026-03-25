package dnd5eengine

import (
	"fmt"
	"sort"
	"strings"
	"unicode"

	"github.com/dlukt/dnd5e"
)

type proficiencySet struct {
	indexes map[string]struct{}
	names   map[string]struct{}
}

func newProficiencySet(class *dnd5e.Class, extra []string) proficiencySet {
	set := proficiencySet{
		indexes: map[string]struct{}{},
		names:   map[string]struct{}{},
	}
	if class != nil {
		for _, proficiency := range class.Proficiencies {
			set.indexes[strings.ToLower(proficiency.Index)] = struct{}{}
			set.names[canonicalReferenceName(proficiency.Name)] = struct{}{}
		}
	}
	for _, value := range extra {
		if value == "" {
			continue
		}
		set.indexes[strings.ToLower(value)] = struct{}{}
		set.names[canonicalReferenceName(value)] = struct{}{}
	}
	return set
}

func (s proficiencySet) hasIndex(index string) bool {
	_, ok := s.indexes[strings.ToLower(index)]
	return ok
}

func (s proficiencySet) hasName(name string) bool {
	_, ok := s.names[canonicalReferenceName(name)]
	return ok
}

func canonicalReferenceName(value string) string {
	value = strings.ToLower(value)
	tokens := strings.FieldsFunc(value, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	for i, token := range tokens {
		if len(token) > 2 && strings.HasSuffix(token, "s") {
			tokens[i] = strings.TrimSuffix(token, "s")
		}
	}
	sort.Strings(tokens)
	return strings.Join(tokens, " ")
}

func hasArmorProficiency(set proficiencySet, armorCategory string) bool {
	switch armorCategory {
	case "Light":
		return set.hasIndex("all-armor") || set.hasIndex("light-armor") || set.hasName("light armor")
	case "Medium":
		return set.hasIndex("all-armor") || set.hasIndex("medium-armor") || set.hasName("medium armor")
	case "Heavy":
		return set.hasIndex("all-armor") || set.hasIndex("heavy-armor") || set.hasName("heavy armor")
	case "Shield":
		return set.hasIndex("shields") || set.hasName("shield")
	default:
		return false
	}
}

func hasWeaponProficiency(set proficiencySet, item *dnd5e.Equipment) bool {
	if item == nil {
		return false
	}
	if item.WeaponCategory == "Simple" && (set.hasIndex("simple-weapons") || set.hasName("simple weapon")) {
		return true
	}
	if item.WeaponCategory == "Martial" && (set.hasIndex("martial-weapons") || set.hasName("martial weapon")) {
		return true
	}
	return set.hasName(item.Name) || set.hasName(item.Index)
}

func hasSkillProficiency(skillProficiencies []string, skill string) bool {
	skill = canonicalReferenceName(skill)
	for _, proficiency := range skillProficiencies {
		value := canonicalReferenceName(proficiency)
		if value == skill || value == skill+" skill" {
			return true
		}
	}
	return false
}

func validateAbilityScores(abilities AbilityScores) error {
	checks := []struct {
		name  string
		value int
	}{
		{name: "strength", value: abilities.Strength},
		{name: "dexterity", value: abilities.Dexterity},
		{name: "constitution", value: abilities.Constitution},
		{name: "intelligence", value: abilities.Intelligence},
		{name: "wisdom", value: abilities.Wisdom},
		{name: "charisma", value: abilities.Charisma},
	}
	for _, check := range checks {
		name := check.name
		value := check.value
		if value < 1 || value > 30 {
			return fmt.Errorf("%s score %d must be between 1 and 30", name, value)
		}
	}
	return nil
}

func validateResourcePool(name string, pool ResourcePool) error {
	if pool.Current < 0 || pool.Max < 0 {
		return fmt.Errorf("resource %q cannot be negative", name)
	}
	if pool.Current > pool.Max {
		return fmt.Errorf("resource %q current %d exceeds max %d", name, pool.Current, pool.Max)
	}
	switch pool.Recovery {
	case "", RecoveryNone, RecoveryShortRest, RecoveryLongRest, RecoveryHalfLongRest:
		return nil
	default:
		return fmt.Errorf("resource %q has unsupported recovery %q", name, pool.Recovery)
	}
}

func normalizeHitDicePool(level int, hitDie int, pool ResourcePool) ResourcePool {
	if pool.Max == 0 {
		pool.Max = level
	}
	if pool.Recovery == "" {
		pool.Recovery = RecoveryHalfLongRest
	}
	if pool.DieSides == 0 {
		pool.DieSides = hitDie
	}
	return pool
}

func normalizeSpellSlotPool(pool ResourcePool) ResourcePool {
	if pool.Recovery == "" {
		pool.Recovery = RecoveryLongRest
	}
	return pool
}

func equippedItemUsage(loadout EquipmentLoadout) map[string]int {
	usage := map[string]int{}
	for _, itemIndex := range []string{loadout.Armor, loadout.Shield, loadout.MainHand, loadout.OffHand} {
		if itemIndex == "" {
			continue
		}
		usage[itemIndex]++
	}
	return usage
}

func isTwoHandedWeapon(item *dnd5e.Equipment) bool {
	if item == nil {
		return false
	}
	for _, property := range item.Properties {
		if property.Index == "two-handed" {
			return true
		}
	}
	return false
}

func lookupEquipment(content ContentProvider, index string) (*dnd5e.Equipment, bool) {
	if provider, ok := content.(EquipmentProvider); ok {
		if value, found := provider.GetEquipment(index); found {
			return value, value != nil
		}
	}
	srd := content.SRD()
	if srd == nil {
		return nil, false
	}
	value := srd.GetEquipment(index)
	return value, value != nil
}

func isSupportedAbility(ability dnd5e.Ability) bool {
	switch ability {
	case dnd5e.AbilitySTR, dnd5e.AbilityDEX, dnd5e.AbilityCON, dnd5e.AbilityINT, dnd5e.AbilityWIS, dnd5e.AbilityCHA:
		return true
	default:
		return false
	}
}

func (r Ruleset2014) deriveCharacterActor(actor ActorState, content ContentProvider, preserveExplicitBonuses bool, preserveExplicitArmorClass bool) (ActorState, error) {
	character := actor.Character.clone()
	if character == nil {
		return ActorState{}, fmt.Errorf("character state is required")
	}
	if character.Class.ClassIndex == "" {
		return ActorState{}, fmt.Errorf("character class index is required")
	}
	if character.Class.Level < 1 || character.Class.Level > 20 {
		return ActorState{}, fmt.Errorf("character level %d must be between 1 and 20", character.Class.Level)
	}
	if actor.MaxHitPoints <= 0 {
		return ActorState{}, fmt.Errorf("character max hit points must be greater than zero")
	}
	if actor.HitPoints < 0 || actor.HitPoints > actor.MaxHitPoints {
		return ActorState{}, fmt.Errorf("character hit points %d must be between 0 and %d", actor.HitPoints, actor.MaxHitPoints)
	}
	if err := validateAbilityScores(character.Abilities); err != nil {
		return ActorState{}, err
	}

	class, ok := content.GetClass(character.Class.ClassIndex)
	if !ok {
		return ActorState{}, fmt.Errorf("unknown class %q", character.Class.ClassIndex)
	}

	for itemIndex, quantity := range character.Inventory {
		if quantity < 0 {
			return ActorState{}, fmt.Errorf("inventory quantity for %q cannot be negative", itemIndex)
		}
	}

	character.Resources.HitDice = normalizeHitDicePool(character.Class.Level, class.HitDie, character.Resources.HitDice)
	if err := validateResourcePool("hit_dice", character.Resources.HitDice); err != nil {
		return ActorState{}, err
	}
	for name, pool := range character.Resources.Pools {
		if err := validateResourcePool(name, pool); err != nil {
			return ActorState{}, err
		}
	}
	if character.Spellcasting != nil {
		if character.Spellcasting.Ability == dnd5e.AbilityNone {
			return ActorState{}, fmt.Errorf("spellcasting ability is required when spellcasting state is present")
		}
		if !isSupportedAbility(character.Spellcasting.Ability) {
			return ActorState{}, fmt.Errorf("spellcasting ability %d is invalid", character.Spellcasting.Ability)
		}
		for level, pool := range character.Spellcasting.SpellSlots {
			if level < 1 || level > 9 {
				return ActorState{}, fmt.Errorf("spell slot level %d must be between 1 and 9", level)
			}
			pool = normalizeSpellSlotPool(pool)
			if err := validateResourcePool(fmt.Sprintf("spell_slots_%d", level), pool); err != nil {
				return ActorState{}, err
			}
			character.Spellcasting.SpellSlots[level] = pool
		}
	}

	baseArmorClass, err := deriveArmorClass(character, content)
	if err != nil {
		return ActorState{}, err
	}
	if preserveExplicitBonuses && character.ArmorClassBonus == 0 && actor.ArmorClass != baseArmorClass && (actor.ArmorClass > 0 || preserveExplicitArmorClass) {
		character.ArmorClassBonus = actor.ArmorClass - baseArmorClass
	}
	armorClass := baseArmorClass + character.ArmorClassBonus
	if armorClass < 0 {
		return ActorState{}, fmt.Errorf("armor class cannot be negative")
	}

	proficiencyBonus := dnd5e.ProficiencyBonusByLevel(character.Class.Level)
	dexInitiativeMod := character.Abilities.Modifier(dnd5e.AbilityDEX)
	if preserveExplicitBonuses && character.InitiativeBonus == 0 && actor.InitiativeModifier != dexInitiativeMod {
		character.InitiativeBonus = actor.InitiativeModifier - dexInitiativeMod
	}
	initiativeMod := dexInitiativeMod + character.InitiativeBonus
	passivePerception := 10 + character.Abilities.Modifier(dnd5e.AbilityWIS)
	if hasSkillProficiency(character.SkillProficiencies, "perception") {
		passivePerception += proficiencyBonus
	}

	character.Derived = CharacterDerivedStats{
		ProficiencyBonus:  proficiencyBonus,
		ArmorClass:        armorClass,
		InitiativeMod:     initiativeMod,
		PassivePerception: passivePerception,
	}
	if character.Spellcasting != nil {
		spellMod := character.Abilities.Modifier(character.Spellcasting.Ability)
		character.Derived.SpellAttackBonus = spellMod + proficiencyBonus
		character.Derived.SpellSaveDC = 8 + spellMod + proficiencyBonus
	}

	actor.Character = character
	actor.ArmorClass = armorClass
	actor.InitiativeModifier = initiativeMod
	return actor, nil
}

func deriveArmorClass(character *CharacterState, content ContentProvider) (int, error) {
	usage := equippedItemUsage(character.Equipment)
	for itemIndex, count := range usage {
		available := character.Inventory[itemIndex]
		if available < count {
			return 0, fmt.Errorf("equipped item %q requires quantity %d, inventory has %d", itemIndex, count, available)
		}
	}

	var armor *dnd5e.Equipment
	if character.Equipment.Armor != "" {
		item, ok := lookupEquipment(content, character.Equipment.Armor)
		if !ok {
			return 0, fmt.Errorf("unknown equipment %q", character.Equipment.Armor)
		}
		if item.ArmorCategory == "" || item.ArmorCategory == "Shield" {
			return 0, fmt.Errorf("equipment %q is not wearable armor", item.Index)
		}
		armor = item
	}

	var shield *dnd5e.Equipment
	if character.Equipment.Shield != "" {
		item, ok := lookupEquipment(content, character.Equipment.Shield)
		if !ok {
			return 0, fmt.Errorf("unknown equipment %q", character.Equipment.Shield)
		}
		if item.ArmorCategory != "Shield" {
			return 0, fmt.Errorf("equipment %q is not a shield", item.Index)
		}
		shield = item
	}

	var mainHand *dnd5e.Equipment
	var offHand *dnd5e.Equipment
	for _, equipped := range []struct {
		slot string
		item string
	}{
		{slot: string(EquipmentSlotMainHand), item: character.Equipment.MainHand},
		{slot: string(EquipmentSlotOffHand), item: character.Equipment.OffHand},
	} {
		if equipped.item == "" {
			continue
		}
		item, ok := lookupEquipment(content, equipped.item)
		if !ok {
			return 0, fmt.Errorf("unknown equipment %q", equipped.item)
		}
		if item.ArmorCategory != "" {
			return 0, fmt.Errorf("equipment %q cannot be equipped in slot %s", item.Index, equipped.slot)
		}
		switch equipped.slot {
		case string(EquipmentSlotMainHand):
			mainHand = item
		case string(EquipmentSlotOffHand):
			offHand = item
		}
	}

	if shield != nil && offHand != nil {
		return 0, fmt.Errorf("shield cannot be equipped while the off-hand slot is occupied")
	}
	if isTwoHandedWeapon(mainHand) {
		if character.Equipment.OffHand != "" {
			return 0, fmt.Errorf("two-handed weapon %q cannot be equipped with an off-hand weapon", mainHand.Name)
		}
		if shield != nil {
			return 0, fmt.Errorf("two-handed weapon %q cannot be equipped with a shield", mainHand.Name)
		}
	}
	if isTwoHandedWeapon(offHand) {
		return 0, fmt.Errorf("two-handed weapon %q cannot be equipped in the off-hand slot", offHand.Name)
	}

	dexMod := character.Abilities.Modifier(dnd5e.AbilityDEX)
	acOptions := dnd5e.ACOptions{DexMod: dexMod}
	if armor == nil {
		switch strings.ToLower(character.Class.ClassIndex) {
		case "barbarian":
			acOptions.Unarmored = true
			acOptions.UnarmoredBase = 10 + dexMod + character.Abilities.Modifier(dnd5e.AbilityCON)
		case "monk":
			if shield == nil {
				acOptions.Unarmored = true
				acOptions.UnarmoredBase = 10 + dexMod + character.Abilities.Modifier(dnd5e.AbilityWIS)
			}
		}
	}
	if armor != nil && armor.AC != nil {
		acOptions.BaseAC = armor.AC.Base
		if armor.AC.DexBonus {
			acOptions.MaxDexBonus = -1
			if armor.AC.MaxBonus > 0 {
				acOptions.MaxDexBonus = armor.AC.MaxBonus
			}
		} else {
			acOptions.DexMod = 0
			acOptions.MaxDexBonus = 0
		}
	}
	if shield != nil {
		acOptions.HasShield = true
		if shield.AC != nil {
			acOptions.ShieldBonus = shield.AC.Base
		}
	}
	return dnd5e.CalculateAC(acOptions), nil
}

func recoverPools(pools map[string]ResourcePool, modes ...ResourceRecovery) int {
	if len(pools) == 0 {
		return 0
	}
	allowed := recoveryModeSet(modes...)
	recovered := 0
	keys := make([]string, 0, len(pools))
	for key := range pools {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		pool := pools[key]
		next, amount := recoverResourcePool(pool, allowed)
		if amount > 0 {
			recovered += amount
			pools[key] = next
		}
	}
	return recovered
}

func recoverSpellSlots(spellcasting *SpellcastingState, modes ...ResourceRecovery) int {
	if spellcasting == nil || len(spellcasting.SpellSlots) == 0 {
		return 0
	}
	allowed := recoveryModeSet(modes...)
	levels := make([]int, 0, len(spellcasting.SpellSlots))
	for level := range spellcasting.SpellSlots {
		levels = append(levels, level)
	}
	sort.Ints(levels)
	recovered := 0
	for _, level := range levels {
		pool := spellcasting.SpellSlots[level]
		pool = normalizeSpellSlotPool(pool)
		next, amount := recoverResourcePool(pool, allowed)
		if amount > 0 {
			recovered += amount
			spellcasting.SpellSlots[level] = next
		}
	}
	return recovered
}

func recoveryModeSet(modes ...ResourceRecovery) map[ResourceRecovery]struct{} {
	allowed := make(map[ResourceRecovery]struct{}, len(modes))
	for _, mode := range modes {
		allowed[mode] = struct{}{}
	}
	return allowed
}

func recoverResourcePool(pool ResourcePool, allowed map[ResourceRecovery]struct{}) (ResourcePool, int) {
	if _, ok := allowed[pool.Recovery]; !ok {
		return pool, 0
	}
	switch pool.Recovery {
	case RecoveryHalfLongRest:
		recoverAmount := pool.Max / 2
		if recoverAmount < 1 {
			recoverAmount = 1
		}
		next := pool.Current + recoverAmount
		if next > pool.Max {
			next = pool.Max
		}
		return pool.withCurrent(next), next - pool.Current
	default:
		return pool.withCurrent(pool.Max), pool.Max - pool.Current
	}
}

func (pool ResourcePool) withCurrent(current int) ResourcePool {
	pool.Current = current
	return pool
}

func (r Ruleset2014) applyEquipItem(state GameState, command EquipItemCommand, content ContentProvider) (Result, error) {
	if command.ActorID == "" {
		return Result{}, fmt.Errorf("actor id is required")
	}
	actor, ok := state.Actors[command.ActorID]
	if !ok {
		return Result{}, fmt.Errorf("unknown actor %q", command.ActorID)
	}
	if actor.Character == nil {
		return Result{}, fmt.Errorf("actor %q is not a character", command.ActorID)
	}
	character := actor.Character.clone()
	switch command.Slot {
	case EquipmentSlotArmor:
		character.Equipment.Armor = command.ItemIndex
	case EquipmentSlotShield:
		character.Equipment.Shield = command.ItemIndex
	case EquipmentSlotMainHand:
		character.Equipment.MainHand = command.ItemIndex
	case EquipmentSlotOffHand:
		character.Equipment.OffHand = command.ItemIndex
	default:
		return Result{}, fmt.Errorf("unsupported equipment slot %q", command.Slot)
	}
	actor.Character = character
	derived, err := r.deriveCharacterActor(actor, content, false, false)
	if err != nil {
		return Result{}, err
	}
	state.Actors[command.ActorID] = derived
	return Result{
		State: state,
		Events: []Event{{
			Kind:    EventKindItemEquipped,
			ActorID: command.ActorID,
			Detail: map[string]string{
				"item_index": command.ItemIndex,
				"slot":       string(command.Slot),
			},
		}},
	}, nil
}

func (Ruleset2014) applyShortRest(state GameState, command ShortRestCommand) (Result, error) {
	if command.ActorID == "" {
		return Result{}, fmt.Errorf("actor id is required")
	}
	if state.Encounter.Phase == EncounterPhaseActive {
		return Result{}, fmt.Errorf("cannot short rest while encounter is active")
	}
	actor, ok := state.Actors[command.ActorID]
	if !ok {
		return Result{}, fmt.Errorf("unknown actor %q", command.ActorID)
	}
	if actor.Character == nil {
		return Result{}, fmt.Errorf("actor %q is not a character", command.ActorID)
	}

	character := actor.Character.clone()
	character.Resources.HitDice, _ = recoverResourcePool(character.Resources.HitDice, recoveryModeSet(RecoveryShortRest))
	recoveredPools := recoverPools(character.Resources.Pools, RecoveryShortRest)
	recoveredSlots := recoverSpellSlots(character.Spellcasting, RecoveryShortRest)
	actor.Character = character
	state.Actors[command.ActorID] = actor
	return Result{
		State: state,
		Events: []Event{{
			Kind:    EventKindShortRestCompleted,
			ActorID: command.ActorID,
			Detail: map[string]string{
				"resources_recovered":   fmt.Sprintf("%d", recoveredPools),
				"spell_slots_recovered": fmt.Sprintf("%d", recoveredSlots),
			},
		}},
	}, nil
}

func (Ruleset2014) applyLongRest(state GameState, command LongRestCommand) (Result, error) {
	if command.ActorID == "" {
		return Result{}, fmt.Errorf("actor id is required")
	}
	if state.Encounter.Phase == EncounterPhaseActive {
		return Result{}, fmt.Errorf("cannot long rest while encounter is active")
	}
	actor, ok := state.Actors[command.ActorID]
	if !ok {
		return Result{}, fmt.Errorf("unknown actor %q", command.ActorID)
	}
	if actor.Character == nil {
		return Result{}, fmt.Errorf("actor %q is not a character", command.ActorID)
	}

	character := actor.Character.clone()
	hitDiceRecovered := 0
	character.Resources.HitDice, hitDiceRecovered = recoverResourcePool(character.Resources.HitDice, recoveryModeSet(RecoveryShortRest, RecoveryLongRest, RecoveryHalfLongRest))
	recoveredPools := recoverPools(character.Resources.Pools, RecoveryShortRest, RecoveryLongRest, RecoveryHalfLongRest)
	recoveredSlots := recoverSpellSlots(character.Spellcasting, RecoveryShortRest, RecoveryLongRest, RecoveryHalfLongRest)
	hitPointsRecovered := actor.MaxHitPoints - actor.HitPoints
	if hitPointsRecovered < 0 {
		hitPointsRecovered = 0
	}
	actor.HitPoints = actor.MaxHitPoints
	actor.Character = character
	state.Actors[command.ActorID] = actor
	return Result{
		State: state,
		Events: []Event{{
			Kind:    EventKindLongRestCompleted,
			ActorID: command.ActorID,
			Detail: map[string]string{
				"hit_points_recovered":  fmt.Sprintf("%d", hitPointsRecovered),
				"hit_dice_recovered":    fmt.Sprintf("%d", hitDiceRecovered),
				"resources_recovered":   fmt.Sprintf("%d", recoveredPools),
				"spell_slots_recovered": fmt.Sprintf("%d", recoveredSlots),
			},
		}},
	}, nil
}
