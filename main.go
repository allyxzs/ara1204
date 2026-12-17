package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
)

func demoText() string {
	r, _ := simulate(demo)
	return fmt.Sprintf("ARA 1204 Sales Simulator — demo (fictional scenario) (2026-12-17)\nNet revenue: %.0f · Profit: %.0f · Margin: %.2f%% · Break-even: %.0f units",
		r.NetRevenue, r.Profit, r.MarginPct, r.BreakEvenUnits)
}

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, pagina)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"ok":true,"agente":"ara1204","porta":%d}`, porta)
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		res, _ := simulate(demo)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(res)
	})
	mux.HandleFunc("/api/simulate", func(w http.ResponseWriter, r *http.Request) {
		var s Scenario
		if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
			w.WriteHeader(400)
			fmt.Fprintf(w, `{"error":%q}`, err.Error())
			return
		}
		res, err := simulate(s)
		w.Header().Set("Content-Type", "application/json")
		if err != nil {
			w.WriteHeader(400)
			fmt.Fprintf(w, `{"error":%q}`, err.Error())
			return
		}
		json.NewEncoder(w).Encode(res)
	})
	return mux
}

func main() {
	var args []string
	for _, a := range os.Args[1:] {
		if !strings.HasPrefix(a, "--lang") {
			args = append(args, a)
		}
	}
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version":
		fmt.Println("ara1204 1.0.0")
	case "demo":
		fmt.Println(demoText())
	case "grafico":
		if len(args) > 1 {
			os.WriteFile(args[1], []byte(graficoSVG()), 0o644)
		} else {
			fmt.Print(graficoSVG())
		}
	case "simulate":
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var s Scenario
		if err := json.Unmarshal(data, &s); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		res, err := simulate(s)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if strings.Contains(strings.Join(os.Args, " "), "--json") {
			out, _ := json.MarshalIndent(res, "", "  ")
			fmt.Println(string(out))
		} else {
			fmt.Printf("Net %.0f · Profit %.0f · Margin %.2f%% · Break-even %.0f units\n",
				res.NetRevenue, res.Profit, res.MarginPct, res.BreakEvenUnits)
		}
	case "serve":
		fmt.Printf("ARA 1204 at http://127.0.0.1:%d\n", porta)
		http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), handler())
	default:
		fmt.Fprintln(os.Stderr, "usage: demo|simulate <file> [--json]|grafico [path]|serve|--version")
		os.Exit(2)
	}
}
