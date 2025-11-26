package auth

import (
	"fmt"

	"github.com/limeyez/go-chat-service/sso/internal/service/utils"
)

type RefreshToken struct {
	TokenStr string
}

// CreateRefreshToken создает refresh токен и возвращает его и ошибку
func CreateRefreshToken() (*RefreshToken, error) {
	tokenStr, err := utils.GenerateToken(64)
	if err != nil {
		return nil, fmt.Errorf("ошибка при генерации refresh токена: %w", err)
	}
	return &RefreshToken{
		TokenStr: tokenStr,
	}, nil
}

func (rt *RefreshToken) Hash() (string, error) {
	hash, err := utils.HashOfStings(rt.TokenStr)
	if err != nil {
		return "", fmt.Errorf("проблема хэширования refresh token: %w", err)
	}
	return hash, nil
}
