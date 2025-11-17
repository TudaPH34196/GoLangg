package middleware

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
)

var jwtSecret = []byte("your-secret-key-change-this-in-production")

type Claims struct {
	UserID      int    `json:"user_id"`
	Email       string `json:"email"`
	IsSuperAdmin bool   `json:"is_super_admin"`
	Permissions int64  `json:"permissions"`
	jwt.RegisteredClaims
}

// GenerateToken tạo JWT token
func GenerateToken(userID int, email string, isSuperAdmin bool, permissions int64) (string, error) {
	claims := &Claims{
		UserID:       userID,
		Email:        email,
		IsSuperAdmin: isSuperAdmin,
		Permissions: permissions,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * 24)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

// AuthMiddleware kiểm tra JWT token
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Thiếu token xác thực"})
			c.Abort()
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Format token không hợp lệ"})
			c.Abort()
			return
		}

		tokenString := parts[1]
		claims := &Claims{}

		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			return jwtSecret, nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token không hợp lệ"})
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("email", claims.Email)
		c.Set("is_super_admin", claims.IsSuperAdmin)
		c.Set("permissions", claims.Permissions)

		c.Next()
	}
}

// GetUserID lấy user ID từ context
func GetUserID(c *gin.Context) int {
	val, exists := c.Get("user_id")
	if !exists {
		return 0
	}
	return val.(int)
}

// GetPermissions lấy permissions từ context
func GetPermissions(c *gin.Context) int64 {
	val, exists := c.Get("permissions")
	if !exists {
		return 0
	}
	return val.(int64)
}
