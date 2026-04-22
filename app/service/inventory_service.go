package service

import (
	"fisybe/app/models"
	"fisybe/app/repository"
	"fisybe/helper"

	"github.com/gofiber/fiber/v2"
)

func CreateInventoryItem(c *fiber.Ctx) error {
	var m models.InventoryItem
	if err := c.BodyParser(&m); err != nil {
		return helper.BadRequest(c, err.Error())
	}

	if m.Status != "available" && m.Status != "out_of_stock" {
		if m.StockAvailable > 0 {
			m.Status = "available"
		} else {
			m.Status = "out_of_stock"
		}
	}

	if err := repository.CreateInventoryItem(c.Context(), &m); err != nil {
		return helper.InternalError(c, err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"data": m})
}

func GetAllInventoryItems(c *fiber.Ctx) error {
	companyID := uint(c.QueryInt("company_id"))
	data, err := repository.GetAllInventoryItems(c.Context(), companyID)
	if err != nil {
		return helper.InternalError(c, err.Error())
	}
	return c.JSON(fiber.Map{"data": data})
}

func GetInventoryItemByID(c *fiber.Ctx) error {
	id, _ := c.ParamsInt("id")
	data, err := repository.GetInventoryItemByID(c.Context(), uint(id))
	if err != nil {
		return helper.NotFound(c, err.Error())
	}
	return c.JSON(fiber.Map{"data": data})
}

func UpdateInventoryItem(c *fiber.Ctx) error {
	id, _ := c.ParamsInt("id")
	var m models.InventoryItem
	if err := c.BodyParser(&m); err != nil {
		return helper.BadRequest(c, err.Error())
	}

	if m.Status != "available" && m.Status != "out_of_stock" {
		if m.StockAvailable > 0 {
			m.Status = "available"
		} else {
			m.Status = "out_of_stock"
		}
	}

	m.IDInventory = uint(id)
	if err := repository.UpdateInventoryItem(c.Context(), &m); err != nil {
		return helper.InternalError(c, err.Error())
	}
	return c.JSON(fiber.Map{"data": m})
}

func DeleteInventoryItem(c *fiber.Ctx) error {
	id, _ := c.ParamsInt("id")
	if err := repository.DeleteInventoryItem(c.Context(), uint(id)); err != nil {
		return helper.InternalError(c, err.Error())
	}
	return c.JSON(fiber.Map{"message": "deleted"})
}
