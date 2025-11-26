package auth

import (
	"time"
)

type AuthTokens struct {
	AccessToken  *AccessToken
	RefreshToken *RefreshToken
	DeviceSecret *DeviceSecret
}

// Generate создает access token, refresh token и device decret
func GenerateAuthTokens(userId int64) (*AuthTokens, error) {

	accessToken, err := CreateAccessToken(userId, int(time.Minute*30))
	if err != nil {
		return nil, err
	}
	refreshToken, err := CreateRefreshToken()
	if err != nil {
		return nil, err
	}
	deviceSecret, err := CreateDeviceSecret()
	if err != nil {
		return nil, err
	}
	return &AuthTokens{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		DeviceSecret: deviceSecret,
	}, nil
}
