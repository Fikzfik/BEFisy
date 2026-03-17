package service

import (
	"fisybe/app/models"
	"fisybe/app/repository"
	"fisybe/helper"

	"github.com/gofiber/fiber/v2"
)

func LogActivity(c *fiber.Ctx) error {
	var log models.ActivityLog
	if err := c.BodyParser(&log); err != nil {
		return helper.BadRequest(c, err.Error())
	}
	if err := repository.CreateActivityLog(c.Context(), &log); err != nil {
		return helper.InternalError(c, err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"data": log})
}

func GetLogByID(c *fiber.Ctx) error {
	id, _ := c.ParamsInt("id")
	data, err := repository.GetActivityLogByID(c.Context(), uint(id))
	if err != nil {
		return helper.NotFound(c, err.Error())
	}
	return c.JSON(fiber.Map{"data": data})
}

func GetAllLogs(c *fiber.Ctx) error {
	data, err := repository.GetAllActivityLogs(c.Context())
	if err != nil {
		return helper.InternalError(c, err.Error())
	}
	return c.JSON(fiber.Map{"data": data})
}

func GetLogsByCompany(c *fiber.Ctx) error {
	companyID := uint(c.QueryInt("company_id"))
	data, err := repository.GetActivityLogsByCompany(c.Context(), companyID)
	if err != nil {
		return helper.InternalError(c, err.Error())
	}
	return c.JSON(fiber.Map{"data": data})
}

func GetLogsByUser(c *fiber.Ctx) error {
	userID := uint(c.QueryInt("user_id"))
	data, err := repository.GetActivityLogsByUser(c.Context(), userID)
	if err != nil {
		return helper.InternalError(c, err.Error())
	}
	return c.JSON(fiber.Map{"data": data})
}
