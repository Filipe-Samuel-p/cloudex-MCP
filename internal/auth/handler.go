package auth

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/Filipe-Samuel-p/cloudex-MCP/internal/api"
)

type AuthHandler struct {
	AuthService *AuthService
}

func (h AuthHandler) Login(w http.ResponseWriter, r *http.Request) error {
	var newLoginRequest LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&newLoginRequest); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidJSON, err)
	}

	loginResponse, err := h.AuthService.Login(r.Context(), newLoginRequest)
	if err != nil {
		return err
	}

	log.Println("handler - login succeeded")
	api.WriteJSON(w, http.StatusOK, loginResponse)
	return nil

}
