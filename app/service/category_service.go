package service

import (
	"fisybe/app/models"
	"fisybe/app/repository"
	"fisybe/helper"

	"github.com/gofiber/fiber/v2"
)

func CreateCategory(c *fiber.Ctx) error {
	var m models.Category
	if err := c.BodyParser(&m); err != nil {
		return helper.BadRequest(c, err.Error())
	}

	// Security: Override from token
	m.CompanyID = helper.GetCompanyID(c)
	uid := helper.GetUserID(c)
	m.CreatedBy = &uid

	if err := repository.CreateCategory(c.Context(), &m); err != nil {
		return helper.InternalError(c, err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"data": m})
}

func GetAllCategories(c *fiber.Ctx) error {
	companyID := helper.GetCompanyID(c)
	data, err := repository.GetAllCategories(c.Context(), companyID)
	if err != nil {
		return helper.InternalError(c, err.Error())
	}
	return c.JSON(fiber.Map{"data": data})
}

func GetCategoryByID(c *fiber.Ctx) error {
	id, _ := c.ParamsInt("id")
	data, err := repository.GetCategoryByID(c.Context(), uint(id))
	if err != nil {
		return helper.NotFound(c, err.Error())
	}
	return c.JSON(fiber.Map{"data": data})
}

func UpdateCategory(c *fiber.Ctx) error {
	id, _ := c.ParamsInt("id")
	var m models.Category
	if err := c.BodyParser(&m); err != nil {
		return helper.BadRequest(c, err.Error())
	}

	// Security check
	existing, err := repository.GetCategoryByID(c.Context(), uint(id))
	if err != nil {
		return helper.NotFound(c, "Category not found")
	}
	if existing.CompanyID != helper.GetCompanyID(c) {
		return helper.Forbidden(c, "No access")
	}

	m.IDCategory = uint(id)
	m.CompanyID = existing.CompanyID
	if err := repository.UpdateCategory(c.Context(), &m); err != nil {
		return helper.InternalError(c, err.Error())
	}
	return c.JSON(fiber.Map{"data": m})
}

func DeleteCategory(c *fiber.Ctx) error {
	id, _ := c.ParamsInt("id")

	// Security check
	existing, err := repository.GetCategoryByID(c.Context(), uint(id))
	if err != nil {
		return helper.NotFound(c, "Category not found")
	}
	if existing.CompanyID != helper.GetCompanyID(c) {
		return helper.Forbidden(c, "No access")
	}

	if err := repository.DeleteCategory(c.Context(), uint(id)); err != nil {
		return helper.InternalError(c, err.Error())
	}
	return c.JSON(fiber.Map{"message": "deleted"})
}
