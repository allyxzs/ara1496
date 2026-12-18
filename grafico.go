package main

import (
	"fmt"
	"sort"
	"strings"
)

// ChartSVG renders tube mass bars (manifest order) plus the total-vs-capacity
// budget bar, deterministic byte-for-byte.
func ChartSVG(req PlanRequest) string {
	s, err := Plan(req)
	if err != nil {
		return "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 880 120\"></svg>\n"
	}
	tubes := append([]TubeReport(nil), s.Tubes...)
	sort.SliceStable(tubes, func(i, j int) bool { return tubes[i].ID < tubes[j].ID })
	colors := map[string]string{"ready": "#fb7185", "attention": "#fbbf24", "blocked": "#ef4444"}
	h := 150 + len(tubes)*46
	var b strings.Builder
	b.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 %d" role="img" aria-label="Mars sample tube mass by tube">`+"\n", h))
	b.WriteString(fmt.Sprintf(`<rect width="880" height="%d" fill="#160a12"/><text x="40" y="46" font-family="monospace" font-size="24" font-weight="700" fill="#fff1f2">ARA 1496 — Sample tube mass (g)</text>`+"\n", h))
	// capacity budget bar: scale 0..capacity -> x 240..800
	bw := s.TotalMassG / s.CapacityG * 560
	if bw > 560 {
		bw = 560
	}
	b.WriteString(fmt.Sprintf(`<text x="40" y="86" font-family="monospace" font-size="16" fill="#fecdd3">TOTAL</text><rect x="240" y="64" width="560" height="30" rx="9" fill="#3f1220"/><rect x="240" y="64" width="%.1f" height="30" rx="9" fill="#fb7185"/><text x="%.1f" y="86" font-family="monospace" font-size="16" font-weight="700" fill="#ffffff">%.1f / %.1f g</text>`+"\n", bw, 252+bw, s.TotalMassG, s.CapacityG))
	for i, t := range tubes {
		y := 116 + i*46
		w := t.MassG / 20 * 560 // scale 0..20 g per tube
		if w > 560 {
			w = 560
		}
		seal := "sealed"
		if !t.Sealed {
			seal = "UNSEALED"
		}
		b.WriteString(fmt.Sprintf(`<text x="40" y="%d" font-family="monospace" font-size="16" fill="#fecdd3">%s P%d</text>`, y+22, t.ID, t.Priority))
		b.WriteString(fmt.Sprintf(`<rect x="240" y="%d" width="%.1f" height="30" rx="15" fill="%s"/>`, y, w, colors[t.Status]))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" font-family="monospace" font-size="15" font-weight="700" fill="#ffffff">%.1f g · %.0f C · %s</text>`+"\n", 252+w, y+21, t.MassG, t.TempC, seal))
	}
	b.WriteString("</svg>\n")
	return b.String()
}
