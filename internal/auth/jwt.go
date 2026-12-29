package auth

import (
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/Filipe-Samuel-p/cloudex-MCP/internal/user"
	"github.com/golang-jwt/jwt/v5"
)

type PersonalClaims struct {
	Name string `json:"name"`
	jwt.RegisteredClaims
}

func CreateAccessToken(user user.User) (string, error) {

	now := time.Now()
	accessTokenDuration := 15 * time.Minute
	roleToString := string(user.Role)

	claims := PersonalClaims{
		Name: user.Name,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "auth-api",
			Subject:   user.UserID.String(),
			Audience:  jwt.ClaimStrings{roleToString},
			ExpiresAt: jwt.NewNumericDate(now.Add(accessTokenDuration)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)

	siginedToken, err := signToken(token)
	if err != nil {
		log.Printf("token not signed: %v", err)
		return "", fmt.Errorf("signing token: %w", err)
	}

	log.Println("token signed")

	return siginedToken, nil

}

func signToken(token *jwt.Token) (string, error) { // função responsável por assinar o token
	if token == nil {
		return "", errors.New("token cannot be null")
	}

	rawKey := os.Getenv("PRIVATE_KEY")
	if rawKey == "" {
		return "", errors.New("JWT private key not found in the environment")
	}

	privateKey, err := jwt.ParseRSAPrivateKeyFromPEM([]byte(rawKey))
	if err != nil {
		return "", fmt.Errorf("reading private key: %w", err)
	}

	signedToken, err := token.SignedString(privateKey)
	if err != nil {
		return "", err
	}

	return signedToken, nil
}
