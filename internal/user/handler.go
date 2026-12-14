package user

import (
	"encoding/json"
	"net/http"
)

type UserHandler struct {
	UserService *UserService
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func writeJSONError(w http.ResponseWriter, message string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(ErrorResponse{Error: message})
}

func (h UserHandler) CreateNewUser(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var newUser UserCreate
	if err := json.NewDecoder(r.Body).Decode(&newUser); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	userResp, err := h.UserService.CreateNewUser(newUser)
	if err != nil {
		writeJSONError(w, "Erro interno ao salvar usuário", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(userResp)

}
