package models

type DeepSeekThoughts struct {
	Action string `json:"action"`
	Amount string `json:"amount"`
}

type DeepSeekMessage struct {
	Content string `json:"content"`
	Role    string `json:"role"`
}

type DeepSeekChoice struct {
	FinishReason string          `json:"finish_reason"`
	Message      DeepSeekMessage `json:"message"`
}

type DeepSeekResponse struct {
	Choices []DeepSeekChoice `json:"choices"`
}
