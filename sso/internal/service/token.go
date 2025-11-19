package service

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const privateKey = "thisIsPrivateToken"

func GenerateJWT(userID int) (string, error) {

	token := jwt.NewWithClaims(jwt.SigningMethodHS256,
		jwt.MapClaims{
			"sub": userID,            //идентификатор пользователя (Subject)
			"iat": time.Now().Unix(), //Время выдачи токена (Issued At)
			"exp": 86400,             //Время действия токена (сутки)
		})
	s, err := token.SignedString([]byte(privateKey))

	if err != nil {
		return "", err
	}
	return s, nil
}
