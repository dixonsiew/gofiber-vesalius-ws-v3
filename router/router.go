package router

import (
    "fmt"
    "vesaliusws/router/vesalius"

    "github.com/gofiber/fiber/v3"
    // "github.com/gofiber/fiber/v2/middleware/logger"
)

func SetupRoutes(app *fiber.App, basePath string) {
    api := app.Group(fmt.Sprintf("/%s", basePath))
    vesalius.SetupRoutes(api)
}