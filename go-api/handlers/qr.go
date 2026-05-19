package handlers

import (
	"github.com/gofiber/fiber/v2"
	"got-api/services"
)

func QRDecompose(c *fiber.Ctx) error {
	var req services.MatrixRequest

	if err := c.BodyParser(&req); err != nil {
		return err
	}

	result, err := services.ProcessQRDecomposition(req)
	if err != nil {
		if fiberErr, ok := err.(*fiber.Error); ok {
			return fiberErr
		}
		return err
	}

	return c.JSON(result)
}
