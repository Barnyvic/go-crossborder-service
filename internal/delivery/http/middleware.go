package http

import (
	"os"

	"log/slog"
	"time"

	"github.com/golang-jwt/jwt/v5"
	echojwt "github.com/labstack/echo-jwt/v4"
	"github.com/labstack/echo/v4"
)

func RequestLogger() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()
			err := next(c)
			
			status := c.Response().Status
			method := c.Request().Method
			path := c.Request().URL.Path
			latency := time.Since(start)
			requestID := c.Response().Header().Get(echo.HeaderXRequestID)

			slog.Info("Request",
				"status", status,
				"method", method,
				"path", path,
				"latency", latency.String(),
				"request_id", requestID,
			)
			
			if err != nil {
				slog.Error("Request Error", "error", err)
			}

			return err
		}
	}
}

func AuthMiddleware(publicKeyPath string) echo.MiddlewareFunc {
	pubBytes, err := os.ReadFile(publicKeyPath)
	if err != nil {
		panic(err) 
	}
	pubKey, err := jwt.ParseRSAPublicKeyFromPEM(pubBytes)
	if err != nil {
		panic(err)
	}

	return echojwt.WithConfig(echojwt.Config{
		SigningKey:    pubKey,
		SigningMethod: "RS256",
		NewClaimsFunc: func(c echo.Context) jwt.Claims {
			return new(jwt.MapClaims)
		},
	})
}
