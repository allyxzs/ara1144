package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

var cliText = map[string]map[string]string{
	"en": {
		"title": "ARA 1144 — Hearing Plan (demo, 2026-12-17)", "titlePlan": "ARA 1144 — Hearing Plan",
		"goal": "goal", "week": "week", "cap": "cap", "block": "block", "pause": "quiet pause",
		"every": "every", "min": "min", "milestone": "MILESTONE: review the diary and confirm the cap feels comfortable before stepping down",
		"summary": "sessions", "minutes": "total minutes", "drop": "avg weekly drop",
		"safety": "Safety notes", "limits": Disclaimer,
	},
	"pt": {
		"title": "ARA 1144 — Plano de Audição (demo, 2026-12-17)", "titlePlan": "ARA 1144 — Plano de Audição",
		"goal": "objetivo", "week": "semana", "cap": "teto", "block": "bloco", "pause": "pausa silenciosa",
		"every": "a cada", "min": "min", "milestone": "MARCO: revise o diário e confirme que o teto está confortável antes de baixar mais",
		"summary": "sessões", "minutes": "minutos totais", "drop": "queda semanal média",
		"safety": "Notas de segurança",
		"limits": "Apenas um organizador de hábitos — não é aconselhamento médico, diagnóstico nem tratamento, e não substitui otorrino, fonoaudiólogo ou audiologista. Perda auditiva súbita: procure atendimento profissional com urgência, no mesmo dia. Zumbido persistente: procure um profissional. Nunca aumente o volume nem a exposição a ruído para compensar.",
	},
	"es": {
		"title": "ARA 1144 — Plan Auditivo (demo, 2026-12-17)", "titlePlan": "ARA 1144 — Plan Auditivo",
		"goal": "objetivo", "week": "semana", "cap": "techo", "block": "bloque", "pause": "pausa silenciosa",
		"every": "cada", "min": "min", "milestone": "HITO: revisa el diario y confirma que el techo resulta cómodo antes de bajar más",
		"summary": "sesiones", "minutes": "minutos totales", "drop": "bajada semanal media",
		"safety": "Notas de seguridad",
		"limits": "Solo un organizador de hábitos — no es consejo médico, diagnóstico ni tratamiento, y no sustituye a un otorrino, logopeda o audiólogo. Pérdida auditiva súbita: busca atención profesional con urgencia, el mismo día. Zumbido persistente: consulta a un profesional. Nunca subas el volumen ni la exposición al ruido para compensar.",
	},
}

func printPlan(plan Plan, lang string, demo bool) {
	t := cliText[lang]
	if demo {
		fmt.Println(t["title"])
	} else {
		fmt.Println(t["titlePlan"])
	}
	fmt.Printf("%s: %s\n", t["goal"], plan.Goal)
	for _, w := range plan.Weeks {
		line := fmt.Sprintf("- %s %2d  %s %3d%%  %s %d %s · %s %d %s %s %d %s  [%s]",
			t["week"], w.Week, t["cap"], w.VolumeCapPct, t["block"], w.ListeningBlockMin, t["min"],
			t["pause"], w.BreakMin, t["min"], t["every"], w.BreakEveryMin, t["min"], strings.Join(w.Tasks, ", "))
		if w.Milestone {
			line += "  ★ " + t["milestone"]
		}
		fmt.Println(line)
	}
	fmt.Printf("%d %s · %d %s · %s %.2f%%\n", plan.Summary.TotalSessions, t["summary"],
		plan.Summary.TotalMinutes, t["minutes"], t["drop"], plan.Summary.AvgWeeklyDropPct)
	fmt.Println(t["safety"] + ":")
	for _, n := range plan.SafetyNotes {
		fmt.Printf("  %s: %s\n", n.Code, n.Note)
	}
	fmt.Println(t["limits"])
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) && (args[i+1] == "pt" || args[i+1] == "es") {
			return args[i+1]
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
		fmt.Println("ara1144 1.0.0")
	case "demo":
		plan, err := BuildPlan(DemoProfile())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printPlan(plan, lang, true)
	case "plan", "plano":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1144 plan exemplo/plano.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var p Profile
		if err := json.Unmarshal(raw, &p); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		plan, err := BuildPlan(p)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printPlan(plan, lang, false)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		plan, err := BuildPlan(DemoProfile())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if err := os.WriteFile(out, []byte(ChartSVG(plan)), 0o644); err != nil {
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
		fmt.Fprintln(os.Stderr, "commands: demo | plan <file.json> (plano) | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
