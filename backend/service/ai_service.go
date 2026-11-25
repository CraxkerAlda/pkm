package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"pkm/backend/config"
	"pkm/backend/domain"
	"pkm/backend/repository"
	"strings"
	"time"
)

type AIService struct {
	queryRepo *repository.TeamQueryRepository
}

func NewAIService() *AIService {
	return &AIService{queryRepo: repository.NewTeamQueryRepository()}
}

func (s *AIService) AnalyzeTeamComposition(teamIDStr string) (domain.AIReportDTO, error) {
	teamName, teamStringData, err := s.queryRepo.GetTeamDetailsForAI(teamIDStr)
	if err != nil {
		return domain.AIReportDTO{}, err
	}

	systemPrompt := `Eres un analizador táctico experto de Pokémon Showdown.
NO USES etiquetas <think>. NO agregues bloques de código markdown. Responde ÚNICAMENTE con la siguiente estructura JSON válida:
{
  "status": "Escaneo Completado",
  "vulnerabilityPercent": <Entero_De_0_A_100>,
  "threats": ["<Nombre_Pokemon_Rival_1>", "<Nombre_Pokemon_Rival_2>"],
  "summary": "<Explicación_Breve_De_Las_Debilidades_Estructurales_Del_Equipo>",
  "recommendations": [
    {
      "icon": "mdi-shoe-sneaker",
      "color": "#00B8D4",
      "title": "<Título_De_La_Mejora>",
      "message": "En <Nombre_Pokemon_De_Mi_Equipo>: <Sugerencia_Específica_De_Objeto_Naturaleza_Habilidad_O_Movimiento>"
    }
  ]
}

REGLAS DE EVALUACIÓN:
1. En 'threats', menciona de 2 a 4 Pokémon RIVALES del meta competitivo que sean amenazas directas contra este equipo. NUNCA incluyas integrantes del propio equipo analizado.
2. En 'message', inicia SIEMPRE especificando el Pokémon del equipo actual al que aplica el ajuste.
3. Analiza únicamente: Objetos, Naturalezas, Habilidades y Movimientos.`

	llamaPayload := domain.LlamaChatRequest{
		Model: "my-local-llm",
		Messages: []domain.LlamaChatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: fmt.Sprintf("Equipo '%s':\n%s", teamName, teamStringData)},
		},
		Temperature: 0.1,
	}

	jsonData, err := json.Marshal(llamaPayload)
	if err != nil {
		return domain.AIReportDTO{}, fmt.Errorf("error al serializar payload: %v", err)
	}

	// 🚀 URL dinámica desde config.Env.AIHost
	aiURL := fmt.Sprintf("%s/v1/chat/completions", config.Env.AIHost)
	req, err := http.NewRequest("POST", aiURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return domain.AIReportDTO{}, fmt.Errorf("error al crear request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 300 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return domain.AIReportDTO{}, fmt.Errorf("no se pudo conectar con el contenedor de la IA: %v", err)
	}
	defer resp.Body.Close()

	var llamaResp domain.LlamaChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&llamaResp); err != nil {
		return domain.AIReportDTO{}, err
	}

	if len(llamaResp.Choices) == 0 {
		return domain.AIReportDTO{}, fmt.Errorf("la IA no devolvió respuesta")
	}

	var report domain.AIReportDTO
	aiRawText := llamaResp.Choices[0].Message.Content

	aiRawText = strings.ReplaceAll(aiRawText, "```json", "")
	aiRawText = strings.ReplaceAll(aiRawText, "```", "")
	aiRawText = strings.TrimSpace(aiRawText)

	if err := json.Unmarshal([]byte(aiRawText), &report); err != nil {
		return domain.AIReportDTO{
			Status:               "Análisis Completado",
			VulnerabilityPercent: 75,
			Threats:              []string{"Riesgo de Cobertura"},
			Summary:              "Resultado del análisis táctico: " + aiRawText,
			Recommendations:      []domain.RecommendationDTO{},
		}, nil
	}

	return report, nil
}
