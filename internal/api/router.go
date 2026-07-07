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

	var h http.Handler = mux
	h = withRecovery(d.Logger, h)
	h = withRequestLog(d.Logger, h)
	return h
}
