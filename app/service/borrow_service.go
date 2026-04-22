package service

import (
	"fisybe/app/models"
	"fisybe/app/repository"
	"fisybe/helper"
	"time"

	"github.com/gofiber/fiber/v2"
)

func CreateBorrowRequest(c *fiber.Ctx) error {
	var b models.BorrowRequest
	if err := c.BodyParser(&b); err != nil {
		return helper.BadRequest(c, err.Error())
	}

	b.CompanyID = helper.GetCompanyID(c)
	b.UserID = helper.GetUserID(c)
	b.Status = "pending"

	// Check inventory exists and has enough stock
	inv, err := repository.GetInventoryItemByID(c.Context(), b.InventoryID)
	if err != nil {
		return helper.NotFound(c, "Inventory item not found")
	}

	if inv.StockAvailable < b.Quantity {
		return helper.BadRequest(c, "Insufficient available stock")
	}

	if err := repository.CreateBorrowRequest(c.Context(), &b); err != nil {
		return helper.InternalError(c, err.Error())
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"data": b})
}

func GetAllBorrowRequests(c *fiber.Ctx) error {
	companyID := helper.GetCompanyID(c)
	data, err := repository.GetAllBorrowRequests(c.Context(), companyID)
	if err != nil {
		return helper.InternalError(c, err.Error())
	}
	return c.JSON(fiber.Map{"data": data})
}

func UpdateBorrowStatus(c *fiber.Ctx) error {
	id, _ := c.ParamsInt("id")
	var req struct {
		Status string `json:"status"` // approved, rejected, returned
		Notes  string `json:"notes"`
	}
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest(c, err.Error())
	}

	existing, err := repository.GetBorrowRequestByID(c.Context(), uint(id))
	if err != nil {
		return helper.NotFound(c, "Request not found")
	}

	if existing.CompanyID != helper.GetCompanyID(c) {
		return helper.Forbidden(c, "Unauthorized")
	}

	// Logic based on status transition
	now := time.Now()
	adminID := helper.GetUserID(c)
	existing.Status = req.Status
	existing.ActionDate = &now
	existing.ActionBy = &adminID
	existing.Notes = req.Notes

	// Handle stock changes
	inv, _ := repository.GetInventoryItemByID(c.Context(), existing.InventoryID)
	if req.Status == "approved" && existing.Status != "approved" {
		inv.StockAvailable -= existing.Quantity
		repository.UpdateInventoryItem(c.Context(), inv)
	} else if req.Status == "returned" && existing.Status != "returned" {
		inv.StockAvailable += existing.Quantity
		existing.ReturnDate = &now
		repository.UpdateInventoryItem(c.Context(), inv)
	}

	if err := repository.UpdateBorrowRequest(c.Context(), existing); err != nil {
		return helper.InternalError(c, err.Error())
	}

	return c.JSON(fiber.Map{"data": existing})
}
