package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthNotReadyUntilAllDependenciesVerified(t *testing.T) {
	h := HealthHandler(func() Readiness { return Readiness{SupabaseConfigured: true, CurriculumValid: true, AIStatus: "disabled"} })
	r := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusServiceUnavailable { t.Fatalf("status = %d, want 503", w.Code) }
	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil { t.Fatal(err) }
	if body["status"] != "not_ready" { t.Fatalf("status body = %v", body["status"]) }
}

func TestLocalAccessRejectsHostAndOrigin(t *testing.T) {
	h := LocalAccess(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }), "127.0.0.1:8080", "http://127.0.0.1:3000")
	for _, tc := range []struct{ host, origin string; want int }{
		{"localhost:8080", "", http.StatusMisdirectedRequest},
		{"127.0.0.1:8080", "http://localhost:3000", http.StatusForbidden},
		{"127.0.0.1:8080", "http://127.0.0.1:3000", http.StatusNoContent},
	} {
		r := httptest.NewRequest(http.MethodGet, "/health", nil)
		r.Host = tc.host
		r.Header.Set("Origin", tc.origin)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.want { t.Errorf("host %q origin %q: status = %d, want %d", tc.host, tc.origin, w.Code, tc.want) }
	}
}
