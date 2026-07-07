package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"github.com/mhifahmi/lms-coolyeah-api/config"
	"github.com/mhifahmi/lms-coolyeah-api/internal/app"
	"github.com/mhifahmi/lms-coolyeah-api/internal/routes"
)

func main() {

	_ = godotenv.Load()

	config.ConnectDatabase()

	application := &app.Application{
		DB: config.DB,
	}

	router := gin.Default()

	routes.RegisterRoutes(router, application)

	port := os.Getenv("APP_PORT")

	if port == "" {
		port = "8080"
	}

	log.Fatal(router.Run(":" + port))

}
