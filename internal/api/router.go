package api

import (
	"net/http"
)

// NewRouter builds the full route table. All API routes live under /api/v1.
func NewRouter(d *Deps) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})

	mux.HandleFunc("POST /api/v1/auth/register", d.handleRegister)
	mux.HandleFunc("POST /api/v1/auth/login", d.handleLogin)
	mux.HandleFunc("POST /api/v1/auth/logout", d.handleLogout)
	mux.HandleFunc("GET /api/v1/auth/me", d.requireAuth(d.handleMe))

	// Cross-origin protection rejects forged cross-site mutating requests
	// (complements SameSite=Lax session cookies).
	cop := http.NewCrossOriginProtection()
	var h http.Handler = cop.Handler(mux)
	h = withRecovery(d.Logger, h)
	h = withRequestLog(d.Logger, h)
	return h
}
