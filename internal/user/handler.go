package user

import (
	"encoding/json"
	"errors"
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

// GetCurrentUser devolve os dados do usuário logado.
//
//	@Summary	Devolve os dados do usuário logado
//	@Tags		users
//	@Produce	json
//	@Security	BearerAuth
//	@Success	200	{object}	UserResponse
//	@Failure	401	{object}	api.ErrorResponse	"token ausente, inválido ou expirado"
//	@Failure	404	{object}	api.ErrorResponse	"usuário não encontrado"
//	@Failure	500	{object}	api.ErrorResponse	"erro interno"
//	@Router		/users/me [get]
func (h UserHandler) GetCurrentUser(w http.ResponseWriter, r *http.Request) error {
	token, ok := tokenFromContext(r.Context())
	if !ok {
		return errors.New("token ausente no contexto: rota sem o middleware de autenticação")
	}

	userResp, err := h.UserService.GetCurrentUser(r.Context(), *token)
	if err != nil {
		return err
	}

	api.WriteJSON(w, http.StatusOK, userResp)
	return nil
}
