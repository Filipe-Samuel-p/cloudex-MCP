package main

import (
	"fmt"
	"log"
	"net"
	"net/http"

	"github.com/gorilla/mux"
)

func healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "OK, Funcionando")
}

func main() {
	log.Println("Iniciando Aplicação...")
	r := mux.NewRouter()

	r.HandleFunc("/health", healthCheckHandler).Methods("GET")

	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal("Servidor não inicializado: ", err)
	}

	log.Println("Servidor no ar")

	if err := http.Serve(listener, r); err != nil {
		log.Fatal("Erro durante a execução do servidor: ", err)
	}

}
