package middleware

import (
	"errors"
	"fmt"
	"net/http"

	"worldstore-api/pkg/jwt"
	"worldstore-api/utils"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// authHeader := ctx.GetHeader("Authorization")
		var tokenString string

		// if authHeader != "" {
		// 	tokenString = strings.TrimPrefix(authHeader, "Bearer ")
		// 	if tokenString == authHeader {
		// 		utils.ErrorResponse(ctx, "Bearer token required", http.StatusUnauthorized)
		// 		ctx.Abort()
		// 		return
		// 	}
		// } else {
		// 	accessCookie, err := ctx.Cookie("access_token")
		// 	fmt.Println("Access cookie:", accessCookie)
		// 	if err != nil || accessCookie == "" {
		// 		utils.ErrorResponse(ctx, "Authentication required", http.StatusUnauthorized)
		// 		ctx.Abort()
		// 		return
		// 	}
		// 	tokenString = accessCookie
		// }
		accessCookie, err := ctx.Cookie("access_token")
		fmt.Println("Access cookie:", accessCookie)
		if err != nil || accessCookie == "" {
			utils.ErrorResponse(ctx, "Authentication required", http.StatusUnauthorized)
			ctx.Abort()
			return
		}
		tokenString = accessCookie

		claims, err := jwt.VerifyJWT(tokenString, jwt.GetJWTSecret())
		if err != nil {
			utils.ErrorResponse(ctx, "Invalid or expired access token", http.StatusUnauthorized)
			ctx.Abort()
			return
		}

		ctx.Set("userId", claims.UserId)
		ctx.Next()
	}
}

func GetUserID(ctx *gin.Context) (int, error) {
	userID, exists := ctx.Get("userId")
	if !exists {
		return 0, errors.New("user ID not found in context")
	}

	id, ok := userID.(int)
	if !ok {
		return 0, errors.New("user ID is not a valid integer")
	}

	return id, nil
}
