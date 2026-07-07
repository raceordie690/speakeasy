package api

import (
	"net/http"

	"github.com/raceordie690/speakeasy/internal/webdist"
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

	mux.HandleFunc("GET /api/v1/projects", d.requireAuth(d.handleListProjects))
	mux.HandleFunc("POST /api/v1/projects", d.requireAuth(d.handleCreateProject))
	mux.HandleFunc("GET /api/v1/projects/{id}", d.requireAuth(d.handleGetProject))
	mux.HandleFunc("PATCH /api/v1/projects/{id}", d.requireAuth(d.handleUpdateProject))
	mux.HandleFunc("DELETE /api/v1/projects/{id}", d.requireAuth(d.handleDeleteProject))

	mux.HandleFunc("GET /api/v1/drivers", d.requireAuth(d.handleListDrivers))
	mux.HandleFunc("POST /api/v1/drivers", d.requireAuth(d.handleCreateDriver))
	mux.HandleFunc("GET /api/v1/drivers/{id}", d.requireAuth(d.handleGetDriver))
	mux.HandleFunc("PATCH /api/v1/drivers/{id}", d.requireAuth(d.handleUpdateDriver))
	mux.HandleFunc("DELETE /api/v1/drivers/{id}", d.requireAuth(d.handleDeleteDriver))

	mux.HandleFunc("GET /api/v1/projects/{id}/designs", d.requireAuth(d.handleListDesigns))
	mux.HandleFunc("POST /api/v1/projects/{id}/designs", d.requireAuth(d.handleCreateDesign))
	mux.HandleFunc("GET /api/v1/designs/{id}", d.requireAuth(d.handleGetDesign))
	mux.HandleFunc("PATCH /api/v1/designs/{id}", d.requireAuth(d.handleUpdateDesign))
	mux.HandleFunc("DELETE /api/v1/designs/{id}", d.requireAuth(d.handleDeleteDesign))
	mux.HandleFunc("POST /api/v1/designs/{id}/finalize", d.requireAuth(d.handleFinalizeDesign))

	mux.HandleFunc("GET /api/v1/designs/{id}/variations", d.requireAuth(d.handleListVariations))
	mux.HandleFunc("POST /api/v1/designs/{id}/variations", d.requireAuth(d.handleCreateVariation))
	mux.HandleFunc("PATCH /api/v1/variations/{id}", d.requireAuth(d.handleUpdateVariation))
	mux.HandleFunc("DELETE /api/v1/variations/{id}", d.requireAuth(d.handleDeleteVariation))
	mux.HandleFunc("POST /api/v1/variations/{id}/restore", d.requireAuth(d.handleRestoreVariation))

	mux.HandleFunc("POST /api/v1/simulate", d.requireAuth(d.handleSimulate))
	mux.HandleFunc("POST /api/v1/compare", d.requireAuth(d.handleCompare))
	mux.HandleFunc("POST /api/v1/suggest", d.requireAuth(d.handleSuggest))

	mux.HandleFunc("POST /api/v1/drivers/{id}/measurements", d.requireAuth(d.handleUploadMeasurement))
	mux.HandleFunc("GET /api/v1/measurements", d.requireAuth(d.handleListMeasurements))
	mux.HandleFunc("DELETE /api/v1/measurements/{id}", d.requireAuth(d.handleDeleteMeasurement))

	mux.HandleFunc("GET /api/v1/projects/{id}/xovers", d.requireAuth(d.handleListXovers))
	mux.HandleFunc("POST /api/v1/projects/{id}/xovers", d.requireAuth(d.handleCreateXover))
	mux.HandleFunc("GET /api/v1/xovers/{id}", d.requireAuth(d.handleGetXover))
	mux.HandleFunc("PATCH /api/v1/xovers/{id}", d.requireAuth(d.handleUpdateXover))
	mux.HandleFunc("DELETE /api/v1/xovers/{id}", d.requireAuth(d.handleDeleteXover))
	mux.HandleFunc("POST /api/v1/xover/simulate", d.requireAuth(d.handleXoverSimulate))
	mux.HandleFunc("POST /api/v1/xover/generate", d.requireAuth(d.handleXoverGenerate))

	mux.HandleFunc("GET /api/v1/assistant/status", d.requireAuth(d.handleAssistantStatus))
	mux.HandleFunc("POST /api/v1/assistant/extract", d.requireAuth(d.handleExtract))
	mux.HandleFunc("POST /api/v1/assistant/chat", d.requireAuth(d.handleAssistantChat))

	mux.HandleFunc("GET /api/v1/projects/{id}/comparisons", d.requireAuth(d.handleListComparisons))
	mux.HandleFunc("POST /api/v1/projects/{id}/comparisons", d.requireAuth(d.handleCreateComparison))
	mux.HandleFunc("GET /api/v1/comparisons/{id}", d.requireAuth(d.handleGetComparison))
	mux.HandleFunc("PATCH /api/v1/comparisons/{id}", d.requireAuth(d.handleUpdateComparison))
	mux.HandleFunc("DELETE /api/v1/comparisons/{id}", d.requireAuth(d.handleDeleteComparison))

	if spa := webdist.Handler(); spa != nil {
		mux.Handle("/", spa)
	}

	// Cross-origin protection rejects forged cross-site mutating requests
	// (complements SameSite=Lax session cookies).
	cop := http.NewCrossOriginProtection()
	var h http.Handler = cop.Handler(mux)
	h = withRecovery(d.Logger, h)
	h = withRequestLog(d.Logger, h)
	return h
}
