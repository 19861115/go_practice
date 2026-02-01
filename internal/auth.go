package internal

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func GenerateToken(user_id uint) (string, error) {
	claims := jwt.MapClaims{
		"user_id": user_id,
		"exp":     time.Now().Add(time.Hour * 72).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte("your_secret_key"))
}

func ParseToken(tokenString string) (uint, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte("your_secret_key"), nil
	})
	if err != nil {
		return 0, err
	}
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		if exp, err := token.Claims.GetExpirationTime(); err == nil {
			if time.Now().After(exp.Time) {
				return 0, jwt.ErrTokenExpired
			}
		} else {
			user_id := uint(claims["user_id"].(float64))
			return user_id, nil
		}
	}
	return 0, jwt.ErrTokenInvalidClaims
}
