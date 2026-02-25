package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"todo-test/handlers"
	"todo-test/storage"
)

func main() {
	storage.LoadTodos()
	app := fiber.New()
	app.Post("/todo", handlers.AddTodo)
	app.Get("/todo", handlers.GetTodos)
	app.Delete("/todo/:id", handlers.DeleteTodo)
	app.Patch("/todo/:id/complete", handlers.CompletedTodo)
	app.Get("/counts", handlers.GetCounts)
	log.Fatal(app.Listen(":3000"))
}
