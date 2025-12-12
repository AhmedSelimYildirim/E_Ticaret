package middleware

import (
	"fmt"
	"net/http"
	"strings"

	"e-commerce-api/pkg/utils"

	"github.com/dgrijalva/jwt-go"
	"github.com/gin-gonic/gin"
)

// AuthMiddleware, JWT token doğrulaması yapan Gin Handler fonksiyonunu döndürür.
func AuthMiddleware(signingKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Yetkilendirme başlığı (Authorization header) eksik"})
			c.Abort()
			return
		}

		// Header formatı: "Bearer <token>"
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Geçersiz yetkilendirme formatı"})
			c.Abort()
			return
		}

		tokenString := parts[1]

		claims := &utils.Claims{}

		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("beklenmedik imzalama metodu: %v", token.Header["alg"])
			}
			return []byte(signingKey), nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token geçersiz veya süresi dolmuş"})
			c.Abort()
			return
		}

		// Token geçerliyse, kullanıcı ID'sini Context'e ekle
		// Handler katmanında bu ID'ye c.MustGet("userID") ile erişilebilir.
		c.Set("userID", claims.UserID)

		c.Next()
	}
}
