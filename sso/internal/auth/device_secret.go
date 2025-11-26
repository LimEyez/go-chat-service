package auth

import (
	"fmt"

	"github.com/limeyez/go-chat-service/sso/internal/service/utils"
)

type DeviceSecret struct {
	TokenStr string
}

// CreateDeviceSecret создает device secret токен и возвращает его и ошибку
func CreateDeviceSecret() (*DeviceSecret, error) {
	tokenStr, err := utils.GenerateToken(64)
	if err != nil {
		return nil, err
	}
	return &DeviceSecret{
		TokenStr: tokenStr,
	}, nil
}

func (ds *DeviceSecret) Hash() (string, error) {
	hash, err := utils.HashOfStings(ds.TokenStr)
	if err != nil {
		return "", fmt.Errorf("проблема хэширования device secret: %w", err)
	}
	return hash, nil
}
