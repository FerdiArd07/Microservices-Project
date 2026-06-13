package routes

import (
	"booking-service/handlers"

	"github.com/gin-gonic/gin"
)

func SetupRouter()*gin.Engine{

	r := gin.Default()

	r.POST(
		"/booking",
		handlers.CreateBooking,
	)

	return r
}