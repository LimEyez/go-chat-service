package service

import (
	"fmt"

	"github.com/limeyez/go-chat-service/sso/internal/repository"
)

type LoginOutput struct {
	UserId int
	Token  string
}

func Login(email string, password string) (*LoginOutput, error) {

	//Получение информации о пользователе по email из базы данных
	userInfo, err := repository.GetUserByEmail(email)
	if err != nil {
		return nil, fmt.Errorf("ошибка получения информации о пользователе: %v", err)
	}
	//Проверка переданного пароля на валидность
	passHash, err := HashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("ошибка входа: %v", err)
	}
	if passHash != userInfo.PasswordHash {
		return nil, fmt.Errorf("ошибка входа: пароль не действителен")
	}

	return &LoginOutput{UserId: userInfo.ID, Token: GenerateToken(&userInfo.ID)}, nil
}
