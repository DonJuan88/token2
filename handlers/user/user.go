package handler

import (
	"context"
	"fmt"
	"net/http"

	"github.com/DonJuan88/token2/ent"
	"github.com/DonJuan88/token2/ent/user"
	"github.com/DonJuan88/token2/models"
	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"
)

type UserHandler struct {
	Client *ent.Client
}

func (h *UserHandler) GetUsers(c echo.Context) error {
	users, err := h.Client.User.Query().All(context.Background())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, users)
}

func (h *UserHandler) GetUserByUsername(c echo.Context) error {
	username := c.Param("username")
	u, err := h.Client.User.
		Query().
		Where(user.UsernameEQ(username)).
		Only(context.Background())

	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{
			"error": "User not found",
		})
	}
	return c.JSON(http.StatusOK, u)
}

func (h *UserHandler) CreateUser(c echo.Context) error {
	var body models.RegisterRequest
	if err := c.Bind(&body); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"error": "Invalid input",
		})
	}

	ctx := context.Background()

	// Check duplicate email
	_, err := h.Client.User.Query().Where(user.EmailEQ(body.Email)).Only(ctx)
	if err == nil {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"error": "Email already registered",
		})
	}

	u, err := h.Client.User.
		Create().
		SetUsername(body.Username).
		SetEmail(body.Email).
		SetPassword(body.Password). // you can hash it in utils
		Save(ctx)

	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusCreated, u)
}
func (h *UserHandler) UpdateUserByUsername(c echo.Context) error {
	username := c.Param("username")

	type UpdateUserRequest struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	var body UpdateUserRequest
	if err := c.Bind(&body); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid input"})
	}

	// Optional: hash password if updated
	var hashedPassword []byte
	var err error
	if body.Password != "" {
		hashedPassword, err = bcrypt.GenerateFromPassword([]byte(body.Password), bcrypt.DefaultCost)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to hash password"})
		}
	}

	// 🔍 Update based on username
	q := h.Client.User.Update().Where(user.UsernameEQ(username))
	if body.Email != "" {
		q = q.SetEmail(body.Email)
	}
	if body.Password != "" {
		q = q.SetPassword(string(hashedPassword))
	}

	updated, err := q.Save(context.Background())
	if err != nil {
		if ent.IsNotFound(err) {
			return c.JSON(http.StatusNotFound, echo.Map{"error": "User not found"})
		}
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"message": "User updated successfully",
		"user":    updated,
	})
}

func (h *UserHandler) DeleteUserByUsername(c echo.Context) error {
	username := c.Param("username")

	// Exec returns (int, error) — count of deleted rows
	affected, err := h.Client.User.
		Delete().
		Where(user.UsernameEQ(username)).
		Exec(context.Background())

	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	if affected == 0 {
		return c.JSON(http.StatusNotFound, echo.Map{"error": "User not found"})
	}

	return c.JSON(http.StatusOK, echo.Map{
		"message": fmt.Sprintf("User '%s' permanently deleted", username),
	})
}
