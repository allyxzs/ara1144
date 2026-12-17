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
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1144"`) || !strings.Contains(rec.Body.String(), `"porta":11440`) {
		t.Fatal(rec.Body.String())
	}
}

func TestDemoAndPlan(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if !strings.Contains(rec.Body.String(), `"volume_cap_pct":80`) || !strings.Contains(rec.Body.String(), "not medical advice") {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	body := `{"goal":"x","weeks":4,"minutes_per_day":30,"start_volume_pct":70,"target_volume_pct":55,"focus":["noise_check"]}`
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/plan", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"milestone":true`) {
		t.Fatal(rec.Body.String())
	}
	for _, bad := range []string{"{bad", `{"goal":"x","weeks":4,"minutes_per_day":30,"start_volume_pct":50,"target_volume_pct":60,"focus":["noise_check"]}`} {
		rec = httptest.NewRecorder()
		handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/plan", strings.NewReader(bad)))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("bad input should 400: %s", bad)
		}
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/plan", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatal("GET /api/plan should 405")
	}
}

func TestPageServed(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "ARA 1144") {
		t.Fatal("page")
	}
}
