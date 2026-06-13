package main

import (
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"

	"url-shortner/configs"
	"url-shortner/controllers"
	"url-shortner/repositories"
	"url-shortner/routes"
	"url-shortner/services"
)

func main() {

	err := godotenv.Load()

	if err != nil {
		log.Println(
			"No .env file found",
		)
	}

	err = configs.ConnectDB()

	if err != nil {
		log.Fatal(err)
	}

	urlRepo :=
		repositories.NewURLRepository(
			configs.DB,
		)

	clickRepo :=
		repositories.NewClickRepository(
			configs.DB,
		)

	urlService :=
		services.NewURLService(
			urlRepo,
		)

	clickService :=
		services.NewClickService(
			clickRepo,
		)

	controller :=
		controllers.NewURLController(
			urlService,
			clickService,
		)

	router :=
		routes.SetupRoutes(
			controller,
		)

	port := os.Getenv("PORT")

	if port == "" {
		port = "3000"
	}

	log.Printf(
		"Server running on :%s",
		port,
	)

	log.Fatal(
		http.ListenAndServe(
			":"+port,
			router,
		),
	)
}
