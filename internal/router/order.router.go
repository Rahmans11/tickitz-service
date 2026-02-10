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

func RegisterOrdersRouter(app *gin.Engine, db *pgxpool.Pool, rdb *redis.Client) {

	ordersRouter := app.Group("/order")

	orderRepository := repository.NewOrderRepository()
	orderService := service.NewOrderService(orderRepository, db, rdb)
	orderController := controller.NewOrderController(orderService)

	ordersRouter.Use(middleware.VerifyJWT, middleware.RecognizedOnly(rdb, "USER"))
	{
		ordersRouter.POST("/", orderController.CreateOrder)
		ordersRouter.PUT("/update-payment", orderController.UpdatePayment)
		ordersRouter.PUT("/cancel", orderController.CancelOrder)
	}

	ordersRouter.Use(middleware.VerifyJWT, middleware.RecognizedOnly(rdb, "USER", "ADMIN"))
	{
		ordersRouter.GET("/schedule/", orderController.GetSchedule)
		ordersRouter.GET("/seat/", orderController.GetSeat)
		ordersRouter.GET("/seat/sold/", orderController.GetSoldSeat)
	}

}
