package router

import (
	"github.com/Rahmans11/tickitz-service/internal/controller"
	"github.com/Rahmans11/tickitz-service/internal/repository"
	"github.com/Rahmans11/tickitz-service/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func RegisterMoviesRouter(app *gin.Engine, db *pgxpool.Pool, rdb *redis.Client) {
	movieRouter := app.Group("/movies")

	moviesRepository := repository.NewMoviesRepository()
	moviesService := service.NewMoviesService(moviesRepository, db, rdb)
	moviesController := controller.NewMoviesController(moviesService)

	movieRouter.GET("/", moviesController.GetMovieByFilter)
	movieRouter.GET("/:id", moviesController.GetMovieDetail)
	movieRouter.GET("/upcoming", moviesController.GetUpcomingMovie)
	movieRouter.GET("/popular", moviesController.GetPopularMovie)
}
