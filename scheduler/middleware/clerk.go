package middleware

import (
	"crypto/tls"
	"net/http"
	"os"

	"ai.intual.scheduler/shared"
	"github.com/clerkinc/clerk-sdk-go/clerk"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/rs/zerolog/log"
)

// ClerkAuthMiddleware creates a middleware that validates Clerk session tokens
func ClerkAuthMiddleware() echo.MiddlewareFunc {
	return middleware.KeyAuthWithConfig(middleware.KeyAuthConfig{
		KeyLookup:  "header:" + echo.HeaderAuthorization,
		AuthScheme: "Bearer",
		Validator: func(key string, c echo.Context) (bool, error) {
			// Initialize Clerk client for token validation
			client, err := clerk.NewClient(os.Getenv("CLERK_API_KEY"), clerk.WithHTTPClient(&http.Client{
				Transport: &http.Transport{
					TLSClientConfig: &tls.Config{
						MinVersion: tls.VersionTLS12,
					},
				},
			}))
			if err != nil {
				log.Error().Err(err).Msg("Middleware: Failed to initialize Clerk client")
				return false, err
			}

			var userId string

			// !: Create backdoors for development and staging
			// The local development backdoor is necessary. Staging is a slight security issue
			if shared.GetStage() == shared.STAGE_DEV && key == "test-key" {
				userId = "user_2jRfvOhhMBfHM5C85C1q3Ze1Ron"
				log.Info().Msg("Test user authenticated")
			} else if shared.GetStage() == shared.STAGE_STAGING && key == "8$XqW9D4)MT," {
				userId = "user_2wjU4C0xyTRJmcw6j0o4DDta02p"
				log.Info().Msg("Shreyas Lad (staging) authenticated")
			} else {
				// Validate the JWT token
				claims, err := client.VerifyToken(key)
				if err != nil {
					log.Error().Err(err).Msg("Middleware: Failed to verify token")
					return false, err
				}

				// Extract the user ID from the token claims
				userId = claims.Subject
			}

			// Fetch user details from Clerk API using the userId
			user, err := client.Users().Read(userId)
			if err != nil {
				log.Error().Err(err).Msg("Middleware: Failed to fetch user details from Clerk")
				return false, err
			}

			// Store user information in context for use in handlers
			c.Set("userId", user.ID)
			c.Set("email", user.EmailAddresses[0].EmailAddress)

			log.Debug().
				Str("userId", user.ID).
				Msg("Middleware: Successfully authenticated user")

			// If token is valid, return true
			return true, nil
		},
	})
}
