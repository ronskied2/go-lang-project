package main

import (
	"backend/database"
	"backend/routes"
	"log"
)

func main() {
	database.Connect()
	r := routes.SetupRoutes()
	log.Fatal(r.Run(":8080"))
}
