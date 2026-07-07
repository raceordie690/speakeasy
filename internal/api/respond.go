package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/jackc/pgx/v5"

	"github.com/raceordie690/speakeasy/internal/physics"
)

const maxBodyBytes = 1 << 20 // 1 MiB

type apiError struct {
	Code    string               `json:"code"`
	Message string               `json:"message"`
	Fields  []physics.FieldError `json:"fields,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]apiError{"error": {Code: code, Message: message}})
}

func writeFieldErrors(w http.ResponseWriter, fields physics.FieldErrors) {
	writeJSON(w, http.StatusUnprocessableEntity, map[string]apiError{
		"error": {Code: "validation", Message: "invalid parameters", Fields: fields},
	})
}

// writeValidation writes err as a 422 when it carries field details,
// otherwise as a generic 422.
func writeValidation(w http.ResponseWriter, err error) {
	var fields physics.FieldErrors
	if errors.As(err, &fields) {
		writeFieldErrors(w, fields)
		return
	}
	writeError(w, http.StatusUnprocessableEntity, "validation", err.Error())
}

func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "bad_json", "invalid JSON body: "+err.Error())
		return false
	}
	if dec.More() {
		writeError(w, http.StatusBadRequest, "bad_json", "unexpected trailing data")
		return false
	}
	_, _ = io.Copy(io.Discard, r.Body)
	return true
}

// storeErr maps store lookup failures to API responses. Returns true if it
// wrote a response (i.e. err was non-nil).
func storeErr(w http.ResponseWriter, err error) bool {
	switch {
	case err == nil:
		return false
	case errors.Is(err, pgx.ErrNoRows):
		writeError(w, http.StatusNotFound, "not_found", "resource not found")
	default:
		writeError(w, http.StatusInternalServerError, "internal", "internal error")
	}
	return true
}
