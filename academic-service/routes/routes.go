package routes

import (
	"academic-service/handlers"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {

	r := gin.Default()

	r.POST(
		"/krs",
		handlers.CreateKRS,
	)

	r.GET(
		"/krs",
		handlers.GetKRS,
	)

	r.DELETE(
		"/krs/:id",
		handlers.DeleteKRS,
	)

	return r
}