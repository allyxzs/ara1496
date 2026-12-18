package main

import (
	"os"
	"strings"
	"testing"
)

func TestTubeStatus(t *testing.T) {
	cases := []struct {
		tube Tube
		want string
	}{
		{Tube{Sealed: true, TempC: -40}, "ready"},
		{Tube{Sealed: false, TempC: -40}, "attention"},
		{Tube{Sealed: true, TempC: -5}, "attention"},
		{Tube{Sealed: false, TempC: -5}, "blocked"},
	}
	for _, c := range cases {
		if s, _ := TubeStatus(c.tube, -20); s != c.want {
			t.Errorf("%+v: %s != %s", c.tube, s, c.want)
		}
	}
}

func TestPlanDemo(t *testing.T) {
	s, err := Plan(DemoRequest())
	if err != nil {
		t.Fatal(err)
	}
	if s.Count != 8 || s.TotalMassG != 119.8 || s.SealedCount != 6 || s.SealedPct != 75 || s.ReadyCount != 5 {
		t.Fatalf("%+v", s)
	}
	if s.OverCapacity || s.RemainingG != 60.2 || s.HottestTube != "T-06" {
		t.Fatalf("budget/hottest: %+v", s)
	}
	// alerts: T-08 unsealed+hot (sev2), T-05 unsealed, T-06 hot
	if len(s.Alerts) != 4 || s.Alerts[0].Severity != 2 {
		t.Fatalf("alerts: %+v", s.Alerts)
	}
	if s.Tubes[0].Priority != 5 || len(s.Stages) != 7 || !s.Stages[0].Done || s.Stages[1].Pct != 75 {
		t.Fatalf("manifest/stages: %+v %+v", s.Tubes[0], s.Stages)
	}
}

func TestPlanOverCapacityDropsLowestPriority(t *testing.T) {
	req := DemoRequest()
	req.CapacityG = 100 // excess 19.8 g: drop T-08 (P1, 12.3) then T-07 (P2, 11.9)
	s, err := Plan(req)
	if err != nil {
		t.Fatal(err)
	}
	if !s.OverCapacity || len(s.DropCandidates) != 2 || s.DropCandidates[0] != "T-08" || s.DropCandidates[1] != "T-07" {
		t.Fatalf("drop: %+v", s.DropCandidates)
	}
	found := false
	for _, a := range s.Alerts {
		if a.Code == "over_capacity" && a.Severity == 3 {
			found = true
		}
	}
	if !found || s.Alerts[0].Code != "over_capacity" {
		t.Fatalf("over_capacity alert: %+v", s.Alerts)
	}
}

func TestPlanErrors(t *testing.T) {
	bad := []PlanRequest{
		{CapacityG: 100},
		{CapacityG: 0, Tubes: DemoRequest().Tubes},
		{CapacityG: 100, Tubes: []Tube{{ID: "A", Site: "x", MassG: -1, Priority: 3, TempC: -30}}},
		{CapacityG: 100, Tubes: []Tube{{ID: "A", Site: "x", MassG: 10, Priority: 9, TempC: -30}}},
		{CapacityG: 100, Tubes: []Tube{
			{ID: "A", Site: "x", MassG: 10, Priority: 3, TempC: -30},
			{ID: "A", Site: "y", MassG: 10, Priority: 3, TempC: -30},
		}},
	}
	for i, req := range bad {
		if _, err := Plan(req); err == nil {
			t.Errorf("case %d should fail", i)
		}
	}
}

func TestChartDeterministic(t *testing.T) {
	a, b := ChartSVG(DemoRequest()), ChartSVG(DemoRequest())
	if a != b || !strings.Contains(a, "T-08") || !strings.Contains(a, "119.8 / 180.0 g") {
		t.Fatal("chart")
	}
}

func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{"en:{", "pt:{", "es:{", "localStorage", "ara1496-lang", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "#fb7185"} {
		if !strings.Contains(pageHTML, needle) {
			t.Errorf("page missing %s", needle)
		}
	}
	// same key set in the three dictionaries: each key appears 3 times as "key:\""
	keys := []string{"title", "subtitle", "chain", "chainhint", "detail", "kpis", "mass", "sealed",
		"ready", "alertsCount", "capacity", "remaining", "alertlist", "try", "tryhint", "plan", "limits",
		"sitelbl", "massg", "temp", "priority", "sealedYes", "sealedNo", "status_ready", "status_attention",
		"status_blocked", "unsealed", "hot", "over_capacity", "noalerts", "drop", "ok", "err",
		"stage_collect", "stage_seal", "stage_cache", "stage_fetch", "stage_ascend", "stage_return", "stage_containment"}
	for _, key := range keys {
		if n := strings.Count(pageHTML, "{"+key+":\"") + strings.Count(pageHTML, ","+key+":\""); n != 3 {
			t.Errorf("key %s appears %d times, want 3", key, n)
		}
	}
}

func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif", "14960"} {
			if !strings.Contains(string(raw), link) {
				t.Errorf("%s missing %s", f, link)
			}
		}
	}
}
