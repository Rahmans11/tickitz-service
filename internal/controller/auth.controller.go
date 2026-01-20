package controller

import (
	"errors"
	"log"
	"net/http"

	"github.com/Rahmans11/tickitz-service/internal/dto"
	"github.com/Rahmans11/tickitz-service/internal/service"
	"github.com/gin-gonic/gin"
)

type AuthController struct {
	authService *service.AuthService
}

func NewAuthController(authService *service.AuthService) *AuthController {
	return &AuthController{
		authService: authService,
	}
}

// @Summary      Login
// @Description  Login to get credential
// @Tags         auth
// @Produce      json
// @Param        user	body	dto.AuthRequest	true	"user body"
// @Success      200  {object}  dto.Response
// @Failure      400  {object}  dto.Response
// @Failure      500  {object}  dto.Response
// @Router       /auth/ [post]
func (a AuthController) Login(c *gin.Context) {
	var loginData dto.AuthRequest
	if err := c.ShouldBindJSON(&loginData); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Msg:     "Internal server error",
			Success: false,
			Error:   "Internal server error",
			Data:    []any{},
		})
		return
	}

	data, err := a.authService.Login(c, loginData)
	if err != nil {
		log.Println(err.Error())
		c.JSON(http.StatusBadRequest, dto.Response{
			Msg:     "Bad request",
			Success: false,
			Error:   "Wrong Email or Password",
			Data:    []any{},
		})
		return
	}

	c.JSON(http.StatusOK, dto.Response{
		Msg:     "Login Success",
		Success: true,
		Data:    []any{data},
	})
}

// @Summary      Register
// @Description  Register to be user
// @Tags         auth
// @Produce      json
// @Param        user	body	dto.AuthRequest	true	"user body"
// @Success      201  {object}  dto.Response
// @Failure      400  {object}  dto.Response
// @Failure      500  {object}  dto.Response
// @Router       /auth/register/ [post]
func (a AuthController) Register(c *gin.Context) {
	var newUser dto.AuthRequest
	if err := c.ShouldBindJSON(&newUser); err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Msg:     "Internal Server Error",
			Success: false,
			Error:   "internal server error",
			Data:    []any{},
		})
		return
	}

	data, err := a.authService.Register(c.Request.Context(), newUser)
	if err != nil {
		if errors.Is(err, service.ExistingEmail) {
			c.JSON(http.StatusBadRequest, dto.Response{
				Msg:     "Bad Request",
				Success: false,
				Error:   err.Error(),
				Data:    []any{},
			})
			return
		}
		if errors.Is(err, service.InvalidFormatEmail) {
			c.JSON(http.StatusBadRequest, dto.Response{
				Msg:     "Bad Request",
				Success: false,
				Error:   err.Error(),
				Data:    []any{},
			})
			return
		}
		if errors.Is(err, service.InvalidFormatPassword) {
			c.JSON(http.StatusBadRequest, dto.Response{
				Msg:     "Bad Request",
				Success: false,
				Error:   err.Error(),
				Data:    []any{},
			})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.Response{
			Msg:     "Internal Server Error",
			Success: false,
			Error:   "internal server error",
			Data:    []any{},
		})
		return
	}

	c.JSON(http.StatusCreated, dto.Response{
		Msg:     "Register Success",
		Success: true,
		Data:    []any{data},
	})
}
