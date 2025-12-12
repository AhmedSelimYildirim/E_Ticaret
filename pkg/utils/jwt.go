package utils

import (
	"time"

	"github.com/dgrijalva/jwt-go"
)

// Claims yapısı, JWT içinde tutulacak özel bilgileri içerir.
type Claims struct {
	UserID uint `json:"user_id"`
	jwt.StandardClaims
}

// GenerateJWT, verilen User ID için yeni bir JWT token oluşturur.
func GenerateJWT(userID uint, signingKey string) (string, error) {
	// Token 24 saat geçerli olacak şekilde ayarlanmıştır.
	expirationTime := time.Now().Add(24 * time.Hour)

	claims := &Claims{
		UserID: userID,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: expirationTime.Unix(),
		},
	}

	// Token'ı oluşturma
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Token'ı imzalamayı dener
	tokenString, err := token.SignedString([]byte(signingKey))

	return tokenString, err
}
