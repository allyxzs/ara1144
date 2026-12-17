package main

import (
	"fmt"
	"math"
	"strings"
)

// Profile is the input for a gradual hearing-habit plan.
// This is a habit organizer only: not medical advice, diagnosis or treatment.
type Profile struct {
	Goal            string   `json:"goal"`
	Weeks           int      `json:"weeks"`
	MinutesPerDay   int      `json:"minutes_per_day"`
	StartVolumePct  int      `json:"start_volume_pct"`
	TargetVolumePct int      `json:"target_volume_pct"`
	Focus           []string `json:"focus"`
}

type WeekPlan struct {
	Week              int      `json:"week"`
	VolumeCapPct      int      `json:"volume_cap_pct"`
	ListeningBlockMin int      `json:"listening_block_min"`
	BreakEveryMin     int      `json:"break_every_min"`
	BreakMin          int      `json:"break_min"`
	BlocksPerDay      int      `json:"blocks_per_day"`
	PausesPerDay      int      `json:"pauses_per_day"`
	MinutesPerDay     int      `json:"minutes_per_day"`
	Tasks             []string `json:"tasks"`
	Milestone         bool     `json:"milestone"`
	MilestoneCode     string   `json:"milestone_code,omitempty"`
}

type SafetyNote struct {
	Code string `json:"code"`
	Note string `json:"note"`
}

type Summary struct {
	TotalSessions    int     `json:"total_sessions"`
	TotalMinutes     int     `json:"total_minutes"`
	TotalDropPct     int     `json:"total_drop_pct"`
	AvgWeeklyDropPct float64 `json:"avg_weekly_drop_pct"`
	StartVolumePct   int     `json:"start_volume_pct"`
	TargetVolumePct  int     `json:"target_volume_pct"`
	BreakEveryMin    int     `json:"break_every_min"`
	BlocksPerDay     int     `json:"blocks_per_day"`
}

type Plan struct {
	Agent       string       `json:"agent"`
	Date        string       `json:"date"`
	Goal        string       `json:"goal"`
	Weeks       []WeekPlan   `json:"weeks"`
	Summary     Summary      `json:"summary"`
	SafetyNotes []SafetyNote `json:"safety_notes"`
	Disclaimer  string       `json:"disclaimer"`
}

const Disclaimer = "Habit organizer only — not medical advice, diagnosis or treatment, and no substitute for an ENT doctor, speech therapist or audiologist. Sudden hearing loss: seek professional care urgently, the same day. Persistent ringing (tinnitus): see a professional. Never raise volume or noise exposure to compensate."

var validFocus = map[string]string{
	"quiet_breaks":          "Take quiet breaks away from loud sound; never compensate by turning the volume up afterwards.",
	"lower_volume_step":     "Lower in small steps and stay at or below the weekly cap; never raise volume to chase clarity.",
	"caption_practice":      "Use captions as support; if speech is unclear, move closer or reduce background noise instead of raising volume.",
	"conversation_practice": "Practice in a quiet room at a comfortable distance; stop if listening feels painful or exhausting.",
	"noise_check":           "Check background noise and reduce it at the source; do not mask noise with louder audio.",
	"diary_review":          "Log ringing, pain, dizziness or sudden changes and seek professional care promptly if they appear.",
}

// FocusCodes returns the accepted focus codes in a stable order.
func FocusCodes() []string {
	return []string{"quiet_breaks", "lower_volume_step", "caption_practice", "conversation_practice", "noise_check", "diary_review"}
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

// BreakEveryMin: how many listening minutes before a quiet pause,
// based on the daily duration. Longer days pause more often.
func BreakEveryMin(minutesPerDay int) int {
	switch {
	case minutesPerDay <= 20:
		return minutesPerDay // a single short block
	case minutesPerDay <= 45:
		return 15
	case minutesPerDay <= 75:
		return 20
	default:
		return 25
	}
}

func validate(p Profile) error {
	if strings.TrimSpace(p.Goal) == "" {
		return fmt.Errorf("goal must not be empty")
	}
	if len([]rune(p.Goal)) > 120 {
		return fmt.Errorf("goal must be at most 120 characters")
	}
	if p.Weeks < 2 || p.Weeks > 12 {
		return fmt.Errorf("weeks must be between 2 and 12, got %d", p.Weeks)
	}
	if p.MinutesPerDay < 5 || p.MinutesPerDay > 120 {
		return fmt.Errorf("minutes_per_day must be between 5 and 120, got %d", p.MinutesPerDay)
	}
	if p.StartVolumePct < 30 || p.StartVolumePct > 100 {
		return fmt.Errorf("start_volume_pct must be between 30 and 100, got %d", p.StartVolumePct)
	}
	if p.TargetVolumePct < 5 || p.TargetVolumePct > 100 {
		return fmt.Errorf("target_volume_pct must be between 5 and 100, got %d", p.TargetVolumePct)
	}
	if p.TargetVolumePct >= p.StartVolumePct {
		return fmt.Errorf("target_volume_pct (%d) must be lower than start_volume_pct (%d): the plan only steps volume down, never up", p.TargetVolumePct, p.StartVolumePct)
	}
	if len(p.Focus) == 0 {
		return fmt.Errorf("focus must list at least one code (%s)", strings.Join(FocusCodes(), ", "))
	}
	seen := map[string]bool{}
	for _, code := range p.Focus {
		if _, ok := validFocus[code]; !ok {
			return fmt.Errorf("unknown focus code %q (valid: %s)", code, strings.Join(FocusCodes(), ", "))
		}
		if seen[code] {
			return fmt.Errorf("duplicate focus code %q", code)
		}
		seen[code] = true
	}
	return nil
}

// BuildPlan interpolates a descending weekly volume cap from start to
// target (week 1 = start, last week = target, never rising), splits the
// daily minutes into listening blocks with quiet pauses, rotates focus
// tasks week by week and marks a milestone every 4 weeks.
func BuildPlan(p Profile) (Plan, error) {
	if err := validate(p); err != nil {
		return Plan{}, err
	}
	breakEvery := BreakEveryMin(p.MinutesPerDay)
	blocks := (p.MinutesPerDay + breakEvery - 1) / breakEvery
	plan := Plan{Agent: "ara1144", Date: "2026-12-17", Goal: strings.TrimSpace(p.Goal), Disclaimer: Disclaimer}
	prevCap := p.StartVolumePct
	for w := 1; w <= p.Weeks; w++ {
		frac := float64(w-1) / float64(p.Weeks-1)
		capPct := int(math.Round(float64(p.StartVolumePct) + float64(p.TargetVolumePct-p.StartVolumePct)*frac))
		if capPct > prevCap { // rounding guard: the cap never rises
			capPct = prevCap
		}
		if capPct < p.TargetVolumePct {
			capPct = p.TargetVolumePct
		}
		prevCap = capPct
		// Rotate up to 3 focus tasks per week, wrapping around the list.
		n := 3
		if len(p.Focus) < n {
			n = len(p.Focus)
		}
		tasks := make([]string, 0, n)
		for i := 0; i < n; i++ {
			tasks = append(tasks, p.Focus[(w-1+i)%len(p.Focus)])
		}
		wp := WeekPlan{
			Week: w, VolumeCapPct: capPct,
			ListeningBlockMin: breakEvery, BreakEveryMin: breakEvery, BreakMin: 5,
			BlocksPerDay: blocks, PausesPerDay: blocks - 1,
			MinutesPerDay: p.MinutesPerDay, Tasks: tasks,
		}
		if w%4 == 0 {
			wp.Milestone = true
			wp.MilestoneCode = fmt.Sprintf("milestone_week_%d", w)
		}
		plan.Weeks = append(plan.Weeks, wp)
	}
	plan.Summary = Summary{
		TotalSessions:    p.Weeks * 7,
		TotalMinutes:     p.Weeks * 7 * p.MinutesPerDay,
		TotalDropPct:     p.StartVolumePct - p.TargetVolumePct,
		AvgWeeklyDropPct: round2(float64(p.StartVolumePct-p.TargetVolumePct) / float64(p.Weeks-1)),
		StartVolumePct:   p.StartVolumePct,
		TargetVolumePct:  p.TargetVolumePct,
		BreakEveryMin:    breakEvery,
		BlocksPerDay:     blocks,
	}
	for _, code := range p.Focus {
		plan.SafetyNotes = append(plan.SafetyNotes, SafetyNote{Code: code, Note: validFocus[code]})
	}
	return plan, nil
}

// DemoProfile is the fixed fictional profile behind the deterministic demo.
func DemoProfile() Profile {
	return Profile{
		Goal: "Listen comfortably at a lower volume", Weeks: 8, MinutesPerDay: 45,
		StartVolumePct: 80, TargetVolumePct: 50,
		Focus: []string{"lower_volume_step", "quiet_breaks", "caption_practice", "diary_review"},
	}
}
