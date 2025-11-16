package service

import (
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

func HashPassword(password string) (string, error) {
	const COST = 12
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), COST)
	if err != nil {
		return "", fmt.Errorf("ошибка хэширования пароля:\n%v", err)
	}

	return string(hashedPassword), nil
}
