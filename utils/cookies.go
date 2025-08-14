package utils

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/joho/godotenv/autoload"
)

func SetAuthCookies(ctx *gin.Context, accessToken, refreshToken string) {
	// Allow domain for cookies (e.g., localhost or production domain)
	allowDomain := os.Getenv("ALLOW_COOKIE_DOMAIN")
	fmt.Println("Allow domain:", allowDomain)
	// Set Access token cookie
	http.SetCookie(ctx.Writer, &http.Cookie{
		Name:     "access_token",
		Value:    accessToken,
		Expires:  time.Now().Add(1 * time.Hour), // 1 hour expiration
		Path:     "/",
		Domain:   allowDomain,          // Add domain if needed, leave empty for localhost
		Secure:   false,                // Set to true in production if using HTTPS
		HttpOnly: true,                 // HTTP only for security
		SameSite: http.SameSiteLaxMode, // Set SameSite=None for cross-origin requests for prodcution
	})

	// Set Refresh token cookie
	http.SetCookie(ctx.Writer, &http.Cookie{
		Name:     "refresh_token",
		Value:    refreshToken,
		Expires:  time.Now().Add(7 * 24 * time.Hour), // 7 days expiration
		Path:     "/",
		Domain:   allowDomain,          // Add domain if needed
		Secure:   false,                // Set to true in production if using HTTPS
		HttpOnly: true,                 // HTTP only for security
		SameSite: http.SameSiteLaxMode, // Set SameSite=None for cross-origin requests for production
	})
}

func ClearCookie(ctx *gin.Context, name string) {
	allowDomain := os.Getenv("ALLOW_COOKIE_DOMAIN")

	ctx.SetCookie(
		name,        // cookie name
		"",          // empty value
		-1,          // negative MaxAge = expire immediately
		"/",         // path
		allowDomain, // domain
		false,       // secure
		true,        // httpOnly
	)
}
