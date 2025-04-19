package internal

type GeminiClient interface {
}

// GeminiRequest represents the top-level request structure for the Gemini API
type GeminiRequest struct {
	Contents         []Content        `json:"contents"`
	GenerationConfig GenerationConfig `json:"generationConfig"`
	Tools            []Tool           `json:"tools"`
}

// Content represents a single content item in the request
type Content struct {
	Role  string `json:"role"`
	Parts []Part `json:"parts"`
}

// Part represents a single part of a content item
type Part struct {
	Text string `json:"text"`
}

// GenerationConfig contains configuration for response generation
type GenerationConfig struct {
	ResponseMimeType string `json:"responseMimeType"`
}

// DynamicRetrievalConfig represents the configuration for dynamic retrieval
type DynamicRetrievalConfig struct {
	Mode             string `json:"mode" default:"MODE_DYNAMIC"`
	DynamicThreshold int    `json:"dynamic_threshold" default:"1"`
}

// GoogleSearchRetrieval represents the Google search retrieval configuration
type GoogleSearchRetrieval struct {
	DynamicRetrievalConfig DynamicRetrievalConfig `json:"dynamic_retrieval_config"`
}

// Tool represents a tool that can be used by the model
type Tool struct {
	GoogleSearchRetrieval GoogleSearchRetrieval `json:"google_search_retrieval"`
}
