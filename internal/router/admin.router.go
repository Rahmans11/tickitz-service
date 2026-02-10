package router

import (
	"github.com/Rahmans11/tickitz-service/internal/controller"
	"github.com/Rahmans11/tickitz-service/internal/middleware"
	"github.com/Rahmans11/tickitz-service/internal/repository"
	"github.com/Rahmans11/tickitz-service/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func RegisterAdminRouter(app *gin.Engine, db *pgxpool.Pool, rdb *redis.Client) {

	adminsRouter := app.Group("/admin")

	adminRepository := repository.NewAdminRepository()
	adminService := service.NewAdminService(adminRepository, db, rdb)
	adminController := controller.NewAdminController(adminService)

	adminsRouter.Use(middleware.VerifyJWT, middleware.RecognizedOnly(rdb, "ADMIN"))
	{
		adminsRouter.GET("/allmovie", adminController.GetAllMovieAdmin)
	}

}
