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
}

type ProfileRepository struct {
	//db *pgxpool.Pool
}

func NewProfileRepository() *ProfileRepository {
	return &ProfileRepository{
		//	db: db,
		// db *pgxpool.Pool
	}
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

	// var setClauses []string
	// var args []any
	// paramIndex := 1

	// if data.FirstName != nil {
	// 	setClauses = append(setClauses, fmt.Sprintf("first_name = $%d", paramIndex))
	// 	args = append(args, data.FirstName)
	// 	paramIndex++
	// }

	// if data.LastName != nil {
	// 	setClauses = append(setClauses, fmt.Sprintf("last_name = $%d", paramIndex))
	// 	args = append(args, data.LastName)
	// 	paramIndex++
	// }

	// if data.PhoneNumber != nil {
	// 	setClauses = append(setClauses, fmt.Sprintf("phone_number = $%d", paramIndex))
	// 	args = append(args, data.PhoneNumber)
	// 	paramIndex++
	// }

	// if data.ProfilePhoto != nil {
	// 	setClauses = append(setClauses, fmt.Sprintf("profile_photo = $%d", paramIndex))
	// 	args = append(args, data.ProfilePhoto.Filename)
	// 	paramIndex++
	// }

	// if len(setClauses) == 0 {
	// 	return pgconn.CommandTag{}, fmt.Errorf("no fields provided for update")
	// }

	// query := fmt.Sprintf("UPDATE users SET %s WHERE id = $%d;",
	// 	strings.Join(setClauses, ", "),
	// 	paramIndex,
	// )
	// args = append(args, id)

	// return db.Exec(ctx, query, args...)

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

	//log.Println(sqlStr.String())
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
