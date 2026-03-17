package service

import (
	"fisybe/app/models"
	"fisybe/app/repository"
	"fisybe/helper"

	"github.com/gofiber/fiber/v2"
)

func CreateFile(c *fiber.Ctx) error {
	var m models.File
	if err := c.BodyParser(&m); err != nil {
		return helper.BadRequest(c, err.Error())
	}
	if err := repository.CreateFile(c.Context(), &m); err != nil {
		return helper.InternalError(c, err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"data": m})
}

func GetFilesByCompany(c *fiber.Ctx) error {
	companyID, _ := c.ParamsInt("company_id")
	data, err := repository.GetFilesByCompany(c.Context(), uint(companyID))
	if err != nil {
		return helper.InternalError(c, err.Error())
	}
	return c.JSON(fiber.Map{"data": data})
}

func DeleteFile(c *fiber.Ctx) error {
	id, _ := c.ParamsInt("id")
	if err := repository.DeleteFile(c.Context(), uint(id)); err != nil {
		return helper.InternalError(c, err.Error())
	}
	return c.JSON(fiber.Map{"message": "deleted"})
}
