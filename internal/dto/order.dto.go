package dto

import "time"

type ScheduleFilter struct {
	MovieId int    `form:"movie_id" `
	Year    int    `form:"year"`
	Month   int    `form:"month"`
	Day     int    `form:"day"`
	Hour    int    `form:"hour"`
	Minute  int    `form:"minute"`
	City    string `form:"city"`
	Page    int    `form:"page"`
}

type Schedule struct {
	ScheduleId *int       `json:"id"`
	MovieId    *int       `json:"movie_id"`
	MovieName  *string    `json:"movie_name"`
	Cinema     *string    `json:"cinema"`
	City       *string    `json:"city"`
	Location   *string    `json:"location"`
	ShowTime   *time.Time `json:"show_time"`
}

type SoldSeatFilter struct {
	ScheduleId int `form:"schedule_id" `
}

type Seats struct {
	SeatId   int    `json:"id"`
	SeatName string `json:"seat_name"`
}

type SoldSeats struct {
	ScheduleId *int       `json:"schedule_id"`
	MovieId    *int       `json:"movie_id"`
	CinemaId   *int       `json:"cinema_id"`
	SeatPrice  *int       `json:"price"`
	ShowTime   *time.Time `json:"show_time"`
	SeatId     *int       `json:"seat_id"`
	SeatName   *string    `json:"seat_name"`
	OrderId    *int       `json:"order_id"`
}

type OrderRequest struct {
	ScheduleId      int    `form:"schedule_id" binding:"required"`
	PayerName       string `form:"payer_name" binding:"required"`
	PayerEmail      string `form:"payer_email" binding:"required"`
	PayerPhone      string `form:"payer_phone" binding:"required"`
	PaymentMethodId *int   `form:"payment_method_id"`
	SeatList        []int  `form:"seat_id" binding:"required"`
}

type OrderResponse struct {
	OrderId    int      `json:"id"`
	ScheduleId int      `json:"schedule_id"`
	UserId     int      `json:"user_id"`
	MovieId    int      `json:"movie_id"`
	MovieName  string   `json:"movie_name"`
	Status     string   `json:"status"`
	Date       string   `json:"date"`
	Time       string   `json:"time"`
	Genres     []string `json:"genres"`
	CinemaId   int      `json:"cinema_id"`
	Cinema     string   `json:"cinema"`
	Location   string   `json:"location"`
	TotalSeat  int      `json:"total_seat"`
	SeatList   []string `json:"seat_list"`
	TotalPrice int      `json:"total_price"`
}

type UpdatePaymentRequest struct {
	OrderId         int `form:"id" binding:"required"`
	PaymentMethodId int `form:"payment_method_id" binding:"required"`
}

type CancelOrderRequest struct {
	OrderId int `form:"id" binding:"required"`
}
