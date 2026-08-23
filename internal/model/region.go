package model

import "time"

// Region represents an administrative or geographic coverage area in the
// emergency broadcast network. Regions form a tree via ParentID; leaf regions
// are where terminals physically reside, while parent regions aggregate
// coverage for routing decisions.
type Region struct {
	ID        int64     `json:"id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	ParentID  *int64    `json:"parent_id"`
	Level     int       `json:"level"`
	Language  string    `json:"language"` // dominant language of the region
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// NewRegion constructs a region with sane defaults.
func NewRegion(code, name string, parentID *int64, language string) *Region {
	now := time.Now().UTC()
	return &Region{
		Code:      code,
		Name:      name,
		ParentID:  parentID,
		Language:  language,
		Active:    true,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// TerminalCapability describes what a receiving terminal can handle.
type TerminalCapability struct {
	Languages  []string `json:"languages"`  // languages the terminal can render
	MaxVolume  int      `json:"max_volume"` // maximum audio volume index
	IsMobile   bool     `json:"is_mobile"`
	HasDisplay bool     `json:"has_display"`
	BatteryCap int      `json:"battery_cap"` // battery capacity percent
}

// Terminal is a receiver in the broadcast network. A terminal belongs to a
// region and declares the languages and device limits it supports.
type Terminal struct {
	ID         int64              `json:"id"`
	Code       string             `json:"code"`
	Name       string             `json:"name"`
	RegionID   int64              `json:"region_id"`
	DeviceType string             `json:"device_type"`
	Status     string             `json:"status"` // online | offline | disabled
	Capability TerminalCapability `json:"capability"`
	CreatedAt  time.Time          `json:"created_at"`
	UpdatedAt  time.Time          `json:"updated_at"`
}

// Terminal statuses.
const (
	TerminalOnline   = "online"
	TerminalOffline  = "offline"
	TerminalDisabled = "disabled"
)

// ValidTerminalStatus reports whether s is a known terminal status.
func ValidTerminalStatus(s string) bool {
	switch s {
	case TerminalOnline, TerminalOffline, TerminalDisabled:
		return true
	}
	return false
}

// BroadcastTemplate defines a pre-approved emergency broadcast message.
// Templates carry a language, priority and content; they are versioned so
// drills always reference an immutable snapshot of the template.
type BroadcastTemplate struct {
	ID          int64     `json:"id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Language    string    `json:"language"`
	Priority    int       `json:"priority"` // higher = more urgent
	Content     string    `json:"content"`
	MaxTTL      int       `json:"max_ttl"` // seconds a message stays live
	Status      string    `json:"status"`  // draft | active | retired
	Version     int       `json:"version"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Template statuses.
const (
	TemplateDraft   = "draft"
	TemplateActive  = "active"
	TemplateRetired = "retired"
)

// ValidTemplateStatus reports whether s is a known template status.
func ValidTemplateStatus(s string) bool {
	switch s {
	case TemplateDraft, TemplateActive, TemplateRetired:
		return true
	}
	return false
}
