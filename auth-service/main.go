package main

import (
	"auth-service/config"
	"auth-service/routes"
)

func main() {

	config.ConnectDB()

	r := routes.SetupRouter()

	r.Run(":8081")
}