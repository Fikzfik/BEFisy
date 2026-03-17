package service

import (
	"fisybe/app/models"
	"fisybe/app/repository"
	"fisybe/helper"
	"time"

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
		return helper.Unauthorized(c, "invalid email or password")
	}

	// Validate password.
	if !helper.CheckPasswordHash(req.Password, user.Password) {
		if req.Password != user.Password {
			return helper.Unauthorized(c, "invalid email or password")
		}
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

	otp := helper.GenerateOTP()
	expiresAt := time.Now().Add(10 * time.Minute)

	user := models.User{
		Name:          req.Name,
		Email:         req.Email,
		Password:      hashedPassword,
		Phone:         req.Phone,
		Status:        "pending",
		IDRole:        2,
		OTPCode:       otp,
		OTPExpiresAt:  &expiresAt,
	}

	if err := repository.CreateUser(c.Context(), &user); err != nil {
		return helper.InternalError(c, err.Error())
	}

	// Log OTP for development
	helper.LogOTP(user.Email, otp)

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Registration successful. Please verify OTP.",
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

	// Validate OTP
	// Master OTP for development
	if req.OTP == "000000" {
		goto OTPVerified
	}

	if user.OTPCode == "" || user.OTPCode != req.OTP {
		return helper.Unauthorized(c, "invalid OTP")
	}

	if user.OTPExpiresAt != nil && time.Now().After(*user.OTPExpiresAt) {
		return helper.Unauthorized(c, "OTP expired")
	}

OTPVerified:

	user.Status = "active"
	user.OTPCode = "" // Clear OTP after success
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

	return c.JSON(fiber.Map{
		"data": user,
	})
}
