package utils

import (
	"golang.org/x/crypto/bcrypt"
)

// HashPassword хэширует пароль с какой-то солью (все хранится в итоговом хеше)
func HashPassword(password string) (string, error) {
	const COST = 12
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), COST)
	if err != nil {
		return "", err
	}

	return string(hashedPassword), nil
}

// ComparePassword проверяет проверяет пароль на валидность
func ComparePassword(hashPassword string, password string) error {

	err := bcrypt.CompareHashAndPassword([]byte(hashPassword), []byte(password))
	if err != nil {
		return err
	}
	return nil
}
