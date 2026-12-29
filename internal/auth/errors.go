package auth

import (
	"net/http"

	"github.com/Filipe-Samuel-p/cloudex-MCP/internal/api"
)

var (
	ErrInvalidJSON        = &api.Error{Status: http.StatusBadRequest, Message: "JSON inválido"}
	ErrInvalidCredentials = &api.Error{Status: http.StatusUnauthorized, Message: "email ou senha inválidos"}
)
