package service

import (
	"fisybe/app/models"
	"fisybe/app/repository"
	"fisybe/helper"

	"github.com/gofiber/fiber/v2"
)

func CreateSubscriptionTransaction(c *fiber.Ctx) error {
	var m models.SubscriptionTransaction
	if err := c.BodyParser(&m); err != nil {
		return helper.BadRequest(c, err.Error())
	}
	if err := repository.CreateSubscriptionTransaction(c.Context(), &m); err != nil {
		return helper.InternalError(c, err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"data": m})
}

func GetAllSubscriptionTransactions(c *fiber.Ctx) error {
	companyID := uint(c.QueryInt("company_id"))
	data, err := repository.GetAllSubscriptionTransactions(c.Context(), companyID)
	if err != nil {
		return helper.InternalError(c, err.Error())
	}
	return c.JSON(fiber.Map{"data": data})
}

func GetSubscriptionTransactionByID(c *fiber.Ctx) error {
	id, _ := c.ParamsInt("id")
	data, err := repository.GetSubscriptionTransactionByID(c.Context(), uint(id))
	if err != nil {
		return helper.NotFound(c, err.Error())
	}
	return c.JSON(fiber.Map{"data": data})
}

func UpdateSubscriptionTransaction(c *fiber.Ctx) error {
	id, _ := c.ParamsInt("id")
	var m models.SubscriptionTransaction
	if err := c.BodyParser(&m); err != nil {
		return helper.BadRequest(c, err.Error())
	}
	m.IDTransaction = uint(id)
	if err := repository.UpdateSubscriptionTransaction(c.Context(), &m); err != nil {
		return helper.InternalError(c, err.Error())
	}
	return c.JSON(fiber.Map{"data": m})
}

func DeleteSubscriptionTransaction(c *fiber.Ctx) error {
	id, _ := c.ParamsInt("id")
	if err := repository.DeleteSubscriptionTransaction(c.Context(), uint(id)); err != nil {
		return helper.InternalError(c, err.Error())
	}
	return c.JSON(fiber.Map{"message": "deleted"})
}
