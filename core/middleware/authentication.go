package middleware

import (
	"context"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const (
	UserIDContextKey contextKey = "user_id"
	EmailContextKey  contextKey = "user_email"
	RoleContextKey   contextKey = "user_role"
)

func AuthenticateToken() gin.HandlerFunc {
	return func(c *gin.Context) {

		authHeader := c.GetHeader("Authorization")

		if authHeader == "" {
			c.AbortWithStatusJSON(
				http.StatusUnauthorized,
				gin.H{
					"error": "Missing authentication token",
				},
			)
			return
		}

		parts := strings.SplitN(
			authHeader,
			" ",
			2,
		)

		if len(parts) != 2 ||
			parts[0] != "Bearer" ||
			parts[1] == "" {

			c.AbortWithStatusJSON(
				http.StatusUnauthorized,
				gin.H{
					"error": "Invalid Authorization header",
				},
			)
			return
		}

		jwtSecret := os.Getenv("JWT_SECRET")

		if jwtSecret == "" {
			c.AbortWithStatusJSON(
				http.StatusInternalServerError,
				gin.H{
					"error": "JWT_SECRET is not configured",
				},
			)
			return
		}

		token, err := jwt.Parse(
			parts[1],
			func(token *jwt.Token) (interface{}, error) {

				if token.Method != jwt.SigningMethodHS256 {
					return nil, jwt.ErrTokenSignatureInvalid
				}

				return []byte(jwtSecret), nil
			},
		)

		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(
				http.StatusUnauthorized,
				gin.H{
					"error": "Invalid or expired token",
				},
			)
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)

		if !ok {
			c.AbortWithStatusJSON(
				http.StatusUnauthorized,
				gin.H{
					"error": "Invalid token claims",
				},
			)
			return
		}

		userIDFloat, ok := claims["user_id"].(float64)

		if !ok {
			c.AbortWithStatusJSON(
				http.StatusUnauthorized,
				gin.H{
					"error": "Invalid user ID in token",
				},
			)
			return
		}

		userID := int(userIDFloat)

		if userID <= 0 {
			c.AbortWithStatusJSON(
				http.StatusUnauthorized,
				gin.H{
					"error": "Invalid user ID in token",
				},
			)
			return
		}

		email, _ := claims["email"].(string)
		role, _ := claims["status"].(string)

		ctx := context.WithValue(
			c.Request.Context(),
			UserIDContextKey,
			userID,
		)

		ctx = context.WithValue(
			ctx,
			EmailContextKey,
			email,
		)

		ctx = context.WithValue(
			ctx,
			RoleContextKey,
			role,
		)

		c.Request = c.Request.WithContext(ctx)

		c.Next()
	}
}

func RequireOwnership() gin.HandlerFunc {
	return func(c *gin.Context) {

		userIDValue := c.Request.Context().Value(
			UserIDContextKey,
		)

		userID, ok := userIDValue.(int)

		if !ok {
			c.AbortWithStatusJSON(
				http.StatusUnauthorized,
				gin.H{
					"error": "Authentication required",
				},
			)
			return
		}

		id, err := strconv.Atoi(
			c.Param("id"),
		)

		if err != nil {
			c.AbortWithStatusJSON(
				http.StatusBadRequest,
				gin.H{
					"error": "Invalid user ID",
				},
			)
			return
		}

		if id != userID {
			c.AbortWithStatusJSON(
				http.StatusForbidden,
				gin.H{
					"error": "Access denied",
				},
			)
			return
		}

		c.Next()
	}
}

func RequireRole(
	allowedRoles ...string,
) gin.HandlerFunc {

	return func(c *gin.Context) {

		roleValue := c.Request.Context().Value(
			RoleContextKey,
		)

		role, ok := roleValue.(string)

		if !ok || role == "" {
			c.AbortWithStatusJSON(
				http.StatusForbidden,
				gin.H{
					"error": "Role is not available",
				},
			)
			return
		}

		if slices.Contains(allowedRoles, role) {
			c.Next()
			return
		}

		c.AbortWithStatusJSON(
			http.StatusForbidden,
			gin.H{
				"error": "Access denied",
			},
		)
	}
}
