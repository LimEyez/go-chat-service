package service

import (
	"errors"
	"fmt"
	"log"

	"github.com/limeyez/go-chat-service/sso/internal/auth"
	"github.com/limeyez/go-chat-service/sso/internal/repository"
	"github.com/limeyez/go-chat-service/sso/internal/service/utils"
)

type LoginOutput struct {
	UserId       int
	AccessToken  string
	Refreshtoken string
	DeviceSecret string
}

func Login(email string, password string, deviceId string) (*LoginOutput, error) {

	sesionRepository := repository.NewSessionRepository()
	userRepository := repository.NewUserRepository()
	//Получение информации о пользователе по email из базы данных
	userInfo, err := userRepository.GetUserByEmail(email)
	if err != nil {
		log.Println(err)
		return nil, errors.New("ошибка login: не получена информации о пользователе")
	}
	//!!!!!!!!!!!!!!!!Заглушка!!!!!!!!!!!!!!!!!!!!!!!!
	hashPassword, err := utils.HashPassword(password)
	if err != nil {
		log.Println(err)
		return nil, errors.New("ошибка хэширования пароля в login (нужно будет удалить)")
	}
	userInfo.PasswordHash = hashPassword
	//!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!
	//Проверка пароля на валидность
	if err = utils.ComparePassword(userInfo.PasswordHash, password); err != nil {
		log.Println(err)
		return nil, errors.New("ошибка login: пароль не действителен")
	}
	//Генерируем access, refresh и deviceSecret
	newTokens, err := auth.GenerateAuthTokens(int64(userInfo.ID))
	if err != nil {
		return nil, fmt.Errorf("ошибка login: %w", err)
	}

	hashRefreshToken, err := newTokens.RefreshToken.Hash()
	if err != nil {
		return nil, fmt.Errorf("ошибка login: %w", err)
	}

	sesionRepository.AddSession(&repository.AddedSessionInfo{
		HashTkn: hashRefreshToken,
	})

	return &LoginOutput{UserId: userInfo.ID, AccessToken: newTokens.AccessToken.TokenStr, Refreshtoken: newTokens.RefreshToken.TokenStr}, nil
}
