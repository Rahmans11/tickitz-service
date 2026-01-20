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
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProfileRepository struct {
	db *pgxpool.Pool
}

func NewProfileRepository(db *pgxpool.Pool) *ProfileRepository {
	return &ProfileRepository{
		db: db,
	}
}

func (p ProfileRepository) FindProfile(c context.Context, id int) (model.Profile, error) {
	profile := model.Profile{}

	sqlStr := `
	SELECT id, first_name, last_name, email, phone_number, profile_photo, point_user
	FROM users 
	WHERE id = $1
	`
	err := p.db.QueryRow(c, sqlStr, id).Scan(&profile.UserId, &profile.FirstName, &profile.LastName,
		&profile.Email, &profile.PhoneNumber, &profile.ProfilePhoto, &profile.PointUser)
	if err != nil {
		log.Println(err.Error())
		return model.Profile{}, err
	}

	return profile, nil
}

func (p ProfileRepository) EditProfile(ctx context.Context, data dto.EditProfile, id int) (pgconn.CommandTag, error) {

	var setClauses []string
	var args []any
	paramIndex := 1

	if data.FirstName != nil {
		setClauses = append(setClauses, fmt.Sprintf("first_name = $%d", paramIndex))
		args = append(args, data.FirstName)
		paramIndex++
	}

	if data.LastName != nil {
		setClauses = append(setClauses, fmt.Sprintf("last_name = $%d", paramIndex))
		args = append(args, data.LastName)
		paramIndex++
	}

	if data.PhoneNumber != nil {
		setClauses = append(setClauses, fmt.Sprintf("phone_number = $%d", paramIndex))
		args = append(args, data.PhoneNumber)
		paramIndex++
	}

	if data.ProfilePhoto != nil {
		setClauses = append(setClauses, fmt.Sprintf("profile_photo = $%d", paramIndex))
		args = append(args, data.ProfilePhoto.Filename)
		paramIndex++
	}

	if len(setClauses) == 0 {
		return pgconn.CommandTag{}, fmt.Errorf("no fields provided for update")
	}

	query := fmt.Sprintf("UPDATE users SET %s WHERE id = $%d;",
		strings.Join(setClauses, ", "),
		paramIndex,
	)
	args = append(args, id)

	return p.db.Exec(ctx, query, args...)

}

func (p ProfileRepository) FindPhoto(ctx context.Context, id int) (string, error) {

	var photo sql.NullString

	sqlStr := `
	SELECT profile_photo
	FROM users 
	WHERE id = $1
	`
	err := p.db.QueryRow(ctx, sqlStr, id).Scan(&photo)
	if err != nil {
		log.Println(err.Error())
		return "", err
	}

	return photo.String, nil
}
