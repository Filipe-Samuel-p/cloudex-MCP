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

// Login autentica o usuário e devolve um access token.
//
//	@Summary		Autentica um usuário
//	@Description	Devolve um access token JWT (RS256) válido por 15 minutos.
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		LoginRequest		true	"Credenciais"
//	@Success		200		{object}	LoginResponse
//	@Failure		400		{object}	api.ErrorResponse	"JSON inválido"
//	@Failure		401		{object}	api.ErrorResponse	"email ou senha inválidos"
//	@Failure		500		{object}	api.ErrorResponse	"erro interno"
//	@Router			/auth/login [post]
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
