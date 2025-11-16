package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/limeyez/go-chat-service/api-gateway/internal/repository"
	"github.com/limeyez/go-chat-service/api-gateway/internal/service"
)

func Start() {
	// Create a Gin router with default middleware (logger and recovery)
	//	Cозадем gin-роутер со стандартным промежуточным состоянием (логер и восстановление)
	router := gin.Default()

	// Define a simple GET endpoint
	router.POST("/login", loginHandler)

	// Start server on port 8080 (default)
	// Server will listen on 0.0.0.0:8080 (localhost:8080 on Windows)
	router.Run()
}

// loginHandler обрабатывает вызов post /login
func loginHandler(c *gin.Context) {

	var json service.LoginInput
	//Проверка на наличие правильного json на входе
	if err := c.ShouldBindJSON(&json); err != nil {
		c.JSON(http.StatusBadRequest, err.Error())
		return
	}

	//Получение информации о пользователе из бд
	user, err := repository.GetUserByEmail(&json.Email)
	if err != nil {
		c.JSON(http.StatusBadRequest, err.Error())
	}

	service.Login(&json, user)

}
