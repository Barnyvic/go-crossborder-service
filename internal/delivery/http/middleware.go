package http

import (
	"os"

	"github.com/golang-jwt/jwt/v5"
	echojwt "github.com/labstack/echo-jwt/v4"
	"github.com/labstack/echo/v4"
)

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
