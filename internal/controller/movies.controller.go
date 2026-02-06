package controller

import (
	"log"
	"net/http"

	"github.com/Rahmans11/tickitz-service/internal/dto"
	"github.com/Rahmans11/tickitz-service/internal/service"
	"github.com/gin-gonic/gin"
)

type MoviesController struct {
	moviesService *service.MoviesService
}

func NewMoviesController(moviesService *service.MoviesService) *MoviesController {
	return &MoviesController{
		moviesService: moviesService,
	}
}

// @Summary      Upcoming Movie
// @Description  Get Upcoming Movie
// @Tags         movies
// @Produce      json
// @Param        movie	query	dto.PageQuery	true	"movie param"
// @Success      200  {object}  dto.Response
// @Failure      400  {object}  dto.Response
// @Failure      500  {object}  dto.Response
// @Router       /movies/upcoming/ [get]
func (m MoviesController) GetUpcomingMovie(c *gin.Context) {

	var query dto.PageQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		log.Println(err.Error())
		c.JSON(http.StatusInternalServerError, dto.Response{
			Msg: "Internal server error",
		})
		return
	}
	//log.Println(query.Page)
	data, err := m.moviesService.GetUpcomingMovie(c, query)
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

// @Summary      Popular Movie
// @Description  Get Popular Movie
// @Tags         movies
// @Produce      json
// @Param        movie	query	dto.PageQuery	true	"movie param"
// @Success      200  {object}  dto.Response
// @Failure      400  {object}  dto.Response
// @Failure      500  {object}  dto.Response
// @Router       /movies/popular/ [get]
func (m MoviesController) GetPopularMovie(c *gin.Context) {

	var query dto.PageQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		log.Println(err.Error())
		c.JSON(http.StatusInternalServerError, dto.Response{
			Msg: "Internal server error",
		})
		return
	}
	//log.Println(query.Page)
	data, err := m.moviesService.GetPopularMovie(c, query)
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

// @Summary      Search & Filter Movie
// @Description  Get Movie by search & filter
// @Tags         movies
// @Produce      json
// @Param		 title query	string 			false "title"
// @Param        genre query	[]string		false "Movie genre(s)" collectionFormat(multi)
// @Param 		 page  query	int				false "page"
// @Success      200  {object}  dto.Response
// @Failure      400  {object}  dto.Response
// @Failure      500  {object}  dto.Response
// @Router       /movies/ [get]
func (m MoviesController) GetMovieByFilter(c *gin.Context) {

	var query dto.MoviesQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		log.Println(err.Error())
		c.JSON(http.StatusInternalServerError, dto.Response{
			Msg: "Internal server error",
		})
		return
	}
	//log.Println(query.Page)
	//log.Println(query)
	data, err := m.moviesService.GetMovieByFilter(c, query)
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

// @Summary      Movie Detail
// @Description  Get Detail Movie
// @Tags         movies
// @Produce      json
// @Param        id	path integer	false	"id param"
// @Success      200  {object}  dto.Response
// @Failure      400  {object}  dto.Response
// @Failure      500  {object}  dto.Response
// @Router       /movies/{id} [get]
func (m MoviesController) GetMovieDetail(c *gin.Context) {

	var param dto.MoviesParam
	if err := c.ShouldBindUri(&param); err != nil {
		log.Println(err.Error())
		c.JSON(http.StatusInternalServerError, dto.Response{
			Msg: "Internal server error",
		})
		return
	}

	data, err := m.moviesService.GetMovieDetail(c, param)
	if err != nil {
		log.Println(err.Error())
		c.JSON(http.StatusBadRequest, dto.Response{
			Msg:     "Bad request",
			Success: false,
			Error:   "Invalid Param",
			Data:    []any{},
		})
		return
	}

	c.JSON(http.StatusOK, dto.Response{
		Msg:     "Ok",
		Success: true,
		Data:    []any{data},
	})
}
