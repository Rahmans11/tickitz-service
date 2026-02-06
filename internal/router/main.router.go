package router

import (
	"net/http"

	_ "github.com/Rahmans11/tickitz-service/docs"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func Init(app *gin.Engine, db *pgxpool.Pool, rdb *redis.Client) {

	app.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	app.Static("/static/img", "public")
	app.Static("/static/pages", "public/html")

	RegisterAuthRouter(app, db, rdb)
	RegisterMoviesRouter(app, db, rdb)
	RegisterProfilesRouter(app, db, rdb)
	RegisterAdminRouter(app, db, rdb)
	RegisterOrdersRouter(app, db, rdb)

	app.NoRoute(func(ctx *gin.Context) {
		ctx.Redirect(http.StatusTemporaryRedirect, "/static/pages/not-found.html")
	})
}

// func MyMiddleware(c *gin.Context) {
// 	// sebelum controller di alur request
// 	// request -> middleware -> controller
// 	log.Println("BEFORE")
// 	c.Next()
// 	log.Println("AFTER")
// 	// sesudah controller di alur response
// 	// controller -> middleware -> response
// }

// func GeneralMiddleware(c *gin.Context) {
// 	defer c.Next()
// 	log.Printf("HOST: %s\n", c.GetHeader("Origin"))
// }
