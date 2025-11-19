package service

import (
	"errors"
	"log"

	"github.com/limeyez/go-chat-service/sso/internal/repository"
	"github.com/limeyez/go-chat-service/sso/internal/service/utils"
)

type LoginOutput struct {
	UserId int
	Token  string
}

func Login(email string, password string) (*LoginOutput, error) {

	//Получение информации о пользователе по email из базы данных
	userInfo, err := repository.GetUserByEmail(email)
	if err != nil {
		log.Println(err)
		return nil, errors.New("ошибка получения информации о пользователе")
	}
	//!!!!!!!!!!!!!!!!Заглушка!!!!!!!!!!!!!!!!!!!!!!!!
	hashPass, err := utils.HashPassword(password)
	if err != nil {
		log.Println(err)
		return nil, errors.New("ошибка хэширования пароля в login (нужно будет удалить)")
	}
	userInfo.PasswordHash = hashPass
	//!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!
	//Проверка пароля на валидность
	if err = utils.ComparePassword(userInfo.PasswordHash, password); err != nil {
		log.Println(err)
		return nil, errors.New("ошибка входа: пароль не действителен")
	}
	//Создаем токен Jwt
	token, err := GenerateJWT(userInfo.ID)
	if err != nil {
		log.Println(err)
		return nil, errors.New("ошибка генерации jwt")
	}
	return &LoginOutput{UserId: userInfo.ID, Token: token}, nil
}
