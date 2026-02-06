package middleware

import (
	"fmt"
	"net/http"
	"slices"

	"github.com/Rahmans11/tickitz-service/internal/dto"
	"github.com/Rahmans11/tickitz-service/pkg"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func RecognizedOnly(role ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, isExist := c.Get("token")
		// log.Println("test")
		// log.Println(token)
		// log.Println(isExist)
		// log.Println(role)
		if !isExist {
			c.AbortWithStatusJSON(http.StatusForbidden, dto.Response{
				Msg:     "Forbidden Access",
				Success: false,
				Data:    []any{},
				Error:   "Access Denied",
			})
			return
		}
		accessToken, ok := token.(pkg.JWTClaims)
		//log.Println(accessToken)
		if !ok {
			c.AbortWithStatusJSON(http.StatusInternalServerError, dto.Response{
				Msg:     "Internal Server Error",
				Success: false,
				Data:    []any{},
				Error:   "internal server error",
			})
			return
		}

		// isAllowed := false
		// for _, role := range role {
		//     if accessToken.Role == role {
		//         isAllowed = true
		//         break
		//     }
		// }

		isAllowed := slices.Contains(role, accessToken.Role)

		if !isAllowed {
			c.AbortWithStatusJSON(http.StatusForbidden, dto.Response{
				Msg:     "Forbidden Access",
				Success: false,
				Data:    []any{},
				Error:   "Access Denied",
			})
			return
		}

		var rdb redis.Client
		rkey := fmt.Sprintf("rahman:tickitz:whitelist-token:%s", accessToken.ID)
		_, err := rdb.Get(c, rkey).Result()

		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.Response{
				Msg:     "Unauthorized Access",
				Success: false,
				Data:    []any{},
				Error:   "Access Denied",
			})
			return
		}

		// if accessToken.Role != role {
		// 	c.AbortWithStatusJSON(http.StatusForbidden, dto.Response{
		// 		Msg:     "Forbidden Access",
		// 		Success: false,
		// 		Data:    []any{},
		// 		Error:   "Access Denied",
		// 	})
		// 	return
		// }
		c.Next()
	}
}

// func UserOnly(c *gin.Context) {
// 	token, isExist := c.Get("token")
// 	fmt.Println(isExist)
// 	//err := fmt.Sprintf("%v", isExist)
// 	if !isExist {
// 		c.AbortWithStatusJSON(http.StatusForbidden, dto.Response{
// 			Msg:     "Forbidden Access",
// 			Success: false,
// 			Data:    []any{},
// 			Error:   "Access Denied",
// 		})
// 		// c.JSON(http.StatusBadRequest, dto.Response{
// 		// 	Msg: "error jir" + err,
// 		// })
// 		return
// 	}
// 	accessToken, ok := token.(pkg.JWTClaims)
// 	//fmt.Println(accessToken.Role)
// 	if !ok {
// 		c.AbortWithStatusJSON(http.StatusInternalServerError, dto.Response{
// 			Msg:     "Internal Server Error",
// 			Success: false,
// 			Data:    []any{},
// 			Error:   "internal server error",
// 		})
// 		return
// 	}
// 	if accessToken.Role != "USER" {
// 		c.AbortWithStatusJSON(http.StatusForbidden, dto.Response{
// 			Msg:     "Forbidden Access",
// 			Success: false,
// 			Data:    []any{},
// 			Error:   "Access Denied",
// 		})
// 		// c.JSON(http.StatusBadRequest, dto.Response{
// 		// 	Msg: "error jir" + accessToken.Role,
// 		// })
// 		return
// 	}
// 	c.Next()
// }
