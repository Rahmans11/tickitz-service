package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"unicode"

	"github.com/Rahmans11/tickitz-service/internal/dto"
	"github.com/Rahmans11/tickitz-service/internal/err"
	"github.com/Rahmans11/tickitz-service/internal/repository"
	"github.com/Rahmans11/tickitz-service/pkg"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type AuthService struct {
	authRepository repository.AuthRepo
	redis          *redis.Client
	db             *pgxpool.Pool
}

func NewAuthService(authRepository repository.AuthRepo, db *pgxpool.Pool, rdb *redis.Client) *AuthService {
	return &AuthService{
		authRepository: authRepository,
		redis:          rdb,
		db:             db,
	}
}

func (a AuthService) Login(c context.Context, loginData dto.AuthRequest) (dto.AuthResponse, error) {

	data, e := a.authRepository.FindByEmail(c, a.db, loginData.Email)
	if e != nil {
		return dto.AuthResponse{}, e
	}

	hp := data.Password
	// log.Printf(`login pass: %v`, loginData.Password)
	// log.Printf(`db pass: %v`, hp)

	if len(hp) == 0 {
		return dto.AuthResponse{}, errors.New("email or password is wrong")
	}
	hc := pkg.HashConfig{}
	p, e := hc.ComparePwdAndHash(loginData.Password, hp)
	if e != nil {
		return dto.AuthResponse{}, e
	}

	if !p {
		return dto.AuthResponse{}, errors.New("email or password is wrong")
	}

	response := dto.AuthResponse{
		Id:    data.Id,
		Email: data.Email,
		Role:  data.Role,
	}

	token, e := a.GenJWTToken(response)
	if e != nil {
		return dto.AuthResponse{}, err.FailedGenerateToken
	}

	response.Token = token

	rkey := fmt.Sprintf("rahman:tickitz:whitelist-token:%d", data.Id)
	rsc := a.redis.Get(c, rkey)

	if rsc.Err() == nil {
		var result dto.AuthResponse
		cache, e := rsc.Bytes()
		if e != nil {
			log.Println(e.Error())
		} else {
			e := json.Unmarshal(cache, &result)
			if e != nil {
				log.Println(e.Error())
			} else {
				return result, nil
			}
		}
	}

	if rsc.Err() == redis.Nil {
		log.Println("profile cache miss")
	}

	cachestr, e := json.Marshal(token)
	if e != nil {
		log.Println(e.Error())
		log.Println("failed to marshal")
	} else {
		status := a.redis.Set(c, rkey, string(cachestr), 0)
		if status.Err() != nil {
			log.Println("caching failed")
			log.Println(status.Err().Error())
		}
	}

	return response, nil
}

func (a AuthService) Register(c context.Context, newUser dto.AuthRequest) (dto.AuthResponse, error) {
	// //log.Printf(`service %v`, newUser)
	exists, e := a.authRepository.CheckExistingEmail(c, a.db, newUser.Email)
	if e != nil {
		//log.Printf(`eor 1 %v`, newUser)
		return dto.AuthResponse{}, e
	}
	if exists {
		//log.Printf(`eor2 %v`, newUser)
		return dto.AuthResponse{}, err.ExistingEmail
	}

	email := strings.TrimSpace(newUser.Email)
	if email == "" {
		return dto.AuthResponse{}, e
	}

	if !strings.Contains(email, "@") {
		return dto.AuthResponse{}, err.InvalidFormatEmail
	}

	if strings.HasPrefix(email, "@") || strings.HasSuffix(email, "@") {
		return dto.AuthResponse{}, err.InvalidFormatEmail
	}

	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return dto.AuthResponse{}, err.InvalidFormatEmail
	}

	localPart := parts[0]
	domain := parts[1]

	if localPart == "" {
		return dto.AuthResponse{}, err.InvalidFormatEmail
	}

	if !strings.Contains(domain, ".") || strings.HasPrefix(domain, ".") || strings.HasSuffix(domain, ".") {
		return dto.AuthResponse{}, err.InvalidFormatEmail
	}

	if len(newUser.Password) < 6 {
		return dto.AuthResponse{}, err.InvalidFormatPassword
	}

	var hasUpper, hasLower, hasDigit, hasSpecial bool

	for _, char := range newUser.Password {
		if unicode.IsUpper(char) {
			hasUpper = true
		} else if unicode.IsLower(char) {
			hasLower = true
		} else if unicode.IsDigit(char) {
			hasDigit = true
		} else if unicode.IsPunct(char) || unicode.IsSymbol(char) {
			hasSpecial = true
		}
	}

	if !hasUpper {
		return dto.AuthResponse{}, err.InvalidFormatPassword
	}
	if !hasLower {
		return dto.AuthResponse{}, err.InvalidFormatPassword
	}
	if !hasDigit {
		return dto.AuthResponse{}, err.InvalidFormatPassword
	}
	if !hasSpecial {
		return dto.AuthResponse{}, err.InvalidFormatPassword
	}

	//log.Printf(`otw hash%v`, newUser)
	hc := pkg.HashConfig{}
	hc.UseRecommended()

	hp, e := hc.GenHash(newUser.Password)
	if e != nil {
		return dto.AuthResponse{}, e
	}

	newUser.Password = hp

	//log.Printf(`otw insert%v`, newUser)
	data, e := a.authRepository.InsertToUsers(c, a.db, newUser)
	if e != nil {
		return dto.AuthResponse{}, e
	}

	response := dto.AuthResponse{
		Id:    data.Id,
		Email: data.Email,
		Role:  data.Role,
	}

	token, e := a.GenJWTToken(response)
	if e != nil {
		return dto.AuthResponse{}, err.FailedGenerateToken
	}

	response.Token = token

	rkey := fmt.Sprintf("rahman:tickitz:whitelist-token:%d", data.Id)
	rsc := a.redis.Get(c, rkey)

	if rsc.Err() == nil {
		var result dto.AuthResponse
		cache, e := rsc.Bytes()
		if e != nil {
			log.Println(e.Error())
		} else {
			e := json.Unmarshal(cache, &result)
			if e != nil {
				log.Println(e.Error())
			} else {
				return result, nil
			}
		}
	}

	if rsc.Err() == redis.Nil {
		log.Println("profile cache miss")
	}

	cachestr, e := json.Marshal(token)
	if e != nil {
		log.Println(e.Error())
		log.Println("failed to marshal")
	} else {
		status := a.redis.Set(c, rkey, string(cachestr), 0)
		if status.Err() != nil {
			log.Println("caching failed")
			log.Println(status.Err().Error())
		}
	}

	return response, nil
}

func (a AuthService) GenJWTToken(user dto.AuthResponse) (string, error) {
	claims := pkg.NewJWTClaims(user.Id, user.Role)
	return claims.GenToken()
}

func (a AuthService) Logout(ctx context.Context, id int) error {

	rkey := fmt.Sprintf("rahman:tickitz:whitelist-token:%d", id)
	deleted, err := a.redis.Del(ctx, rkey).Result()
	if err != nil {
		return err
	}

	if deleted == 0 {
		fmt.Printf("Key %s not found in Redis (or already deleted)\n", rkey)
	} else {
		fmt.Printf("Key %s deleted successfully\n", rkey)
	}

	return nil
}
