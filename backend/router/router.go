package router

import (
	"pkm/backend/handler"
	"pkm/backend/middleware"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/compress"
	"github.com/gofiber/fiber/v3/middleware/etag"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/session"
)

func SetupRoutes(app *fiber.App, s *session.Store) {
	api := app.Group("/api")

	authHandler := handler.NewAuthHandler(s)
	api.Post("/login", authHandler.Login)
	api.Post("/logout", authHandler.Logout)
	api.Post("/update-passwd", middleware.Validate, authHandler.UpdatePasswd)
	api.Get("/current-user-acc", middleware.Validate, authHandler.CurrentUserAcc)

	pokemon := api.Group("/pokemon")
	pokemonHandler := handler.NewPokemonHandler()

	catalogHandler := handler.NewCatalogHandler()
	catalogs := api.Group("/catalogs")

	profile := api.Group("/profiles")
	profileHandler := handler.NewProfileHandler()

	teamHandler := handler.NewTeamHandler()
	api.Post("/teams", middleware.Validate, teamHandler.SaveTeam)
	api.Get("/teams", middleware.Validate, teamHandler.GetUserTeams)
	api.Put("/teams/:id", middleware.Validate, teamHandler.UpdateTeam)
	api.Delete("/teams/:id", middleware.Validate, teamHandler.DeleteTeam)

	noteHandler := handler.NewNoteHandler()
	api.Get("/notes", middleware.Validate, noteHandler.List)
	api.Post("/notes", middleware.Validate, noteHandler.Create)
	api.Put("/notes/:id", middleware.Validate, noteHandler.Update)
	api.Delete("/notes/:id", middleware.Validate, noteHandler.Delete)

	aiHandler := handler.NewAIHandler()
	api.Get("/teams/analyze", middleware.Validate, aiHandler.AnalyzeTeam)

	profile.Post("/", profileHandler.Create)

	profile.Get("/", middleware.Validate, profileHandler.GetAll)
	profile.Get("/:id", middleware.Validate, profileHandler.GetByID)
	profile.Patch("/:id", middleware.Validate, profileHandler.Update)

	pokemon.Get("/catalog", middleware.Validate, pokemonHandler.GetCatalog)

	catalogs.Get("/abilities", middleware.Validate, catalogHandler.GetAbilities)
	catalogs.Get("/items", middleware.Validate, catalogHandler.GetItems)
	catalogs.Get("/moves", middleware.Validate, catalogHandler.GetMoves)

	app.Use(compress.New())
	app.Use(etag.New())
	app.Use(logger.New())
}
