package middleware

import (
	"net/http"
	"strings"

	"projects/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

var jwtSecret = []byte("supersecret") // ganti di ENV untuk production

type Claims struct {
	UserID string `json:"uid"`
	Role   string `json:"role"` // admin|manager|developer
	jwt.RegisteredClaims
}

func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if auth == "" || !strings.HasPrefix(auth, "Bearer ") {
			utils.JSON(c, http.StatusUnauthorized, utils.NewError("UNAUTHORIZED", "Missing bearer token", nil))
			c.Abort()
			return
		}
		tokenStr := strings.TrimPrefix(auth, "Bearer ")
		claims := &Claims{}
		t, err := jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (interface{}, error) {
			return jwtSecret, nil
		})
		if err != nil || !t.Valid {
			utils.JSON(c, http.StatusUnauthorized, utils.NewError("UNAUTHORIZED", "Invalid token", nil))
			c.Abort()
			return
		}
		c.Set("uid", claims.UserID)
		c.Set("role", claims.Role)
		c.Next()
	}
}

func RequireRole(roles ...string) gin.HandlerFunc {
	allowed := map[string]struct{}{}
	for _, r := range roles {
		allowed[r] = struct{}{}
	}
	return func(c *gin.Context) {
		val, _ := c.Get("role")
		role, _ := val.(string)
		if _, ok := allowed[role]; !ok {
			utils.JSON(c, http.StatusForbidden, utils.NewError("FORBIDDEN", "Permission denied", nil))
			c.Abort()
			return
		}
		c.Next()
	}
}
