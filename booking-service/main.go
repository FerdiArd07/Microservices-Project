package main

import (
	"booking-service/config"
	"booking-service/routes"
)

func main(){

	config.ConnectDB()

	r := routes.SetupRouter()

	r.Run(":8083")
}