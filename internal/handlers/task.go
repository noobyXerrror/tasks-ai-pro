package handlers

import (
	"ai-task-manager/internal/models"
	"ai-task-manager/internal/repository"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type TaskHandler struct {
	taskRepo *repository.TaskRepository
}

func NewTaskHandler(taskRepo *repository.TaskRepository) *TaskHandler {
	return &TaskHandler{taskRepo: taskRepo}
}

// Create a new task
func (h *TaskHandler) CreateTask(c *fiber.Ctx) error {
	type CreateTaskInput struct {
		Title       string `json:"title"`
		Description string `json:"description"`
	}
	var input CreateTaskInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Cannot parse JSON"})
	}

	userID := c.Locals("userID").(string)
	uid, err := uuid.Parse(userID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to parse user ID"})
	}

	task := models.Task{
		Title:       input.Title,
		Description: input.Description,
		UserID:      uid,
	}

	if err := h.taskRepo.CreateTask(&task); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create task"})
	}

	return c.Status(fiber.StatusCreated).JSON(task)
}

// Get all tasks for a user
func (h *TaskHandler) GetTasks(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)

	page := c.QueryInt("page", 1)
	limit := c.QueryInt("limit", 10)

	tasks, err := h.taskRepo.GetTasksByUserID(userID, page, limit)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to get tasks"})
	}
	return c.JSON(tasks)
}

// Get a single task by ID
func (h *TaskHandler) GetTask(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)
	taskID := c.Params("id")

	task, err := h.taskRepo.GetTaskByID(taskID, userID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Task not found"})
	}
	return c.JSON(task)
}

// Update a task
func (h *TaskHandler) UpdateTask(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)
	taskID := c.Params("id")

	task, err := h.taskRepo.GetTaskByID(taskID, userID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Task not found"})
	}

	type UpdateTaskInput struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		Status      string `json:"status"`
	}
	var input UpdateTaskInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Cannot parse JSON"})
	}

	task.Title = input.Title
	task.Description = input.Description
	task.Status = input.Status

	if err := h.taskRepo.UpdateTask(task); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update task"})
	}
	return c.JSON(task)
}

// Delete a task
func (h *TaskHandler) DeleteTask(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)
	taskID := c.Params("id")

	if err := h.taskRepo.DeleteTask(taskID, userID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to delete task"})
	}
	return c.SendStatus(fiber.StatusNoContent)
}