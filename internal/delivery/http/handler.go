package http

import (
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/victo/go-crossborder-service/internal/interfaces"
)

type Handler struct {
	AuthSvc       interfaces.AuthService
	TxSvc         interfaces.TransactionService
	PublicKeyPath string
}

func NewHandler(e *echo.Echo, authSvc interfaces.AuthService, txSvc interfaces.TransactionService, publicKeyPath string) {
	h := &Handler{
		AuthSvc:       authSvc,
		TxSvc:         txSvc,
		PublicKeyPath: publicKeyPath,
	}

	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	api := e.Group("/api")
	
	api.POST("/register", h.Register)
	api.POST("/login", h.Login)
	api.POST("/refresh", h.RefreshToken)

	protected := api.Group("")
	protected.Use(AuthMiddleware(h.PublicKeyPath))

	protected.POST("/transfer", h.Transfer)
	protected.GET("/transactions", h.GetHistory)
}
