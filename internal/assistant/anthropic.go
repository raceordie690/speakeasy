package assistant

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/anthropics/anthropic-sdk-go"
)

const extractionModel = anthropic.ModelClaudeOpus4_8

// NewFromEnv returns a Claude-backed client, or nil when ANTHROPIC_API_KEY
// is not set (the assistant endpoints then answer 503).
func NewFromEnv() Client {
	if os.Getenv("ANTHROPIC_API_KEY") == "" {
		return nil
	}
	c := anthropic.NewClient()
	return &anthropicClient{client: &c}
}

type anthropicClient struct {
	client *anthropic.Client
}

// extractTool mirrors the drivers table columns; forcing this tool makes the
// response arrive as validated-shape JSON instead of prose.
var extractTool = anthropic.ToolParam{
	Name: "record_driver",
	Description: anthropic.String(
		"Record the Thiele/Small parameters extracted from a loudspeaker driver datasheet."),
	InputSchema: anthropic.ToolInputSchemaParam{
		Properties: map[string]any{
			"name":         map[string]any{"type": "string", "description": "Model name/number of the driver"},
			"manufacturer": map[string]any{"type": "string"},
			"fs_hz":        map[string]any{"type": "number", "description": "Free-air resonance Fs in Hz"},
			"qes":          map[string]any{"type": "number", "description": "Electrical Q"},
			"qms":          map[string]any{"type": "number", "description": "Mechanical Q"},
			"vas_l":        map[string]any{"type": "number", "description": "Equivalent compliance volume Vas in litres"},
			"re_ohm":       map[string]any{"type": "number", "description": "DC voice-coil resistance Re in ohms"},
			"le_mh":        map[string]any{"type": "number", "description": "Voice-coil inductance Le in millihenries (convert if given in µH or H)"},
			"sd_cm2":       map[string]any{"type": "number", "description": "Effective piston area Sd in cm² (convert if given in m² or in²)"},
			"xmax_mm":      map[string]any{"type": "number", "description": "Linear excursion Xmax one-way in mm"},
			"znom_ohm":     map[string]any{"type": "number", "description": "Nominal impedance in ohms"},
			"pe_w":         map[string]any{"type": "number", "description": "Rated/nominal power handling in watts"},
			"citations": map[string]any{
				"type":                 "object",
				"description":          "For each extracted field, the 1-indexed page number of the datasheet where the value appears, e.g. {\"fs_hz\": 2}",
				"additionalProperties": map[string]any{"type": "integer"},
			},
			"notes": map[string]any{
				"type":        "string",
				"description": "Caveats for the human reviewer: unit conversions applied, multiple variants on the sheet, values derived rather than stated, missing parameters",
			},
			"not_a_datasheet": map[string]any{
				"type":        "boolean",
				"description": "True when the document does not describe a loudspeaker driver",
			},
		},
		Required: []string{"name", "citations", "notes", "not_a_datasheet"},
	},
}

const extractSystem = `You extract Thiele/Small parameters from loudspeaker driver datasheets for a speaker-design CAD tool.

Rules:
- Extract only values stated in (or directly derivable from) the document. Omit fields you cannot find; never guess typical values.
- Convert to the requested units (litres, cm², mm, mH, ohms, watts, Hz) and note conversions in the notes field.
- If the sheet covers multiple variants (e.g. 4 Ω and 8 Ω versions), pick the variant named in the title or the first one, and say so in the notes.
- Cite the page number for every extracted value.
- If the document is not a loudspeaker driver datasheet, set not_a_datasheet and explain in notes.`

func (a *anthropicClient) ExtractDriver(ctx context.Context, doc Document) (*DriverDraft, error) {
	var docBlock anthropic.ContentBlockParamUnion
	switch {
	case len(doc.PDF) > 0:
		docBlock = anthropic.NewDocumentBlock(anthropic.Base64PDFSourceParam{
			Data: base64.StdEncoding.EncodeToString(doc.PDF),
		})
	case doc.URL != "":
		docBlock = anthropic.NewDocumentBlock(anthropic.URLPDFSourceParam{URL: doc.URL})
	default:
		return nil, errors.New("no document provided")
	}

	adaptive := anthropic.ThinkingConfigAdaptiveParam{}
	resp, err := a.client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     extractionModel,
		MaxTokens: 8000,
		System:    []anthropic.TextBlockParam{{Text: extractSystem}},
		Thinking:  anthropic.ThinkingConfigParamUnion{OfAdaptive: &adaptive},
		Tools:     []anthropic.ToolUnionParam{{OfTool: &extractTool}},
		ToolChoice: anthropic.ToolChoiceUnionParam{
			OfTool: &anthropic.ToolChoiceToolParam{Name: "record_driver"},
		},
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(
				docBlock,
				anthropic.NewTextBlock("Extract the Thiele/Small parameters from this datasheet."),
			),
		},
	})
	if err != nil {
		return nil, fmt.Errorf("anthropic: %w", err)
	}
	if resp.StopReason == anthropic.StopReasonRefusal {
		return nil, errors.New("the model declined to process this document")
	}

	for _, block := range resp.Content {
		if variant, ok := block.AsAny().(anthropic.ToolUseBlock); ok {
			var draft DriverDraft
			if err := json.Unmarshal([]byte(variant.JSON.Input.Raw()), &draft); err != nil {
				return nil, fmt.Errorf("parse extraction: %w", err)
			}
			return &draft, nil
		}
	}
	return nil, errors.New("no extraction returned")
}

const chatSystem = `You are the design assistant inside speakeasy, a loudspeaker enclosure CAD tool. The user is designing a speaker box (sealed, ported, or transmission line) and wants to discuss tradeoffs.

You are given the current design state as JSON (driver Thiele/Small parameters, box specification, and simulation summary: F3, ripple, Qtc or Fb, excursion, port velocity). Ground your answers in those numbers.

Style: concise and concrete. Suggest specific parameter changes (volumes in litres, tuning in Hz) the user can apply, and explain the physical tradeoff in a sentence or two. Plain text only — no markdown tables or headings.`

func (a *anthropicClient) Chat(ctx context.Context, req ChatRequest) (string, error) {
	msgs := make([]anthropic.MessageParam, 0, len(req.Messages)+1)
	for _, m := range req.Messages {
		if m.Role == "assistant" {
			msgs = append(msgs, anthropic.NewAssistantMessage(anthropic.NewTextBlock(m.Content)))
		} else {
			msgs = append(msgs, anthropic.NewUserMessage(anthropic.NewTextBlock(m.Content)))
		}
	}

	system := chatSystem
	if len(req.DesignContext) > 0 {
		system += "\n\nCurrent design state:\n" + string(req.DesignContext)
	}

	adaptive := anthropic.ThinkingConfigAdaptiveParam{}
	resp, err := a.client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     extractionModel,
		MaxTokens: 4000,
		System:    []anthropic.TextBlockParam{{Text: system}},
		Thinking:  anthropic.ThinkingConfigParamUnion{OfAdaptive: &adaptive},
		Messages:  msgs,
	})
	if err != nil {
		return "", fmt.Errorf("anthropic: %w", err)
	}
	if resp.StopReason == anthropic.StopReasonRefusal {
		return "", errors.New("the model declined to answer")
	}
	for _, block := range resp.Content {
		if variant, ok := block.AsAny().(anthropic.TextBlock); ok {
			return variant.Text, nil
		}
	}
	return "", errors.New("empty reply")
}
