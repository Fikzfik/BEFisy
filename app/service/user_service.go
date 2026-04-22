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

	if m.Password == "" {
		m.Password = "password123" // Default password
	}
	
	hashedPassword, err := helper.HashPassword(m.Password)
	if err != nil {
		return helper.InternalError(c, err.Error())
	}
	m.Password = hashedPassword

	// Get authenticated user's company ID
	companyID := helper.GetCompanyID(c)
	m.IDCompany = &companyID

	m.Status = "active"
	m.IDRole = 3 // User (Karyawan biasa)
	if err := repository.CreateUser(c.Context(), &m); err != nil {
		return helper.InternalError(c, err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"data": m})
}

func GetAllUsers(c *fiber.Ctx) error {
	companyID := helper.GetCompanyID(c)
	data, err := repository.GetAllUsers(c.Context(), companyID)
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

	existing, err := repository.GetUserByID(c.Context(), uint(id))
	if err != nil {
		return helper.NotFound(c, "User not found")
	}

	// Security: Only same company admin can update
	if existing.IDCompany == nil || *existing.IDCompany != helper.GetCompanyID(c) {
		return helper.Forbidden(c, "No access to this user")
	}

	m.IDUser = uint(id)
	m.IDCompany = existing.IDCompany // Keep company locked
	if err := repository.UpdateUser(c.Context(), &m); err != nil {
		return helper.InternalError(c, err.Error())
	}
	return c.JSON(fiber.Map{"data": m})
}

func DeleteUser(c *fiber.Ctx) error {
	id, _ := c.ParamsInt("id")
	
	existing, err := repository.GetUserByID(c.Context(), uint(id))
	if err != nil {
		return helper.NotFound(c, "User not found")
	}

	if existing.IDCompany == nil || *existing.IDCompany != helper.GetCompanyID(c) {
		return helper.Forbidden(c, "No access")
	}

	if err := repository.DeleteUser(c.Context(), uint(id)); err != nil {
		return helper.InternalError(c, err.Error())
	}
	return c.JSON(fiber.Map{"message": "deleted"})
}
