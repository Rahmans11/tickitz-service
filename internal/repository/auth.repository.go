package repository

import (
	"context"
	"log"

	"github.com/Rahmans11/tickitz-service/internal/dto"
	"github.com/Rahmans11/tickitz-service/internal/model"
)

type AuthRepo interface {
	FindByEmail(c context.Context, db DBTX, email string) (model.Auth, error)
	FindByEmailAndPassword(c context.Context, db DBTX, email, password string) (model.Auth, error)
	CheckExistingEmail(c context.Context, db DBTX, email string) (bool, error)
	InsertToUsers(c context.Context, db DBTX, newUser dto.AuthRequest) (model.Auth, error)
}
type AuthRepository struct {
	//db *pgxpool.Pool
}

func NewAuthRepository() *AuthRepository {
	return &AuthRepository{
		//db: db,
	}
}

func (a AuthRepository) FindByEmail(c context.Context, db DBTX, email string) (model.Auth, error) {
	authData := model.Auth{}

	sqlStr := "SELECT id, email, password, role FROM users WHERE email = $1"

	err := db.QueryRow(c, sqlStr, email).Scan(&authData.Id, &authData.Email, &authData.Password, &authData.Role)
	if err != nil {
		log.Println(err.Error())
		return model.Auth{}, err
	}

	return authData, nil
}

func (a AuthRepository) FindByEmailAndPassword(c context.Context, db DBTX, email, password string) (model.Auth, error) {
	authData := model.Auth{}

	sqlStr := "SELECT id, email, password, role FROM users WHERE email = $1 AND password = $2"

	err := db.QueryRow(c, sqlStr, email, password).Scan(&authData.Id, &authData.Email, &authData.Password, &authData.Role)
	if err != nil {
		log.Println(err.Error())
		return model.Auth{}, err
	}

	return authData, nil
}

func (a AuthRepository) CheckExistingEmail(c context.Context, db DBTX, email string) (bool, error) {
	authData := model.Auth{}

	sqlStr := "SELECT id, email, password, role FROM users WHERE email = $1"

	err := db.QueryRow(c, sqlStr, email).Scan(&authData.Id, &authData.Role, &authData.Email, &authData.Password)

	if err != nil {
		return false, nil
	}

	return true, nil
}

func (a AuthRepository) InsertToUsers(c context.Context, db DBTX, newUser dto.AuthRequest) (model.Auth, error) {

	authData := model.Auth{}

	sqlStr := "INSERT INTO users (email, password) VALUES ($1, $2) RETURNING id, email, password, role"

	values := []any{newUser.Email, newUser.Password}

	row := db.QueryRow(c, sqlStr, values...)

	if err := row.Scan(&authData.Id, &authData.Email, &authData.Password, &authData.Role); err != nil {
		return model.Auth{}, err
	}

	return authData, nil
}
