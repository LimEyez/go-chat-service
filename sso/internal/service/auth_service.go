package service

import (
	"github.com/limeyez/go-chat-service/sso/internal/auth"
)

func Auth(accessToken auth.AccessToken) (userID int64, err error) {

	//Проверяем токен на иистекший срок действия
	err = accessToken.IsExpired()
	if err != nil {
		return 0, err
	}

	//получаем тело (payload) access (jwt) токена
	payload, err := accessToken.GetPayload()
	if err != nil {
		return 0, err
	}

	return (*payload)["sub"].(int64), nil
}
