package utils

import (
	"crypto/rand"
	"encoding/base64"
	"time"
)

func GenerateToken(size int) (string, error) {
	tokenBytes := make([]byte, size)

	if _, err := rand.Read(tokenBytes); err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(tokenBytes), nil
}

// IsTokenExpired - проверка актуальность жизни токена (true - актуален)
func IsTokenExpired(iat int64, exp int64) bool {
	finalTimeRelevance := int64(iat + exp)
	nowTime := time.Now().Unix()

	return nowTime > finalTimeRelevance
}
