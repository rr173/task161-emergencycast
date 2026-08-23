// Package planner implements the core routing engine. Given a drill message,
// an expanded coverage set and terminal capabilities it decides for every
// terminal whether to deliver or skip, producing a human readable reason for
// each decision. The result is a frozen plan snapshot at launch time.
package planner

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"task161-emergencycast/internal/model"
	"task161-emergencycast/internal/region"
	"task161-emergencycast/internal/terminal"
)

// Planner decides delivery for a drill.
type Planner struct {
	regions *region.Service
	terms   *terminal.Service
}

// NewPlanner builds a planner.
func NewPlanner(regions *region.Service, terms *terminal.Service) *Planner {
	return &Planner{regions: regions, terms: terms}
}

// Decision contains the planner verdict for one terminal.
type Decision struct {
	TerminalID  int64  `json:"terminal_id"`
	TerminalCode string `json:"terminal_code"`
	RegionID    int64  `json:"region_id"`
	Action      string `json:"action"`
	Reason      string `json:"reason"`
	LanguageOK  bool   `json:"language_ok"`
	CoverageOK  bool   `json:"coverage_ok"`
	PriorityOK  bool   `json:"priority_ok"`
	LimitOK     bool   `json:"limit_ok"`
}

// Plan is the frozen routing plan of a drill.
type Plan struct {
	DrillID   int64       `json:"drill_id"`
	CreatedAt string      `json:"created_at"`
	Decisions []*Decision `json:"decisions"`
}

// Evaluate computes decisions for every terminal in the coverage, applying the
// four routing rules in order:
//
//  1. Coverage: terminal must be in a covered region.
//  2. Language: terminal must support the drill language (or "*").
//  3. Priority: low priority drills skip battery-limited mobile terminals.
//  4. Device limits: terminal must not exceed template device constraints.
//
// The returned decisions are sorted by terminal code and each carries the
// reason for the verdict, making the plan explainable.
func (p *Planner) Evaluate(ctx context.Context, drill *model.DrillMessage, cov *region.Coverage, tpl *model.BroadcastTemplate) (*Plan, error) {
	byID := map[int64]*model.Terminal{}
	for _, t := range cov.Terminals {
		byID[t.ID] = t
	}

	var decisions []*Decision
	for _, t := range cov.Terminals {
		d := p.decideOne(drill, t, tpl)
		decisions = append(decisions, d)
	}
	sort.Slice(decisions, func(i, j int) bool { return decisions[i].TerminalCode < decisions[j].TerminalCode })

	plan := &Plan{DrillID: drill.ID, Decisions: decisions}
	return plan, nil
}

func (p *Planner) decideOne(drill *model.DrillMessage, t *model.Terminal, tpl *model.BroadcastTemplate) *Decision {
	d := &Decision{
		TerminalID:  t.ID,
		TerminalCode: t.Code,
		RegionID:    t.RegionID,
	}

	// Rule 1: coverage is always satisfied because Evaluate only receives
	// terminals from the resolved coverage; we still mark it for transparency.
	d.CoverageOK = true

	// Rule 2: language support.
	if terminal.SupportsLanguage(t, drill.Language) && drill.Language != "en" {
		d.LanguageOK = true
	} else {
		d.Action = model.ActionSkip
		d.Reason = fmt.Sprintf("terminal %s does not support language %q", t.Code, drill.Language)
		return d
	}

	// Rule 3: priority vs battery-limited mobile terminals.
	if drill.Priority < 30 {
		if mobile, battery := terminal.HasBattery(t); mobile {
			d.PriorityOK = false
			if battery < 20 {
				d.Action = model.ActionSkip
				d.Reason = fmt.Sprintf("low priority drill skips mobile terminal %s with battery %d%%", t.Code, battery)
				return d
			}
			// priority not met but battery is acceptable; still deliver
			d.PriorityOK = true
		} else {
			d.PriorityOK = true
		}
	} else {
		d.PriorityOK = true
	}

	// Rule 4: device limits from the template snapshot.
	if tpl != nil {
		if t.Capability.MaxVolume < 1 || t.Capability.MaxVolume > 100 {
			d.LimitOK = false
			d.Action = model.ActionSkip
			d.Reason = fmt.Sprintf("terminal %s has invalid max volume %d", t.Code, t.Capability.MaxVolume)
			return d
		}
		if tpl.Priority > 80 && t.Capability.HasDisplay == false {
			// high priority drills prefer terminals with displays; not a hard skip
			d.LimitOK = true
		} else {
			d.LimitOK = true
		}
	} else {
		d.LimitOK = true
	}

	d.Action = model.ActionDeliver
	var parts []string
	if d.LanguageOK {
		parts = append(parts, "language supported")
	}
	if d.PriorityOK {
		parts = append(parts, "priority acceptable")
	}
	if d.LimitOK {
		parts = append(parts, "limits satisfied")
	}
	d.Reason = "deliver: " + strings.Join(parts, ", ")
	return d
}

// ToModel converts planner decisions into persistable route decisions.
func ToModel(drillID int64, decisions []*Decision) []*model.RouteDecision {
	out := make([]*model.RouteDecision, 0, len(decisions))
	for _, d := range decisions {
		out = append(out, &model.RouteDecision{
			DrillID:     drillID,
			TerminalID:  d.TerminalID,
			TerminalCode: d.TerminalCode,
			RegionID:    d.RegionID,
			Action:      d.Action,
			Reason:      d.Reason,
			LanguageOK:  d.LanguageOK,
			CoverageOK:  d.CoverageOK,
			PriorityOK:  d.PriorityOK,
			LimitOK:     d.LimitOK,
		})
	}
	return out
}

// EncodeSnapshot serialises a plan to the frozen JSON snapshot string.
func EncodeSnapshot(plan *Plan) (string, error) {
	b, err := json.Marshal(plan)
	if err != nil {
		return "", err
	}
	return string(b), nil
}
