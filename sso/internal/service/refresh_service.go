package service

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/limeyez/go-chat-service/sso/internal/auth"
	"github.com/limeyez/go-chat-service/sso/internal/repository"
	"github.com/limeyez/go-chat-service/sso/internal/service/utils"
)

type RotateRefreshTokenOutput struct {
	ATkn string //Access Token
	RTkn string //Refresh Token
	DSec string //Device Secret
}

// AuthRefreshToken проверяет refresh токен, возвращает access и refresh токены
func RotateRefreshToken(proof string, deviceId string, rTkn auth.RefreshToken) (*RotateRefreshTokenOutput, error) {

	sessionRepository := repository.NewSessionRepository()

	hashToken, err := rTkn.Hash()
	if err != nil {
		return nil, fmt.Errorf("ошибка ротации refresh token: %w", err)
	}

	session, err := sessionRepository.GetSession(hashToken)
	if err != nil {
		return nil, errors.New("ошибка ротации refresh token: refresh token не найден в базе данных")
	}
	if deviceId != session.DeviceId {
		return nil, errors.New("ошибка ротации refresh token: device ID не действителен")
	}
	// Проверяем актуальность времени жизни токена
	if utils.IsTokenExpired(session.Issued, int64(session.Expiration)) {
		return nil, errors.New("ошибка ротации refresh token: срок действия refresh token истек")
	}
	decodeProof, err := hex.DecodeString(proof)
	if err != nil {
		return nil, fmt.Errorf("ошибка ротации refresh token: %w", err)
	}
	if !isValidDeviceSecret([]byte(session.HashProof), rTkn.TokenStr, decodeProof) {
		return nil, errors.New("ошибка ротации refresh token: проверка на валидность device ID и refresh token не выполнена")
	}
	// Генерируем access, refresh и deviceSecret
	newTokens, err := auth.GenerateAuthTokens(session.UserId)
	if err != nil {
		return nil, err
	}
	// Получаем хеш refresh токена для хранения в бд
	hashRefreshToken, err := newTokens.RefreshToken.Hash()
	if err != nil {
		return nil, err
	}
	// Получаем хеш new device secret
	hashDeviceSecret, err := newTokens.DeviceSecret.Hash()
	if err != nil {
		return nil, err
	}

	// Добавляем новую запись refresh token в БД
	_, err = sessionRepository.AddSession(&repository.AddedSessionInfo{
		HashTkn:          hashRefreshToken,
		HashProof:        hashDeviceSecret,
		DeviceId:         deviceId,
		UserId:           session.UserId,
		PreviosSessionID: session.ID,
	})
	if err != nil {
		return nil, errors.New("ошибка ротации refresh token: ошибка добавления нового refresh token")
	}

	err = sessionRepository.SetRevoked(session.ID)
	if err != nil {
		return nil, fmt.Errorf("ошибка ротации refresh token: %w", err)
	}

	return &RotateRefreshTokenOutput{
		ATkn: newTokens.AccessToken.TokenStr,
		RTkn: newTokens.RefreshToken.TokenStr,
		DSec: newTokens.DeviceSecret.TokenStr,
	}, nil
}

// isValidDeviceSecret проверяет валидность переданного value с помощью какого-то клиентского key
func isValidDeviceSecret(key []byte, value string, proof []byte) bool {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(value))
	expectedMAC := mac.Sum(nil)
	return hmac.Equal(proof, expectedMAC)
}
