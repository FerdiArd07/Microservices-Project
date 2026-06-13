package routes

import (
	"auth-service/handlers"
	"auth-service/middleware"
	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {

	r := gin.Default()

	r.POST(
		"/register",
		handlers.Register,
	)

	r.POST(
		"/login",
		handlers.Login,
	)

	r.GET(
		"/profile",
		middleware.AuthMiddleware(),
		handlers.Profile,
	)
	return r
}
