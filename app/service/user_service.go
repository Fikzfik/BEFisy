package service

import (
	"fisybe/app/models"
	"fisybe/app/repository"
	"fisybe/helper"

	"github.com/gofiber/fiber/v2"
)

func CreateUser(c *fiber.Ctx) error {
	var m models.User
	if err := c.BodyParser(&m); err != nil {
		return helper.BadRequest(c, err.Error())
	}

	if m.Password != "" {
		hashedPassword, err := helper.HashPassword(m.Password)
		if err != nil {
			return helper.InternalError(c, err.Error())
		}
		m.Password = hashedPassword
	}

	m.Status = "active"
	m.IDRole = 2 // Member
	if err := repository.CreateUser(c.Context(), &m); err != nil {
		return helper.InternalError(c, err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"data": m})
}

func GetAllUsers(c *fiber.Ctx) error {
	data, err := repository.GetAllUsers(c.Context())
	if err != nil {
		return helper.InternalError(c, err.Error())
	}
	return c.JSON(fiber.Map{"data": data})
}

func GetUserByID(c *fiber.Ctx) error {
	id, _ := c.ParamsInt("id")
	data, err := repository.GetUserByID(c.Context(), uint(id))
	if err != nil {
		return helper.NotFound(c, err.Error())
	}
	return c.JSON(fiber.Map{"data": data})
}

func UpdateUser(c *fiber.Ctx) error {
	id, _ := c.ParamsInt("id")
	var m models.User
	if err := c.BodyParser(&m); err != nil {
		return helper.BadRequest(c, err.Error())
	}
	m.IDUser = uint(id)
	if err := repository.UpdateUser(c.Context(), &m); err != nil {
		return helper.InternalError(c, err.Error())
	}
	return c.JSON(fiber.Map{"data": m})
}

func DeleteUser(c *fiber.Ctx) error {
	id, _ := c.ParamsInt("id")
	if err := repository.DeleteUser(c.Context(), uint(id)); err != nil {
		return helper.InternalError(c, err.Error())
	}
	return c.JSON(fiber.Map{"message": "deleted"})
}
