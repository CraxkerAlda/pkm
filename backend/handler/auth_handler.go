package handler

import (
	"pkm/backend/repository"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/session"
	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct {
	sessStore  *session.Store
	repository *repository.AuthRepository
}

func NewAuthHandler(s *session.Store) *AuthHandler {
	return &AuthHandler{sessStore: s, repository: repository.NewAuthRepository()}
}

func (h *AuthHandler) Login(c fiber.Ctx) error {
	type credentials struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	var req credentials

	if err := c.Bind().Body(&req); err != nil {
		return c.Status(400).SendString("Petición inválida")
	}

	acc := h.repository.UserAccount(req.Username)

	if acc.ID == "" {
		return c.Status(404).SendString("No existe ese nombre de usuario")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(acc.Password), []byte(req.Password)); err != nil {
		return c.Status(400).SendString("Contraseña inválida")
	}

	sessStore, err := h.sessStore.Get(c)
	if err != nil {
		return c.Status(500).SendString("Error de sesión interna")
	}

	// Guardar información del usuario en la sesión
	sessStore.Set("userID", acc.ID)
	sessStore.Set("firstName", acc.Firstname)
	sessStore.Set("lastName", acc.Lastname)
	sessStore.Set("userName", req.Username)
	sessStore.Set("imageSrc", acc.ImageSrc)

	// Guardar y enviar cookie al cliente
	if err := sessStore.Save(); err != nil {
		return c.Status(500).SendString("Could not save session")
	}

	return c.SendString("success")
}

func (h *AuthHandler) Logout(c fiber.Ctx) error {
	sess, err := h.sessStore.Get(c)
	if err != nil {
		return c.Status(500).SendString("Session error")
	}

	if err := sess.Destroy(); err != nil {
		return c.Status(500).SendString("Could not destroy session")
	}

	return c.SendString("success")
}

func (h *AuthHandler) UpdatePasswd(c fiber.Ctx) error {
	var req map[string]string
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(400).SendString("Datos inválidos")
	}

	userName, ok := c.Locals("userName").(string)
	if !ok {
		return c.Status(500).SendString("Datos de sesión no válidos")
	}

	acc := h.repository.UserAccount(userName)
	if err := bcrypt.CompareHashAndPassword([]byte(acc.Password), []byte(req["currentPasswd"])); err != nil {
		return c.Status(400).SendString("Contraseña inválida")
	}

	if req["newPasswd"] != req["confirmPasswd"] {
		return c.Status(400).SendString("La nueva contraseña y la confirmación no coinciden")
	}

	hashPasswd, _ := bcrypt.GenerateFromPassword([]byte(req["newPasswd"]), 14)
	if err := h.repository.UpdatePasswd(userName, string(hashPasswd)); err != nil {
		return c.Status(500).SendString("No se pudo cambiar la contraseña")
	}

	return c.SendString("success")
}

func (h *AuthHandler) CurrentUserAcc(c fiber.Ctx) error {
	userName, ok := c.Locals("userName").(string)
	if !ok {
		return c.Status(500).SendString("Datos de sesión no válidos")
	}

	return c.JSON(h.repository.UserAccount(userName))
}
