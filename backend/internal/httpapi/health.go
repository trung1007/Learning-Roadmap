package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
)

type Readiness struct {
	SupabaseConfigured bool
	SchemaVerified     bool
	CurriculumValid    bool
	AIStatus           string
}

func (r Readiness) Ready() bool { return r.SupabaseConfigured && r.SchemaVerified && r.CurriculumValid }

func HealthHandler(readiness func() Readiness) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": map[string]string{"code": "METHOD_NOT_ALLOWED", "message": "Only GET is supported."}})
			return
		}
		r := readiness()
		status := "not_ready"
		code := http.StatusServiceUnavailable
		if r.Ready() { status, code = "ready", http.StatusOK }
		writeJSON(w, code, map[string]any{
			"status": status,
			"dependencies": map[string]any{
				"supabase":     state(r.SupabaseConfigured),
				"schema":       state(r.SchemaVerified),
				"curriculum":   state(r.CurriculumValid),
				"ai":           r.AIStatus,
			},
		})
	}
}

func LocalAccess(next http.Handler, expectedHost, expectedOrigin string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != expectedHost {
			writeJSON(w, http.StatusMisdirectedRequest, map[string]any{"error": map[string]string{"code": "INVALID_HOST", "message": "Use the configured localhost address."}})
			return
		}
		if origin := strings.TrimSpace(r.Header.Get("Origin")); origin != "" && origin != expectedOrigin {
			writeJSON(w, http.StatusForbidden, map[string]any{"error": map[string]string{"code": "INVALID_ORIGIN", "message": "This origin is not allowed."}})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func state(ok bool) string { if ok { return "ready" }; return "not_ready" }

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
