package utils

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const secretkey = "supersecretkey"

func GenerateJWT(userID int64, email string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id":    userID,
		"email": email,
		"exp":   time.Now().Add(2 * time.Hour).Unix(),
	})

	return token.SignedString([]byte(secretkey))
}

func VerifyJWT(tokenString string) (int64, error) {
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (any, error) {
		return []byte(secretkey), nil
	})

	if err != nil {
		return 0, err
	}

	return int64(token.Claims.(jwt.MapClaims)["id"].(float64)), nil
}
