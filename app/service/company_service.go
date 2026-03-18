package service

import (
	"fisybe/app/models"
	"fisybe/app/repository"
	"fisybe/helper"
	"time"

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
	if m.IDPlan == nil {
		idFree := uint(1) // Default to Free Plan
		m.IDPlan = &idFree
	}

	// Get authenticated user ID from context
	userID := uint(0)
	if uIDVal := c.Locals("user_id"); uIDVal != nil {
		switch v := uIDVal.(type) {
		case uint:
			userID = v
		case float64:
			userID = uint(v)
		}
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

func ActivateTrial(c *fiber.Ctx) error {
	idCompany := uint(0)
	if compIDVal := c.Locals("company_id"); compIDVal != nil {
		switch v := compIDVal.(type) {
		case uint:
			idCompany = v
		case *uint:
			if v != nil {
				idCompany = *v
			}
		case float64:
			idCompany = uint(v)
		}
	}

	if idCompany == 0 {
		// Fallback: check if the user has a company_id in their record
		userID := uint(0)
		if uIDVal := c.Locals("user_id"); uIDVal != nil {
			switch v := uIDVal.(type) {
			case uint:
				userID = v
			case float64:
				userID = uint(v)
			}
		}

		if userID != 0 {
			user, _ := repository.GetUserByID(c.Context(), userID)
			if user != nil && user.IDCompany != nil {
				idCompany = *user.IDCompany
			}
		}
	}

	if idCompany == 0 {
		return helper.BadRequest(c, "Company ID not found in token or user record")
	}

	company, err := repository.GetCompanyByID(c.Context(), idCompany)
	if err != nil {
		return helper.NotFound(c, "Company not found")
	}

	if company.IDPlan != nil && *company.IDPlan != 1 {
		return helper.BadRequest(c, "Company already has a non-free plan or active trial")
	}

	// Activate 7-day trial
	trialEnds := time.Now().AddDate(0, 0, 7)
	company.SubscriptionEnd = &trialEnds
	idStarter := uint(2) // Move to Starter for trial
	company.IDPlan = &idStarter
	company.PlanName = "Starter" // Populate plan name

	if err := repository.UpdateCompany(c.Context(), company); err != nil {
		return helper.InternalError(c, err.Error())
	}

	return c.JSON(fiber.Map{
		"message": "Trial activated for 7 days",
		"data":    company,
	})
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

func UpdateSubscription(c *fiber.Ctx) error {
	var req struct {
		IDPlan uint `json:"id_plan"`
	}
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest(c, err.Error())
	}

	idCompany := uint(0)
	if compIDVal := c.Locals("company_id"); compIDVal != nil {
		switch v := compIDVal.(type) {
		case uint:
			idCompany = v
		case float64:
			idCompany = uint(v)
		}
	}

	if idCompany == 0 {
		// Fallback to user record
		uIDVal := c.Locals("user_id")
		userID := uint(0)
		if uIDVal != nil {
			switch v := uIDVal.(type) {
			case uint:
				userID = v
			case float64:
				userID = uint(v)
			}
		}

		if userID != 0 {
			user, _ := repository.GetUserByID(c.Context(), userID)
			if user != nil && user.IDCompany != nil {
				idCompany = *user.IDCompany
			}
		}
	}

	if idCompany == 0 {
		return helper.BadRequest(c, "Company ID not found")
	}

	company, err := repository.GetCompanyByID(c.Context(), idCompany)
	if err != nil {
		return helper.NotFound(c, "Company not found")
	}

	plan, err := repository.GetPlanByID(c.Context(), req.IDPlan)
	if err != nil {
		return helper.NotFound(c, "Plan not found")
	}

	company.IDPlan = &req.IDPlan
	company.PlanName = plan.Name
	// Set 30 days from now
	end := time.Now().AddDate(0, 0, 30)
	company.SubscriptionEnd = &end

	if err := repository.UpdateCompany(c.Context(), company); err != nil {
		return helper.InternalError(c, err.Error())
	}

	return c.JSON(fiber.Map{
		"message": "Subscription updated successfully",
		"data":    company,
	})
}

func DeleteCompany(c *fiber.Ctx) error {
	id, _ := c.ParamsInt("id")
	if err := repository.DeleteCompany(c.Context(), uint(id)); err != nil {
		return helper.InternalError(c, err.Error())
	}
	return c.JSON(fiber.Map{"message": "deleted"})
}
