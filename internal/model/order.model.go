package model

import "time"

type Schedules struct {
	ScheduleId int       `db:"id"`
	MovieId    int       `db:"movie_id"`
	MovieName  string    `db:"movie_name"`
	Cinema     string    `db:"cinema"`
	City       string    `db:"city"`
	Location   string    `db:"location"`
	ShowTime   time.Time `db:"show_time"`
}

type Seats struct {
	SeatId   int    `db:"id"`
	SeatName string `db:"seat_name"`
}

type SoldSeats struct {
	ScheduleId int       `db:"schedule_id"`
	MovieId    int       `db:"movie_id"`
	CinemaId   int       `db:"cinema_id"`
	SeatPrice  int       `db:"price"`
	ShowTime   time.Time `db:"show_time"`
	SeatId     int       `db:"seat_id"`
	SeatName   string    `db:"seat_name"`
	OrderId    int       `db:"order_id"`
}

type Order struct {
	OrderId    int       `db:"id"`
	ScheduleId int       `db:"schedule_id"`
	UserId     int       `db:"user_id"`
	MovieId    int       `db:"movie_id"`
	MovieName  string    `db:"movie_name"`
	Date       time.Time `db:"date"`
	Time       time.Time `db:"time"`
	Genres     []string  `db:"genres"`
	CinemaId   int       `db:"cinema_id"`
	Cinema     string    `db:"cinema"`
	Location   string    `db:"location"`
	TotalSeat  int       `db:"total_seat"`
	SeatList   []string  `db:"seat_list"`
	TotalPrice int       `db:"total_price"`
}

// SELECT
// o.id, s.id AS schedule_id, o.user_id, m.id AS movie_id, m.movie_name,
// EXTRACT(DAY FROM s.show_time) || '-' || EXTRACT(MONTH FROM s.show_time) AS Date,
// EXTRACT(HOUR FROM s.show_time) || ':' || EXTRACT(MINUTE FROM s.show_time) AS Time,
// ARRAY_AGG(g.name) AS "genres",
// c.id AS cinema_id, c.name AS cinema, ct.name || ' ' || c.address AS location,
// COUNT (DISTINCT so.seat_id) AS "total_seat",
// ARRAY_AGG(DISTINCT(se.seat_name)) AS "seat_list",
// o.total_price
// FROM orders o
// JOIN schedules s ON o.schedule_id = s.id
// JOIN cinemas c ON s.cinema_id = c.id
// JOIN cities ct ON c.city_id = ct.id
// JOIN movies m ON s.movie_id = m.id
// JOIN movie_genres mg ON m.id = mg.movie_id
// JOIN genres g ON mg.genre_id = g.id
// JOIN seat_orders so ON o.id = so.order_id
// JOIN seats se ON so.seat_id = se.id
// WHERE o.id = 1 -- input
// GROUP BY o.id, s.id, o.user_id, m.id, m.movie_name, c.id, c.name, ct.name, c.address, s.show_time, o.total_price;
