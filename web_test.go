package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1496"`) || !strings.Contains(rec.Body.String(), `"porta":14960`) {
		t.Fatal(rec.Body.String())
	}
}

func TestDemoAndPlan(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if !strings.Contains(rec.Body.String(), "Jezero Delta Front") || !strings.Contains(rec.Body.String(), `"sealed_pct":75`) {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	body := `{"capacity_g":20,"tubes":[{"id":"T-9","site":"X","mass_g":25,"sealed":false,"temp_c":0,"priority":1}]}`
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/plan", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"over_capacity":true`) || !strings.Contains(rec.Body.String(), `"blocked"`) {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/plan", strings.NewReader("{bad")))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("bad json should 400")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/plan", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatal("GET plan should 405")
	}
}
