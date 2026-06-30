package mcp

// AnswerQuestionInput is the request payload for the answer_question tool.
type AnswerQuestionInput struct {
	Question string `json:"question" jsonschema:"the documentation question to answer"`
}

// AnswerQuestionOutput is the structured response for the answer_question tool.
type AnswerQuestionOutput struct {
	Question string  `json:"question" jsonschema:"the question that was answered"`
	Answer   string  `json:"answer" jsonschema:"the formatted answer text"`
	Snippet  string  `json:"snippet" jsonschema:"the documentation excerpt"`
	Citation string  `json:"citation" jsonschema:"the source citation"`
	Title    string  `json:"title" jsonschema:"the source document title"`
	Path     string  `json:"path" jsonschema:"the source document path"`
	Score    float64 `json:"score" jsonschema:"the relevance score"`
}

// SearchDocsInput is the request payload for the search_docs tool.
type SearchDocsInput struct {
	Query string `json:"query" jsonschema:"the search query"`
	Limit int    `json:"limit,omitempty" jsonschema:"maximum number of results to return"`
}

// SearchDocsOutput is the structured response for the search_docs tool.
type SearchDocsOutput struct {
	Query   string       `json:"query" jsonschema:"the query that was executed"`
	Results []SearchHit  `json:"results" jsonschema:"ranked documentation matches"`
}

// SearchHit is a single search result entry.
type SearchHit struct {
	Title    string  `json:"title" jsonschema:"document title"`
	Path     string  `json:"path" jsonschema:"document path"`
	Snippet  string  `json:"snippet" jsonschema:"matching excerpt"`
	Score    float64 `json:"score" jsonschema:"relevance score"`
	Citation string  `json:"citation" jsonschema:"source citation"`
}

// ErrorResponse documents the error codes returned in tool error messages.
// Tool failures set MCP isError=true and include the code in the text content.
type ErrorResponse struct {
	Error   string `json:"error" jsonschema:"error message"`
	Code    string `json:"code" jsonschema:"machine-readable error code"`
	Details string `json:"details,omitempty" jsonschema:"optional error details"`
}
