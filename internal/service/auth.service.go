package service

import (
	"context"
	"errors"
	"strings"
	"unicode"

	"github.com/Rahmans11/tickitz-service/internal/dto"
	"github.com/Rahmans11/tickitz-service/internal/repository"
	"github.com/Rahmans11/tickitz-service/pkg"
)

type AuthService struct {
	authRepository *repository.AuthRepository
}

func NewAuthService(authRepository *repository.AuthRepository) *AuthService {
	return &AuthService{
		authRepository: authRepository,
	}
}

var FailedGenerateToken = errors.New("Failed to generate Token")

func (a AuthService) Login(c context.Context, loginData dto.AuthRequest) (dto.AuthResponse, error) {

	data, err := a.authRepository.FindByEmail(c, loginData.Email)
	if err != nil {
		return dto.AuthResponse{}, err
	}

	hp := data.Password
	// log.Printf(`login pass: %v`, loginData.Password)
	// log.Printf(`db pass: %v`, hp)

	if len(hp) == 0 {
		return dto.AuthResponse{}, errors.New("email or password is wrong")
	}
	hc := pkg.HashConfig{}
	hc.ComparePwdAndHash(loginData.Password, hp)

	response := dto.AuthResponse{
		Id:    data.Id,
		Email: data.Email,
		Role:  data.Role,
	}

	token, err := a.GenJWTToken(response)
	if err != nil {
		return dto.AuthResponse{}, FailedGenerateToken
	}

	response.Token = token

	return response, nil
}

var ExistingEmail = errors.New("Email already registered")

var InvalidFormatEmail = errors.New("Invalid Email Format")

var InvalidFormatPassword = errors.New("Invalid Password Format")

func (a AuthService) Register(c context.Context, newUser dto.AuthRequest) (dto.AuthResponse, error) {
	// //log.Printf(`service %v`, newUser)
	exists, err := a.authRepository.CheckExistingEmail(c, newUser.Email)
	if err != nil {
		//log.Printf(`error 1 %v`, newUser)
		return dto.AuthResponse{}, err
	}
	if exists {
		//log.Printf(`error2 %v`, newUser)
		return dto.AuthResponse{}, ExistingEmail
	}

	email := strings.TrimSpace(newUser.Email)
	if email == "" {
		return dto.AuthResponse{}, err
	}

	if !strings.Contains(email, "@") {
		return dto.AuthResponse{}, InvalidFormatEmail
	}

	if strings.HasPrefix(email, "@") || strings.HasSuffix(email, "@") {
		return dto.AuthResponse{}, InvalidFormatEmail
	}

	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return dto.AuthResponse{}, InvalidFormatEmail
	}

	localPart := parts[0]
	domain := parts[1]

	if localPart == "" {
		return dto.AuthResponse{}, InvalidFormatEmail
	}

	if !strings.Contains(domain, ".") || strings.HasPrefix(domain, ".") || strings.HasSuffix(domain, ".") {
		return dto.AuthResponse{}, InvalidFormatEmail
	}

	if len(newUser.Password) < 6 {
		return dto.AuthResponse{}, InvalidFormatPassword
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
		return dto.AuthResponse{}, InvalidFormatPassword
	}
	if !hasLower {
		return dto.AuthResponse{}, InvalidFormatPassword
	}
	if !hasDigit {
		return dto.AuthResponse{}, InvalidFormatPassword
	}
	if !hasSpecial {
		return dto.AuthResponse{}, InvalidFormatPassword
	}

	//log.Printf(`otw hash%v`, newUser)
	hc := pkg.HashConfig{}
	hc.UseRecommended()

	hp, err := hc.GenHash(newUser.Password)
	if err != nil {
		return dto.AuthResponse{}, err
	}

	newUser.Password = hp

	//log.Printf(`otw insert%v`, newUser)
	data, err := a.authRepository.InsertToUsers(c, newUser)
	if err != nil {
		return dto.AuthResponse{}, err
	}

	response := dto.AuthResponse{
		Id:    data.Id,
		Email: data.Email,
		Role:  data.Role,
	}

	token, err := a.GenJWTToken(response)
	if err != nil {
		return dto.AuthResponse{}, FailedGenerateToken
	}

	response.Token = token

	return response, nil
}

func (a AuthService) GenJWTToken(user dto.AuthResponse) (string, error) {
	claims := pkg.NewJWTClaims(user.Id, user.Role)
	return claims.GenToken()
}
