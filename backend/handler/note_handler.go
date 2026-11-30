package handler

import (
	"pkm/backend/domain"
	"pkm/backend/repository"
	"strings"

	"github.com/gofiber/fiber/v3"
)

type noteHandler struct {
	repository *repository.NoteRepository
}

func NewNoteHandler() *noteHandler {
	return &noteHandler{repository: repository.NewNoteRepository()}
}

func (h *noteHandler) List(c fiber.Ctx) error {
	userID, err := authenticatedUserID(c)
	if err != nil {
		return c.Status(401).SendString(err.Error())
	}
	notes, err := h.repository.List(userID)
	if err != nil {
		return c.Status(500).SendString("No se pudieron cargar las notas")
	}
	return c.JSON(notes)
}

func (h *noteHandler) Create(c fiber.Ctx) error {
	var note domain.NoteDTO
	if err := c.Bind().JSON(&note); err != nil || strings.TrimSpace(note.Text) == "" {
		return c.Status(400).SendString("El texto de la nota es obligatorio")
	}
	userID, err := authenticatedUserID(c)
	if err != nil {
		return c.Status(401).SendString(err.Error())
	}
	id, created, err := h.repository.Create(note, userID)
	if err != nil {
		return c.Status(500).SendString("No se pudo guardar la nota")
	}
	status := 201
	if !created {
		status = 200
	}
	return c.Status(status).JSON(fiber.Map{"id": id, "client_uuid": id, "text": note.Text})
}

func (h *noteHandler) Update(c fiber.Ctx) error {
	var note domain.NoteDTO
	if err := c.Bind().JSON(&note); err != nil || strings.TrimSpace(note.Text) == "" {
		return c.Status(400).SendString("El texto de la nota es obligatorio")
	}
	userID, err := authenticatedUserID(c)
	if err != nil {
		return c.Status(401).SendString(err.Error())
	}
	if err := h.repository.Update(c.Params("id"), note, userID); err != nil {
		return c.Status(404).SendString("Nota no encontrada")
	}
	return c.JSON(fiber.Map{"id": c.Params("id"), "text": note.Text})
}

func (h *noteHandler) Delete(c fiber.Ctx) error {
	userID, err := authenticatedUserID(c)
	if err != nil {
		return c.Status(401).SendString(err.Error())
	}
	if err := h.repository.Delete(c.Params("id"), userID); err != nil {
		return c.Status(404).SendString("Nota no encontrada")
	}
	return c.SendStatus(204)
}
