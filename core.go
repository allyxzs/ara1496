package main

import (
	"fmt"
	"math"
	"sort"
)

// Tube is one cached Mars sample tube in the return chain.
type Tube struct {
	ID       string  `json:"id"`
	Site     string  `json:"site"`
	MassG    float64 `json:"mass_g"`
	Sealed   bool    `json:"sealed"`
	TempC    float64 `json:"temp_c"`
	Priority int     `json:"priority"` // 1 (low) .. 5 (highest)
}

// PlanRequest is the planner input. TempLimitC defaults to -20 when zero:
// an illustrative cold-chain ceiling, not an official requirement.
type PlanRequest struct {
	CapacityG  float64 `json:"capacity_g"`
	TempLimitC float64 `json:"temp_limit_c,omitempty"`
	Tubes      []Tube  `json:"tubes"`
}

type TubeReport struct {
	ID       string   `json:"id"`
	Site     string   `json:"site"`
	MassG    float64  `json:"mass_g"`
	Sealed   bool     `json:"sealed"`
	TempC    float64  `json:"temp_c"`
	Priority int      `json:"priority"`
	Status   string   `json:"status"` // ready|attention|blocked
	Flags    []string `json:"flags"`  // unsealed|hot
}

type Alert struct {
	Tube     string `json:"tube"` // tube id, or "" for chain-level alerts
	Code     string `json:"code"` // unsealed|hot|over_capacity
	Severity int    `json:"severity"`
}

type Stage struct {
	Key  string  `json:"key"` // collect|seal|cache|fetch|ascend|return|containment
	Pct  float64 `json:"pct"`
	Done bool    `json:"done"`
}

type Summary struct {
	Agent          string       `json:"agent"`
	Date           string       `json:"date"`
	Count          int          `json:"count"`
	TotalMassG     float64      `json:"total_mass_g"`
	CapacityG      float64      `json:"capacity_g"`
	MassPct        float64      `json:"mass_pct"`
	RemainingG     float64      `json:"remaining_g"`
	OverCapacity   bool         `json:"over_capacity"`
	SealedCount    int          `json:"sealed_count"`
	SealedPct      float64      `json:"sealed_pct"`
	ReadyCount     int          `json:"ready_count"`
	TempLimitC     float64      `json:"temp_limit_c"`
	HottestTube    string       `json:"hottest_tube"`
	HottestTempC   float64      `json:"hottest_temp_c"`
	DropCandidates []string     `json:"drop_candidates"`
	Stages         []Stage      `json:"stages"`
	Alerts         []Alert      `json:"alerts"`
	Tubes          []TubeReport `json:"tubes"`
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

// TubeStatus classifies one tube against the cold-chain ceiling.
func TubeStatus(t Tube, tempLimit float64) (string, []string) {
	flags := []string{}
	if !t.Sealed {
		flags = append(flags, "unsealed")
	}
	if t.TempC > tempLimit {
		flags = append(flags, "hot")
	}
	switch {
	case !t.Sealed && t.TempC > tempLimit:
		return "blocked", flags
	case len(flags) > 0:
		return "attention", flags
	default:
		return "ready", flags
	}
}

// Plan evaluates the whole sample-return chain: mass budget, sealing,
// cold chain, containment alerts, stage progress and, when over capacity,
// which low-priority tubes to leave behind first.
func Plan(req PlanRequest) (Summary, error) {
	if len(req.Tubes) == 0 {
		return Summary{}, fmt.Errorf("no tubes")
	}
	if req.CapacityG <= 0 {
		return Summary{}, fmt.Errorf("capacity_g must be positive")
	}
	limit := req.TempLimitC
	if limit == 0 {
		limit = -20
	}
	s := Summary{Agent: "ara1496", Date: "2026-12-18", Count: len(req.Tubes),
		CapacityG: req.CapacityG, TempLimitC: limit,
		DropCandidates: []string{}, Alerts: []Alert{}}
	seen := map[string]bool{}
	s.HottestTempC = -1e9
	for _, t := range req.Tubes {
		if t.ID == "" || t.Site == "" {
			return Summary{}, fmt.Errorf("tube without id or site")
		}
		if seen[t.ID] {
			return Summary{}, fmt.Errorf("duplicate tube id %s", t.ID)
		}
		seen[t.ID] = true
		if t.MassG <= 0 || t.MassG > 1000 {
			return Summary{}, fmt.Errorf("mass_g out of range in %s", t.ID)
		}
		if t.Priority < 1 || t.Priority > 5 {
			return Summary{}, fmt.Errorf("priority must be 1..5 in %s", t.ID)
		}
		if t.TempC < -120 || t.TempC > 60 {
			return Summary{}, fmt.Errorf("temp_c out of range in %s", t.ID)
		}
		status, flags := TubeStatus(t, limit)
		s.Tubes = append(s.Tubes, TubeReport{ID: t.ID, Site: t.Site, MassG: t.MassG,
			Sealed: t.Sealed, TempC: t.TempC, Priority: t.Priority, Status: status, Flags: flags})
		s.TotalMassG += t.MassG
		if t.Sealed {
			s.SealedCount++
		}
		if status == "ready" {
			s.ReadyCount++
		}
		for _, f := range flags {
			sev := 1
			if status == "blocked" {
				sev = 2
			}
			s.Alerts = append(s.Alerts, Alert{Tube: t.ID, Code: f, Severity: sev})
		}
		if t.TempC > s.HottestTempC {
			s.HottestTempC = t.TempC
			s.HottestTube = t.ID
		}
	}
	s.TotalMassG = round2(s.TotalMassG)
	s.MassPct = round2(s.TotalMassG / req.CapacityG * 100)
	s.RemainingG = round2(req.CapacityG - s.TotalMassG)
	s.OverCapacity = s.TotalMassG > req.CapacityG
	s.SealedPct = round2(float64(s.SealedCount) / float64(s.Count) * 100)
	if s.OverCapacity {
		s.Alerts = append(s.Alerts, Alert{Tube: "", Code: "over_capacity", Severity: 3})
		// Leave behind lowest priority first; among equals, unsealed/hot
		// tubes go before ready ones, then the heaviest.
		cands := append([]TubeReport(nil), s.Tubes...)
		sort.SliceStable(cands, func(i, j int) bool {
			if cands[i].Priority != cands[j].Priority {
				return cands[i].Priority < cands[j].Priority
			}
			if len(cands[i].Flags) != len(cands[j].Flags) {
				return len(cands[i].Flags) > len(cands[j].Flags)
			}
			return cands[i].MassG > cands[j].MassG
		})
		excess := s.TotalMassG - req.CapacityG
		for _, c := range cands {
			if excess <= 0 {
				break
			}
			s.DropCandidates = append(s.DropCandidates, c.ID)
			excess -= c.MassG
		}
	}
	sort.SliceStable(s.Alerts, func(i, j int) bool {
		if s.Alerts[i].Severity != s.Alerts[j].Severity {
			return s.Alerts[i].Severity > s.Alerts[j].Severity
		}
		return s.Alerts[i].Tube < s.Alerts[j].Tube
	})
	// Manifest order: highest priority first, then heaviest.
	sort.SliceStable(s.Tubes, func(i, j int) bool {
		if s.Tubes[i].Priority != s.Tubes[j].Priority {
			return s.Tubes[i].Priority > s.Tubes[j].Priority
		}
		return s.Tubes[i].MassG > s.Tubes[j].MassG
	})
	readyPct := round2(float64(s.ReadyCount) / float64(s.Count) * 100)
	fitPct := 100.0
	if s.OverCapacity {
		fitPct = round2(req.CapacityG / s.TotalMassG * 100)
	}
	stage := func(key string, pct float64) Stage {
		return Stage{Key: key, Pct: pct, Done: pct >= 100}
	}
	s.Stages = []Stage{
		stage("collect", 100),
		stage("seal", s.SealedPct),
		stage("cache", readyPct),
		stage("fetch", round2(readyPct*fitPct/100)),
		stage("ascend", round2(readyPct*fitPct/100)),
		stage("return", round2(readyPct*fitPct/100)),
		stage("containment", s.SealedPct),
	}
	return s, nil
}

// DemoRequest is fixed, fictional data (reference date 2026-12-18).
func DemoRequest() PlanRequest {
	return PlanRequest{CapacityG: 180, TempLimitC: -20, Tubes: []Tube{
		{ID: "T-01", Site: "Jezero Delta Front", MassG: 16.4, Sealed: true, TempC: -38, Priority: 5},
		{ID: "T-02", Site: "Jezero Delta Front", MassG: 15.1, Sealed: true, TempC: -41, Priority: 5},
		{ID: "T-03", Site: "Crater Rim Talus", MassG: 18.2, Sealed: true, TempC: -35, Priority: 4},
		{ID: "T-04", Site: "Ancient Lakebed", MassG: 14.6, Sealed: true, TempC: -44, Priority: 4},
		{ID: "T-05", Site: "Carbonate Margin", MassG: 13.8, Sealed: false, TempC: -30, Priority: 3},
		{ID: "T-06", Site: "Basalt Flow Unit", MassG: 17.5, Sealed: true, TempC: -8, Priority: 3},
		{ID: "T-07", Site: "Regolith Blanket", MassG: 11.9, Sealed: true, TempC: -47, Priority: 2},
		{ID: "T-08", Site: "Dune Field Edge", MassG: 12.3, Sealed: false, TempC: -12, Priority: 1},
	}}
}
