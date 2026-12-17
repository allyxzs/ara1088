package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

func get(path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
	return rec
}

func TestHealthEDemo(t *testing.T) {
	if r := get("/api/health"); r.Code != 200 || !strings.Contains(r.Body.String(), `"porta":10880`) {
		t.Fatalf("health: %d %s", r.Code, r.Body)
	}
	if r := get("/api/demo"); r.Code != 200 || !strings.Contains(r.Body.String(), `"segments"`) {
		t.Fatalf("demo: %d", r.Code)
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/assess",
		strings.NewReader(`[{"name":"A","outages":1,"exposed_wiring":0,"vandalism":0,"age_years":5,"foot_traffic":5}]`))
	handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"risk"`) {
		t.Fatalf("assess: %d %s", rec.Code, rec.Body)
	}
}

func chaves(bloco string) []string {
	re := regexp.MustCompile(`(?m)^\s*"([a-zA-Z0-9_]+)":`)
	var out []string
	for _, m := range re.FindAllStringSubmatch(bloco, -1) {
		out = append(out, m[1])
	}
	sort.Strings(out)
	return out
}

func TestTrilinguem(t *testing.T) {
	partes := strings.Split(paginaHTML, `"en": {`)
	en := chaves(strings.Split(partes[1], "\n \"pt\":")[0])
	pt := chaves(strings.Split(strings.Split(paginaHTML, `"pt": {`)[1], "\n \"es\":")[0])
	es := chaves(strings.Split(strings.Split(paginaHTML, `"es": {`)[1], "\n};")[0])
	if len(en) < 20 || strings.Join(en, ",") != strings.Join(pt, ",") ||
		strings.Join(en, ",") != strings.Join(es, ",") {
		t.Fatalf("chaves divergem: en=%v pt=%v es=%v", en, pt, es)
	}
	for _, s := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		"localStorage", "ara1088-lang"} {
		if !strings.Contains(paginaHTML, s) {
			t.Fatalf("página sem %s", s)
		}
	}
	readme, err := os.ReadFile("README.md")
	if err != nil || !strings.Contains(string(readme), "README.pt-BR.md") ||
		!strings.Contains(string(readme), "README.es.md") {
		t.Fatal("README.md sem links trilíngues")
	}
	for _, f := range []string{"README.pt-BR.md", "README.es.md"} {
		if _, err := os.Stat(f); err != nil {
			t.Fatal(f)
		}
	}
}
