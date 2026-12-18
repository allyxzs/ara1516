
package main

import (
	"encoding/json"
	"fmt"
	"os"
)

var disclaimers = map[string]string{
	"en": "Educational explainer only — this is not your real credit score, not a credit bureau and not financial or legal advice. Real scores use proprietary models and data held by bureaus; check your official report, dispute errors through official channels and seek qualified advice for debt decisions.",
	"pt": "Apenas explicador educacional — este não é seu score real, não é um birô de crédito e não é aconselhamento financeiro nem jurídico. Scores reais usam modelos proprietários e dados dos birôs; consulte seu relatório oficial, conteste erros pelos canais oficiais e busque orientação qualificada para decisões de dívida.",
	"es": "Solo un explicador educativo: no es tu puntaje real, no es un buró de crédito ni asesoramiento financiero o legal. Los puntajes reales usan modelos propietarios y datos de los burós; consulta tu informe oficial, impugna errores por canales oficiales y busca asesoría calificada para decisiones de deuda.",
}

func main() {
	args := os.Args[1:]
	lang := "en"
	for i := 0; i+1 < len(args); i++ {
		if args[i] == "--lang" {
			lang = args[i+1]
		}
	}
	disclaimer, ok := disclaimers[lang]
	if !ok {
		disclaimer = disclaimers["en"]
	}
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "-V", "version":
		fmt.Println("ara1516 1.0.0")
	case "demo":
		out, _ := json.MarshalIndent(Demo(), "", "  ")
		fmt.Println(string(out))
		fmt.Println("\n" + disclaimer)
	case "score":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1516 score <file.json>")
			os.Exit(1)
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var p Profile
		if err := json.Unmarshal(data, &p); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		res, err := Analyze(p)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		out, _ := json.MarshalIndent(res, "", "  ")
		fmt.Println(string(out))
		fmt.Println("\n" + disclaimer)
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(GraficoSVG()), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			fmt.Println("wrote", args[1])
		} else {
			fmt.Print(GraficoSVG())
		}
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: ara1516 [demo|score <file.json>|grafico [path]|serve|--version] [--lang en|pt|es]")
		os.Exit(1)
	}
}
