package api

import (
	"context"
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/raceordie690/speakeasy/internal/assistant"
	"github.com/raceordie690/speakeasy/internal/store"
)

const (
	maxDatasheetBytes = 32 << 20 // Claude's request ceiling for PDFs
	extractTimeout    = 4 * time.Minute
	chatTimeout       = 2 * time.Minute
)

// requireAssistant answers 503 when no ANTHROPIC_API_KEY was configured.
func (d *Deps) requireAssistant(w http.ResponseWriter) bool {
	if d.Assistant == nil {
		writeError(w, http.StatusServiceUnavailable, "assistant_unconfigured",
			"the design assistant is not configured on this server (ANTHROPIC_API_KEY missing)")
		return false
	}
	return true
}

func (d *Deps) handleAssistantStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]bool{"configured": d.Assistant != nil})
}

// handleExtract accepts a datasheet as multipart PDF upload (field "file") or
// JSON {"url": ...}, runs Claude extraction, persists the document and
// extraction record, and returns the draft for field-by-field review.
func (d *Deps) handleExtract(w http.ResponseWriter, r *http.Request) {
	if !d.requireAssistant(w) {
		return
	}
	user := currentUser(r)

	var doc assistant.Document
	var filename string
	contentType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	switch {
	case strings.HasPrefix(contentType, "multipart/"):
		r.Body = http.MaxBytesReader(w, r.Body, maxDatasheetBytes)
		file, header, err := r.FormFile("file")
		if err != nil {
			writeError(w, http.StatusBadRequest, "bad_upload", "expected a PDF in the \"file\" field")
			return
		}
		defer file.Close()
		data, err := io.ReadAll(file)
		if err != nil {
			writeError(w, http.StatusBadRequest, "bad_upload", "could not read upload")
			return
		}
		if !strings.HasPrefix(string(data[:min(5, len(data))]), "%PDF-") {
			writeError(w, http.StatusUnprocessableEntity, "validation", "only PDF datasheets are supported")
			return
		}
		doc.PDF = data
		filename = header.Filename
	default:
		var req struct {
			URL string `json:"url"`
		}
		if !readJSON(w, r, &req) {
			return
		}
		u, err := url.Parse(strings.TrimSpace(req.URL))
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			writeError(w, http.StatusUnprocessableEntity, "validation", "url must be a valid http(s) address")
			return
		}
		doc.URL = u.String()
	}

	docID, err := d.Store.CreateDocument(r.Context(), store.CreateDocumentParams{
		OwnerID: user.ID, Filename: filename, SourceUrl: doc.URL,
		Content: doc.PDF, SizeBytes: int64(len(doc.PDF)),
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "internal error")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), extractTimeout)
	defer cancel()
	draft, extractErr := d.Assistant.ExtractDriver(ctx, doc)

	rec := store.CreateExtractionParams{
		OwnerID:    user.ID,
		DocumentID: uuid.NullUUID{UUID: docID, Valid: true},
	}
	if extractErr != nil {
		rec.Status, rec.Error = "failed", extractErr.Error()
	} else {
		rec.Status = "succeeded"
		rec.Draft, _ = json.Marshal(draft)
	}
	extractionID, err := d.Store.CreateExtraction(r.Context(), rec)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "internal error")
		return
	}

	if extractErr != nil {
		d.Logger.Warn("extraction failed", "error", extractErr)
		writeError(w, http.StatusBadGateway, "extraction_failed",
			"datasheet extraction failed: "+extractErr.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"extraction_id": extractionID.String(),
		"draft":         draft,
	})
}

// handleAssistantChat relays a design-tradeoff conversation, grounding the
// reply in the design context the frontend supplies.
func (d *Deps) handleAssistantChat(w http.ResponseWriter, r *http.Request) {
	if !d.requireAssistant(w) {
		return
	}
	var req struct {
		Messages      []assistant.ChatMessage `json:"messages"`
		DesignContext json.RawMessage         `json:"design_context"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if len(req.Messages) == 0 || len(req.Messages) > 40 {
		writeError(w, http.StatusUnprocessableEntity, "validation", "messages must contain 1 to 40 turns")
		return
	}
	for _, m := range req.Messages {
		if m.Role != "user" && m.Role != "assistant" {
			writeError(w, http.StatusUnprocessableEntity, "validation", "message roles must be user or assistant")
			return
		}
		if len(m.Content) == 0 || len(m.Content) > 8000 {
			writeError(w, http.StatusUnprocessableEntity, "validation", "message content must be 1 to 8000 characters")
			return
		}
	}

	ctx, cancel := context.WithTimeout(r.Context(), chatTimeout)
	defer cancel()
	reply, err := d.Assistant.Chat(ctx, assistant.ChatRequest{
		Messages: req.Messages, DesignContext: req.DesignContext,
	})
	if err != nil {
		d.Logger.Warn("assistant chat failed", "error", err)
		writeError(w, http.StatusBadGateway, "chat_failed", "the assistant is unavailable right now")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"reply": reply})
}
