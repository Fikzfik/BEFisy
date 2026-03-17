package service

import (
	"fisybe/app/models"
	"fisybe/app/repository"
	"fisybe/helper"

	"github.com/gofiber/fiber/v2"
)

func CreateLoginLog(c *fiber.Ctx) error {
	var m models.LoginLog
	if err := c.BodyParser(&m); err != nil {
		return helper.BadRequest(c, err.Error())
	}
	if err := repository.CreateLoginLog(c.Context(), &m); err != nil {
		return helper.InternalError(c, err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"data": m})
}

func GetLoginLogsByUser(c *fiber.Ctx) error {
	userID, _ := c.ParamsInt("userId")
	data, err := repository.GetLoginLogsByUser(c.Context(), uint(userID))
	if err != nil {
		return helper.InternalError(c, err.Error())
	}
	return c.JSON(fiber.Map{"data": data})
}
