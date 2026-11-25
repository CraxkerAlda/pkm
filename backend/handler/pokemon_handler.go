package handler

import (
	"strconv"
	"pkm/backend/repository"
	"github.com/gofiber/fiber/v3"
)

type pokemonHandler struct {
	repository *repository.PokemonRepository
}

func NewPokemonHandler() *pokemonHandler {
	return &pokemonHandler{repository: repository.NewPokemonRepository()}
}

func (h *pokemonHandler) GetCatalog(c fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	if page < 1 { page = 1 }

	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	if limit < 1 { limit = 20 }

	catalog, total, err := h.repository.GetCatalog(page, limit)
	if err != nil {
		return c.Status(500).SendString("Error al consultar el catálogo de Pokémon")
	}

	return c.JSON(fiber.Map{
		"data":  catalog,
		"total": total,
	})
}