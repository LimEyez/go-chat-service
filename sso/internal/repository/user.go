package repository

import (
	"errors"
	"fmt"
)

type User struct {
	ID           int
	Email        string
	PasswordHash string
}

type UserRepository struct {
	//Db
}

func NewUserRepository() *UserRepository {
	return &UserRepository{}
}

// GetUserByEmail возвращает Id, email, PasswordHash пользователя
func (r *UserRepository) GetUserByEmail(email string) (*User, error) {

	//Тут реализовать получение информации о юзере из БД
	if email != "domaales@gmail.com" {
		return nil, errors.New(fmt.Sprint("User with email \"", email, "\" not found."))
	}

	return &(User{ID: 1, Email: "domaales@gmail.com", PasswordHash: "1234"}), nil
}

// CheckUserByEmail ищет пользовтеля в базе данных и возвращает true если найден или false если не найден
func (r *UserRepository) CheckUserByEmail(email string) bool {

	//Тут реализовать поиск юзера в БД

	//Пользователя не существует
	if email != "domaales@gmail.com" {
		return false
	}
	//Пользователь существует
	return true
}

// AddUser добавляет пользователя в базу данных и возвращает его id
func (r *UserRepository) AddUser(email string, passwordHash string) (userId int, err error) {

	//Тут реализовать добавление пользователя в базу данных
	return 1, nil
}
