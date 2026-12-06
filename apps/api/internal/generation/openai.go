package generation

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const openAIModel = "gpt-4.1-mini"

type GenerationProvider interface {
	GenerateSpec(ctx context.Context, projectName, prompt string) (Spec, error)
}

type SpecGenerator = GenerationProvider

// SpecEditor applies a follow-up instruction to an existing design, so a
// prompt like "rename it to Fieldnote" changes the current page instead of
// starting a new one.
type SpecEditor interface {
	EditSpec(ctx context.Context, projectName string, base Spec, instruction string) (Spec, error)
}

type OpenAI struct {
	apiKey string
	client *http.Client
}

func NewOpenAI(apiKey string) *OpenAI {
	return &OpenAI{
		apiKey: strings.TrimSpace(apiKey),
		client: &http.Client{Timeout: 90 * time.Second},
	}
}

func (o *OpenAI) GenerateSpec(ctx context.Context, projectName, prompt string) (Spec, error) {
	return o.complete(ctx, []chatMessage{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: fmt.Sprintf("Project name: %s\n\nUser prompt:\n%s", projectName, prompt)},
	})
}

// EditSpec sends the current design with the change request, so the model
// edits that design and keeps everything the request does not mention.
func (o *OpenAI) EditSpec(ctx context.Context, projectName string, base Spec, instruction string) (Spec, error) {
	current, err := json.Marshal(base)
	if err != nil {
		return Spec{}, fmt.Errorf("encode current specification: %w", err)
	}
	return o.complete(ctx, []chatMessage{
		{Role: "system", Content: systemPrompt + "\n\n" + editInstructions},
		{Role: "user", Content: fmt.Sprintf("Project name: %s\n\nCurrent specification:\n%s\n\nChange request:\n%s", projectName, current, instruction)},
	})
}

func (o *OpenAI) complete(ctx context.Context, messages []chatMessage) (Spec, error) {
	if o.apiKey == "" {
		return Spec{}, fmt.Errorf("openai api key is not configured")
	}

	body, err := json.Marshal(chatRequest{
		Model:    openAIModel,
		Messages: messages,
		ResponseFormat: responseFormat{
			Type: "json_schema",
			JSONSchema: jsonSchemaFormat{
				Name:   "forgeflow_ui",
				Strict: true,
				Schema: json.RawMessage(uiSchema),
			},
		},
	})
	if err != nil {
		return Spec{}, fmt.Errorf("encode generation request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.openai.com/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return Spec{}, fmt.Errorf("create generation request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+o.apiKey)

	resp, err := o.client.Do(req)
	if err != nil {
		return Spec{}, fmt.Errorf("reach generation model: %w", err)
	}
	defer resp.Body.Close()

	payload, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return Spec{}, fmt.Errorf("read generation response: %w", err)
	}

	var parsed chatResponse
	if err := json.Unmarshal(payload, &parsed); err != nil {
		return Spec{}, fmt.Errorf("decode generation response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		message := "generation model request failed"
		if parsed.Error != nil && parsed.Error.Message != "" {
			message = publicModelMessage(parsed.Error.Message)
		}
		return Spec{}, &ModelError{Status: resp.StatusCode, Message: message}
	}
	if len(parsed.Choices) == 0 || strings.TrimSpace(parsed.Choices[0].Message.Content) == "" {
		return Spec{}, fmt.Errorf("generation model returned an empty specification")
	}

	var spec Spec
	if err := json.Unmarshal([]byte(parsed.Choices[0].Message.Content), &spec); err != nil {
		return Spec{}, fmt.Errorf("decode ui specification: %w", err)
	}
	return spec, nil
}

const editInstructions = `You are editing an existing design, not starting a new one.
- Start from the current specification and apply only the change request.
- Keep every page, section, item, route, and design field the request does not mention exactly as it is.
- A rename changes the product name everywhere it appears: project name, navbar title, headlines, and copy.
- A request about look (dark, colors, type, spacing) changes only the design fields.
- If the request names a section to add, add it where it fits the story. If it names one to remove, remove it.`

// EditError is a change request the generator could not apply. Its message
// is shown to the person as written.
type EditError struct {
	Message string
}

func (e *EditError) Error() string {
	return e.Message
}

type ModelError struct {
	Status  int
	Message string
}

func (e *ModelError) Error() string {
	return e.Message
}

func publicModelMessage(message string) string {
	lower := strings.ToLower(message)
	if strings.Contains(message, "sk-") || strings.Contains(lower, "api key") {
		return "OpenAI rejected the API key"
	}
	return clip(message, 300)
}

type chatRequest struct {
	Model          string         `json:"model"`
	Messages       []chatMessage  `json:"messages"`
	ResponseFormat responseFormat `json:"response_format"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type responseFormat struct {
	Type       string           `json:"type"`
	JSONSchema jsonSchemaFormat `json:"json_schema"`
}

type jsonSchemaFormat struct {
	Name   string          `json:"name"`
	Strict bool            `json:"strict"`
	Schema json.RawMessage `json:"schema"`
}

type chatResponse struct {
	Choices []struct {
		Message chatMessage `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

const systemPrompt = `You are a senior product designer making a clickable prototype for one specific product.
The result should feel like that product's own polished site. Fill the schema so the design fields change the UI, not only the words.

Before writing JSON, decide the product name, the person it is for, the single action on the home page, and one mood. Keep every page consistent with that decision.

Design:
- mood is editorial (quiet, large serif-friendly type), operational (dense workspace or dashboard), product (a product marketing page), or commercial (a direct plan comparison). Mood chooses the page structure.
- density is airy or compact. Dashboards are usually compact.
- accent is ink, indigo, violet, forest, clay, or rose. Accent is the only color you choose. Honor any color the user names: purple is violet, green or teal is forest, orange or warm is clay, pink or red is rose, blue is indigo, black and white is ink.
- type is serif or sans.
- scheme is light or dark. Use dark only when the user asks for dark mode, a dark theme, or a night look. A dark navbar alone is not a dark scheme.
- When the prompt has a "Style:" line, follow it exactly.
Do not change mood just because you added a section.

Copy:
- Headlines are concrete and under 8 words. Name the outcome, not the category.
- Subtitles are one or two sentences that say who it is for and what changes for them.
- Every feature names a mechanism in its title (3 to 5 words) and explains it in one sentence. Give 3 or 6 features.
- Testimonials use "Name, Role" as the title and a quote that names a specific result.
- Stats use title for the figure ("12", "98%", "$4.2k", "3.5h") and description for a short label.
- Pricing marks one recommended plan. Give each plan 3 to 5 features.
- Button labels are verbs that say what happens next.
- Use the product's own nouns. Skip seamless, unlock, next-gen, powerful, revolutionary, and "built for teams".
- No lorem ipsum. Leave unused strings and unused item arrays empty.

Composition:
- Use 1 to 3 pages. The first route is /. Every route is unique, lowercase, and starts with /.
- Home has one job. Order sections as a story: navbar, hero, proof or detail, decision, close. Close the home page with a cta and a footer.
- Include every section the prompt names, and only sections the prompt needs. When the prompt has an "Include:" line, include each listed section.
- Hero layout is statement, split, or centered. Prefer split for product pages, centered for pricing pages, statement for editorial pages. Features layout is cards, list, or bento. Use list for project or work indexes and dashboards. Every other section layout is an empty string.
- Navbar items use title for the label and route for an existing page route.
- Pricing items use title for the plan name, price for the monthly price (like "$24"), and description for features separated by " | ". Set featured true on exactly one plan and false on every other item.
- Testimonial items use title for the author and description for the quote.
- FAQ items use title for the question and description for the answer. Give 3 or 4.
- Feature items use title and description.
- Hero, cta, and pricing buttons use a route that already exists in pages, or an empty string.
- Include a signup section when the user asks for an account, form, contact, or signup flow. For a contact form, use a primaryLabel like "Send message".`

const uiSchema = `{
  "type": "object",
  "additionalProperties": false,
  "required": ["project", "design", "pages"],
  "properties": {
    "design": {
      "type": "object",
      "additionalProperties": false,
      "required": ["mood", "density", "accent", "type", "scheme"],
      "properties": {
        "mood": { "type": "string", "enum": ["editorial", "operational", "product", "commercial"] },
        "density": { "type": "string", "enum": ["airy", "compact"] },
        "accent": { "type": "string", "enum": ["ink", "indigo", "violet", "forest", "clay", "rose"] },
        "type": { "type": "string", "enum": ["serif", "sans"] },
        "scheme": { "type": "string", "enum": ["light", "dark"] }
      }
    },
    "project": {
      "type": "object",
      "additionalProperties": false,
      "required": ["name"],
      "properties": {
        "name": { "type": "string" }
      }
    },
    "pages": {
      "type": "array",
      "items": {
        "type": "object",
        "additionalProperties": false,
        "required": ["name", "route", "sections"],
        "properties": {
          "name": { "type": "string" },
          "route": { "type": "string" },
          "sections": {
            "type": "array",
            "items": {
              "type": "object",
              "additionalProperties": false,
              "required": ["type", "layout", "title", "subtitle", "primaryLabel", "primaryRoute", "secondaryLabel", "secondaryRoute", "items"],
              "properties": {
                "type": {
                  "type": "string",
                  "enum": ["navbar", "hero", "features", "pricing", "testimonials", "signup", "cta", "faq", "stats", "footer"]
                },
                "layout": {
                  "type": "string",
                  "enum": ["", "statement", "split", "centered", "cards", "list", "bento"]
                },
                "title": { "type": "string" },
                "subtitle": { "type": "string" },
                "primaryLabel": { "type": "string" },
                "primaryRoute": { "type": "string" },
                "secondaryLabel": { "type": "string" },
                "secondaryRoute": { "type": "string" },
                "items": {
                  "type": "array",
                  "items": {
                    "type": "object",
                    "additionalProperties": false,
                    "required": ["title", "description", "price", "route", "featured"],
                    "properties": {
                      "title": { "type": "string" },
                      "description": { "type": "string" },
                      "price": { "type": "string" },
                      "route": { "type": "string" },
                      "featured": { "type": "boolean" }
                    }
                  }
                }
              }
            }
          }
        }
      }
    }
  }
}`
