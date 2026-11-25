package handler

import (
	"fmt"
	"pkm/backend/domain"
	"pkm/backend/repository"
	"strings"

	"github.com/gofiber/fiber/v3"
)

type teamHandler struct {
	repository *repository.TeamRepository
	queryRepo  *repository.TeamQueryRepository
}

func NewTeamHandler() *teamHandler {
	return &teamHandler{
		repository: repository.NewTeamRepository(),
		queryRepo:  repository.NewTeamQueryRepository(),
	}
}

// GET /api/teams - Retorna los equipos del usuario activo
func (h *teamHandler) GetUserTeams(c fiber.Ctx) error {
	localUser := c.Locals("userID")
	if localUser == nil {
		return c.Status(401).SendString("Sesión de usuario no válida o expirada")
	}

	userIDStr := fmt.Sprintf("%v", localUser)
	teams, err := h.queryRepo.GetUserTeams(userIDStr)
	if err != nil {
		return c.Status(500).SendString("Error interno al obtener los equipos")
	}

	return c.JSON(teams)
}

func (h *teamHandler) SaveTeam(c fiber.Ctx) error {
	var dto domain.SaveTeamDTO
	if err := c.Bind().JSON(&dto); err != nil {
		return c.Status(400).SendString("Estructura de JSON inválida o malformada")
	}

	if strings.TrimSpace(dto.TeamName) == "" {
		return c.Status(400).SendString("El nombre del equipo es mandatorio")
	}

	localUser := c.Locals("userID")
	if localUser == nil {
		return c.Status(401).SendString("Sesión de usuario no válida o expirada")
	}

	userIDStr := fmt.Sprintf("%v", localUser)
	if userIDStr == "" {
		return c.Status(401).SendString("Sesión de usuario no válida o expirada")
	}

	err := h.repository.SaveTeam(dto, userIDStr)
	if err != nil {
		return c.Status(500).SendString("Error interno al almacenar el equipo competitivo en Firebird")
	}

	return c.Status(201).SendString("Equipo guardado de forma exitosa")
}

func (h *teamHandler) UpdateTeam(c fiber.Ctx) error {
	var dto domain.SaveTeamDTO
	if err := c.Bind().JSON(&dto); err != nil {
		return c.Status(400).SendString("Estructura de JSON inválida o malformada")
	}
	if strings.TrimSpace(dto.TeamName) == "" {
		return c.Status(400).SendString("El nombre del equipo es mandatorio")
	}
	userID, err := authenticatedUserID(c)
	if err != nil {
		return c.Status(401).SendString(err.Error())
	}
	if err := h.repository.UpdateTeam(c.Params("id"), dto, userID); err != nil {
		return c.Status(404).SendString("Equipo no encontrado o no pertenece al usuario")
	}
	return c.Status(200).SendString("Equipo actualizado de forma exitosa")
}

func (h *teamHandler) DeleteTeam(c fiber.Ctx) error {
	userID, err := authenticatedUserID(c)
	if err != nil {
		return c.Status(401).SendString(err.Error())
	}
	if err := h.repository.DeleteTeam(c.Params("id"), userID); err != nil {
		return c.Status(404).SendString("Equipo no encontrado o no pertenece al usuario")
	}
	return c.SendStatus(204)
}

func authenticatedUserID(c fiber.Ctx) (string, error) {
	localUser := c.Locals("userID")
	if localUser == nil {
		return "", fmt.Errorf("Sesión de usuario no válida o expirada")
	}
	userID := fmt.Sprintf("%v", localUser)
	if userID == "" {
		return "", fmt.Errorf("Sesión de usuario no válida o expirada")
	}
	return userID, nil
}
