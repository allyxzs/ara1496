package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strings"
)

func printSummary(s Summary, lang string) {
	titles := map[string]string{
		"en": "ARA 1496 — Mars Sample Return Planner (demo, 2026-12-18)",
		"pt": "ARA 1496 — Planejador de Retorno de Amostras de Marte (demo, 2026-12-18)",
		"es": "ARA 1496 — Planificador de Retorno de Muestras de Marte (demo, 2026-12-18)",
	}
	fmt.Println(titles[lang])
	for _, t := range s.Tubes {
		sealed := "sealed"
		if !t.Sealed {
			sealed = "UNSEALED"
		}
		fmt.Printf("- %-5s %-20s %5.1f g  P%d  %6.1f C  %-8s %s", t.ID, t.Site, t.MassG, t.Priority, t.TempC, sealed, t.Status)
		if len(t.Flags) > 0 {
			fmt.Printf("  [%s]", strings.Join(t.Flags, ","))
		}
		fmt.Println()
	}
	fmt.Printf("mass %.1f/%.1f g (%.2f%%, remaining %.1f g) · sealed %d/%d (%.2f%%) · ready %d · hottest %s %.1f C · %d alerts\n",
		s.TotalMassG, s.CapacityG, s.MassPct, s.RemainingG, s.SealedCount, s.Count, s.SealedPct,
		s.ReadyCount, s.HottestTube, s.HottestTempC, len(s.Alerts))
	parts := []string{}
	for _, st := range s.Stages {
		parts = append(parts, fmt.Sprintf("%s %.0f%%", st.Key, math.Round(st.Pct)))
	}
	fmt.Println("chain:", strings.Join(parts, " -> "))
	if len(s.DropCandidates) > 0 {
		fmt.Println("drop candidates:", strings.Join(s.DropCandidates, ", "))
	}
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) {
			if args[i+1] == "pt" || args[i+1] == "es" {
				return args[i+1]
			}
		}
	}
	return "en"
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1496 1.0.0")
	case "demo":
		s, err := Plan(DemoRequest())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "plan", "planejar", "planificar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1496 plan exemplo/tubos.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req PlanRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		s, err := Plan(req)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG(DemoRequest())), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | plan <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
