package routes

import (
	"github.com/DonJuan88/token2/ent"
	auth "github.com/DonJuan88/token2/handlers/auth"
	user "github.com/DonJuan88/token2/handlers/user"
	"github.com/labstack/echo/v4"
)

func SetupRoutes(e *echo.Echo, client *ent.Client) {
	authHandler := &auth.AuthHandler{Client: client}
	userHandler := &user.UserHandler{Client: client}

	e.POST("/register", authHandler.Register)
	e.POST("/login", authHandler.Login)

	e.GET("/users", userHandler.GetUsers)
	e.GET("/users/:username", userHandler.GetUserByUsername)
	e.PUT("/users/:username", userHandler.UpdateUserByUsername)
	e.DELETE("/users/:username", userHandler.DeleteUserByUsername)
}
