package service

import (
	"fmt"

	"github.com/limeyez/go-chat-service/sso/internal/repository"
	"github.com/limeyez/go-chat-service/sso/internal/service/utils"
)

func Register(email string, password string) (int, error) {
	//Проверка на то, есть ли уже пользователь с переданным email;
	if repository.CheckUserByEmail(email) {
		return 0, fmt.Errorf("ошибка регистрации: пользователь с email: \"%v\" уже существует", email)
	}
	//Хэширование пароля (соль уже внутри алгоритма)
	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		return 0, err
	}
	//Добавление пользователя в DB
	userID, err := repository.AddUser(email, hashedPassword)
	if err != nil {
		return 0, err
	}

	return userID, nil
}
