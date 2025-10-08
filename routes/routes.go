package routes

import (
    "bookreview/handlers"
    "github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
    api := app.Group("/api")
    api.Get("/books", handlers.GetBooks)
    api.Get("/books/:id", handlers.GetBook)
    api.Post("/books", handlers.AddBook)
    api.Put("/books/:id", handlers.UpdateBook)
    api.Delete("/books/:id", handlers.DeleteBook)
}


