package main

import (
	"fmt"
	"log"
	"net/http"

	"os"

	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/router"
	"github.com/devpandaz/CVWO-winter-assignment-2027/internal/utils"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(".env"); err != nil {
		// load environment variables from .env file
		log.Fatal(err)
	}

	r := router.Setup()

	if utils.GetIsProd() {
		// production, on Render
		// https://render.com/docs/web-services#port-binding
		fmt.Println("Listening on port", os.Getenv("PORT"))
		log.Fatalln(http.ListenAndServe(":"+os.Getenv("PORT"), r))
	} else {
		// local development
		fmt.Println("Listening on port 8000 at http://localhost:8000!")
		log.Fatalln(http.ListenAndServe("localhost:8000", r))
	}
}
