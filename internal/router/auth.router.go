package router

import (
	"github.com/Rahmans11/tickitz-service/internal/controller"
	"github.com/Rahmans11/tickitz-service/internal/repository"
	"github.com/Rahmans11/tickitz-service/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RegisterAuthRouter(app *gin.Engine, db *pgxpool.Pool) {
	authRouter := app.Group("/auth")

	authRepository := repository.NewAuthRepository(db)
	authService := service.NewAuthService(authRepository)
	authController := controller.NewAuthController(authService)

	authRouter.POST("/", authController.Login)
	authRouter.POST("/register", authController.Register)
}
