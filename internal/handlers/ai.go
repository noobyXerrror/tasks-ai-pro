package handlers

import (
	"ai-task-manager/internal/repository"
	"ai-task-manager/internal/services"

	"github.com/gofiber/fiber/v2"
)

type AIHandler struct {
	aiService *services.AIService
	taskRepo  *repository.TaskRepository
}

func NewAIHandler(aiService *services.AIService, taskRepo *repository.TaskRepository) *AIHandler {
	return &AIHandler{aiService: aiService, taskRepo: taskRepo}
}

// Parse a task from natural language
func (h *AIHandler) ParseTask(c *fiber.Ctx) error {
	type ParseTaskInput struct {
		NaturalText string `json:"natural_text"`
	}
	var input ParseTaskInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Cannot parse JSON"})
	}

	parsedTask, err := h.aiService.ParseTask(c.Context(), input.NaturalText)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to parse task with AI"})
	}

	return c.JSON(parsedTask)
}

// Suggest priority for a task
func (h *AIHandler) SuggestPriority(c *fiber.Ctx) error {
	type SuggestPriorityInput struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		DueDate     string `json:"due_date"`
	}
	var input SuggestPriorityInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Cannot parse JSON"})
	}

	suggestion, err := h.aiService.SuggestPriority(c.Context(), input.Title, input.Description, input.DueDate)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to suggest priority with AI"})
	}

	return c.JSON(suggestion)
}

// Breakdown a task into subtasks
func (h *AIHandler) BreakdownTask(c *fiber.Ctx) error {
	type BreakdownTaskInput struct {
		TaskDescription string `json:"task_description"`
	}
	var input BreakdownTaskInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Cannot parse JSON"})
	}

	subtasks, err := h.aiService.BreakdownTask(c.Context(), input.TaskDescription)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to breakdown task with AI"})
	}

	return c.JSON(subtasks)
}

// Smart search for tasks
func (h *AIHandler) SmartSearch(c *fiber.Ctx) error {
	type SmartSearchInput struct {
		Query string `json:"query"`
	}
	var input SmartSearchInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Cannot parse JSON"})
	}

	userID := c.Locals("userID").(string)

	searchResponse, err := h.aiService.SmartSearch(c.Context(), input.Query)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to perform smart search with AI"})
	}

	tasks, err := h.taskRepo.SearchTasks(userID, searchResponse.Filters)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to search for tasks"})
	}

	return c.JSON(fiber.Map{
		"explanation": searchResponse.Explanation,
		"tasks":       tasks,
	})
}
