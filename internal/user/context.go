package user

import (
	"context"

	"github.com/golang-jwt/jwt/v5"
)

type tokenContextKey struct{}

// ContextWithToken guarda no contexto o token já validado do usuário logado
// Fica neste pacote porque auth importa user, e o inverso criaria um ciclo
func ContextWithToken(ctx context.Context, token *jwt.Token) context.Context {
	return context.WithValue(ctx, tokenContextKey{}, token)
}

func tokenFromContext(ctx context.Context) (*jwt.Token, bool) {
	token, ok := ctx.Value(tokenContextKey{}).(*jwt.Token)
	return token, ok && token != nil
}
