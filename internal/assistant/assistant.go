// Package assistant integrates the Claude API for datasheet parameter
// extraction and design-tradeoff discussion. All Anthropic access stays
// server-side; the frontend only sees drafts and chat replies.
package assistant

import (
	"context"
	"encoding/json"
)

// DriverDraft is an extracted-but-unsaved driver record. Values use the same
// datasheet units as the drivers API (Hz, Ω, mH, L, cm², mm). Zero values
// mean "not found in the document" — the review UI highlights them.
type DriverDraft struct {
	Name         string  `json:"name"`
	Manufacturer string  `json:"manufacturer"`
	FsHz         float64 `json:"fs_hz"`
	Qes          float64 `json:"qes"`
	Qms          float64 `json:"qms"`
	VasL         float64 `json:"vas_l"`
	ReOhm        float64 `json:"re_ohm"`
	LeMh         float64 `json:"le_mh"`
	SdCm2        float64 `json:"sd_cm2"`
	XmaxMm       float64 `json:"xmax_mm"`
	ZnomOhm      float64 `json:"znom_ohm"`
	PeW          float64 `json:"pe_w"`
	// Citations maps a field name (e.g. "fs_hz") to the 1-indexed datasheet
	// page the value was read from.
	Citations map[string]int `json:"citations"`
	// Notes carries caveats the model wants the reviewer to see (unit
	// ambiguities, multiple variants on one sheet, derived values).
	Notes string `json:"notes"`
	// NotADatasheet is set when the document doesn't describe a driver.
	NotADatasheet bool `json:"not_a_datasheet"`
}

// Document is a datasheet source: either raw PDF bytes or a URL Claude
// fetches itself.
type Document struct {
	PDF []byte
	URL string
}

// ChatMessage is one turn of the design-assistant conversation.
type ChatMessage struct {
	Role    string `json:"role"` // "user" or "assistant"
	Content string `json:"content"`
}

// ChatRequest carries the transcript plus the design state the reply should
// be grounded in (driver params, box spec, simulation summary as JSON).
type ChatRequest struct {
	Messages      []ChatMessage
	DesignContext json.RawMessage
}

// Client is the surface the API layer depends on; the production
// implementation wraps the Anthropic SDK, tests inject fakes.
type Client interface {
	ExtractDriver(ctx context.Context, doc Document) (*DriverDraft, error)
	Chat(ctx context.Context, req ChatRequest) (string, error)
}
