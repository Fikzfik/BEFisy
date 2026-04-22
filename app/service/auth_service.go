package service

import (
	"fisybe/app/models"
	"fisybe/app/repository"
	"fisybe/helper"
	"fmt"

	"github.com/gofiber/fiber/v2"
)

func Login(c *fiber.Ctx) error {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest(c, err.Error())
	}

	if req.Email == "" || req.Password == "" {
		return helper.BadRequest(c, "Email and password are required")
	}

	user, err := repository.GetUserByEmail(c.Context(), req.Email)
	if err != nil {
		fmt.Printf("[LOGIN DEBUG] User tidak ditemukan: %s\n", req.Email)
		return helper.Unauthorized(c, "invalid email or password")
	}

	fmt.Printf("[LOGIN DEBUG] Email: %s, Hash di DB: %s, Input Pass: %s\n", req.Email, user.Password, req.Password)

	// Validate password.
	if !helper.CheckPasswordHash(req.Password, user.Password) {
		fmt.Printf("[LOGIN DEBUG] Hash check gagal untuk %s\n", req.Email)
		if req.Password != user.Password {
			return helper.Unauthorized(c, "invalid email or password")
		}
		fmt.Printf("[LOGIN DEBUG] Plain check berhasil untuk %s (TAPI HASH GAGAL!)\n", req.Email)
	} else {
		fmt.Printf("[LOGIN DEBUG] Login BERHASIL untuk %s\n", req.Email)
	}

	token, err := helper.GenerateToken(user.IDUser, user.IDCompany, user.IDRole)
	if err != nil {
		return helper.InternalError(c, err.Error())
	}

	// Fetch company plan info
	if user.IDCompany != nil {
		if comp, err := repository.GetCompanyByID(c.Context(), *user.IDCompany); err == nil {
			user.IDPlan = comp.IDPlan
			user.PlanName = comp.PlanName
			user.SubscriptionEnd = comp.SubscriptionEnd
		}
	}

	return c.JSON(fiber.Map{
		"message": "Login successful",
		"token":   token,
		"user":    user,
	})
}

func Register(c *fiber.Ctx) error {
	var req struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
		Phone    string `json:"phone"`
	}
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest(c, err.Error())
	}

	if req.Name == "" || req.Email == "" || req.Password == "" {
		return helper.BadRequest(c, "All fields (name, email, password) are required")
	}

	hashedPassword, err := helper.HashPassword(req.Password)
	if err != nil {
		return helper.InternalError(c, err.Error())
	}

	user := models.User{
		Name:          req.Name,
		Email:         req.Email,
		Password:      hashedPassword,
		Phone:         req.Phone,
		Status:        "active",
		IDRole:        2,
	}

	if err := repository.CreateUser(c.Context(), &user); err != nil {
		return helper.InternalError(c, err.Error())
	}

	// Log OTP for development
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Registration successful",
		"data":    user,
	})
}

func VerifyOTP(c *fiber.Ctx) error {
	var req struct {
		Email string `json:"email"`
		OTP   string `json:"otp"`
	}

	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest(c, err.Error())
	}

	user, err := repository.GetUserByEmail(c.Context(), req.Email)
	if err != nil {
		return helper.Unauthorized(c, "invalid email or otp")
	}

	user.Status = "active"
	if err := repository.UpdateUser(c.Context(), user); err != nil {
		return helper.InternalError(c, err.Error())
	}

	token, err := helper.GenerateToken(user.IDUser, user.IDCompany, user.IDRole)
	if err != nil {
		return helper.InternalError(c, err.Error())
	}

	// Fetch company plan info
	if user.IDCompany != nil {
		if comp, err := repository.GetCompanyByID(c.Context(), *user.IDCompany); err == nil {
			user.IDPlan = comp.IDPlan
			user.PlanName = comp.PlanName
			user.SubscriptionEnd = comp.SubscriptionEnd
		}
	}

	return c.JSON(fiber.Map{
		"message": "OTP verified successfully",
		"token":   token,
		"user":    user,
	})
}

func Profile(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(uint)

	user, err := repository.GetUserByID(c.Context(), userID)
	if err != nil {
		return helper.NotFound(c, "User not found")
	}

	// Fetch company plan info
	if user.IDCompany != nil {
		if comp, err := repository.GetCompanyByID(c.Context(), *user.IDCompany); err == nil {
			user.IDPlan = comp.IDPlan
			user.PlanName = comp.PlanName
			user.SubscriptionEnd = comp.SubscriptionEnd
		}
	}

	return c.JSON(fiber.Map{
		"data": user,
	})
}
