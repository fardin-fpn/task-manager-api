package middleware

import (
	"net/http"
	"strings"

	"github.com/fardin-fpn/task-manager-api/utils"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func JWTAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "توکن موجود نیست !"})
			c.Abort()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "فرمت توکن نادرست است !"})
			c.Abort()
			return
		}

		token, err := utils.ParseToken(tokenString)
		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "توکن نامعتبر است !"})
			c.Abort()
			return
		}

		if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
			userIDFloat, ok := claims["user_id"].(float64)
			if !ok {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "user_id نامعتبر است !"})
				c.Abort()
				return
			}
			c.Set("user_id", uint(userIDFloat))
		} else {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "توکن نامعتبر است !"})
			c.Abort()
			return
		}

		c.Next()

	}
}
