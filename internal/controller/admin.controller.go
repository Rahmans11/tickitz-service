package controller

import (
	"log"
	"net/http"

	"github.com/Rahmans11/tickitz-service/internal/dto"
	"github.com/Rahmans11/tickitz-service/internal/service"
	"github.com/gin-gonic/gin"
)

type AdminController struct {
	adminService *service.AdminService
}

func NewAdminController(adminService *service.AdminService) *AdminController {
	return &AdminController{
		adminService: adminService,
	}
}

// @Summary      Admin All Movie
// @Description  Get Admin All Movie
// @Security	BearerAuth
// @Tags         admin
// @Produce      json
// @Param        movie	query	dto.PageQuery	true	"movie param"
// @Success      200  {object}  dto.Response
// @Failure      400  {object}  dto.Response
// @Failure      401  {object}  dto.Response
// @Failure      403  {object}  dto.Response
// @Failure      500  {object}  dto.Response
// @Router       /admin/allmovie/ [get]
func (a AdminController) GetAllMovieAdmin(c *gin.Context) {

	var query dto.PageQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		log.Println(err.Error())
		c.JSON(http.StatusInternalServerError, dto.Response{
			Msg: "Internal server error",
		})
		return
	}
	//log.Println(query.Page)
	data, err := a.adminService.GetAllMovieAdmin(c, query)
	if err != nil {
		log.Println(err.Error())
		c.JSON(http.StatusBadRequest, dto.Response{
			Msg:     "Bad request",
			Success: false,
			Error:   "Invalid Query",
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
