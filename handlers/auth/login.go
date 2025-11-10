package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/DonJuan88/token2/config"
	"github.com/DonJuan88/token2/ent"
	"github.com/DonJuan88/token2/ent/user"
	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct {
	Client *ent.Client
}

func (h *AuthHandler) Login(c echo.Context) error {
	type LoginRequest struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	var body LoginRequest
	if err := c.Bind(&body); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"error": "invalid input",
		})
	}

	ctx := context.Background()

	// ✅ Correct query using user.EmailEQ
	u, err := h.Client.User.
		Query().
		Where(user.EmailEQ(body.Email)).
		Only(ctx)

	if err != nil {
		return c.JSON(http.StatusUnauthorized, echo.Map{
			"error": "email not found",
		})
	}

	// ✅ Check password
	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(body.Password)); err != nil {
		return c.JSON(http.StatusUnauthorized, echo.Map{
			"error": "invalid password",
		})
	}

	// ✅ Create JWT token
	claims := jwt.MapClaims{
		"username": u.Username,
		"role":     u.Role,
		"exp":      time.Now().Add(time.Hour * 24).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(config.ENV.TOKEN_LOGIN))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"error": "failed to generate token",
		})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"message": "login successful",
		"token":   signed,
	})
}
