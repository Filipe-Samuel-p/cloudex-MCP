package user

import (
	"encoding/json"
	"net/http"

	"github.com/Filipe-Samuel-p/cloudex-MCP/internal/api"
)

type UserHandler struct {
	UserService *UserService
}

// CreateNewUser cadastra um novo usuário.
//
//	@Summary	Cadastra um usuário
//	@Tags		auth
//	@Accept		json
//	@Produce	json
//	@Param		request	body		UserCreate			true	"Dados do novo usuário"
//	@Success	201		{object}	UserResponse
//	@Failure	400		{object}	api.ErrorResponse	"JSON inválido ou email ausente"
//	@Failure	409		{object}	api.ErrorResponse	"email ou nome já cadastrado"
//	@Failure	500		{object}	api.ErrorResponse	"erro interno"
//	@Router		/auth/register [post]
func (h UserHandler) CreateNewUser(w http.ResponseWriter, r *http.Request) error {
	var newUser UserCreate
	if err := json.NewDecoder(r.Body).Decode(&newUser); err != nil {
		return ErrInvalidJSON
	}

	userResp, err := h.UserService.CreateNewUser(r.Context(), newUser)
	if err != nil {
		return err
	}

	api.WriteJSON(w, http.StatusCreated, userResp)
	return nil
}

func (h UserHandler) GetCurrentUser(w http.ResponseWriter, r *http.Request) error {

	return nil
}
