package user

import (
	"encoding/json"
	"net/http"

	"github.com/Filipe-Samuel-p/cloudex-MCP/internal/api"
)

type UserHandler struct {
	UserService *UserService
}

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
