package http

import (
	_ "embed"

	"github.com/gofiber/fiber/v2"
	fiberSwagger "github.com/gofiber/swagger"

	_ "puasa-sunnah/internal/domains/swagger/generated"
)

//go:embed llms.txt
var llmsText string

func Register(server *fiber.App) {
	server.Get("/llms.txt", func(c *fiber.Ctx) error {
		c.Set(fiber.HeaderContentType, "text/plain; charset=utf-8")
		c.Set(fiber.HeaderCacheControl, "public, max-age=3600")

		return c.SendString(llmsText)
	})

	server.Get("/swagger/*", fiberSwagger.New(fiberSwagger.Config{
		InstanceName:           "swagger",
		Title:                  "Puasa Sunnah API Documentation",
		DeepLinking:            true,
		DisplayRequestDuration: true,
		DocExpansion:           "list",
		Filter:                 fiberSwagger.FilterConfig{Enabled: true},
		PersistAuthorization:   true,
		TryItOutEnabled:        true,
	}))
}
