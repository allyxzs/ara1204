package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestDemo(t *testing.T) {
	r, err := simulate(demo)
	if err != nil {
		t.Fatal(err)
	}
	if r.NetRevenue != 86400 || r.Profit != 26488 || r.MarginPct != 30.66 || r.BreakEvenUnits != 203 {
		t.Fatalf("unexpected %+v", r)
	}
	if len(r.Sensitivity) != 5 || r.Sensitivity[0].Profit <= r.Sensitivity[4].Profit {
		t.Fatalf("sensitivity %+v", r.Sensitivity)
	}
}

func TestValidationAndGrafico(t *testing.T) {
	if _, err := simulate(Scenario{Price: 0}); err == nil {
		t.Fatal("expected error")
	}
	if graficoSVG() != graficoSVG() || !strings.Contains(graficoSVG(), "ARA 1204") {
		t.Fatal("grafico")
	}
}

func TestTrilingual(t *testing.T) {
	m := regexp.MustCompile(`(?s)const I18N = (\{.*?\});\nlet lang`).FindStringSubmatch(pagina)
	if m == nil {
		t.Fatal("no I18N")
	}
	var i18n map[string]map[string]string
	if err := json.Unmarshal([]byte(m[1]), &i18n); err != nil {
		t.Fatal(err)
	}
	if len(i18n["en"]) != len(i18n["pt"]) || len(i18n["en"]) != len(i18n["es"]) {
		t.Fatalf("key counts %d %d %d", len(i18n["en"]), len(i18n["pt"]), len(i18n["es"]))
	}
	for k := range i18n["en"] {
		if _, ok := i18n["pt"][k]; !ok {
			t.Fatalf("pt missing %s", k)
		}
		if _, ok := i18n["es"][k]; !ok {
			t.Fatalf("es missing %s", k)
		}
	}
	if !strings.Contains(pagina, `data-lang="pt"`) || !strings.Contains(pagina, `localStorage.getItem("ara1204-lang") || "en"`) {
		t.Fatal("selector/localStorage")
	}
}

func TestReadmesAndHealth(t *testing.T) {
	en, _ := os.ReadFile("README.md")
	if !strings.Contains(string(en), "README.pt-BR.md") || !strings.Contains(string(en), "README.es.md") || !strings.Contains(string(en), "assets/demo.gif") {
		t.Fatal("readme links")
	}
	for _, f := range []string{"README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil || !strings.Contains(string(b), "README.md") {
			t.Fatal(f)
		}
	}
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if !strings.Contains(rec.Body.String(), `"agente":"ara1204"`) {
		t.Fatal(rec.Body.String())
	}
}
