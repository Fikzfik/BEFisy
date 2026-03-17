package service

import (
	"fisybe/app/models"
	"fisybe/app/repository"
	"fisybe/helper"

	"github.com/gofiber/fiber/v2"
)

func CreateSystemSetting(c *fiber.Ctx) error {
	var m models.SystemSetting
	if err := c.BodyParser(&m); err != nil {
		return helper.BadRequest(c, err.Error())
	}
	if err := repository.CreateSystemSetting(c.Context(), &m); err != nil {
		return helper.InternalError(c, err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"data": m})
}

func UpdateSystemSetting(c *fiber.Ctx) error {
	key := c.Params("key")
	var m models.SystemSetting
	if err := c.BodyParser(&m); err != nil {
		return helper.BadRequest(c, err.Error())
	}
	m.SettingKey = key
	if err := repository.UpdateSystemSetting(c.Context(), &m); err != nil {
		return helper.InternalError(c, err.Error())
	}
	return c.JSON(fiber.Map{"data": m})
}

func DeleteSystemSetting(c *fiber.Ctx) error {
	key := c.Params("key")
	if err := repository.DeleteSystemSetting(c.Context(), key); err != nil {
		return helper.InternalError(c, err.Error())
	}
	return c.JSON(fiber.Map{"message": "deleted"})
}

func GetSystemSettingByKey(c *fiber.Ctx) error {
	key := c.Params("key")
	data, err := repository.GetSystemSettingByKey(c.Context(), key)
	if err != nil {
		return helper.NotFound(c, err.Error())
	}
	return c.JSON(fiber.Map{"data": data})
}

func GetSystemSettings(c *fiber.Ctx) error {
	group := c.Query("group")
	var data []models.SystemSetting
	var err error
	if group != "" {
		data, err = repository.GetSystemSettingsByGroup(c.Context(), group)
	} else {
		data, err = repository.GetAllSystemSettings(c.Context())
	}
	if err != nil {
		return helper.InternalError(c, err.Error())
	}
	return c.JSON(fiber.Map{"data": data})
}
