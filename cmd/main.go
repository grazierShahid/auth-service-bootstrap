package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/grazierShahid/auth-service/internal/config"
	"github.com/grazierShahid/auth-service/internal/database"
	"github.com/grazierShahid/auth-service/internal/http/routes"
	"github.com/rs/cors"
)

var cnf *config.Config

func init() {
	cnf = config.GetConfig()

	// connect to database
	database.ConnDB(cnf.Database)

	// add system admin if does not exist
	database.InitAdminUser(cnf.Admin)
}

func main() {
	fmt.Println("Auth Service starting...")
	log.Println("Server initialized")

	r := mux.NewRouter()

	routes.SetupRoutes(r)

	corsHandler := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost:5173"}, // Frontend origin (Vite default port)
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	}).Handler(r) // <- use the router here

	serverAddr := fmt.Sprintf(":%d", cnf.Server.Port)
	log.Printf("Server started at %s", serverAddr)
	log.Fatal(http.ListenAndServe(serverAddr, corsHandler)) // <- used corsHandler instead of r

	defer database.DB.Close()
}
