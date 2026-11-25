package handler

import (
	"pkm/backend/service"

	"github.com/gofiber/fiber/v3"
)

type aiHandler struct {
	aiService *service.AIService
}

func NewAIHandler() *aiHandler {
	return &aiHandler{aiService: service.NewAIService()}
}

func (h *aiHandler) AnalyzeTeam(c fiber.Ctx) error {
	teamID := c.Query("teamId", "")
	if teamID == "" {
		return c.Status(400).SendString("El parámetro teamId es obligatorio")
	}

	report, err := h.aiService.AnalyzeTeamComposition(teamID)
	if err != nil {
		return c.Status(500).SendString(err.Error())
	}

	return c.JSON(report)
}
