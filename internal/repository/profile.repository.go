package repository

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"strings"

	"github.com/Rahmans11/tickitz-service/internal/dto"
	"github.com/Rahmans11/tickitz-service/internal/model"
	"github.com/jackc/pgx/v5/pgconn"
)

type ProfileRepo interface {
	FindProfile(c context.Context, db DBTX, id int) (model.Profile, error)
	EditProfile(ctx context.Context, db DBTX, data dto.EditProfile, id int) (pgconn.CommandTag, error)
	FindPhoto(ctx context.Context, db DBTX, id int) (string, error)
	FindOldPassword(ctx context.Context, db DBTX, id int) (string, error)
	ChangePassword(ctx context.Context, db DBTX, newPassword string, id int) (pgconn.CommandTag, error)
	OrderHistory(c context.Context, db DBTX, userId, offset int) ([]model.Order, error)
}

type ProfileRepository struct {
}

func NewProfileRepository() *ProfileRepository {
	return &ProfileRepository{}
}

func (p ProfileRepository) FindProfile(c context.Context, db DBTX, id int) (model.Profile, error) {
	profile := model.Profile{}

	sqlStr := `
	SELECT id, first_name, last_name, email, phone_number, profile_photo, point_user
	FROM users 
	WHERE id = $1
	`
	err := db.QueryRow(c, sqlStr, id).Scan(&profile.UserId, &profile.FirstName, &profile.LastName,
		&profile.Email, &profile.PhoneNumber, &profile.ProfilePhoto, &profile.PointUser)
	if err != nil {
		log.Println(err.Error())
		return model.Profile{}, err
	}

	return profile, nil
}

func (p ProfileRepository) EditProfile(ctx context.Context, db DBTX, data dto.EditProfile, id int) (pgconn.CommandTag, error) {

	var args []any
	paramIndex := 1
	fieldCount := 0

	var sqlStr strings.Builder
	sqlStr.WriteString(`
	UPDATE users SET
	`)

	if data.FirstName != nil {
		if fieldCount > 0 {
			sqlStr.WriteString(", ")
		}
		sqlStr.WriteString(fmt.Sprintf("first_name = $%d", paramIndex))
		args = append(args, data.FirstName)
		paramIndex++
		fieldCount++
	}

	if data.LastName != nil {
		if fieldCount > 0 {
			sqlStr.WriteString(", ")
		}
		sqlStr.WriteString(fmt.Sprintf("last_name = $%d", paramIndex))
		args = append(args, data.LastName)
		paramIndex++
		fieldCount++
	}

	if data.PhoneNumber != nil {
		if fieldCount > 0 {
			sqlStr.WriteString(", ")
		}
		sqlStr.WriteString(fmt.Sprintf("phone_number = $%d", paramIndex))
		args = append(args, data.PhoneNumber)
		paramIndex++
		fieldCount++
	}

	if data.ProfilePhoto != nil {
		if fieldCount > 0 {
			sqlStr.WriteString(", ")
		}
		sqlStr.WriteString(fmt.Sprintf("profile_photo = $%d", paramIndex))
		args = append(args, data.ProfilePhoto.Filename)
		paramIndex++
		fieldCount++
	}

	sqlStr.WriteString(fmt.Sprintf(" WHERE id = $%d", paramIndex))

	args = append(args, id)

	return db.Exec(ctx, sqlStr.String(), args...)
}

func (p ProfileRepository) FindPhoto(ctx context.Context, db DBTX, id int) (string, error) {

	var photo sql.NullString

	sqlStr := `
	SELECT profile_photo
	FROM users 
	WHERE id = $1
	`
	err := db.QueryRow(ctx, sqlStr, id).Scan(&photo)
	if err != nil {
		log.Println(err.Error())
		return "", err
	}

	return photo.String, nil
}

func (p ProfileRepository) FindOldPassword(ctx context.Context, db DBTX, id int) (string, error) {

	var oldPassword string

	sqlStr := `
	SELECT password, id
	FROM users 
	WHERE id = $1
	`
	err := db.QueryRow(ctx, sqlStr, id).Scan(&oldPassword, &id)
	if err != nil {
		log.Println(err.Error())
		return "", err
	}

	return oldPassword, nil
}

func (p ProfileRepository) ChangePassword(ctx context.Context, db DBTX, newPassword string, id int) (pgconn.CommandTag, error) {

	sqlStr := `
	UPDATE users SET password = $1
	WHERE id = $2
	`

	return db.Exec(ctx, sqlStr, newPassword, id)
}

func (p ProfileRepository) OrderHistory(c context.Context, db DBTX, userId, offset int) ([]model.Order, error) {

	sqlStr :=
		`
	SELECT 
	o.id, s.id AS schedule_id, o.user_id, m.id AS movie_id, m.movie_name, ARRAY_AGG(DISTINCT(g.name)) AS "genres",
	EXTRACT(DAY FROM s.show_time) || ' ' || EXTRACT(MONTH FROM s.show_time) || ' ' || EXTRACT(YEAR FROM s.show_time) AS Date,
	EXTRACT(HOUR FROM s.show_time) || ':' || EXTRACT(MINUTE FROM s.show_time) AS Time,
	c.id as "cinema id", c.name AS cinema, o.status,
	c.name || ', ' || ct.name || ' ' || c.address AS location,
	COUNT (DISTINCT so.seat_id) AS "total seat",
	ARRAY_AGG(DISTINCT se.seat_name) AS "seat list",
	o.total_price
	FROM orders o
	JOIN schedules s ON o.schedule_id = s.id
	JOIN cinemas c ON s.cinema_id = c.id
	JOIN cities ct ON c.city_id = ct.id
	JOIN movies m ON s.movie_id = m.id
	JOIN movie_genres mg ON m.id = mg.movie_id
	JOIN genres g ON mg.genre_id = g.id
	JOIN seat_orders so ON o.id = so.order_id
	JOIN seats se ON so.seat_id = se.id
	WHERE o.user_id = $1
	GROUP BY o.id, o.user_id, c.id, c.name, m.movie_name, s.id, m.id,
	s.show_time, o.total_price, o.status, c.name, ct.name, c.address
	LIMIT 5 OFFSET $2
	`

	rows, err := db.Query(c, sqlStr, userId, offset)
	if err != nil {
		log.Println(err.Error())
		return nil, err
	}

	defer rows.Close()

	var orderHistory []model.Order
	for rows.Next() {
		result := model.Order{}
		err := rows.Scan(&result.OrderId, &result.ScheduleId, &result.UserId, &result.MovieId, &result.MovieName, &result.Genres, &result.Date, &result.Time, &result.CinemaId, &result.Cinema,
			&result.Status, &result.Location, &result.TotalSeat, &result.SeatList, &result.TotalPrice)
		if err != nil {
			log.Println(err.Error())
			return nil, err
		}

		orderHistory = append(orderHistory, result)
	}

	return orderHistory, nil
}
