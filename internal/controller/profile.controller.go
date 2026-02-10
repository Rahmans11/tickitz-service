package controller

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"time"

	"github.com/Rahmans11/tickitz-service/internal/dto"
	"github.com/Rahmans11/tickitz-service/internal/err"
	"github.com/Rahmans11/tickitz-service/internal/service"
	"github.com/Rahmans11/tickitz-service/pkg"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type ProfileController struct {
	profileService *service.ProfileService
}

func NewProfileController(profileService *service.ProfileService) *ProfileController {
	return &ProfileController{
		profileService: profileService,
	}
}

// @Summary      Profile
// @Description  Get Profile
// @Security	BearerAuth
// @Tags         Profile
// @Produce      json
// @Success      200  {object}  dto.Response
// @Failure      400  {object}  dto.Response
// @Failure      401  {object}  dto.Response
// @Failure      403  {object}  dto.Response
// @Failure      500  {object}  dto.Response
// @Router       /profile/ [get]
func (p ProfileController) GetProfile(c *gin.Context) {

	token, _ := c.Get("token")
	accessToken, _ := token.(pkg.JWTClaims)

	data, err := p.profileService.GetProfile(c.Request.Context(), accessToken.Id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.Response{
			Msg:     "Internal server error",
			Success: false,
			Error:   "Internal server error",
			Data:    []any{},
		})
		return
	}
	c.JSON(http.StatusOK, dto.Response{
		Msg:     "OK",
		Success: true,
		Data:    []any{data},
	})
}

// @Summary      Edit Profile
// @Description  Patch Profile
// @Security	BearerAuth
// @Tags         Profile
// @Accept multipart/form-data
// @Produce      json
// @Param	first_name formData string false "data to edit profile"
// @Param	last_name formData string false "data to edit profile"
// @Param	phone_number formData string false "data to edit profile"
// @Param	profile_photo formData file false "data to edit profile"
// @Success      200  {object}  dto.Response
// @Failure      400  {object}  dto.Response
// @Failure      401  {object}  dto.Response
// @Failure      403  {object}  dto.Response
// @Failure      500  {object}  dto.Response
// @Router       /profile/ [patch]
func (p ProfileController) EditProfile(c *gin.Context) {

	var data dto.EditProfile
	if e := c.ShouldBindWith(&data, binding.FormMultipart); e != nil {
		log.Println("binding", e.Error())
		c.JSON(http.StatusInternalServerError, dto.Response{
			Msg:     "Internal Server Error",
			Success: false,
			Error:   "internal server error",
			Data:    []any{},
		})
		return
	}

	token, _ := c.Get("token")
	accessToken, _ := token.(pkg.JWTClaims)

	//var filename string

	if data.ProfilePhoto != nil {
		ext := path.Ext(data.ProfilePhoto.Filename)
		re := regexp.MustCompile("^[.](jpg|png)$")
		if !re.Match([]byte(ext)) {
			c.JSON(http.StatusBadRequest, dto.Response{
				Msg:     err.ErrInvalidExt.Error(),
				Error:   "Bad Request",
				Success: false,
				Data:    []any{},
			})
			return
		}

		if data.ProfilePhoto.Size > 10*1024*1024 {
			c.JSON(http.StatusBadRequest, dto.Response{
				Msg:     "Max file 10 mb",
				Error:   "Bad Request",
				Success: false,
				Data:    []any{},
			})
			return
		}

		filename := fmt.Sprintf("%d_profile_%d%s", time.Now().UnixNano(), accessToken.Id, ext)

		if e := c.SaveUploadedFile(data.ProfilePhoto, filepath.Join("public", "profile", filename)); e != nil {
			log.Println(e.Error())
			c.JSON(http.StatusInternalServerError, dto.Response{
				Msg:     "Internal Server Error",
				Success: false,
				Error:   "internal server error",
				Data:    []any{},
			})
			return
		}

		data.ProfilePhoto.Filename = fmt.Sprint(filename)
		//log.Println(data.ProfilePhoto.Filename)

		photo, e := p.profileService.GetPhoto(c.Request.Context(), accessToken.Id)
		if e != nil {
			c.JSON(http.StatusInternalServerError, dto.Response{
				Msg:     "Internal server error",
				Success: false,
				Error:   "Internal server error",
				Data:    []any{},
			})
			return
		}

		filePath := fmt.Sprintf("D:/KodaCourse/CodeSession/weeklyTask/BackendTicketing/public/profile/%v", photo)

		err := os.Remove(filePath)
		if err != nil {
			log.Printf("Error deleting file: %v", err)
		}

		fmt.Printf("File %s successfully deleted\n", filePath)
	}

	if e := p.profileService.UpdateProfile(c.Request.Context(), data, accessToken.Id); e != nil {
		log.Println(e.Error())
		if errors.Is(e, err.ErrNoRowsUpdated) {
			c.JSON(http.StatusNotFound, dto.Response{
				Msg:     e.Error(),
				Success: false,
				Error:   "User not found",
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

	if data.ProfilePhoto != nil {
		c.JSON(http.StatusOK, dto.Response{
			Msg:     "OK",
			Success: true,
			Data: []any{
				fmt.Sprint(data.ProfilePhoto.Filename),
			},
		})
	}

	c.JSON(http.StatusOK, dto.Response{
		Msg:     "OK",
		Success: true,
	})
}

// @Summary      Change Password
// @Description  Put Password
// @Security	BearerAuth
// @Tags         Profile
// @Produce      json
// @Param	data body dto.ChangePassword true "data to change password"
// @Success      200  {object}  dto.Response
// @Failure      400  {object}  dto.Response
// @Failure      401  {object}  dto.Response
// @Failure      403  {object}  dto.Response
// @Failure      500  {object}  dto.Response
// @Router       /profile/change-password [put]
func (p ProfileController) ChangePassword(c *gin.Context) {

	var data dto.ChangePassword
	if e := c.ShouldBindJSON(&data); e != nil {
		log.Println(e)
		log.Println("eror jir")
		c.JSON(http.StatusInternalServerError, dto.Response{
			Msg:     "Internal Server Error",
			Success: false,
			Error:   "internal server error",
			Data:    []any{},
		})
		return
	}

	token, _ := c.Get("token")
	accessToken, _ := token.(pkg.JWTClaims)

	if e := p.profileService.ChangePassword(c.Request.Context(), data, accessToken.Id); e != nil {
		log.Println(e.Error())
		if errors.Is(e, err.ErrNoRowsUpdated) {
			c.JSON(http.StatusBadRequest, dto.Response{
				Msg:     e.Error(),
				Success: false,
				Error:   "Bad Request",
				Data:    []any{},
			})
			return
		}
		if errors.Is(e, err.WrongPassword) {
			c.JSON(http.StatusBadRequest, dto.Response{
				Msg:     e.Error(),
				Success: false,
				Error:   "Bad Request",
				Data:    []any{},
			})
			return
		}
		if errors.Is(e, err.InvalidFormatPassword) {
			c.JSON(http.StatusBadRequest, dto.Response{
				Msg:     e.Error(),
				Success: false,
				Error:   "Bad Request",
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

	c.JSON(http.StatusOK, dto.Response{
		Msg:     "OK",
		Success: true,
	})
}

// @Summary      Order History
// @Description  Order History
// @Tags         Profile
// @Security	BearerAuth
// @Produce      json
// @Param        page	query	dto.PageQuery	true	"order page"
// @Success      200  {object}  dto.Response
// @Failure      400  {object}  dto.Response
// @Failure      401  {object}  dto.Response
// @Failure      403  {object}  dto.Response
// @Failure      500  {object}  dto.Response
// @Router       /profile/order-history/ [get]
func (p ProfileController) OrderHistory(c *gin.Context) {
	var query dto.PageQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		log.Println(err.Error())
		c.JSON(http.StatusInternalServerError, dto.Response{
			Msg: "Internal server error",
		})
		return
	}

	token, _ := c.Get("token")
	accessToken, _ := token.(pkg.JWTClaims)

	data, e := p.profileService.OrderHistory(c, accessToken.Id, query)
	if e != nil {
		log.Println(e.Error())
		c.JSON(http.StatusInternalServerError, dto.Response{
			Msg:     "Internal Server Error",
			Success: false,
			Error:   "Internal Server Error",
			Data:    []any{},
		})
		return
	}

	c.JSON(http.StatusOK, dto.Response{
		Msg:     "Ok",
		Success: true,
		Data:    []any{data},
		Meta: dto.PaginationMeta{
			Page: query.Page,
		},
	})
}
