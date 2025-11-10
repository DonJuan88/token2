package handlers

import (
	"context"
	"net/http"

	"github.com/DonJuan88/token2/ent/user"
	"github.com/DonJuan88/token2/models"
	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"

	"github.com/DonJuan88/token2/ent"
)



// ✅ Register new user
func (h *AuthHandler) Register(c echo.Context) error {
	var body models.RegisterRequest
	if err := c.Bind(&body); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"error": "Invalid input",
		})
	}

	// 🔍 Check if email already exists
	_, err := h.Client.User.
		Query().
		Where(user.EmailEQ(body.Email)).
		Only(context.Background())

	if err == nil {
		// Found existing user
		return c.JSON(http.StatusBadRequest, echo.Map{
			"error": "Email already registered",
		})
	} else if !ent.IsNotFound(err) {
		// Unexpected DB error
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"error": "Database error",
		})
	}

	if body.ConfirmPassword != body.Password {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"error": "Password is not match",
		})
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(body.Password), bcrypt.DefaultCost)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"error": "Failed to hash password",
		})
	}

	// Save to database
	u, err := h.Client.User.
		Create().
		SetUsername(body.Username).
		SetEmail(body.Email).
		SetPassword(string(hashedPassword)).
		Save(context.Background())

	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusCreated, echo.Map{
		"message": "User registered successfully",
		"user":    u,
	})
}
