package main

import (
	"os"
	"strings"
	"testing"
)

func TestDemoPlanDescending(t *testing.T) {
	plan, err := BuildPlan(DemoProfile())
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Weeks) != 8 || plan.Weeks[0].VolumeCapPct != 80 || plan.Weeks[7].VolumeCapPct != 50 {
		t.Fatalf("endpoints: %+v", plan.Weeks)
	}
	for i := 1; i < len(plan.Weeks); i++ {
		if plan.Weeks[i].VolumeCapPct > plan.Weeks[i-1].VolumeCapPct {
			t.Fatalf("cap rose at week %d", i+1)
		}
	}
	if plan.Summary.TotalSessions != 56 || plan.Summary.TotalMinutes != 2520 || plan.Summary.AvgWeeklyDropPct != 4.29 {
		t.Fatalf("summary %+v", plan.Summary)
	}
}

func TestMilestonesAndRotation(t *testing.T) {
	p := DemoProfile()
	p.Weeks = 12
	plan, err := BuildPlan(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range plan.Weeks {
		want := w.Week%4 == 0
		if w.Milestone != want {
			t.Errorf("week %d milestone %v want %v", w.Week, w.Milestone, want)
		}
		if len(w.Tasks) != 3 {
			t.Errorf("week %d tasks %v", w.Week, w.Tasks)
		}
	}
	if plan.Weeks[0].Tasks[0] == plan.Weeks[1].Tasks[0] {
		t.Error("tasks should rotate")
	}
	if len(plan.SafetyNotes) != len(p.Focus) {
		t.Error("one safety note per focus code")
	}
}

func TestBreaksByDuration(t *testing.T) {
	cases := map[int]int{5: 5, 20: 20, 30: 15, 45: 15, 60: 20, 120: 25}
	for min, want := range cases {
		if got := BreakEveryMin(min); got != want {
			t.Errorf("%d min: break every %d, want %d", min, got, want)
		}
	}
	p := DemoProfile()
	p.MinutesPerDay = 120
	plan, _ := BuildPlan(p)
	if plan.Weeks[0].BlocksPerDay != 5 || plan.Weeks[0].PausesPerDay != 4 {
		t.Fatalf("blocks %+v", plan.Weeks[0])
	}
}

func TestValidation(t *testing.T) {
	base := DemoProfile()
	bad := []func(*Profile){
		func(p *Profile) { p.Goal = " " },
		func(p *Profile) { p.Weeks = 1 },
		func(p *Profile) { p.Weeks = 13 },
		func(p *Profile) { p.MinutesPerDay = 4 },
		func(p *Profile) { p.MinutesPerDay = 121 },
		func(p *Profile) { p.StartVolumePct = 29 },
		func(p *Profile) { p.StartVolumePct = 101 },
		func(p *Profile) { p.TargetVolumePct = 80 }, // equal: never up/flat
		func(p *Profile) { p.TargetVolumePct = 90 }, // above start
		func(p *Profile) { p.Focus = nil },
		func(p *Profile) { p.Focus = []string{"louder_please"} },
		func(p *Profile) { p.Focus = []string{"quiet_breaks", "quiet_breaks"} },
	}
	for i, mutate := range bad {
		p := base
		p.Focus = append([]string(nil), base.Focus...)
		mutate(&p)
		if _, err := BuildPlan(p); err == nil {
			t.Errorf("case %d should fail", i)
		}
	}
}

func TestChartDeterministic(t *testing.T) {
	plan, _ := BuildPlan(DemoProfile())
	a, b := ChartSVG(plan), ChartSVG(plan)
	if a != b || !strings.Contains(a, "80%") || !strings.Contains(a, "50%") {
		t.Fatal("chart")
	}
}

func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{"en:{", "pt:{", "es:{", "localStorage", "ara1144-lang", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "flex-wrap", "minmax"} {
		if !strings.Contains(pageHTML, needle) {
			t.Errorf("page missing %s", needle)
		}
	}
	keys := []string{"title", "subtitle", "stair", "stairhint", "indicators", "sessions", "minutes", "drop", "pauseEvery", "safety", "weeklist", "week", "cap", "block", "pause", "milestone", "try", "tryhint", "build", "limits", "ok", "err",
		"quiet_breaks", "lower_volume_step", "caption_practice", "conversation_practice", "noise_check", "diary_review",
		"note_quiet_breaks", "note_lower_volume_step", "note_caption_practice", "note_conversation_practice", "note_noise_check", "note_diary_review"}
	for _, key := range keys {
		if n := strings.Count(pageHTML, "{"+key+":\"") + strings.Count(pageHTML, ","+key+":\""); n != 3 {
			t.Errorf("key %s appears %d times, want 3 (en/pt/es)", key, n)
		}
	}
	// honest health limits in all three languages
	for _, needle := range []string{"not medical advice", "não é aconselhamento médico", "no es consejo médico", "same day", "no mesmo dia", "el mismo día"} {
		if !strings.Contains(pageHTML, needle) {
			t.Errorf("page missing limit text %q", needle)
		}
	}
}

func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, link := range []string{"README.pt-BR.md", "README.es.md", "assets/demo.gif", "assets/print.png", "assets/grafico.svg", "assets/logo.svg"} {
			if !strings.Contains(string(raw), link) {
				t.Errorf("%s missing %s", f, link)
			}
		}
	}
}
