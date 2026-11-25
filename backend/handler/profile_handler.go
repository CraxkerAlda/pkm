package handler

import (
	"pkm/backend/domain"
	"pkm/backend/repository"

	"github.com/gofiber/fiber/v3"
	"golang.org/x/crypto/bcrypt"
)

type profileHandler struct {
	repository *repository.ProfileRepository
}

func NewProfileHandler() *profileHandler {
	return &profileHandler{repository: repository.NewProfileRepository()}
}

func (h *profileHandler) Create(c fiber.Ctx) error {
	var profile domain.Profile

	if err := c.Bind().Body(&profile); err != nil {
		return c.Status(400).SendString("Estructura de petición inválida")
	}

	// 1. Validar campos vacíos
	if profile.Firstname == "" || profile.Lastname == "" || profile.Username == "" || profile.Email == "" || profile.Password == "" {
		return c.Status(400).SendString("Todos los campos son obligatorios")
	}

	// 2. 🔍 Validación usando los métodos del Repositorio
	if h.repository.ExistsUsername(profile.Username) {
		return c.Status(409).SendString("El nombre de usuario ya está ocupado")
	}

	if h.repository.ExistsEmail(profile.Email) {
		return c.Status(409).SendString("El correo electrónico ya está registrado")
	}

	// 🔒 Encriptar contraseña
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(profile.Password), 14)
	if err != nil {
		return c.Status(500).SendString("Error interno al procesar la seguridad")
	}
	profile.Password = string(hashedPassword)

	// 3. Insertar registro seguro en la base de datos
	if err := h.repository.Create(&profile); err != nil {
		return c.Status(400).SendString("Error al registrar el perfil en la base de datos")
	}

	return c.SendString("success")
}

func (h *profileHandler) GetAll(c fiber.Ctx) error {
	data := h.repository.GetAll()
	return c.JSON(data)
}

func (h *profileHandler) GetByID(ctx fiber.Ctx) error {
	id := ctx.Params("id")
	return ctx.JSON(h.repository.GetByID(id))
}

func (h *profileHandler) Update(c fiber.Ctx) error {
	var profile domain.Profile

	if err := c.Bind().Body(&profile); err != nil {
		return c.Status(400).SendString("Datos inválidos")
	}

	if err := h.repository.Update(&profile); err != nil {
		return c.Status(400).SendString("No se pudo actualizar el perfil")
	}

	return c.SendString("success")
}