package main

import (
	"log"

	"ai-task-manager/internal/database"
	"ai-task-manager/internal/handlers"
	"ai-task-manager/internal/middleware"
	"ai-task-manager/internal/repository"
	"ai-task-manager/internal/services"

	"github.com/gofiber/fiber/v2"
)

func main() {
	// Connect to the database
	database.Connect()
	database.Migrate()

	app := fiber.New()

	// Repositories
	userRepo := repository.NewUserRepository()
	taskRepo := repository.NewTaskRepository()

	// Services
	aiService := services.NewAIService()

	// Handlers
	authHandler := handlers.NewAuthHandler(userRepo)
	taskHandler := handlers.NewTaskHandler(taskRepo)
	aiHandler := handlers.NewAIHandler(aiService, taskRepo)

	// Health Check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"status": "ok"})
	})

	// API routes
	api := app.Group("/api")

	// Auth routes
	auth := api.Group("/auth")
	auth.Post("/register", authHandler.Register)
	auth.Post("/login", authHandler.Login)
	auth.Get("/me", middleware.AuthRequired, authHandler.GetMe)

	// Task routes
	tasks := api.Group("/tasks", middleware.AuthRequired)
	tasks.Post("/", taskHandler.CreateTask)
	tasks.Get("/", taskHandler.GetTasks)
	tasks.Get("/:id", taskHandler.GetTask)
	tasks.Put("/:id", taskHandler.UpdateTask)
	tasks.Delete("/:id", taskHandler.DeleteTask)

	// AI routes
	ai := api.Group("/ai", middleware.AuthRequired)
	ai.Post("/parse-task", aiHandler.ParseTask)
	ai.Post("/suggest-priority", aiHandler.SuggestPriority)
	ai.Post("/breakdown-task", aiHandler.BreakdownTask)
	ai.Post("/smart-search", aiHandler.SmartSearch)

	log.Fatal(app.Listen(":8080"))
}