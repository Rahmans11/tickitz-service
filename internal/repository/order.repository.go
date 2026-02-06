package repository

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/Rahmans11/tickitz-service/internal/dto"
	"github.com/Rahmans11/tickitz-service/internal/model"
)

type OrderRepo interface {
	FindSchedule(c context.Context, db DBTX, scheduleFilter dto.ScheduleFilter) ([]model.Schedules, error)
	FindSeats(c context.Context, db DBTX) ([]model.Seats, error)
	FindSoldSeats(c context.Context, db DBTX, scheduleId int) ([]model.SoldSeats, error)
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

	sqlStr.WriteString(fmt.Sprintf(`
	s.id, s.movie_id, m.movie_name, c.name AS cinema, ct.name AS city, c.address AS location, s.show_time
	FROM schedules s
	JOIN movies m ON s.movie_id = m.id
	JOIN cinemas c ON s.cinema_id = c.id
	Join cities ct ON c.city_id = ct.id
	WHERE s.movie_id = $%d
	`, paramIndex))
	args = append(args, scheduleFilter.MovieId)
	paramIndex++

	if scheduleFilter.City != "" {
		sqlStr.WriteString(fmt.Sprintf("AND ct.name LIKE '$%d'", paramIndex))
		args = append(args, scheduleFilter.City)
		paramIndex++
	}

	sqlStr.WriteString(fmt.Sprintf(`
    GROUP BY s.id, s.movie_id, m.movie_name, c.name, c.address, ct.name, s.show_time
	LIMIT 4 OFFSET $%d 
	`, paramIndex))
	args = append(args, scheduleFilter.Page)
	paramIndex++

	//log.Println(sqlStr.String())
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

	// log.Println("test")
	// log.Println(scheduleId)
	sqlStr :=
		`SELECT
		sc.id AS schedule_id ,sc.movie_id AS movie_id, sc.cinema_id, sc.price, sc.show_time, s.id AS seat_id, s.seat_name, o.id AS order_id
		FROM seat_orders so
		JOIN seats s ON so.seat_id = s.id
		JOIN orders o ON so.order_id = o.id
		JOIN schedules sc ON o.schedule_id = sc.id
		WHERE sc.id = $1
		GROUP BY sc.id ,sc.movie_id, sc.cinema_id, sc.price, sc.show_time, s.id, s.seat_name, o.id`

	rows, err := db.Query(c, sqlStr, scheduleId)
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

	log.Println(soldSeats)
	return soldSeats, nil
}

func (p ProfileRepository) CreateOrder(ctx context.Context, db DBTX, data dto.OrderRequest) (int, error) {

	var args []any

	var orderId int
	sqlStr :=
		`
	INSERT INTO orders (user_id, schedule_id, payer_name, payer_email, payer_phone) 
	values (7, 88, 'Huntley Blair', 'hblair0@weebly.com', '637-165-7248')
	RETURNING id
	`

	args = append(args, data.UserId, data.ScheduleId, data.PayerName, data.PayerEmail, data.PayerPhone)

	e := db.QueryRow(ctx, sqlStr, args...).Scan(&orderId)
	if e != nil {
		return 0, fmt.Errorf("%s", e.Error())
	}

	return orderId, nil
}

// func InsertUserAndGetID(ctx context.Context, conn *pgx.Conn, username, email string) (string, pgconn.CommandTag, error) {
// 	// The SQL query with the RETURNING clause
// 	sqlStatement := `
// 		INSERT INTO users (username, email)
// 		VALUES ($1, $2)
// 		RETURNING id;
// 	`

// 	// Execute the query
// 	rows, err := conn.Query(ctx, sqlStatement, username, email)
// 	if err != nil {
// 		return "", pgconn.CommandTag{}, fmt.Errorf("query execution failed: %w", err)
// 	}
// 	// Defer closing the rows to ensure resources are released.
// 	defer rows.Close()

// 	var userID string
// 	// Iterate through the result set (should only be one row in this case)
// 	if rows.Next() {
// 		// Scan the value from the current row into the variable
// 		err = rows.Scan(&userID)
// 		if err != nil {
// 			return "", pgconn.CommandTag{}, fmt.Errorf("failed to scan row: %w", err)
// 		}
// 	} else {
// 		// If Next() returns false without a row, it might be ErrNoRows.
// 		// Check rows.Err() to see if an error occurred.
// 		if err := rows.Err(); err != nil {
// 			return "", pgconn.CommandTag{}, fmt.Errorf("error during row iteration: %w", err)
// 		}
// 		return "", pgconn.CommandTag{}, pgx.ErrNoRows // Or handle as appropriate
// 	}

// 	// Check for errors that occurred during iteration or at the end of the query
// 	if err = rows.Err(); err != nil {
// 		return "", pgconn.CommandTag{}, fmt.Errorf("error after row processing: %w", err)
// 	}

// 	// Get the command tag. It is only available after rows are closed or Next() has returned false.
// 	commandTag := rows.CommandTag()

// 	return userID, commandTag, nil
// }
