package main

import (
	"log"
	"pkm/backend/config"
	"pkm/backend/database"
	"pkm/backend/middleware"
	"pkm/backend/repository"
	"pkm/backend/router"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/helmet"
	"github.com/gofiber/fiber/v3/middleware/session"
	"github.com/gofiber/fiber/v3/middleware/static"
	redisStorage "github.com/gofiber/storage/redis/v3"
)

func main() {
	// 1. Cargar Variables de Entorno y Conectar a Firebird
	config.LoadConfig()
	database.ConnectDB()
	if err := repository.EnsureNotesTable(); err != nil {
		log.Fatal("Error preparando tabla OFFLINE_NOTES: ", err)
	}

	// 2. Configuración de Sesiones (Redis o Memoria Local)
	sessionConfig := session.Config{
		IdleTimeout:     30 * time.Minute,
		AbsoluteTimeout: 24 * time.Hour,
	}

	// Si se define un host de Redis (por ejemplo, en el servidor AlmaLinux), lo conectamos
	if config.Env.RedisHost != "" {
		redisStore := redisStorage.New(redisStorage.Config{
			Host:     config.Env.RedisHost,
			Port:     config.Env.RedisPort,
			Password: config.Env.RedisPassword,
			Database: config.Env.RedisDB,
			Reset:    false,
		})
		sessionConfig.Storage = redisStore
		log.Println("Sesiones configuradas con: Redis")
	} else {
		log.Println("Sesiones configuradas con: Memoria Local (Modo Laptop/Desarrollo)")
	}

	store := session.NewStore(sessionConfig)
	middleware.InitSessionStore(store)

	// 3. Servidor Fiber v3 con Timeouts para IA
	app := fiber.New(fiber.Config{
		ReadTimeout:  300 * time.Second,
		WriteTimeout: 300 * time.Second,
		IdleTimeout:  300 * time.Second,
	})

	// 4. Inyectar Rutas
	router.SetupRoutes(app, store)

	// 5. Servir Frontend y Seguridad
	app.Use("/", static.New("./internal/web/dist"))
	app.Use(devSecurity())

	// 6. SPA Fallback para Vue
	app.Get("*", func(c fiber.Ctx) error {
		return c.SendFile("./internal/web/dist/index.html")
	})

	// 7. Encender Servidor
	log.Printf("Servidor iniciado en http://localhost%s", config.Env.Port)
	if err := app.Listen(config.Env.Port); err != nil {
		log.Fatalf("Error crítico al iniciar el servidor de Go: %v", err)
	}
}

func devSecurity() fiber.Handler {
	return helmet.New(helmet.Config{
		CrossOriginResourcePolicy: "cross-origin",
		CrossOriginEmbedderPolicy: "unsafe-none",
		CrossOriginOpenerPolicy:   "same-origin",
		XFrameOptions:             "SAMEORIGIN",
		ReferrerPolicy:            "strict-origin-when-cross-origin",
		ContentSecurityPolicy: `
			default-src 'self' http: https: ws: wss: data: blob:;
			script-src 'self' 'unsafe-inline' 'unsafe-eval' http: https:;
			style-src 'self' 'unsafe-inline' https:;
			img-src 'self' data: blob: https:;
			font-src 'self' https: data:;
			connect-src 'self' http: https: ws: wss:;
			frame-ancestors 'self';
		`,
	})
}
