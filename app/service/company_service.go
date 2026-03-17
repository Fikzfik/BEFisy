package service

import (
	"fisybe/app/models"
	"fisybe/app/repository"
	"fisybe/helper"

	"github.com/gofiber/fiber/v2"
)

func CreateCompany(c *fiber.Ctx) error {
	var m models.Company
	if err := c.BodyParser(&m); err != nil {
		return helper.BadRequest(c, err.Error())
	}

	m.Status = "active"
	m.MaxUser = 5
	m.StorageLimitMB = 200
	idPlan := uint(1)
	m.IDPlan = &idPlan
	m.IsSuspended = false

	// Get authenticated user ID from context
	userID := uint(0)
	if uIDVal := c.Locals("user_id"); uIDVal != nil {
		userID = uIDVal.(uint)
		m.OwnerID = &userID
	}

	if err := repository.CreateCompany(c.Context(), &m); err != nil {
		return helper.InternalError(c, err.Error())
	}

	// Link creating user to this company as Admin
	if userID != 0 {
		user, err := repository.GetUserByID(c.Context(), userID)
		if err == nil {
			idComp := m.IDCompany
			user.IDCompany = &idComp
			user.IDRole = 1 // Admin
			repository.UpdateUser(c.Context(), user)
		}
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"data": m})
}

func GetAllCompanies(c *fiber.Ctx) error {
	data, err := repository.GetAllCompanies(c.Context())
	if err != nil {
		return helper.InternalError(c, err.Error())
	}
	return c.JSON(fiber.Map{"data": data})
}

func GetCompanyByID(c *fiber.Ctx) error {
	id, _ := c.ParamsInt("id")
	data, err := repository.GetCompanyByID(c.Context(), uint(id))
	if err != nil {
		return helper.NotFound(c, err.Error())
	}
	return c.JSON(fiber.Map{"data": data})
}

func UpdateCompany(c *fiber.Ctx) error {
	id, _ := c.ParamsInt("id")
	var m models.Company
	if err := c.BodyParser(&m); err != nil {
		return helper.BadRequest(c, err.Error())
	}
	m.IDCompany = uint(id)
	if err := repository.UpdateCompany(c.Context(), &m); err != nil {
		return helper.InternalError(c, err.Error())
	}
	return c.JSON(fiber.Map{"data": m})
}

func DeleteCompany(c *fiber.Ctx) error {
	id, _ := c.ParamsInt("id")
	if err := repository.DeleteCompany(c.Context(), uint(id)); err != nil {
		return helper.InternalError(c, err.Error())
	}
	return c.JSON(fiber.Map{"message": "deleted"})
}
