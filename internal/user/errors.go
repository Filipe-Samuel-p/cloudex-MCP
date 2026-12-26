package user

import (
	"net/http"

	"github.com/Filipe-Samuel-p/cloudex-MCP/internal/api"
)

var (
	ErrInvalidJSON   = &api.Error{Status: http.StatusBadRequest, Message: "JSON inválido"}
	ErrEmailRequired = &api.Error{Status: http.StatusBadRequest, Message: "email é obrigatório"}
	ErrEmailTaken    = &api.Error{Status: http.StatusConflict, Message: "email já cadastrado"}
	ErrNameTaken     = &api.Error{Status: http.StatusConflict, Message: "nome já cadastrado"}
)
