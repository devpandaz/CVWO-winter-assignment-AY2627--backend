package main

import (
	"fmt"
	"log"
	"net/http"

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

	fmt.Println("Listening on port 8000 at http://localhost:8000!")

	if utils.GetIsProd() {
		log.Fatalln(http.ListenAndServe(":8000", r))
	} else {
		log.Fatalln(http.ListenAndServe("localhost:8000", r))
	}
}
