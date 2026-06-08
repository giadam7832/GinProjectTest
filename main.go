package main

import (
	"log"

	"api/config"
	"api/routes"
)

func main() {
	config.InitDB()
	defer config.DB.Close()

	r := routes.SetupRouter()
	log.Fatal(r.Run(":8080"))
}
