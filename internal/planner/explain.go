package planner

import (
	"fmt"
	"strings"

	"task161-emergencycast/internal/model"
)

// ExplainPlan produces a plain language summary of a frozen plan, grouping
// skipped terminals by reason so operators can understand the routing without
// reading raw JSON.
type PlanSummary struct {
	Total      int              `json:"total"`
	Delivered  int              `json:"delivered"`
	Skipped    int              `json:"skipped"`
	SkipCauses map[string]int   `json:"skip_causes"`
	Lines      []string         `json:"lines"`
}

// Summarize builds a human readable summary from persisted route decisions.
func Summarize(decisions []*model.RouteDecision) *PlanSummary {
	s := &PlanSummary{SkipCauses: map[string]int{}, Lines: []string{}}
	s.Total = len(decisions)
	for _, d := range decisions {
		if d.Action == model.ActionDeliver {
			s.Delivered++
		} else {
			s.Skipped++
			key := shortCause(d.Reason)
			s.SkipCauses[key]++
		}
	}
	for _, d := range decisions {
		s.Lines = append(s.Lines, fmt.Sprintf("%s -> %s: %s", d.TerminalCode, d.Action, d.Reason))
	}
	return s
}

// shortCause extracts the first clause of a skip reason for grouping.
func shortCause(reason string) string {
	reason = strings.TrimPrefix(reason, "skip: ")
	reason = strings.TrimPrefix(reason, "deliver: ")
	if idx := strings.Index(reason, "terminal"); idx > 0 {
		reason = strings.TrimSpace(reason[:idx])
	}
	if len(reason) > 40 {
		reason = reason[:40] + "..."
	}
	return reason
}

// Render returns the summary as plain text for logs and self-check output.
func (s *PlanSummary) Render() string {
	var b strings.Builder
	fmt.Fprintf(&b, "plan: total=%d delivered=%d skipped=%d\n", s.Total, s.Delivered, s.Skipped)
	for cause, n := range s.SkipCauses {
		fmt.Fprintf(&b, "  skip[%d] %s\n", n, cause)
	}
	for _, line := range s.Lines {
		b.WriteString("  " + line + "\n")
	}
	return b.String()
}
