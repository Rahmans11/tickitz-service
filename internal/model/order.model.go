package model

import "time"

type Schedules struct {
	ScheduleId *int       `db:"id"`
	MovieId    *int       `db:"movie_id"`
	MovieName  *string    `db:"movie_name"`
	Cinema     *string    `db:"cinema"`
	City       *string    `db:"city"`
	Location   *string    `db:"location"`
	ShowTime   *time.Time `db:"show_time"`
}

type Seats struct {
	SeatId   int    `db:"id"`
	SeatName string `db:"seat_name"`
}

type SoldSeats struct {
	ScheduleId *int       `db:"schedule_id"`
	MovieId    *int       `db:"movie_id"`
	CinemaId   *int       `db:"cinema_id"`
	SeatPrice  *int       `db:"price"`
	ShowTime   *time.Time `db:"show_time"`
	SeatId     *int       `db:"seat_id"`
	SeatName   *string    `db:"seat_name"`
	OrderId    *int       `db:"order_id"`
}

type Order struct {
	OrderId    int      `db:"id"`
	ScheduleId int      `db:"schedule_id"`
	UserId     int      `db:"user_id"`
	MovieId    int      `db:"movie_id"`
	MovieName  string   `db:"movie_name"`
	Status     string   `db:"status"`
	Date       string   `db:"date"`
	Time       string   `db:"time"`
	Genres     []string `db:"genres"`
	CinemaId   int      `db:"cinema_id"`
	Cinema     string   `db:"cinema"`
	Location   string   `db:"location"`
	TotalSeat  int      `db:"total_seat"`
	SeatList   []string `db:"seat_list"`
	TotalPrice int      `db:"total_price"`
}
