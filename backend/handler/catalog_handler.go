package handler

import (
	"pkm/backend/repository"

	"github.com/gofiber/fiber/v3"
)

type catalogHandler struct {
	repository *repository.CatalogRepository
}

func NewCatalogHandler() *catalogHandler {
	return &catalogHandler{repository: repository.NewCatalogRepository()}
}

func (h *catalogHandler) GetAbilities(c fiber.Ctx) error {
	pokemonID := c.Query("pokemonId", "")
	if pokemonID == "" {
		return c.Status(400).SendString("El parámetro pokemonId es requerido")
	}

	list, err := h.repository.GetAbilitiesByPokemon(pokemonID)
	if err != nil {
		return c.Status(500).SendString("Error al cargar habilidades del Pokémon")
	}
	return c.JSON(list)
}

func (h *catalogHandler) GetItems(c fiber.Ctx) error {
	list, err := h.repository.GetItems()
	if err != nil {
		return c.Status(500).SendString("Error al cargar objetos")
	}
	return c.JSON(list)
}

func (h *catalogHandler) GetMoves(c fiber.Ctx) error {
	pokemonID := c.Query("pokemonId", "")
	if pokemonID == "" {
		return c.Status(400).SendString("El parámetro pokemonId es requerido")
	}

	list, err := h.repository.GetMovesByPokemon(pokemonID)
	if err != nil {
		return c.Status(500).SendString("Error al cargar movimientos del Pokémon")
	}
	return c.JSON(list)
}
