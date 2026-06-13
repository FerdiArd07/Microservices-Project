package main

import (
	"academic-service/config"
	"academic-service/routes"
)

func main(){

	config.ConnectDB()

	r := routes.SetupRouter()

	r.Run(":8082")
}