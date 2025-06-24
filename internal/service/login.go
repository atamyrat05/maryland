package service

import (
	"errors"
	"maryland/internal/model"
	"maryland/internal/repository"

	"time"

	"github.com/dgrijalva/jwt-go"
)

const (
	securityKey = "qwerty"
	tokenTLL    = 24 * time.Hour
)

type tokenClaims struct {
	jwt.StandardClaims
	UserId int
}

type LoginService struct {
	repo repository.Login
}

func NewLoginService(repo repository.Login) *LoginService {
	return &LoginService{repo: repo}
}

func (l *LoginService) GenerateToken(userInput model.UserInput) (string, error) {
	user, err := l.repo.Get(userInput.Login, userInput.Password)
	if err != nil {
		return "", err
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, tokenClaims{
		jwt.StandardClaims{
			ExpiresAt: time.Now().Add(tokenTLL).Unix(),
			IssuedAt:  time.Now().Unix(),
		},
		user.Id,
	})

	return token.SignedString([]byte(securityKey))
}

func (l *LoginService) ParseToken(accessToken string) (int, error) {
	token, err := jwt.ParseWithClaims(accessToken, &tokenClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("invalid sign-in method")
		}
		return []byte(securityKey), nil
	})
	if err != nil {
		return 0, err
	}

	claims, ok := token.Claims.(*tokenClaims)
	if !ok {
		return 0, errors.New("token claims are not type of *tokenClaims")
	}
	return claims.UserId, nil
}
