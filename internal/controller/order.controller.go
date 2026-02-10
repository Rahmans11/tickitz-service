package controller

import (
	"errors"
	"log"
	"net/http"

	"github.com/Rahmans11/tickitz-service/internal/dto"
	"github.com/Rahmans11/tickitz-service/internal/err"
	"github.com/Rahmans11/tickitz-service/internal/service"
	"github.com/Rahmans11/tickitz-service/pkg"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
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

// @Summary      Create Order
// @Description  Create an Order
// @Tags         order
// @Security	BearerAuth
// @Produce      json
// @Param        schedule_id	formData	int	true "Schedule Id"
// @Param        payer_name	formData	string	true "Name who pay order"
// @Param        payer_email	formData	string	true "email who pay order"
// @Param        payer_phone	formData	string	true "phone number who pay order"
// @Param        payment_method_id	formData	int	false "method to pay order"
// @Param seat_id formData []int true "List of Seat IDs" collectionFormat(multi)
// @Success      201  {object}  dto.Response
// @Failure      400  {object}  dto.Response
// @Failure      401  {object}  dto.Response
// @Failure      403  {object}  dto.Response
// @Failure      500  {object}  dto.Response
// @Router       /order/ [post]
func (o OrderController) CreateOrder(c *gin.Context) {
	log.Println("test")
	var orderRequest dto.OrderRequest
	if err := c.ShouldBindWith(&orderRequest, binding.Form); err != nil {
		log.Println(err.Error())
		c.JSON(http.StatusInternalServerError, dto.Response{
			Msg: "Internal server error",
		})
		return
	}

	token, _ := c.Get("token")
	accessToken, _ := token.(pkg.JWTClaims)

	data, e := o.ordereService.CreateOrder(c, orderRequest, accessToken.Id)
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

	c.JSON(http.StatusCreated, dto.Response{
		Msg:     "Ok",
		Success: true,
		Data:    []any{data},
	})
}

// @Summary      Update Payment
// @Description  Update Payment
// @Tags         order
// @Security	BearerAuth
// @Produce      json
// @Param        id	formData	int	true	"data to update payment"
// @Param        payment_method_id	formData	int	true	"data to update payment"
// @Success      200  {object}  dto.Response
// @Failure      400  {object}  dto.Response
// @Failure      401  {object}  dto.Response
// @Failure      403  {object}  dto.Response
// @Failure      500  {object}  dto.Response
// @Router       /order/update-payment [put]
func (o OrderController) UpdatePayment(c *gin.Context) {
	var updatePayment dto.UpdatePaymentRequest
	if err := c.ShouldBindWith(&updatePayment, binding.Form); err != nil {
		log.Println(err.Error())
		c.JSON(http.StatusInternalServerError, dto.Response{
			Msg: "Internal server error",
		})
		return
	}

	token, _ := c.Get("token")
	accessToken, _ := token.(pkg.JWTClaims)

	e := o.ordereService.UpdatePayment(c, accessToken.Id, updatePayment.OrderId, updatePayment.PaymentMethodId)
	if e != nil {
		log.Println(e.Error())
		c.JSON(http.StatusBadRequest, dto.Response{
			Msg:     "Wrong OrderId",
			Success: false,
			Error:   e.Error(),
			Data:    []any{},
		})
		return
	}

	c.JSON(http.StatusOK, dto.Response{
		Msg:     "Ok",
		Success: true,
		Data:    []any{},
	})
}

// @Summary      Cancel Order
// @Description  Cancel an Order
// @Tags         order
// @Security	BearerAuth
// @Produce      json
// @Param        id	formData	int	true	"data to cancel order"
// @Success      200  {object}  dto.Response
// @Failure      400  {object}  dto.Response
// @Failure      401  {object}  dto.Response
// @Failure      403  {object}  dto.Response
// @Failure      500  {object}  dto.Response
// @Router       /order/cancel [put]
func (o OrderController) CancelOrder(c *gin.Context) {
	var data dto.CancelOrderRequest
	if err := c.ShouldBindWith(&data, binding.Form); err != nil {

		log.Println(err.Error())
		c.JSON(http.StatusInternalServerError, dto.Response{
			Msg: "Internal server error",
		})
		return
	}
	log.Println(data.OrderId)
	token, _ := c.Get("token")
	accessToken, _ := token.(pkg.JWTClaims)

	e := o.ordereService.CancelOrder(c, accessToken.Id, data.OrderId)
	if e != nil {
		log.Println(e.Error())
		c.JSON(http.StatusBadRequest, dto.Response{
			Msg:     "Wrong OrderId",
			Success: false,
			Error:   e.Error(),
			Data:    []any{},
		})
		return
	}

	c.JSON(http.StatusOK, dto.Response{
		Msg:     "Ok",
		Success: true,
		Data:    []any{},
	})
}
