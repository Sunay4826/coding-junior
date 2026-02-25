package handlers

import (
	"strings"
	"time"

	"todo-test/models"
	"todo-test/storage"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func AddTodo(c *fiber.Ctx) error {
	var body struct {
		Title string `json:"title"`
	}

	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}
	title := strings.TrimSpace(body.Title)
	if title == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "title is required",
		})
	}

	todo := models.Todo{
		ID:        uuid.New().String(),
		Title:     title,
		Completed: false,
		CreatedAt: time.Now(),
	}

	storage.Mutex.Lock()
	defer storage.Mutex.Unlock()

	storage.Todos = append(storage.Todos, todo)
	storage.SaveTodos()

	return c.Status(fiber.StatusCreated).JSON(todo)
}

func GetTodos(c *fiber.Ctx) error {
	storage.Mutex.Lock()
	defer storage.Mutex.Unlock()

	return c.JSON(storage.Todos)
}

func DeleteTodo(c *fiber.Ctx) error {
	id := c.Params("id")

	storage.Mutex.Lock()
	defer storage.Mutex.Unlock()

	for i, t := range storage.Todos {
		if t.ID == id {
			storage.Todos = append(storage.Todos[:i], storage.Todos[i+1:]...)
			storage.SaveTodos()
			return c.SendStatus(fiber.StatusNoContent)
		}
	}

	return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
		"error": "todo not found",
	})
}

func CompletedTodo(c *fiber.Ctx) error {
	id := c.Params("id")

	storage.Mutex.Lock()
	defer storage.Mutex.Unlock()

	for i := range storage.Todos {
		if storage.Todos[i].ID == id {

			// Make all false
			for j := range storage.Todos {
				storage.Todos[j].Completed = false
			}

			storage.Todos[i].Completed = true
			storage.SaveTodos()

			return c.JSON(storage.Todos[i])
		}
	}

	return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
		"error": "todo not found",
	})
}

func GetCounts(c *fiber.Ctx) error {
	storage.Mutex.Lock()
	defer storage.Mutex.Unlock()

	total := len(storage.Todos)
	completed := 0

	for _, t := range storage.Todos {
		if t.Completed {
			completed++
		}
	}

	return c.JSON(fiber.Map{
		"total":     total,
		"completed": completed,
		"pending":   total - completed,
	})
}
