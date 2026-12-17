package withOutMongo

import (
	"fmt"
	"log"
	"os"

	"github.com/gofiber/fiber/v3"
	"github.com/joho/godotenv"
)

type Todo struct {
	ID        int    `json:"id"`
	Completed bool   `json:"completed"`
	Body      string `json:"body"`
}

func withOutMongo() {
	app := fiber.New()
	todos := []Todo{}

	if err := godotenv.Load(".env"); err != nil {
		log.Fatal("Error loading .env file")
	}

	PORT := os.Getenv("PORT")

	// GET
	app.Get("/", func(c fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(todos)
	})

	// POST
	app.Post("/api/todos", func(ctx fiber.Ctx) error {
		todo := &Todo{}

		if err := ctx.Bind().Body(&todo); err != nil {
			return err
		}

		if todo.Body == "" {
			return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Todo body is required !"})
		}

		todo.ID = len(todos) + 1
		todos = append(todos, *todo)

		return ctx.Status(fiber.StatusCreated).JSON(todo)
	})

	// UPDATE
	app.Patch("/api/todos/:id", func(ctx fiber.Ctx) error {
		id := ctx.Params("id")

		for i, todo := range todos {
			if fmt.Sprint(todo.ID) == id {
				todos[i].Completed = !todos[i].Completed
				return ctx.Status(fiber.StatusOK).JSON(todos[i])
			}
		}
		return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Todo not found"})
	})

	// DELETE
	app.Delete("/api/todos/:id", func(ctx fiber.Ctx) error {
		id := ctx.Params("id")

		for i, todo := range todos {
			if fmt.Sprint(todo.ID) == id {
				todos = append(todos[:i], todos[i+1:]...)
				return ctx.Status(fiber.StatusOK).JSON(fiber.Map{"success": true})
			}
		}

		return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Todo not found"})

	})

	log.Fatal(app.Listen(":" + PORT))
}
