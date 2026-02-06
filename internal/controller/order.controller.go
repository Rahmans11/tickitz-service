package controller

import (
	"errors"
	"log"
	"net/http"

	"github.com/Rahmans11/tickitz-service/internal/dto"
	"github.com/Rahmans11/tickitz-service/internal/err"
	"github.com/Rahmans11/tickitz-service/internal/service"
	"github.com/gin-gonic/gin"
)

type OrderController struct {
	ordereService *service.OrderService
}

func NewOrderController(ordereService *service.OrderService) *OrderController {
	return &OrderController{
		ordereService: ordereService,
	}
}

// @Summary      Find Schedule
// @Description  Get Schedule
// @Tags         order
// @Security	BearerAuth
// @Produce      json
// @Param        filter	query	dto.ScheduleFilter	false "Schedule filter"
// @Success      200  {object}  dto.Response
// @Failure      400  {object}  dto.Response
// @Failure      401  {object}  dto.Response
// @Failure      403  {object}  dto.Response
// @Failure      500  {object}  dto.Response
// @Router       /order/schedule/ [get]
func (o OrderController) GetSchedule(c *gin.Context) {

	var query dto.ScheduleFilter
	if err := c.ShouldBindQuery(&query); err != nil {
		log.Println(err.Error())
		c.JSON(http.StatusInternalServerError, dto.Response{
			Msg: "Internal server error",
		})
		return
	}
	//log.Println(query.Page)
	//log.Println(query)
	data, e := o.ordereService.GetSchedule(c, query)
	if e != nil {
		if errors.Is(e, err.MissingParameter) {
			c.JSON(http.StatusBadRequest, dto.Response{
				Msg:     e.Error(),
				Success: false,
				Error:   "Movie Id parameter Must been fill",
				Data:    []any{},
			})
			return
		}
		log.Println(e.Error())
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
	})
}

// @Summary      Find Seat
// @Description  Get Seat
// @Tags         order
// @Security	BearerAuth
// @Produce      json
// @Success      200  {object}  dto.Response
// @Failure      401  {object}  dto.Response
// @Failure      403  {object}  dto.Response
// @Failure      500  {object}  dto.Response
// @Router       /order/seat/ [get]
func (o OrderController) GetSeat(c *gin.Context) {

	data, e := o.ordereService.GetSeat(c)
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
	})
}

// @Summary      Find Sold Seat
// @Description  Get Sold Seat
// @Tags         order
// @Security	BearerAuth
// @Produce      json
// @Param        scheduleId	query	dto.SoldSeatFilter	true "Schedule Id"
// @Success      200  {object}  dto.Response
// @Failure      400  {object}  dto.Response
// @Failure      401  {object}  dto.Response
// @Failure      403  {object}  dto.Response
// @Failure      500  {object}  dto.Response
// @Router       /order/seat/sold/ [get]
func (o OrderController) GetSoldSeat(c *gin.Context) {

	var scheduleId dto.SoldSeatFilter
	if err := c.ShouldBindQuery(&scheduleId); err != nil {
		log.Println(err.Error())
		c.JSON(http.StatusInternalServerError, dto.Response{
			Msg: "Internal server error",
		})
		return
	}

	log.Println(scheduleId.ScheduleId)
	data, e := o.ordereService.GetSoldSeat(c, scheduleId)
	if e != nil {
		if errors.Is(e, err.MissingParameter) {
			c.JSON(http.StatusBadRequest, dto.Response{
				Msg:     e.Error(),
				Success: false,
				Error:   "Schedule Id parameter Must been fill",
				Data:    []any{},
			})
			return
		}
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
	})
}
