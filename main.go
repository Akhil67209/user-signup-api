package main

import (
	"log"
	"net/http"

	"github.com/Akhil67209/user-signup-api/database"
	"github.com/Akhil67209/user-signup-api/handlers"
)

func main() {
	database.InitDB()

	http.HandleFunc("/signup", handlers.SignUpHandler)
	log.Println("Starting Server at :8080")
	http.ListenAndServe(":8080", nil)
}
