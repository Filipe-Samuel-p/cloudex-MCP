package main

import (
	"fmt"
	"log"
	"net"
	"net/http"

	_ "github.com/Filipe-Samuel-p/cloudex-MCP/docs"
	"github.com/Filipe-Samuel-p/cloudex-MCP/internal/api"
	"github.com/Filipe-Samuel-p/cloudex-MCP/internal/auth"
	"github.com/Filipe-Samuel-p/cloudex-MCP/internal/database"
	"github.com/Filipe-Samuel-p/cloudex-MCP/internal/user"
	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger/v2"
)

// healthCheckHandler informa se a aplicação está no ar.
//
//	@Summary	Verifica se a aplicação está no ar
//	@Tags		health
//	@Produce	plain
//	@Success	200	{string}	string	"OK, Running"
//	@Router		/health [get]
func healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "OK, Running")
}

// @title			Cloudex MCP API
// @version		1.0
// @description	API do projeto Cloudex MCP.
// @BasePath		/
//
// @securityDefinitions.apikey	BearerAuth
// @in							header
// @name						Authorization
// @description				Informe "Bearer <token>"
func main() {
	log.Println("Starting Application...")
	r := mux.NewRouter()

	r.HandleFunc("/health", healthCheckHandler).Methods("GET")
	r.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler).Methods("GET")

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

	// Rotas que exigem um access token válido
	protected := r.NewRoute().Subrouter()
	protected.Use(auth.RequireAuth)
	protected.Handle("/users/me", api.Handler(userHandler.GetCurrentUser)).Methods("GET")

	log.Println("Server is up")
	log.Println("Doc local URL: http://localhost:8080/swagger/")

	if err := http.Serve(listener, r); err != nil {
		log.Fatal("Error during server execution: ", err)
	}

}
