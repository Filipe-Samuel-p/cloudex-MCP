package main

import (
	"fmt"
	"log"
	"net"
	"net/http"

	"github.com/Filipe-Samuel-p/cloudex-MCP/internal/api"
	"github.com/Filipe-Samuel-p/cloudex-MCP/internal/auth"
	"github.com/Filipe-Samuel-p/cloudex-MCP/internal/database"
	"github.com/Filipe-Samuel-p/cloudex-MCP/internal/user"
	"github.com/gorilla/mux"
)

func healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "OK, Running")
}

func main() {
	log.Println("Starting Application...")
	r := mux.NewRouter()

	r.HandleFunc("/health", healthCheckHandler).Methods("GET")

	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal("Server not initialized: ", err)
	}

	db, err := database.ConnectDB()
	if err != nil {
		log.Fatalf("Database connection error: %v", err)
	}
	defer db.Close()
	log.Println("Database is up")

	userRepo := user.UserRepository{DB: db}
	userService := user.UserService{Repo: &userRepo}
	userHandler := user.UserHandler{UserService: &userService}

	authService := auth.AuthService{UserFinder: &userRepo}
	authHandler := auth.AuthHandler{AuthService: &authService}

	r.Handle("/auth/register", api.Handler(userHandler.CreateNewUser)).Methods("POST")
	r.Handle("/auth/login", api.Handler(authHandler.Login)).Methods("POST")

	log.Println("Server is up")

	if err := http.Serve(listener, r); err != nil {
		log.Fatal("Error during server execution: ", err)
	}

}
