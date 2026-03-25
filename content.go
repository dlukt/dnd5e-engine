package dnd5eengine

import "github.com/dlukt/dnd5e"

// ContentProvider exposes the game content required by the engine.
type ContentProvider interface {
	Version() dnd5e.Version
	GetClass(index string) (*dnd5e.Class, bool)
	GetMonster(index string) (*dnd5e.Monster, bool)
	GetSpell(index string) (*dnd5e.Spell, bool)
	SRD() *dnd5e.SRD
}

// EquipmentProvider exposes optional equipment lookup support.
type EquipmentProvider interface {
	GetEquipment(index string) (*dnd5e.Equipment, bool)
}

// SRDContentProvider adapts the dnd5e data package to the engine content API.
type SRDContentProvider struct {
	srd *dnd5e.SRD
}

// LoadSRDContentProvider loads an SRD version and wraps it as a ContentProvider.
func LoadSRDContentProvider(version dnd5e.Version) (*SRDContentProvider, error) {
	srd, err := dnd5e.Load(version)
	if err != nil {
		return nil, err
	}
	return &SRDContentProvider{srd: srd}, nil
}

// NewSRDContentProvider wraps an already-loaded SRD value.
func NewSRDContentProvider(srd *dnd5e.SRD) *SRDContentProvider {
	return &SRDContentProvider{srd: srd}
}

// Version returns the backing SRD version.
func (p *SRDContentProvider) Version() dnd5e.Version {
	if p == nil || p.srd == nil {
		return ""
	}
	return p.srd.Version
}

// GetClass returns a class by SRD index.
func (p *SRDContentProvider) GetClass(index string) (*dnd5e.Class, bool) {
	if p == nil || p.srd == nil {
		return nil, false
	}
	value := p.srd.GetClass(index)
	return value, value != nil
}

// GetMonster returns a monster by SRD index.
func (p *SRDContentProvider) GetMonster(index string) (*dnd5e.Monster, bool) {
	if p == nil || p.srd == nil {
		return nil, false
	}
	value := p.srd.GetMonster(index)
	return value, value != nil
}

// GetSpell returns a spell by SRD index.
func (p *SRDContentProvider) GetSpell(index string) (*dnd5e.Spell, bool) {
	if p == nil || p.srd == nil {
		return nil, false
	}
	value := p.srd.GetSpell(index)
	return value, value != nil
}

// GetEquipment returns an equipment item by SRD index.
func (p *SRDContentProvider) GetEquipment(index string) (*dnd5e.Equipment, bool) {
	if p == nil || p.srd == nil {
		return nil, false
	}
	value := p.srd.GetEquipment(index)
	return value, value != nil
}

// SRD exposes the backing loaded SRD value.
func (p *SRDContentProvider) SRD() *dnd5e.SRD {
	if p == nil {
		return nil
	}
	return p.srd
}
