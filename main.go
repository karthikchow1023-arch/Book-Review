package main

import (
    "bookreview/database"
    "bookreview/routes"
    "github.com/gofiber/fiber/v2"
    "log"
)

func main() {
    app := fiber.New()

    // Connect DB
    database.ConnectPostgres()
    // database.ConnectRedis() // Optional Redis

    // Routes
    routes.SetupRoutes(app)

    log.Fatal(app.Listen(":3000"))
}
