package handler

import (
	"html/template"

	"github.com/gofiber/fiber/v2"
	"sniptest/internal/domain"
	"sniptest/internal/usecase"
)

// SnipHandler handles HTTP requests for snippets
type SnipHandler struct {
	usecase      *usecase.SnipUsecase
	snipTemplate *template.Template
}

// NewSnipHandler creates a new snippet handler
func NewSnipHandler(uc *usecase.SnipUsecase) *SnipHandler {
	// Load template from file
	tmpl := template.Must(template.ParseFiles("templates/snip.html"))
	
	return &SnipHandler{
		usecase:      uc,
		snipTemplate: tmpl,
	}
}

// CreateSnip handles POST /api/v1/snips
func (h *SnipHandler) CreateSnip(c *fiber.Ctx) error {
	var req domain.CreateSnipRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	resp, err := h.usecase.CreateSnip(c.UserContext(), req)
	if err != nil {
		if err == domain.ErrInvalidInput {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": err.Error(),
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Internal server error",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(resp)
}

// GetSnip handles GET /s/:code
func (h *SnipHandler) GetSnip(c *fiber.Ctx) error {
	code := c.Params("code")
	if code == "" {
		return c.Status(fiber.StatusBadRequest).SendString("Code is required")
	}

	snip, err := h.usecase.GetSnip(c.UserContext(), code)
	if err != nil {
		if err == domain.ErrSnipNotFound {
			return c.Status(fiber.StatusNotFound).SendString("Snippet not found")
		}
		return c.Status(fiber.StatusInternalServerError).SendString("Internal server error")
	}

	// Render HTML page from template
	c.Set("Content-Type", "text/html; charset=utf-8")
	return h.snipTemplate.Execute(c.Response().BodyWriter(), snip)
}
