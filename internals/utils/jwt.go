package utils

import (
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func GenerateJWT(userId string, userEmail string) (string, error) {
	claims := jwt.MapClaims{
		"user_id":    userId,
		"user_email": userEmail,
		"exp":        jwt.NewNumericDate(time.Now().Add(time.Hour * 24 * 7)), // 7 days
		"iat":        jwt.NewNumericDate(time.Now()),
	}
	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)
	return token.SignedString([]byte(os.Getenv("JWT_SECRET")))
}