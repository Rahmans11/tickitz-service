package repository

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/Rahmans11/tickitz-service/internal/dto"
	"github.com/Rahmans11/tickitz-service/internal/model"
	"github.com/jackc/pgx/v5/pgconn"
)

type OrderRepo interface {
	FindSchedule(c context.Context, db DBTX, scheduleFilter dto.ScheduleFilter) ([]model.Schedules, error)
	FindSeats(c context.Context, db DBTX) ([]model.Seats, error)
	FindSoldSeats(c context.Context, db DBTX, scheduleId int) ([]model.SoldSeats, error)
	InsertPersonalInfo(ctx context.Context, db DBTX, data dto.OrderRequest, id int) (int, error)
	InsertSeatOrder(ctx context.Context, db DBTX, data dto.OrderRequest, orderId int) (pgconn.CommandTag, error)
	CountTotalPrice(ctx context.Context, db DBTX, orderId int) (pgconn.CommandTag, error)
	ShowOrder(c context.Context, db DBTX, orderId int) (model.Order, error)
	UpdatePayment(ctx context.Context, db DBTX, userId, orderId, paymentId int) (pgconn.CommandTag, error)
	CancelOrder(ctx context.Context, db DBTX, userId, orderId int) (pgconn.CommandTag, error)
}

type OrderRepository struct{}

func NewOrderRepository() *OrderRepository {
	return &OrderRepository{}
}

func (o OrderRepository) FindSchedule(c context.Context, db DBTX, scheduleFilter dto.ScheduleFilter) ([]model.Schedules, error) {

	var args []any
	paramIndex := 1

	var sqlStr strings.Builder
	sqlStr.WriteString(`
    SELECT
	`)

	if scheduleFilter.Year > 0 {
		sqlStr.WriteString(fmt.Sprintf("EXTRACT(YEAR FROM s.show_time) = $%d AS year,", paramIndex))
		args = append(args, scheduleFilter.Year)
		paramIndex++
	}

	if scheduleFilter.Month > 0 {
		sqlStr.WriteString(fmt.Sprintf("EXTRACT(MONTH FROM s.show_time) = $%d AS month,", paramIndex))
		args = append(args, scheduleFilter.Month)
		paramIndex++
	}

	if scheduleFilter.Day > 0 {
		sqlStr.WriteString(fmt.Sprintf("EXTRACT(DAY FROM s.show_time) = $%d AS day,", paramIndex))
		args = append(args, scheduleFilter.Day)
		paramIndex++
	}

	if scheduleFilter.Hour > 0 {
		sqlStr.WriteString(fmt.Sprintf("EXTRACT(HOUR FROM s.show_time) = $%d AS hour,", paramIndex))
		args = append(args, scheduleFilter.Hour)
		paramIndex++
	}

	if scheduleFilter.Minute > 0 {
		sqlStr.WriteString(fmt.Sprintf("EXTRACT(MINUTE FROM s.show_time) = $%d AS minute,", paramIndex))
		args = append(args, scheduleFilter.Minute)
		paramIndex++
	}

	sqlStr.WriteString(`
	s.id, s.movie_id, m.movie_name, c.name AS cinema, ct.name AS city, c.address AS location, s.show_time
	FROM schedules s
	JOIN movies m ON s.movie_id = m.id
	JOIN cinemas c ON s.cinema_id = c.id
	Join cities ct ON c.city_id = ct.id
	`)

	if scheduleFilter.MovieId != 0 {
		sqlStr.WriteString(fmt.Sprintf("WHERE s.movie_id = $%d", paramIndex))
		args = append(args, scheduleFilter.City)
		paramIndex++
	}
	if scheduleFilter.City != "" {
		sqlStr.WriteString(fmt.Sprintf("AND LOWER(ct.name) LIKE LOWER($%d)", paramIndex))
		args = append(args, scheduleFilter.City)
		paramIndex++
	}

	sqlStr.WriteString(fmt.Sprintf(`
    GROUP BY s.id, s.movie_id, m.movie_name, c.name, c.address, ct.name, s.show_time
	LIMIT 4 OFFSET $%d 
	`, paramIndex))
	args = append(args, scheduleFilter.Page)
	paramIndex++

	log.Println(sqlStr.String())
	rows, err := db.Query(c, sqlStr.String(), args...)
	if err != nil {
		log.Println(err.Error())
		return nil, err
	}

	defer rows.Close()

	var schedules []model.Schedules
	for rows.Next() {
		var schedule model.Schedules
		err := rows.Scan(&schedule.ScheduleId, &schedule.MovieId, &schedule.MovieName, &schedule.Cinema, &schedule.City,
			&schedule.Location, &schedule.ShowTime)
		if err != nil {
			log.Println(err.Error())
			return nil, err
		}

		schedules = append(schedules, schedule)
	}

	return schedules, nil
}

func (o OrderRepository) FindSeats(c context.Context, db DBTX) ([]model.Seats, error) {

	sqlStr := "SELECT id, seat_name FROM seats"

	rows, err := db.Query(c, sqlStr)
	if err != nil {
		log.Println(err.Error())
		return nil, err
	}

	defer rows.Close()

	var seats []model.Seats
	for rows.Next() {
		var seat model.Seats
		err := rows.Scan(&seat.SeatId, &seat.SeatName)
		if err != nil {
			log.Println(err.Error())
			return nil, err
		}

		seats = append(seats, seat)
	}

	return seats, nil
}

func (o OrderRepository) FindSoldSeats(c context.Context, db DBTX, scheduleId int) ([]model.SoldSeats, error) {
	var args []any

	var sqlStr strings.Builder
	sqlStr.WriteString(`
	SELECT
	sc.id AS schedule_id ,sc.movie_id AS movie_id, sc.cinema_id, sc.price, sc.show_time, s.id AS seat_id, s.seat_name, o.id AS order_id
	FROM seat_orders so
	JOIN seats s ON so.seat_id = s.id
	JOIN orders o ON so.order_id = o.id
	JOIN schedules sc ON o.schedule_id = sc.id
	`)
	if scheduleId != 0 {
		sqlStr.WriteString(fmt.Sprintf(`
	WHERE sc.id = $%d
	`, scheduleId))
		args = append(args, scheduleId)
	}
	sqlStr.WriteString(`
	GROUP BY sc.id ,sc.movie_id, sc.cinema_id, sc.price, sc.show_time, s.id, s.seat_name, o.id
	`)

	rows, err := db.Query(c, sqlStr.String(), args...)
	if err != nil {
		log.Println(err.Error())
		return nil, err
	}

	defer rows.Close()

	var soldSeats []model.SoldSeats
	for rows.Next() {
		var soldSeat model.SoldSeats
		err := rows.Scan(&soldSeat.ScheduleId, &soldSeat.MovieId, &soldSeat.CinemaId, &soldSeat.SeatPrice, &soldSeat.ShowTime,
			&soldSeat.SeatId, &soldSeat.SeatName, &soldSeat.OrderId)
		if err != nil {
			log.Println(err.Error())
			return nil, err
		}

		soldSeats = append(soldSeats, soldSeat)
	}

	return soldSeats, nil
}

func (o OrderRepository) InsertPersonalInfo(ctx context.Context, db DBTX, data dto.OrderRequest, userId int) (int, error) {

	var orderId int
	var columns []string
	var values []string
	var args []any

	i := 1

	columns = append(columns, "user_id")
	values = append(values, fmt.Sprintf("$%d", i))
	args = append(args, userId)
	i++

	columns = append(columns, "schedule_id")
	values = append(values, fmt.Sprintf("$%d", i))
	args = append(args, data.ScheduleId)
	i++

	if data.PayerName != "" {
		columns = append(columns, "payer_name")
		values = append(values, fmt.Sprintf("$%d", i))
		args = append(args, data.PayerName)
		i++
	}

	if data.PayerEmail != "" {
		columns = append(columns, "payer_email")
		values = append(values, fmt.Sprintf("$%d", i))
		args = append(args, data.PayerName)
		i++
	}

	if data.PayerPhone != "" {
		columns = append(columns, "payer_phone")
		values = append(values, fmt.Sprintf("$%d", i))
		args = append(args, data.PayerPhone)
		i++
	}

	if data.PaymentMethodId != nil {
		columns = append(columns, "payment_method_id")
		values = append(values, fmt.Sprintf("$%d", i))
		args = append(args, data.PaymentMethodId)
		i++

		columns = append(columns, "status")
		values = append(values, fmt.Sprintf("$%d", i))
		args = append(args, "PAID")
		i++
	}

	var sqlStr strings.Builder

	sqlStr.WriteString(fmt.Sprintf("INSERT INTO orders (%s) VALUES (%s) RETURNING id",
		strings.Join(columns, ", "),
		strings.Join(values, ", ")))

	e := db.QueryRow(ctx, sqlStr.String(), args...).Scan(&orderId)
	if e != nil {
		return 0, fmt.Errorf("%s", e.Error())
	}

	return orderId, nil
}

func (o OrderRepository) InsertSeatOrder(ctx context.Context, db DBTX, data dto.OrderRequest, orderId int) (pgconn.CommandTag, error) {

	seatList := data.SeatList

	var sqlStr strings.Builder
	sqlStr.WriteString("INSERT INTO seat_orders (order_id, seat_id) VALUES ")

	var values []string
	for _, seatID := range seatList {
		values = append(values, fmt.Sprintf("(%d, %d)", orderId, seatID))
	}

	sqlStr.WriteString(strings.Join(values, ", "))

	log.Println(sqlStr.String())

	return db.Exec(ctx, sqlStr.String())
}

func (o OrderRepository) CountTotalPrice(ctx context.Context, db DBTX, orderId int) (pgconn.CommandTag, error) {

	sqlStr :=
		`
	WITH count_total_price AS (
    SELECT 
    o.id, o.user_id,
    COUNT (so.seat_id) AS "total seat",
    ARRAY_AGG(se.seat_name) AS "seat list",
    s.price AS "price/seat",
    SUM(s.price) AS total_payment
    FROM orders o
    JOIN schedules s ON o.schedule_id = s.id
    JOIN seat_orders so ON o.id = so.order_id
    JOIN seats se ON so.seat_id = se.id
    WHERE o.id = $1
    GROUP BY o.id, o.user_id, s.price
	)
	UPDATE orders o
	SET total_price = ctp.total_payment
	FROM count_total_price ctp
	WHERE o.id = ctp.id
	`

	return db.Exec(ctx, sqlStr, orderId)
}

func (o OrderRepository) ShowOrder(c context.Context, db DBTX, orderId int) (model.Order, error) {
	result := model.Order{}

	sqlStr :=
		`
	SELECT 
	o.id, s.id AS schedule_id, o.user_id, m.id AS movie_id, m.movie_name,
	EXTRACT(DAY FROM s.show_time) || '-' || EXTRACT(MONTH FROM s.show_time) AS Date,
	EXTRACT(HOUR FROM s.show_time) || ':' || EXTRACT(MINUTE FROM s.show_time) AS Time,
	ARRAY_AGG(DISTINCT(g.name)) AS "genres",
	c.id AS cinema_id, c.name AS cinema, ct.name || ' ' || c.address AS location,
	COUNT (DISTINCT so.seat_id) AS "total_seat",
	ARRAY_AGG(DISTINCT(se.seat_name)) AS "seat_list",
	o.total_price, o.status
	FROM orders o
	JOIN schedules s ON o.schedule_id = s.id
	JOIN cinemas c ON s.cinema_id = c.id
	JOIN cities ct ON c.city_id = ct.id
	JOIN movies m ON s.movie_id = m.id
	JOIN movie_genres mg ON m.id = mg.movie_id
	JOIN genres g ON mg.genre_id = g.id
	JOIN seat_orders so ON o.id = so.order_id
	JOIN seats se ON so.seat_id = se.id
	WHERE o.id = $1
	GROUP BY o.id, s.id, o.user_id, m.id, m.movie_name, c.id, c.name, ct.name, c.address, s.show_time, o.total_price
	`

	err := db.QueryRow(c, sqlStr, orderId).Scan(&result.OrderId, &result.ScheduleId, &result.UserId, &result.MovieId, &result.MovieName,
		&result.Date, &result.Time, &result.Genres, &result.CinemaId, &result.Cinema, &result.Location, &result.TotalSeat, &result.SeatList,
		&result.TotalPrice, &result.Status)
	if err != nil {
		log.Println(err.Error())
		return model.Order{}, err
	}

	return result, nil
}

func (o OrderRepository) UpdatePayment(ctx context.Context, db DBTX, userId, orderId, paymentId int) (pgconn.CommandTag, error) {

	sqlStr := `
	UPDATE orders
	SET 
	payment_method_id = $1,
    status = 'PAID'
	WHERE id = $2 AND user_id = $3
	`

	return db.Exec(ctx, sqlStr, paymentId, orderId, userId)
}

func (o OrderRepository) CancelOrder(ctx context.Context, db DBTX, userId, orderId int) (pgconn.CommandTag, error) {

	sqlStr := `
	UPDATE orders
	SET 
    status = 'CANCELED'
	WHERE id = $1 AND user_id = $2
	`

	return db.Exec(ctx, sqlStr, orderId, userId)
}
