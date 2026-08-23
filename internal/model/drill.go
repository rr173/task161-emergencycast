package model

import "time"

// DrillStatus enumerates the lifecycle of a drill message.
type DrillStatus string

const (
	DrillDraft     DrillStatus = "draft"     // message being prepared
	DrillValidated DrillStatus = "validated" // message passed validation
	DrillRunning   DrillStatus = "running"   // drill in progress, plan frozen
	DrillCompleted DrillStatus = "completed" // all receipts collected
	DrillSealed    DrillStatus = "sealed"    // frozen forever, no further writes
)

// ValidDrillTransition reports whether moving from `from` to `to` is legal.
func ValidDrillTransition(from, to DrillStatus) bool {
	switch from {
	case DrillDraft:
		return to == DrillValidated || to == DrillDraft
	case DrillValidated:
		return to == DrillRunning || to == DrillDraft
	case DrillRunning:
		return to == DrillCompleted || to == DrillRunning
	case DrillCompleted:
		return to == DrillSealed || to == DrillDraft
	case DrillSealed:
		return false
	}
	return false
}

// DrillMessage is an emergency broadcast drill. Its routing plan is frozen at
// launch time; later terminal config changes never rewrite history.
type DrillMessage struct {
	ID            int64      `json:"id"`
	Code          string     `json:"code"`
	Title         string     `json:"title"`
	TemplateID    int64      `json:"template_id"`
	TemplateVer   int        `json:"template_version"`
	Language      string     `json:"language"`
	Priority      int        `json:"priority"`
	TargetRegions []int64    `json:"target_regions"`
	Status        DrillStatus `json:"status"`
	PlanSnapshot  string     `json:"plan_snapshot"` // JSON frozen at launch
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	LaunchedAt    *time.Time `json:"launched_at"`
	SealedAt      *time.Time `json:"sealed_at"`
}

// NewDrillMessage constructs a draft drill referencing a template snapshot.
func NewDrillMessage(code, title string, templateID int64, templateVer int, language string, priority int, regions []int64) *DrillMessage {
	now := time.Now().UTC()
	return &DrillMessage{
		Code:          code,
		Title:         title,
		TemplateID:    templateID,
		TemplateVer:   templateVer,
		Language:      language,
		Priority:      priority,
		TargetRegions: regions,
		Status:        DrillDraft,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
}

// RouteDecision is a single terminal decision within a frozen routing plan.
type RouteDecision struct {
	ID          int64     `json:"id"`
	DrillID     int64     `json:"drill_id"`
	TerminalID  int64     `json:"terminal_id"`
	TerminalCode string   `json:"terminal_code"`
	RegionID    int64     `json:"region_id"`
	Action      string    `json:"action"` // deliver | skip
	Reason      string    `json:"reason"` // human readable explanation
	LanguageOK  bool      `json:"language_ok"`
	CoverageOK  bool      `json:"coverage_ok"`
	PriorityOK  bool      `json:"priority_ok"`
	LimitOK     bool      `json:"limit_ok"`
	CreatedAt   time.Time `json:"created_at"`
}

// Decision actions.
const (
	ActionDeliver = "deliver"
	ActionSkip    = "skip"
)

// Receipt records the outcome of delivering to one terminal during a drill.
type Receipt struct {
	ID          int64     `json:"id"`
	DrillID     int64     `json:"drill_id"`
	TerminalID  int64     `json:"terminal_id"`
	TerminalCode string   `json:"terminal_code"`
	Outcome     string    `json:"outcome"` // ack | nack | timeout
	ErrorCode   string    `json:"error_code"`
	Message     string    `json:"message"`
	Attempt     int       `json:"attempt"`
	CreatedAt   time.Time `json:"created_at"`
}

// Receipt outcomes.
const (
	ReceiptAck     = "ack"
	ReceiptNack    = "nack"
	ReceiptTimeout = "timeout"
)

// Review aggregates the outcome of a drill: how many terminals were targeted,
// acknowledged, failed and how the drill was closed out.
type Review struct {
	ID             int64     `json:"id"`
	DrillID        int64     `json:"drill_id"`
	DrillCode      string    `json:"drill_code"`
	TargetedCount  int       `json:"targeted_count"`
	AckCount       int       `json:"ack_count"`
	NackCount      int       `json:"nack_count"`
	TimeoutCount   int       `json:"timeout_count"`
	FailedRegions  []string  `json:"failed_regions"`
	Summary        string    `json:"summary"`
	CreatedAt      time.Time `json:"created_at"`
}
