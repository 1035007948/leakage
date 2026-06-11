package controllers

import (
	"leakage-api/src/schemas"
	"leakage-api/src/seed"

	"github.com/gofiber/fiber/v2"
)

type SeedController struct{}

func NewSeedController() *SeedController {
	return &SeedController{}
}

func (c *SeedController) Reset(ctx *fiber.Ctx) error {
	if err := seed.ResetDatabase(); err != nil {
		return ctx.Status(500).JSON(schemas.APIResponse{
			Code:    500,
			Message: "重置失败: " + err.Error(),
		})
	}

	return ctx.JSON(schemas.APIResponse{
		Code:    200,
		Message: "Seed数据重置成功",
	})
}
