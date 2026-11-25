package domain

// payload para invocar el análisis desde el Front
type AnalyzeRequestDTO struct {
	TeamID string `json:"teamId"`
}

// Representa la respuesta exacta que espera recibir tu Frontend en Vue
type AIReportDTO struct {
	Status               string              `json:"status"`
	VulnerabilityPercent int                 `json:"vulnerabilityPercent"`
	Threats              []string            `json:"threats"`
	Summary              string              `json:"summary"`
	Recommendations      []RecommendationDTO `json:"recommendations"`
}

type RecommendationDTO struct {
	Icon    string `json:"icon"`
	Color   string `json:"color"`
	Title   string `json:"title"`
	Message string `json:"message"`
}

/* ============================================================
    Estructuras para la API OpenAI de Llama.cpp
============================================================ */
type LlamaChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type LlamaChatRequest struct {
	Model       string             `json:"model"`
	Messages    []LlamaChatMessage `json:"messages"`
	Temperature float64            `json:"temperature"`
}

type LlamaChatResponse struct {
	Choices []struct {
		Message LlamaChatMessage `json:"message"`
	} `json:"choices"`
}
