package routes

import (
	"github.com/itsAadi1/ainyx-solutions-intern-assignment/internal/handler"
	middleware "github.com/itsAadi1/ainyx-solutions-intern-assignment/internal/middleware"
	"github.com/itsAadi1/ainyx-solutions-intern-assignment/internal/service"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

func SetupRoutes(app *fiber.App, userService *service.UserService, logger *zap.Logger) {
	// Middleware
	app.Use(middleware.RequestID())
	app.Use(middleware.RequestLogger(logger))

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	// User routes
	userHandler := handler.NewUserHandler(userService, logger)
	api := app.Group("/users")
	{
		api.Post("/", userHandler.CreateUser)
		api.Get("/", userHandler.ListUsers)
		api.Get("/:id", userHandler.GetUserByID)
		api.Put("/:id", userHandler.UpdateUser)
		api.Delete("/:id", userHandler.DeleteUser)
	}
}
